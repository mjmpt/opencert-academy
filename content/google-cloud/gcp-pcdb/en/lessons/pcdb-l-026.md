---
id: pcdb-l-026
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.3
lang: en
title: Recover Cloud SQL to a precise point in time
summary: Select a recovery timestamp, confirm the PITR window, and bring a new instance into service safely.
origin: ai-draft
sources:
- url: https://cloud.google.com/sql/docs/mysql/backup-recovery/pitr
  title: Perform point-in-time recovery
  checked: '2026-12-13'
  expect:
  - A point-in-time recovery always creates a new instance
  - Binary logging and backups enabled
- url: https://cloud.google.com/sql/docs/mysql/backup-recovery/restore
  title: Restore an instance overview
  checked: '2026-12-13'
  expect:
  - restoring the backup to an existing instance
  - restoring the backup to a new instance
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A subscription company deploys a billing change at 14:00 UTC. At 14:18, support reports that invoices created since the rollout have incorrect tax categories. The database is still online, so the incident commander wants a clean copy from before the deployment while preserving the current instance for investigation. The database engineer must choose a recovery time and plan how to validate and promote the recovered data.
:::

## What you need to know

### A recovery timestamp defines the desired state

Point-in-time recovery (PITR) replays database changes to a selected moment in the available recovery window. The timestamp should be earlier than the first unwanted transaction and late enough to preserve valid work. Events at and after the chosen timestamp are not reflected in the recovered instance. This makes clock interpretation important. Use UTC and confirm which event is the first bad write, rather than choosing the time an alert was raised.

Cloud SQL PITR for a primary instance creates a new instance. It does not roll the existing instance backward in place. Keeping the original available can preserve incident evidence and allow the team to compare records. It also avoids accidentally overwriting data that might still be valid. The new instance has its own identity and may need network, IAM, connection, and application configuration before use.

A timestamp restore depends on the recovery data being available. For MySQL, Google documents binary logging and backups as prerequisites, with continuous binary logs since the backup preceding the event. The desired time must fall inside the PITR window. The window has an earliest and latest recovery time. For an available instance, check the configured and current range; when an instance is unavailable or deleted, query the documented recovery-time information where available. Do not promise a timestamp outside that range.

### PITR and backup restore answer different questions

A backup restore selects a stored backup and restores it to a new or existing target, depending on supported workflow. PITR selects a time and uses the required logs to produce a more specific state. A backup may be enough when the incident can tolerate the backup interval. PITR is appropriate when the error occurred after the last backup and before the latest recoverable log position.

Both paths require planning for the target. Restoring to a new instance offers isolation for validation and can be placed in another region or project subject to the documented workflow. Restoring a backup to an existing instance can replace its current contents and settings. Confirm the target identity and expected overwrite effects before running a restore. In an incident, a new target is often easier to inspect without destroying evidence.

PITR does not identify which rows are safe to copy forward. If a valid order arrived after the chosen time, it may need to be replayed or reconciled. The application owner must determine the business impact and source of truth. Database recovery produces a technically consistent point, not an automatic merge of good and bad transactions.

### Convert recovery objectives into a runbook

The recovery point objective describes the acceptable amount of data loss. The recovery time objective describes the acceptable time to restore service. PITR helps narrow the recovery point, but it does not guarantee a particular end-to-end recovery time. Instance creation, data size, validation, network updates, and application restart all affect the incident timeline. A plan must be tested with realistic data and operational permissions.

Before the incident, the runbook should identify the instance, its engine, PITR prerequisites, timestamp format, authorized operator, target naming convention, and validation queries. It should also describe who approves traffic cutover. Keep credentials and key references available through approved secret management. A recovery exercise should include the team that owns the application, not only the database administrator.

| Recovery method | Selected by | Target behavior | Typical use |
|---|---|---|---|
| Backup restore | Backup identifier | New or existing instance, depending on workflow | Recover to a known backup state |
| PITR | Timestamp or supported log position | Creates a new instance | Recover to a point between backups |
| Replica promotion | Replica and failover decision | Promotes a continuously replicated copy | Availability or disaster recovery, not logical rollback |
| SQL dump import | Export file and target database | Imports file contents | Move or reconstruct data from a portable dump |

## How it works in practice

The incident team first preserves the current instance and captures the deployment time, first known bad transaction, and database timezone. The engineer checks that PITR is enabled and verifies the available recovery window. The chosen timestamp is before the first incorrect invoice write. For example, if the first bad transaction committed at 14:06 UTC, the runbook might select 14:05 UTC after confirming the preceding valid records. The incident commander approves the target name and traffic decision.

A MySQL clone command uses the source instance, a distinct destination name, and a timestamp in RFC 3339 UTC form. The exact command pattern documented by Google is:

```bash
gcloud sql instances clone billing-prod billing-recovery-20261213 \
  --point-in-time '2026-12-13T14:05:00Z'
```

This is an illustrative name and timestamp. Operators must use the actual project, source instance, and supported recovery window. The engineer monitors the operation and does not point production traffic at the new instance merely because the creation request was accepted.

Validation begins with database-level checks: confirm schema version, row counts for affected periods, and representative invoice values. Then the application team runs read-only smoke tests against the isolated endpoint. They compare records written after the selected timestamp and identify valid transactions that need reconciliation. The original instance remains protected until the business owner accepts the recovered state and the incident commander authorizes a cutover.

Cutover is a separate change. The team updates the connection target using its normal configuration process, checks permissions and network reachability, and monitors error rates and write behavior. If validation fails, traffic remains on the original instance while the team chooses another recovery point or repair path. After service is stable, the ticket records the timestamp, operation, validation results, records reconciled, and disposition of the original instance.

:::warning Common pitfalls
- **Choosing the alert time as the recovery point.** Find the first bad write and select a timestamp before it.
- **Assuming PITR rewinds the source.** PITR creates a new instance, so plan target validation and traffic cutover.
- **Ignoring the actual recovery window.** Confirm the earliest and latest available times before committing to a target.
- **Assuming binary logs alone are enough.** Confirm the required backup and continuous logs are available for the interval.
- **Replacing the source during investigation.** Preserve evidence and validate an isolated recovery target first.
- **Treating a consistent restore as a business reconciliation.** Identify valid post-restore transactions and replay them through an approved process.
:::

:::predict A billing deployment began at 14:00 UTC. Audit evidence identifies the first incorrect transaction at 14:07, while support opened the incident at 14:18. The primary must remain available for investigation. Which recovery point should the engineer target, and what should happen before application traffic moves?
Choose a timestamp immediately before the first incorrect transaction, 14:07 UTC, within the available PITR window. Restore to a new instance, preserve the original, then validate records and dependencies such as access, network connectivity, and application configuration before promotion. The alert time is too late because bad writes already occurred. PITR does not roll the existing primary backward in place.
:::

:::exam-lens Exam focus
- Determine when PITR is a better fit than restoring a scheduled backup.
- Recognize the backup and log prerequisites for timestamp-based recovery.
- Explain why the recovery timestamp must be inside the available window.
- Identify the new-instance behavior of PITR and the need for application cutover.
- Include business validation and transaction reconciliation in the recovery plan.
:::

## Summary

- PITR reconstructs a database state at a selected time within the available recovery window.
- For Cloud SQL MySQL, timestamp recovery requires backups and continuous binary logs.
- PITR creates a new instance, leaving the source available for evidence and comparison.
- A valid recovery point does not automatically merge legitimate transactions written afterward.
- Validate the target, then perform traffic cutover as a separately controlled step.
