---
id: oci-l-3.2
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-3.2]
lang: en
title: "OCI Object Storage architecture: namespaces, buckets, storage tiers, auto-tiering, and multipart uploads"
summary: "Organize OCI Object Storage namespaces and buckets, select Standard, Infrequent Access, or Archive tiers, configure auto-tiering, and upload large files with multipart uploads."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Object/Concepts/objectstorageoverview.htm
    title: "Overview of Object Storage (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Object Storage"]
  - url: https://docs.oracle.com/iaas/Content/Object/Concepts/understandingstoragetiers.htm
    title: "Object Storage Storage Tiers (Oracle)"
    checked: 2026-12-30
    expect: ["Object Storage Storage Tiers"]
  - url: https://docs.oracle.com/iaas/Content/Object/Tasks/usingmultipartuploads.htm
    title: "Object Storage Multipart Uploads (Oracle)"
    checked: 2026-12-30
    expect: ["Object Storage Multipart Uploads"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Storage Design Ticket: Media Pipeline Uploads and Compliance Cold Archive
A broadcasting team uploads 200 GB video masters into US East (Ashburn) every week. Active masters are downloaded frequently for 20 days, accessed sporadically over the next four months, and then held for seven years to satisfy audit rules. Single-stream uploads have timed out on 80 GB files, and storing everything in the Standard tier is inflating monthly storage bills. You need a bucket architecture that handles large uploads reliably and aligns each phase of the media lifecycle with the right OCI Object Storage tier.
:::

## Namespaces, compartments, and regional buckets

OCI Object Storage is an internet-scale, high-durability storage platform for unstructured data of any content type, including logs, backups, database exports, media files, and data lake tables. Unlike Block Volume (which is scoped to a single availability domain), Object Storage is a **regional service** that replicates data across multiple availability domains (or multiple fault domains in single-AD regions) automatically with strong read-after-write consistency.

Every OCI tenancy is assigned one unique, immutable **Object Storage namespace** at creation. The namespace spans all regions in the tenancy and serves as the top-level container for all buckets. Within a region, you create **buckets** inside a specific compartment.

Key structural rules for namespaces and buckets:

- **Global bucket uniqueness within a namespace**: A bucket name must be unique within your tenancy's namespace and region, though another tenancy's namespace can use the same bucket name.
- **Compartment placement**: A bucket belongs to one compartment for IAM policy boundaries, and you can move a bucket between compartments after creation without moving its objects.
- **Flat object hierarchy**: Objects live directly inside buckets identified by a key name. Forward slashes in object names (such as `2026/12/master.mov`) create logical prefixes for console navigation and CLI filtering, not true filesystem directories.
- **Object size limits**: A single standard `PutObject` API call uploads objects up to **50 GiB**. Using **multipart uploads**, a single object can scale up to **10 TiB**.

To check your tenancy's Object Storage namespace and create a bucket in a specific tier via OCI CLI:

```bash
oci os ns get

oci os bucket create \
  --compartment-id ocid1.compartment.oc1..examplemedia \
  --name media-masters-iad \
  --storage-tier Standard \
  --public-access-type NoPublicAccess
```

:::predict Predict before checking: an engineer tries to create a bucket named `backups` in US West (Phoenix) after another department created a bucket named `backups` in US East (Ashburn) inside the same tenancy. Does the creation succeed?
Yes. Within a single tenancy namespace, bucket names must be unique per region. A different region in the same tenancy can reuse the name `backups`, though keeping globally descriptive names avoids confusion in scripts.
:::

## Storage tiers: Standard, Infrequent Access, and Archive

Every bucket has a default storage tier assigned at creation (`Standard` or `Archive`), while individual objects inside a Standard bucket can live in `Standard` or `InfrequentAccess` (or transition to `Archive` through lifecycle rules). You cannot change a bucket's default tier from Standard to Archive or vice versa after creation, though individual objects can move across tiers.

| Storage tier | Access pattern | Availability and retrieval delay | Minimum retention | Retrieval charges |
|---|---|---|---|---|
| Standard | Frequently accessed hot data | Immediate access | None | None |
| Infrequent Access | Cooler data accessed rarely but needed immediately | Immediate access | 31 days | Per-GiB data retrieval fee |
| Archive | Long-term cold retention and compliance archives | Offline; requires `restore` (up to 1 hour) before read | 90 days | None for restore (storage bills continue) |

Understanding the operational rules of **Infrequent Access** and **Archive** prevents billing surprises and failed application reads:

- **Infrequent Access**: Data remains online for immediate GET requests without a restore step, making it useful for monthly reports or recent backups that cannot wait an hour for retrieval. However, OCI enforces a **31-day minimum retention period** and charges a **data retrieval fee** per GiB read. Deleting or overwriting an object before 31 days triggers a prorated early deletion charge for the remaining days.
- **Archive**: Built for long-term backups and regulatory records read rarely or never. Objects in Archive cannot be read directly with a GET request; you must submit a **restore** request first. Restoration takes up to **1 hour** (Time-to-First-Byte). Once restored, the object remains readable in a temporary restored state for **24 hours** by default (configurable from 1 hour up to **240 hours**), after which it returns to archived status. Archive enforces a **90-day minimum retention period**; deleting or overwriting an archived object early incurs a prorated charge for the remainder of the 90 days.

```bash
# Restore an archived object for 48 hours before reading
oci os object restore \
  --namespace-name examplens \
  --bucket-name media-archive-iad \
  --name 2025/q4/audit-export.tar.gz \
  --hours 48

# Check restore status before attempting download
oci os object head \
  --namespace-name examplens \
  --bucket-name media-archive-iad \
  --name 2025/q4/audit-export.tar.gz
```

## Auto-tiering between Standard and Infrequent Access

Many teams know their data cools over time, but access patterns vary per file and writing fixed lifecycle age rules is guesswork. **Auto-Tiering** solves this for buckets created in the **Standard** tier by monitoring object access patterns automatically.

When you enable Auto-Tiering on a bucket:

1. **Automatic demotion**: Objects larger than **1 MiB** in the Standard tier that have not been accessed for a period determined by OCI are automatically moved to the **Infrequent Access** tier to reduce storage costs.
2. **Automatic promotion**: When a demoted object is read, Auto-Tiering moves it back to **Standard** so subsequent reads incur no Infrequent Access retrieval charges and benefit from Standard access behavior.
3. **Small-object exclusion**: Objects smaller than **1 MiB** remain in the Standard tier because moving tiny files adds overhead without meaningful savings.
4. **No Archive transition**: Auto-Tiering manages only **Standard** and **Infrequent Access**. To move cold objects into **Archive**, pair Auto-Tiering with **Object Lifecycle Management** rules.

```bash
oci os bucket update \
  --namespace-name examplens \
  --bucket-name media-masters-iad \
  --auto-tiering InfrequentAccess
```

## Multipart uploads for large objects and throughput

Uploading a 200 GB video file in one HTTP PUT fails whenever a temporary network drop resets the connection, and standard `PutObject` rejects objects larger than **50 GiB**. **Multipart upload** splits a large object into smaller independent parts, uploads them in parallel, and commits them atomically into a single object up to **10 TiB**.

Key multipart upload mechanics and limits:

- **Maximum object size**: **10 TiB** via multipart upload (versus 50 GiB for single-part `PutObject`).
- **Part limits**: Up to **10,000 parts** per object, with each individual part up to **50 GiB** (and minimum 10 MiB for all parts except the final part when using the S3-compatible or native API thresholds).
- **Parallelism and retry resilience**: Uploading parts concurrently saturates available network bandwidth. If one part fails mid-transfer, only that single part retries rather than restarting the entire 200 GB transfer.
- **Atomic visibility**: Until the final `CommitMultipartUpload` call completes, the partial upload is invisible to readers and does not overwrite any existing object at the target key.

The OCI CLI `oci os object put` command automatically switches to multipart upload when a file exceeds the multipart threshold (default 128 MiB), or you can control part size and parallelism explicitly:

```bash
oci os object put \
  --namespace-name examplens \
  --bucket-name media-masters-iad \
  --file /mnt/staging/master-2026-12.mov \
  --name 2026/12/master-2026-12.mov \
  --part-size 128 \
  --parallel-upload-count 8
```

:::warning Uncommitted multipart uploads still consume billed storage
If a client script crashes or cancels halfway through a multipart upload without calling `abort`, the already-uploaded parts remain stored in the bucket as **uncommitted multipart uploads** and continue accruing storage charges. Always configure an **Object Lifecycle Management** rule to abort and delete uncommitted multipart uploads after a short window (such as 7 days).
:::

:::exam-lens Recognizing Object Storage tier and upload choices on 1Z0-1072-26
Watch for four high-frequency cues on `oci-3.2` questions:
1. **Immediate access needed for rarely read large files (no 1-hour wait)**: Choose **Infrequent Access** (or **Auto-Tiering**), never Archive.
2. **Long-term cold storage tolerating up to 1-hour restore delay**: Choose **Archive** and remember the **90-day** minimum retention and **24-hour** default restore window (up to 240 hours).
3. **Unknown or changing access patterns across Standard and Infrequent Access**: Enable **Auto-Tiering** (applies to objects > 1 MiB; does not move objects to Archive).
4. **Files larger than 50 GiB or unreliable networks**: Use **Multipart Upload** (supports objects up to 10 TiB across up to 10,000 parts) and clean up stalled uploads via lifecycle rules.
:::
