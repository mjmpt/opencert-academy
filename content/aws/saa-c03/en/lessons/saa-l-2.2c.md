---
id: saa-l-2.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: en
title: "Resilient data tier: RDS Multi-AZ, Aurora, DynamoDB, S3 durability and RDS Proxy"
summary: "Choose the database and storage options that keep data available and durable across failures, and use proxies to protect the database during failover."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
    title: "Multi-AZ DB instance deployments"
    checked: 2026-11-23
    expect: ["multi-az", "standby"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database.html
    title: "Using Amazon Aurora Global Database"
    checked: 2026-11-23
    expect: ["global database"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GlobalTables.html
    title: "Global tables (DynamoDB)"
    checked: 2026-11-23
    expect: ["global tables"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-11-23
    expect: ["rds proxy"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/DataDurability.html
    title: "Data protection and durability in Amazon S3"
    checked: 2026-11-23
    expect: ["durab"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An e-commerce platform has a stateless application tier that scales well, but the order database is a single RDS MySQL instance. During a maintenance event the database restarted and the application opened thousands of new connections, which kept it down for 20 minutes. Order history is in S3 and a session table in DynamoDB. The team wants failover in about a minute without manual action and no loss of committed orders.

## What you need to know

### Durability versus availability

**Durability** is the chance that stored data survives. **Availability** is whether you can access it right now. Amazon S3 is designed for 99.999999999 percent (11 nines) durability by storing data redundantly across multiple devices and at least three AZs for most storage classes (S3 One Zone-IA uses one AZ). Availability designs are different per class. EBS volumes are replicated within their AZ, so an AZ failure can still make a volume unreachable. Use snapshots (stored in S3) and multi-AZ designs for resilience.

### RDS Multi-AZ

In an RDS **Multi-AZ instance deployment** a primary instance has a **synchronous** standby in another AZ. Writes are committed on both, there is no replication lag and failover happens automatically on instance failure, AZ failure, OS patching or a storage problem. The DNS endpoint flips to the standby, usually within a couple of minutes. The standby does not serve reads in this mode, it exists for availability. There is also a **Multi-AZ DB cluster** deployment (for MySQL and PostgreSQL) with one writer and two readable standbys in different AZs, which offers faster failover and read scaling. Backups and point-in-time restore protect against logical errors, which Multi-AZ does not.

### Amazon Aurora

Aurora stores data in a shared cluster volume that is replicated six ways across three AZs and self-heals. Instances (one writer and up to many Aurora Replicas) attach to the volume. If the writer fails, an Aurora Replica is promoted, typically in under a minute, and with no replicas Aurora creates a new instance, which takes longer. Applications use the **cluster endpoint** for writes and the **reader endpoint** for load-balanced reads. **Aurora Global Database** replicates to up to several secondary Regions with typical lag under a second, supports cross-Region failover and local reads in each Region. **Aurora Serverless v2** scales capacity in fine steps for variable workloads. **Backtrack** (for Aurora MySQL) rewinds a database in place without restoring from a backup.

### Amazon DynamoDB

DynamoDB replicates data across three AZs in a Region automatically and offers a high availability SLA. **Point-in-time recovery** restores a table to any second in the last 35 days. **On-demand backups** keep full copies. **Global tables** replicate across Regions with multi-active writes (last writer wins), which gives low-latency local access and Regional resilience with an RPO of about a second. **Streams** capture item changes. For caching, DAX sits in front.

### RDS Proxy and connection management

A database has a finite number of connections, and each connection uses memory. When many application instances or Lambda functions open connections at once, the database can run out. **RDS Proxy** is a managed connection pooler between the application and RDS or Aurora. It keeps a pool of established connections and multiplexes application sessions on them. During a failover the proxy keeps application connections open and reconnects to the new primary, reducing failover time and avoiding the connection storm. It integrates with Secrets Manager and IAM authentication and can require TLS. It is placed in the same VPC and applications connect to the proxy endpoint. Use it for Lambda and for apps with many short-lived connections.

### Storage and file resilience

- **EFS** stores data across multiple AZs in a Region (or in one AZ with One Zone classes), and can replicate to another Region.
- **FSx** offers Multi-AZ file systems for Windows File Server, ONTAP and OpenZFS options.
- **EBS** snapshots can be copied across Regions. Multi-Attach (io1 and io2 volumes) lets a few Nitro instances in the same AZ share a volume for clustered applications.
- **S3**: versioning, replication (CRR and SRR) and Object Lock add protection against deletion, and the multi-AZ storage classes give resilience to an AZ loss.

### Choosing

| Requirement | Option |
|---|---|
| Relational, automatic AZ failover, same engine | RDS Multi-AZ |
| Faster failover, higher read scale, cloud-native | Aurora with replicas |
| Cross-Region relational DR with low RPO | Aurora Global Database or cross-Region read replica |
| Key-value, multi-Region active-active | DynamoDB global tables |
| Many short-lived connections or Lambda | RDS Proxy |
| Shared file system across AZs | EFS or FSx Multi-AZ |

## How it works in practice

Fix the e-commerce database:

1. Convert the MySQL instance to Aurora MySQL with a writer in AZ a and one reader in AZ b (use a snapshot restore or an Aurora read replica of the RDS instance and promote it).
2. Create an RDS Proxy for the cluster with the credentials in Secrets Manager. The application connects to the proxy endpoint with TLS.
3. Point read-only reports at the reader endpoint.
4. Enable point-in-time backup retention of 14 days and copy snapshots to another Region with AWS Backup.
5. Enable DynamoDB point-in-time recovery on the session table, and convert it to a global table if sessions must survive a Regional loss.
6. Test failover from the console or CLI during a quiet window and measure the recovery time:

```bash
aws rds failover-db-cluster --db-cluster-identifier orders-cluster
aws dynamodb update-continuous-backups --table-name sessions \
  --point-in-time-recovery-specification PointInTimeRecoveryEnabled=true
```

The application should reconnect with retries and exponential backoff, so a failover is a short pause instead of an outage.

## Common pitfalls

- **Treating Multi-AZ standby as a read replica.** In the instance deployment it serves no reads.
- **Expecting Multi-AZ to cover accidental deletes.** Use backups, point-in-time recovery and snapshots.
- **Hardcoding instance endpoints.** Use the cluster, reader and proxy endpoints so failover is transparent.
- **Letting Lambda connect directly to a small database.** Use RDS Proxy.
- **Confusing durability with availability.** Eleven nines of durability does not mean the data is reachable during an outage.
- **Ignoring replication lag in cross-Region designs.** It sets your real RPO.

## Exam focus

- Choose RDS Multi-AZ, Aurora and DynamoDB global tables for stated availability and RPO needs.
- Distinguish Multi-AZ (availability) from read replicas (performance).
- Use RDS Proxy to handle connection storms and shorten failover impact.
- Know the S3 durability design and when replication or versioning is needed.
- Recognize point-in-time recovery windows and backup features.

## Summary

- RDS Multi-AZ gives synchronous standby and automatic failover. It does not serve reads in the instance mode.
- Aurora uses a six-copy shared volume, fast replica promotion and Global Database for Regional DR.
- DynamoDB is multi-AZ by default, with point-in-time recovery for 35 days and multi-active global tables.
- RDS Proxy pools connections and smooths failovers.
- S3 durability is eleven nines. Versioning and replication protect against logical loss.
- Use endpoints that follow failover, and retry with backoff.
