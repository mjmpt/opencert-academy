---
id: gdp-l-001
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-1.1
lang: en
title: Choosing ETL or ELT for a governed analytics feed
summary: Choose ETL or ELT based on transformation location, replay needs, and governance.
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

A regional food distributor must combine nightly supplier files with sales data while preserving a reviewable raw record. Decide where transformations should occur, how to validate the result, and how to recover a bad batch.

## What you need to know

### Start with the transformation boundary
ETL means extract, transform, then load. Data is shaped before it reaches its analytical destination. ELT means extract, load, then transform. Data lands in the analytical platform first, and the platform transforms it with its own compute. Both can produce a clean reporting table. The choice is about where the transformation runs, when the raw representation is retained, and which team can operate that step.

A small partner file with inconsistent encodings may need parsing and rejection before loading. A high-volume relational feed whose raw rows should remain available for replay may be loaded to a landing dataset and transformed in BigQuery. Neither order is universally better. The source format, volume, latency, transformation complexity, governance needs, and operational skills determine the boundary. Keep an immutable or access-controlled raw copy when later reprocessing matters, and define retention deliberately.

### Match the service to the work
Dataflow provides batch and streaming processing through a pipeline model. A pipeline reads from sources, transforms or aggregates records, and writes destinations. It fits cases needing code-driven processing, multiple stages, streaming behavior, or transformations that are not naturally expressed as a manageable SQL query. Dataflow can read Pub/Sub messages and write to BigQuery, and Google documents both ETL workflows and BI support as use cases.

BigQuery is a natural ELT engine when data is already loaded or can be loaded in a useful raw form. A CREATE TABLE AS SELECT query can select, clean, cast, and write rows into a curated table. External tables can support querying data where it resides, but external data has different performance and feature tradeoffs from data stored in BigQuery. Do not confuse an external table with an ingestion copy: its data remains in its source.

BigQuery Data Transfer Service automates scheduled managed transfers into BigQuery for supported sources. It handles recurring movement, backfills, dataset copies, and scheduled queries. It is not a general-purpose transformation engine and cannot transfer data out of BigQuery. Choose it when a supported connector and scheduled load solve the movement requirement; choose a processing pipeline when the requirement includes custom record-level logic or streaming behavior.

### Define quality before cleaning
Quality rules should express business meaning. Completeness asks whether required values are present. Validity asks whether values fall within permitted formats or ranges. Consistency asks whether related fields agree. Uniqueness asks whether a business key appears only once. Freshness asks whether records arrive within the required interval. A column can be syntactically valid yet wrong for the business, so pair technical checks with accountable owners and domain definitions.

Cleaning is not indiscriminate deletion. Trim surrounding spaces where they are accidental, normalize known code formats, parse dates using an explicit expected format, and deduplicate only with a defensible key and ordering rule. Preserve rejected rows with a reason when the source owner needs repair. Replacing missing values with zero is unsafe when zero means a real quantity. A missing measurement and a measured zero are different facts.

A useful design separates landing, validated, and curated representations. Landing retains source fidelity and arrival metadata. Validated data has typed columns and recorded quality outcomes. Curated data is shaped for specific analysis. This separation lets analysts use trusted rows without losing evidence about rejected rows. Access and retention should reflect sensitivity; a raw layer is not automatically suitable for broad analyst access.

### Comparison

| Decision | ETL | ELT |
|---|---|---|
| Transformation location | Before destination load | In destination platform after load |
| Strong fit | Complex source-side parsing or controlled pre-load filtering | SQL-friendly transformation with replayable raw data |
| Raw evidence | Must be retained separately if required | Can be retained in a landing dataset |
| Operational concern | Pipeline code and failure handling | Warehouse cost, query governance, and raw-layer access |
| Typical Google Cloud fit | Dataflow pipeline before BigQuery | Load to BigQuery, then transform with GoogleSQL |

## How it works in practice

