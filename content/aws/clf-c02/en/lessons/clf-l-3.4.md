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
# Provision Multi-AZ encrypted RDS for Oracle with Secrets Manager master password
aws rds create-db-instance \
  --db-instance-identifier bookings-prod \
  --engine oracle-se2 \
  --db-instance-class db.m6i.xlarge \
  --allocated-storage 500 \
  --multi-az \
  --backup-retention-period 14 \
  --storage-encrypted \
  --master-username admin \
  --manage-master-user-password
```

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
