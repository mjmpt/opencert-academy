---
id: pcdb-l-007
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.2
lang: en
title: Separate backup recovery from service availability
summary: Design backup and point-in-time recovery controls for logical errors, retention needs, and tested restoration
  objectives.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/spanner/docs/backup
  title: Backups overview for Spanner
  checked: '2026-12-13'
  expect:
  - full backups of databases on demand
  - The backup contains a consistent view of the database at the versionTime
- url: https://docs.cloud.google.com/sql/docs/mysql/intro-to-cloud-sql-disaster-recovery
  title: About disaster recovery in Cloud SQL
  checked: '2026-12-13'
  expect:
  - export/import or backup/restore is also possible
  - takes longer, especially for large databases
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
A media company discovers that a deployment removed several customer preference rows and then continued writing valid events. Its production database uses regional high availability, so service remained online, but the deleted data was replicated. The database lead needs a recovery point that predates the mistake and a restore process that does not overwrite the live system blindly.
:::

## What you need to know

### Availability does not restore historical data

High availability keeps a service available through selected infrastructure failures. It does not preserve a clean historical copy. If a valid database operation causes logical corruption, the standby or replica can receive the same operation. Backups and point-in-time recovery (PITR) provide a separate path to recover from accidental deletion, bad deployment, or unwanted writes.

A recovery design has two time measures. RTO is the time to make service usable again. Recovery point objective (RPO) is the amount of recent data the business can tolerate losing. A frequent backup schedule may improve available restore points, but it does not establish a low RTO by itself. A restore must be started, completed, validated, and connected to the application. PITR can target a time before an incident when transaction logs or database version history are available according to that service's documented settings.

The service-specific backup model matters. Spanner backups are consistent at a `versionTime`. Spanner supports on-demand full backups and scheduled full or incremental backups. Its backup page states retention limits and explains that a backup resides in the same instance, regions, and project as the source unless copied. A copied backup can support recovery into another region or project. Cloud SQL uses its own automated backup and PITR controls. Do not transfer a retention or recovery assumption from one database product to another.

Backups also have exclusions and operational dependencies. A Spanner backup does not include IAM policies or change stream data records. A backup may contain schema and database options, but it does not include modifications after its `versionTime`. Access policies and stream consumers must therefore be restored or validated separately. Backup encryption and high availability do not make a backup independent of project-level access. An operator with deletion access may still affect recovery assets unless permissions and copies are designed carefully.

### Choose recovery points and retention from the failure model

For operational mistakes, retain enough recovery history to cover detection delay. If a data issue can remain unnoticed for several days, a short retention window is not sufficient. For compliance retention, use the policy applicable to the organization and avoid inventing a retention period based on convenience. If regional loss is in scope, ensure that a backup copy or recovery resource exists outside the affected region or project as required.

A backup schedule and PITR solve related but different problems. A backup provides a named full or incremental recovery artifact. PITR uses a supported historical point to construct a recovered database. Both require a target location, access, capacity, and a validation plan. Recovery testing should verify the restored data and application behavior, including permissions and dependent integrations.

| Mechanism | Typical use | Main planning concern |
| --- | --- | --- |
| Regional HA | Zone or instance availability | Replicated logical mistakes are not undone |
| Scheduled backup | Recover a consistent database copy | Schedule, retention, storage location, and restore time |
| PITR | Recover to a point before a logical error | Available history, target time, and restore procedure |
| Cross-region replica | Regional recovery with a prepared database | Asynchronous lag and promotion operations |
| Copied backup | Recovery separated by region or project | Copy completion, destination access, and retention |

## How it works in practice

The media company notices the deletion at 14:20 UTC. The deployment audit identifies a migration that began at 13:47. The incident commander freezes the destructive job, preserves logs, and directs the database engineer to recover to a separate instance or database. The team avoids restoring directly over production because subsequent writes may contain legitimate updates that should be retained.

For a Spanner database, the engineer selects a consistent backup or recovery method whose `versionTime` predates the destructive migration. If using a backup, the team checks its creation and version times, expiration, and location. If the backup must be restored in a separate project, the team first ensures that a copied backup exists in the destination. The recovered database is isolated from application writers while the team validates row counts, sample customer records, schema, and business invariants.

