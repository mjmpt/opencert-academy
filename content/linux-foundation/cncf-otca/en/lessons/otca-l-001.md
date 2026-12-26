---
id: otca-l-001
exam: cncf-otca
objective_ids:
- cncf-otca-1.1
lang: en
title: Choose telemetry data for an operational question
summary: Select traces, metrics, or logs based on the investigation question and understand what each signal can
  show.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/concepts/signals/
  title: Signals | OpenTelemetry
  checked: '2026-12-13'
  expect:
  - The purpose of OpenTelemetry is to collect, process, and export
  - The path of a request through your application
- url: https://opentelemetry.io/docs/concepts/
  title: OpenTelemetry Concepts
  checked: '2026-12-13'
  expect:
  - This section covers data sources and key components of the OpenTelemetry project
  - This section covers data sources and key components of the OpenTelemetry project
- url: https://opentelemetry.io/docs/specs/otel/overview/
  title: OpenTelemetry overview specification
  checked: '2026-12-13'
  expect:
  - Each signal provides a specialized form of observability
  - Signals share a common subsystem
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
---

:::brief Scenario
A regional food distributor sees checkout timeouts during its morning dispatch window. The dashboard shows an increase in failed requests, but the on-call engineer cannot tell whether the cause is a slow database call, a saturated service, or a burst of malformed requests. The team must choose telemetry that answers each question without collecting customer secrets.
:::

## What you need to know

### Telemetry describes behavior

Telemetry is data emitted by software or infrastructure so that an operator can understand behavior over time. OpenTelemetry provides APIs, SDKs, conventions, and components that help generate, collect, and export that data. It does not itself serve as the team's monitoring backend. A backend stores, queries, visualizes, or alerts on the exported telemetry.

The three commonly used signals answer different questions. A trace describes the path of one operation through one or more services. A metric is a measurement aggregated over time, such as request count or duration. A log is a timestamped record of an event. They overlap in an investigation, but they are not interchangeable. Choosing a signal begins with the question: “What happened to this request?”, “How often is this happening?”, or “What event was recorded?”

### Traces show a request path

A trace consists of spans connected by a trace identifier and parent relationships. A span represents a timed operation, such as handling an HTTP request, querying a database, or calling a payment provider. Spans can carry a name, start and end times, attributes, events, status, and links. The parent-child structure shows nested work. A span in a downstream service can therefore be examined as part of the original request rather than as an unrelated timing record.

For the distributor, a trace can show that `POST /checkout` spends 35 ms in application validation, 1,420 ms in a database query, and 40 ms formatting the response. That points toward a database path for this sampled request. It does not prove that every slow checkout has the same cause. Traces are individual examples, and sampling or instrumentation gaps can hide some operations. A trace answers “where did this operation spend time?” better than “what is the total request rate this hour?”

### Metrics show trends and distributions

A metric records measurements with an instrument and attributes. Counters accumulate occurrences, gauges report values that can rise or fall, and histograms record distributions such as request duration. The backend aggregates data into time windows. A metric can show that checkout failures rose from 0.3% to 4% at 08:15, or that the 95th percentile latency increased after a deployment.

Metrics are useful for service-level views because they summarize many operations. They usually do not preserve every request as a separate record. Attribute choices matter: a metric tagged with every customer ID can create excessive numbers of time series and expose personal data. Prefer bounded dimensions such as route template, response class, and deployment region. A route template like `/orders/{orderId}` is more useful for aggregation than a distinct path containing each order number.

### Logs preserve event detail

A log record captures an event with a timestamp and body, often with severity and attributes. It can preserve a specific error message, a validation failure reason, or a configuration change. Structured logs use named fields instead of requiring a person or query to parse arbitrary text. When logs include trace and span identifiers, an operator can move from a trace to relevant log records.

Logs can be noisy and expensive if every loop iteration or successful request creates a record. They can also contain secrets by accident. The team should define what is safe to record, avoid credentials and payment details, and use stable fields that support filtering. A log may explain why a particular request failed, but a pile of logs without service context may not show the full request path.

### Signal choice follows the question

| Operational question | Useful first signal | What it provides | Important limit |
|---|---|---|---|
| Did failures rise after release? | Metric | Aggregate count or ratio over time | Does not identify every failed request |
| Which dependency delayed this checkout? | Trace | Timed spans in the request path | One trace may not represent all traffic |
| What validation rule rejected this order? | Log | Event detail and message fields | Needs safe, structured content |
| Is the host running out of memory? | Metric | Repeated measurements and trend | May need host-level instrumentation |

Use more than one signal when the investigation needs both scope and detail. A metric can identify the time window and affected route. A trace can isolate slow work. Logs can reveal the error detail for a specific trace. This is correlation by shared context, not a requirement that every record contain every field.

## How it works in practice

The on-call engineer starts with a metric chart for checkout request count, error count, and duration. The chart shows errors rise immediately after release `dispatch-2026.12.13.2`. The team uses a bounded `service.version` attribute and the route template, so the comparison groups requests by release and endpoint rather than by customer.

