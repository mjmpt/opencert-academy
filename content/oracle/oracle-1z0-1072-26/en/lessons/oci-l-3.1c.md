---
id: oci-l-3.1c
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-3.1]
lang: en
title: "Block volume backups, clones, volume groups, and cross-region replication"
summary: "Protect OCI block and boot volumes with incremental and full backups, instant clones, crash-consistent volume groups, and asynchronous cross-region replication."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Block/Concepts/blockvolumebackups.htm
    title: "Block Volume Backups (Oracle)"
    checked: 2026-12-30
    expect: ["Block Volume Backups"]
  - url: https://docs.oracle.com/iaas/Content/Block/Tasks/cloningavolume.htm
    title: "Cloning a Block Volume (Oracle)"
    checked: 2026-12-30
    expect: ["Cloning a Block Volume"]
  - url: https://docs.oracle.com/iaas/Content/Block/Concepts/volumegroups.htm
    title: "Working with Volume Groups (Oracle)"
    checked: 2026-12-30
    expect: ["Working with Volume Groups"]
  - url: https://docs.oracle.com/iaas/Content/Block/Concepts/volumereplication.htm
    title: "Block Volume Replication (Oracle)"
    checked: 2026-12-30
    expect: ["Block Volume Replication"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Architecture Review: Multi-Volume ERP Recovery and Cross-Region DR
An enterprise ERP cluster runs on three compute instances in US East (Ashburn) AD-1. One node attaches a boot volume plus four block volumes holding database data files, redo logs, indexes, and archive logs. Yesterday, an application upgrade corrupted the database, and restoring individual volumes from separate timestamps left the redo logs out of sync with the data files. The operations director also wants automated nightly backups retained for 90 days, fast clones for staging tests, and a standby copy in US West (Phoenix) that meets a regional disaster recovery target.
:::

## Block volume backups: full, incremental, and policy-based

A **block volume backup** (or boot volume backup) creates a point-in-time copy of a volume and stores it durably in **OCI Object Storage**, independent of the availability domain where the source volume runs. Because backups reside in regional Object Storage, you can restore a backup to **any availability domain in the same region**, or copy a backup to another region for disaster recovery or migration.

OCI supports two backup types:

- **Full backup**: Copies all written data blocks from the volume into Object Storage. Creating a full backup takes longer and stores a complete baseline.
- **Incremental backup**: Captures only the blocks that changed since the immediately preceding backup. The very first incremental backup of a volume captures all written blocks (acting as the initial baseline), and subsequent incremental backups store only deltas.

OCI **backup policies** automate scheduled full and incremental backups with configurable retention periods. You can attach one of three **Oracle-defined backup policies** (Bronze, Silver, or Gold) or create **user-defined backup policies** with custom cron schedules and retention windows:

- **Bronze**: Monthly incremental backups retained for 12 months, plus a yearly full backup retained for 5 years.
- **Silver**: Weekly incremental backups retained for 4 weeks, monthly incremental backups for 12 months, and a yearly full backup for 5 years.
- **Gold**: Daily incremental backups retained for 7 days, weekly incremental backups for 4 weeks, monthly incremental backups for 12 months, and a yearly full backup for 5 years.

You can take backups while the volume is attached and running (online backup), though for strict filesystem consistency on busy databases, flushing OS buffers or freezing the filesystem before triggering the backup avoids partial in-flight transactions. Restoring a backup always creates a **new** block volume or boot volume; it does not overwrite an existing attached volume in place.

```bash
# Create an on-demand incremental backup
oci bv backup create \
  --volume-id ocid1.volume.oc1.iad.exampleerpdata \
  --type INCREMENTAL \
  --display-name erp-data-pre-upgrade

# Assign the Oracle-defined Gold backup policy to a volume
oci bv volume-backup-policy-assignment create \
  --asset-id ocid1.volume.oc1.iad.exampleerpdata \
  --policy-id ocid1.volumebackuppolicy.oc1..goldpolicyexample
```

## Clones versus backups for fast provisioning

A **volume clone** creates an exact, independent copy of a block volume or boot volume directly within the **same availability domain**, without waiting for data to round-trip through Object Storage. You can clone an attached or detached volume, and the cloned volume becomes `AVAILABLE` for attachment almost immediately while background data hydration completes.

| Feature | Block volume backup | Block volume clone |
|---|---|---|
| Storage location | Stored in regional Object Storage | Stored in the Block Volume service within the same AD |
| Availability domain portability | Restore to any AD in the region | Same AD only (source and clone share an AD) |
| Cross-region copy | Supported (`oci bv backup copy`) | Not direct; use cross-region replication or backup copy |
| Provisioning speed | Slower (must hydrate from Object Storage on restore) | Near-instant; usable immediately while hydrating |
| Best use case | Scheduled retention, AD migration, regional backup | Rapid dev/test environments, pre-patch rollback copies |

:::predict Predict before checking: a developer in US Ashburn AD-1 needs an immediate writable copy of a 4 TB production volume to test a schema migration in AD-1, while a DR engineer needs a copy in AD-2. Which operation fits each engineer?
The developer in AD-1 should use a **clone** (`oci bv volume create --source-volume-id`) because clones stay in AD-1 and become usable almost immediately. The DR engineer moving to AD-2 must restore a **backup** into AD-2, because direct clones cannot cross availability domains.
:::

## Volume groups for crash-consistent multi-volume protection

Enterprise applications and databases frequently stripe data across multiple block volumes or separate data, redo logs, and the OS boot volume. Taking individual backups one volume at a time produces timestamps that differ by seconds or minutes, causing database recovery failures when redo logs and data files disagree.

An OCI **volume group** bundles up to **32 volumes** (any combination of block volumes and boot volumes in the **same availability domain**, up to **128 TB** combined size) into a single logical unit.

When you back up or clone a volume group:

- **Crash-consistent coordination**: OCI snapshots all member volumes at the exact same point in time, guaranteeing crash consistency across every disk in the group as if power were pulled simultaneously.
- **Volume group backups**: Create synchronized backups for all member volumes and let you restore the entire group of volumes together into any AD in the region (or copy the volume group backup to another region).
- **Volume group clones**: Clone all member volumes together in one operation in the same AD, ideal for spinning up a consistent multi-disk staging copy of a database server.
- **Volume group policies**: Attach a single backup policy to the volume group rather than managing separate policies on 10 or 20 individual disks.

```bash
# Create a crash-consistent backup of a volume group
oci bv volume-group-backup create \
  --volume-group-id ocid1.volumegroup.oc1.iad.exampleerpgrp \
  --type INCREMENTAL \
  --display-name erp-grp-nightly

# Clone the entire volume group in the same AD for staging
oci bv volume-group create \
  --compartment-id ocid1.compartment.oc1..examplestaging \
  --availability-domain Uocm:US-ASHBURN-AD-1 \
  --source-details '{"type":"volumeGroupId","volumeGroupId":"ocid1.volumegroup.oc1.iad.exampleerpgrp"}' \
  --display-name erp-staging-clone
```

## Cross-region and cross-AD asynchronous replication

While backup copy (`oci bv backup copy`) transfers point-in-time backups on demand or via scheduled policies, **Block Volume Replication** provides continuous, **asynchronous** replication of live block volumes, boot volumes, or entire volume groups to a destination **availability domain** (cross-AD in the same region) or a destination **region** (cross-region).

How Block Volume Replication works:

1. **Enable replication on the source**: You specify a destination region and destination AD on an existing volume or volume group (`--block-volume-replicas` or `--volume-group-replicas`).
2. **Replica creation**: OCI automatically provisions a **block volume replica** (or volume group replica) in the target AD/region. While replication is active, the replica is **read-only / unattachable** in the target until you activate it.
3. **Continuous delta transfer**: OCI tracks changed blocks on the source and asynchronously copies deltas to the replica, typically achieving an RPO well under an hour depending on change rate and distance.
4. **Activation for DR failover or drill**: During a disaster or DR test, you **activate** the replica in the target region (`oci bv volume create` referencing the `blockVolumeReplicaId`). Activation promotes the replica into a standalone, writable block volume (or volume group) ready to attach to compute instances in the target AD.

| Protection mechanism | Scope | RPO characteristic | Target state before failover | Typical use case |
|---|---|---|---|---|
| Automated backup policy + cross-region backup copy | Point-in-time backups | Scheduled (hourly/daily/weekly) | Stored in Object Storage; requires restore to create volume | Long-term compliance retention and scheduled DR copies |
| Block Volume Replication | Continuous volume or volume group | Continuous asynchronous deltas | Pre-provisioned replica volume in target AD/region | Low-RTO/low-RPO regional or cross-AD disaster recovery |
| Volume clone | Same AD only | Instant point-in-time | Immediately writable volume in source AD | Fast test/dev refreshes and pre-change snapshots |

:::warning Replication and backup caveats
- **Activating a replica breaks the replication link**: Once you activate a replica to create a writable volume in the destination region, that promoted volume becomes independent. Re-establishing protection after failover requires configuring replication in the reverse direction back to the primary region.
- **Volume group membership alignment**: Every volume inside a volume group must reside in the same AD. If you add a new disk to an ERP node, add it to the volume group immediately so backups, clones, and group replication stay complete.
- **Encryption key accessibility across regions**: When copying encrypted backups or replicating volumes with customer-managed Vault keys to another region, verify that the destination region has an authorized Vault master key or specify a target `--kms-key-id` as required.
:::

:::exam-lens Choosing the right Block Storage protection tool on 1Z0-1072-26
Map exam keywords directly to the matching Block Volume feature:
- **"Crash-consistent backup across OS disk and multiple data disks"** -> Volume Group backup.
- **"Immediate writable copy in the same AD"** -> Block Volume clone (or Volume Group clone).
- **"Move or recover a single volume to a different AD in the same region"** -> Restore a backup into the target AD, or use cross-AD Block Volume Replication.
- **"Continuous asynchronous DR copy in a remote region with fast activation"** -> Cross-region Block Volume Replication (or Volume Group Replication).
- **"Retain daily, weekly, monthly, and yearly backups automatically"** -> Oracle-defined Gold backup policy (or custom user-defined policy).
:::
