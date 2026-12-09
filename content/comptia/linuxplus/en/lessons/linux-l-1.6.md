---
id: linux-l-1.6
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-1.6]
lang: en
title: "Backup and restore operations for a Linux server"
summary: "Choose backup types and tools, protect archives with tar and rsync, test restores, and schedule backups safely with cron."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/tar.1.html
    title: "tar manual page (man7.org)"
    checked: 2026-12-09
    expect: ["archive"]
  - url: https://man7.org/linux/man-pages/man1/rsync.1.html
    title: "rsync manual page (man7.org)"
    checked: 2026-12-09
    expect: ["remote", "file"]
  - url: https://man7.org/linux/man-pages/man1/crontab.1.html
    title: "crontab manual page (man7.org)"
    checked: 2026-12-09
    expect: ["crontab", "install"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A server loses its application configuration directory after a faulty deploy, and the recovery call reveals that nobody can state when the last successful backup ran or whether a restore has ever been tested. The team must design a simple Linux server backup using tar for archives and rsync for incremental copies, place copies off the server, schedule the job, and prove a restore into a scratch directory. The ticket explicitly rejects a plan that only writes archives to the same disk, because the disk failure scenario is exactly what the backup is meant to survive.

## What you need to know

### Core ideas for this ticket


**Full, incremental, and differential backups**: A full backup copies every selected file, an incremental copies only changes since the last backup of any kind, and a differential copies changes since the last full. Shorter windows favour incremental and differential schemes, while restore complexity and storage grow in the opposite direction. Match the backup type to the restore window in the ticket.

**Archive creation with tar**: tar bundles files and directories into one archive and can compress the result, recording modes, ownership, and timestamps that a plain copy may lose. Listing an archive before extraction confirms its contents and destination safety. List with tar -tf before extracting anywhere.

**Synchronisation with rsync**: rsync copies differences efficiently between directories or hosts and supports dry runs, exclusions, and bandwidth limits. A sync is not automatically a versioned backup, because deletions and overwrites propagate to the copy unless snapshots or a history mechanism are added. Use rsync -n to preview before a real sync.

| Method | Strength | Watch out for |
|---|---|---|
| tar archive | Portable point in time copy | Large archives and same disk storage |
| rsync sync | Fast incremental updates | Deletions propagate without snapshots |
| rsync to remote | Off host protection | Credentials and network failure |
| Restore drill | Proves the backup works | Must use a scratch directory |

### How the pieces fit together

**The 3-2-1 idea in small teams**: The durable pattern keeps multiple copies, on different media, with at least one off site or isolated copy, so one failure cannot destroy production and backup together. For a single server the practical version is a local staging copy plus a nightly transfer to separate storage. State where each copy lives and what failure it survives.

**Restore testing**: An untested backup is a hypothesis, and a restore drill into a scratch directory proves archive integrity, permissions, and operator knowledge. Document the restore command and the files checked so the next incident is faster. Always restore to a scratch path first.

**Scheduling with safeguards**: Cron or a systemd timer runs the job unattended, so the script must lock against concurrent runs, log its result, and fail loudly on errors. Backup jobs that overwrite the only copy in place turn a single bad run into data loss. Add logging and a lock to every scheduled backup.

Start from the management plane the exam expects you to name correctly. Kernel objects, user space tools, configuration files, and running services are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check the daemon state for a service symptom, check the mount table for a path symptom, and check the socket address for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated files directly when a command is provided to manage them.

### Reading output and choosing safely

When you verify, look for three agreements: the configuration file says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many Linux settings are read once at start time, so a correct file with a stale daemon looks broken until the service is reloaded, while a running setting that was never saved looks fixed until reboot. Naming which of those three agreements failed tells you whether to edit, reload, or restart, instead of repeating the same command and hoping the output changes.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

The example creates a compressed archive of the application directory, lists its contents, and restores into a scratch directory for inspection rather than over production data.

```bash
sudo tar --acls --xattrs -czf /srv/backups/app-$(date +%F).tar.gz -C /srv app
tar -tzf /srv/backups/app-$(date +%F).tar.gz | head
mkdir -p /tmp/restore-test
sudo tar --acls --xattrs -xzf /srv/backups/app-$(date +%F).tar.gz -C /tmp/restore-test
ls -l /tmp/restore-test/app
```

The --acls and --xattrs options preserve access control lists and extended attributes that a plain archive may drop, and -C /srv makes the stored paths start at the app directory instead of an absolute path that would be awkward to restore elsewhere. Listing with tar -tzf before extraction is the safety check: it proves the archive is readable and shows exactly which paths will be written. Extracting into /tmp/restore-test keeps the drill harmless, and the final ls confirms the expected top level directory and timestamps. A production version would then copy the archive to separate storage with rsync, verify a checksum such as sha256sum, and record the run in a log with its exit status. The restore ticket closes only when the restored configuration passes the application own checks, not merely when files exist. Exam scenarios make the same distinction: a backup that was never restored, or that lives only on the failed disk, is scored as the wrong answer even though the backup command itself was correct.

## Common pitfalls

- **Keeping the only backup on the same disk.** A disk failure then destroys production data and its backup together.
- **Never testing a restore.** Archive corruption and permission loss are discovered during incidents unless drills happen first.
- **Treating rsync sync as version history.** Deletions propagate, so snapshots or dated archives are needed for rollback.
- **Extracting archives as root into production paths without listing.** tar -tf first prevents path surprises.
- **Scheduling without logging or locking.** Overlapping runs and silent failures are common unattended job faults.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For backup and restore operations for a linux server, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Full, incremental, and differential backups: Match the backup type to the restore window in the ticket.
- Archive creation with tar: List with tar -tf before extracting anywhere.
- Synchronisation with rsync: Use rsync -n to preview before a real sync.
- The 3-2-1 idea in small teams: State where each copy lives and what failure it survives.
- Restore testing: Always restore to a scratch path first.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
