---
id: cdl-l-2.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.2]
lang: en
title: "Cloud Storage classes, Autoclass and moving databases to Google Cloud"
summary: "How Standard, Nearline, Coldline and Archive trade storage price against access, what Autoclass does, and the ways to migrate or modernize an existing database."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes (Cloud Storage documentation)"
    checked: 2026-11-24
    expect: ["Nearline", "Coldline", "Archive", "30-day", "90-day", "365-day"]
  - url: https://cloud.google.com/storage/docs/autoclass
    title: "Autoclass (Cloud Storage documentation)"
    checked: 2026-11-24
    expect: ["Autoclass"]
  - url: https://cloud.google.com/database-migration/docs/overview
    title: "Database Migration Service overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Database Migration Service", "minimal downtime"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/storage/docs/availability-durability
    title: "Data availability and durability (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["asynchronous", "replication"]
  - url: https://cloud.google.com/database-migration/docs/mysql/promote-migration
    title: "Promote a MySQL migration (Database Migration Service documentation)"
    checked: 2026-12-23
    expect: ["Stop all writes", "replication delay"]
  - url: https://cloud.google.com/sdk/gcloud/reference/storage/objects/describe#EXAMPLES
    title: "gcloud storage objects describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["describe a Cloud Storage object", "--raw"]
  - url: https://cloud.google.com/sdk/gcloud/reference/storage/buckets/describe#EXAMPLES
    title: "gcloud storage buckets describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["Describe a Cloud Storage bucket", "--raw"]
  - url: https://cloud.google.com/storage/docs/using-autoclass#view_a_buckets_autoclass_status
    title: "View a bucket's Autoclass status (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["terminalStorageClass", "gcloud storage buckets describe"]
  - url: https://cloud.google.com/storage/docs/managing-lifecycles#get_the_lifecycle_configuration_for_a_bucket
    title: "Get the lifecycle configuration for a bucket (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["lifecycle_config", "gcloud storage buckets describe"]
  - url: https://cloud.google.com/storage/docs/json_api/v1/objects#resource
    title: "Cloud Storage JSON API Objects resource"
    checked: 2026-12-23
    expect: ["storageClass", "timeCreated"]
  - url: https://cloud.google.com/storage/docs/json_api/v1/buckets#resource
    title: "Cloud Storage JSON API Buckets resource"
    checked: 2026-12-23
    expect: ["autoclass.terminalStorageClass", "lifecycle"]
  - url: https://cloud.google.com/storage/docs/object-holds
    title: "Object holds (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["individual objects", "temporary holds"]
  - url: https://cloud.google.com/storage/docs/lifecycle
    title: "Object Lifecycle Management (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["SetStorageClass", "object hold"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Storage cost review and aging MySQL warranty
A regional law firm has an internal policy to retain client case files for at least seven years after closure. Active case files are opened daily by attorneys; closed files are pulled occasionally for appeals; and files older than three years sit virtually untouched yet cannot be deleted. Simultaneously, the firm's billing application runs on an aging self-managed MySQL server whose hardware warranty expires next quarter. The IT manager receives two linked tickets: reduce long-term cloud storage spend safely, and migrate the billing database off the expiring server with minimal downtime.
:::

## Cloud Storage classes: matching price to access frequency

Every object stored in **Cloud Storage** carries a **storage class**. Crucially, **all four classes deliver identical high durability and fast millisecond access latency**: reading an object from Archive takes milliseconds, not hours. What shifts between classes is the **monthly storage rate**, **data retrieval fees**, and **minimum storage duration** (if you delete or transition an object early, you pay for the remaining minimum days):

| Storage class | Minimum storage duration | Intended access frequency | Law firm example |
|---|---|---|---|
| **Standard** | None | Frequent ("hot") access | Active case files and website assets |
| **Nearline** | **30 days** | About once per month or less | Recent monthly backups |
| **Coldline** | **90 days** | About once per quarter or less | Closed case files (1 to 3 years old) |
| **Archive** | **365 days** | Less than once per year | Legal retention archives (3 to 7 years old) |

Colder classes charge **less per gigabyte stored** and **more per read or retrieval operation**. Placing frequently accessed reports inside Archive actually **increases** monthly bills once retrieval fees add up.

### Object Lifecycle Management versus Autoclass

Cloud Storage provides two automated mechanisms for moving objects cleanly across classes over time:

