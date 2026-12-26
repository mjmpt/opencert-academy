---
id: pcd-l-4.3a
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-4.3]
lang: en
title: "Instrument application logs, metrics, and traces together"
summary: "Emit structured logs and service metrics, propagate trace context, and connect telemetry to a request-level investigation."
origin: ai-draft
sources:
  - url: https://cloud.google.com/logging/docs/structured-logging
    title: "Structured logging"
    checked: 2026-12-19
    expect: ["structured logging", "trace"]
  - url: https://cloud.google.com/trace/docs/trace-context
    title: "Trace context"
    checked: 2026-12-19
    expect: ["trace context", "trace ID"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A meal delivery service has sporadic slow requests. Logs show “request failed” but not the route, dependency, or request ID. Monitoring indicates an increase in latency, while each team uses a different identifier. The on-call engineer cannot connect the user's complaint to an application trace. The team standardizes structured logs and propagates trace context across service calls.
:::

## What you need to know

### Structured logs preserve searchable fields

Cloud Logging can ingest structured log entries with fields such as severity, message, labels, and trace information. Structured logs make it easier to filter by service, route, request identifier, or error class than unstructured lines that contain all details in one sentence. Use stable field names and consistent severity values across services.

Log an event at the point where it adds diagnostic value. A request log might include route, status, duration, and a correlation ID. A dependency log may include operation, latency, and sanitized outcome. Avoid logging authorization headers, secrets, payment details, or full personal records. Structured fields are still data and require access and retention controls.

### Metrics show trends and service health

Metrics aggregate behavior over time. Request count, error rate, latency distribution, queue age, and dependency saturation can reveal a problem before a single log line explains it. Use labels carefully. A metric label with every user ID or request ID creates high cardinality and can make telemetry expensive or difficult to query. Put unique identifiers in logs or traces instead.

Define metrics from the user or system outcome. Request latency should distinguish successful and failed operations when relevant. An average can hide tail latency, so inspect percentiles or distribution metrics. A queue consumer should report backlog and age, not just CPU. A batch job should report duration, records processed, and failures.

### Traces connect work across boundaries

A distributed trace represents a request path through services and dependencies. Trace context carries a trace identifier and span information across boundaries. Cloud Trace can then show how time was spent in application code, network calls, and downstream services. To preserve one trace, propagate context using the documented header or supported client integration.

Not every operation automatically shares trace context. Background events may need the producer's trace information attached to message attributes if the downstream consumer should continue the same trace. Verify library and service support. When a trace is sampled, not every request is retained, so keep logs and metrics that provide broader evidence.

Use the three signals together. Metrics identify when and where behavior changed. Logs describe a specific event. Traces show the path and timing across components. A metric spike without request-level context may be hard to diagnose; a trace without a trend may not show whether an issue is widespread.

| Signal | Best question | Example |
|---|---|---|
| Metric | Is this behavior changing over time? | p95 latency rose after a release |
| Structured log | What happened for this request? | Route returned 503 with dependency timeout |
| Trace | Where did this request spend time? | Database span consumed most of the response time |
| Error report | Which exception groups recur? | Same stack trace across many requests |

## How it works in practice

The team assigns a request ID at the public API boundary when no trace context exists. The HTTP framework and Google client libraries propagate trace context where supported. The service emits structured logs with severity, route, response code, elapsed time, and trace identifier. Metrics report request count, latency distribution, and dependency error rate without including a per-user label.

```json
{
  "severity": "ERROR",
  "message": "menu lookup failed",
  "service": "delivery-api",
  "route": "/v2/menus",
  "request_id": "req-712c",
  "trace": "projects/PROJECT_ID/traces/TRACE_ID",
  "dependency": "menu-store",
  "error_class": "DeadlineExceeded"
}
```

The log excludes the customer's address, token, and full request body. The on-call engineer starts from the latency metric, filters logs by the trace ID, and opens the trace to inspect dependency spans. If the operation is asynchronous, the team checks whether trace context was copied into the event attributes and whether the consumer emitted a linked span.

The team tests instrumentation by sending a synthetic request and verifying that the trace, logs, and metrics appear with consistent service names. It checks access to log fields and retention settings. During an incident, the team records the trace ID in the ticket instead of pasting sensitive payloads.

Telemetry itself needs an owner. Assign responsibility for dashboards, alert thresholds, and field conventions so the signal remains useful as teams add services. Review alert noise after each major release and remove metrics that no longer guide a decision. A runbook should say which dashboard to open first and how to locate a representative trace without exposing customer data.

Include deployment version as a bounded metric or log field so a regression can be compared with the rollout window.

Sampling and retention affect what can be investigated. A high-volume service may retain only a subset of traces or apply log exclusions. Set sampling and log retention from the incident and compliance requirements. Keep error and security events available even if routine successful requests are sampled. Do not retain every payload indefinitely just because storage is inexpensive; define a purpose and access policy for telemetry.

Instrument background jobs separately from request handlers. A job should emit a run ID, source range, records processed, and completion state. If it invokes a downstream API, record the operation latency and sanitized outcome. This allows operators to connect a missed schedule or delayed queue to specific work without pretending that the job is an HTTP request.

## Case evidence: Telemetry field diagnosis

A dashboard shows a sudden rise in a metric, but the service team cannot identify affected requests. The metric label includes request IDs and has created many distinct time series. Logs contain route, status, and trace identifiers, while traces are sampled. The metric can show the trend but is the wrong place for unbounded identifiers. Move request-level correlation to structured logs and traces, keep metric dimensions bounded, and use aggregate route and status labels for alerting. A dashboard query error is another possibility, so compare the underlying time series and ingestion interval before changing instrumentation. Check whether sampling or exclusions explain missing traces; missing trace data does not prove a request did not occur. During remediation, protect sensitive fields and estimate the effect of label changes on existing dashboards and alerts. Establish an owner for field conventions.

:::predict The metric time-series count rises with unique request IDs, while logs retain trace IDs and bounded route fields. What should change first?
Keep aggregate metric dimensions bounded and use log or trace fields for request-level correlation. Validate the dashboard query and sampling behavior, then update alerts with an owner. Do not use the metric as a request-by-request ledger.
:::

:::warning Common pitfalls
- **Writing only unstructured message strings.** Use stable fields for service, route, status, and request context.
- **Putting unique IDs in metric labels.** Avoid high-cardinality dimensions.
- **Logging sensitive request bodies or tokens.** Sanitize at the application boundary.
- **Expecting every request to have a retained trace.** Sampling may omit traces; use metrics and logs too.
- **Dropping trace context between services.** Propagate supported context across HTTP and event boundaries.
- **Using average latency alone.** Inspect distributions and tail behavior.
:::

:::exam-lens Exam focus
- Choose metrics, logs, or traces for different diagnostic questions.
- Explain structured logging and trace context propagation.
- Correlate a request across service boundaries.
- Avoid sensitive data and high-cardinality metric labels.
- Use telemetry to identify and diagnose a performance regression.
:::

## Summary

- Structured logs provide searchable request-level context.
- Metrics reveal trends, rates, and tail latency.
- Trace context connects spans across a distributed request.
- Unique identifiers belong in logs and traces, not unlimited metric labels.
- Correlate telemetry while minimizing sensitive data collection.
