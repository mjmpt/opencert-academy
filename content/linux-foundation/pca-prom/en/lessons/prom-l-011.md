---
id: prom-l-011
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-fundamentals-limitations
lang: en
title: Where Prometheus fits and where it does not
summary: Choose Prometheus for numeric time-series monitoring while recognizing its storage, collection, and event-data
  boundaries.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/introduction/overview/
  title: Prometheus overview
  checked: '2026-12-13'
  expect:
  - no reliance on distributed storage
  - time series collection happens via a pull model over HTTP
  - each Prometheus server is standalone
- url: https://prometheus.io/docs/practices/instrumentation/
  title: Instrumentation practices
  checked: '2026-12-13'
  expect:
  - Batch jobs are distinguished by the fact that they do not run continuously
  - the key metric of a batch job is the last time it succeeded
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
A regional online retailer is reviewing its monitoring after a database outage. Its team wants one system for request rates, latency, queue depth, and host health, but also proposes storing audit records and keeping years of detailed history on a single Prometheus server. The platform engineer must separate useful numeric monitoring from workloads that need a different storage or collection design.
:::

## What you need to know

### The workload Prometheus is designed to observe

Prometheus records numerical measurements as time series. A series is identified by its metric name and its label set, and its samples include values at timestamps. This model works well when operators need to see how a measurable quantity changes: requests per second, active connections, bytes used, or seconds spent handling requests. Labels let a query compare meaningful dimensions such as service, region, or response class.

Prometheus is useful during incidents because each server is autonomous and does not rely on distributed storage. A local installation needs no separate remote service to scrape and query its own data. This does not make one instance highly available. Hardware loss, disk failure, capacity exhaustion, and server outages still matter. Replicas or remote storage are additional design choices.

Collection is normally pull based. The server discovers or is configured with targets, requests their metrics over HTTP, and stores the samples it obtains. This design helps the monitoring system control scrape timing and observe whether targets respond. It also creates a network requirement: the Prometheus server must be able to reach each target endpoint. A target hidden behind a firewall or an ephemeral worker that exists briefly may not be reachable at scrape time. Service discovery can update target lists, but it does not remove reachability requirements.

The overview notes an intermediary Pushgateway for short-lived jobs. A batch process that starts and exits between normal scrapes can publish metrics to that gateway for Prometheus to scrape later. This does not turn Prometheus into a general event collector. It is a specific bridge for metrics from short-lived jobs. For continuously running services, the usual design remains direct scraping. Batch-job guidance also emphasizes a last-success timestamp and selected duration or record-count measurements, rather than pushing an unbounded stream of job events.

### Numeric measurements are not event histories

Metrics summarize behavior with numbers, such as an increase in errors or latency. They do not preserve every request body, user action, or audit event. Logs retain discrete records; traces describe a request path across components. A metric identifies the affected time window, while a log or trace helps investigate a particular failure.

Do not encode arbitrary event details as labels. A label value creates a distinct time series for each distinct combination. A request identifier, email address, or raw URL can create enormous numbers of series, consuming memory and storage while making queries harder to operate. Keep bounded dimensions such as method, route template, or response class. Put per-event detail in a system designed to retain and search events.

### Storage and retention limits are design inputs

Prometheus local storage is operationally straightforward, but it is finite. A single server has bounded disk, memory, CPU, and write capacity. Retention settings determine how long local samples remain; they do not create a durable archive. If a business requirement calls for multi-year history, centralized querying across many independently operated Prometheus servers, or storage resilient to a site failure, document that requirement and select an architecture that provides it.

Remote write can send samples to compatible remote storage. It adds a dependency on that destination and its network path. It should not be mistaken for distributed storage built into the local server. A monitoring plan should identify which copy is authoritative, what happens when the remote endpoint is unavailable, and how recovery is measured. For critical alerts, retain an operational path that does not depend on a single remote component.

| Need | Prometheus role | Boundary to account for |
|---|---|---|
| Current numeric service and host behavior | Scrape, store, query, and alert on time series | Capacity and retention are finite |
| A job that exits before a scrape | Publish selected metrics through Pushgateway | It is an intermediary for metrics, not an event archive |
| Per-request diagnostic text | Pair metrics with log storage | Metrics do not retain arbitrary event records |
| End-to-end request causality | Pair metrics with distributed tracing | A time series is not a trace with spans |
| Long-term or site-resilient history | Add a suitable remote or archival design | A standalone server alone does not provide it |

