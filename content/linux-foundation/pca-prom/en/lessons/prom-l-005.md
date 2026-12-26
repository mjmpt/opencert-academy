---
id: prom-l-005
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-observability-tracing
lang: en
title: Tracing and spans in a request path
summary: Use traces and spans to investigate request paths alongside aggregate Prometheus metrics.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/introduction/overview/
  title: Overview (Prometheus)
  checked: '2026-12-13'
  expect:
  - Prometheus collects and stores its metrics as time series data
  - time series collection happens via a pull model over HTTP
  - Prometheus scrapes metrics from instrumented jobs
- url: https://opentelemetry.io/docs/concepts/signals/traces/
  title: Traces (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - The path of a request through your application
  - A span represents a unit of work or operation
  - Context Propagation is the core concept that enables Distributed Tracing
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
A regional online retailer has a checkout latency alert, but the metric dashboard only shows that the 95th percentile rose after a release. The service owner needs to find whether time is spent in the web handler, inventory lookup, or payment call. The operations team also needs a clear explanation of what Prometheus can establish and what requires trace data.
:::

## What you need to know

### A trace describes one request path

Distributed tracing follows a single operation as it crosses process and service boundaries. A trace is composed of spans. A span represents a timed operation, such as handling an HTTP request, querying a database, or calling a downstream API. Spans carry timing and contextual attributes. Parent and child relationships show nesting and causal structure, while a shared trace identity allows spans created by different services to be associated.

Consider a checkout request. The edge service starts a server span. It calls the cart service, which creates a child client span, and the cart service then calls inventory and payment. The trace can show the duration of each operation and the sequence in which they occurred. If the payment span dominates the critical path, the team has a focused lead for investigation. A trace is a sample of a particular execution, not a population-wide count of all requests.

### Spans have boundaries and context

Instrumentation must define when an operation begins and ends. A span with an overly broad boundary can hide which sub-operation is slow. A span that is created for every trivial function can add volume without improving diagnosis. Useful spans align with operations that cross meaningful service, queue, database, or protocol boundaries.

Context propagation carries trace identity and parent information across a boundary. If the checkout service sends a request to inventory without propagating context, the inventory span may appear as an unrelated trace. Instrumentation must use the propagation mechanism supported by the services and libraries in use. When a system has asynchronous work, the producer and consumer may be linked by trace context even though the work is not a simple nested call. Teams should preserve the causal relationship instead of inventing a misleading parent-child structure.

Span attributes describe the operation with bounded, useful facts such as a route template, peer service, or status. Avoid putting user identifiers, full URLs with sensitive query strings, or arbitrary request content into attributes. Apart from privacy risk, unbounded values create difficult storage and search behavior. A route template like `/orders/{id}` is more useful across requests than a unique path containing every order identifier.

### Metrics and traces answer different questions

Metrics summarize behavior over time. A request-duration histogram can show that a large fraction of traffic became slower, and an error counter can show that failures increased. A trace gives detailed timing for one recorded request and helps expose where that request spent time. Logs preserve discrete event records with message and contextual fields. The three signals complement one another: a metric identifies a time window or affected service, a trace follows a selected operation, and logs provide event details.

Prometheus is primarily a metrics system. It scrapes and stores numerical time series, evaluates PromQL queries, and can trigger alerts from rules. A Prometheus metric can show a latency distribution or error rate, but it does not by itself provide the ordered set of spans for an individual checkout. Do not treat a metric label as a substitute for trace context. Attaching a unique trace ID as a label to every request metric would create a new series for each value and undermine the bounded dimensions expected of metrics.

Sampling is commonly used in tracing pipelines to manage volume, but it means not every request is necessarily available for inspection. A sampled trace can still be extremely useful for diagnosing a class of slow requests, but its absence is not evidence that no request took place. Keep aggregate metrics for broad coverage and use traces to investigate representative or explicitly retained cases.

### Use trace evidence with care

Trace timestamps and durations depend on instrumentation and clock behavior across hosts. A trace viewer can visualize parent-child relationships and elapsed time, but the operator should check whether spans have sensible boundaries and whether context crossed every relevant service. Parallel child spans can overlap, so adding every child duration may overstate wall-clock time. The request's critical path is the sequence of dependent work that determines completion, not necessarily the sum of all recorded span durations.

Use service and operation attributes to navigate traces without creating sensitive or unbounded dimensions. Define retention and access controls according to the data captured. Spans may contain operational metadata that is more detailed than a metric label. Review what instrumentation records before enabling it broadly, and exclude payloads and secrets.

### Comparison

| Signal | Typical unit | Strong question | Main limitation |
|---|---|---|---|
| Metric | Aggregated numeric samples over time | Did latency or error rate change across the service? | Usually does not reveal the full path of one request |
| Trace | Related spans for an operation | Which dependency or operation delayed this request? | Sampling and instrumentation determine which paths are visible |
| Log | Individual event record | What message or state change occurred at this time? | Correlation and aggregation require consistent fields |

## How it works in practice

The retailer sees checkout p95 latency rise from its normal range. First, the on-call engineer uses the Prometheus dashboard to identify the affected interval and confirms the change appears in the checkout latency metric rather than only in one browser report. They compare request rate and error rate to determine whether the release changed traffic volume or failure behavior. Those metrics narrow the incident window; they do not prove which internal call was slow.

The engineer then opens a trace for a slow checkout sampled during that window. The trace shows the checkout server span, a cart child span, and downstream inventory and payment spans. The payment call is long while inventory is close to its recent baseline. The team checks several traces and the payment service's own metrics before attributing the incident. One trace is evidence about one execution, not proof that every checkout followed the same path.

If the payment span is missing, the team checks context propagation and instrumentation at the HTTP client boundary. It verifies that the outgoing request injects trace context and the payment service extracts it before starting its server span. The team avoids adding a unique trace ID to Prometheus labels. Instead, it retains bounded metric labels such as service, route template, and status class, and uses the trace system for request-level detail.

An incident note records the metric time range, the trace identifiers selected under the team's access policy, the affected release, and the next validation step. The trace is useful only if its source and sampling behavior are understood. If the sample is incomplete, engineers report that limitation rather than concluding the missing service was not involved.

:::predict A checkout trace has a 2.8 second total duration. The front-end span lasts 2.8 seconds, a payment child span lasts 2.4 seconds, and the inventory child span lasts 90 ms. Logs show retries in the payment client. Where is the strongest current lead, and what evidence is still needed before changing service configuration?
The payment child span and retry messages are the strongest lead because they account for most of the observed request time. Confirm the pattern across several sampled traces and compare affected requests with healthy ones. Inspect payment dependency status, timeout and retry configuration, and whether retries amplify load. One trace is an example, not a population estimate, and parent and child durations can overlap rather than add as independent costs. Check whether the front end waited on payment or performed other work concurrently. Make any change through a reviewed, reversible plan and define a rollback signal. Avoid raising timeouts reflexively, since that can keep requests waiting longer without fixing the dependency.
:::

:::warning Common pitfalls
- **Expecting Prometheus to show a span tree.** Use metrics to identify broad behavior and a tracing system to inspect request paths.
- **Treating a trace as a complete traffic census.** Check sampling and instrumentation before generalizing from selected traces.
- **Adding trace IDs as metric labels.** Keep metric dimensions bounded and correlate through trace-aware workflows instead.
- **Creating spans without useful boundaries.** Instrument meaningful operations and verify context propagation at service boundaries.
- **Summing overlapping child durations.** Inspect dependencies and the critical path rather than treating every duration as sequential.
- **Recording sensitive attributes.** Review captured fields, use templates instead of raw identifiers, and restrict access appropriately.
:::

:::exam-lens Exam focus
- Explain that a trace connects spans representing timed operations across services.
- Recognize that context propagation is needed to connect work across boundaries.
- Choose metrics for aggregate trends and traces for a request's path and timing.
- Describe how sampling and instrumentation affect trace visibility.
:::

## Summary

- A trace represents a related operation, and spans record timed units of its work.
- Parent-child structure and propagated context connect service activity.
- Prometheus stores metrics; request-level span analysis requires tracing instrumentation and tooling.
- Metrics, traces, and logs offer different levels of aggregation and detail.
- Sampling, span boundaries, privacy, and label cardinality affect operational usefulness.
