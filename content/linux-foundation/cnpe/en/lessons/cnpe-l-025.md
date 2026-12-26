---
id: cnpe-l-025
exam: cnpe
objective_ids:
- cnpe-4.1
lang: en
title: Build a useful signal set for a Kubernetes service
summary: Combine metrics, logs, and traces to locate a failing service boundary.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/cluster-administration/observability/
  title: Observability
  checked: '2026-12-13'
  expect:
  - Observability
- url: https://prometheus.io/docs/introduction/overview/
  title: Overview (Prometheus)
  checked: '2026-12-13'
  expect:
  - time series data
- url: https://opentelemetry.io/docs/concepts/signals/traces/
  title: Traces (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - traces give us the big picture
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

:::brief Scenario
A regional ticketing company reports that checkout requests sometimes take six seconds, while the deployment dashboard remains green. The platform team has request counters and container logs, but neither shows which dependency is slow. You will build a small, linked signal set that lets the on-call engineer distinguish application delay from a downstream call or a Kubernetes resource problem.
:::

## What you need to know

### Signals answer different questions

Metrics are numeric measurements recorded over time. Prometheus stores samples as time series with timestamps and optional key-value labels. A request counter can show that failures increased, while a latency histogram can show that the slow tail grew even when the average stayed acceptable. Metrics are efficient for detecting a pattern across many requests. They generally do not explain the exact steps of one request.

Logs are event records. An application can write a structured event when it rejects a payment, times out to a dependency, or fails a readiness check. Include stable fields such as service, namespace, severity, and a request or trace identifier. Keep high-cardinality values such as user IDs out of metric labels. They can create an excessive number of time series and should usually remain in logs or traces with suitable access controls.

A trace represents a request path as spans. A span records an operation, its timing, and relationships to other spans. When context is propagated between services, a trace can show checkout waiting on inventory before calling payment. A trace is not a fleet-wide rate chart. Use metrics to find a broad change, then use an exemplar, trace identifier, or time window to investigate representative requests.

### Kubernetes adds its own evidence

A Pod can be Running while its application returns errors. Container restarts, readiness failures, resource throttling, and service endpoint changes are separate clues. Kubernetes exposes object status and events, while application instrumentation exposes behavior inside the process. Neither replaces the other. The operator should correlate namespace, workload, container, version, and time without assuming that a green rollout proves user-visible health.

Start with a user-facing symptom and a time range. Check whether request rate changed, whether error ratio rose, and whether latency worsened. Then compare the affected workload with a healthy peer. Inspect recent rollout activity and Pod conditions. If a single operation is slow, use its trace to identify the span consuming time, then inspect the matching structured log events. This sequence narrows the search while avoiding a premature restart that destroys useful evidence.

### Make signals joinable without making them noisy

Choose a small set of common resource attributes: service name, namespace, cluster, and deployment version. Apply consistent names across telemetry pipelines. A trace ID in a log event provides a direct pivot from a trace to relevant log records. Avoid copying every request attribute into metric labels. Label values should be bounded and operationally useful, such as route template rather than a raw URL containing an order number.

The platform team also needs a collection path. Prometheus commonly scrapes targets and labels samples with target metadata. OpenTelemetry SDKs create telemetry, and collectors can receive, process, and export it. Logs may be collected by an agent and sent to a log store. Each hop can fail, so monitor the telemetry pipeline itself: target availability, dropped records, exporter errors, and ingestion delay. Missing data should be visible rather than silently interpreted as zero failures.

### Compare signal choices

| Signal | Best first question | Useful correlation | Common limitation |
|---|---|---|---|
| Metric | Is this symptom widespread or changing? | service, cluster, version, time | High-cardinality labels inflate series |
| Log | What event or error did this process report? | trace ID, request ID, workload | Volume and inconsistent fields impair search |
| Trace | Which operation consumed this request's time? | trace ID, service, span timing | Sampling can omit individual requests |
| Kubernetes status and events | What changed in workload or scheduling state? | namespace, Pod, rollout time | Does not reveal all application internals |

## How it works in practice

Assume checkout exports `http_server_requests_total` with bounded labels `service`, `route`, `status`, and `cluster`, plus a request duration histogram. First compare the rate of 5xx responses with total requests over the incident window. A rate is more useful than a raw counter because counters increase for the lifetime of a process and may reset when a Pod restarts. Then compare latency quantiles for the same route and cluster. Do not average per-Pod quantiles as if that produced a fleet quantile; aggregate histogram buckets before calculating a quantile.

A simplified PromQL query for the server error ratio is:

```promql
sum by (service, route) (rate(http_server_requests_total{status=~"5.."}[5m]))
/
sum by (service, route) (rate(http_server_requests_total[5m]))
```

Check that the denominator is nonzero and that label filters match the actual instrumentation. If the ratio rises only for checkout in one cluster, compare its deployment version and Pod health. Use `kubectl get pods -n shop -o wide` to identify affected replicas, then inspect a specific Pod with `kubectl describe pod`. This exposes conditions and recent events; it does not prove that the application handled a request correctly.

For one slow request, open its trace and follow the parent-child span relationships. Suppose the checkout handler occupies 5.8 seconds and the inventory client span occupies 5.2 seconds. That points toward the inventory call, but check whether the span includes retries or queueing before changing a timeout. Search structured logs for the same trace ID and time range. A log message with a timeout can confirm the observed symptom. Compare with a successful trace from the same version to see whether the path or duration differs.

A practical incident note should preserve query time range, affected service and version, trace ID if permitted, relevant Pod events, and the action taken. Redact credentials and personal information. After remediation, verify the error ratio and latency return toward their baseline. Also verify telemetry freshness, since a quiet dashboard caused by a broken collector is not recovery.

### Worked diagnostic: follow one slow trace without losing the fleet view

The checkout error ratio is stable, but the latency histogram shows a longer tail in one cluster. A representative trace places most of the delay in the inventory client span, while a structured log with the same trace ID reports a retry. This supports investigating the inventory dependency and its retry behavior; it does not prove that every slow request followed the same path. Compare another trace from the same service version, inspect the matching time window and workload state, and check telemetry freshness before changing a timeout. Keep request identifiers in logs or traces rather than adding them as metric labels. This preserves a fleet-level metric view while allowing an authorized operator to examine specific requests.

:::predict The checkout histogram's tail grows only in one cluster. A representative trace spends most of its time in the inventory client span, and a matching log records a retry. What does this support, and what should be checked before changing a timeout?
It supports investigating the inventory call and its retry path, but it does not establish a cause for every request. Compare traces from the same version, inspect the matching logs and workload state, and verify telemetry freshness before proposing a timeout change.
:::

:::warning Common pitfalls
- **Treating a Running Pod as healthy.** Check readiness, application metrics, and user-facing results.
- **Using raw counters for an incident rate.** Apply a rate over a stated window and account for resets.
- **Adding request IDs as metric labels.** Keep unbounded identifiers in logs or traces instead.
- **Searching logs without a time boundary.** Narrow by incident window, workload, and stable fields.
- **Assuming the trace contains every request.** Sampling may omit data, so use aggregate metrics too.
:::

:::exam-lens Exam focus
- Select metrics, logs, traces, and Kubernetes state for the question each can answer.
- Correlate signals using service identity, time, workload, and trace context.
- Recognize cardinality and sampling as limits on visibility.
- Investigate the failing dependency before applying a disruptive remediation.
:::

## Summary

- Metrics identify broad trends and alertable conditions.
- Logs preserve discrete events and useful context.
- Traces explain timing across operations in one request path.
- Kubernetes status complements application telemetry.
- Correlation fields help join signals, while high-cardinality metric labels should be avoided.
- Check the telemetry pipeline before interpreting missing observations as service health.
