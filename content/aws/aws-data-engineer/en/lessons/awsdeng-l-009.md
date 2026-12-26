---
id: awsdeng-l-009
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-store-1
lang: en
title: Choose data stores from workload requirements
summary: Match analytical and operational data access patterns to appropriate AWS storage services.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes
  checked: '2026-12-13'
  expect:
  - Each object in Amazon S3 has a storage class associated with it
  - S3 Intelligent-Tiering
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
  title: What is Amazon DynamoDB?
  checked: '2026-12-13'
  expect:
  - serverless, fully managed, distributed NoSQL database
  - DynamoDB doesn't support a JOIN operator
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional retailer is replacing a daily sales export with an AWS data platform. Point-of-sale systems produce transaction records, analysts run ad hoc historical queries, and a fraud service reads a small current-state record for each account. The team has proposed putting all three workloads into one database because every dataset contains customer identifiers. You need to select stores based on access pattern, latency, consistency, structure, retention, and operational responsibility.
:::

## What you need to know

### Start with the access pattern

A data store is not selected by the format of a file alone. Start by identifying who reads and writes the data, how requests are shaped, how quickly an answer is needed, and how the volume changes. A service that is suitable for large analytical scans may be a poor fit for a low-latency application lookup. Conversely, an operational database may serve individual keyed requests well but make broad historical analysis awkward or costly.

Write down the workload before comparing service names. Include read and write shape, expected concurrency, update frequency, retention, recovery needs, and whether consumers need SQL. Separate the system of record from derived analytical copies. A sales event may be retained as an immutable object in Amazon S3, transformed into query-friendly partitions, and summarized into an operational lookup table. This is a pipeline of stores with different responsibilities, not needless duplication, provided ownership and refresh timing are explicit.

### Object storage and analytical stores

Amazon S3 stores objects in buckets. It is a common landing and durable data lake layer for files such as JSON, CSV, Parquet, and log objects. Object storage is well suited to large files and append-oriented datasets, but it does not behave like a row database that updates one customer record through a transaction. Query engines can read data in S3, while the objects remain stored independently of the compute used to analyze them.

Choose an S3 storage class using access frequency, retrieval latency, resilience, and lifecycle requirements. S3 Standard is the default when no other class is specified. S3 Standard-IA supports infrequently accessed objects that still need millisecond access and has retrieval charges. One Zone-IA keeps data in one Availability Zone, so it has lower resilience to the loss of that zone. S3 Intelligent-Tiering can automatically move eligible objects between access tiers when patterns are unknown or changing. Its optional archive tiers require asynchronous restore before access. Do not select archive storage for data that the morning dashboard must query immediately.

Amazon Redshift is a data warehouse for analytical workloads. It supports SQL analysis over structured and semi-structured data and integrates with the broader AWS analytics ecosystem. It is a more natural fit than an operational key-value database when analysts repeatedly aggregate large datasets and need warehouse features. The design still requires attention to loading, concurrency, data layout, and the query engine configuration. Do not infer that a warehouse should own every source event merely because analysts use SQL.

### Operational and relational choices

Amazon DynamoDB is a managed NoSQL database that supports key-value and document data models. It is designed for operational workloads that need consistent performance at scale. Its access pattern should be designed around primary keys and indexes. DynamoDB does not provide a relational JOIN operator. If a request routinely needs a join across independently keyed entities, reconsider the model or the store instead of assuming that adding capacity will solve a modeling mismatch.

A relational database is often appropriate when applications need relational constraints, transactions, and joins across related records. The engine choice depends on compatibility, query behavior, transaction needs, and management preferences. Database services and warehouse services can both speak SQL, but that does not make them interchangeable. Transactional workloads usually update comparatively small records and expect application-oriented behavior. Analytical workloads scan and aggregate broader datasets.

### Match requirements to tradeoffs

Keep the decision tied to measured requirements, not fashionable architecture. If a fraud API needs a fast lookup by account key and a small set of fields, a key-value design may be appropriate. If finance analysts need monthly totals across years of records, object data plus a warehouse or query service may fit better. If both needs exist, define which system owns each write and how the analytical representation is refreshed.

