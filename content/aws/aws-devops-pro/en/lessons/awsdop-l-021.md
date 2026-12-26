---
id: awsdop-l-021
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-3-3
lang: en
title: Translate RTO and RPO into a recovery design
summary: Translate RTO and RPO into a recovery design. Apply the business requirement to metric, capacity, and operational
  controls.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/wellarchitected/2024-06-27/framework/rel-13.html
  title: REL 13. How do you plan for disaster recovery (DR)?
  checked: '2026-12-13'
  expect:
  - RTO and RPO are your objectives
  - Automate recovery
- url: https://docs.aws.amazon.com/prescriptive-guidance/latest/strategy-database-disaster-recovery/defining.html
  title: Defining your disaster recovery strategy
  checked: '2026-12-13'
  expect:
  - Pilot light
  - Warm standby
- url: https://docs.aws.amazon.com/AmazonRDS/latest/gettingstartedguide/managing-backup-restore.html
  title: Backing up and restoring your Amazon RDS DB instance
  checked: '2026-12-13'
  expect:
  - restore your database to any second within your backup retention period
  - Amazon RDS creates a new instance
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
  title: Replicating objects within and across Regions
  checked: '2026-12-13'
  expect:
  - doesn't replicate any objects that existed in the bucket before you set up replication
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
A payroll provider must restore its service after a regional outage. Finance accepts a short period of lost transactions, but payroll processing must resume within a defined window. The platform team has backups, yet no one has shown that the alternate Region can meet either target.
:::

## What you need to know

### Define the recovery objectives first
Recovery time objective (RTO) is the maximum acceptable time to restore a workload after disruption. Recovery point objective (RPO) is the maximum acceptable amount of data loss measured in time. They describe different business impacts. A system can meet RTO by restarting quickly while still losing more recent writes than the business accepts. Conversely, frequent replication can reduce data loss while the service remains unavailable for hours during reconstruction.

Set targets with the service owner and data owner. Identify what counts as an outage, when the clock starts, what functions must return, and how recovery is measured. A database becoming available does not necessarily mean customers can complete a transaction. Include dependencies such as identity, networking, DNS, secrets, queues, and external integrations. Record acceptable degraded modes separately from full restoration.

### Select the recovery pattern
Backup and restore stores recovery points and deploys much of the application after an event. It can suit workloads with longer recovery windows and lower continuity needs. Pilot light keeps core data services or essential components ready while other capacity is started during recovery. Warm standby runs a reduced but functional version in another Region and scales up when needed. Multi-site active-active serves traffic in multiple Regions and can provide very low recovery time, but it introduces more synchronization and operational complexity.

These labels do not guarantee a specific RTO or RPO. Actual results depend on data replication, infrastructure deployment, quota availability, routing, application startup, and operator decisions. AWS recovery guidance describes increasing cost and complexity as recovery becomes faster. Choose a pattern by comparing the tested result against the approved objective, not by choosing the most elaborate architecture by default.

Data protection must match the recovery point. Amazon RDS automated backups support point-in-time recovery within the retention period. A point-in-time restore creates a new DB instance and leaves the original intact, which supports validation before redirecting production. Amazon S3 live replication copies new and updated objects asynchronously. It does not automatically copy objects that existed before replication was enabled; use S3 Batch Replication for existing objects. Asynchronous replication means a replica may lag, so confirm actual replication status and latency before relying on it as the recovery point.

### Account for recovery dependencies
A recovery Region needs more than copies of compute and data. Maintain infrastructure definitions, deployment artifacts, configuration, permissions, certificates, and operational access. Check service quotas and resource availability in the alternate Region. Store required secrets through an approved mechanism and verify that the recovery role can use them without granting broad permanent access. Keep recovery procedures versioned and review changes whenever the primary environment changes.

Routing is also part of recovery. Route 53 health checks and routing policies can direct DNS responses based on endpoint health, but DNS caching and client behavior affect the time users observe a change. Health checks should represent usable service, not just a live network port. A shallow check might pass while the application cannot reach its database. Validate each endpoint and include a deliberate manual decision point when false failover would cause greater harm.

