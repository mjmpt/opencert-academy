---
id: gdp-l-002
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-1.1
lang: en
title: Select transfer and processing tools for changing feeds
summary: Match managed transfers, Dataflow, and BigQuery to movement and processing requirements.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/dataflow/docs/overview
  title: Dataflow overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - ETL (extract-transform-load) workflows
  - Dataflow uses the same programming model for both batch and stream analytics
- url: https://docs.cloud.google.com/bigquery/docs/external-data-sources
  title: Introduction to external data sources (Google Cloud)
  checked: '2026-12-13'
  expect:
  - For extract-load-transform (ELT) workloads
  - writing the cleaned result into BigQuery storage
- url: https://docs.cloud.google.com/bigquery/docs/dts-introduction
  title: BigQuery Data Transfer Service overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - automate scheduled, managed data transfers into BigQuery
  - You can also initiate data backfills
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A public health analytics team receives partner extracts, a Cloud Storage drop, and event messages. One feed is a scheduled connector load, one needs multi-step transformations, and one must remain queryable before it is copied. Choose fit-for-purpose tools.

## What you need to know

### Separate movement from processing
Data ingestion moves data from a source to a destination. Processing changes, filters, aggregates, enriches, or validates it. A service may support both, but the requirement should identify which work is needed. A connector that moves rows on a schedule does not automatically implement every domain rule. A processing pipeline that can read and write data may be unnecessary for a simple supported transfer.

First classify the arrival pattern. A periodic export might be a file in Cloud Storage. A database may expose incremental changes. An application may publish events continuously. Then identify the required latency, expected volume, supported formats, retry behavior, and acceptable loss or duplication. Ask whether consumers need a full snapshot, incremental changes, or both. These distinctions guide tool choice more reliably than choosing a familiar service by name.

### Use managed transfer when the connector fits
BigQuery Data Transfer Service automates scheduled, managed data transfers into BigQuery. Its supported sources include Cloud Storage and multiple databases, warehouses, SaaS, and Google services. A transfer configuration uses the destination dataset's location, and the service processes and stages data in that location. Confirm that the source connector, format, authentication model, schedule, and regional design fit before selecting it.

Transfers are appropriate for recurring movement with minimal custom transformation. A transfer can be configured through the console, bq, or the API. Backfills can help recover gaps or outages. However, source-side outages may affect delivery, and the documented data delivery SLO does not apply to transfers from non-Google Cloud sources. Operational plans should inspect transfer run history and source health rather than assuming a configured schedule guarantees a completed load.

BigQuery Data Transfer Service transfers data into BigQuery, not out of it. It is not a universal copy tool for arbitrary destinations. Dataset copies and scheduled queries are related capabilities, but they solve different operations. A scheduled query transforms data already available to BigQuery. A dataset copy duplicates dataset contents. Identify the operation precisely before selecting the configuration.

### Use Dataflow for pipeline processing
Dataflow is a managed service for batch and stream data processing. Pipelines use stages to read, transform, aggregate, enrich, join, and write records. The same programming model supports batch and stream analytics. Use it when the data needs custom processing, multiple stages, or continuous event handling that exceeds a simple scheduled transfer.

A common design sends events through Pub/Sub, uses Dataflow to parse and enrich them, and writes output to BigQuery for analytics. A pipeline can address late or malformed records with explicit logic, but the team must design error handling and monitoring. Dataflow's monitoring interface shows pipeline progress and execution details, which helps identify bottlenecks or high latency. It does not remove the need to define what a valid event means.

If records are already in BigQuery and transformation is SQL-centered, BigQuery may be simpler. For ELT, data can be loaded and cleaned into BigQuery storage with a CREATE TABLE AS SELECT query. If the requirement is to query data where it resides without migration, external data sources may help. An external table stores metadata and schema in BigQuery, while the actual data stays in the external source. That distinction affects latency, availability dependencies, and whether a durable BigQuery copy exists.

### Choose based on constraints

