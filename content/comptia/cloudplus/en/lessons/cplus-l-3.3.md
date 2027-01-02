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
  - url: https://learn.microsoft.com/en-us/azure/backup/backup-create-rs-vault
    title: "Create and configure Recovery Services vaults (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "if you use azure as a primary backup storage endpoint, continue to use the default geo-redundant storage (grs)"
      - "if you don't use azure as a primary backup storage endpoint, choose locally redundant storage (lrs) to reduce storage costs."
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

A research assistant at Northgate University Lab runs a cleanup script against the wrong directory at 14:00 on a Friday and deletes four years of instrument readings. The last successful nightly backup finished at 02:00 that morning. The restore response starts at 15:00 and completes at 00:10 the next day after replaying a full backup and five incrementals. The department's grant agreement sets an RTO of four hours, measured from the 14:00 incident, not from the later start of the restore. The review asks two questions: how far did the recovery miss its target, and when did anyone last restore from this chain?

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

The differential scheme stores 400 GB more in that week. In exchange, the Friday restore reads two objects instead of six. In the measured example, that reduces restore work from 9 hours 10 minutes to 3 hours 20 minutes. With the one-hour response delay, total outage is still 4 hours 20 minutes, so the four-hour RTO remains unmet.

## RPO picks the schedule, RTO picks the recovery method

Two terms carry most of the decision. The recovery point objective is the volume of data loss a business can accept, expressed as time. The recovery time objective is the longest acceptable time from an incident until business operations are restored. The first target sets how often you must protect the data. The second sets the deadline the recovery plan must meet. Recovery design and restore testing show whether the selected method can meet that deadline.

```text
instrument_table:
  measured_data_set        = 800 GB
  current_schedule         = full Sunday 02:00, incremental 02:00 daily
  incident_time           = Friday 14:00
  restore_response_start  = Friday 15:00
  restore_complete        = Saturday 00:10
  response_delay          = 1 h
  measured_restore        = 9 h 10 min (15:00 to 00:10)
  total_outage             = 10 h 10 min (14:00 to 00:10)
  rto                      = 4 h
  over_target              = 10 h 10 min minus 4 h = 6 h 10 min

  last_successful_backup  = Friday 02:00
  rpo_target               = 1 h
  data_age_at_incident     = 12 h
  rpo_overrun              = 12 h minus 1 h = 11 h
```

The restore chain misses the RTO by 6 hours 10 minutes when the clock starts at the incident. The measured restore itself takes 9 hours 10 minutes, but that is not the whole outage because response begins one hour after the deletion. The last successful backup is 12 hours old at the incident, so it also misses the one-hour RPO by 11 hours. The differential scheme shortens the chain, but it does not repair the response delay or change how often data is protected.

```oca-lab
{
  "id": "cplus-l-3.3-recovery-timeline",
  "type": "branch",
  "title": "Measure the recovery timeline",
  "prompt": "Separate response delay from restore time, then compare the incident timeline with the RTO.",
  "start": "timeline",
  "nodes": {
    "timeline": {
      "prompt": "An incident starts Friday at 14:00. Restore response begins at 15:00 and completes Saturday at 00:10. The RTO is 4 hours from incident start. How should the result be recorded?",
      "choices": [
        {
          "label": "Restore duration is 9 hours 10 minutes; total outage is 10 hours 10 minutes, exceeding RTO by 6 hours 10 minutes.",
          "next": "improve",
          "verdict": "best",
          "outcome": "The response delay and restore duration are both counted.",
          "explain": "15:00 to 00:10 is 9 hours 10 minutes. The incident began at 14:00, so the total outage is 10 hours 10 minutes, 6 hours 10 minutes beyond the four-hour target."
        },
        {
          "label": "The RTO is met because the restore takes 9 hours 10 minutes after the recovery team starts work.",
          "verdict": "avoid",
          "outcome": "The elapsed time is compared with the wrong start point.",
          "explain": "The RTO clock starts at the incident, not at the later restore start. The actual elapsed outage is 10 hours 10 minutes."
        }
      ]
    },
    "improve": {
      "prompt": "A tested differential chain reduces restore work to 3 hours 20 minutes, but response still begins one hour after the incident. The RTO remains 4 hours from incident start. What follows?",
      "choices": [
        {
          "label": "Total outage is 4 hours 20 minutes, still 20 minutes over target; reduce response delay or restore duration and retest.",
          "verdict": "best",
          "outcome": "The revised method is closer but still fails the RTO.",
          "explain": "One hour of response delay plus 3 hours 20 minutes of restore time equals 4 hours 20 minutes. The plan needs at least 20 minutes of improvement and a measured retest."
        },
        {
          "label": "The RTO is met because the differential restore alone finishes in 3 hours 20 minutes.",
          "verdict": "avoid",
          "outcome": "The response time is omitted from the outage measurement.",
          "explain": "The target starts when the incident begins. The one-hour delay counts, making total outage 4 hours 20 minutes."
        }
      ]
    }
  }
}
```

