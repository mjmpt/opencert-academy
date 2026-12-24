---
id: clf-l-3.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.4]
lang: en
title: "Databases on AWS: RDS, Aurora, DynamoDB and purpose-built engines"
summary: "Self-managed versus managed databases, relational versus NoSQL, which purpose-built engine fits caching, graphs or documents, and how AWS DMS moves a database with little downtime."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon RDS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["relational database", "Db2"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html
    title: "What is Amazon Aurora? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["serverless", "NoSQL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache? (AWS documentation)"
    checked: 2026-11-24
    expect: ["cache", "Valkey"]
  - url: https://docs.aws.amazon.com/neptune/latest/userguide/intro.html
    title: "What Is Amazon Neptune? (AWS documentation)"
    checked: 2026-11-24
    expect: ["graph"]
  - url: https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html
    title: "What is Amazon DocumentDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MongoDB"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service? (AWS documentation)"
    checked: 2026-11-24
    expect: ["migrate"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html
    title: "Multi-AZ DB instance deployments for Amazon RDS (AWS documentation)"
    checked: 2026-12-24
    expect: ["standby DB instance", "can't use a standby replica to serve read traffic"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instances.html
    title: "describe-db-instances (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes provisioned RDS instances", "DBInstanceIdentifier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Travel Booking Database Modernization
A travel booking platform runs Oracle on two on-premises servers where DBAs burn two days every quarter patching and testing backups, and a failed drive caused a six-hour outage last year. Simultaneously, the mobile team needs a flash-sale shopping cart answering in single-digit milliseconds at any scale, and fraud analysts need to query connected rings of shared credit cards and devices. Matching each access pattern to AWS's **purpose-built managed databases** and **AWS DMS** removes quarterly patch weekends and cuts cutover downtime under an hour.
:::

## Self-managed EC2 databases versus AWS managed database services

Running a database directly on **Amazon EC2** makes sense only when you need OS-level access or an unsupported legacy engine, because you remain responsible for OS/engine patching, backups, replication, and failover. Moving to an **AWS managed database** offloads provisioning, hardware, patching, automated backups, and Multi-AZ failover to AWS while you focus on schemas, queries, encryption choices, and security.

## Purpose-built AWS database decision matrix

| Workload / access pattern | AWS Database Service | Core exam facts |
|---|---|---|
| **Managed relational SQL (6 engines)** | **Amazon RDS** | Supports **MySQL, PostgreSQL, MariaDB, Oracle, Microsoft SQL Server, IBM Db2**; **Multi-AZ** = high availability & automatic failover; **Read Replicas** = scale read performance |
| **Cloud-native MySQL / PostgreSQL at scale** | **Amazon Aurora** | Built for the cloud; **MySQL** and **PostgreSQL** compatible; distributed storage across multiple AZs that auto-grows; **Aurora Serverless** auto-scales compute |
| **Serverless key-value / NoSQL at any scale** | **Amazon DynamoDB** | **Serverless NoSQL** delivering **single-digit millisecond** latency at any scale; On-Demand per-request billing; **Global Tables** for multi-Region replication |
| **Microsecond in-memory caching** | **Amazon ElastiCache** | Managed **Valkey**, Redis OSS, or Memcached caching layer in front of databases (not the system of record) |
| **Durable in-memory Redis/Valkey DB** | **Amazon MemoryDB** | Valkey / Redis OSS compatible in-memory database with full multi-AZ **durability** |
| **Highly connected graph queries** | **Amazon Neptune** | Managed **graph** database for fraud rings, social networks, and knowledge graphs |
| **MongoDB-compatible JSON documents** | **Amazon DocumentDB** | Managed JSON document database supporting **MongoDB** drivers |
| **Petabyte-scale analytical warehouse** | **Amazon Redshift** | Columnar OLAP data warehouse for heavy BI reporting |

## Minimizing downtime with AWS Database Migration Service (AWS DMS)

**AWS DMS** replicates data from an on-premises or cloud database into AWS **while the source database remains online and accepting traffic** (full load plus ongoing change data capture / CDC). DMS supports both **homogeneous** migrations (Oracle -> RDS Oracle) and **heterogeneous** migrations (Oracle -> Aurora PostgreSQL, paired with **AWS Schema Conversion Tool / DMS Schema Conversion** to convert schemas and stored procedures).

```bash
# Read the verified configuration of one training DB instance. This is a read-only request.
aws rds describe-db-instances \
  --db-instance-identifier ledger-train \
  --query 'DBInstances[0].{Status:DBInstanceStatus,MultiAZ:MultiAZ,Endpoint:Endpoint.Address,Public:PubliclyAccessible}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Status": "available",
  "MultiAZ": true,
  "Endpoint": "ledger-train.abcexample.eu-west-1.rds.amazonaws.com",
  "Public": false
}
```

## Separate failover protection from read capacity

The two RDS features in the prediction solve different problems. A standard Multi-AZ DB instance deployment keeps a synchronous standby in another Availability Zone for availability and managed failover. That standby is not a read endpoint for reporting traffic. A read replica uses asynchronous replication to serve eligible read-only queries, so its data can lag behind the writer. An RDS Multi-AZ DB cluster is a separate deployment type with a writer and two reader instances that can serve reads as well as act as failover targets. Check the deployment type instead of assuming every label containing Multi-AZ has the same read behavior.

For the travel platform, the booking writer needs transactional consistency and a recovery plan, so a supported Multi-AZ deployment can address an Availability Zone failure. The flash-sale cart has a key-based access pattern and rapidly changing demand; DynamoDB may fit that shape better than forcing cart operations into a relational design. The analyst's fivefold report surge is a different question. If reports can tolerate replica lag and use read-only queries, a read replica can reduce load on the writer. If reports need the freshest committed values, first inspect query plans, indexes, connection limits, and the time window. A replica is not a free consistency guarantee, and adding one does not fix a bad query that scans every row.

Use the read-only CLI response above as configuration evidence. In this simulated fixture, the output reports `Status: available`, `MultiAZ: true`, and `Public: false`. Those values show the instance is currently available, that the Multi-AZ setting is enabled, and that RDS does not mark the instance publicly accessible. They do not prove an actual failover occurred, show its recovery time, demonstrate that a client can reach the endpoint, or confirm that reporting queries stay within a latency target. The `ledger-train` identifier and `abcexample` endpoint are synthetic fixture values. Do not use the example as a real database endpoint.

Set a measurable acceptance plan before choosing a service. For example, the team can load a representative reporting query at five times its normal concurrency, track p95 latency and writer CPU, and compare the result before and after routing read-only traffic to an approved replica. It can separately test failover in a nonproduction environment, record the time until a client reconnects, and verify a known booking row after recovery. These are customer test criteria, not AWS defaults or an availability guarantee. Keep a rollback plan for application connection changes, such as restoring the previous writer endpoint configuration if the replica lag or error rate crosses the agreed stop threshold.

## Plan an engine migration as a change, not a copy

AWS DMS can perform a full load and capture ongoing source changes, but a working replication task alone does not prove that the target schema or application is ready. A homogeneous Oracle-to-RDS Oracle move can retain more engine behavior. A heterogeneous Oracle-to-Aurora PostgreSQL move requires schema conversion work and application testing; DMS moves data, while AWS Schema Conversion Tool or DMS Schema Conversion helps identify and convert schema objects. Stored procedures, data types, sequences, SQL functions, and vendor-specific syntax deserve explicit review because conversion output can require edits.

For a low-risk first migration, inventory tables, approximate data volume, dependencies, and the recovery owner before starting. During full load, verify task status and table statistics. After CDC catches up, compare row counts for representative tables, run application-level reads, and check that writes made during the test appear on the target. A checksum or business aggregate can add confidence, but it does not replace checking key relationships or the application's real transaction paths. Agree on a maximum replication lag and a final write-freeze window with the service owner before cutover.

If the target fails acceptance, stop the cutover and keep the original writer authoritative. Do not point some clients at the target while others still write to the source. If production writes have already reached both databases, returning DNS to the source can lose or fork data. The change plan should state how to pause writes, preserve logs, decide which database is authoritative, and reconcile any target-only changes. After an accepted cutover, keep the old database read-only only if the approved plan permits it, and retire it after backups, monitoring, and owner sign-off are confirmed. AWS DMS reduces migration downtime in suitable cases; it does not automatically make rollback safe.

```text
Travel booking database mapping:
- Core bookings (Oracle)   -> Amazon RDS for Oracle Multi-AZ (migrated live via AWS DMS)
- Flash-sale shopping cart -> Amazon DynamoDB (On-Demand serverless NoSQL)
- Hot session/search cache -> Amazon ElastiCache (Valkey)
- Fraud ring detection     -> Amazon Neptune (graph database)
```

:::predict Predict before checking: an application using **Amazon RDS** needs (1) automatic failover if an Availability Zone fails, and (2) extra capacity to handle a 5x surge in read-only reporting queries without overloading the primary DB. Which two distinct RDS features solve those two requirements?
**1. RDS Multi-AZ** provides a synchronous standby in another Availability Zone for **high availability and automatic failover**. **2. RDS Read Replicas** offload and scale **read-heavy traffic** asynchronously.
:::

:::warning Common database exam traps
- **Confusing RDS Multi-AZ with Read Replicas**: Multi-AZ = availability/failover; Read Replicas = read scaling.
- **Choosing DynamoDB for ad-hoc SQL joins**: complex multi-table joins belong in relational **RDS** or **Aurora**; **DynamoDB** shines on high-scale key-based access patterns.
- **Treating ElastiCache as a primary durable database**: ElastiCache is a volatile cache; pick **MemoryDB** if you need durable Valkey/Redis storage.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.4) checkpoints
- Match all engines fast: **RDS** (MySQL, PostgreSQL, MariaDB, Oracle, SQL Server, **Db2**), **Aurora** (MySQL/PostgreSQL cloud-native), **DynamoDB** (serverless NoSQL, single-digit ms), **ElastiCache** (Valkey/Redis/Memcached cache), **MemoryDB** (durable in-memory), **Neptune** (graph), **DocumentDB** (MongoDB-compatible JSON).
- Know **Multi-AZ** (automatic failover) vs **Read Replicas** (read scaling).
- Pick **AWS DMS** for minimal-downtime homogeneous or heterogeneous database migrations (with **Schema Conversion Tool** when changing database engines).
:::
