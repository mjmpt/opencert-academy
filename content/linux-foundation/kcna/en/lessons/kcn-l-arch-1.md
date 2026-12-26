---
id: kcn-l-arch-1
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-arch-1
lang: en
title: Observability signals and telemetry pipelines
summary: Choose metrics, logs, and traces to diagnose cloud native service behavior
  and understand the role of Kubernetes resource metrics.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/cluster-administration/observability/
  title: Kubernetes Observability
  expect:
  - metrics, logs, and traces
  - observability
  - instrumentation
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/resource-metrics-pipeline/
  title: Resource metrics pipeline
  expect:
  - Metrics Server
  - resource metrics
  - kubectl top
  checked: '2026-12-12'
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
A regional food distributor sees intermittent delays in its order API. The service remains reachable, but operators cannot tell whether requests wait on the application, the database, or a busy node. The platform team needs a monitoring plan that can identify the failing layer and preserve enough context for the next incident.
:::

## What you need to know

### Observability is a way to ask new questions

Observability describes how well a system's internal state can be inferred from its outputs. In cloud native operations, the common signals are metrics, logs, and traces. Each answers a different first question. Metrics show whether a condition is changing and how widely it affects the service. Logs record events and details at a point in time. Traces follow a request across components and show where time was spent. None replaces the others.

Monitoring is the practice of watching selected conditions and alerting when they cross an operational boundary. A dashboard can make a system visible without making it observable. If the team has only a graph of CPU use, it may know that a node is busy but not which requests slowed down or which dependency caused the queue. Useful instrumentation connects service behavior to the relevant workload, namespace, version, and dependency while keeping labels controlled.

### Metrics describe measurements over time

A metric is a measurement associated with a name and a set of attributes. A time series is the sequence of values for a particular metric and attribute set. Counters increase as events occur, such as completed requests. Gauges can rise or fall, such as the number of in-flight requests. Histograms record observations in buckets so an operator can reason about distributions such as request latency. The metric type and aggregation determine which questions can be answered safely.

Rates and proportions are usually more useful than raw totals for comparing periods with different traffic. If a counter records successful and failed requests, a failure ratio can reveal a deteriorating service even when request volume falls. Latency should be considered as a distribution. An average can hide a slow tail that affects a smaller group of customers. Choose thresholds from service behavior and objectives rather than copying an arbitrary number into every alert.

Labels make metrics filterable, but every distinct label combination creates another time series. A label with a stable, bounded set of values such as response class is usually manageable. A label containing a user ID, request ID, or arbitrary URL can create an unbounded set. This cardinality growth consumes storage and query resources. Put event-specific identifiers in logs or traces instead of metric labels. Keep labels useful for grouping by service, namespace, cluster, and release where those dimensions support a real operational decision.

### Logs preserve event detail

A log record describes something that happened. Structured logs use named fields, often in JSON, so a system can filter by severity, timestamp, component, and correlation identifier. A plain sentence can still be useful, but inconsistent wording makes automated grouping harder. Include enough context to identify the component and outcome. Do not write passwords, access tokens, or unnecessary personal data into logs.

Kubernetes exposes container output through the runtime and kubelet, and `kubectl logs` is useful for short investigations. That view is not a full retention strategy. Pods can be replaced, nodes can be lost, and local files have finite retention. A production platform commonly forwards logs to a central backend with access control and an explicit retention policy. The backend can then search across replicas and correlate events that no longer exist on a node.

### Traces connect work across boundaries

A distributed trace represents a request as related spans. A span records an operation, its timing, and relationships to other work. When an API calls a pricing service and then a database, the trace can show whether time accumulated in the API, network call, or database operation. Trace context must be propagated across supported boundaries for spans to belong to one request. A missing propagation step can split one user transaction into unrelated traces.

Tracing can be sampled because recording every span may be expensive at high volume. Sampling policy affects what the team can see, especially rare failures. Tail-based sampling can retain traces based on their completed properties when supported by the telemetry pipeline, while head-based decisions are made near the start. The implementation and costs vary by backend. For diagnosis, know whether errors and unusually slow requests are retained, and never assume a sampled trace proves that no other failures occurred.

### Instrumentation and collection have different jobs

Instrumentation creates telemetry in an application or platform component. Collection receives, transforms, batches, and exports it. Storage and query systems retain the data and make it available for investigation. These stages can fail independently. An application may emit metrics while an exporter is misconfigured. A collector may receive data but fail to deliver it to the backend. A dashboard can be empty because of a query error even though ingestion works.

Kubernetes resource metrics serve a narrower purpose than full observability. The resource metrics pipeline provides CPU and memory measurements for components such as `kubectl top` and autoscaling decisions. Metrics Server collects resource usage from kubelets and exposes it through the aggregated API. It is not a historical monitoring database and does not provide application request latency, logs, or traces. A cluster can therefore have working `kubectl top` output and still lack the telemetry needed to investigate an API slowdown.

Prometheus is a monitoring system built around time-series metrics. It can scrape instrumented endpoints, store samples, evaluate rules, and query data with PromQL. The scrape model means the monitored endpoint must be reachable and expose a compatible metrics format. Discovery and relabeling determine which targets and labels are retained. Prometheus is one common component in a broader architecture, not a built-in property of Kubernetes. Kubernetes does not automatically provide a complete metrics, logs, and traces stack merely because workloads run in the cluster.

