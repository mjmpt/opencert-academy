---
id: pcdb-l-028
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.3
lang: en
title: Prove recovery targets with restore drills
summary: Turn RPO, RTO, location, and retention requirements into a tested Cloud SQL recovery procedure.
origin: ai-draft
sources:
- url: https://cloud.google.com/sql/docs/mysql/backup-recovery/restore
  title: Restore an instance overview
  checked: '2026-12-13'
  expect:
  - The restore operation takes the source instance's settings, databases, and users
  - different region or project
- url: https://cloud.google.com/sql/docs/mysql/backup-recovery/backups
  title: Cloud SQL backups overview
  checked: '2026-12-13'
  expect:
  - Set up Disaster Recovery (DR)
  - restore the instance after deletion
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
A health analytics provider has a Cloud SQL database that supports internal dashboards. An audit asks for evidence that the team can recover after a regional outage and after an operator deletes important records. The existing runbook lists backups but has no measured restore time and assumes a restored instance is immediately ready for applications. The platform owner must make the recovery objective measurable and test each dependency without exposing production data.
:::

## What you need to know

### Define recovery targets before choosing controls

The recovery point objective (RPO) describes how much recent data the business can lose. The recovery time objective (RTO) describes how long the service may be unavailable. These are business requirements, not settings that Cloud SQL can infer. A backup schedule, PITR window, and restore procedure must be selected and tested against them.

For example, a dashboard that can be rebuilt from a warehouse may accept a wider recovery point than an order ledger. A customer-facing system may need a shorter outage window than a monthly reporting job. The same database engine can support both workloads, but the correct backup frequency, retention, and recovery process differ. Record the service owner’s acceptable loss and interruption before estimating a technical design.

A successful backup is only one part of recovery. The team must locate it, have permission to restore it, decrypt it, create or select a target, validate records, restore application configuration, and direct clients to the target. Each step adds time. A measured RTO includes those steps, not just the database operation duration.

### Match restore target to failure scope

Cloud SQL backup restore can restore from a live or deleted instance. The operation applies the source instance’s settings, databases, and users to the chosen target. The target can be new or existing, and a new target may be in another region or project, subject to service and organizational constraints. Restoring to an existing instance can replace its current contents, so target identity and overwrite risk must be explicit in the runbook.

A regional recovery plan must account for backup location and the ability to create a target in the recovery region. Standard backups can use configured locations; enhanced backups can use a separate backup vault and cross-region storage, with requirements and limitations documented by Google. Cross-region storage can improve geographic separation but may affect backup duration, data transfer, key access, and cost. Verify the current design against the location policy and key configuration.

A regional backup is not by itself a complete service recovery. Applications need a reachable endpoint, network routes, DNS, IAM, secrets, and compatible clients. A cross-project restore also requires permissions in both the source and destination context. Keep the database target isolated until validation passes, then update application routing through a controlled change.

### Use different controls for physical and logical failures

A regional outage and an accidental delete are distinct failure modes. A backup in a separate location can address loss of the original region. PITR can help recover from an unwanted logical change by selecting a time before that change. A replica can support availability, but it may reproduce an incorrect delete. Select the recovery mechanism based on the failure, then keep a second method for scenarios it cannot address.

Retention must cover the time between a failure and discovery. If an issue is noticed after the relevant recovery point expires, a frequent schedule does not help. Set retention based on operational detection time, regulatory or business requirements, and the selected backup option. After a restore drill, do not clean up the test artifact or target until evidence is captured and the designated owner approves it.

| Requirement or failure | Control to consider | Drill evidence |
|---|---|---|
| Recent accidental writes | PITR or a recent backup | Chosen time, available window, validation results |
| Loss of a region | Backup stored in a viable recovery location | Restore location, elapsed time, network and key readiness |
| Instance deletion | Retained backup or final backup policy | Retrieval after deletion and permissions used |
| Slow discovery of corruption | Longer retention and monitoring | Oldest usable recovery point and detection timeline |
| Application cannot connect after restore | Separate application recovery steps | DNS, IAM, secrets, and smoke-test results |

