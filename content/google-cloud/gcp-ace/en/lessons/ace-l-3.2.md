---
id: ace-l-3.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.2]
lang: en
title: "Managing Cloud Storage: versioning, lifecycle, retention and transfers"
summary: "Protect and manage objects with versioning, soft delete, lifecycle rules, retention policies and Storage Transfer Service."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/object-versioning
    title: "Object versioning (Google Cloud)"
    checked: 2026-11-23
    expect: ["versioning"]
  - url: https://cloud.google.com/storage/docs/lifecycle
    title: "Object Lifecycle Management (Google Cloud)"
    checked: 2026-11-23
    expect: ["lifecycle"]
  - url: https://cloud.google.com/storage/docs/bucket-lock
    title: "Bucket Lock and retention policies (Google Cloud)"
    checked: 2026-11-23
    expect: ["retention policy", "bucket lock"]
  - url: https://cloud.google.com/storage/docs/soft-delete
    title: "Soft delete (Google Cloud)"
    checked: 2026-11-23
    expect: ["soft delete"]
  - url: https://docs.cloud.google.com/sdk/gcloud/reference/storage/buckets/update
    title: "gcloud storage buckets update reference"
    checked: 2026-12-23
    expect: ["lifecycle-file"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
An intern deleted a folder of invoices from a bucket, and the finance team learned there is no recycle bin. At the same time, audit requires that signed contracts be kept for seven years and not be deletable by anyone, and storage cost for old logs is climbing. You protect data from accidents, enforce retention and lower cost with automation.
:::

## Versioning, lifecycle rules and retention locks

### Protection layers

| Feature | What it does | Best for |
|---|---|---|
| **Soft delete** | Keeps deleted objects for a retention duration (default 7 days) so they can be restored | Accidental deletion |
| **Object versioning** | Keeps older generations of an object when it is overwritten or deleted | Overwrites and edits |
| **Retention policy** | Prevents deletion or overwrite until an object reaches a minimum age | Compliance records |
| **Bucket Lock** | Makes a retention policy permanent | Regulatory immutability (WORM) |
| **Object holds** | Event-based or temporary hold on specific objects | Legal holds |

**Soft delete** is on by default for new buckets with a seven-day duration, and can be set between 7 and 90 days or disabled. Soft-deleted data still costs storage until the duration ends. **Versioning** keeps noncurrent versions, and each version costs the same as a live object, so pair it with a lifecycle rule that removes old versions.

A **retention policy** states a period, such as seven years. Objects cannot be deleted or replaced until their age exceeds it. **Locking** the policy is irreversible: it cannot be removed or shortened, and the bucket cannot be deleted until all objects are past retention. Lock only when you are sure.

### Lifecycle management

**Lifecycle rules** apply an action when conditions match. Actions include `Delete`, `SetStorageClass` (move to a colder class) and `AbortIncompleteMultipartUpload`. Conditions include `age`, `createdBefore`, `matchesStorageClass`, `numNewerVersions`, `isLive` and prefixes. Rules run asynchronously, so changes can take a day to apply. A common policy moves logs to Nearline after 30 days, Coldline after 90 and deletes after 365. Remember the minimum storage durations from lesson 2.2 when you move objects.

### Moving and syncing data

**Storage Transfer Service** copies data between buckets, from other clouds (AWS S3, Azure Blob) and from on-premises file systems with an agent, on schedules and with checksums. `gcloud storage cp` and `rsync` suit smaller or ad hoc copies. **Transfer Appliance** ships storage devices for very large datasets. **Cross-bucket replication** options are covered by dual-region and multi-region locations, and by turbo replication for a faster recovery point in dual-regions.

### Access and logs

Bucket-level audit logging records admin activity by default, and **Data Access** audit logs for object reads and writes are optional and cost more. **Requester pays** moves download cost to the requester. **Uniform bucket-level access** keeps IAM as the single access path.

## Automate bucket hygiene and transfers

Restore the intern's deleted objects using soft delete. List soft-deleted objects, then restore them:

```bash
gcloud storage ls --soft-deleted gs://retail-invoices-prod/2026/10/
gcloud storage restore --all-versions gs://retail-invoices-prod/2026/10/*
```

Enable versioning and set a lifecycle configuration. The first rule schedules deletion of a noncurrent version when at least three newer versions exist, including the live version if present. The log rules transition objects by age and schedule deletion after a year. Review the full file because the update sets the bucket lifecycle configuration.

```bash
gcloud storage buckets update gs://retail-invoices-prod --versioning
cat > lifecycle.json <<'EOF'
{
  "rule": [
    { "action": {"type": "Delete"},
      "condition": {"numNewerVersions": 3, "isLive": false} },
    { "action": {"type": "SetStorageClass", "storageClass": "NEARLINE"},
      "condition": {"age": 30, "matchesPrefix": ["logs/"]} },
    { "action": {"type": "SetStorageClass", "storageClass": "COLDLINE"},
      "condition": {"age": 90, "matchesPrefix": ["logs/"]} },
    { "action": {"type": "Delete"},
      "condition": {"age": 365, "matchesPrefix": ["logs/"]} }
  ]
}
EOF
gcloud storage buckets update gs://retail-invoices-prod --lifecycle-file=lifecycle.json
```

Set a seven-year retention policy on the contracts bucket, then lock it after legal review:

```bash
gcloud storage buckets update gs://retail-contracts-prod --retention-period=7y
gcloud storage buckets update gs://retail-contracts-prod --lock-retention-period
```

Extend or shorten soft delete for a bucket:

```bash
gcloud storage buckets update gs://retail-invoices-prod --soft-delete-duration=30d
```

Copy a bucket from S3 with Storage Transfer Service, scheduled nightly:

```bash
gcloud transfer jobs create s3://legacy-s3-bucket gs://retail-archive-prod \
  --source-creds-file=aws-creds.json --schedule-repeats-every=1d --overwrite-when=different
```

The credentials file contains secrets, so keep it out of source control and delete it after use. Terraform supports the same settings through `versioning`, `lifecycle_rule` and `retention_policy` blocks on `google_storage_bucket`.

### Choosing a protection mix

| Requirement | Settings |
|---|---|
| Undo accidental delete | Soft delete, 30 days |
| Undo overwrite | Versioning plus a version limit |
| Cannot delete for seven years | Retention policy, locked |
| Cheaper old data | Lifecycle class transitions |
| Faster cross-region recovery | Dual-region with turbo replication |

### Designing the retention for the three data types

For invoices, finance needs undo for a month, so soft delete at 30 days plus versioning with a cleanup rule covers deletion and overwrites. For contracts, the retention policy is the control: seven years, locked, with Bucket Lock only after counsel agrees, because the bucket cannot be emptied early even by a project owner. For logs, the lifecycle policy above keeps cost low and ends in deletion at a year. Where the audit asks who deleted something, the Data Access audit log for the bucket provides the actor and the time, and you must enable it before the event, as logs are not created retroactively.

Be careful about combining features. Object holds and retention policies interact: a hold blocks deletion even after retention ends. Versioning with a retention policy keeps each noncurrent version under retention. A lifecycle delete rule that tries to remove an object still under retention is blocked until the age is reached, so it does not break compliance, but it may leave cost you did not plan. Test combinations in a scratch bucket with short periods, then apply the real values.

```oca-lab
{
  "id": "ace-l-3-2-gcloud-storage",
  "type": "terminal",
  "title": "Enable versioning and inspect lifecycle on Cloud Storage",
  "prompt": "Describe the training bucket, enable versioning in the simulation, check its value, and inspect lifecycle.json before applying it.",
  "trademark": "Illustrative browser simulation based on Google Cloud documentation. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage, and Cloud IAM are trademarks of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google.",
  "promptText": "storage-ops$",
  "hostTitle": "gcloud storage operations lab",
  "envBadge": "gcloud CLI simulation",
  "welcome": "Operate gs://retail-eu-invoices using the modern gcloud storage CLI.",
  "helpText": "All bucket changes here are simulated. Use Hint for the supported commands and read lifecycle.json to check its rules.",
  "commands": {
    "gcloud storage buckets describe gs://retail-eu-invoices": "default_storage_class: STANDARD\nlocation: EU\nname: retail-eu-invoices\nuniform_bucket_level_access: true\nversioning_enabled: false",
    "gcloud storage buckets update gs://retail-eu-invoices --versioning": "Updating gs://retail-eu-invoices/...",
    "gcloud storage buckets describe gs://retail-eu-invoices --format=\"value(versioning_enabled)\"": "True",
    "gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=lifecycle.json": "Updating gs://retail-eu-invoices/...",
    "gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=missing.json": "ERROR: lifecycle file missing.json was not found (simulated)."
  },
  "tasks": [
    {
      "id": "desc",
      "prompt": "Describe gs://retail-eu-invoices to check current versioning status.",
      "hint": "gcloud storage buckets describe gs://retail-eu-invoices",
      "accept": [
        "^gcloud storage buckets describe gs://retail-eu-invoices$"
      ],
      "success": "Versioning is currently disabled on the EU invoice bucket."
    },
    {
      "id": "ver",
      "prompt": "Enable object versioning on gs://retail-eu-invoices.",
      "hint": "gcloud storage buckets update gs://retail-eu-invoices --versioning",
      "accept": [
        "^gcloud storage buckets update gs://retail-eu-invoices --versioning$"
      ],
      "success": "Object versioning enabled to protect against accidental overwrites."
    },
    {
      "id": "check",
      "prompt": "Verify versioning_enabled returns True.",
      "hint": "gcloud storage buckets describe gs://retail-eu-invoices --format=\"value(versioning_enabled)\"",
      "accept": [
        "^gcloud storage buckets describe gs://retail-eu-invoices --format=\"value\\(versioning_enabled\\)\"$"
      ],
      "success": "Verified versioning_enabled=True."
    },
    {
      "id": "review",
      "prompt": "Read lifecycle.json and identify the noncurrent-version deletion rule before applying it.",
      "hint": "cat lifecycle.json",
      "accept": [
        "^cat lifecycle\\.json$"
      ],
      "success": "The file includes the version-count rule plus transitions and deletion scoped to logs/.",
      "diagnostics": [
        {
          "match": "^gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=lifecycle\\.json$",
          "why": "Read lifecycle.json before sending an update."
        }
      ]
    },
    {
      "id": "life",
      "prompt": "Apply lifecycle.json to gs://retail-eu-invoices.",
      "hint": "gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=lifecycle.json",
      "accept": [
        "^gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=lifecycle\\.json$"
      ],
      "success": "The simulated update sets the lifecycle configuration. Rules take effect asynchronously.",
      "diagnostics": [
        {
          "match": "^gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=missing\\.json$",
          "why": "The supported file is lifecycle.json. Check the directory and filename before retrying."
        }
      ]
    }
  ],
  "cwd": "/home/storage-ops",
  "files": {
    "/home/storage-ops/lifecycle.json": "{\n  \"rule\": [\n    { \"action\": {\"type\": \"Delete\"},\n      \"condition\": {\"numNewerVersions\": 3, \"isLive\": false} },\n    { \"action\": {\"type\": \"SetStorageClass\", \"storageClass\": \"NEARLINE\"},\n      \"condition\": {\"age\": 30, \"matchesPrefix\": [\"logs/\"]} },\n    { \"action\": {\"type\": \"SetStorageClass\", \"storageClass\": \"COLDLINE\"},\n      \"condition\": {\"age\": 90, \"matchesPrefix\": [\"logs/\"]} },\n    { \"action\": {\"type\": \"Delete\"},\n      \"condition\": {\"age\": 365, \"matchesPrefix\": [\"logs/\"]} }\n  ]\n}\n"
  }
}
```

## Operational gotchas to watch for

- **Locking a retention policy by mistake.** It cannot be undone. Test with a policy that is not locked yet.
- **Versioning without cleanup rules.** Cost grows without bound.
- **Assuming soft delete is a backup.** It expires and does not protect against bucket deletion by an admin who removes everything and then waits.
- **Lifecycle rules that violate minimum durations.** Early deletion charges apply.
- **Expecting lifecycle to act immediately.** It runs periodically.
- **Giving broad delete rights.** Use `objectUser` or `objectCreator` roles and avoid `storage.admin` for routine users.

:::warning Bucket Lock on Retention Policies is permanent once locked
A **Bucket Lock** on a Cloud Storage **Retention Policy** prevents even Project Owners or Organization Admins from shortening the retention window or deleting objects before the retention period expires. Test retention durations thoroughly in a non-production bucket before locking production compliance data.
:::

:::predict An archive bucket receives millions of daily log files that are queried actively for 15 days, rarely touched for the next 75 days, and deleted after one year. How do you minimize storage cost without running cron scripts?
Configure an **Object Lifecycle Management** policy on the bucket to transition objects to **Nearline** (or **Coldline**) after 15 to 30 days and add a **Delete** action after 365 days.
:::

When migrating multi-terabyte datasets from AWS S3, Azure Blob, or HTTP sources into Cloud Storage, use **Storage Transfer Service** instead of downloading and re-uploading through a workstation. Keep **object versioning** paired with a lifecycle rule that deletes noncurrent versions after a defined count or age so deleted overwrites never grow storage costs indefinitely.

Double-check **Uniform bucket-level access** and **Public access prevention** across every newly created bucket so IAM policies stay clean, predictable, and safe against accidental anonymous reads.

Review bucket soft-delete retention windows alongside object versioning policies so accidental deletions remain recoverable within your compliance window without inflating inactive storage charges unnecessarily.

Document bucket location choices (regional, dual-region, or multi-region) alongside egress expectations so cross-region transfer charges never catch application teams off guard.

:::exam-lens What the exam tests
- Choose between soft delete, versioning, retention policy and Bucket Lock.
- Write lifecycle rules for class transitions and deletion.
- Know that locking a retention policy is permanent.
- Choose Storage Transfer Service or Transfer Appliance by source and size.
- Restore deleted or overwritten objects.
:::