### Alert on symptoms and preserve diagnostic context

An alert should identify a condition that needs a human or automated response. Page on user-visible symptoms such as sustained error rate or latency that threatens a service objective. Use resource saturation and component health as supporting signals. A noisy alert that fires during harmless variation trains operators to ignore it. Add a useful summary, affected service, environment, and link to a dashboard or runbook. Avoid embedding a conclusion that the evidence has not established.

Monitoring should cover the monitoring path itself. Check whether targets are being scraped, whether collection queues are growing, whether exports fail, and whether storage is near capacity. A silent telemetry gap can look like a healthy system if dashboards interpret missing data as zero. Distinguish zero from no sample. Establish freshness indicators and test alert delivery. During an incident, note the time range and deployment version so that metrics, logs, and traces can be compared consistently.

| Signal | Best first use | Typical limitation |
| --- | --- | --- |
| Metrics | Detect trends, rates, saturation, and broad impact | High-cardinality labels can overwhelm storage; aggregates lose event detail |
| Logs | Explain individual events and error context | Volume and retention require controls; isolated lines lack request-wide timing |
| Traces | Locate latency and errors across a request path | Sampling and missing context can hide or fragment transactions |
| Resource metrics | Inspect CPU and memory use for Kubernetes resources | Not a substitute for historical application telemetry |

## How it works in practice

The distributor instruments its API with request count, request duration, and in-flight request measurements. It uses bounded labels for service, namespace, release, and response class. It does not label each observation with an order number. Structured error logs include the service version and trace identifier, while a tracing library creates spans for the API, pricing call, and database query.

The platform team first checks whether the expected resource metrics path is present. `kubectl top` provides a current resource view when Metrics Server is installed and functioning. The output helps test a CPU or memory saturation hypothesis; it does not explain request latency by itself.

```sh
kubectl top nodes
kubectl top pods -n orders
kubectl get apiservices | grep metrics
```

The team then checks the Prometheus target and query path. The endpoint must be discoverable and reachable from the collector. A conceptual PromQL query can calculate the fraction of API requests that returned server errors over a recent window. The actual metric name depends on the application's instrumentation.

```promql
sum(rate(http_requests_total{service="orders-api",status=~"5.."}[5m]))
/
sum(rate(http_requests_total{service="orders-api"}[5m]))
```

A rise in that ratio narrows the time window. Operators compare it with request duration percentiles and deployment markers. They search centralized logs for the affected release and correlate a representative trace. If the trace shows most time in the database span, the team checks database connection saturation and query behavior. If API spans dominate, they inspect application queues and CPU throttling. The signal combination guides the next test; no single graph proves the root cause.

During the review, the team finds order IDs were added as metric labels. That change created many unique series and increased storage pressure. They remove the identifier label, retain it in controlled logs, and use trace context for request-level correlation. They also add a telemetry freshness alert so a broken scrape cannot be mistaken for zero errors. These changes improve the ability to diagnose the next incident without collecting unlimited detail.

A practical review asks three questions. Can the team detect a user-visible symptom? Can it move from that symptom to a specific request or event? Can it identify where time or failures accumulated across the service boundary? If a signal does not support one of those decisions, the team should justify its cost and retention before adding it.

:::warning Common pitfalls
- Treating `kubectl top` as historical monitoring. It provides resource usage for current investigation and autoscaling paths, not a retained application history. Use a monitoring backend for trends.
- Using a single average latency. Averages conceal a slow tail. Inspect a distribution and select percentiles that correspond to customer impact.
- Adding unique identifiers as metric labels. This multiplies time series. Keep high-cardinality values in logs or traces with suitable access controls.
- Assuming Kubernetes installs a complete observability stack. Kubernetes exposes APIs and telemetry integration points, but collection, storage, dashboards, and alerting require configured components.
- Treating missing samples as healthy zero values. Check target health and data freshness so collection failures are visible.
- Expecting traces to be complete without context propagation. Verify instrumentation across service boundaries and understand the sampling policy.
:::

:::exam-lens Exam focus
- Distinguish the roles of metrics, logs, and traces in diagnosing cloud native systems.
- Recognize that resource metrics such as CPU and memory do not provide full application observability.
- Explain how instrumentation, collection, storage, and query components fit together.
- Identify metric cardinality as an operational concern when labels contain unbounded values.
- Match a user-visible alert to supporting telemetry that can narrow the affected component.
:::

:::predict At 09:14, the checkout API returns HTTP 503 for 18% of requests, request latency rises from 180 ms to 2.4 s, the affected trace shows a 1.8 s database span, and `kubectl top pods` reports ordinary CPU use; which signal should the on-call engineer inspect next to distinguish database saturation from a slow dependency?

Inspect database connection-pool and query-duration metrics alongside the trace span, then correlate them with database logs for the same interval. Ordinary pod CPU does not rule out a saturated connection pool or slow downstream service.
:::

## Summary

- Metrics show measured behavior over time, logs describe events, and traces connect work across components.
- Instrumentation, collection, storage, and querying are separate parts of a telemetry pipeline.
- Kubernetes resource metrics support current CPU and memory use cases but do not replace historical application monitoring.
- Prometheus scrapes time-series endpoints and provides PromQL queries, but it is an optional system in the cluster architecture.
- Bound metric labels, protect sensitive log data, and account for trace sampling.
- Make telemetry freshness and alert delivery observable so missing data is not mistaken for a healthy service.