- **Object Lifecycle Management**: executes explicit, administrator-defined rules (for example, "transition to Coldline after 365 days, Archive after 1,095 days"). Ideal when retention rules and access drop-offs are predictable.
- **Autoclass**: monitors actual object access patterns automatically, shifting idle objects down to colder tiers and moving accessed objects back to Standard according to the Autoclass transition rules. Ideal for mixed, unpredictable buckets where teams cannot predict which folders go cold next.

Choose **Object Lifecycle Management** when compliance rules mandate fixed schedules; choose **Autoclass** when historical access patterns are unknown or highly variable.


## Verify object class and bucket policy with Google Cloud CLI

Before changing a bucket, inspect the object metadata and the bucket configuration that governs future transitions. The law firm's fictional `oca-law-review-2026` project contains two simulated buckets. `firm-case-files` uses explicit lifecycle rules. `firm-scans-misc` has Autoclass enabled because attorneys open old scans unpredictably. The names and output below are adapted teaching data, not live resources.

Every command in the terminal is read-only. Each sets the CLI project context with `--project`. The `gs://` URI identifies the bucket or object to inspect. `--raw` requests metadata in the format returned by the Cloud Storage API. This matters for field names: raw metadata uses API names such as `storageClass`, `timeCreated`, and `terminalStorageClass`. Without `--raw`, the CLI standardizes names such as `storage_class`. The displayed responses are abbreviated simulations of the API-shaped metadata; actual values depend on the bucket.

Start with the object's own `storageClass` and `timeCreated`. The sample object was created in June 2024 and currently reports `COLDLINE`. That is consistent with the bucket rules shown later: after 365 days an object becomes Coldline, then the rule at 1,095 days moves it to Archive. Do not infer the object's class from a bucket's default storage class. For an Autoclass bucket, inspect the bucket's `autoclass` settings separately. `storageClass: STANDARD` is the bucket default required with Autoclass; it does not prove that every existing object is currently Standard. Also, reading object metadata does not itself cause an Autoclass object to transition.

```oca-lab
{
  "id": "cdl-l-2-2b-gcloud-storage-evidence",
  "type": "terminal",
  "title": "Inspect Cloud Storage object and bucket metadata",
  "prompt": "Read the object metadata, Autoclass settings, and lifecycle rules for the firm's simulated buckets. Do not change resources.",
  "promptText": "gcloud-review$",
  "hostTitle": "Google Cloud CLI",
  "envBadge": "Simulated project: oca-law-review-2026",
  "welcome": "Simulated Google Cloud CLI. All commands are read-only. Names and output are adapted examples, not live resources.",
  "helpText": "Use Hint for the exact command in the current milestone. Commands inspect simulated metadata only.",
  "trademark": "Google Cloud and Cloud Storage are trademarks of Google LLC. OpenCert Academy is independent.",
  "commands": {
    "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/brief.pdf --project=oca-law-review-2026 --raw": "# SIMULATED, ABBREVIATED RAW API METADATA\nbucket: firm-case-files\nname: closed/2024/appeal-0042/brief.pdf\nsize: '1048576'\ntimeCreated: '2024-06-15T09:30:00+00:00'\nstorageClass: COLDLINE",
    "gcloud storage buckets describe gs://firm-scans-misc --project=oca-law-review-2026 --raw": "# SIMULATED, ABBREVIATED RAW API METADATA\nname: firm-scans-misc\nlocation: EUROPE-WEST2\nstorageClass: STANDARD\nautoclass:\n  enabled: true\n  terminalStorageClass: ARCHIVE\n  toggleTime: '2026-12-01T10:00:00+00:00'",
    "gcloud storage buckets describe gs://firm-case-files --project=oca-law-review-2026 --raw": "# SIMULATED, ABBREVIATED RAW API METADATA\nname: firm-case-files\nlocation: EUROPE-WEST2\nstorageClass: STANDARD\nlifecycle:\n  rule:\n  - action:\n      type: SetStorageClass\n      storageClass: COLDLINE\n    condition:\n      age: 365\n  - action:\n      type: SetStorageClass\n      storageClass: ARCHIVE\n    condition:\n      age: 1095",
    "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/missing.pdf --project=oca-law-review-2026 --raw": "# SIMULATED NEGATIVE PATH\nERROR: object not found (simulated HTTP 404; exact CLI diagnostics vary by SDK version).",
    "gcloud storage objects describe --help": "# SIMULATED HELP EXCERPT, based on the official command reference\ngcloud storage objects describe URL [--raw] [GCLOUD_WIDE_FLAG ...]\nDescribe a Cloud Storage object.\n--raw: Shows metadata in the format returned by the API instead of standardizing it."
  },
  "tasks": [
    {
      "id": "inspect-object-class",
      "prompt": "Milestone 1: inspect the closed 2024 appeal file. Record its reported storageClass and timeCreated. Do not guess its class from the bucket default.",
      "hint": "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/brief.pdf --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+objects\\s+describe\\s+gs://firm-case-files/closed/2024/appeal-0042/brief\\.pdf\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "The object itself reports storageClass COLDLINE and a June 2024 timeCreated value. Its current metadata is the evidence for its present class.",
      "diagnostics": [
        {
          "match": "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-case-files",
          "why": "Bucket metadata shows the default and lifecycle rules, not this object's current class. Inspect the object URI with objects describe."
        },
        {
          "match": "missing\\.pdf",
          "why": "This adapted path is intentionally absent and returns the simulated 404. Check the bucket and object name, then retry the listed brief.pdf URI."
        }
      ]
    },
    {
      "id": "inspect-autoclass",
      "prompt": "Milestone 2: inspect firm-scans-misc. Confirm whether Autoclass is enabled and identify its terminalStorageClass. Explain what the bucket's STANDARD storageClass does and does not tell you.",
      "hint": "gcloud storage buckets describe gs://firm-scans-misc --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-scans-misc\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "Autoclass is enabled and ARCHIVE is the terminal class. STANDARD is the bucket default; it does not identify every object's current class.",
      "diagnostics": [
        {
          "match": "^gcloud\\s+storage\\s+objects\\s+describe",
          "why": "Object metadata answers for one object. This milestone asks for the bucket-level Autoclass configuration."
        }
      ]
    },
    {
      "id": "inspect-lifecycle",
      "prompt": "Milestone 3: inspect firm-case-files. Compare the age 365 and age 1095 SetStorageClass rules with the object's current COLDLINE class. State which later transition is configured, and remember that lifecycle actions are asynchronous.",
      "hint": "gcloud storage buckets describe gs://firm-case-files --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-case-files\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "The configured rules transition eligible objects to COLDLINE at age 365 and ARCHIVE at age 1095. This change only configures storage-class transitions. The fixture's 2024 object is shown as COLDLINE; bucket metadata does not guarantee an immediate transition at the exact age boundary."
    }
  ]
}
```