| Requirement | Suitable starting point | Check before implementation |
|---|---|---|
| Supported source, recurring load to BigQuery | BigQuery Data Transfer Service | Connector support, destination location, run history, backfill need |
| Multi-stage batch transformation | Dataflow batch pipeline | Processing logic, error handling, worker and job monitoring |
| Continuous events with enrichment | Pub/Sub plus Dataflow streaming pipeline | Ordering assumptions, duplicate handling, late events, sink behavior |
| SQL cleanup of loaded data | BigQuery query or data preparation | Schema, query cost, staging, validation, publication method |
| Query external data without copying | BigQuery external data source | Source availability, feature fit, query performance and access |

No row in this table is a universal prescription. An architecture can combine services. For example, a scheduled transfer can land data, BigQuery can perform SQL transformations, and a separate pipeline can process event streams. Combining components adds handoffs and permissions, so each stage should have an owner and observable success criteria.

## How it works in practice

The health team has three requirements. A partner's supported SaaS export should arrive every morning in BigQuery. Choose a managed transfer if its connector and configuration match the source, then set the destination dataset location intentionally. Define an alerting and backfill procedure for missed periods. Check the first runs and reconcile expected dates before trusting a dashboard.

A second feed places JSON files in Cloud Storage. Each record must be normalized, checked against reference data, and sent either to a curated table or a rejection stream. If the work is batch-oriented and involves several transformations or enrichment stages, Dataflow is a reasonable candidate. A simpler SQL-friendly file load may instead land raw rows in BigQuery and transform there. Compare the operational burden and replay needs before committing to one.

The third source emits near-real-time events. A Pub/Sub to Dataflow to BigQuery path can transform the messages as they arrive. Define an event identifier, event time, required fields, and malformed-record behavior. The pipeline should expose processing status and latency. Decide whether downstream reports tolerate repeated events and how reconciliation detects missing intervals. Do not assume that a service's processing mode removes source-level duplicate events.

A different team needs to join a small, frequently updated external reference table with BigQuery data and does not require a durable copy. An external data source may avoid repeated reloads. If the reference source must remain available during its outage, or if query performance is inadequate, copy it into BigQuery on an agreed schedule instead. The team should document the maximum acceptable staleness and the fallback behavior.

A practical selection record can be short: source and owner, arrival mode, destination, freshness target, transformation steps, failure route, replay method, data location, and quality checks. This record prevents a common design gap where a transfer job exists but nobody owns partial failure. For every stage, record what success means. A green job with an empty result may still violate the business requirement.

Before production, test representative normal, malformed, duplicate, late, and empty inputs. Verify counts at boundaries and confirm that a retry does not create unintended duplicate business records. Exercise a backfill in a controlled dataset. Validate permissions using the service identity that performs the job, not only a human administrator account. Finally, make monitoring actionable: route failures to an owner, include the affected interval, and document the recovery path.

## Common pitfalls

- **Using a transfer service for unsupported custom processing.** Confirm the connector scope and put custom transformation in an appropriate processing layer.
- **Building a Dataflow job for a straightforward scheduled connector.** Prefer the smaller operational surface when a managed transfer meets the requirement.
- **Calling an external table a loaded copy.** Its data remains at the external source.
- **Ignoring destination location.** The transfer configuration and destination dataset location are related; plan them together.
- **Assuming a successful schedule means fresh data.** Monitor actual runs and reconcile expected source intervals.
- **Overlooking retry duplication.** Define stable identifiers and reconciliation checks at the business level.

## Exam focus

- Map supported scheduled inbound movement to BigQuery Data Transfer Service.
- Recognize Dataflow as a batch and streaming processing service with staged transformations.
- Choose BigQuery ELT when loaded data can be transformed effectively with SQL.
- Distinguish querying external data from persisting a copy in BigQuery.

## Summary

- Classify each need as movement, processing, or both before naming a service.
- Managed transfers fit supported recurring inbound loads and have backfill capabilities.
- Dataflow supports multi-stage batch and stream pipelines.
- BigQuery can transform loaded data with SQL; external tables leave data at their source.
- Make freshness, failure ownership, replay, and quality checks explicit for every feed.
