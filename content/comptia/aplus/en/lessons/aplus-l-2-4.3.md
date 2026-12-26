---
id: aplus-l-2-4.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.3]
lang: en
title: "Workstation backup and recovery methods"
summary: "How full, incremental, differential and synthetic backups work, how the 3-2-1 rule and backup rotation protect data, how to test restores, and which tools back up Windows, macOS and cloud data."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
    title: "NIST SP 800-34 Rev. 1 Contingency Planning Guide for Federal Information Systems"
    checked: 2026-11-24
    expect: ["contingency planning"]
  - url: https://support.microsoft.com/en-us/windows/backup-and-restore-with-file-history-7bf065bf-f1ea-0a78-c1cf-7dcf51cc8bfc
    title: "Backup and restore with File History (Microsoft Support)"
    checked: 2026-11-24
    expect: ["file history"]
  - url: https://support.apple.com/guide/mac-help/back-up-your-mac-with-time-machine-mh35860/mac
    title: "Back up your Mac with Time Machine (Apple Support)"
    checked: 2026-11-24
    expect: ["time machine"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A small architecture firm lost a week of drawings when a laptop was stolen from a car. The laptop "had backups", but they were on an external drive in the same bag. Two months later, ransomware encrypted the file server, and the nightly backup to a NAS was encrypted too because the NAS share was mapped on the server. The partners ask for a backup plan that actually works. You need to choose backup types, storage locations, schedules and testing.
:::

## What you need to know

### Backup types

| Type | What is copied | Backup speed | Restore |
|---|---|---|---|
| Full | All selected data | Slowest, most space | Simplest: one set |
| Incremental | Changes since the last backup of any type | Fastest, least space | Needs the last full plus every incremental since |
| Differential | Changes since the last full | Medium; grows each day | Needs the last full plus the latest differential |
| Synthetic full | A new full built from the last full and incrementals on the backup system | Fast for the client | Simple, like a full |

**Image-level** backups capture a whole disk, including the OS and apps, for bare-metal recovery. **File-level** backups capture selected files and folders.

### The 3-2-1 rule

Keep at least **three copies** of data, on **two different types of media or storage**, with **one copy off-site**. Many organizations add that one copy should be **offline or immutable** (cannot be changed or deleted for a set time), which protects against ransomware.

### Rotation schemes

- **Grandfather-father-son (GFS)**: daily (son), weekly (father) and monthly (grandfather) backups kept for different periods.
- **On-site and off-site** copies: local for fast restores, off-site or cloud for disasters.
- **Retention periods** set by business and legal needs.

### Recovery objectives

- **Recovery point objective (RPO)**: how much data loss is acceptable (for example, at most 4 hours). Drives backup frequency.
- **Recovery time objective (RTO)**: how quickly a system must be working again. Drives backup method and restore process.

### Workstation tools

- **Windows**: **File History** backs up user folders to an external or network drive; **Windows Backup** syncs folders and settings to the cloud; system image tools and third-party agents back up the whole disk.
- **macOS**: **Time Machine** to an external drive or network storage.
- **Cloud file sync** (OneDrive, Google Drive, iCloud) keeps copies in the cloud with version history, but sync is not a full backup: deletions and encryption can sync too, so version history and retention matter.
- **Business backup agents** back up PCs centrally with reporting.

### Testing restores

A backup that has never been restored is a hope, not a plan. Test regularly: restore single files, full folders and, at least yearly, a full system. Record how long it took and whether data was complete.

### Backup security

Backups hold all of an organization's data, so they need the same protection as the originals, or more. Encrypt backups at rest and in transit, protect the encryption keys separately, restrict access to backup consoles with MFA, and use separate credentials for the backup system so a compromised domain account cannot delete backups. Monitor backup jobs daily: a failed job that nobody notices for weeks is a common discovery during a real recovery. Many backup tools send a daily summary email; assign someone to read it and open a ticket for each failure.

## How it works in practice

The firm's new plan:

```text
Laptops (12):
  - Files in managed cloud storage (folders redirected); version history 90 days
  - Business backup agent: daily incremental to cloud backup service, 1 year retention
  - BitLocker on (theft protection)
File server:
  - Nightly incremental + weekly synthetic full to the NAS (local, fast restore)
  - NAS replicates to immutable cloud storage (30-day lock) = off-site, ransomware-resistant
  - NAS share NOT mapped as a drive on the server; backup account separate from domain admins
  - Monthly full copied to an offline drive kept in the partner's safe
Schedule and objectives:
  - RPO 24 h for laptops, 24 h for server; RTO 1 day for server
Testing:
  - Monthly: restore 5 random files; quarterly: restore one laptop image to a spare;
    yearly: full server restore to a VM; record times in the DR log
```

On a Windows PC, a quick check of File History or the backup agent status belongs in every desk visit. On macOS, Time Machine shows the last backup date in its menu or settings.

### Restoring safely after ransomware

Before restoring, make sure the threat is removed: rebuild or clean the affected systems and reset compromised credentials, otherwise the restored data may be encrypted again. Restore from a backup taken **before** the infection started, checking a few files first. Restore the most important data first, as agreed with the business.

### Choosing what to back up

Not everything needs the same protection. Business data on servers and in cloud services needs frequent backups and long retention. User laptops need protection for files that are not already in managed cloud storage; redirecting Documents and Desktop to cloud storage reduces what must be backed up locally. The OS and applications on standard laptops can often be rebuilt from an image or management tool faster than they can be restored, so a file-level backup plus a rebuild process is enough. Servers, line-of-business databases and special workstations (such as a lab instrument PC) may need image-level backups. Write these decisions into a short backup policy with RPO, RTO and retention for each system type, and review it with the business owners once a year.

Store the policy with the DR plan and link it from each system's documentation.

Keep the restore procedure beside the backup schedule. A schedule says when a job runs, but it does not prove that the right account can read the data or that the restored files open. Name the person who reviews job results, the person who can approve a recovery, and the place where recovery credentials are held. Do not put passwords in the same folder as the backup instructions. During a test, record the source date, selected files, destination, elapsed time and any permissions that changed. Use a separate test location so the check does not overwrite current work.

For a laptop that may be offline, confirm when its last successful backup reached the service. A local status message can be stale if the device has not connected. If a cloud or network job fails, preserve the error details and retry only after checking available storage, connectivity and the account status. Repeated retries do not fix a revoked account or an unreachable target. Escalate a failure that threatens the documented RPO rather than assuming a later run will catch up.

Before a recovery, agree on the scope with the data owner. A request to restore one overwritten drawing is different from rebuilding a stolen laptop or recovering a shared folder after ransomware. Confirm the selected recovery point and destination, then check a sample with the requester. This creates evidence that the restored data is usable and reduces the chance of replacing newer files with an older copy.

Make the recovery record useful to the next technician. Include the ticket number, system or user, data owner, selected recovery point, approval, destination, result and follow-up. If a restore fails, preserve the error and note what was attempted instead of repeatedly changing credentials or overwriting a second location. The record helps the team distinguish a damaged backup from a permissions issue, missing encryption key or unavailable destination. Store recovery instructions where authorized staff can find them during an outage, and review access when roles change. A backup can exist and still be unusable if no one can identify the right set, reach the storage or obtain the approved key. Keep the written procedure aligned with the actual tool and current retention policy. During a scheduled review, confirm the person responsible for each step and update contacts that have changed. This turns recovery from an informal memory task into a repeatable service process.

:::warning Common pitfalls
- **Backups stored with the original** (same bag, same building, same mapped share).
- **Treating sync as backup.** Deleted or encrypted files sync too.
- **Never testing restores.**
- **Backup credentials equal to domain admin credentials.** Attackers can delete backups.
- **No retention plan**, so old versions are gone when you need them.
:::

:::predict A laptop reports that its cloud folders are synchronized, but the backup agent has failed for several nights. A user deleted a project folder today. What evidence should you check before deciding that the folder is recoverable?
Check the sync service's version history and retention, then inspect the backup agent's last successful job and recovery point. Synchronization alone does not prove that a separate backup exists. Confirm the restore scope and test the recovered folder in a separate location before replacing current data.
:::

:::exam-lens Exam focus
- Compare full, incremental, differential and synthetic backups and how restores work for each.
- Apply the 3-2-1 rule, on-site and off-site storage and rotation schemes such as GFS.
- Explain RPO and RTO.
- Choose workstation backup tools and test restores.
:::

## Summary

- Full, incremental, differential and synthetic backups trade speed against restore simplicity.
- Follow 3-2-1 with one offline or immutable copy.
- RPO sets frequency; RTO sets restore speed.
- Sync is not backup; check version history and retention.
- Test restores regularly and record results.
