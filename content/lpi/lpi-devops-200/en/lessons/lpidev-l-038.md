---
id: lpidev-l-038
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-704.3
lang: en
title: Make collected logs useful and dependable
summary: Design parsing, routing, search, and retention practices that preserve trustworthy operational evidence.
origin: ai-draft
sources:
- url: https://docs.fluentbit.io/manual/concepts/data-pipeline
  title: Data pipeline (Fluent Bit)
  checked: '2026-12-13'
  expect:
  - Data processing flows through the pipeline following these concepts in order
- url: https://grafana.com/docs/loki/latest/get-started/labels/
  title: Understand labels (Grafana Loki)
  checked: '2026-12-13'
  expect:
  - Each log stream must have at least one label
- url: https://docs.opensearch.org/latest/observing-your-data/ingesting-observability-data/
  title: Ingesting observability data (OpenSearch)
  checked: '2026-12-13'
  expect:
  - Log collector or OpenTelemetry Collector → Data Prepper → OpenSearch index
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
A managed hosting provider has a service outage report with a ten-minute gap in application logs. Host logs continue to arrive, but application records are inconsistently parsed and the central search contains duplicate events. The operations lead needs a safe way to trace each record through collection, normalize useful fields, and set retention without losing evidence during a collector restart.
:::

## What you need to know

### Make each record interpretable

Keep the original message or preserve enough raw input for troubleshooting when transformations are introduced. A parser that drops an event on one unexpected quote can turn a format defect into an observability outage. Route malformed records to a controlled error stream or tag them for review, subject to privacy rules. Measure parse failures. Changes to parser rules should be tested against representative records from old and new application versions.

Fluent Bit's data pipeline separates input, filter, and output plugins. This lets an administrator reason about where a record is read, how it is changed, and where it is sent. Filters may add metadata, parse content, modify records, or exclude selected events. Excluding records can reduce volume, but it can also erase evidence. Document exclusions and test them against incident and audit use cases before rollout.

### Control labels and fields

Loki requires at least one label on a stream and uses labels to organize streams. The actual content of log lines is not indexed. Queries select streams through labels and then scan matching entries. Consequently, labels should be source descriptors with bounded values. Common candidates include environment, cluster, namespace, and service. Values such as request ID, user ID, timestamp, or arbitrary URL can vary widely and should not become labels by default.

Structured metadata provides a place for useful high-cardinality attributes in Loki when frequent searches need them. This is different from assuming every JSON property becomes a stream label. Keep the distinction clear in the collector configuration and in query examples. An indexed store uses a different tradeoff. In an OpenSearch pipeline, records can pass from a log collector or OpenTelemetry Collector through Data Prepper to an index. Data Prepper can process and transform records before downstream analysis. Decide which fields need mappings and structured queries. Inconsistent field types, such as a status field that is sometimes a number and sometimes text, can cause indexing errors or confusing searches. Validate schemas with real examples before increasing ingestion.

### Preserve delivery and control duplication

A collector restart or destination outage can create gaps or duplicates. The actual delivery guarantee depends on the collector, transport, output, and destination configuration. Do not claim exactly-once delivery without evidence for the entire path. Use stable event identifiers where the application can provide them, and make downstream handling tolerant of duplicates when appropriate.

Buffering trades memory or disk capacity for resilience. A buffer can hold records during a short destination interruption, but a full buffer forces a defined choice: pause inputs, discard records, or apply backpressure where supported. The setting depends on source behavior and data importance. Monitor queue depth, retries, rejected writes, and oldest queued event age. A green process status alone does not prove delivery.

Time synchronization also affects investigations. If hosts have inconsistent clocks, events can appear out of order or outside the search window. Preserve source timestamps and understand any ingestion timestamp added by the collector or store. A large difference between event time and ingestion time can reveal delayed delivery. Query the appropriate time field and check time zones before concluding that a record is missing.

### Apply retention and access rules

Retain only what operations and policy require. Different classes of records can need different lifetimes: verbose debug output, service access logs, and security audit trails do not necessarily share one policy. Configure expiration in the storage system and verify it using a test index, tenant, or controlled sample. Make sure backups and replicas follow the intended lifecycle as well.

| Control | What it protects | How to verify |
|---|---|---|
| Parser test records | Field extraction and malformed input behavior | Compare expected fields with stored sample events |
| Buffer and retry monitoring | Short destination outages | Observe queue depth and recovery after a controlled interruption |
| Timestamp checks | Event ordering and search windows | Compare source event time with ingestion time |
| Retention policy | Storage limits and required evidence period | Confirm old test records expire as configured |
| Search permissions | Confidentiality and integrity | Test allowed and denied roles, then review audit records |

### Build queries from an incident hypothesis

