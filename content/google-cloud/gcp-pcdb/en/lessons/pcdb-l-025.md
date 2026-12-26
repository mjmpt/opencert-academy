---
id: pcdb-l-025
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.3
lang: en
title: Build a Cloud SQL backup and retention plan
summary: Match scheduled, on-demand, and final backups to recovery needs, then set retention and deletion controls.
origin: ai-draft
sources:
- url: https://cloud.google.com/sql/docs/mysql/backup-recovery/backups
  title: Cloud SQL backups overview
  checked: '2026-12-13'
  expect:
  - Cloud SQL lets you back up your instances on-demand
  - Automated backups are taken on a scheduled cadence
- url: https://cloud.google.com/sql/docs/mysql/backup-recovery/backup-options
  title: Choose a Cloud SQL backup option
  checked: '2026-12-13'
  expect:
  - Standard backups
  - Enhanced backups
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
A regional ticketing company runs its order service on Cloud SQL for MySQL. The operations team has daily automated backups, but a release manager wants a recoverable point immediately before a schema change. Compliance also requires the team to retain records after an instance is retired. The database lead must distinguish operational backups from an export archive and set a policy that survives routine deletion.
:::

## What you need to know

### Backup types solve different timing problems

Cloud SQL supports automated backups, on-demand backups, and final backups. Automated backups run according to a configured schedule while the instance is running. They provide routine recovery points without relying on an operator to remember each run. The backup window should avoid the busiest period when possible, because backup work uses service resources. The schedule and retention behavior depend on the selected backup option and instance configuration.

An on-demand backup is an operator-requested recovery point. It is useful before a risky maintenance action, a data correction, or a release that changes schema behavior. Cloud SQL allows an on-demand backup whether or not automatic backups are enabled. That makes it a useful additional checkpoint, but it does not replace a tested schedule. A human-triggered backup can be skipped during an incident or created in the wrong project.

A final backup protects data as an instance is deleted. It can be configured to occur automatically on deletion or requested during deletion. It is useful for decommissioning, not as the only routine backup. Final backups are available for primary instances, not replicas. Cloud SQL documents a default retention of 30 days, with configurable ranges depending on standard or enhanced backups. Treat the policy as a lifecycle control: choose the period to meet the organization’s evidence and recovery requirements, and record who may delete or change it.

### Standard and enhanced backup management

Cloud SQL requires a backup option for each instance. Standard backups are managed and stored in the same project as the instance. Enhanced backups use centralized backup management through Backup and DR Service. The enhanced option offers controls such as enforced retention, more granular scheduling, and monitoring. The choice changes management and retention capabilities, so compare those features with organizational separation and administration needs before provisioning.

A backup is not automatically independent of every failure domain. Standard backups share the instance project. Enhanced backups are managed centrally and can use a different region. Account for project deletion, regional disruption, administrator access, and encryption key availability. For customer-managed keys, verify that service agents can use the key.

### Retention must represent the recovery requirement

Retention answers how long recovery points remain available. It is different from frequency. A daily backup retained briefly can miss a need to restore a much older state. A long retention period with infrequent backups may still lose too much recent work. Start with the requested recovery point objective and evidence period, then choose a schedule and retention policy that support both.

Retention behavior varies by backup request type and option. Automated backup retention is configured. Standard on-demand backups remain until manually deleted, while enhanced on-demand backups can use a custom retention period through the associated plan. Deletion behavior also matters. Some backups can be retained after the database instance is deleted. Review the current option’s documented limits instead of assuming one global retention setting.

Automated backups may also support point-in-time recovery. Google warns against manually deleting automated backups needed for PITR. Treat backup cleanup as a controlled change. A lifecycle rule that deletes objects in a bucket is not the same as a Cloud SQL backup retention policy, and a SQL export is not a native backup. Document which system owns each copy and which recovery process can consume it.

### Backups are not replicas or exports

A high-availability standby and read replica address availability and read scaling. They reproduce database changes, including unwanted writes or accidental deletion. A backup preserves a recovery point that can be restored separately. A SQL dump exports data into a portable file, usually for migration, selective transfer, or an external archive process. Each mechanism has a different recovery path and operational cost.

