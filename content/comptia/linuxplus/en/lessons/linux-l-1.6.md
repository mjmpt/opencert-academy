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
  - url: https://man7.org/linux/man-pages/man1/tar.1.html#Operation_mode
    title: "GNU tar compare operation"
    checked: 2026-12-23
    expect:
      - "find differences between archive and file system"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Prove the backup restores after a disk failure
A server loses its application configuration directory after a faulty deploy, and the recovery call reveals that nobody can state when the last successful backup ran or whether a restore has ever been tested. The team must design a simple Linux server backup using tar for archives and rsync for incremental copies, place copies off the server, schedule the job, and prove a restore into a scratch directory. The ticket explicitly rejects a plan that only writes archives to the same disk, because the disk failure scenario is exactly what the backup is meant to survive.
:::

## Backup retention, archive format and restore tests

### Backup choices and recovery scope

**Full, incremental, and differential backups**: A full backup copies every selected file, an incremental copies only changes since the last backup of any kind, and a differential copies changes since the last full. Shorter windows favour incremental and differential schemes, while restore complexity and storage grow in the opposite direction. Match the backup type to the restore window in the ticket.

**Archive creation with tar**: tar bundles files and directories into one archive and can compress the result, recording modes, ownership, and timestamps that a plain copy may lose. Listing an archive before extraction confirms its contents and destination safety. List with tar -tf before extracting anywhere.

**Synchronisation with rsync**: rsync copies differences efficiently between directories or hosts and supports dry runs, exclusions, and bandwidth limits. A sync is not automatically a versioned backup, because deletions and overwrites propagate to the copy unless snapshots or a history mechanism are added. Use rsync -n to preview before a real sync.

| Method | Strength | Watch out for |
|---|---|---|
| tar archive | Portable point in time copy | Large archives and same disk storage |
| rsync sync | Fast incremental updates | Deletions propagate without snapshots |
| rsync to remote | Off host protection | Credentials and network failure |
| Restore drill | Proves the backup works | Must use a scratch directory |

### Tar, rsync and separate storage

**The 3-2-1 idea in small teams**: The durable pattern keeps multiple copies, on different media, with at least one off site or isolated copy, so one failure cannot destroy production and backup together. For a single server the practical version is a local staging copy plus a nightly transfer to separate storage. State where each copy lives and what failure it survives.

**Restore testing**: An untested backup is a hypothesis, and a restore drill into a scratch directory proves archive integrity, permissions, and operator knowledge. Document the restore command and the files checked so the next incident is faster. Always restore to a scratch path first.

**Scheduling with safeguards**: Cron or a systemd timer runs the job unattended, so the script must lock against concurrent runs, log its result, and fail loudly on errors. Backup jobs that overwrite the only copy in place turn a single bad run into data loss. Add logging and a lock to every scheduled backup.

## Restore one archive into a private directory

The example creates a compressed archive of the application directory, lists its contents, and restores into a unique scratch directory owned by the operator.

```bash
archive="/srv/backups/app-$(date +%F).tar.gz"
restore_dir=$(mktemp -d)
sudo tar --acls --xattrs -czf "$archive" -C /srv app
sudo tar -tzf "$archive"
sudo tar --acls --xattrs -xzf "$archive" -C "$restore_dir"
ls -l "$restore_dir/app"
```

The --acls and --xattrs options preserve access control lists and extended attributes that a plain archive may drop, and -C /srv makes the stored paths start at the app directory instead of an absolute path that would be awkward to restore elsewhere. Listing with tar -tzf before extraction is the safety check: it checks that tar can list the archived entries and shows the stored member paths. Extracting a trusted archive into the unique scratch directory isolates the drill from live application paths, and the final ls confirms the expected top level directory and timestamps. A production version would then copy the archive to separate storage with rsync, verify a checksum such as sha256sum, and record the run in a log with its exit status. The restore ticket closes only when the restored configuration passes the application own checks, not merely when files exist. Exam scenarios make the same distinction: a backup that was never restored, or that lives only on the failed disk, is scored as the wrong answer even though the backup command itself was correct.

### Compare an extracted file to the archive

GNU tar's compare operation checks archived members against existing files. Run it from the test restore directory via `-C` and name the already recorded archive explicitly. The root needed for an ownership-preserving restore is relevant to the compare test as well. If the policy deliberately maps ownership in the restore environment, record the expected ownership differences rather than treating every discrepancy as a damaged backup.

```console
$ sudo tar --compare --gzip --file=/srv/backups/app-2026-12-23.tar.gz -C "$restore_dir" app
```

The example date is fixed to identify a known archive. Comparing the complete archive to the scratch tree can verify differences in archived content and metadata. It cannot verify that an operator chose the correct date or backup policy. Review the backup's inventory and cutoff separately. If the application writes several files in one transaction, confirm the archive was taken from a consistent view such as an application export or a quiesced snapshot. Comparing bytes from an inconsistent source would still reproduce the inconsistent state.

Check permissions from the service's real access context after extraction. A file might retain its owner but omit a required ACL if it was created without ACL support or restored onto a filesystem unable to keep it. An unchanged manifest digest shows the archive transported correctly when compared with a trusted recorded value. It does not tell you whether the on-disk attributes match the restored application's needs.

A restore drill should log the archive location, its creation and recovery times, the files or records chosen for validation, and any services checked. If the newest archive cannot be read, use the retained previous archive and record the time gap in recoverable data. That gap is part of the backup outcome and gives the service owner something concrete to review.

## What listing, checksums and snapshots can prove

- **Keeping the only backup on the same disk.** A disk failure then destroys production data and its backup together.
- **Never testing a restore.** Archive corruption and permission loss are discovered during incidents unless drills happen first.
- **Treating rsync sync as version history.** Deletions propagate, so snapshots or dated archives are needed for rollback.
- **Extracting archives as root into production paths without listing.** tar -tf first prevents path surprises.
- **Scheduling without logging or locking.** Overlapping runs and silent failures are common unattended job faults.

:::exam-lens Choose the backup check for the evidence
Compare archive listing, an isolated restore and an application test. Choose an independent retention location that survives the source disk loss.
:::

## Record a successful restore drill

- Full, incremental, and differential backups: Match the backup type to the restore window in the ticket.
- Archive creation with tar: List with tar -tf before extracting anywhere.
- Synchronisation with rsync: Use rsync -n to preview before a real sync.
- The 3-2-1 idea in small teams: State where each copy lives and what failure it survives.
- Restore testing: Always restore to a scratch path first.