A distributor receives supplier_daily.csv. The source has a supplier identifier, product code, unit cost, effective date, and optional note. The reporting team needs validated rows by 06:00, but suppliers sometimes resend a file. The engineer first records the original object and arrival time in a restricted landing area. A scheduled load brings the file into a raw BigQuery table. This is ELT because the warehouse performs subsequent shaping.

Before publication, profile the columns and agree with procurement on rules: supplier and product code are required; cost must be nonnegative; effective date must parse; a duplicate is identified by supplier, product, and effective date. Do not silently choose the first duplicate. The business owner decides whether the latest received record supersedes an earlier row. Keep that ordering rule explicit and preserve rejected rows for triage.

A simplified transformation might be:

```sql
CREATE OR REPLACE TABLE `analytics.validated_supplier_costs` AS
SELECT
  TRIM(supplier_id) AS supplier_id,
  UPPER(TRIM(product_code)) AS product_code,
  SAFE_CAST(unit_cost AS NUMERIC) AS unit_cost,
  SAFE.PARSE_DATE('%Y-%m-%d', effective_date) AS effective_date,
  source_object,
  loaded_at
FROM `landing.supplier_daily_raw`
WHERE NULLIF(TRIM(supplier_id), '') IS NOT NULL
  AND NULLIF(TRIM(product_code), '') IS NOT NULL
  AND SAFE_CAST(unit_cost AS NUMERIC) >= 0
  AND SAFE.PARSE_DATE('%Y-%m-%d', effective_date) IS NOT NULL;
```

This query demonstrates typed conversion and basic filtering, but it does not by itself provide a complete rejection ledger or a deduplication policy. In production, write invalid rows to a separate table with a failure reason, and use an explicit window ordering rule for duplicates. Review how CREATE OR REPLACE affects downstream readers and permissions before using it on a shared table. A production workflow often writes a versioned staging table, validates it, then switches a stable view or performs a controlled replacement.

Run checks after transformation. Compare input and output counts, count rejected rows by reason, check key uniqueness, and verify expected date coverage. A sudden zero-row output should stop publication. A quality scan can apply built-in or custom rules to a BigQuery table; its results can be reviewed and exported. Do not treat a scan score as proof of business correctness. A rule must encode the intended constraint, and a sampled scan can miss rare defects.

If a supplier changes the date format, the parse check should expose the problem rather than silently produce null dates. Stop or quarantine the affected batch, contact the owner, and retain the original file. Correct the parsing rule only after confirming the source contract. Reprocess the retained input into a new staging result, rerun the checks, and compare the results before publishing. This controlled sequence is safer than editing already-curated rows by hand.

## Common pitfalls

- **Choosing ELT because the warehouse is available.** Confirm that raw data can be retained safely and that warehouse SQL handles the transformation needs.
- **Choosing ETL for every cleanup.** Simple SQL-friendly shaping may be easier to review and replay after loading.
- **Dropping malformed rows without a record.** Capture counts and reasons so source defects remain visible.
- **Treating null as zero.** Preserve the distinction unless the domain owner defines a justified replacement.
- **Deduplicating without a business key.** Define both the identity columns and which record wins.
- **Publishing after a successful job only.** Check business quality and row-level outcomes as well as job status.

## Exam focus

- Distinguish the order and location of transformations in ETL and ELT.
- Select Dataflow for batch or streaming pipeline transformations and BigQuery for SQL-centered ELT.
- Recognize that BigQuery Data Transfer Service automates supported inbound transfers rather than arbitrary transformations.
- Identify quality dimensions and choose a cleaning action that preserves meaning.

## Summary

- ETL transforms before loading; ELT loads first and transforms in the destination platform.
- Service selection follows source, scale, latency, transformation, and governance needs.
- Retain raw evidence when replay or audit needs require it.
- Define quality rules from business meaning, not from convenient defaults.
- Quarantine invalid records and document deduplication instead of silently discarding data.
- Validate the staged result before exposing it to reporting users.
