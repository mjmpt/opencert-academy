---
id: sap-l-1.5
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-1.5]
lang: en
title: "Choosing storage and database services by access pattern"
summary: "S3 is objects, EBS is block, EFS and FSx are shared files. RDS and Aurora serve relational workloads, DynamoDB serves key access at scale. Purpose built stores exist for search, graph, documents and warehousing. Replica lag and partition hot spots are design constraints, not surprises. Access pattern in the stem decides the service, not familiarity."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS)"
    checked: 2026-12-10
    expect: ["storage class"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon Relational Database Service (AWS)"
    checked: 2026-12-10
    expect: ["relational database service", "amazon rds"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
    title: "Amazon Aurora (AWS)"
    checked: 2026-12-10
    expect: ["amazon aurora", "aurora"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Welcome.html
    title: "Amazon DynamoDB (AWS)"
    checked: 2026-12-10
    expect: ["dynamodb"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
    title: "What is Amazon Elastic File System (AWS)"
    checked: 2026-12-10
    expect: ["elastic file system"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volumes.html
    title: "Amazon EBS volumes (AWS)"
    checked: 2026-12-10
    expect: ["ebs volumes", "amazon ebs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A platform supports a product catalogue, user sessions, nightly reports, a legacy file share and a customer facing API with mixed reads. The current design puts everything on one relational instance and one large file server. Reports slow the API, file locks stall editors, and session reads cost more than they should. You need service choices driven by access patterns rather than by familiarity.
:::

## What you need to know

### Storage services by interface and sharing model

Amazon S3 stores objects with an HTTP API, scales to very large volumes, and offers storage classes from frequently accessed to archive tiers with different retrieval cost and latency. It fits backups, media, data lakes and static content, and it has no POSIX file semantics, so applications that need file locking and directory operations do not belong there directly. Amazon EBS provides block volumes attached to one instance at a time for boot volumes and databases that need block devices. Amazon EFS provides a shared elastic file system with NFS for many instances mounting one file system, which suits application file sharing and content management. Amazon FSx provides managed file systems for Windows, Lustre high performance computing and NetApp ONTAP workloads with their specific protocol needs.

Interface and sharing decide more than capacity. A block volume cannot be shared by many instances merely because sharing would be convenient. A file system shared across zones suits stateless tiers that still need shared files during migration. Object storage suits data that is written and read as whole objects by key. Lifecycle and versioning also differ: S3 versioning and lifecycle rules manage object generations and storage class transitions, while file systems rely on snapshots and replication features of the specific service. The exam expects candidates to read the access pattern in the stem, such as many instances, POSIX locking, or whole object retrieval, and match it to the interface that supports it natively.

### Database services by query and consistency model

Amazon RDS provides managed relational databases for MySQL, PostgreSQL, MariaDB, Oracle and SQL Server, with Multi AZ deployments for availability and read replicas for read scaling. Amazon Aurora is a MySQL and PostgreSQL compatible relational service with a distributed storage layer, fast replication and storage that grows automatically, fitting high availability relational workloads that need more scale than a single RDS instance. Amazon DynamoDB is a serverless key value and document database for item access by primary key at any scale, with optional global tables and streams, fitting session stores, product lookups by identifier and event tables. Amazon ElastiCache provides managed Redis or Memcached in memory stores for sub millisecond reads and session caching in front of slower sources.

Beyond the core three, the professional exam expects awareness of purpose built stores: DocumentDB for MongoDB compatible document workloads, Neptune for graph relationships, Amazon OpenSearch Service for full text search and log analytics, and Amazon Redshift for columnar warehousing of analytical queries. The selection question is always the dominant access pattern stated in the stem: key lookup, relational joins with transactions, full text search, graph traversal, columnar scans, or cache lookups. A design that forces every pattern onto one relational instance reproduces the scenario failure, where reporting scans compete with transactional reads on the same compute. Separating operational and analytical stores, and caching hot reads, is a first design move.

### Performance behaviour that follows from the choice

Each service carries characteristic performance behaviour the design must respect. DynamoDB performance depends on partition key distribution, avoiding hot partitions, and provisioned or on demand capacity matched to traffic shape. RDS and Aurora read scaling with replicas improves read throughput but replicas are asynchronously updated, so read your writes patterns belong on the primary. ElastiCache helps only when the working set fits memory and the application handles cache misses gracefully. S3 request rates and prefix behaviour matter at very high operation counts, and CloudFront caching in front of S3 removes repeat reads from the origin entirely for suitable content.

Latency budgets decide placement as much as service type. A cache beside the application tier in the same zone answers faster than a cross zone database call. A read replica in the same Region serves reporting without moving data across Regions. Cross Region reads for a global API may argue for a global table or a regionally replicated store with explicit consistency acceptance. Cost follows the same choices: provisioned capacity wastes money on idle throughput, on demand capacity charges per request at high steady rates, and in memory stores cost per node hour whether queried or not. The professional answer quantifies the access pattern, names the bottleneck it creates on the current service, and chooses the service whose behaviour removes that bottleneck.

## How it works in practice

Split the estate by pattern: catalogue documents and sessions to DynamoDB, reporting to a replica or warehouse, files to EFS, archives to S3. The command block creates the DynamoDB table that will hold sessions and catalogue lookups by key.

```bash
aws dynamodb create-table --table-name sessions --attribute-definitions AttributeName=sessionId,AttributeType=S --key-schema AttributeName=sessionId,KeyType=HASH --billing-mode PAY_PER_REQUEST --region us-east-1
```

Step 1: record the dominant access pattern per dataset: primary key lookups, relational transactions, file sharing, full text search, analytical scans, or sub millisecond cache reads. This list, not vendor preference, drives the service mapping.

Step 2: move sessions and catalogue lookups by key to DynamoDB tables with keys designed for the query pattern, and enable streams where downstream processing must react to changes without polling.

Step 3: move the shared file workload to EFS mounted by the application tier, and tier cold artefacts into S3 storage classes with lifecycle rules. Keep boot and database block volumes on EBS where block semantics are required.

Step 4: move reporting reads off the transactional primary to a read replica or a warehouse copy, and put ElastiCache in front of the remaining hot relational reads with a tested miss path back to the database.

### Comparison

| Workload pattern | Fitting service | Why the fit matters |
| --- | --- | --- |
| Whole objects, media, backups, archives | Amazon S3 with storage classes | Object API, scale and lifecycle cost tiers |
| Shared files for many instances | Amazon EFS or FSx by protocol | Concurrent mount and file semantics |
| Relational transactions and joins | RDS or Aurora | ACID behaviour with managed availability options |
| Key value lookups at any scale | DynamoDB | Serverless item access by primary key |
| Full text search and log analytics | OpenSearch Service | Inverted index search that relational scans cannot match |

### Worked review: separate the transaction path from each supporting pattern

The platform's symptoms are evidence that its services are matched to infrastructure convenience rather than access behavior. Start with a short inventory: session reads need a key-based low-latency path; the catalogue API needs a transactional system of record; editors need shared file semantics; reports need analytical scans; and the legacy file share needs a migration or compatibility decision. Move session data only after defining key design, expiry, and the behavior when a session is absent. Keep transactions on RDS or Aurora where relational consistency and joins are required, and avoid sending reporting scans to the same primary during API peak hours. A read replica or warehouse copy can serve reports, with freshness expectations recorded for the business. EFS or a suitable FSx option addresses concurrent file access differently from S3 object storage; lifecycle tiers can lower cost for completed artefacts, but retrieval characteristics belong in the plan. Add ElastiCache only for measured hot reads and test the cache-miss path back to the database. Review API latency, lock contention, replica lag, cache hit rate, and cost by access pattern after migration.

:::predict A report scan slows the customer API, file locks stall editors, and session lookups burden the relational primary; what service map should the architecture review propose?
Separate the patterns: keep relational transactions on RDS or Aurora, serve reporting through a replica or warehouse copy, use EFS or a suitable FSx service for shared files, and move key-based sessions to a purpose-designed DynamoDB pattern. Consider ElastiCache only for measured hot reads and verify miss behavior.
:::

:::warning Common pitfalls
- Forcing every access pattern onto one relational instance because the team knows SQL.
- Storing files that need locking and directory semantics directly as S3 objects.
- Mounting one EBS volume on many instances and expecting shared file behaviour.
- Reading from an asynchronous replica for read your writes flows that need the primary.
- Designing DynamoDB keys without considering hot partitions under the real traffic shape.
:::

:::exam-lens Exam focus
- Match storage by interface, sharing model and lifecycle behaviour.
- Match databases by dominant query pattern: keys, relations, search, graph or scans.
- Separate analytical reads from transactional primaries.
- Respect service performance behaviour such as replica lag and partition distribution.
- Cache hot reads close to the application and test the cache miss path.
:::

## Summary

- S3 is objects, EBS is block, EFS and FSx are shared files.
- RDS and Aurora serve relational workloads, DynamoDB serves key access at scale.
- Purpose built stores exist for search, graph, documents and warehousing.
- Replica lag and partition hot spots are design constraints, not surprises.
- Access pattern in the stem decides the service, not familiarity.
