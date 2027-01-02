---
id: cplus-l-3.3
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-3.3]
lang: en
title: "Full, incremental and differential backups with a restore you tested"
summary: "Compares full, incremental and differential backups by their restore chains, shows how RPO and RTO set the schedule and the recovery method, and covers the vault controls and restore tests that make a backup usable."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup (AWS)"
    checked: 2027-01-02
    expect:
      - "policy-based backup with aws backup, you can create backup policies known as backup plans ."
      - "you deploy a backup appliance in your environment and manage those backups from the same console, backup plans, and vaults that you use for your aws resources."
  - url: https://learn.microsoft.com/en-us/azure/backup/backup-overview
    title: "Azure Backup overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "stores recovery points : store backup data in a secured vault, which maintains recovery points."
      - "centralized monitoring and management : azure backup provides built-in monitoring and alerting capabilities in a recovery services vault."
  - url: https://learn.microsoft.com/en-us/azure/backup/backup-azure-vms-introduction
    title: "About Azure VM backup (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "as part of the backup process, a snapshot is taken , and the data is transferred to the recovery services vault with no impact on production workloads."
      - "snapshot consistency the following table explains the different types of snapshot consistency: snapshot details recovery consideration application-consistent this is the default setting in the vm backup policy."
  - url: https://learn.microsoft.com/en-us/azure/architecture/framework/resiliency/backup-and-recovery
    title: "Backup and recovery (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "recovery time objective (rto) the maximum acceptable time to restore business operations after a disaster occurs."
      - "recovery point objective (rpo) the maximum acceptable amount of data loss measured in time, defining how much data a business can afford to lose during a disaster."
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Northgate University Lab dataset loss

A research assistant at Northgate University Lab runs a cleanup script against the wrong directory at 14:00 on a Friday and deletes four years of instrument readings. The lab backs up on Sunday nights and nightly after that, so the files exist. The restore starts at 15:00 and finishes at 00:10 the next morning, because it has to replay a full backup and five incrementals in sequence. The department has a four hour recovery target in its grant agreement, and the readings from Friday morning are gone in any case. The review asks two questions: what did the schedule promise, and when did anyone last restore from it?

:::

## Full, incremental and differential: what each one chains

A full backup copies everything selected, every time. It is the only backup that can be restored alone, and the most expensive to store and transfer.

An incremental backup copies what changed since the last backup of any kind, whether that was a full or another incremental. It is the cheapest to run and the most expensive to restore, because the restore needs the full backup plus every incremental in order.

A differential backup copies what changed since the last full backup. It grows through the week, and a restore needs only the last full and the last differential.

| Type | What it contains | Restore needs | Storage cost | Restore time | Fits |
|---|---|---|---|---|---|
| Full | Every selected block | The full backup alone | Highest per run | Longest per run, shortest chain | Weekly baseline, small data sets |
| Incremental | Changes since the previous backup of any type | Full plus every incremental in sequence | Lowest | Longest chain, most steps to verify | Daily runs on large data sets |
| Differential | Changes since the last full | Full plus the latest differential | Grows until the next full | Two objects, predictable | Daily runs with a tight recovery target |

The storage arithmetic for one week is worth doing on paper. Take an 800 GB data set that changes by 5 percent a day, with a full backup on Sunday and one backup each weekday. Five percent of 800 GB is 40 GB per day.

```text
full = 800 GB

incremental scheme (Mon to Fri, 40 GB each):
  800 + (5 x 40) = 800 + 200 = 1,000 GB stored for the week

differential scheme (Mon 40, Tue 80, Wed 120, Thu 160, Fri 200):
  800 + (40 + 80 + 120 + 160 + 200) = 800 + 600 = 1,400 GB stored for the week

extra cost of the differential scheme = 1,400 minus 1,000 = 400 GB
```

The differential scheme stores 400 GB more in that week. In exchange, the Friday restore reads two objects instead of six, which is the difference between a restore that finished at 00:10 and one that meets a four hour target.

## RPO picks the schedule, RTO picks the recovery method

Two terms carry most of the decision. The recovery point objective is the volume of data loss a business can accept, expressed as time. The recovery time objective is the longest acceptable outage between the failure and restored operations. The first one sets how often you must protect the data. The second one sets how you must be able to restore it.

```text
instrument_table:
  measured_data_set        = 800 GB
  current_schedule         = full Sunday 02:00, incremental 02:00 daily
  measured_restore_friday  = 9 h 10 min  (6 objects: full + 5 incrementals)
  rto                      = 4 h
  gap                      = 9 h 10 min minus 4 h = 5 h 10 min over target

  rpo                      = 1 h for instrument results
  worst_case_loss          = 24 h  (one nightly run)
  shortfall                = 24 h / 1 h = 24 times the allowed loss
```

Both numbers fail, and they fail for different reasons. The restore chain is too long for the four hour target, which the differential scheme addresses by cutting six objects to two. The nightly schedule cannot meet a one hour RPO whatever the backup type is, because one run a day leaves up to a day unprotected. Meeting that requirement needs transaction log backups at a shorter interval or replication of the data as it changes.

