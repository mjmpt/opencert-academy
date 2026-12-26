---
id: awsdop-l-022
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-3-3
lang: en
title: Automate and prove recovery procedures
summary: Automate and prove recovery procedures. Apply the business requirement to metric, capacity, and operational
  controls.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonRDS/latest/gettingstartedguide/managing-backup-restore.html
  title: Backing up and restoring your Amazon RDS DB instance
  checked: '2026-12-13'
  expect:
  - Amazon RDS creates a new instance
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html
  title: Restore testing with AWS Backup
  checked: '2026-12-13'
  expect:
  - automated and periodic evaluation of restore viability
  - monitors the time taken to complete the restore
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
  title: Replicating objects within and across Regions
  checked: '2026-12-13'
  expect:
  - doesn't replicate any objects that existed in the bucket before you set up replication
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover-types.html
  title: Active-active and active-passive failover
  checked: '2026-12-13'
  expect:
  - active-passive failover
  - stop including it when responding to queries
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain3.html
  title: 'Content Domain 3: Resilient Cloud Solutions (AWS Certification)'
  checked: '2026-12-13'
  expect:
  - Implement automated recovery processes to meet RTO and RPO requirements.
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
A regional service has a documented recovery runbook, but its last exercise ended when the team discovered that the backup role could not restore encrypted snapshots. The operations lead wants repeatable restoration, measured completion time, and safe validation before any traffic switch.
:::

## What you need to know

### Turn a runbook into controlled automation
Automated recovery should reduce delay and missed steps while preserving authorization and decision controls. Separate detection, decision, execution, and validation. An alarm can notify responders or start a bounded workflow, but a signal alone should not always trigger destructive actions. Define the conditions that allow automated failover, the conditions requiring approval, and the person who can stop the workflow. Use least-privilege roles scoped to the recovery tasks and log each action.

A recovery workflow commonly prepares the target environment, restores data, checks application readiness, and changes traffic routing. Infrastructure as code can recreate networks, compute, and policy consistently. Keep application artifacts and configuration available in the recovery location. Restoration must account for encryption keys, grants, parameter settings, DNS records, and service quotas. An encrypted backup that the recovery role cannot decrypt is not a usable recovery point.

### Test restore, not just backup completion
A successful backup job confirms that a backup operation completed. It does not prove that the application can start from that recovery point or that the restored data is correct. AWS Backup restore testing can schedule periodic restore jobs and monitor job duration. A test plan selects resources and recovery points, then records job outcomes. Use a designated test account or isolated network where appropriate, and set cleanup and ownership controls for restored test resources.

Amazon RDS point-in-time recovery creates a new instance. That gives the team a safe target for validating schema, application connectivity, and representative records before changing production traffic. Choose a recovery timestamp that demonstrates the required RPO. Compare the restored point with transaction logs or business records, and measure from the declared recovery start to a usable service. Include DNS or routing time if it is part of the service objective.

S3 replication tests must account for asynchronous behavior. Check replication status for representative objects and distinguish live replication from Batch Replication of historical objects. A recovery exercise should verify access policies and object ownership as well as object presence. If a failover Region receives writes, plan how those writes reconcile after the primary returns. Two-way replication can support bidirectional flows when configured and tested for the workload, but conflict handling remains an application concern.

### Measure and improve the process
Record the timestamps for incident declaration, recovery decision, infrastructure readiness, data availability, application validation, and user traffic restoration. Those measures reveal which phase consumes the RTO. Record the newest recoverable data point and compare it with the disruption time to estimate achieved RPO. A test passes only when the observed outcomes satisfy the approved targets and critical integrity checks.

Practice both planned and unplanned paths. A controlled exercise can disable a test dependency, restore from a selected recovery point, or exercise routing controls in an isolated environment. Define scope, abort conditions, communications, and evidence collection before the exercise. Start with a low-risk environment and progressively test realistic failure modes. A tabletop review checks understanding, but it does not replace a technical restore that proves credentials, data, and automation work.

After each exercise, correct the runbook and automation, assign owners, and repeat the failed portion. Track drift between Regions, including AMIs, task definitions, policies, database parameters, and secrets. A recovery environment that was last updated months ago may not run the current release. Treat the recovery configuration as a production change stream with review and monitoring.

## How it works in practice

### Example recovery sequence
For a database-backed application, a controlled sequence might be: declare the incident, freeze or fence writes to prevent conflicting updates, select a recovery point, restore into the recovery Region, apply infrastructure configuration, run integrity checks, validate application health, and update traffic routing. The precise order depends on the database and replication method. A recovery role should have the needed restore and key permissions before an incident, with access monitored and tested.