## How it works in practice

### Worked target comparison
A service owner states that a full regional outage may cause at most ten minutes of data loss and must restore critical reads within thirty minutes. These are candidate RPO and RTO values, not yet proof that a strategy meets them. Backup and restore may require too much provisioning time. A pilot light might keep data replication active but still require capacity and application startup. A warm standby may reduce startup time, but the team must test whether its reduced capacity can serve critical reads.

Break the RTO into measured steps: declare, decide, provision or scale, promote or restore data, validate, and route traffic. If each step has a worst-case duration, the sum must fit the objective with a reserve for uncertainty. Document whether degraded read-only operation qualifies as service restored. Define which data writes are accepted during failover and how operators prevent split-brain behavior when the primary Region becomes reachable again.

## Comparison

| Recovery pattern | Prepared state | Typical trade-off |
|---|---|---|
| Backup and restore | Recovery points | More restoration work after disruption |
| Pilot light | Core components and replicated data | Some capacity starts during recovery |
| Warm standby | Reduced functional environment | Faster scale-up with ongoing readiness cost |
| Active-active | Multiple serving Regions | Complex data and traffic coordination |

### Recovery choice review
A business owner should approve both objectives and the acceptable degraded mode. If critical reads can return while writes are paused, the workload may recover useful service before every component is fully restored. Record this as a deliberate service mode with clear user communication and controls. Do not count an internal health endpoint as restored service if key workflows still fail.

Review whether recovery points meet retention and isolation needs. A backup in the same account can be exposed to the same administrative error or compromised credentials as the source. Cross-account copies and vault controls can improve separation, but the recovery role must still be able to access and decrypt them. Confirm the selected strategy against the threat model, regional requirements, and actual restore process. Recovery design is a business trade-off supported by technical evidence.


### Translate recovery objectives into a test

A recovery objective becomes useful when the team can measure it during an exercise. Define the start event, the point at which the service counts as restored, and the evidence source before the test begins. For example, a database becoming available is not enough if the application cannot authenticate or complete a representative read. Record timestamps for restore initiation, data availability, application validation, and traffic readiness. Compare the total elapsed time with the approved recovery time objective and compare the recovered records with the last known source state to estimate the data gap.

Choose a test scope that exposes real dependencies while controlling customer impact. A tabletop can validate decision ownership and contact paths, while a nonproduction restore can validate access, encryption, and procedure steps. A failover exercise can test routing and application behavior, but it needs a rollback plan and a clear point at which the exercise stops. Capture failed steps as corrective work with an owner and retest date. A passed test only supports the tested configuration and scope; after a significant architecture or permission change, decide whether the evidence is still current.

:::predict The alternate Region has current application artifacts, but the latest restore exercise took 74 minutes and the business recovery target is 45 minutes. What should the change review conclude?
The current design has not demonstrated the required RTO. Treat the measured 74 minutes as a gap, identify which restore and validation steps consume time, then test a bounded improvement and measure from incident declaration through usable service. Do not claim compliance from the presence of backups or a warm environment.
:::

:::warning Common pitfalls
- Treating RTO and RPO as interchangeable measures.
- Selecting a recovery label without measuring actual workflow time.
- Assuming asynchronous replicas contain the newest writes.
- Forgetting identity, keys, quotas, and deployment artifacts in the recovery Region.
- Assuming DNS changes instantly affect every client.
:::

:::exam-lens Exam focus
- Distinguish RTO from RPO and derive both from business impact.
- Compare backup and restore, pilot light, warm standby, and active-active.
- Identify data replication and routing constraints in a regional recovery plan.
:::

## Summary

- RTO limits restoration time; RPO limits acceptable data loss.
- Recovery strategy follows business targets and tested dependencies.
- Backup and replication features have different timing and coverage behavior.
- Include routing, identity, quota, and validation in the recovery design.
