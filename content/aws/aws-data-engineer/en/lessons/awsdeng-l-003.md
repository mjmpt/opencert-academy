---
id: awsdeng-l-003
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ingest-1
lang: en
title: Land relational changes with AWS DMS into Amazon S3
summary: Plan a DMS full-load and CDC landing design, then define how downstream jobs turn change files into current state.

origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Target.S3.html
  title: Using Amazon S3 as a target for AWS DMS
  checked: '2026-12-13'
  expect:
  - both full load and change data capture (CDC) data is written to comma-separated value (.csv) format by default
  - AWS DMS names CDC files using timestamps
- url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Task.CDC.html
  title: Data sources for AWS DMS
  checked: '2026-12-13'
  expect:
  - migrates existing data and then updates the target database based on changes to the source database
  - ongoing replication or change data capture (CDC)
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
A retailer is replacing a reporting database but cannot pause order entry during the migration. The analytics team needs a copy of existing tables and a continuing feed of inserts, updates, and deletes while the source remains active. A nightly export would leave a growing gap, and a one-time bulk copy would be stale before cutover. The data engineer must land the migration safely in Amazon S3 and give downstream transforms enough context to form a current table.
:::

## What you need to know

### Choose full load, CDC, or both

AWS Database Migration Service (AWS DMS) supports a full-load phase, ongoing change data capture (CDC), or a task that performs full load and then continues with CDC. Full load copies existing rows selected for the task. CDC reads changes from the source database logs and applies them to the target. For a live migration, full load plus CDC is a common design because it starts with existing data and then follows subsequent changes. It is not a promise that every target file is already a transactionally consistent warehouse table. Understand the source engine’s log retention and DMS task behavior, and validate the migration state before cutover.

Treat the S3 target as a landing representation. DMS writes full-load and CDC data as files under table-specific folders. CSV is the default output; Parquet is also available for supported configurations. Full-load files have generated names, while CDC files use timestamps. File arrival order and naming do not by themselves define a final analytical row state. A consumer typically needs to interpret operation metadata, ordering metadata when configured, and the source key, then apply changes to a curated representation.

Separate permissions and storage responsibilities. The replication instance or serverless replication configuration needs connectivity to the source and permission to write to the target bucket. The bucket policy, encryption configuration, network route, and endpoint settings must agree. Keep the landing prefix distinct from curated prefixes so a downstream job cannot mistake an incomplete initial load for a finished table. Apply least privilege to the DMS role and avoid giving a migration task broad write access to unrelated buckets.

### Preserve operation meaning

A CDC record is meaningful only if the consumer can tell what changed and which row it affects. Configure the target endpoint and task settings to expose the operation type when required by the consumer. AWS documents settings such as `CdcInsertsAndUpdates`, `CdcInsertsOnly`, and `includeOpForFullLoad`; these settings affect which changes are written and whether CSV rows indicate source operations. They are not interchangeable. In particular, a feed that includes only inserts cannot maintain a current-state table when source rows are updated or deleted.

Define a stable primary key for every replicated table. The transform should use that key to apply upserts or deletes, rather than append every CDC file as a new version of the row. If source keys can be null, reused, or changed, resolve that data contract before migration. Keep the source transaction or commit metadata available when the chosen task configuration provides it, because several changes for one key can arrive close together. Do not infer chronology solely from S3 object modification time.

| Ingestion choice | Appropriate use | Main operational concern |
| --- | --- | --- |
| Full load only | One-time snapshot or a source that is intentionally frozen | Changes after the snapshot are not captured |
| CDC only | Source snapshot already exists and a known starting point is established | A missing baseline makes changes hard to interpret |
| Full load plus CDC | Continuous migration while source writes continue | Validate the transition and apply CDC to a current-state model |
| Periodic export | Small, bounded source with acceptable staleness | Repeated scans, overlap and missed-change handling |

### Plan for file layout and consumers

The S3 endpoint configuration controls the target bucket and folder behavior. DMS creates per-table paths for records, and task choices affect file size and format. Many tiny files make downstream scans and catalog maintenance expensive; huge files can delay visibility and constrain parallel work. Tune file size and output format for the expected consumer, but do not assume Parquet automatically makes a raw CDC log queryable as a current table. Parquet is a storage format, not a change-application strategy.

Downstream processing should distinguish the initial snapshot from later changes. A practical layout has a raw prefix for DMS output and a separate curated table written by a controlled ETL job. The ETL job can process newly landed files, validate required columns and keys, apply insert/update/delete semantics, and publish a partitioned analytical result. Keep the raw source long enough to investigate and replay a bad transformation. Define how replay avoids duplicate effects: deterministic file tracking alone is not sufficient if a rerun appends records to the curated table.

If analysts query raw output directly, document that repeated versions may exist and that CDC operation semantics require interpretation. Prefer a curated table when consumers expect one row per business key. Use cataloging and schema management appropriate to the file shape, and test schema evolution before a source adds or changes columns. A migration task can be healthy while the consumer fails because the schema contract changed.

## How it works in practice

The retailer selects the order and customer tables in a DMS task that performs a full load and then captures changes. The team first tests connectivity, source-log access, target bucket permissions, encryption, and the expected table mapping in a nonproduction task. They choose CSV for an initial integration because the transformation already handles operation fields, then benchmark the expected file volume before production. If query cost later favors Parquet, they can change the landing design after testing the new schema and consumer behavior.

The initial load writes table files. The downstream job waits for an explicit completion signal or verified task state rather than treating the first observed S3 object as the end of full load. It then processes the captured change files into a keyed current-state table. For each row, it validates the primary key and operation value, applies inserts and updates as upserts, and removes rows for supported delete events. It records source sequence information where available so repeated or out-of-order processing can be detected. The raw landing files remain available for replay.

Before cutover, the team compares source and target counts for a controlled set of tables, checks representative keys and recent changes, reviews task latency and errors, and verifies that ongoing changes are reaching the target. It schedules a short write freeze or another reconciliation procedure if the application requires a precise cutover boundary. It does not declare success from a green task state alone. After application traffic switches, operators monitor replication lag, bucket delivery, transformation freshness, and error counts. The source remains available until the agreed rollback period ends.

:::predict The initial order export matches the source count. A customer cancelled an order during the copy, and the lake still shows it as active. What must be checked before cutover?
Follow the cancellation through change capture and the downstream apply step. Compare the final state at a common cutoff. Matching counts can hide an update to an existing order.
:::

:::warning Common pitfalls
- Treating DMS S3 output as a current-state table without applying CDC operations.
- Configuring an insert-only feed for a table whose updates and deletes matter.
- Assuming arrival timestamp or file name alone safely orders every business change.
- Starting the consumer before the initial load boundary is known.
- Changing CSV to Parquet without updating schema discovery and downstream readers.
- Granting a replication task unrestricted write access to the data lake.
- Discarding raw files immediately, leaving no practical replay path.
- Trusting task status without checking target delivery, lag, and source-to-target reconciliation.
:::

:::exam-lens Exam focus
- Select a full load, ongoing replication or both from the target freshness requirement.
- Distinguish a snapshot row from a change record when applying updates and deletes.
- Explain how a consumer recognizes replayed changes before building a current-state view.
:::

## Summary

- Use full load plus CDC when a live relational source must be copied and then followed as it changes.
- Configure operation metadata to match the consumer, preserve keys and sequencing context, and treat S3 as a raw landing zone until a transformation applies change semantics.
- Validate the initial-load boundary, permissions, file behavior, and ongoing freshness before cutover.
- A correct migration path accounts for retries and replay as carefully as it accounts for the first successful copy.
