---
id: lpidev-l-037
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-704.3
lang: en
title: Choose a log stack for an operational question
summary: Compare collectors, processing pipelines, storage, and query models when selecting an open source log management
  stack.
origin: ai-draft
sources:
- url: https://grafana.com/docs/loki/latest/get-started/overview/
  title: Loki overview (Grafana)
  checked: '2026-12-13'
  expect:
  - scrapes your logs
  - queries written in LogQL
- url: https://docs.fluentbit.io/manual/concepts/data-pipeline
  title: Data pipeline (Fluent Bit)
  checked: '2026-12-13'
  expect:
  - Data processing flows through the pipeline following these concepts in order
- url: https://docs.opensearch.org/latest/observing-your-data/
  title: Observability (OpenSearch)
  checked: '2026-12-13'
  expect:
  - Send web logs to OpenSearch using Fluent Bit and Data Prepper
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
A small software company receives application logs from two Kubernetes clusters and three virtual machines. During an incident, the on-call engineer needs to find failed requests across both environments, while the security lead needs access records retained under a separate policy. The team has limited operations capacity and must decide which parts of an open source log stack to run and own.
:::

## What you need to know

### Treat logging as a pipeline

A log management stack moves events from their source to a place where people can search and act on them. A practical path has five stages: application or host, collector, optional processing layer, storage and query interface. These roles can run in separate products or overlap. Naming each stage helps diagnose whether an incident is caused by missing source data, a collector, transport, storage, or a query.

A collector runs near the source or receives events from it. It reads files, container streams, or another supported input, applies filters or parsers when configured, and sends records to an output. Fluent Bit describes its pipeline using input, filter, and output plugins. An input gathers records. Filters can modify, enrich, or discard records. Outputs deliver them to destinations. This separation is useful because collection and destination changes can be reviewed independently.

A processing service can take on heavier transformations, routing, or buffering between agents and storage. OpenSearch Data Prepper is a server-side collector that supports filtering, enrichment, transformation, normalization, and aggregation for downstream analysis. In an OpenSearch observability path, logs can travel from a log collector or OpenTelemetry Collector to Data Prepper and then an OpenSearch index. That extra service adds operational capacity and another failure boundary. Use it when its processing or routing role solves a stated need, not merely because the diagram has a box for it.

### Match storage to search patterns

Loki groups log entries into streams identified by labels. Its documentation explains that labels organize and group messages, while the content of each line is not indexed. A query first selects streams by labels and then searches entries in those streams. This model can fit teams that want to group logs by bounded source attributes and search their contents without indexing every field. It makes label design important: labels such as environment, service, and cluster are usually bounded; request IDs, user IDs, or client IPs may have a very large number of possible values.

High-cardinality labels can create many streams and hurt performance and cost effectiveness. Loki recommends using structured metadata for frequently searched high-cardinality data. Keep useful event attributes in the log record or structured metadata rather than promoting every field to a label. Think about the questions operators actually ask. “Show production API errors from cluster east” can use bounded labels. “Find every event for request ID R” should use an appropriate searchable field or line filter, not an unbounded label.

OpenSearch uses indexes and provides observability tools for ingesting, exploring, visualizing, and alerting on logs, traces, and metrics. Its log analytics tutorial shows a flow that sends web logs using Fluent Bit and Data Prepper, then queries and visualizes them in OpenSearch Dashboards. This approach supports indexed search and analytics, but the team must plan mappings, index lifecycle, capacity, access, and retention. Broadly indexing arbitrary fields may consume resources and complicate schema changes. Establish which fields need structured queries and which can remain as message text.

### Select the smallest useful topology

| Requirement | Loki-oriented design | OpenSearch-oriented design |
|---|---|---|
| Group logs by source and search text | Streams selected by labels, then line queries | Indexed documents and query tools |
| Frequently query many event fields | Keep high-cardinality fields out of labels; use metadata or line parsing | Map selected fields for structured search |
| Processing before storage | Collector filters or a separate processing layer | Fluent Bit and optionally Data Prepper |
| Operational ownership | Maintain collector, Loki, and query access | Maintain collector, Data Prepper if used, OpenSearch, and dashboards |

This table describes the documented models, not a guarantee that one product always performs better. Test representative data and queries with realistic volume before committing to a storage layout.

### Separate logs from metrics and traces

### Plan for failure and retention