Start with a time window and source boundaries that match the incident. In Loki, a stream selector can narrow by environment and service, then line filters or parsing can locate a status or error phrase. In an indexed system, use mapped fields and time filters. In both cases, state the field's meaning and test against a record known to match. A query that returns zero results may indicate a wrong time zone, an ingestion gap, a changed schema, or a faulty condition.

## How it works in practice

The provider investigates a ten-minute gap. First, the operator compares application source counters, Fluent Bit input and output metrics, destination acceptance, and the central store's newest event time. The checks are performed in order. If input count falls, inspect file paths, permissions, rotation behavior, and application output. If input continues but output retries rise, inspect network reachability, authentication, and destination errors. If destination writes succeed but search shows nothing, validate labels, time range, and parsing.

The sample application writes one JSON event per line:

```json
{"time":"2026-12-13T10:15:20Z","service":"checkout","level":"error","status":503,"request_id":"r-82f1","message":"upstream timeout"}
```

The collector should read the application file using a path and identity that survive deployment changes. Its filter parses JSON and adds bounded environment and cluster metadata. It must not promote `request_id` to a Loki label. A representative Loki query can select the service and environment, then filter for the message text:

```logql
{environment="production", service="checkout"} |= "upstream timeout"
```

The team checks that the `service` label is actually present and that the event timestamp falls inside the query range. If the source uses a different field mapping, the query is updated only after confirming the stored record shape.

Next, the operator uses a staging destination to test malformed JSON, rotated files, and a brief destination interruption. The malformed record is marked with a parse failure and counted, rather than disappearing without trace. During the interruption, the operator watches queue growth and then restores the destination. They verify that queued events drain and compare source and destination counts, allowing for documented duplicate behavior. This controlled test demonstrates the configured response; it does not prove resilience beyond the tested buffer capacity.

For the audit stream, the team routes selected events to an OpenSearch pipeline through Data Prepper. It confirms the field mapping using representative events, applies a dedicated access policy, and tests expiry on a nonproduction index. The service owner documents the retention requirement and who may export records. A scheduled review checks index growth, rejected records, and access grants.

The incident runbook records the sequence of checks, query snippets, and escalation owner. It states how to distinguish a source outage from collector backlog and a search mismatch. The runbook also includes a safe synthetic event that operators can send after maintenance. A successful search for that unique event verifies the complete route without putting credentials or customer information into the test.

### Worked diagnostic: separate parse loss from search mismatch

A log query for checkout `upstream timeout` returns nothing after an application deployment. Source counts and collector input remain steady, while the collector's parse-failure count rises. Inspect a representative new record and compare its field shape with the parser's expected format. Route or count malformed records explicitly, then test the corrected parser against synthetic data in staging. If parse errors fall and the destination accepts records but the query still misses them, verify the stored `service` and `environment` labels and event timestamp before changing the query. Do not promote `request_id` to a Loki label to make one incident easier to find; keep request-level values in the event or structured metadata. This diagnosis distinguishes source delivery, parsing, and query selection.

:::predict The query returns no checkout timeout events after a release. Source and collector input counts are stable, but parse failures rise. Should the operator widen Loki labels or inspect the new event format first?
Inspect a representative event and compare its fields with the parser's expected format. Correct and test parsing in staging, while retaining a count or route for failures. Only after records are accepted should the operator check stored labels, timestamps, and query range.
:::

:::warning Common pitfalls
- **Dropping parse failures silently.** Count and route malformed records so a format change cannot masquerade as an empty service.
- **Using unbounded identifiers as labels.** Keep request-level values in event fields or structured metadata.
- **Assuming process health proves delivery.** Check input, retries, queue age, destination acceptance, and searchable records.
- **Treating buffering as infinite.** Know the capacity and configured behavior when the buffer fills.
- **Using ingestion time as event time without checking.** Compare both when investigating delayed or out-of-order records.
- **Setting retention only in documentation.** Test expiry at the storage layer and include replicas and backups in the policy review.
:::

:::exam-lens Exam focus
- Distinguish parsing and enrichment from collection and storage.
- Identify how Loki labels affect stream cardinality and query selection.
- Trace log flow through Fluent Bit and an optional Data Prepper stage.
- Diagnose gaps by checking source, collector, transport, destination, and query conditions.
- Relate retention and search permissions to the class of log data.
:::

## Summary

- Preserve timestamps and event context, and validate parser behavior with real examples.
- Fluent Bit inputs gather records, filters process them, and outputs deliver them.
- Loki labels should describe bounded sources; high-cardinality values belong elsewhere.
- Buffers and retries need explicit capacity, monitoring, and full-buffer behavior.
- Verify event time, expiry, access policy, and actual searchability in the destination.
- Use controlled synthetic records to confirm a complete pipeline safely.
