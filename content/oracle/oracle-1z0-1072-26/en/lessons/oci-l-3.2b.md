---
id: oci-l-3.2b
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-3.2]
lang: en
title: "Object Storage security, versioning, lifecycle management, retention rules, and replication"
summary: "Secure OCI buckets with Pre-Authenticated Requests and Vault keys, protect objects using versioning and WORM retention rules, automate cleanup with lifecycle policies, and replicate across regions."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Object/Tasks/usingpreauthenticatedrequests.htm
    title: "Object Storage Pre-Authenticated Requests (Oracle)"
    checked: 2026-12-30
    expect: ["Object Storage Pre-Authenticated Requests"]
  - url: https://docs.oracle.com/iaas/Content/Object/Tasks/usingversioning.htm
    title: "Object Storage Versioning (Oracle)"
    checked: 2026-12-30
    expect: ["Object Storage Versioning"]
  - url: https://docs.oracle.com/iaas/Content/Object/Tasks/usinglifecyclepolicies.htm
    title: "Object Storage Object Lifecycle Management (Oracle)"
    checked: 2026-12-30
    expect: ["Object Storage Object Lifecycle Management"]
  - url: https://docs.oracle.com/iaas/Content/Object/Tasks/usingretentionrules.htm
    title: "Object Storage Data Retention Rules (Oracle)"
    checked: 2026-12-30
    expect: ["Object Storage Data Retention Rules"]
  - url: https://docs.oracle.com/iaas/Content/Object/Tasks/usingreplication.htm
    title: "Object Storage Replication (Oracle)"
    checked: 2026-12-30
    expect: ["Object Storage Replication"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Governance Ticket: External Auditor Uploads, Ransomware Guardrails, and DR Buckets
A financial services team stores quarterly audit statements in OCI Object Storage. An external auditor without an OCI IAM account needs temporary read access to one specific prefix for 72 hours. Compliance requires seven-year immutable retention that even a tenancy administrator cannot shorten or delete. Engineering also needs accidental overwrite protection, automatic removal of abandoned multipart parts after 7 days, and a continuous copy of uploaded statements in a remote OCI region.
:::

## Bucket visibility, encryption, and Pre-Authenticated Requests

Every newly created OCI Object Storage bucket is **private** (`NoPublicAccess`) by default, requiring callers to authenticate via OCI IAM policies or a valid **Pre-Authenticated Request (PAR)**. You can set public read access (`ObjectRead` or `ObjectReadWithoutList`) for static public assets, though buckets holding sensitive data must remain private.

All objects are encrypted at rest by default using **AES-256** and **Oracle-managed keys**, with TLS in transit. For customer key control, attach a **customer-managed master encryption key** from **OCI Vault** (`--kms-key-id`).

When an external partner without OCI IAM credentials needs temporary access, create a **Pre-Authenticated Request (PAR)**:

- **Target scope**: Scope to an entire bucket, an object name **prefix**, or a single **object**.
- **Permission scope**: Grant read-only (`ObjectRead`), write-only (`ObjectWrite`), or read/write (`ObjectReadWrite`), plus prefix/bucket listing (`AnyObjectRead`, `AnyObjectWrite`, `AnyObjectReadWrite`).
- **Mandatory expiration and revocation**: Every PAR requires an expiration timestamp and shows its secret URL only at creation. Delete a PAR early to revoke access without affecting stored objects.

```bash
oci os preauth-request create \
  --namespace-name examplens \
  --bucket-name audit-statements-iad \
  --name auditor-q4-read \
  --access-type AnyObjectRead \
  --object-name q4-2026/ \
  --time-expires 2027-01-02T17:00:00Z
```

:::predict Predict before checking: an administrator creates a read-only PAR for an external partner and leaves the tenancy, and later an engineer deletes the PAR object from the bucket settings. What happens to the files in the bucket?
The files remain completely intact in the bucket. Deleting a PAR only revokes the temporary access URL so any future HTTP requests using that URL receive an authentication error.
:::

## Object versioning against accidental overwrites and deletes

Enabling **Object Versioning** on a bucket preserves previous versions of every object whenever an object is overwritten or deleted. Without versioning, uploading a new object with the same key permanently replaces the old bytes, and deleting an object removes it immediately.

When versioning is enabled:

- Each write assigns a unique **version ID** and marks the newest upload as the **latest** version while retaining older versions as **previous versions**.
- Deleting an object without specifying a version ID inserts a **delete marker**, hiding the object from standard GET/list requests while leaving all historical versions recoverable.
- Listing or restoring an older version requires specifying its version ID (or deleting the delete marker).
- Previous versions consume full storage charges until deleted permanently by version ID or cleaned up by an Object Lifecycle Management rule.

Versioning works independently of retention rules and protects against human error or software bugs, though an administrator with `OBJECT_DELETE` permission on versioned objects can still purge specific version IDs unless a **Retention Rule** blocks modification and deletion.

## Object Lifecycle Management rules

**Object Lifecycle Management (OLM)** automates tier transitions and object expiration using bucket-level rules evaluated asynchronously. A lifecycle policy can hold multiple rules filtered by **object name prefix**, **object name pattern**, **previous versions**, and **uncommitted multipart uploads**.

Common OLM rule actions include:

- **Move to Infrequent Access** after N days since creation or last modification.
- **Move to Archive** after N days for cold storage.
- **Delete** current objects, **previous versions**, or **uncommitted multipart uploads** (`ABORT`) after N days.

Align lifecycle age thresholds with tier minimums (31 days for Infrequent Access, 90 days for Archive) so rules do not delete objects early and trigger early-deletion charges.

```bash
oci os object-lifecycle-policy put \
  --namespace-name examplens \
  --bucket-name audit-statements-iad \
  --items '[
    {
      "name": "abort-stale-multiparts",
      "action": "ABORT",
      "timeAmount": 7,
      "timeUnit": "DAYS",
      "target": "multipart-uploads",
      "isEnabled": true
    },
    {
      "name": "archive-after-90d",
      "action": "ARCHIVE",
      "timeAmount": 90,
      "timeUnit": "DAYS",
      "target": "objects",
      "isEnabled": true
    }
  ]'
```

## Retention rules for immutable compliance storage (WORM)

Unlike versioning (which allows authorized users to delete version IDs) or lifecycle policies (which delete objects automatically), **Retention Rules** enforce Write-Once-Read-Many (**WORM**) immutability so neither users nor administrators nor lifecycle policies can modify or delete protected objects before the rule permits.

OCI supports two retention rule modes at the bucket level:

1. **Time-bound retention rule**: Protects every object in the bucket for a configured duration (in days or years) measured from each object's **last-modified timestamp**. Once the duration expires for a given object, that object can be modified or deleted.
2. **Indefinite retention rule**: Protects every object in the bucket indefinitely until the rule itself is deleted (provided the rule has not been permanently locked).

Critical governance behavior:

- **Locking a retention rule**: Creating a retention rule starts it in a modifiable state. You can **lock** a time-bound or indefinite retention rule so it becomes **irreversible**. After a **14-day delay** from setting the lock time (allowing verification before finality), **no one, including tenancy administrators and Oracle Support, can delete the rule or shorten the retention period**. You can still extend a locked time-bound rule's duration.
- **Interaction with versioning**: Retention rules block overwriting an object, so versioning cannot be enabled alongside active retention rules on the same bucket in certain conflicting configurations; always verify compatibility in your compliance design (retention rules protect individual objects directly without overwrites).

| Control mechanism | Primary problem solved | Can a tenancy admin delete protected objects early? | Supports automatic tier movement? |
|---|---|---|---|
| Pre-Authenticated Request (PAR) | Temporary keyless external access | Not applicable (access token only) | No |
| Object Versioning | Recovering from accidental overwrites and deletes | Yes (if permitted to delete by version ID) | No (paired with OLM to expire old versions) |
| Object Lifecycle Management | Cost optimization and scheduled expiration | Yes (rules can be edited or removed) | Yes (Standard -> IA -> Archive -> Delete) |
| Locked Retention Rule | Regulatory WORM immutability | No (irreversible once locked past 14-day window) | No |

## Cross-region Object Storage replication

**Object Storage Replication** asynchronously replicates objects from a source bucket to a destination bucket in another region (or in the same region). You configure a **replication policy** on the source bucket pointing to an existing destination bucket.

Key replication behaviors to know for architecture design:

- **Destination bucket becomes read-only**: While a replication policy targets a destination bucket, clients cannot write directly to the destination bucket; only the replication process writes there.
- **Asynchronous and ongoing**: New object uploads, updates, and deletions made after policy creation replicate asynchronously. Existing objects uploaded *before* the policy was created do **not** backfill automatically; copy pre-existing objects manually if needed.
- **Single-source rule and no chaining**: A source bucket can replicate to only one destination bucket at a time, and a destination bucket cannot forward objects onward to a third bucket (no cascading replication).
- **Versioning and storage tier behavior**: Objects replicate asynchronously while preserving object data and metadata, and destination buckets cannot have conflicting writes.

```bash
oci os replication create-replication-policy \
  --namespace-name examplens \
  --bucket-name audit-statements-iad \
  --name iad-to-phx-dr \
  --destination-region us-phoenix-1 \
  --destination-bucket audit-statements-phx
```

## Decision lab: selecting Object Storage governance controls

Work through the scenario decision tree below to match each requirement to the right Object Storage control.

```oca-lab
{
  "id": "oci-l-3-2b-os-governance-branch",
  "type": "branch",
  "title": "Select the right Object Storage control",
  "prompt": "Walk through two governance tickets on the audit-statements-iad bucket and pick the OCI feature that satisfies each requirement.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "start": "q1",
  "nodes": {
    "q1": {
      "prompt": "Ticket 1: An external auditor without an OCI IAM user needs read-only access to prefix q4-2026/ for 72 hours. Which control fits?",
      "choices": [
        {
          "label": "Create a PAR scoped to prefix q4-2026/ with AnyObjectRead and a 72-hour expiration",
          "next": "q2",
          "verdict": "best",
          "outcome": "Scoped temporary access without IAM accounts",
          "explain": "A prefix-scoped PAR grants temporary read access without IAM users or public bucket exposure."
        },
        {
          "label": "Change bucket public-access-type to ObjectRead for 72 hours",
          "verdict": "avoid",
          "outcome": "Exposes the entire bucket publicly",
          "explain": "Public bucket access exposes every prefix on the internet instead of scoping to one partner."
        },
        {
          "label": "Create a 72-hour Retention Rule on the bucket",
          "verdict": "avoid",
          "outcome": "Wrong feature",
          "explain": "Retention rules block deletion and modification; they do not grant external read access."
        }
      ]
    },
    "q2": {
      "prompt": "Ticket 2: Compliance requires 7-year WORM immutability even against tenancy admins, plus replicating both existing and new objects to Phoenix. What satisfies both?",
      "choices": [
        {
          "label": "Enable a locked 7-year time-bound Retention Rule, create a replication policy to Phoenix, and copy existing objects separately",
          "verdict": "best",
          "outcome": "Immutable WORM compliance plus complete DR copy",
          "explain": "A locked Retention Rule enforces irreversible WORM protection after 14 days, and manual copy covers pre-policy objects."
        },
        {
          "label": "Enable Object Versioning, a 7-year lifecycle rule, and a replication policy",
          "verdict": "avoid",
          "outcome": "Admins can still delete versions and pre-existing objects are missed",
          "explain": "Versioning does not block admin version deletes, and replication does not backfill pre-existing objects."
        },
        {
          "label": "Create a replication policy and wait for existing objects to sync automatically",
          "verdict": "avoid",
          "outcome": "Pre-existing objects are not replicated",
          "explain": "Object Storage Replication applies only to writes and deletes performed after policy creation."
        }
      ]
    }
  }
}
```

:::warning Common Object Storage security and governance traps
- **Expecting Object Replication to backfill older objects**: Replication starts from the moment the policy is created. Copy older objects using `oci os object bulk-copy` or custom scripts.
- **Writing to a replication destination bucket**: Destination buckets become read-only while targeted by a replication policy.
- **Assuming Object Versioning prevents admin deletion**: Any principal with permission to delete specific version IDs can purge history unless a locked Retention Rule protects the bucket.
- **Locking a Retention Rule without testing**: After the 14-day lock window passes, locked rules cannot be deleted or shortened even by Oracle Support.
:::

:::exam-lens Mapping governance requirements on 1Z0-1072-26
Remember these crisp distinctions for `oci-3.2` questions:
- **External access without IAM credentials** -> Pre-Authenticated Request (PAR) with object/prefix/bucket scope and mandatory expiry.
- **Automatic cleanup of failed multipart uploads or aged versions** -> Object Lifecycle Management (`ABORT` for multipart uploads, `DELETE` or `ARCHIVE` for objects/versions).
- **WORM immutability blocking even tenancy admins** -> Locked Retention Rule (time-bound or indefinite; 14-day delay before permanent lock).
- **Asynchronous multi-region bucket copy** -> Replication policy (read-only destination, no chaining, new objects only).
:::