## How it works in practice

The provider sets an example objective for its internal dashboard: no more than one day of data loss and service restored within four hours. Those numbers are illustrative business choices, not Google service guarantees. The team checks the Cloud SQL backup option, scheduled backup configuration, retention, and available PITR capabilities. It also confirms that a recovery region is permitted and that the required encryption key can be used there.

For a quarterly drill, the database operator selects a recent backup and restores it to a new nonproduction instance in the planned recovery project. The runbook records the request time, completion time, target identity, and any manual steps. The operator verifies the schema and expected data window. The application owner then configures a test client, checks credentials and network access, and runs representative read-only dashboard queries.

The team measures each segment rather than recording one vague total:

```text
T0: incident declared
T1: backup identified and restore approved
T2: restore operation completed
T3: database checks passed
T4: application connectivity passed
T5: service owner accepted recovery
Total recovery time: T5 - T0
```

If the total exceeds the RTO, the team identifies the slowest step. It may improve operator access, pre-stage network configuration, clarify approval roles, or choose another backup strategy. If the restored data is older than the RPO allows, increasing the recovery frequency or enabling an appropriate point-in-time method may be necessary. The drill should not hide delays by starting its clock only after the restore begins.

The logical-corruption exercise uses a separate scenario. The operator identifies the first bad transaction, checks the PITR window, and creates a new instance at a safe timestamp. The application owner verifies the restored state and lists valid transactions written afterward. The team records how those transactions would be reconciled, even if the exercise does not write them into the test target.

Finally, the database lead updates the runbook with actual timings, required roles, backup identifiers, recovery-region details, validation queries, escalation contacts, and cleanup approval. The service owner accepts the evidence. A failed drill is useful only when the corrective task has an owner and due date; otherwise the next incident will encounter the same gap.

:::warning Common pitfalls
- **Treating a published RPO as a technical setting.** Translate the target into backup frequency, PITR coverage, retention, and tested procedures.
- **Measuring only restore operation duration.** Include approval, locating the backup, validation, application setup, and acceptance.
- **Testing only in the source region.** Exercise the planned recovery location and verify key, network, and project access there.
- **Restoring over the source during a drill.** Use a controlled new target unless the test explicitly requires an overwrite and is approved.
- **Assuming the database restore includes the application.** Validate DNS, IAM, secrets, network paths, and application behavior separately.
- **Keeping no evidence from the exercise.** Record timestamps, recovery point, data checks, exceptions, and remediation owners.
:::

:::predict A restore drill recreates the database in 52 minutes, under the 90-minute RTO. The application still cannot connect because the restored target has a different endpoint and its service identity lacks access. Has the drill met the RTO, and what evidence should be added?
No. The measured recovery is complete only when the service can perform its required work, so include access repair, network and application configuration, validation, and traffic readiness in the RTO measurement. Record the 52-minute database restore as a component, then measure end-to-end recovery in a safe drill. The database copy alone does not prove that the service is recoverable.
:::

:::exam-lens Exam focus
- Translate business RPO and RTO statements into backup and recovery controls.
- Match regional failure, logical corruption, and deletion to suitable recovery paths.
- Compare restoring to a new target with overwriting an existing target.
- Include location, key access, IAM, and application dependencies in a recovery plan.
- Use measured restore drills to determine whether the design meets stated objectives.
:::

## Summary

- RPO and RTO are business targets that must be validated with a complete recovery exercise.
- Backup location and retention should match the outage scope and time to detect a problem.
- A restore target inherits database configuration, but the application’s surrounding dependencies need separate recovery.
- PITR, backups, and replicas address different failure modes.
- A useful drill records actual elapsed time, data checks, access gaps, and corrective owners.
