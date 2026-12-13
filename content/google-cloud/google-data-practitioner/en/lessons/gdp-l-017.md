---
id: gdp-l-017
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-3.1
lang: en
title: Place transformations in an ETL or ELT design
summary: Compare transformation before loading with transformation after loading and select a placement that meets
  constraints.
origin: ai-draft
sources:
- url: https://cloud.google.com/dataform/docs/overview
  title: Dataform overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Extraction, Loading, and Transformation (ELT)
  - data transformation in BigQuery
- url: https://cloud.google.com/bigquery/docs/introduction
  title: BigQuery overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - data warehouse
  - analyze data
- url: https://cloud.google.com/dataflow/docs/overview
  title: Dataflow overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Dataflow is designed to support batch and streaming pipelines at large scale
  - Apache Beam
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

A public transit authority receives vehicle telemetry and fare transactions from several systems. Its privacy office requires direct identifiers to be removed before broad analytics access, while its analysts need raw history retained for controlled investigations and flexible reporting. The data architect must decide which transformations happen before loading and which can safely happen inside the analytical platform.

## What you need to know

### ETL and ELT describe placement

ETL means extract, transform, then load. Data is changed before it is written to the target system. ELT means extract, load, then transform. Data is first loaded into the destination, then transformed using destination compute. Both patterns can produce reliable analytical data. The choice is about where data changes, what raw material is retained, what controls apply, and what compute is appropriate.

In ETL, the processing layer can validate records, standardize fields, or remove information before the warehouse receives them. This can be useful when the destination should never contain unfiltered source values, when the source format must be converted before loading, or when the destination lacks the required processing capability. The team must manage the processing logic and ensure it does not discard values needed for later correction or auditing.

In ELT, source data is loaded into the destination, then transformed there. BigQuery can run SQL over landed data. Dataform can organize SQL transformations and dependencies in BigQuery. ELT can preserve a raw layer and let analysts build curated models without running a separate transform before every load. It also makes permissions, retention, cost, and isolation important: raw data should not be broadly available just because it has been loaded.

### Place each control deliberately

The transit authority has a genuine pre-load privacy requirement for direct identifiers. That requirement may call for a controlled ingestion or processing step that removes or tokenizes those fields before writing to a broadly accessible analytical dataset. The team must verify that the chosen path actually meets its privacy policy. A later SQL transform is not equivalent if raw identifiers have already landed in a location accessible to unauthorized users.

Other work can occur after loading. Converting timestamps to the authority's reporting timezone, joining routes to service calendars, and deriving monthly aggregates may be appropriate BigQuery SQL transformations after access is restricted. These rules change as reporting definitions evolve. Keeping the original permitted records in a controlled raw dataset can support reproducibility, while curated datasets expose only the fields needed by analyst roles.

ETL and ELT can coexist. A pipeline might extract data, apply a mandatory privacy transform, load a protected raw or semi-processed table, then use ELT to build reporting models. Do not force the entire data lifecycle into a binary label. Draw the sequence of operations and state which system handles each transformation. The label should summarize the design, not replace it.

### Compare tradeoffs beyond sequence

Consider data volume, transformation complexity, latency, correction needs, and access boundary. A large dataset may benefit from executing analytical SQL in the warehouse rather than exporting all records to a separate transform tier. A stream that must be normalized before it reaches a restricted destination may need a streaming processing stage. A source system with constrained bandwidth may require filtering or projection before transfer. A simple batch import may need little preprocessing.

Also plan for failures and reprocessing. If a transform fails after landing, ELT can often rerun from retained input, provided the raw layer and permissions are designed for that purpose. If a pre-load ETL transform fails, the team needs a safe way to replay the source or recover staged records. In either pattern, define idempotency, duplicate handling, schema evolution, and how corrected source records affect downstream outputs.

| Decision factor | ETL placement | ELT placement |
|---|---|---|
| Where transformation runs | Before loading to target | After data lands in target |
| Common reason | Pre-load filtering, format conversion, or required boundary | Use destination SQL and retain governed source history |
| Main design question | Can the processing step preserve needed data and replay safely? | Are raw data access, retention, and compute controlled? |
| Typical risk | Required logic becomes a separate maintenance burden | Sensitive or poor quality source values may be exposed prematurely |

## How it works in practice

The architect draws two layers. The first is a restricted landing zone for permitted source fields. The second contains curated reporting tables for analysts. A service account used by ingestion can write to the landing dataset; analyst identities receive access only to approved curated datasets. The precise IAM design is handled as a separate access decision, but transformation placement must respect those boundaries.

For fare transactions, the authority removes or replaces direct identifiers in an ingestion stage before loading records to the analytical landing area. It records a stable transaction key only if the privacy design allows it and documents how corrections map to prior records. The team tests representative inputs containing missing identifiers, malformed timestamps, and duplicate delivery. Rejected rows are quarantined with restricted access and a defined retention period. They are not silently dropped, because silent loss would make reconciliation impossible.

Once the permitted data is in BigQuery, SQL can standardize route codes and join the fare records to a versioned service calendar. A conceptual model could be:

```sql
SELECT
  DATE(event_time, 'America/Los_Angeles') AS service_date,
  route_id,
  COUNT(*) AS fare_events
FROM `transit_landing.fares_permitted`
WHERE event_time IS NOT NULL
GROUP BY service_date, route_id
```

This query is illustrative. Production logic must confirm the correct timezone, daylight saving treatment, event correction rules, and the calendar's effective dates. The analyst facing table should expose the minimum required dimensions and metrics. The retained permitted landing data supports rebuilding the aggregate when route mappings or reporting rules change, while access restrictions keep the landing zone from becoming a convenient unrestricted copy.

The review checklist asks whether every field is permitted to cross the ingestion boundary, whether raw history has an owner and deletion schedule, and whether a late corrected event will update downstream results. The authority runs a controlled backfill in a nonproduction dataset and compares counts before publication. Monitoring tracks records received, records rejected, and output freshness. These controls matter regardless of whether a team calls the overall pattern ETL or ELT.

## Common pitfalls

- **Treating ELT as permission to load everything.** Apply classification and access rules before data lands in a broadly available destination.
- **Assuming ETL means better quality.** Transformation location does not guarantee validation; define checks and failure handling explicitly.
- **Deleting raw data without considering correction needs.** Retain only what policy permits, and make replay requirements part of retention design.
- **Using the label instead of a pipeline diagram.** Show each transformation and its system so security and operational boundaries are reviewable.
- **Forgetting late arriving data.** Decide whether downstream models rebuild, merge, or otherwise account for corrected source records.

## Exam focus

- Explain the sequence difference between ETL and ELT.
- Choose transformation placement using privacy, data volume, destination capability, and latency.
- Recognize that ETL and ELT steps can coexist within one end to end pipeline.
- Identify the operational impact of raw data retention and replay requirements.

## Summary

- ETL transforms before loading, while ELT transforms after loading into the target.
- BigQuery SQL and Dataform support transformations after data is available in BigQuery.
- Mandatory pre-load controls must run before data crosses the relevant access boundary.
- Retention, replay, and permissions are part of transformation placement.
- Describe actual pipeline stages instead of relying on a single ETL or ELT label.