Schedules and retention belong in a policy: Azure Backup defines them in a backup policy, and AWS Backup applies backup plans by tag, so a resource added on a Thursday is covered on Friday.

## Where the copy lives and who can delete it

A backup on the same array as the production data is a copy, not a backup. The architecture page in the source set draws the same line: a backup is a copy stored separately from the primary system, so that loss or corruption on the primary does not take it with it. In cloud terms that means a separate storage account or vault, usually in a separate region.

Replication choices decide how far away the copy is. Azure Backup offers several vault redundancy options. When Azure is the primary backup storage endpoint, the documented default is geo-redundant storage (GRS). If Azure is not the primary endpoint, Microsoft recommends locally redundant storage (LRS) to reduce storage cost. If the requirement is data availability without downtime in a region while guaranteeing data residency, the vault can use zone-redundant storage (ZRS). Choose the option against the recovery scope and residency requirement, rather than treating GRS as the default for every deployment. AWS Backup can copy a backup to other regions on demand or as part of a scheduled plan, and supports cross-account management so one policy covers every account in an organization.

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

This objective turns on matching a backup type to a recovery requirement rather than ranking the types. Decide from the chain: a full backup restores alone, a differential needs the last full, and an incremental needs the full plus every increment since it. The recovery time objective is the deadline from incident to restored operations. It does not set a fixed number of objects in a restore chain. The chain is one factor that affects whether the tested recovery can meet the deadline. The common wrong turn is answering that incremental backups restore faster than differentials, or that a differential resets after each run; it resets only after a full. A second wrong turn is treating a snapshot in the same region as a complete answer, when the vault copy is what survives deletion.

:::

:::warning The vault the administrator can empty

A team stores backups in a vault inside the same subscription as production, with the same administrator group holding delete rights. When a credential is stolen, the attacker deletes the virtual machines and then the vault, and the restore chain disappears in one afternoon. Move the vault to a separate account or subscription, enable vault lock or immutable backup so retention cannot be shortened, and turn on soft delete. Then test that the production administrator cannot delete a recovery point.

:::

## Back to the lab dataset

The lab moves to a differential scheme on weekdays, and a tested restore now takes 3 hours 20 minutes. The team still waits one hour after the incident before starting recovery. Total outage is therefore 4 hours 20 minutes, 20 minutes beyond the four-hour RTO. They must shorten the response delay or the restore and retest. The instrument results table also gets transaction log backups at a shorter interval so the worst case loss falls inside the one-hour RPO. The rest of the share stays on the nightly schedule.

Two things are written into the grant report. The first is a restore test on the first Tuesday of each quarter, with the elapsed time and the checksum result recorded. The second is a note that the Friday morning readings were never recoverable, because no backup type restores a change that was never captured.
