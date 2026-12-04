---
id: saa-l-3.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: en
title: "Database performance: read replicas, caching, connection management and migration"
summary: "Improve database performance with read replicas, ElastiCache and DAX, RDS Proxy, tuned storage and the right migration path with DMS."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with DB instance read replicas"
    checked: 2026-11-23
    expect: ["read replica"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache?"
    checked: 2026-11-23
    expect: ["elasticache"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.html
    title: "In-memory acceleration with DAX"
    checked: 2026-11-23
    expect: ["dax"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-11-23
    expect: ["rds proxy"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service?"
    checked: 2026-11-23
    expect: ["migration"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A travel booking site sees its relational database slow down at the start of each holiday sale. Monitoring shows 85 percent of queries are reads of fare tables that change every few minutes, the application opens a new connection for every request, and a second team wants to move an on-premises Oracle reporting database to AWS with minimal downtime. You must remove the read pressure, tame connections and plan the migration.

## What you need to know

### Reading the symptoms

Find the bottleneck before choosing a tool. CloudWatch and Performance Insights show CPU, memory, IOPS, latency, connection count, wait events and top SQL. If CPU is high because of repeated identical reads, caching helps. If reads are many but different, replicas help. If connections are the problem, a proxy helps. If a single slow query dominates, an index or query rewrite helps first. Scaling the instance up (a larger class) is the simple vertical answer and has an upper limit.

### Read replicas

A read replica serves read-only queries from a copy of the primary, replicated asynchronously. In RDS, you create replicas for MySQL, MariaDB, PostgreSQL, Oracle and SQL Server, in the same Region or another one (cross-Region replicas). Each replica has its own endpoint, and the application chooses where to send queries, or uses a reader proxy endpoint. Replicas can be promoted to standalone databases. In Aurora, replicas share the cluster volume, so lag is typically milliseconds, and the **reader endpoint** load balances across them. Aurora Auto Scaling adds or removes replicas on CPU or connections.

Use read replicas for: read-heavy workloads, reporting and analytics queries that would slow the primary, serving users in another Region, and as a part of a disaster recovery plan. Do not expect them to scale writes, and design the application for **replication lag**: a user who just saved a booking must not read an old copy. Read your own writes from the primary for a few seconds, or route that session to the writer.

### Caching with ElastiCache and DAX

A cache serves frequent reads from memory. **ElastiCache** (Redis OSS or Valkey, Memcached) sits beside RDS or Aurora: the application checks the cache first (lazy loading), writes through on updates and sets a TTL. Redis supports replication, Multi-AZ failover, persistence and rich types such as sorted sets and streams. Memcached is multithreaded and simple. Serverless options scale automatically.

**DynamoDB Accelerator (DAX)** is a write-through in-memory cache built for DynamoDB. It reduces read latency from milliseconds to microseconds and it is API compatible: the application swaps the DynamoDB client for the DAX client. It suits read-heavy, repeated reads of the same items. It does not help strongly consistent reads that bypass the cache or write-heavy loads.

| Question | Use |
|---|---|
| Repeated reads of rarely changing relational data | ElastiCache in front of RDS or Aurora |
| Repeated reads of DynamoDB items | DAX |
| Many different reads, tolerant of seconds of staleness | Read replicas |
| Session store, leaderboards | ElastiCache for Redis or MemoryDB |
| HTTP responses, static assets | CloudFront |

### Connection management with RDS Proxy

Databases handle a limited number of concurrent connections. Lambda functions and large container fleets can open thousands. **RDS Proxy** pools and shares connections, keeps them warm, reduces the CPU used for opening and closing connections and supports IAM authentication and Secrets Manager. It also gives faster, smoother failover. It supports MySQL, PostgreSQL, MariaDB and SQL Server on RDS and Aurora. Pair it with Lambda that connects to a database in a VPC.

### Storage and instance tuning

Match the storage to the I/O: gp3 for general use with adjustable IOPS, io2 for sustained high IOPS. Aurora storage scales automatically and its I/O-Optimized configuration removes per-I/O charges for heavy workloads. Use instance classes with enough memory so the working set fits in the buffer pool. Enable **Performance Insights** and the enhanced monitoring for visibility. Parameter groups hold engine settings. For DynamoDB, performance means good key design, enough capacity (or on-demand), avoiding hot partitions and using indexes.

### Migration with AWS DMS and SCT

**AWS Database Migration Service (DMS)** moves data from a source to a target with a replication instance (or DMS Serverless). It does a **full load** and then continuous **change data capture (CDC)**, so the source stays online until cutover with minimal downtime. For **homogeneous** migrations, DMS can move data directly and native tools (such as `pg_dump` or Oracle Data Pump) can help. For **heterogeneous** migrations, the **AWS Schema Conversion Tool (SCT)** or DMS Schema Conversion converts schemas, code and stored procedures, and reports what needs manual rework. DMS also loads data into S3, Redshift, DynamoDB and streams.

## How it works in practice

Fixing the booking site:

1. Turn on Performance Insights and confirm that the fare lookup query is 70 percent of the load.
2. Add an ElastiCache for Redis cluster with Multi-AZ. Cache fare results for 120 seconds using lazy loading.
3. Create two Aurora Replicas and send search and reporting traffic to the reader endpoint. Keep the booking confirmation reads on the writer.
4. Put an RDS Proxy in front of the cluster. The application and the Lambda price-alert function connect to the proxy endpoint.
5. For the Oracle reporting database: run SCT to assess the conversion to Aurora PostgreSQL, convert the schema, run a DMS full load with CDC and cut over during a short window.

```bash
aws rds create-db-instance --db-instance-identifier fares-r1 --db-cluster-identifier fares-cluster \
  --db-instance-class db.r6g.xlarge --engine aurora-postgresql
aws rds create-db-proxy --db-proxy-name fares-proxy --engine-family POSTGRESQL \
  --auth '[{"AuthScheme":"SECRETS","SecretArn":"arn:aws:secretsmanager:eu-west-1:111122223333:secret:fares-db","IAMAuth":"DISABLED"}]' \
  --role-arn arn:aws:iam::111122223333:role/proxy-secrets --vpc-subnet-ids subnet-0a subnet-0b
```

A cache check in application code with fallback:

```python
fare = cache.get(key)
if fare is None:
    fare = reader_db.fetch_fare(route)
    cache.setex(key, 120, fare)
```

## Common pitfalls

- **Adding replicas for a write problem.** Replicas only absorb reads.
- **Reading just-written data from a replica.** Lag shows old data. Read from the writer when needed.
- **Caching without TTL or invalidation.** Fares and stock go stale.
- **Opening a connection per Lambda invocation.** Use RDS Proxy.
- **Using DMS without converting the schema across engines.** DMS moves data, SCT converts structure.
- **Optimizing infrastructure before the query.** A missing index beats any bigger instance.

## Exam focus

- Pick read replicas, caching or a proxy from the symptom (reads, repeated reads, connections).
- Choose DAX for DynamoDB and ElastiCache for relational caches.
- Configure Aurora readers and the reader endpoint, and understand replication lag.
- Plan homogeneous and heterogeneous migrations with DMS and SCT, with CDC for minimal downtime.
- Match storage and instance settings to the I/O pattern.

## Summary

- Diagnose first: Performance Insights and CloudWatch show where time goes.
- Read replicas scale reads asynchronously. Aurora replicas share storage and give low lag.
- ElastiCache and DAX serve repeated reads from memory.
- RDS Proxy pools connections for Lambda and large fleets.
- DMS with CDC migrates with little downtime. SCT converts schemas across engines.
- Tune queries and indexes before scaling hardware.
