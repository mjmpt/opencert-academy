---
id: pca-l-2.2
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.2]
lang: en
title: "Configuring storage systems: allocation, access, transfer and lifecycle"
summary: "How to configure Cloud Storage, Persistent Disk, Filestore and databases for capacity, performance, access control, data transfer, retention and lifecycle, with uniform bucket-level access, signed URLs, Storage Transfer Service and lifecycle rules."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/lifecycle
    title: "Object Lifecycle Management (Cloud Storage)"
    checked: 2026-11-24
    expect: ["lifecycle"]
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Cloud Storage storage classes"
    checked: 2026-11-24
    expect: ["nearline", "coldline"]
  - url: https://cloud.google.com/filestore/docs/overview
    title: "Filestore overview"
    checked: 2026-11-24
    expect: ["filestore"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview"
    checked: 2026-11-24
    expect: ["cloud sql"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Archive bill drops sharply after adding Cloud Storage lifecycle rules
A genomics research institute generates 40 TB of sequencing data per week. Raw files must be processed within days, kept for three years for reproducibility, and then deleted unless a project marks them for long-term retention. Researchers in partner universities need temporary access to specific datasets. The analysis cluster needs a shared POSIX file system, and the sample-tracking database must grow with the lab. The architect must configure storage that meets performance, access, transfer and retention needs at a reasonable cost.
:::

## Configure Cloud Storage classes, uniform IAM, transfers, and lifecycle

### Cloud Storage configuration

- **Location**: regional (lowest latency to compute in one region, data residency), dual-region (two specific regions, with optional turbo replication for a fast replication objective), multi-region (broad geographic redundancy).
- **Default storage class**: Standard, Nearline, Coldline or Archive; objects can have their own classes. **Autoclass** moves objects between classes automatically based on access.
- **Access control**: use **uniform bucket-level access** so IAM alone controls access (no per-object ACLs), grant roles at bucket level to groups and service accounts, and use **signed URLs** for temporary access to individual objects by people without Google accounts.
- **Encryption**: Google-managed keys by default; **customer-managed encryption keys (CMEK)** in Cloud KMS when policy requires key control.
- **Protection**: object versioning, soft delete, retention policies and bucket lock.

### Lifecycle management

**Object Lifecycle Management** rules act on objects by conditions such as age, storage class, number of newer versions or custom time, with actions to **delete** or **set storage class**. Example: move to Nearline after 30 days, Coldline after 90, delete after three years. Remember the **minimum storage durations** (30, 90, 365 days for Nearline, Coldline, Archive) and retrieval charges when designing rules.

### Block and file storage

- **Persistent Disk and Hyperdisk** for VM disks: choose type for performance (balanced, SSD, extreme or Hyperdisk with provisioned IOPS and throughput), zonal or regional for availability, snapshot schedules for backup.
- **Filestore** for managed NFS: tiers differ in capacity, performance and availability (including regional and enterprise options); size the share for both capacity and throughput, because performance scales with capacity in some tiers.

### Databases

Configure for growth and protection: Cloud SQL with automatic storage increase, high availability, backups, maintenance windows and private IP; Spanner with autoscaling of compute capacity; Bigtable with autoscaling nodes. Plan **data growth** by measuring weekly growth and projecting 12 to 36 months.

### Data transfer

| Situation | Tool |
|---|---|
| Copy from other clouds, HTTP sources or between buckets, scheduled | Storage Transfer Service |
| Large on-premises file systems over the network | Storage Transfer Service with on-premises agents |
| Huge volumes with limited bandwidth or tight deadlines | Transfer Appliance (offline device) |
| Ad hoc copies | `gcloud storage cp` or `rsync` |
| Database replication | Database Migration Service, Datastream |

Estimate time: 100 TB over a 1 Gbps link at full use takes more than nine days, so large moves need either more bandwidth or Transfer Appliance.

### Latency and placement

Keep compute and data in the same region to avoid inter-region latency and egress cost. If partners in other regions read the same data, consider dual-region or caching rather than copying it everywhere.

### Choosing a storage location for compute and users

Location choices balance four factors. **Latency** favors storing data in the same region as the compute that reads it. **Availability** favors dual-region or multi-region locations, which keep data available if one region has problems. **Residency** may require a specific country or region and rule out multi-regions that span other countries. **Cost** differs by location: multi-region storage costs more per gigabyte, and reading data from another region or continent adds network charges. Write down which factor decides each bucket's location, because it is a frequent source of later confusion.

## Control retention, versioning, and cross-region durability

The institute's configuration:

1. **Raw data bucket** `seq-raw-ew4` in `europe-west4` (same region as the compute cluster), uniform bucket-level access, CMEK, Autoclass disabled because access patterns are predictable.
2. **Lifecycle rules**:

```json
{
  "rule": [
    {"action": {"type": "SetStorageClass", "storageClass": "NEARLINE"},
     "condition": {"age": 30, "matchesStorageClass": ["STANDARD"]}},
    {"action": {"type": "SetStorageClass", "storageClass": "ARCHIVE"},
     "condition": {"age": 180, "matchesStorageClass": ["NEARLINE"]}},
    {"action": {"type": "Delete"},
     "condition": {"age": 1095}}
  ]
}
```

Projects that need long-term retention copy data to a separate bucket with a retention policy and bucket lock, so the delete rule does not apply there.

3. **Partner access**: short-lived **signed URLs** (valid 7 days) for specific datasets, created by a service that checks the data sharing agreement.

```bash
gcloud storage sign-url gs://seq-raw-ew4/project-17/run-0412.bam \
  --duration=7d --private-key-file=signer-key.json
```

A better long-term option is granting partner Google identities read access to a curated bucket, which avoids distributing URLs.

4. **Shared file system**: Filestore for the cluster's working data, sized for throughput.
5. **Sample database**: Cloud SQL for PostgreSQL with automatic storage increase, HA and daily backups.
6. **Ingest**: sequencers write to a local server; Storage Transfer Service agents copy new runs to the bucket every hour.

Monthly storage cost is about 45 percent lower than keeping everything in Standard, and nothing is deleted without a rule anyone can read.

### Signed URLs versus IAM

Signed URLs are convenient for people without Google identities but are bearer tokens: anyone with the link can use it until it expires. Prefer IAM grants to known identities where possible, keep signed URL durations short, and log their creation.

Enable Uniform Bucket-Level Access on new buckets so IAM policies govern permissions consistently without conflicting legacy object ACLs.

:::predict Which Cloud Storage class offers the lowest storage price for data accessed less than once a year?
Archive storage provides the lowest at-rest cost for infrequent regulatory archives, balanced by higher retrieval and early-deletion charges.
:::

:::warning Avoid placing frequently read hot objects into Coldline or Archive tiers
- **Lifecycle rules that move data to Archive and then read it often.** Retrieval charges and minimum durations add up. Match classes to real access.
- **Fine-grained ACLs on thousands of objects.** They are hard to audit. Use uniform bucket-level access.
- **Long-lived signed URLs.** They act as passwords. Keep them short and prefer IAM.
- **Compute in a different region from data.** Latency and egress costs grow. Co-locate.
- **Underestimating transfer time.** Calculate and choose Transfer Appliance when needed.
- **Fixed database storage.** Enable automatic storage increase or plan capacity.

- **No owner for each bucket.** Orphaned buckets keep data and cost forever. Label buckets with owner and purpose, and review them.
:::

:::exam-lens Tune storage classes, lifecycle transitions, and access uniformity
- Configure Cloud Storage location, classes, Autoclass, uniform access, CMEK and protection features.
- Write lifecycle rules with minimum storage durations in mind.
- Choose Persistent Disk, Hyperdisk or Filestore configurations for performance.
- Choose transfer tools: Storage Transfer Service, Transfer Appliance, gcloud storage.
- Plan data growth, retention and placement.

Key takeaways:

- Configure buckets with the right location, class, access model and encryption.
- Lifecycle rules move and delete data automatically; mind minimum durations.
- Persistent Disk, Hyperdisk and Filestore serve VM and shared file needs.
- Transfer tools depend on volume, bandwidth and deadline.
- Keep data near compute and plan for growth.
:::
