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

## Scenario

A travel booking company runs Oracle on two servers in its own datacenter. The database team spends two days each quarter on patching and checking backups, and a failed disk last year caused a six-hour outage. The new mobile app needs a shopping cart store that answers in a few milliseconds at any scale, including during flash sales. The fraud team wants to find rings of linked accounts that share cards, devices and addresses. The data lead gets a ticket: "Propose a database for each need, and a way to move Oracle with less than one hour of downtime."

## What you need to know

### Self-managed or managed

You can run a database on AWS in two ways.

| Approach | You manage | AWS manages | When to choose |
|---|---|---|---|
| **Database on Amazon EC2** | Engine install, patching, backups, replication, failover, OS | Hardware, hypervisor | Unusual engine or version, OS-level access needed |
| **Managed database service** | Schema, data, users, tuning, settings you choose | Provisioning, patching, backups, failover, hardware | Most workloads, to remove routine work |

The quarterly patch and backup weekends are the kind of work a managed service removes.

### Relational databases: Amazon RDS

A **relational database** stores data in tables with rows and columns, enforces relationships, and is queried with SQL. **Amazon Relational Database Service (Amazon RDS)** runs relational engines as a managed service. Supported engines include MySQL, PostgreSQL, MariaDB, Oracle, Microsoft SQL Server and IBM Db2. RDS handles:

- **Automated backups** with point-in-time recovery, and manual snapshots.
- **Patching** inside a maintenance window you choose.
- **Multi-AZ deployments**: a standby in another Availability Zone with automatic failover.
- **Read replicas**: copies that serve read traffic and offload the primary.

### Amazon Aurora

**Amazon Aurora** is a relational database engine built by AWS for the cloud and compatible with **MySQL** and **PostgreSQL**. Its storage layer is distributed across several Availability Zones and grows automatically. **Aurora Serverless** adjusts capacity with demand. Choose Aurora when you want MySQL or PostgreSQL compatibility with higher performance and availability than a standard engine on RDS.

### NoSQL: Amazon DynamoDB

**NoSQL** databases store data in flexible formats such as key-value pairs or documents, and scale horizontally. **Amazon DynamoDB** is a **serverless NoSQL** database for key-value and document data. You create a table and choose a primary key; there are no servers or instance sizes. It delivers single-digit millisecond performance at any scale. **On-demand** capacity charges per request, and **global tables** replicate data across Regions. The shopping cart fits DynamoDB.

### Purpose-built databases

| Need | Service | Notes |
|---|---|---|
| In-memory cache, session store | **Amazon ElastiCache** | Valkey, Redis OSS or Memcached; microsecond reads in front of a database |
| Durable in-memory database | **Amazon MemoryDB** | Valkey and Redis OSS compatible, with durability |
| Graph relationships | **Amazon Neptune** | Fraud rings, social networks, recommendation graphs |
| JSON documents with MongoDB compatibility | **Amazon DocumentDB** | Document workloads using MongoDB drivers |
| Data warehouse for analytics | **Amazon Redshift** | Large analytical queries, covered in the analytics lesson |

### Relational or NoSQL

| Question | Relational (RDS, Aurora) | NoSQL (DynamoDB) |
|---|---|---|
| Data shape | Fixed schema, related tables | Flexible items, key-based access |
| Queries | Complex joins and ad hoc SQL | Known access patterns by key |
| Scaling | Mostly vertical, plus read replicas | Horizontal, practically unlimited |
| Typical use | Orders, accounting, ERP | Carts, sessions, user profiles, gaming state |

### Migrating databases: AWS DMS

**AWS Database Migration Service (AWS DMS)** moves data from a source database to a target on AWS. The source stays in use during the move, and DMS can keep replicating changes until cutover, which keeps downtime short. It supports **homogeneous** migrations (Oracle to Oracle) and **heterogeneous** migrations (Oracle to Aurora PostgreSQL). For heterogeneous moves, the **AWS Schema Conversion Tool** and DMS Schema Conversion convert the schema and code objects.

## How it works in practice

The data lead writes the proposal.

```text
Need                          Service                       Reason
Booking database (Oracle)     Amazon RDS for Oracle,        Same engine, patching and
                              Multi-AZ                      backups handled, standby in 2nd AZ
Shopping cart                 Amazon DynamoDB, on-demand    Milliseconds at any scale,
                                                            no servers, pay per request
Session and search cache      Amazon ElastiCache (Valkey)   Microsecond reads for hot data
Fraud rings                   Amazon Neptune                Graph queries across shared
                                                            cards, devices and addresses
Migration                     AWS DMS, full load plus       Source stays live, cutover in
                              ongoing replication           a short change window
```

### The Oracle cutover plan

1. Create the RDS for Oracle instance with Multi-AZ, a backup retention period and a maintenance window outside peak booking hours.
2. Create a DMS replication instance, source and target endpoints, and a task with **full load and change data capture**.
3. Let the full load finish while bookings continue on the old servers. DMS then applies ongoing changes.
4. In the change window, stop writes to the source, let DMS apply the last changes, point the application to the RDS endpoint and test.
5. Keep the old servers read-only for a week as a fallback.

### Settings the team still owns

```text
aws rds create-db-instance --db-instance-identifier bookings-prod --engine oracle-se2 --db-instance-class db.m6i.xlarge --allocated-storage 500 --multi-az --backup-retention-period 14 --storage-encrypted --master-username admin --manage-master-user-password
```

The command shows what a managed service still asks you to decide: engine, size, storage, Multi-AZ, backup retention and encryption. The master password is stored in AWS Secrets Manager instead of the command line.

## Common pitfalls

- **Running a database on EC2 to save money without counting staff time.** Patching, backups and failover are real work; RDS does them.
- **Confusing Multi-AZ with read replicas.** Multi-AZ is for availability with automatic failover. Read replicas are for scaling reads.
- **Choosing DynamoDB for complex joins and ad hoc reports.** NoSQL fits known access patterns; relational fits complex queries.
- **Thinking Aurora is a separate SQL dialect.** It is compatible with MySQL and PostgreSQL.
- **Treating ElastiCache as the system of record.** It is a cache; keep the authoritative data in a database.

## Exam focus

- Explain the difference between a database on EC2 and a managed database service.
- Choose RDS or Aurora for relational needs and DynamoDB for serverless NoSQL needs.
- Match purpose-built needs to ElastiCache, MemoryDB, Neptune and DocumentDB.
- Know what Multi-AZ and read replicas each provide.
- Recognize AWS DMS for migrating databases with minimal downtime, including between engines.

## Summary

- Managed databases remove provisioning, patching, backups and failover work from your team.
- RDS runs MySQL, PostgreSQL, MariaDB, Oracle, SQL Server and Db2; Aurora is AWS's MySQL and PostgreSQL compatible engine.
- DynamoDB is serverless NoSQL with single-digit millisecond performance at any scale.
- ElastiCache caches, Neptune handles graphs, DocumentDB handles MongoDB-compatible documents.
- AWS DMS migrates databases while the source keeps running.