The data owner then compares the recovered state with current production. If only a subset of rows is missing, the team may extract and reconcile that subset rather than replacing all current data. They document the method, capture approval for any data movement, and ensure the repair itself is repeatable. Application write traffic resumes only after the restored or repaired data passes checks. The original production database remains available for read-only forensic comparison if policy permits.

The recovery test records elapsed time for each phase: selection of the recovery point, restore or copy, validation, data reconciliation, and application cutover. Those measurements establish whether the runbook meets the business RTO. The team compares the recovered timestamp with the incident boundary to assess RPO. It also checks whether IAM bindings, scheduled jobs, change streams, and alerting were recreated or reconnected because they may not be present in the backup artifact.

A practical quarterly test uses a nonproduction database with synthetic records. The test creates a known backup, writes a clearly identified marker after the backup point, then restores the backup and checks that the marker is absent while prior records remain. The team verifies that the backup's stated version time matches the expected data boundary. For PITR, the test chooses a documented time and confirms the recovered result. The exercise must not use real customer data unless the security and privacy controls allow it.

The owner records recovery evidence with the service's runbook: source database, recovery point, destination, restore method, validation checks, access policy, elapsed duration, and findings. A passing resource-level restore is not enough if the application cannot connect or if critical grants are missing. The runbook should identify who can authorize recovery and where that person finds the necessary permissions during an incident.

:::warning Common pitfalls
- **Assuming HA reverses a bad write.** HA replicates changes to keep the current database available. Use a backup or PITR recovery path for logical errors.
- **Choosing a recovery point by backup start time alone.** Confirm the data consistency timestamp, such as Spanner `versionTime`.
- **Keeping all recovery copies in one failure domain.** Copy backups where regional or project loss requires independent recovery.
- **Overwriting production before validation.** Restore separately, validate the result, then plan a controlled repair or cutover.
- **Ignoring excluded metadata.** Review product documentation for IAM, stream, and other data not included in the backup.
- **Claiming an RTO without restore tests.** Measure the full restore, validation, and application reconnection path.
:::

:::exam-lens Exam focus
- Choose backup or PITR for logical recovery rather than relying on HA.
- Relate recovery point selection and retention to RPO and detection time.
- Distinguish database data restoration from IAM and application configuration recovery.
- Include validation and measured restore time in a disaster recovery plan.
:::

:::predict A migration removed records after the latest backup, and the team needs a known clean data boundary. Which recovery evidence and method should the operator check first?
Check backup creation and version times, retention, location, and the required recovery point. Use a suitable backup or supported point-in-time recovery, restore in isolation, and validate data before reconnecting writers.
:::

```oca-lab
{
  "id": "pcdb-backup-recovery",
  "type": "branch",
  "title": "Recover data: backup evidence",
  "prompt": "A migration removed records and the team needs a verified recovery boundary.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "What should the operator check first?",
      "choices": [
        {
          "label": "Check backup version time, creation time, location, and retention against the required recovery point.",
          "next": "action",
          "verdict": "best",
          "outcome": "The selected backup can be compared with the recovery target.",
          "explain": "These details establish whether the artifact matches the intended data state."
        },
        {
          "label": "Restore the newest backup directly over production.",
          "verdict": "avoid",
          "outcome": "The latest backup may already contain the unwanted change.",
          "explain": "The newest artifact may be after the error, and overwriting production risks remaining data."
        }
      ]
    },
    "action": {
      "prompt": "The candidate restore is available. What is the next safe step?",
      "choices": [
        {
          "label": "Restore in isolation and validate records and business invariants before routing applications to it.",
          "verdict": "best",
          "outcome": "The team can inspect restored data before reopening writes.",
          "explain": "Isolation allows review before restored data affects live workloads."
        },
        {
          "label": "Reconnect production writers before validation.",
          "verdict": "avoid",
          "outcome": "New writes may complicate another recovery attempt.",
          "explain": "Writers can change the recovered state and complicate verification."
        }
      ]
    }
  }
}
```

## Summary

- HA protects availability, while backups and PITR preserve historical recovery choices.
- Recovery point and restore duration are separate business requirements.
- Product backup formats, retention, locations, and exclusions differ.
- Restore into a controlled destination, validate, and then choose a repair or cutover.
- Test the complete recovery path and record observed RTO and RPO.
