---
id: saa-l-4.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.3]
lang: en
title: "Cost-optimized databases: capacity modes, serverless options, reserved capacity and the right engine"
summary: "How to reduce database costs on AWS by choosing the right engine, DynamoDB capacity mode, Aurora Serverless v2, reserved instances, read replicas and caching, and by right-sizing storage and backups."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB throughput capacity"
    checked: 2026-11-24
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with DB instance read replicas (Amazon RDS)"
    checked: 2026-11-24
    expect: ["read replica"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache?"
    checked: 2026-11-24
    expect: ["elasticache"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2.html
    title: "Using Aurora Serverless v2"
    checked: 2026-11-24
    expect: ["aurora serverless", "capacity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A software-as-a-service startup runs three databases. A large RDS for PostgreSQL instance serves the main app; CPU averages 20 percent but spikes at month-end reporting. A DynamoDB table for session data is provisioned for peak traffic at all times, although traffic is high only during European business hours. And a development Aurora cluster runs 24/7 though developers use it a few hours a day. The founders want the database bill reduced without slowing the product.

## What you need to know

### Choose the right engine first

The cheapest optimization is using the right database for the workload:

| Need | Good fit | Why |
|---|---|---|
| Relational, transactions, joins | Amazon RDS or Aurora | Managed SQL engines |
| Key-value or document at any scale | Amazon DynamoDB | Serverless, pay per request or capacity |
| Analytics over large datasets | Amazon Redshift, or Athena on S3 | Columnar or query-in-place |
| Caching hot reads | Amazon ElastiCache | In-memory, reduces database load |
| Time series, graph, ledger | Purpose-built services | Avoid forcing them onto one engine |

Running analytics on the production OLTP database often forces an oversized instance. Moving reporting to a read replica or to analytics services can shrink the primary.

### DynamoDB capacity modes

- **On-demand**: pay per read and write request; no capacity planning. Good for unknown, spiky or new workloads.
- **Provisioned**: set read and write capacity units; use **auto scaling** to follow a target utilization. Cheaper for predictable, steady traffic. **Reserved capacity** gives a further discount for committed provisioned throughput.
- Table classes: **Standard** and **Standard-Infrequent Access** (lower storage cost for tables that are mostly stored rather than read).
- **TTL** deletes expired items automatically at no write cost, which suits sessions.

### Relational options

- **Right-size** instances using CloudWatch and Performance Insights.
- **Reserved Instances** for RDS and Aurora give discounts for 1 or 3 years of steady use.
- **Aurora Serverless v2** scales capacity in fine-grained Aurora capacity units (ACUs) between a minimum and maximum, so you pay for what you use. Useful for variable and development workloads.
- **Read replicas** offload read traffic so the primary can be smaller; replicas cost money, so add them for real read load.
- **Storage**: gp3 storage for RDS where suitable; delete manual snapshots no longer needed; set automated backup retention to what policy requires.
- **Stop** non-production RDS instances when unused (they restart automatically after a period, so schedule stops).

### Caching

**ElastiCache** (Redis OSS, Valkey or Memcached) stores frequent reads in memory. A cache can reduce database instance size and read replica count, and improve latency. **DynamoDB Accelerator (DAX)** caches DynamoDB reads. Caching adds cost and complexity, so use it when read patterns repeat.

## How it works in practice

The startup's plan:

```text
Main RDS PostgreSQL (db.r6g.4xlarge, 20% CPU):
  - Performance Insights: month-end reports cause spikes
  - Add one read replica for reporting; point the BI tool at it
  - Right-size primary to db.r6g.2xlarge after testing; buy 1-year RI for the primary
Session table in DynamoDB (provisioned for peak 24/7):
  - Switch to provisioned with auto scaling (target 70%) or on-demand if traffic is erratic
  - Enable TTL on expires_at so old sessions delete for free
Dev Aurora cluster:
  - Convert to Aurora Serverless v2 with min 0.5 ACU, max 8 ACU
  - Scheduled scaling or stop outside working hours where supported
Hot product catalog reads:
  - ElastiCache in front of RDS for the catalog API; 85% cache hit rate measured
```

Enabling DynamoDB TTL with the CLI:

```text
aws dynamodb update-time-to-live --table-name Sessions \
  --time-to-live-specification "Enabled=true, AttributeName=expires_at"
```

### Measuring before and after

Record baseline metrics (CPU, read and write IOPS, consumed capacity, cache hit rate) and the monthly cost of each database before changes. After each step, compare both. A database change that saves money but increases latency for customers is not a win, so watch application response times alongside the bill.

### Data transfer and backups

Database costs include more than instances. Cross-AZ replication, cross-Region read replicas, snapshot copies to other Regions and data transfer to clients all add charges. Keep read replicas in the same Region unless there is a disaster recovery or latency need, and set backup retention based on recovery objectives rather than "as long as possible".

### Storage, I/O and licensing

Database cost also comes from storage and I/O. **Aurora** offers two storage configurations: Aurora Standard, which charges for I/O requests, and **Aurora I/O-Optimized**, which removes per-request I/O charges for a higher instance and storage price; I/O-heavy workloads often save with I/O-Optimized. For RDS, choose storage type by measured IOPS, and avoid provisioning IOPS you do not use. Commercial engines add license costs: **license-included** pricing bundles them, while **bring your own license** uses existing licenses. Moving suitable workloads from commercial engines to open-source engines such as PostgreSQL or MySQL, or to Aurora, can remove license costs entirely, though migration effort must be weighed.

### Archiving old data

Old rows that are rarely queried can be moved out of the hot database into cheaper storage, such as exports to S3 queried with Athena. This keeps the primary database smaller, which lowers instance, storage and backup costs, and often improves performance for current data.

### Ownership and review

Assign an owner to each database and review its cost and utilization every quarter with them. Check reserved instance coverage, unused read replicas, backup retention, manual snapshots and storage growth. Most waste comes from resources created for a short project that nobody remembered to remove, so tag databases with a project and an expiry date where possible.

Record each review's decisions in the owner's cost report.

## Common pitfalls

- **Provisioning DynamoDB for peak 24/7** instead of auto scaling or on-demand.
- **Running reports on the primary**, forcing an oversized instance.
- **Buying RIs before right-sizing.**
- **Adding read replicas that are barely used.**
- **Keeping development databases running all the time.**
- **Ignoring TTL** for data that expires naturally.

## Exam focus

- Choose the database engine and capacity mode that minimize cost for a workload.
- Compare DynamoDB on-demand, provisioned with auto scaling, and reserved capacity.
- Use Aurora Serverless v2, RDS RIs, read replicas and right-sizing.
- Apply caching with ElastiCache or DAX where it reduces database cost.

## Summary

- Pick the right engine before optimizing instances.
- DynamoDB on-demand suits spiky traffic; provisioned with auto scaling suits steady traffic.
- Aurora Serverless v2 suits variable and development workloads.
- Read replicas and caches let the primary be smaller.
- Use TTL, backup retention and scheduling to remove waste.
