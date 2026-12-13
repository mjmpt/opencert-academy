---
id: gdp-l-005
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-1.2
lang: en
title: Select an extraction and loading path for operational data
summary: Choose an extraction and load path that fits source limits, freshness, and recovery needs.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigquery/docs/loading-data
  title: Introduction to loading data (Google Cloud)
  checked: '2026-12-13'
  expect:
  - schedule load jobs
  - Batch load
- url: https://docs.cloud.google.com/datastream/docs/configure-bigquery-destination
  title: Configure a BigQuery destination (Google Cloud)
  checked: '2026-12-13'
  expect:
  - change data capture (CDC)
  - append-only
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

A regional hospital network needs to analyze appointment changes from a vendor database. The nightly report is adequate for finance, but the operations desk needs updates within minutes when a slot is canceled. The data engineer must compare a scheduled batch transfer with change data capture and clarify which requirement actually justifies a continuously updated pipeline.

## What you need to know

### Start with latency and change semantics

Extraction is the act of reading data from a source system. Loading places it in a target system. A batch pattern extracts a bounded set at intervals, then loads it as a job. It suits periodic reporting, historical files, and sources that provide reliable snapshots or deltas. The arrival time is the schedule interval plus source preparation, transfer, and processing time. A nightly process cannot promise minute-level freshness simply because the load job itself is fast.

A change data capture (CDC) pattern reads inserts, updates, and deletes from a source change stream or log and propagates them to a destination. Google Cloud Datastream supports streaming changes from supported sources to BigQuery. With a BigQuery destination, the configured write mode affects what the destination represents. Merge mode consolidates changes into a current representation for tables with primary keys. Append-only mode retains change events such as inserts and update or delete records. Tables without primary keys are append-only under the documented behavior.

Do not treat every source export as CDC. A daily file that contains the full current table is a snapshot, even if it arrives every hour. Replaying a snapshot as append-only can duplicate records. Conversely, loading only current rows cannot preserve event history unless the source contains that history. Ask whether consumers need current state, an audit trail of changes, or both.

### Match the product to source and cadence

BigQuery load jobs are a direct batch option for files or supported sources. BigQuery Data Transfer Service can automate supported recurring transfers and scheduled loading workflows. It is not a universal extractor for every database. Datastream is designed for ongoing change replication from supported operational data sources. Dataflow can support custom streaming sources or preprocessing before streaming into BigQuery. Select based on supported source, volume, transformation needs, and freshness target.

The extraction method also affects failure recovery. A batch process can often rerun a bounded interval if its source files and destination behavior are controlled. A streaming process requires monitoring the stream, source connectivity, backlog, and destination processing. Before selecting a solution, identify how it handles a restart, duplicate delivery, late changes, schema changes, and deletes. These are design questions to validate for the chosen source and configuration, not assumptions that a service eliminates.

### Bound the data movement

Extract only the fields and time range needed for the approved analysis. This reduces unnecessary handling of sensitive fields and limits transfer work. Define a stable key for joining updates to prior records. Document source timezone and timestamp semantics. For incremental batch, record a high-water mark such as the last successfully processed timestamp only if the source guarantees its meaning and ordering. Otherwise, a late-arriving update can be missed.

## How it works in practice

The hospital network states two separate needs: finance needs a complete daily appointment snapshot, while dispatch needs near-current appointment status. The engineer avoids forcing both use cases through one undifferentiated pipeline. The daily snapshot remains a batch load for reconciliation. The dispatch feed is assessed for Datastream source support, source logging configuration, primary key availability, and the operational freshness target.

The source table has a stable appointment identifier. Dispatch only needs current status, so the team evaluates merge mode for the BigQuery destination. A compliance analyst separately needs a history of corrections, so the team evaluates append-only events or a deliberately retained audit source. The team documents that a current-state table and an event history answer different questions. It does not silently assume one table can serve both roles.

A scheduled file load can be represented as a simple operational sequence:

```text
1. Export records for the agreed reporting interval.
2. Write a completion marker only after the export is complete.
3. Load the closed file into a staging table.
4. Check schema, row count, key uniqueness, and interval boundaries.
5. Publish the validated batch for downstream queries.
```

Those checks are controls designed by the team. The Google load service does not know the hospital's expected appointment count or business key. The run log records source interval, file identifier, destination table, result, and any rejected-row handling. Reprocessing uses an identified batch and a deliberate overwrite or deduplication rule.

For Datastream, the operator enables the required APIs, configures the source and BigQuery destination, chooses dataset organization and write mode, and sets an acceptable data staleness limit. The current documentation describes BigQuery CDC processing through the Storage Write API and notes that the Datastream service agent receives required permissions. Before production, the team verifies the exact source setup and IAM requirements for its database type. A connectivity test and controlled update in a nonproduction record validate that the change appears as expected.

A monitoring runbook names the owner for a failed batch or delayed stream. For batch, inspect the failed job and re-run only after confirming whether a prior attempt partially completed. For streaming, inspect stream status and backlog, then follow the documented recovery path for that source. Do not repair a delay by granting broad project permissions or by exporting the whole database to a personal workstation.

## Comparison

| Pattern | Data arrival | Destination meaning | Good fit |
|---|---|---|---|
| Scheduled batch load | At defined intervals | Snapshot or bounded batch, depending on source | Daily reporting and periodic files |
| BigQuery Data Transfer Service | Scheduled for supported transfer sources | Repeated transfer into BigQuery | Supported recurring transfer with managed scheduling |
| Datastream with merge | Continuous changes processed into current rows | Current representation for keyed tables | Near-current operational status |
| Datastream append-only | Continuous change events | Historical change records | Consumers that need the change sequence |
| Dataflow streaming | Continuous, custom pipeline behavior | Depends on pipeline design | Custom source handling or preprocessing |

## Common pitfalls

- **Calling a frequent snapshot CDC.** Verify that the source exposes changes, not merely repeated full extracts.
- **Using merge when history is required.** A current-state destination does not preserve every prior value as a change event.
- **Ignoring primary keys.** Confirm keys and documented behavior because merge requires keyed tables.
- **Using streaming without an operational owner.** Define monitoring, recovery, and freshness expectations before enabling continuous ingestion.
- **Assuming a transfer product supports every source.** Verify the current supported-source list for the actual database and configuration.

## Exam focus

- Choose batch when the reporting cadence tolerates bounded periodic loads.
- Select CDC when continuous source changes and freshness requirements justify it.
- Distinguish a current-state merged destination from an append-only event history.
- Consider source support, keys, failure recovery, and data volume as part of service selection.

## Summary

- Extraction frequency should follow the actual freshness requirement.
- Batch jobs fit periodic files and reporting intervals; CDC propagates operational changes.
- Datastream BigQuery write mode changes whether the result represents current rows or change history.
- Stable keys and supported source configuration matter for CDC.
- Keep separate pipelines or tables when current state and audit history are distinct requirements.