Schedules and retention belong in a policy: Azure Backup defines them in a backup policy, and AWS Backup applies backup plans by tag, so a resource added on a Thursday is covered on Friday.

## Where the copy lives and who can delete it

A backup on the same array as the production data is a copy, not a backup. The architecture page in the source set draws the same line: a backup is a copy stored separately from the primary system, so that loss or corruption on the primary does not take it with it. In cloud terms that means a separate storage account or vault, usually in a separate region.

Replication choices decide how far away the copy is. Azure Backup offers more than one replication type: local redundancy keeps three copies inside one storage scale unit in a single datacenter, while geo-redundant storage is the default and recommended option and sends the data to a second region that may be hundreds of miles distant. AWS Backup can copy a backup to other regions on demand or as part of a scheduled plan, and supports cross-account management so one policy covers every account in an organization.

Distance is not the only threat. A compromised administrator credential can delete backups reachable from the same account. Two controls address that. AWS Backup marks the content of each backup as immutable and offers vault lock, which prevents anyone, including the account owner, from deleting a backup or shortening its retention period, in a write-once-read-many model. Azure Backup provides soft delete, which keeps deleted backup data for a set window, and immutable backup, which locks recovery points against modification or deletion. Put the vault in a separate account or subscription with its own access list, and the credential that deletes production data no longer reaches the copy.

Encryption is the fourth control: Azure VM backups are stored encrypted at rest, and the keys for an encrypted guest belong under a separate access list, because a restore without the key is a pile of blocks.

## Snapshots are not backups

Virtual machine backup is often described as a snapshot, and the snapshot is only the first step. In Azure VM backup, the service captures a snapshot and then moves the data into the recovery services vault, and the documentation notes that this has no impact on production workloads. The snapshot is the point-in-time view; the vault copy survives a deleted disk.

Consistency is where the details matter. The default in the VM backup policy is application-consistent, which on Windows coordinates with the Volume Shadow Copy Service so applications flush their buffers before the snapshot. Crash-consistent is an opt-in setting and needs no agent inside the guest, which is convenient and equivalent to pulling the power cord at that instant. Linux guests produce a file-consistent backup unless pre and post scripts are supplied. A database restored from a crash-consistent copy may need recovery, and that time belongs in the RTO calculation.

Transfers are incremental per disk after the first full copy: the service reads the disk, identifies changed blocks, and moves only those, with disks processed in parallel. AWS Backup does the same for supported resource types, where the first backup is a full copy and later ones carry only changes. The page also warns that not every resource type supports incremental backups, and for those each run is a full copy with the storage cost that implies.

## Restore testing: recoverability and integrity

A backup is a claim until a restore proves it. Two tests are worth scheduling. The recoverability test asks whether the restore completes inside the target and produces a working system. The integrity test asks whether the restored data is complete and readable, usually a checksum, a row count, or a query against the restored copy.

The disaster recovery guidance in the source set describes a drill as a planned exercise that validates recovery capability under controlled conditions. A drill has a scope, a time, a rollback and a written result. Restoring one file proves the vault is readable. It does not prove that the application starts or that the restore fits four hours.

Recovery options decide what the test exercises. In-place recovery writes the backup over the existing resource: fast, cheap, and it destroys the current state, so it is a poor first attempt during an incident. Parallel recovery builds a new resource beside the old one and switches traffic when it is verified, which needs capacity and a cutover plan but keeps the old copy for comparison. Bulk recovery restores a whole workload; granular recovery restores a single file, disk or database. Azure Backup supports both whole-workload restore and single-file or folder restore, and a plan that names only the bulk case will be improvised during an incident.

:::exam-lens Type, chain, then target

This objective turns on matching a backup type to a recovery requirement rather than ranking the types. Decide from the chain: a full backup restores alone, a differential needs the last full, and an incremental needs the full plus every increment since it. Then apply the targets: RPO sets how often you back up, RTO sets how many objects a restore may read. The common wrong turn is answering that incremental backups restore faster than differentials, or that a differential resets after each run; it resets only after a full. A second wrong turn is treating a snapshot in the same region as a complete answer, when the vault copy is what survives deletion.

:::

:::warning The vault the administrator can empty

A team stores backups in a vault inside the same subscription as production, with the same administrator group holding delete rights. When a credential is stolen, the attacker deletes the virtual machines and then the vault, and the restore chain disappears in one afternoon. Move the vault to a separate account or subscription, enable vault lock or immutable backup so retention cannot be shortened, and turn on soft delete. Then test that the production administrator cannot delete a recovery point.

:::

## Back to the lab dataset

The lab moves to a differential scheme on weekdays, which cuts the Friday restore to two objects and brings the measured time to 3 hours 20 minutes, inside the four hour target. The instrument results table gets transaction log backups at a shorter interval so the worst case loss falls inside the one hour objective, and the rest of the share stays on the nightly schedule.

Two things are written into the grant report. The first is a restore test on the first Tuesday of each quarter, with the elapsed time and the checksum result recorded. The second is a note that the Friday morning readings were never recoverable, because no backup type restores a change that was never captured.