Next, the engineer opens a trace for a slow request from the affected interval. Its root span represents the server request. A child span named for the database query lasts over a second. The operator checks whether similar traces show the same pattern and compares them with healthy traces. The evidence supports a database investigation, while avoiding the unsupported conclusion that all errors are database failures.

The trace has a trace ID. The engineer searches structured application logs for that ID and finds a timeout event with the query class and dependency name. The log does not include SQL parameter values or customer data. A deployment record confirms a changed connection pool setting. These three sources answer distinct parts of the incident: the metric establishes scale and timing, the trace locates latency in one operation, and the log gives event context.

The team then records the incident in a dashboard and alert. The alert uses an error ratio over an appropriate window rather than paging on one isolated failed request. The dashboard retains a route and release dimension. Trace sampling remains a separate policy decision: a team may retain more error traces than successful traces if its configured sampler supports that policy, while recognizing that a sampled dataset is not a complete census. No dashboard should imply that missing telemetry means no failure occurred.

Before rollout, the engineer checks the emitted fields. Service identity and deployment version should be consistent across telemetry. The team verifies that trace and log identifiers are present where supported, that metric dimensions remain bounded, and that sensitive values are excluded. The operator also checks the backend's retention and access controls because telemetry can reveal system topology and operational events.

### Reading a telemetry record

Consider a simplified metric point:

```text
metric: http.server.request.duration
unit: s
attributes: http.route=/checkout, http.response.status_code=503, service.version=dispatch-2026.12.13.2
value: 1.42
```

This single example is illustrative. A real histogram contains a distribution, and the metric name and attributes depend on instrumentation and semantic conventions. The point indicates a slow request measurement grouped by route, response code, and version. It does not carry the full database query or identify a customer. A trace and a safe log record provide that additional detail when available.

:::predict A request-rate chart is unchanged, the upper latency buckets rise, and one slow trace spends most of its time in a child operation. What can you conclude now, and what evidence would you seek before naming a root cause?
You can conclude that a subset of requests became slower and that the child operation is where the sampled request spent time. Compare more affected traces and a healthy control, then inspect correlated events and dependency or local wait measurements before assigning cause.
:::

### Worked case: separate a service symptom from a signal gap

At 09:12, the catalog team reports that search requests sometimes return slowly. The gateway dashboard shows request volume near its usual level, while a latency panel has a narrow spike. Three explanations are plausible: the search dependency is slow, a recent gateway change added work, or the latency panel combines routes with very different behavior. The first useful move is to state the question precisely: which operation accounts for the added elapsed time for affected search requests?

The on-call engineer filters the metric to the search route and compares the same five-minute intervals before and after the report. Request rate stays within its usual range, but the upper latency buckets increase. This rules against a broad traffic surge as the immediate explanation, but it does not identify a component. A trace from one slow request shows a short gateway span, a much longer catalog lookup child span, and a brief cache check. That makes the catalog lookup a leading location, not yet a proven cause. A second slow trace has a similar shape. A normal request has a short lookup span, which weakens the idea that the instrumentation always reports a fixed long duration.

The team checks a structured log for the trace identifier. It records a lookup retry, while the cache event is a hit. They compare the same interval on another instance and see the retry pattern there too. The evidence supports a dependency lookup delay with retry activity. It does not distinguish a remote catalog slowdown from local connection contention. The incident update records that boundary and names the next check: compare dependency response timing with local pool wait measurements. This is stronger than saying “the catalog is broken,” because the evidence locates the wait without claiming an unobserved mechanism.

The lesson is to select a signal for the claim it can support. A metric establishes the population trend. A trace locates time in one request path. A correlated log contributes event detail. None should be stretched beyond its scope. If the trace lacks the lookup child span, the correct conclusion is an instrumentation gap, not proof that the lookup did no work. Keep the time interval, route filter, and comparison population in the incident note so another engineer can reproduce the reasoning.

:::warning Common pitfalls
- **Using metrics to reconstruct an individual request.** Metrics aggregate measurements. Pivot to a trace for a request path.
- **Treating one trace as a population statistic.** Check aggregate metrics and multiple traces before claiming a broad pattern.
- **Putting unique identifiers in metric dimensions.** Prefer bounded attributes that make useful groups without creating unbounded series.
- **Logging secrets to make debugging easier.** Record safe identifiers and event categories, then control access to sensitive telemetry.
- **Assuming OpenTelemetry is the storage backend.** It produces and moves telemetry; a backend handles storage and analysis.
:::

:::exam-lens Exam focus
- Match a troubleshooting question to traces, metrics, or logs.
- Explain what a span represents and how spans form a trace.
- Distinguish an aggregated measurement from an individual event record.
- Describe why signal correlation helps an investigation without making the signals identical.
:::

## Summary

- Telemetry is emitted data used to understand software behavior.
- Traces show the timed path of an operation across components.
- Metrics summarize measurements and trends across time and dimensions.
- Logs record timestamped events and can carry useful structured detail.
- Select a signal based on the question, then correlate signals when the investigation needs both scope and detail.
- Protect telemetry by bounding dimensions and excluding sensitive values.