Consider failure and recovery explicitly. Ask whether data is reproducible from upstream sources, whether delayed reads are acceptable, and whether a regional or Availability Zone failure is in scope. S3 classes differ in availability characteristics and retrieval behavior. A database's managed status does not remove the need to select backup, replication, retention, and access controls. Validate those capabilities in the service documentation and architecture requirements before approval.

| Requirement | Candidate pattern | Decision to validate |
|---|---|---|
| Large durable files and historical retention | Amazon S3 objects | Query method, class, lifecycle, and restore delay |
| Repeated aggregate analysis with SQL | Amazon Redshift warehouse | Load path, concurrency, and query layout |
| Low-latency keyed application reads | DynamoDB or relational database | Key shape, consistency, transactions, and joins |
| Relationships and transactional constraints | Relational database | Engine compatibility and operational limits |
| Unknown or changing object access | S3 Intelligent-Tiering | Object eligibility and archive restore behavior |

## How it works in practice

For the retailer, first list the concrete operations. The fraud service reads an account status by account identifier and updates a small risk summary. Analysts scan several years of transactions by store and date. The daily source files should remain available for reprocessing. These requirements suggest separate operational and analytical paths.

A possible design stores each ingested transaction batch as an S3 object, partitioned by a stable event date and source. An ETL job validates the records and writes columnar analytical output for downstream queries. The warehouse holds curated data used for repeated business reporting. The fraud service stores the current account summary in a database selected for its request pattern. The source object remains the recovery point if a transformation needs to be rerun.

Before implementation, estimate object access. If analysts query recent and old objects unpredictably, Intelligent-Tiering may be worth evaluating. If a compliance export must be retrieved immediately at any time, do not move it to an asynchronous archive tier without a retrieval procedure. If data is genuinely infrequently accessed but needs millisecond retrieval, compare Standard-IA and One Zone-IA against the resilience requirement. Verify minimum storage duration and object-size conditions on the current S3 documentation before building lifecycle rules.

Finally, assign ownership at each boundary. The ingestion team owns the immutable raw landing and replay procedure. The data platform team owns curated transformations and warehouse loading. The application team owns the operational record and its write semantics. Define how late arriving events, duplicate batches, and schema changes affect each store. Without these rules, a technically valid design can produce inconsistent totals or stale user-facing decisions.

:::predict Cashiers need the current order by ID within a tight latency target. Finance scans three years of orders once a month. Which benchmark should guide the operational store?
Measure lookup and update latency under peak checkout traffic. Evaluate the historical scan separately on an analytical copy with an agreed freshness target. An average across both workloads obscures checkout delays.
:::

:::warning Common pitfalls
- **Choosing by file format alone.** A Parquet file can still serve different access patterns. Select the store and query path from workload requirements.
- **Treating a warehouse as an application database.** Broad analytical scans and keyed transactional requests have different needs. Separate the paths when both exist.
- **Using DynamoDB without a key-oriented model.** Define the exact access patterns and indexes before creating the table.
- **Archiving data with an immediate retrieval requirement.** Confirm restore behavior and latency before activating archive tiers.
- **Assuming managed means no recovery design.** Verify backup, replay, retention, and regional recovery responsibilities.
- **Putting all copies under one owner.** Document the authoritative write path and refresh contract for each derived store.
:::

:::exam-lens Exam focus
- Choose a data store by access pattern, latency, data model, and analytical versus operational behavior.
- Distinguish S3 object storage from relational, NoSQL, and warehouse services.
- Compare S3 classes using access frequency, retrieval, and resilience requirements.
- Recognize why DynamoDB requires key-based access design and does not provide relational joins.
- Identify when separating raw, curated, and operational data reduces workload conflict.
:::

## Summary

- Begin storage selection with reads, writes, latency, shape, retention, and recovery needs.
- Amazon S3 stores objects and supports multiple access tiers with different retrieval tradeoffs.
- A warehouse suits analytical queries, while operational databases serve application transactions and lookups.
- DynamoDB is a key-value and document store whose data model should follow known access patterns.
- A single business dataset can have raw, analytical, and operational representations with explicit owners.
- Validate a candidate using representative data and documented service behavior before deployment.