The command patterns model three separate questions: what class does this particular object report now, how does Autoclass manage a different bucket, and what lifecycle actions are configured for the legal archive? Google documents the [`gcloud storage objects describe` command](https://cloud.google.com/sdk/gcloud/reference/storage/objects/describe#EXAMPLES), including `--raw`, and the [`gcloud storage buckets describe` command](https://cloud.google.com/sdk/gcloud/reference/storage/buckets/describe#EXAMPLES). The Cloud Storage guides show the [Autoclass status command](https://cloud.google.com/storage/docs/using-autoclass#view_a_buckets_autoclass_status) and how to [get a bucket lifecycle configuration](https://cloud.google.com/storage/docs/managing-lifecycles#get_the_lifecycle_configuration_for_a_bucket). The lifecycle guide uses `lifecycle_config` for the standardized CLI field; the raw API representation calls the bucket field `lifecycle`. The `--help` and missing-object fixtures are deliberately included so learners can distinguish documented syntax from a bad object path. All names and output values remain simulated.

## Three pathways to migrate or modernize enterprise databases

Moving an existing database off aging hardware into Google Cloud follows three common strategies trading speed against long-term operational savings:

| Migration path | Implementation effort | Ongoing ops owner | Best business scenario |
|---|---|---|---|
| **Lift and shift to a VM** (Compute Engine) | Low | Customer (OS, patches, backups) | Rapid datacenter exit or unsupported legacy DB build |
| **Managed service, same engine** (Cloud SQL / AlloyDB) | Low to medium | Google Cloud (patches, HA, backups) | Standard MySQL, PostgreSQL, or SQL Server workloads |
| **Modernize to a new engine** (AlloyDB / Spanner) | High | Google Cloud | Eliminating costly proprietary licenses or needing global scale |

**Database Migration Service (DMS)** accelerates both managed paths with **minimal downtime**. It performs an initial full snapshot copy followed by continuous change-data-capture (CDC) replication, letting the live office database keep serving transactions until a brief cutover window:

- **Homogeneous migrations**: source and target share the same engine family (for example, MySQL to Cloud SQL for MySQL, or PostgreSQL to Cloud SQL / AlloyDB for PostgreSQL). Lowest risk and fewest application changes.
- **Heterogeneous migrations**: source and target use different engines (for example, legacy Oracle migrating to PostgreSQL on AlloyDB or Cloud SQL), assisted by automated schema and code conversion capabilities (including Gemini-powered conversion assistance).

## Selecting bucket locations alongside storage classes

Cost optimization pairs **storage class** with **bucket location**. **Regional** buckets store data redundantly within a single region (lowest cost, best latency for local compute like BigQuery or GKE). **Dual-region** buckets replicate asynchronously across two specific regions. Confirm that the replication window and the selected regions meet the recovery and residency requirements. **Multi-region** buckets distribute copies across a wide geographic area (such as the EU or US) to serve globally distributed readers reliably. Choose the narrowest location that meets your availability, latency, and residency obligations.

:::predict A developer places daily application log files (read every morning by analytics dashboards) into Archive storage to "save money on storage." What happens to the bill?
The total bill **likely rises** rather than falling. Because **Archive** carries high per-gigabyte retrieval fees and a **365-day minimum duration**, daily reads and early rotations trigger penalty charges that erase the lower base storage rate. Keep hot logs in **Standard** until they stop being read frequently.
:::

## Executing change request CR-2208 at the law firm

```text
CR-2208: Case-file storage optimization and billing DB migration

Part A: Cloud Storage optimization
  Bucket: firm-case-files (regional: europe-west2)
    Initial upload class: Standard
    Lifecycle rule 1: age 365 days   -> Coldline
    Lifecycle rule 2: age 1,095 days -> Archive
    Deletion: outside this change, pending verification of closure dates and holds
  Bucket: firm-scans-misc -> Autoclass enabled (unpredictable read patterns)

Part B: Billing database migration
  Source: Self-managed MySQL 8.0 on expiring office server
  Target: Cloud SQL for MySQL (regional High Availability enabled)
  Tool:   Database Migration Service (homogeneous continuous replication)
  Cutover: full copy -> continuous CDC sync -> verify reports ->
           brief write freeze Friday 18:00 -> promote replica -> update app DNS
  Estimated outage: measure during a cutover rehearsal
```

By pairing **homogeneous migration** with **lifecycle automation**, the law firm cuts ongoing hardware maintenance, removes MySQL patching toil from IT, and slashes long-term retention charges without altering attorneys' day-to-day software workflows.

## Planning cutover testing and verifying minimal downtime

Successful **Database Migration Service** projects treat cutover like a rehearsed change window rather than a risky leap:

1. **Network and IAM readiness**: verify private connectivity (Cloud VPN, Interconnect, or VPC peering) and create least-privilege replication accounts on the source server.
2. **Initial load and CDC lag check**: let continuous replication drain initial historical rows while confirming replication lag drops near zero seconds under live peak traffic.
3. **Application smoke tests**: point staging builds against a promoted dry-run clone to validate query plans, latency, character encodings, and nightly reporting exports.
4. **Brief write freeze and promotion**: stop writes to the MySQL source and wait for zero replication delay. Promote the Cloud SQL destination, then point the application at the new primary.
5. **Fallback readiness**: keep the source read-only after launch. Once the new primary accepts writes, reverting requires a plan to reconcile or replicate those writes back. Rehearse that step before the change window so billing data stays consistent.

## Governance guardrails for retention and legal holds

Keep deletion outside the current change. The firm measures retention from case closure, while the lifecycle `age` condition uses object creation. Verify the recorded closure date before proposing any deletion rule. A temporary [object hold](https://cloud.google.com/storage/docs/object-holds) applies to an individual object and blocks deletion or replacement while the hold is active. Review applicable retention policies separately. Check sampled object metadata for successful storage-class transitions and use Cloud Billing to look for unexpected charges.

:::warning Archive is fast to read, not tape-style offline storage
Unlike offline tape vaults requiring hours of retrieval delay, **Cloud Storage Archive** serves objects with **low-latency millisecond access**. Budget for its higher retrieval fees and **365-day minimum storage duration** if the data is read regularly or deleted early.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-2.2b
Memorize the exact minimum durations (**Standard**: none, **Nearline**: 30 days, **Coldline**: 90 days, **Archive**: 365 days), distinguish **Object Lifecycle Management** (rule-based) from **Autoclass** (automatic access-driven), and match **lift-and-shift VM**, **managed same engine**, and **modernization** migrations alongside **Database Migration Service** (homogeneous vs. heterogeneous).
:::