A collector can stop, lose access to a file, or fail to deliver to its destination. A storage service can reject writes because of capacity, authentication, or schema problems. Alert on delivery failures and inspect collector health. Buffering can absorb temporary outages, but it does not create unlimited capacity. Decide what happens when buffers fill and whether the source retains records long enough for recovery.

Retention is a policy decision tied to operational, legal, and security needs. Set a documented period per data class, then verify the storage mechanism actually expires or deletes the data. A dashboard time range is not a retention policy. Restrict destructive controls and audit changes to retention settings. For incident response, define who can search sensitive logs and how access is reviewed.

## How it works in practice

A platform team has an operational query: identify HTTP 500 responses in production and compare them between two clusters. The team chooses a collector on each Kubernetes node and a Loki destination because the first requirement is source-grouped log search. It uses bounded labels for environment, cluster, and service. It leaves request IDs and client addresses in the event body or structured metadata.

The team first validates a single representative record. For example, the application emits JSON with a timestamp, `level`, `status`, `request_id`, and `message`. It verifies that the collector sees the record, that the destination accepts it, and that the labels identify the right stream. It then searches a narrow time range, checks a known incident timestamp, and compares results with the application's own counters. The query might look like this in LogQL:

```logql
{environment="production", cluster="east", service="checkout"} |= "status=500"
```

This example assumes the message contains that literal text. If the event is JSON, the team can use a parser stage appropriate to its installed Loki version and event shape. It does not assume that `status` is automatically indexed as a label. It checks the query against actual records before writing an alert.

Next, the team decides that the security lead needs an indexed search over selected audit fields. Rather than silently changing the operational store's label scheme, it pilots an OpenSearch route for the audit event class. The proposed flow is collector to Data Prepper to OpenSearch. They send a small sample, inspect parsed field names, test a query for a known actor and action, then confirm the index access policy and expiry behavior. The processing route is documented because it creates another service to patch, monitor, and recover.

For either path, the change ticket records source locations, excluded sensitive fields, expected daily volume, retention period, failure alerts, and a rollback plan. Operators test with synthetic records that contain no secrets. They stop the test and inspect collector errors if events disappear, instead of widening permissions blindly. After deployment, they compare incoming event counts with source counts and search known examples from both clusters.

### Worked diagnostic: locate the missing segment of a log route

Application source counts continue increasing, but the central store's newest event time is ten minutes old. Fluent Bit input counts rise while output retries and destination errors rise as well. This evidence points to delivery after collection, not a lack of application events. Check destination reachability, authentication, and backpressure before changing parsers or widening label selection. If input is healthy and destination writes later succeed but searches remain empty, inspect the stored record shape, timestamp, query time range, and bounded labels. Compare one synthetic record at each stage and stop if it contains sensitive fields. A collector process being healthy is not proof that the destination accepted and indexed the intended records.

:::predict Source event counts and Fluent Bit input counts rise, but output retries rise and the central store's newest event time is ten minutes old. Which pipeline segment should be investigated first, and what should wait?
Investigate collector-to-destination delivery: verify reachability, authentication, retry errors, and backlog. Do not change parsing or labels until records are accepted. If destination writes later succeed but search still misses the event, inspect timestamp, stored fields, query range, and label selection.
:::

:::warning Common pitfalls
- **Treating a collector as the storage system.** A collector forwards and may process records, but you still need to verify destination durability and retention.
- **Making every field a Loki label.** High-cardinality values can create excessive streams. Keep variable identifiers in structured metadata or the event body.
- **Adding a processing tier without an operational reason.** Each tier needs health checks, capacity, credentials, upgrades, and a recovery plan.
- **Assuming indexed search means every field should be indexed.** Select fields based on actual query needs and validate schema and storage impact.
- **Confusing dashboard time range with data expiry.** Configure and test retention at the storage layer.
- **Sending sensitive records to a broad audience.** Minimize fields, restrict access, and audit searches where policy requires it.
:::

:::exam-lens Exam focus
- Trace a log record through collection, processing, storage, and query stages.
- Compare label-based stream selection with indexed document search.
- Identify when a processing tier adds a useful transformation or routing function.
- Recognize that retention, access, and failure handling are part of log management.
:::

## Summary

- A log pipeline has source, collector, optional processing, storage, and query stages.
- Fluent Bit uses input, filter, and output plugin roles.
- Loki organizes records into labeled streams and searches line contents after stream selection.
- OpenSearch supports log ingestion, exploration, visualization, and alerting.
- Choose bounded labels, deliberate indexed fields, and explicit retention controls.
- Test the full path with known records and monitor both source and collector delivery.