For this ticketing service, the release checkpoint should be an on-demand backup. The daily automated schedule remains the baseline. The decommission policy should require a final backup, followed by a review of its retention and access. A separate export might be required for a downstream migration, but it should not be mislabeled as the backup plan.

| Mechanism | Typical purpose | Important planning question |
|---|---|---|
| Automated backup | Routine recovery points | Does frequency and retention match the recovery window? |
| On-demand backup | A deliberate checkpoint | Who verifies the instance and completion before a risky change? |
| Final backup | Preserve data when deleting a primary | Is deletion policy enabled and is retention long enough? |
| Read replica or HA standby | Availability or read scaling | What separate backup recovers logical corruption? |
| SQL dump in Cloud Storage | Portability and data transfer | Can the file be imported and validated in the target? |

## How it works in practice

The database lead first records what the business expects: the most recent acceptable recovery point, maximum service interruption, and how long a retired service’s data must remain retrievable. The requirements team decides the values; the engineer maps them to configuration. Suppose the release can tolerate losing at most one business day of changes during a regional failure, while the schema rollout requires a point immediately before deployment. The daily automated schedule addresses the routine interval, and an on-demand backup becomes the release gate.

Before the change window, the operator confirms the project, instance name, database engine, selected backup option, and current backup status. The operator creates the backup from the Cloud SQL instance page or with the supported `gcloud sql backups create` command, then waits for the operation to complete. The change ticket records the backup identifier and completion time. A started operation is not proof of a usable recovery point; the team checks its final status before proceeding.

The operational sequence can be represented as a checklist rather than an unreviewed command pasted into a ticket:

```text
1. Confirm project and instance identity.
2. Confirm automated backups and required recovery logging are enabled.
3. Create an on-demand backup for the change window.
4. Wait for completion and record the backup identifier.
5. Apply the schema change under the approved plan.
6. Validate application reads and writes.
7. Keep the backup under its configured retention policy.
```

For a planned retirement, the operator verifies that the final-backup policy applies to the primary instance and sets the required retention. The deletion ticket should identify who can access that backup after the instance is gone. If a separate project or team will own it, verify permissions and key access before deletion. The team then performs a restore drill into a nonproduction instance to confirm that the retained copy can be found and used.

After the drill, record the elapsed time, missing permissions, and any application configuration that had to be restored separately. The backup contains database state, not the entire service architecture. DNS records, application secrets, service accounts, network policy, and deployment artifacts may need independent recovery procedures. Keep these tasks in the runbook so database restore does not leave the application unable to connect.

:::warning Common pitfalls
- **Treating a daily schedule as a pre-change checkpoint.** Create an on-demand backup and verify completion before a risky release.
- **Assuming a replica is a historical copy.** Replication can copy logical mistakes; retain independent backup recovery points.
- **Using an export as a native backup.** An export is a file transfer workflow and must be imported and validated separately.
- **Deleting automated backups to save space without checking PITR.** Review the configured recovery dependencies and retention policy first.
- **Enabling a final backup only at the last minute.** Confirm the deletion control and retention in advance, then test access after retirement.
- **Ignoring key and project access.** Validate the backup operator, service agents, and encryption key permissions as part of the restore drill.
:::

:::predict A Cloud SQL schema change is scheduled for tonight, and compliance requires recoverable data after the instance is retired. The daily automated backup ran this morning. What additional recovery point and retention action should the release owner arrange?
Create and verify an on-demand backup immediately before the schema change, then establish a retention path that remains valid after instance retirement, such as a final backup or a separately governed archive according to the requirement. The morning scheduled backup may leave too large a recovery gap around the change. A one-time checkpoint does not by itself satisfy long-term retention.
:::

:::exam-lens Exam focus
- Match automated, on-demand, and final backups to their operational purposes.
- Compare standard and enhanced backup management by control and separation needs.
- Distinguish backup retention from backup frequency.
- Identify why replicas and SQL dumps do not replace backup recovery.
- Include access, encryption, and post-deletion retrieval in a backup plan.
:::

## Summary

- Automated backups provide a configured cadence, while on-demand backups create deliberate checkpoints.
- Final backups preserve primary-instance data during deletion when the policy is configured.
- Standard and enhanced options differ in management, location, retention, and monitoring controls.
- Retention must match the recovery horizon and account for the selected backup option.
- A restore drill must include permissions, keys, application dependencies, and database validation.
