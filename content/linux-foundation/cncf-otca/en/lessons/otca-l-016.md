---
id: otca-l-016
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-2.4
lang: en
title: Use metrics and logs beside traces
summary: Choose signal types for service health and connect aggregated measurements to event details.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/concepts/signals/metrics/
  title: Metrics (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - A measurement captured at runtime.
  - A measurement captured at runtime
- url: https://opentelemetry.io/docs/concepts/signals/logs/
  title: Logs (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - A recording of an event
  - OpenTelemetry automatically correlates your logs and traces.
- url: https://opentelemetry.io/docs/concepts/signals/
  title: Signals (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - The purpose of OpenTelemetry is to collect, process, and export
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
A subscription service begins returning more errors than usual after a database maintenance window. Its on-call dashboard shows request rate, error rate, and latency, while customer support supplies a timestamp and an affected operation. The operator needs a broad signal to establish the incident's scope, then enough detail to explain the behavior of an individual request without confusing aggregate data with event records.
:::

## What you need to know

### Metrics summarize measurements

An OpenTelemetry metric is a measurement captured at runtime with a time and associated metadata. Instruments record measurements, and the SDK aggregates them for export. The resulting data is useful for describing behavior across many operations. Teams use metrics to observe request volume, error rates, process resource use, and latency distributions. An alert based on a metric can detect a change before a person reports it.

Different questions require different measurement behavior. A counter accumulates occurrences, such as completed requests. An up-down counter can increase or decrease, as with a current queue size. A gauge observes a current value at collection time. A histogram aggregates a distribution, which can help describe request durations. An average alone can hide a slow tail: most requests might finish quickly while a smaller group waits several seconds. A histogram supports analysis of the distribution, subject to the backend's aggregation and query capabilities.

Metric attributes let an operator group and compare measurements. For example, a request count grouped by service and response class can reveal which component or outcome changed. Each unique combination can create a separate aggregation stream. This is metric cardinality. Attributes with highly variable values, such as user IDs, full URLs, or arbitrary error messages, can multiply combinations and increase memory and storage costs. Prefer bounded attributes that answer a defined operational question. OpenTelemetry SDK views can customize which instruments are reported, their aggregation, and which attributes are included.

A metric point represents an aggregate, not a full inventory of requests. A spike in errors may show the time window and affected service but will not usually explain every failed request. A dashboard should therefore make the measured unit, grouping, and time range clear. A rate is not the same as a raw cumulative count, and a latency percentile is not a guarantee about every request. State what the chart measures before using it as evidence.

### Logs preserve event details

A log is a timestamped record with optional metadata. Structured logs use stable field names and types, so software can reliably interpret them. JSON syntax by itself does not guarantee a stable schema. If one release writes `status` as a number and another writes free-form text, downstream queries can become ambiguous even when both records are valid JSON.

Existing application logging can be connected to OpenTelemetry through language APIs, SDKs, and bridges. This lets teams adopt collection and export without replacing every logging library at once. Logs can carry trace and span identifiers from the active context. That connection helps an operator move from a slow span to an error record emitted during the same operation. It depends on instrumentation and on the logging pipeline preserving those fields.

Logs can contain sensitive data. Avoid recording credentials, payment details, access tokens, or unnecessary personal information. A useful record includes a concise event name or message, severity, timestamp, stable service information, and carefully selected diagnostic fields. Keep high-cardinality values out of metric labels even when a value is acceptable in a restricted log record. Apply access, retention, and redaction controls to the log destination.

### Select the signal that matches the question

A trace answers how work flowed through operations and how long each span took. A metric answers how a measurement changed across a population and time period. A log answers what a specific event reported. The signals complement each other. An operator can start with an alerting metric, select a representative trace, then inspect correlated logs for details. The sequence narrows the investigation without treating a sample as a full population.

| Need | Primary signal | Example | Follow-up |
|---|---|---|---|
| Detect rising failures | Metric | Error count by service and response class | Inspect representative traces |
| Find a slow dependency | Trace | Long database client span | Read correlated log event |
| Explain a specific error | Log | Structured timeout record | Check trace context and incident metric |
| Plan capacity | Metric | Request volume and resource measurements | Compare over a suitable time range |

## How it works in practice

The subscription operator confirms that the database change aligns with a rise in failures. The dashboard groups request counts by service and outcome, and shows a latency histogram for the same interval. A simplified set of metric labels might be:

```text
service.name="subscription-api"
http.request.method="POST"
http.response.status_code="503"
cloud.region="region-a"
```

The operator checks that those labels are stable and bounded. The dashboard shows an increased number of failed requests after maintenance and a longer latency tail. It does not show which database operation timed out or whether every request failed. The operator uses the service and time interval to locate a trace for one affected support case.

In the trace, a database span is long and ends with an error status. The operator checks its parent span and timestamp, then follows the trace context to the application log. A structured record might look like this:

```json
{
  "timestamp": "2026-12-13T10:42:18Z",
  "severity_text": "ERROR",
  "service.name": "subscription-api",
  "event.name": "database.query.failed",
  "db.system.name": "postgresql",
  "trace_id": "7f...a2",
  "span_id": "31...ce"
}
```

This sample is illustrative. The operator checks the service's agreed schema and does not assume these exact fields are emitted automatically. The trace and span identifiers connect the record to a particular operation. The event name identifies the failure class, while the metric establishes that failures rose across a wider interval.

The team then checks whether the records are complete. It verifies that the application is exporting the expected metric and log streams, that the log bridge is enabled, and that the backend query filters are correct. A missing log correlation field could be an instrumentation issue rather than evidence that no failure detail exists. The team compares multiple traces and logs before changing the database configuration.

Once the immediate cause is addressed, the operator confirms that the error metric falls and latency returns to the expected range. A single successful trace is insufficient to show recovery across the service. They preserve a small set of sanitized examples and the incident's time window, then update the dashboard or alert if the measurement did not make the failure visible soon enough.

### Keep measurement design useful

Start with a decision the metric must support. If an operator needs to distinguish failures by service, outcome, and region, define those dimensions intentionally. Avoid adding arbitrary request identifiers. High cardinality can make aggregation expensive and can obscure the trend with thousands of nearly unique series. A view can restrict attributes or change aggregation when the default output does not match the use case.

For log schemas, decide field meaning and type before creating dashboards that depend on them. Use a consistent event name and severity mapping. Preserve timestamps and trace context where available. When changing a schema, plan queries and consumers that depend on the old form. These practices make it possible to connect an aggregate symptom to an individual event without relying on informal text searches alone.

### Incident review: an error-rate rise with a normal mean

At 09:20 a subscription service begins returning intermittent failures after a database maintenance window. The request counter is steady, the error ratio rises from its normal baseline, and average latency changes very little. Support provides a timestamp and an operation name. The on-call engineer first checks metric definitions and grouping: the counter is a request count, the error ratio uses a bounded status-class attribute, and the latency chart is an average over the affected service. Those facts establish scope, but none identifies the event that caused an individual failure.

Three explanations compete. The first is that request volume increased and made the error count look larger. The counter grouped by service and response class shows approximately the same request volume as the prior interval, while the proportion in the error class increases. The second is that one slow dependency raised the average. The average barely moves, but a latency distribution shows a change in the upper tail. This is compatible with a smaller group of requests waiting much longer while most remain fast. It does not prove a database cause.

The third explanation is that a deployment changed database behavior. The operator selects one failed request from the affected interval and follows its trace. The trace shows the API span, a database client span, and a failed completion. A correlated log event at the same timestamp contains a timeout category and the operation name, with the trace context attached. A second failed trace contains the same dependency boundary. This pairing is stronger evidence than searching free-form logs for a customer identifier. A successful request in the same interval has a database span with shorter duration and no failure event.

The team compares these examples with the deployment record and finds that the database maintenance window overlaps the increase. This is temporal alignment, not causal proof. The operator checks whether the failures are isolated to the affected service, whether the database span failures precede API errors, and whether a control service using the same database shows the same pattern. The control remains stable. The incident lead can now state that errors are concentrated in the subscription service's database operation during the window, while still keeping the deployment as a candidate cause pending the database team's evidence.

The metric supports detection and scope. The trace shows the operation sequence and where the request failed. The log preserves the event details needed to distinguish timeout from validation failure. These signals complement each other because their data shapes answer different questions. A metric point is an aggregation, so it cannot identify the exact request. A trace may be sampled or incomplete, so it cannot be treated as a complete request census. A log record may be missing context or have inconsistent fields, so correlation should be checked rather than assumed.

For follow-up, the team records the metric query window, dimensions, and aggregation; the trace IDs for the representative examples; and the log event names and timestamps. It avoids putting arbitrary exception strings or user values into metric attributes, where every distinct value could create a new series. It also checks that log timestamps represent event time and that trace context is preserved through the service boundary. The decision to roll back or adjust the database is made from the combined evidence and the responsible team's change record, not from one signal alone.

:::predict Request volume stays flat, the error ratio rises, average latency stays nearly flat, and the upper latency tail expands. A failed trace contains a slow database child and a correlated timeout log. What does the metric evidence establish, and what does it not establish?
It establishes that the affected population has more errors and a worse latency tail despite stable volume. It does not identify a specific failed request or prove the database change caused the incident. The trace and log support the database-operation explanation for sampled requests; compare additional examples and the change timeline before assigning cause.
:::

:::warning Common pitfalls
- **Treating a metric value as an individual request record.** Use a trace or log to inspect a specific operation.
- **Using averages as the only latency view.** Inspect the distribution and the time window.
- **Adding unique identifiers as metric attributes.** Keep dimensions bounded and operationally meaningful.
- **Assuming valid JSON is a stable log schema.** Define consistent field names, types, and meanings.
- **Assuming trace and log correlation happens without context.** Verify instrumentation and preservation of IDs.
- **Storing sensitive values in telemetry.** Minimize data and apply redaction and access controls.
:::

:::exam-lens Exam focus
- Match metric instruments and aggregation to the measurement question.
- Distinguish metric cardinality and aggregate data from individual trace or log detail.
- Recognize stable structured logs and the role of trace context in correlation.
- Combine signals to investigate an incident and confirm broad recovery.
:::

## Summary

- Metrics provide measurements and aggregate trends across time and dimensions.
- Instrument choice and attributes affect what the metric can answer and its cardinality.
- Logs record timestamped events, and stable schemas make them easier to process.
- Trace context can connect an event record with the operation that produced it.
- Use metrics for scope, traces for request paths, and logs for event details.
