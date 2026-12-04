---
id: saa-l-3.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: en
title: "Choosing high-performing databases: engines, relational versus non-relational and purpose-built options"
summary: "Select the database type, service and engine that fits the data model and access pattern."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB?"
    checked: 2026-11-23
    expect: ["dynamodb"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html
    title: "What is Amazon Aurora?"
    checked: 2026-11-23
    expect: ["aurora"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read and write capacity modes"
    checked: 2026-11-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-11-23
    expect: ["data warehouse"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A mobile gaming company is building three new features: player profiles and inventory (millions of lookups by player ID with single-digit millisecond latency), a leaderboard that is updated constantly and read by everyone, and a nightly reporting job that joins billions of events to find retention trends. The team proposes one large MySQL database for all of it. You need to match each requirement to the right data store and engine.

## What you need to know

### Start from the access pattern

Database choice follows the questions the application asks. Ask about:

- **Data model**: tables with relationships and joins, documents, key-value, graph, time series, wide column.
- **Access pattern**: read-intensive or write-intensive, point lookups or complex queries, OLTP (many small transactions) or OLAP (large analytical scans).
- **Consistency and transactions**: strong consistency, ACID transactions across rows or tables.
- **Scale and latency**: size, requests per second, global distribution.
- **Operational model**: managed, serverless, compatibility with an existing engine.

### Relational: Amazon RDS and Aurora

**Amazon RDS** manages MySQL, MariaDB, PostgreSQL, Oracle Database, SQL Server and Db2: provisioning, patching, backups, Multi-AZ and read replicas. You choose an instance class and storage (gp3, io2 and so on). **Amazon Aurora** is the AWS cloud-native relational engine compatible with MySQL and PostgreSQL. It stores data in a distributed cluster volume that grows automatically in segments (up to 128 TiB), and provides up to several times the throughput of standard MySQL and PostgreSQL according to AWS. Aurora adds fast replica promotion, Aurora Replicas, Global Database, Serverless v2 and Aurora I/O-Optimized for I/O-heavy workloads. Use relational databases for structured data, joins and transactions.

**Engine selection**: MySQL versus PostgreSQL is mostly a question of existing skills and features (PostgreSQL has richer data types and extensions, such as PostGIS). Oracle and SQL Server are chosen for application compatibility or licensing. For **homogeneous migrations** (same engine, for example Oracle to RDS for Oracle) use native tools or AWS DMS. For **heterogeneous migrations** (Oracle to Aurora PostgreSQL) use the AWS Schema Conversion Tool or DMS Schema Conversion plus DMS to move data.

### Non-relational: DynamoDB

DynamoDB is a serverless key-value and document database that delivers single-digit millisecond latency at any scale, with automatic multi-AZ replication. Data is organized by a **partition key** (and optional sort key). Queries are efficient when they use the key. Design the table around access patterns, not around entities, and avoid hot partitions by choosing keys with high cardinality. Features: **capacity modes** (on-demand, which charges per request and suits unpredictable traffic, and provisioned with auto scaling for predictable traffic), global secondary indexes, local secondary indexes, **transactions**, TTL, Streams, global tables, **DAX** for microsecond reads and point-in-time recovery. DynamoDB is a poor fit for ad hoc joins and complex analytics.

### Other purpose-built databases

| Need | Service |
|---|---|
| In-memory caching, leaderboards, sessions, sub-millisecond latency | Amazon ElastiCache (Redis OSS or Valkey, Memcached), Amazon MemoryDB (durable, Redis-compatible primary database) |
| Analytics, data warehouse over structured data | Amazon Redshift (columnar, massively parallel processing, Redshift Serverless, Spectrum for S3) |
| Documents with MongoDB compatibility | Amazon DocumentDB |
| Wide column, Cassandra-compatible | Amazon Keyspaces |
| Graph relationships | Amazon Neptune |
| Time series (IoT, metrics) | Amazon Timestream |
| Search and log analytics | Amazon OpenSearch Service |

### Matching the scenario

- Player profiles by ID: **DynamoDB** (key-value, scales, low latency), possibly with DAX.
- Leaderboard: a Redis **sorted set** in ElastiCache or MemoryDB, which ranks and updates in memory.
- Retention reports: **Redshift** or Athena over data in S3. Heavy analytical queries do not belong on the transactional database.
- Billing and purchases that need transactions and relational integrity: **Aurora** or RDS.

### Database capacity planning

For RDS and Aurora, choose the instance class (vCPU and memory), storage type and IOPS. Provisioned IOPS (io2 or io1) fits sustained heavy I/O. Aurora Serverless v2 measures capacity in Aurora Capacity Units (ACUs) that scale in small steps. For DynamoDB, capacity is measured in read and write **capacity units** (provisioned) or per request (on-demand). One RCU gives one strongly consistent read per second for items up to 4 KB, and one WCU gives one write per second for items up to 1 KB. Eventually consistent reads cost half. Plan for peak plus growth, and use auto scaling.

## How it works in practice

Design for the gaming company:

1. Create a DynamoDB table `Players` with partition key `playerId`, on-demand mode for launch, point-in-time recovery enabled and TTL for temporary items.
2. Put DAX in front if profile reads dominate and microsecond latency matters.
3. Create a MemoryDB or ElastiCache for Redis cluster for the leaderboard. Use `ZADD` and `ZREVRANGE`.
4. Stream game events to S3 through Kinesis Data Firehose and query with Redshift or Athena for retention analytics.
5. Keep payments in Aurora PostgreSQL with Multi-AZ and a reader endpoint for reports that must be consistent with transactions.

```bash
aws dynamodb create-table --table-name Players \
  --attribute-definitions AttributeName=playerId,AttributeType=S \
  --key-schema AttributeName=playerId,KeyType=HASH --billing-mode PAY_PER_REQUEST
```

```text
ZADD leaderboard 4200 player:991
ZREVRANGE leaderboard 0 9 WITHSCORES
```

Capacity example: an item of 6 KB read with strong consistency needs 2 RCUs per read (6 divided by 4, rounded up). At 500 reads per second that is 1,000 RCUs, or 500 RCUs with eventually consistent reads.

## Common pitfalls

- **One database for every workload.** Transactional, analytical and caching needs differ.
- **Modeling DynamoDB like a relational schema.** Start from the access patterns.
- **Hot partition keys.** A key such as date concentrates writes. Add suffixes or choose a spread key.
- **Running analytics on the OLTP database.** It slows the application. Use Redshift, Athena or a replica.
- **Choosing a migration tool without checking the engine change.** Different engines need schema conversion.
- **Ignoring item size in capacity math.** Large items multiply capacity units.

## Exam focus

- Choose between RDS, Aurora, DynamoDB, ElastiCache, Redshift and other purpose-built databases.
- Decide on a database engine, including MySQL versus PostgreSQL and homogeneous versus heterogeneous migrations.
- Plan capacity: instance classes, Provisioned IOPS, DynamoDB capacity modes and units.
- Recognize data access patterns: read-heavy, write-heavy, key-value, analytical.
- Select serverless database options for variable load.

## Summary

- Choose the database from the data model and access pattern, not from habit.
- RDS and Aurora serve relational workloads. Aurora adds cloud-native scale and availability.
- DynamoDB is the serverless key-value and document store for single-digit millisecond latency at scale.
- ElastiCache and MemoryDB handle in-memory needs. Redshift handles analytics.
- Homogeneous migrations use native tools or DMS. Heterogeneous migrations add schema conversion.
- Plan capacity with instance classes, IOPS and capacity units.
