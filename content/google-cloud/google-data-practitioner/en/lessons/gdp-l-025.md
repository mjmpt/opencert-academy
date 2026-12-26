---
id: gdp-l-025
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-4.3
lang: en
title: Plan backups and recovery points for workloads
summary: Set recovery objectives, select backup coverage, and test restoration against workload needs.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/backup-disaster-recovery/docs/concepts/backup-dr
  title: Backup and DR overview
  checked: '2026-12-13'
  expect:
  - Backup vault enforces write once, read many (WORM) immutability and indelibility
- url: https://docs.cloud.google.com/storage/docs/availability-durability
  title: Data availability and durability
  checked: '2026-12-13'
  expect:
  - Object writes to a bucket are only confirmed as successful after data has been redundantly stored
- url: https://docs.cloud.google.com/storage/docs/locations
  title: Bucket locations
  checked: '2026-12-13'
  expect:
  - The location type determines how your data is replicated and priced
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
A regional food distributor runs a Cloud SQL inventory database and a reporting workload on Compute Engine. During a change review, the team discovers that a successful daily backup job has never been restored into a clean project. The service owner asks for defensible recovery points, a tested restore process, and protection from accidental deletion.
:::

## What you need to know

:::predict A daily backup job reports success for the inventory database, but the change record contains no restore timestamp, integrity check, or application sign-in result; what evidence is missing before the owner can claim the recovery target is met?
A representative restore test must record elapsed recovery time and validate database contents and application behavior against the owner's RPO and RTO. A successful backup status demonstrates job completion, not usable recovery within the required window.
:::

### Replication, backup, and recovery solve different failures
A copy of data in another location can improve availability during infrastructure disruption, but it may reproduce an unwanted change or deletion. A backup preserves a point in time for recovery from logical corruption, operator error, or malicious modification. A recovery design should identify the failure being addressed, recovery point objective (RPO), and recovery time objective (RTO). RPO is the maximum acceptable data loss measured in time. RTO is the maximum acceptable time to restore service. The business owner sets these targets; the platform design must show how it meets them.

Google Cloud Backup and DR is a managed service for centralized backup and recovery across supported Google Cloud and hybrid workloads. It uses backup plans to link protected workloads to a backup vault and define frequency, window, and retention through backup rules. Backup vault storage is Google-managed and isolated, with controls for immutable and indelible backups and enforced retention. Self-managed storage gives the customer more direct responsibility for storage resources. Choose based on operational ownership, compliance, workload support, and recovery requirements.

Backup consistency affects recoverability. A crash-consistent point captures storage as if the system stopped suddenly. An application-consistent point coordinates with the workload so its data is in a consistent state. The supported consistency options vary by workload. A database restore requirement should be matched to the documented support and the application's own recovery process. A successful job status alone does not prove that the restored service starts correctly or contains the expected records.

### Test the full recovery path
A backup schedule is only one part of recovery. The team also needs a destination project or environment, network and identity configuration, application secrets, dependencies, DNS or routing changes, and a validation checklist. A restore may require permissions different from backup creation. Keep restore authority separate and narrowly assigned where practical, and monitor both failed jobs and policy compliance.

Use a restore test to measure actual RTO. Select a representative point, recover into an isolated project, validate database integrity and application behavior, and record elapsed time. The test should include the person who owns the application, not only the storage administrator. Document any manual steps that would be hard to remember during an outage. A test that stops after the console reports completion does not validate end-user recovery.

Backup vault retention and immutability protect stored recovery points from modification or early deletion according to their configured controls. These protections help against accidental or malicious changes, but they do not prove that the chosen point is useful, that the data is complete, or that a workload can be recovered in time. Protect the backup administration plane with least privilege and verify the retention configuration against policy.

## How it works in practice

The distributor sets the inventory database target at an RPO of one day and an RTO of four hours. Those numbers are business requirements for this example, not product guarantees. The platform team confirms supported Cloud SQL protection methods, chooses a backup plan with an appropriate schedule and retention, and places recovery points in a vault location compatible with the source workload. It separately protects the Compute Engine reporting service and records application-consistency needs.

The team maps each requirement to a check:

```text
Requirement: restore inventory after operator error
Recovery point: latest validated point before the error
Restore target: isolated recovery project
Validation: database opens, row counts reconcile, application health check passes
Evidence: job record, restore duration, owner sign-off, follow-up actions
```

During a quarterly exercise, an operator selects a recovery point from before a controlled test change, initiates restore into the isolated project, and records the time from request to usable service. The database owner runs integrity checks and confirms a known transaction is present. The network owner verifies that the recovery environment is not exposed to production users before approval. After validation, the team removes temporary test resources under its change process and updates the runbook.