Collect machine-readable evidence where possible: restore job identifiers, selected recovery point, timestamps, health results, approval identity, routing change, and cleanup confirmation. Store evidence where the incident team can access it during a Region disruption. Do not make a test report depend on the same primary service being recovered. When a test creates temporary resources, ensure the cleanup process cannot select production resources and verify that it completed.

## Comparison

| Evidence | What it establishes | What it does not establish |
|---|---|---|
| Backup job success | A backup operation completed | Application restore is usable |
| Restore test result | Resource restoration and duration | Business data integrity unless validated |
| Health check | Configured endpoint responds as expected | All customer workflows succeed |
| Failover exercise | Recovery sequence was executed | Future releases remain recoverable without retesting |

### Operational ownership and evidence
Assign one owner to each recovery dependency: data restore, infrastructure, identity, application validation, and traffic control. A single coordinator maintains the incident timeline and records decisions. Store the procedure and contacts in a location available when the primary Region is unavailable. Use change review to keep the tested procedure aligned with releases, because a harmless-looking IAM or encryption change can block recovery.

Define pass criteria before a test. Examples include successful restore, a query that checks expected records, application smoke tests, achieved RTO, and measured data gap. A test that misses a target is useful evidence, but it is not a pass. Open a corrective action with an owner and due date, then rerun the affected stage. Track recurring failures such as missing grants, stale AMIs, and route configuration drift as operational risks rather than isolated test defects.


### Record the restore as an operational change

A restore can create a new resource with different identifiers, endpoints, or access settings. Update dependent configuration deliberately and keep the original resource available until the application owner confirms the restored service is correct and retention rules allow cleanup. Record the source recovery point, selected destination, encryption key access, and validation evidence in the change record. This creates a trail from the recovery decision to the resource that now serves the workload.

Review restore access separately from backup creation access. A backup operator may be able to create recovery points without being allowed to delete protected copies, while the recovery role needs permission to retrieve and decrypt the selected point. Test these roles using the actual recovery procedure. If access fails, the exercise should identify whether the issue is a missing role, resource policy, key policy, or account boundary. Resolve the cause and repeat the step so the next recovery does not depend on undocumented emergency access.

:::predict The restore test completed, but the application role could not read the restored encrypted database and no one recorded time to usable service. Is this a successful recovery test?
No. Record the test as incomplete for recovery objectives. Repair and verify the test role and key access in the isolated recovery environment, then repeat the restore and application checks while measuring elapsed time. Keep test cleanup scoped to tagged test resources.
:::

```oca-lab
{
  "id": "awsdop-022-branch",
  "type": "branch",
  "title": "Restore validation",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A recovery exercise reports a successful database restore, but the application check failed and the timer stopped at restore completion. What is the next safe step?",
      "choices": [
        {
          "label": "Close the ticket because the restore API succeeded.",
          "verdict": "avoid",
          "outcome": "Application recovery remains unverified.",
          "explain": "The database was restored but the application test failed. The timer also stopped too early."
        },
        {
          "label": "Repeat the isolated test after verifying restore-role and encryption-key access, and measure through application readiness.",
          "verdict": "best",
          "outcome": "The measured interval includes application readiness.",
          "explain": "Check access and restore dependencies in isolation, then measure until the service is usable.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The repeat test now passes application readiness, but elapsed time remains above the recovery objective. What should the report state?",
      "choices": [
        {
          "label": "Mark the objective achieved because the restore completed.",
          "verdict": "avoid",
          "outcome": "The recovery target remains unproven.",
          "explain": "Completion after the target is a missed objective even when the data is usable."
        },
        {
          "label": "Record the measured gap and assign a tested improvement before claiming the objective is met.",
          "verdict": "best",
          "outcome": "The report accurately shows recovery performance.",
          "explain": "The measured overrun gives the owner a specific recovery step to improve and retest."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating backup completion as proof of recoverability.
- Testing restore without validating application and data integrity.
- Failing to measure time from declared incident to usable service.
- Allowing test cleanup to target production resources.
- Leaving recovery-region configuration to drift from current releases.
:::

:::exam-lens Exam focus
- Automate repeatable recovery steps with bounded permissions and decision controls.
- Distinguish a completed backup from a validated restore.
- Use recovery exercises to measure objectives and correct drift.
:::

## Summary

- Recovery automation coordinates preparation, restore, validation, and routing.
- Restore tests provide evidence about viability and elapsed time.
- Measure achieved RTO and RPO against approved targets.
- Keep the recovery environment current and repeat tests after material changes.
