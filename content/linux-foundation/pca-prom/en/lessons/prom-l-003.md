---
id: prom-l-003
exam: pca-prom
objective_ids:
- pca-prom-observability-logs-events
lang: en
title: Separate log records from metric signals
summary: Choose logs for detailed records and metrics for numeric behavior that must be compared over time.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/introduction/overview/
  title: Prometheus overview
  checked: '2026-12-13'
  expect:
  - Prometheus collects and stores its metrics as time series data
  - Metrics are numerical measurements
- url: https://opentelemetry.io/docs/concepts/signals/logs/
  title: OpenTelemetry logs
  checked: '2026-12-13'
  expect:
  - logs
- url: https://opentelemetry.io/docs/specs/otel/logs/data-model/
  title: OpenTelemetry logs data model
  checked: '2026-12-13'
  expect:
  - represent logs from various sources
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
---

:::brief Scenario
A regional online retailer receives a ticket after checkout latency rises during a promotion. The on-call engineer sees a rise in failed requests but cannot tell whether one dependency, a specific request, or a broad capacity issue caused it. The team has application logs and Prometheus metrics, but engineers have been treating both as interchangeable records. The incident review asks the platform team to define which signal answers which question and how to correlate them without turning every log line into a metric label.
:::

## What you need to know

### Metrics describe numerical behavior

A metric is a numerical measurement that can be sampled repeatedly. Prometheus stores metric samples as time series, with timestamps and optional labels. A series such as `http_requests_total{service="checkout",code="500"}` can answer how the count changes, how often failures occur, and whether the rate differs by service or response class. Numeric series are useful for dashboards and alerts because a query can compare values across time and dimensions.

Metrics deliberately summarize. A counter can show that 240 requests failed in a period, but it does not preserve the request body or the full stack trace for each failure. A histogram can summarize latency distributions, but it does not identify every slow transaction. That is a strength when the operational question concerns trend, rate, or proportion. It is a limitation when the operator needs a detailed event record.

### Logs preserve individual records

A log record describes something that happened at a point in time, often with a message and structured attributes. It may include a timestamp, severity, service identity, error code, request identifier, and contextual fields. The record can preserve details that are too varied or high-cardinality for a metric. During an incident, an engineer might search logs for one request ID, inspect the error class, and read the associated message.

A log system can accept application log files, system logs, or machine-generated event records. OpenTelemetry's log data model is designed to represent records from varied sources and includes fields for time, severity, body, resource, and attributes. A log record may also carry trace context. This does not make logs identical to traces: a trace represents work across spans, while a log is a discrete record.

Logs are not automatically complete or trustworthy. An application may omit a record, a collector may be unavailable, clocks may differ, and retention can expire. Access controls and redaction matter because records can contain personal or secret data. Define useful fields and avoid logging credentials, tokens, or unnecessary customer payloads.

### Events describe meaningful occurrences

In operations, “event” is used broadly for a notable occurrence: a deployment, a node restart, a certificate renewal, or a business action. A log line can record an event, and a metric can count event occurrences. The word does not define a separate Prometheus data type. Treat an event as a question about a particular occurrence and its context. Ask what happened, when, where, and with what result. Then select a record-oriented signal when individual context matters.

For example, a deployment event might be represented by a change-management record and a structured log entry. A metric such as `deployment_events_total{environment="prod"}` can provide a trend, but it cannot replace the deployment identifier, actor, commit, and outcome. Conversely, searching every deployment record is a poor way to calculate a continuous failure ratio if a counter already measures failures and attempts.

### Keep the signals complementary

The incident path often begins with a metric alert that identifies a symptom and a time window. The responder then uses labels to narrow the affected service or region, and follows a request or trace identifier into logs or traces. Each signal has a different shape and query pattern. Good instrumentation puts stable dimensions in metrics and useful per-occurrence details in records.

Avoid using unique request IDs, user IDs, raw URLs, or exception messages as metric labels. Every distinct label set creates another time series in Prometheus. A label whose value changes on every request can create an unbounded series population, raising memory and storage cost and making queries harder to operate. Keep metric labels bounded, such as a normalized route, status class, region, or service name. Put request-specific identifiers in logs or traces instead.