### Availability is not the same as scale-out storage

The standalone design lets a server diagnose problems without an extensive monitoring dependency chain. It does not automatically distribute data or queries across a cluster. Independent servers can monitor separate environments. Federation or remote write can connect parts of an architecture, but each has its own purpose and operating cost.

## How it works in practice

The retailer has a continuously running checkout API and a nightly inventory reconciliation job. The API exposes request counters and duration measurements on a reachable metrics endpoint. Prometheus discovers the API instances and scrapes them. The inventory job runs for two minutes at 02:00, while the scrape interval is one minute and the job may start and finish between two scrapes.

First, keep API metrics on the normal pull path. Expose aggregate requests by route template and response class. Avoid unique order identifiers as labels. Use `/orders/{id}` rather than `/orders/829401` so requests share a bounded route dimension.

Second, treat the nightly job according to its lifecycle. The instrumentation guide recommends publishing selected gauges such as last success through Pushgateway when a short-lived job is difficult to scrape. Prometheus scrapes the gateway. Publish bounded metric names and labels, not customer records or arbitrary events.

Third, map the data-retention requirement. The operations team needs detailed metrics for two weeks and monthly capacity trends for a year. Local retention can support a defined window if disk sizing and backup expectations are tested. The year-long trend can be stored in a remote metrics system or represented by carefully designed long-term aggregates. The decision record names the retention owner, remote outage behavior, and query path. It does not claim that a single local Prometheus server has unlimited storage.

Fourth, assign each diagnostic question to a data source. “Did checkout errors rise?” is a metrics query. “What exception occurred for order 829401?” belongs in a protected log system with appropriate access controls. “Which downstream call delayed this trace?” belongs in tracing. Link dashboards or incident runbooks so an operator can pivot from aggregate symptom to detailed evidence without copying sensitive data into metric labels.

:::predict A target returns HTTP 200 to a request from the Prometheus host. The body contains valid-looking samples, but Prometheus reports a scrape parse error after a proxy rollout. The response header is `Content-Type: application/json`; the same endpoint checked directly on the application host returns a Prometheus text content type. Is this primarily a discovery failure, a proxy response contract issue, or proof that the application has stopped exporting metrics?
This is a response contract issue on the proxy path. The target is reachable and returns a body, while the proxied content type conflicts with the text exposition. Compare exact headers and body on both paths, then correct the proxy behavior so the declared format matches the payload. Keep discovery unchanged unless separate evidence shows a target selection problem.
:::

:::warning Common pitfalls
- **Treating a standalone server as a cluster.** The server is autonomous, but this does not distribute its local storage. Design replicas or remote storage explicitly.
- **Using labels for individual events.** High-cardinality identifiers multiply series. Keep labels bounded and move event details to logs or traces.
- **Expecting a short job to be scraped reliably.** A process can start and finish between scrapes. Use the documented intermediary pattern for selected job metrics.
- **Using Pushgateway as a general queue.** It exposes metrics for scraping; it is not intended to retain arbitrary events or request payloads.
- **Promising unlimited retention.** Local disk has finite capacity. Set a retention target and test disk and recovery behavior.
- **Assuming scrape health explains the cause.** A failed scrape signals missing collection. Investigate reachability, discovery, endpoint health, and configuration separately.
:::

:::exam-lens Exam focus
- Recognize numeric time series as Prometheus's primary data model.
- Explain why the normal collection path is pull over HTTP and identify reachability implications.
- Distinguish standalone reliability from distributed storage or automatic clustering.
- Select Pushgateway for appropriate short-lived job metrics, not as a general event store.
- Match metrics, logs, and traces to the diagnostic question being asked.
:::

## Summary

- Prometheus is designed to record and query numeric time series.
- A server scrapes targets and operates autonomously without relying on distributed storage.
- The standalone model does not provide unlimited retention, clustering, or immunity to host failure.
- Pushgateway can bridge selected metrics from short-lived jobs into a pull workflow.
- Use logs and traces for per-event context that metrics should not encode as high-cardinality labels.
- Make storage, network reachability, security, and failure behavior explicit operational requirements.
