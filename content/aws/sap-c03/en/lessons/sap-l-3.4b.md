---
id: sap-l-3.4b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-3.4]
lang: en
title: "Storage and database cost architecture: tiering systems end to end"
summary: "Tiering joins retention time with access frequency. Every copy location belongs in the same matrix. Idle warehouse and dev capacity are scheduling waste. Backup copies need lifecycle and expiry like primaries. Deletion on schedule is a cost and risk control."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (Amazon S3)"
    checked: 2026-12-10
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS)"
    checked: 2026-12-10
    expect: ["storage class"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
    title: "What is AWS Backup (AWS)"
    checked: 2026-12-10
    expect: ["aws backup"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon Relational Database Service (AWS)"
    checked: 2026-12-10
    expect: ["relational database service", "amazon rds"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift (AWS)"
    checked: 2026-12-10
    expect: ["redshift"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Welcome.html
    title: "Amazon DynamoDB (AWS)"
    checked: 2026-12-10
    expect: ["dynamodb"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A data platform lands raw files in S3, keeps them hot for seven years, copies them nightly into Redshift with always on clusters, backs up every snapshot twice across Regions, and serves a reporting API from the transactional database. Total storage and database spend grows while nobody can state the retention need per dataset. You need an end to end tiering design where each tier earns its cost with a stated retention and access need.
:::

## What you need to know

### Tiering data by retention and access jointly

Storage tiering joins two axes: how long data must be kept and how often it is accessed. Hot operational data serves users now and belongs on fast priced tiers with short retention. Warm analytical data serves reports for months and belongs on infrequent access classes or storage optimised warehouse capacity. Cold archive data serves audit and legal retention and belongs on Glacier classes with retrieval latency accepted, or on backup vaults with lifecycle expiry. Expired data belongs nowhere and its deletion is scheduled, because retaining data beyond need pays storage cost and increases breach and discovery scope at the same time.

End to end tiering assigns every dataset a row in a retention and access matrix before tools are chosen. Records with regulatory retention get archive tiers plus Object Lock where immutability is required. Telemetry and logs get short hot retention, transition to infrequent access, then expire, because log value decays faster than log volume grows. Media originals stay in cheaper classes while derivatives and hot proxies serve editing. The matrix is a finance and compliance artefact that engineering implements with lifecycle rules, backup plans and warehouse schedules, and it is reviewed when the business retention rules change rather than once at platform launch.

Retention matrices fail when they describe datasets in business language that tooling cannot execute. Each matrix row must translate into enforceable settings: S3 lifecycle rules with named prefixes, backup plan selections by tag, warehouse pausing schedules, and copy rules with destination Regions that residency allows. Automated verification closes the loop, because a matrix claiming thirty day log expiry while lifecycle rules cover only one of three log buckets produces compliant paperwork over non compliant storage. Cost reporting by dataset then proves the matrix is saving what it claims, with storage classes and backup copies attributed through the same tags the matrix assigns. Review triggers need operational definitions as well, such as access pattern shifts measured by storage class analysis rather than annual opinion surveys. Deletion verification belongs in the same cycle, sampling expired datasets across primary, replica, backup and analytics copies to prove expiry actually happened everywhere. Estates that run this quarterly loop treat tiering as a living control system, while estates that set lifecycle rules once at launch accumulate expensive exceptions with every new dataset that arrives outside the original design.

### Warehouse and database capacity scheduling

Amazon Redshift costs follow node hours under provisioned clusters or managed storage and compute usage under serverless, so an always on development or nightly reporting cluster pays for idle hours every night. Pausing clusters outside use windows, scheduling loads into batch windows, and separating production serving capacity from development capacity are direct architecture savings. Storage choices between RA3 instances with managed storage tiers and dense compute shapes follow data volume and query patterns measured in the system tables. Concurrency scaling and workload management settings affect how much capacity a given query pattern needs, which changes the bill without changing retention.

Operational databases follow the same scheduling honesty. Development and test instances that run twenty four hours a day all month are priced like production while serving a fraction of the value. Start stop schedules outside working hours, smaller shapes for non production, and snapshot based refresh from production instead of permanent read replicas cut the non production estate hard. Aurora serverless versions and DynamoDB infrequent access tables extend the pattern to variable workloads. The exam expects cost answers to name the meter that scheduling actually reduces, such as node hours, rather than invoking lifecycle as a generic incantation.

### Backup copies as priced tiering decisions

Backups are storage with a recovery purpose, so backup tiering follows recovery objectives per dataset. AWS Backup plans express retention, lifecycle transition to colder vault storage, and cross account or cross Region copy rules. Copying every backup to a second Region doubles backup storage cost and supports Region loss recovery, which is correct for datasets whose recovery objective demands it and waste for dev data that can be recreated. Snapshot copies of EBS volumes, RDS automated backups, DynamoDB point in time recovery windows and S3 replication each carry independent charges that the tiering matrix must acknowledge.

Restore testing feeds back into tiering. A dataset restored quarterly from a glacier class vault has a proven cold path, while a dataset whose restore would miss its objective needs warmer copies or replication. Deletion schedules must align copies: expiring the primary while a forgotten cross Region backup copy remains retains regulated data beyond policy and keeps paying for it. The professional storage cost design therefore maintains one matrix covering primary storage classes, warehouse capacity schedules, backup retention and copies, replication scope and expiry, reviewed jointly by finance, compliance and platform owners.

## How it works in practice

Build the tiering matrix per dataset and enforce it with lifecycle rules, backup plans and warehouse schedules. The command block lists Redshift clusters so idle capacity can be scheduled or paused.

```bash
aws redshift describe-clusters --region us-east-1
aws backup list-backup-plans --region us-east-1
```

Step 1: inventory datasets with owner, retention required, access frequency measured, recovery objective and current tier locations including every backup and replica copy.

Step 2: set S3 lifecycle transitions and expirations per dataset row, move cold masters to the proven archive class, and schedule log expiry that ends hot retention automatically.

Step 3: schedule Redshift development and reporting capacity into use windows, pause clusters outside them, and rightsize production capacity from query history in the warehouse system tables.

Step 4: align AWS Backup vault lifecycle and copy rules to the same matrix, delete expired copies across Regions, start stop non production databases on schedules, and rehearse one cold restore to prove the archive path.

### Comparison

| Dataset class | Tier pattern | Review trigger |
| --- | --- | --- |
| Hot operational records | Frequent access class with short operational retention | Access pattern cools measurably |
| Warm reporting data | Infrequent access or scheduled warehouse capacity | Report cadence or retention rule changes |
| Cold audit archive | Glacier class with Object Lock where required | Legal retention expires |
| Backups per dataset | Vault lifecycle matched to recovery objective | Restore test proves a colder path works |
| Expired data | Scheduled deletion in every copy location | No review needed, deletion is the policy |

:::predict A backup review finds several old snapshots with no linked workload owner, while the recovery plan still requires a recent restore point for one production system. What is the safe cost action?
Map each snapshot to its workload and recovery requirement, retain the restore points required by the approved policy, and ask owners to confirm unlinked copies before expiry. Apply lifecycle controls only after a restore test confirms the retained chain meets recovery objectives.
:::

:::warning Common pitfalls
- Tiering the primary bucket while forgotten cross Region backup copies keep billing.
- Running nightly reporting clusters around the clock including idle nights.
- Retaining non production databases at production size and schedule by inertia.
- Keeping data beyond retention because deletion was never scheduled anywhere.
- Choosing archive tiers without proving the restore path and its retrieval time.
:::

:::exam-lens Exam focus
- Build one retention and access matrix covering primaries, warehouses, backups and copies.
- Enforce tiers with lifecycle rules, backup vault policies and capacity schedules.
- Price warehouse and database capacity by actual use windows.
- Expire data in every location when retention ends.
- Prove cold restores so archive savings are real.
:::

## Summary

- Tiering joins retention time with access frequency.
- Every copy location belongs in the same matrix.
- Idle warehouse and dev capacity are scheduling waste.
- Backup copies need lifecycle and expiry like primaries.
- Deletion on schedule is a cost and risk control.
