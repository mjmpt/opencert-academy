---
id: pcd-l-1.3d
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.3]
lang: en
title: "Move operational records into analytics and AI workflows"
summary: "Separate application storage from analytical consumption and choose reliable paths for loading, streaming, and governed data access."
origin: ai-draft
sources:
  - url: https://cloud.google.com/bigquery/docs/loading-data-cloud-storage
    title: "Load data from Cloud Storage"
    checked: 2026-12-19
    expect: ["load data from Cloud Storage", "BigQuery"]
  - url: https://cloud.google.com/bigquery/docs/write-api
    title: "BigQuery Storage Write API"
    checked: 2026-12-19
    expect: ["Storage Write API", "exactly-once semantics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A fleet application writes delivery events throughout the day. Analysts need daily performance reports, and a forecasting team needs historical data for model training. The application team is concerned that analytical scans will slow down customer-facing reads. The data architect must move records to analytics and AI consumers while preserving a clear source of truth and preventing duplicate processing.
:::

## What you need to know

### Separate operational writes from analytical scans

An operational database serves application transactions and low-latency reads. An analytical warehouse is designed for larger scans, aggregation, and reporting. Sending every dashboard query to the transactional store can compete with application traffic. Conversely, using BigQuery as the authoritative low-latency record store for every request can create the wrong access and cost pattern.

Define the source of truth for each record. Capture changes or events from the operational path and deliver them to analytics using a batch load or streaming pipeline. Preserve source identifiers, event timestamps, schema version, and ingestion timestamps. These fields help identify late data, duplicate events, and changes in producer behavior.

BigQuery can load data from Cloud Storage, which is useful for scheduled files, exports, and backfills. A batch load provides a clear unit of work and is often simpler for periodic reporting. For ongoing records, a streaming write path can reduce latency. BigQuery's Storage Write API has delivery modes and guarantees that should be selected and implemented as documented. A client must track offsets and acknowledgments correctly when relying on exactly-once semantics.

### Schema and partitioning support efficient use

Design an analytical schema around downstream queries. Use stable event identifiers, typed timestamps, and explicit nullable fields. Schema evolution should be reviewed rather than silently accepting incompatible producer changes. A new optional field may be safe, while changing a field's meaning or type can break reports and models.

Partition tables by a field that aligns with common time filters, such as event date, when that matches the query pattern. Clustering can help organize related values for filtering. Partitioning does not repair a poor schema or justify scanning every historical partition. Consumers should filter on partition columns and select the fields they need.

For AI or machine learning workflows, track the extraction timestamp, source snapshot, label definition, and feature calculation version. Training data should be reproducible. A pipeline that selects “latest” records without a bounded time and lineage can produce a dataset that changes after the experiment was recorded. Governed access and de-identification requirements apply to analytics and model training too.

### Reliability requires idempotency and reconciliation

Batch loads can be retried after failure. Design a load job to detect whether a file or partition has already been processed. Use stable identifiers, deterministic destination partitions, or a staging-and-merge pattern. Streaming consumers should expect redelivery unless the chosen API guarantee and client behavior prove otherwise. A deduplication key prevents repeated events from inflating metrics.

Track freshness and completeness. Compare source event counts with loaded records, monitor late arrivals, and retain rejected records for investigation. A completed job can still have silently dropped malformed rows. Alert on schema failures and ingestion lag. For high-value data, reconcile totals by date or source shard before publishing a report or feature dataset.

| Transfer pattern | Good fit | Main verification |
|---|---|---|
| Cloud Storage batch load | Scheduled export or historical backfill | File completeness, schema, and load idempotency |
| Streaming Storage Write API | Lower-latency record ingestion | Client offsets, acknowledgments, and duplicate handling |
| Direct analytical query on OLTP | Small, bounded operational lookup | Avoid broad scans that affect application workload |
| Feature extraction pipeline | Reproducible model datasets | Snapshot, event time, label horizon, and lineage |

## How it works in practice

The fleet service writes an event to its operational store and publishes a durable event containing an event ID, vehicle ID, event time, and schema version. A consumer writes records to a staging table. A scheduled validation compares received events, rejects malformed records, and merges new event IDs into a partitioned analytics table. A model dataset job reads a fixed time range and records its source table snapshot.

```sql
MERGE `analytics.delivery_events` AS target
USING `staging.delivery_events_batch` AS source
ON target.event_id = source.event_id
WHEN NOT MATCHED THEN
  INSERT (event_id, vehicle_id, event_time, event_type, schema_version)
  VALUES (source.event_id, source.vehicle_id, source.event_time,
          source.event_type, source.schema_version);
```

The merge uses a stable event key to make reprocessing safe. It should be accompanied by checks for duplicate source IDs and invalid timestamps. For a very large stream, the team may choose a supported streaming write pattern rather than per-batch merges. The choice depends on latency requirements, throughput, client library support, and correctness needs.

Before delivering a training table, the data scientist records the extraction time, event-time filter, feature logic version, and label cutoff. The pipeline reports row counts by event date and source. If an upstream schema changes, validation blocks publication until the change is reviewed. Analytics users receive access to the curated dataset through governed IAM rather than a copied file with uncontrolled permissions.

The analytics pipeline should distinguish event time from ingestion time. A vehicle may upload an event after losing network connectivity, so the record can arrive later than the event occurred. Partitioning only by ingestion time can put late records into a period that misstates operational performance. Preserve both timestamps and define which one drives each report and model feature. Reprocess affected partitions when late data changes a previously published result.

Data sharing with AI workloads also requires access and lineage controls. Grant the training job access to a curated dataset rather than broad raw operational tables. Record transformations and label windows so a model can be traced to the source events. Before exporting data to a separate project, review residency, retention, and identity boundaries. A model training requirement is not by itself a reason to create an unmanaged copy.

:::warning Common pitfalls
- **Running heavy analytics on the application database.** Separate transactional and analytical load where appropriate.
- **Treating an ingestion job as exactly once by default.** Design idempotency and verify API guarantees.
- **Loading files without schema checks.** Validate types, required columns, and producer version.
- **Building training data from an unbounded “latest” query.** Record a reproducible snapshot and time range.
- **Ignoring late or rejected records.** Monitor freshness, completeness, and malformed rows.
- **Granting broad bucket or dataset access for convenience.** Use governed, role-scoped access.
:::

:::exam-lens Exam focus
- Choose batch or streaming ingestion based on latency and workload needs.
- Distinguish Cloud Storage file loads from continuous write paths.
- Explain why analytical scans should not compete with transactional application reads.
- Apply idempotency, schema validation, and reconciliation to data pipelines.
- Preserve lineage and time boundaries for AI or machine learning consumers.
:::

### Evidence review

Operational and analytical systems have different service goals. The application database supports the request path and its correctness constraints. Analytics supports aggregation, exploration, and model preparation over larger histories. A team should define whether the analytical destination can be eventually consistent and how it detects missing or duplicate records. For batch loads, retain a stable source window and record its completion status. For streaming, choose a documented write path and define retry and deduplication behavior. Exactly-once language must be interpreted within the API and configuration boundaries; it does not mean every downstream transformation is automatically duplicate-free. Reconcile counts or business totals across a known interval, and alert on lag separately from application availability. Limit access to analytical datasets because exported operational records can contain personal or confidential fields. Apply retention and governance rules before creating broad copies.

:::predict The source system contains 48,210 completed events for a closed hour. The analytical table contains 48,210 rows, but a dashboard total is lower because a filter excludes records with a null region. Is the ingestion count evidence of lost events?
No. The matching row count weakens the missing-ingestion explanation. Inspect the dashboard filter and null-region handling, then compare business aggregates across the same time window. Keep ingestion completeness and reporting semantics as separate checks.
:::

## Summary

- Keep operational transactions and broad analytical scans on suitable paths.
- Use Cloud Storage loads for batch files and streaming writes for lower-latency needs.
- Stable event IDs and controlled merges make retries safer.
- Validate schema, freshness, completeness, and rejected records.
- Record source snapshots and feature logic for reproducible model data.
