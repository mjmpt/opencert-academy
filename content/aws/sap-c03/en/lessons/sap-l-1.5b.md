---
id: sap-l-1.5b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-1.5]
lang: en
title: "Data architecture patterns: replication, partitioning and recovery of data stores"
summary: "Multi AZ protects the zone, replicas scale the reads. Asynchronous replication always carries a data loss window. Key design decides whether a distributed store scales evenly. Backups answer logical mistakes that replication copies faithfully. Recovery objectives are only real when a restore has been timed."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon Relational Database Service (AWS)"
    checked: 2026-12-10
    expect: ["relational database service", "amazon rds"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
    title: "Amazon Aurora (AWS)"
    checked: 2026-12-10
    expect: ["amazon aurora", "aurora"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.html
    title: "Amazon DynamoDB: How it works (AWS)"
    checked: 2026-12-10
    expect: ["amazon dynamodb"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
    title: "Replicating objects (Amazon S3)"
    checked: 2026-12-10
    expect: ["replication"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
    title: "What is AWS Backup (AWS)"
    checked: 2026-12-10
    expect: ["aws backup"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (Amazon S3)"
    checked: 2026-12-10
    expect: ["lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A growing service stores orders in a relational database. Month end reporting slows checkout, a marketing blast saturates the primary, and the disaster recovery test shows backups exist but nobody has timed a full restore to a clean account. Leadership wants read scaling, protection against a zone failure, and a tested recovery story with clear limits for data loss and downtime. You need replication and recovery patterns with their exact guarantees.
:::

## What you need to know

### Availability replication is not read scaling

A Multi AZ deployment keeps a synchronous standby in another Availability Zone and fails over to it automatically, protecting availability within the Region while the primary accepts writes. Data is replicated synchronously enough that the standby can take over with minimal loss, at the cost of some write latency. A read replica is an asynchronously replicated copy optimised for reads. It scales read throughput and offloads reporting, but lag means reads can be stale, and a replica in the same Region does not provide the same automatic failover semantics unless promoted deliberately with application changes. Cross Region read replicas extend the same asynchronous pattern across Regions for disaster recovery and for regional reads, with lag that must be measured.

Confusing these three mechanisms produces wrong exam answers and wrong production incidents. downtime tolerance with no data loss tolerance inside one Region points to Multi AZ. Read throughput for reporting points to replicas. Recovery in another Region points to cross Region replication or backups with a restore process, each with downtime and data loss implications. Aurora replicates storage across zones and can add Aurora Replicas and a global database with cross Region replication, each with its own lag and failover behaviour. DynamoDB global tables replicate item changes between Regions asynchronously for multi Region active designs. The design states, per mechanism, what fails, what is lost, and how traffic moves.

### Partitioning and scaling inside a data store

DynamoDB distributes items across partitions by hash of the primary key. A well distributed key spreads load, while a key based on a timestamp or a small set of values concentrates traffic on few partitions and creates hot spots that throttling exposes. Composite keys and sorting behaviour determine which queries are efficient single item or range operations and which force scans. Secondary indexes support alternative query patterns at write cost. When a single table shape cannot serve conflicting patterns cleanly, separate tables per query pattern are often the professional answer, a pattern sometimes called single table design in reverse. The point is that key design is query design.

Relational scaling follows a different path. Vertical scaling and storage optimisation serve many workloads, read replicas scale reads, and partitioning or sharding by tenant serves extreme cases at the price of cross shard joins. Aurora storage separation allows compute scaling largely independently of storage growth. ElastiCache cluster mode shards keys across nodes so memory and throughput scale with node count. In every case the design must name the unit of distribution, the routing of a request to that unit, and the behaviour when one unit is hot or failed. Generic claims about infinite scale without a distribution unit fail professional scrutiny.

### Backup, restore and retention as recovery design

Backups protect against logical loss such as accidental deletes and corruption, which replication faithfully copies. Managed backup services such as AWS Backup centralise plans across services and accounts, with vaults, retention rules and copy actions to another vault or Region. Point in time restore options for RDS, Aurora and DynamoDB allow recovery to a moment before the damaging event, within the service retention window. S3 versioning preserves prior object versions, Object Lock supports immutability requirements, and lifecycle rules move aged data to cheaper classes or expire it according to policy.

Recovery design is quantified by recovery point objective, the maximum data loss measured in time, and recovery time objective, the maximum restoration downtime. A backup schedule sets the recovery point floor. Replication can shrink both numbers at higher cost and complexity. The restore procedure, tested into an isolated account with its own stakeholders and timing, converts those numbers from assertions into measurements. Data residency and deletion requirements also shape copies: a cross Region backup may violate residency rules, and retention must satisfy legal hold while still expiring data that policy says to delete. The exam expects candidates to pair each protection mechanism with the failure it actually covers.

## How it works in practice

Configure the order database for Multi AZ availability, add a reporting replica, and start a tested backup routine. The command block switches an RDS instance to Multi AZ and creates a read replica for reporting.

```bash
aws rds modify-db-instance --db-instance-identifier orders-primary --multi-az true --region us-east-1
aws rds create-db-instance-read-replica --db-instance-identifier orders-reporting --source-db-instance-identifier orders-primary --region us-east-1
```

Step 1: enable Multi AZ on the primary for zone failure protection, and confirm application connection handling survives the endpoint DNS change during a controlled failover test.

Step 2: create a read replica for month end reporting and point report jobs at it. Measure replica lag during the marketing blast and set the reporting freshness expectation from that measurement.

Step 3: place RDS automated backups and DynamoDB point in time restore under an AWS Backup plan in the vault account, with copy rules that respect data residency. Record retention periods per data class.

Step 4: rehearse recovery. Restore the database and a DynamoDB table into an isolated account to a point before a simulated deletion, time the operation, and record the achieved recovery point and recovery time against the objectives leadership set.

### Comparison

| Mechanism | Covers | Does not cover |
| --- | --- | --- |
| Multi AZ deployment | Loss of one Availability Zone | Accidental data deletion replicated to the standby |
| Read replica | Read throughput and reporting offload | Strong consistency for read your writes flows |
| Cross Region replica or global table | Region loss with ongoing replication | Zero data loss, because replication is asynchronous |
| Point in time restore | Logical corruption before a chosen moment | Instant recovery, restore takes time to complete |
| S3 versioning and Object Lock | Object overwrite and tamper resistance | Availability of the application tier itself |

:::predict The reporting replica shows a 14 minute lag during the marketing burst, while leadership asks whether last night’s backup proves recovery readiness. Which evidence answers each concern?
The lag measurement answers freshness for the reporting workload, so the team should confirm whether its reports tolerate that delay and adjust the read path or capacity if they do not. It does not prove recovery readiness. A timed restore into an isolated account, measured against the recovery point and recovery time objectives, provides that evidence. Replication can copy an accidental delete, so the backup restore test must include a point before the simulated error. Record the observed lag, restore duration, recovered timestamp and any application changes needed to reconnect. Those measurements expose limits that a backup job status alone cannot show.
:::

:::warning Common pitfalls
- Calling a read replica a high availability solution for writes, when the primary still accepts all writes alone.
- Expecting zero data loss from an asynchronous cross Region replica during a sudden Region failure.
- Designing DynamoDB keys from a timestamp that concentrates all writes on hot partitions.
- Keeping backups only in the same account and Region as production data with no isolated restore test.
- Replicating logically deleted data and being surprised that replication does not protect against mistakes.
:::

:::exam-lens Exam focus
- Distinguish Multi AZ availability, read replicas for throughput and cross Region copies for disaster recovery.
- State data loss and lag behaviour for every asynchronous mechanism.
- Design distribution keys from the query pattern to avoid hot partitions.
- Use backups and point in time restore for logical loss, tested by timed restores.
- Quantify recovery point and recovery time for each data store.
:::

## Summary

- Multi AZ protects the zone, replicas scale the reads.
- Asynchronous replication always carries a data loss window.
- Key design decides whether a distributed store scales evenly.
- Backups answer logical mistakes that replication copies faithfully.
- Recovery objectives are only real when a restore has been timed.