For a real incident, the incident lead chooses a point consistent with the data-loss tolerance, confirms whether the source is still trustworthy, and restores to an approved target. If the primary project is compromised, restoring into that same administrative boundary may carry risk. Cross-project recovery can support isolation or migration when the selected workload and configuration allow it. The team then changes traffic only after application checks pass. Keeping the original system available for investigation can preserve evidence and avoid a rushed overwrite.

The operational dashboard should show whether the expected backups exist, whether jobs failed, whether the plan remains assigned to newly created resources, and whether restore tests are current. Cloud Logging and Monitoring can support job visibility. An owner should receive actionable alerts with the workload name, last successful point, and escalation path. A policy that silently stops protecting a newly provisioned database is a coverage gap even if old backups remain healthy.

### Compare recovery mechanisms

| Mechanism | Main protection | What it does not establish by itself |
| --- | --- | --- |
| Scheduled backup | Point-in-time recovery after data loss or corruption | That the restore succeeds within target time |
| Backup vault | Isolated backup storage with retention and immutability controls | That the protected workload is fully recoverable |
| Replication | Data availability across selected infrastructure locations | Recovery from replicated logical deletion or corruption |
| Restore exercise | Evidence for recovery steps and measured duration | Future success without ongoing monitoring and retesting |

Combine mechanisms according to failure mode. The service owner should approve the target and the evidence expected from each test.

:::warning Common pitfalls
- Treating a green backup job as proof of recovery confuses capture with restore. Recover a representative point and validate the application.
- Replicating corrupted data can carry the bad state to another location. Keep independent backup points and choose a clean recovery point.
- Setting RPO and RTO from technical defaults ignores business impact. Have the service owner state and approve targets.
- Selecting a backup location without checking source compatibility can block configuration. Verify supported locations for the workload.
- Restoring into the compromised project can reintroduce administrative risk. Use an isolated or alternate project when the incident requires it.
- Protecting only existing workloads misses new resources. Monitor plan assignment and coverage continuously.
:::

:::exam-lens Exam focus
- Distinguish backup recovery from geographic redundancy and replication.
- Relate RPO to acceptable data loss and RTO to service restoration time.
- Select centralized backup plans and vaults when managed protection and retention are needed.
- Match consistency and restore options to supported workload behavior.
- Recognize that backup success requires restore testing and application validation.
:::

## Summary

```oca-lab
{
  "id": "gdp025-restore-readiness-branch",
  "type": "branch",
  "title": "Review a recovery claim",
  "start": "job",
  "nodes": {
    "job": {
      "prompt": "A database backup completed successfully last night. The owner asks whether the service meets its recovery objectives, but no restore test is recorded. What should the change reviewer request?",
      "choices": [
        {"label": "Accept the backup status as proof that the database can be restored in time", "verdict": "avoid", "outcome": "The claim is unsupported because job completion does not measure recovery.", "explain": "The status shows that the backup job completed. It says nothing about restore permissions, application dependencies, data integrity, or elapsed recovery time."},
        {"label": "Schedule an isolated restore and validate both the data and the service against the owner's objectives", "verdict": "best", "outcome": "The review will have evidence of a usable recovery path.", "explain": "A restore exercise tests the path that the business depends on and provides measured timing. Include the application owner and document the selected recovery point.", "next": "protection"}
      ]
    },
    "protection": {
      "prompt": "The isolated restore succeeds, but the team finds backup administrators can shorten retention. What control should the owner examine next?",
      "choices": [
        {"label": "Review backup vault retention and immutability settings against the approved retention policy", "verdict": "best", "outcome": "The team can assess whether recovery points have the intended protection from early change or deletion.", "explain": "A usable restore proves recoverability for the tested point. It does not show that the required retention protections are enforced, so inspect the configured vault controls and administrative access."},
        {"label": "Increase the backup frequency and assume that more copies prevent early deletion", "verdict": "avoid", "outcome": "Frequency does not resolve the retention-control gap.", "explain": "More frequent points may improve the available recovery window, but they do not establish protection against changing or removing retained points. Review the configured retention and immutability controls."}
      ]
    }
  }
}
```

- Define RPO and RTO with service owners before selecting a protection design.
- A backup is a recovery point; replication primarily provides location redundancy and availability.
- Backup plans specify protection behavior, and vaults provide an isolated storage boundary.
- Job completion does not prove application recovery.
- Test restores in an appropriate environment, measure elapsed time, and record evidence.
- Monitor both backup health and workload coverage.