| Signal | Typical question | Shape | Good use |
|---|---|---|---|
| Metric | How many, how often, or how much over time? | Numeric samples grouped into series | Rates, ratios, trends, thresholds |
| Log record | What did this component report for this occurrence? | Timestamped record with body and attributes | Error details, request context, audit trail |
| Operational event | What change or occurrence took place? | A domain concept, often represented by a record | Deployment, restart, certificate expiry |
| Trace | Which operations contributed to this request and where was time spent? | Linked spans with timing and context | Cross-service request diagnosis |

## How it works in practice

The retailer's checkout service already exposes a request counter and a failure counter. The team adds a bounded `route` label using a normalized route name, not a literal URL containing an order number. It also ensures each structured error record includes the service, normalized route, error class, and trace identifier. The team uses its log backend for record search and Prometheus for trends.

A responder begins with a query for failures by service and response code:

```promql
sum by (service, code) (rate(http_requests_total{code=~"5.."}[5m]))
```

This produces a rate by stable dimensions. It does not retrieve the failed request details. The responder notes the affected service and interval, then searches structured logs for that service and interval. If a trace identifier is present, the trace view can show which downstream operation consumed time. When the alert concerns all checkout traffic, the metric is the efficient starting point. When one customer reports a specific failed order, an authorized record lookup is more appropriate, subject to privacy controls.

For deployment context, the team records a deployment event with the release identifier and timestamp in its change system. It may also increment a deployment counter for a coarse trend. The incident procedure links the metric alert window to the deployment record, instead of trying to encode the release hash into every request metric. If the deployment event has no observed effect on the time series, engineers can avoid assuming causation merely because timestamps are close.

The team validates the instrumentation with a test release. It confirms the counter rises when requests complete, the labels remain within a known set, and the log record carries the intended context. It reviews the log pipeline's timestamp and retention behavior separately from Prometheus scrape and retention settings. A green scrape target says that Prometheus can collect the exposed metric endpoint. It does not prove that the log collector is healthy or that every application record reached storage.

When a metric alert fires but log search is empty, the responder checks each pipeline independently. The application might have emitted the metric but not a log, the collector may have dropped records, or the query may use the wrong service field. When logs show many errors but the metric remains flat, the instrumentation could count only one branch, or the log stream could include repeated messages unrelated to completed requests. The discrepancy itself is evidence to investigate, not a reason to discard one signal.

:::predict A release review has three evidence items: an application log says “upstream timeout” at 14:02:11, a metric shows the failure counter increased during the same minute, and an operator claims the database restarted at 14:02. Which record can establish the restart claim, and how should the three signals be combined?
The log entry establishes that the application recorded an upstream timeout, and the metric indicates failures increased in the measured interval. Neither alone proves that the database restarted. Confirm the restart using an authoritative event or database service log, then align timestamps and time zones across systems. Use metrics to locate when and how broadly the symptom changed, logs for detailed messages and request context, and event records for discrete actions. Consider clock skew and aggregation windows before claiming exact ordering. If the restart record is absent, mark that hypothesis unconfirmed rather than treating correlation as proof. Preserve query ranges and source identifiers so another responder can reproduce the timeline.
:::

:::warning Common pitfalls
- **Treating a metric as a per-request history.** Use metrics to see aggregate behavior, then inspect records for individual context.
- **Treating every event as a Prometheus metric.** Decide whether the operational question needs a count or the details of one occurrence.
- **Putting unique identifiers in labels.** Keep metric dimensions bounded and place request-specific values in protected logs or traces.
- **Assuming the metric and log pipelines fail together.** Check scrape health and record ingestion separately.
- **Assuming a log proves a metric threshold.** Verify counts and time windows with numerical series designed for aggregation.
:::

:::exam-lens Exam focus
- Distinguish numeric time-series measurements from detailed occurrence records.
- Select metrics for trends, rates, and aggregate comparisons.
- Select logs or event records when an operator needs occurrence-specific context.
- Explain why unbounded identifiers belong outside metric labels.
:::

## Summary

- Prometheus stores numerical samples as time series with timestamps and optional labels.
- Logs preserve detailed records and attributes useful for a particular occurrence.
- Events are meaningful occurrences that may be represented in logs or counted by metrics.
- Metrics, logs, and traces answer related but different diagnostic questions.
- Stable, bounded dimensions belong in metric labels; unique context belongs in records or traces.
- A healthy metrics scrape does not establish that a separate log pipeline is complete.
