---
id: awsdeng-l-011
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-store-1
lang: en
title: Separate operational and analytical storage
summary: Distinguish transactional, key-value, warehouse, and object-storage roles in a data platform.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/redshift/latest/dg/welcome.html
  title: Introduction to Amazon Redshift
  checked: '2026-12-13'
  expect:
  - fully managed, petabyte-scale data warehouse service
  - create and manage a data warehouse
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
  title: What is Amazon DynamoDB?
  checked: '2026-12-13'
  expect:
  - operational workloads
  - DynamoDB doesn't support a JOIN operator
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes
  checked: '2026-12-13'
  expect:
  - By default, objects in S3 are stored in the S3 Standard storage class
  - first need to restore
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
A healthcare analytics team receives compressed encounter files, operational appointment updates, and periodic extracts for regulatory reporting. The architect has selected Amazon S3 for every dataset, but the appointment application now misses its response target when it reads and rewrites whole objects. Meanwhile, analysts scan years of files to answer routine questions. You need to refine the store design around record access, analytical queries, and durable source retention.
:::

## What you need to know

### Classify data by its job

A data store should match the job performed by its consumers. Separate three common roles: the system that accepts application changes, the analytical layer used to ask broad questions, and the durable landing area used to retain source records. One AWS service may support more than one integration, but that does not make access patterns identical. Start with the operation: a keyed lookup, a transaction over related records, a scan and aggregation, or retention of files for replay.

Object storage such as Amazon S3 stores data as objects in buckets. It works well for source files, exports, logs, and large analytical datasets. It can hold data independently of the compute that queries it. Consumers generally process objects in batches or through query engines. S3 object storage is not a substitute for a database transaction that changes a few fields in an application record. Rewriting an object for every small update can create unnecessary transfer and coordination work.

A relational database organizes data into tables with a defined schema and supports SQL operations across related records. Choose this pattern when the application depends on relationships, constraints, and transactional updates. Consider connection management, engine compatibility, concurrency, and how the database will scale. A database may also support reporting, but long-running broad scans can compete with latency-sensitive application requests. If those workloads interfere, replicate or transform selected data into a separate analytical store.

### Analytical systems

An analytical workload often reads a large fraction of a dataset to compute aggregates, compare periods, or combine data from multiple sources. Amazon Redshift is a cloud data warehouse designed for large-scale analytics. It can serve curated datasets to SQL and business intelligence consumers. Evaluate how data is loaded, how concurrent queries behave, and how the team manages capacity and data layout. For some use cases, serverless operation can reduce the infrastructure configuration work, but the workload still needs sound data design and access controls.

Do not select a warehouse simply because the users know SQL. Match the volume and query pattern. A report that reads a few indexed operational records may be better served by the application database. A dashboard that repeatedly aggregates millions of historical events is a stronger analytical candidate. The same source can feed both, but decide how transformations, freshness, and reconciliation work.

### NoSQL operational access

Amazon DynamoDB is a managed NoSQL database that supports key-value and document models. It is designed for operational workloads that need consistent performance at scale. Its table design begins with the keys and the set of queries the application must perform. A well-designed access pattern can retrieve an item by key without scanning unrelated records. Secondary indexes add alternate query paths, but they should be chosen intentionally because they affect storage and write behavior.

DynamoDB does not provide a relational JOIN operator. Applications often denormalize related values or organize items so that the required query can be served by key access. This can simplify a high-volume request path, but it transfers some consistency and update responsibilities into application and data-pipeline design. If analysts need ad hoc joins across many subjects, a separate analytical representation is usually more appropriate than forcing that workload into an operational key-value model.

### Apply nonfunctional requirements

S3 storage classes are part of the decision for object datasets. S3 Standard is the default when no other class is specified. Standard-IA suits long-lived objects that are accessed less often but still need millisecond retrieval; retrieval fees and a minimum storage duration can affect the decision. One Zone-IA stores data in one Availability Zone and has a different resilience profile. Intelligent-Tiering can respond to changing or unknown access patterns, while its optional archive tiers require restore before retrieval. Choose from actual access and recovery needs, and verify current limits and terms before applying a lifecycle policy.

| Workload signal | Likely store pattern | Key validation |
|---|---|---|
| Repeated updates to related application records | Relational database | Transactions, constraints, and query contention |
| High-scale request keyed by known partition and sort keys | DynamoDB | Access patterns, indexes, and item design |
| Repeated scans and aggregations over curated history | Amazon Redshift | Load, query concurrency, and data layout |
| Immutable source batches and reprocessing | Amazon S3 | Partitioning, lifecycle, and retrieval behavior |

## How it works in practice

For the healthcare team, define the appointment service as the operational owner of appointment updates. Model its transactional records in a suitable database based on its relationships and request behavior. Do not have the service rewrite an entire S3 export whenever a clinician changes an appointment status. That change is an application operation, not a bulk file-processing requirement.

Land encounter extracts and event batches in separate, controlled S3 prefixes. Preserve source files with ingestion metadata such as arrival time and source identifier. Use a processing job to validate fields, reject malformed rows to an exception path, and write curated analytical data. Keep the transformation version and input references so an auditor can reproduce a derived table. Partitioning should align with common query filters, such as encounter date, without creating an excessive number of tiny files.

Load curated data to a warehouse when analysts repeatedly run broad SQL queries across history. Define a refresh schedule or event trigger that matches the business freshness target. A report that runs each morning may tolerate a batch refresh; an operational dashboard may need a more frequent path. Reconcile totals between source and curated outputs, and alert when a load is incomplete. Keep the source object so a corrected transformation can recreate the analytical representation.

If the appointment service instead requires a simple high-volume key lookup with flexible attributes, evaluate DynamoDB. Document each request before choosing partition and sort keys. For example, list the operations to get an account’s active appointments, retrieve a single appointment, and page through a bounded time range. Check whether each operation uses a key or index rather than a full scan. If the required workload depends on arbitrary joins, that is evidence for a relational or analytical design instead.

Storage class selection follows the access and retrieval contract. New source objects that are queried often may remain in Standard while they are current. Older objects may transition only after measuring access and confirming the retrieval window. If archived objects are used for regulator requests, assign an owner to perform and monitor restores. Document expected access delay in the incident procedure. A low storage rate does not make an archive suitable when a legal request requires immediate retrieval.

:::predict A dashboard reads yesterday's appointment snapshot. A receptionist needs to confirm whether a slot is still open. Can the snapshot support that decision?
Use the current scheduling system and its reservation controls. Keep the dated copy for trend analysis. A correct historical snapshot can omit a booking made minutes ago.
:::

:::warning Common pitfalls
- **Putting all data in one service.** Split responsibilities when access patterns and failure consequences differ.
- **Treating SQL as proof that a workload belongs in a warehouse.** Compare row-level transactions with broad analytical scans.
- **Selecting DynamoDB before writing down queries.** Build the key model from required operations, not from an entity diagram alone.
- **Ignoring derived-data freshness.** State the refresh contract and reconcile source and output totals.
- **Moving records to archive tiers without a restore owner.** Match retrieval delays to compliance and operational commitments.
- **Assuming managed services remove all operational duties.** Teams still own schema, access, recovery, monitoring, and cost decisions.
:::

:::exam-lens Exam focus
- Distinguish transactional, key-value, analytical, and object-storage workloads.
- Select relational or NoSQL patterns from the operations and relationships required.
- Recognize why a warehouse is suitable for large analytical queries and not every application request.
- Compare S3 classes using retrieval behavior and resilience, not storage cost alone.
- Identify when separate raw, operational, and analytical representations are justified.
:::

## Summary

- Select a store from actual consumer operations, latency, volume, and recovery requirements.
- S3 is an object store suited to files and durable data-lake layers.
- Relational databases support structured transactions and relationships; DynamoDB supports key-value and document workloads.
- Redshift serves analytical SQL workloads over curated data.
- Derived copies require an owner, refresh target, validation, and replay method.
- Storage lifecycle choices must preserve the retrieval behavior consumers require.
