---
id: cnpa-l-009
exam: cnpa
objective_ids:
- cnpa-2.1
lang: en
title: Correlate traces, metrics, logs, and events during an outage
summary: Select and correlate telemetry signals to locate a slow request across platform services.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/concepts/signals/
  title: OpenTelemetry signals
  checked: '2026-12-13'
  expect:
  - collect, process, and export
  - traces
- url: https://opentelemetry.io/docs/concepts/signals/traces/
  title: OpenTelemetry traces
  checked: '2026-12-13'
  expect:
  - A span represents a unit of work
  - Context Propagation
- url: https://opentelemetry.io/docs/concepts/signals/metrics/
  title: OpenTelemetry metrics
  checked: '2026-12-13'
  expect:
  - statistical information in aggregate
  - current active requests
- url: https://opentelemetry.io/docs/concepts/signals/logs/
  title: OpenTelemetry logs
  checked: '2026-12-13'
  expect:
  - correlate logs with other signals
  - stable schema
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPA curriculum, unversioned
---

:::brief Scenario
A regional online retailer receives reports that checkout sometimes takes several seconds, while the platform dashboard shows normal CPU use. The on-call engineer needs to determine whether delay begins at the checkout service, a payment dependency, or a queue consumer. The platform team has OpenTelemetry instrumentation, but each signal answers a different part of the incident.
:::

## What you need to know

### Signals describe activity from different angles

OpenTelemetry describes signals as system outputs that reveal activity in applications and their operating environment. Traces, metrics, and logs are established signals; events are represented as a special kind of log in the current logs documentation. A platform engineer should know which question each signal answers before adding more dashboards. Collecting every available field without a diagnostic question can increase storage, cost, and noise while leaving the incident unresolved.

A metric is a measurement aggregated over time or another dimension. A request counter answers how many requests arrived. A duration histogram helps show a distribution, including slow tails that an average can hide. A gauge-like measurement can represent a value such as active requests or memory currently in use. Metrics are useful for alerting and trends because they summarize many observations into a compact series. They do not normally identify the exact request that contributed to a spike.

A trace represents a request path through one or more operations. Each span describes a unit of work with timing, context, attributes, and possible status or events. Parent-child relationships show how work is nested. Context propagation carries trace identity across service boundaries so that spans emitted by different processes can be assembled into one trace. Without propagation or compatible instrumentation, the dashboard may show separate fragments instead of a complete path.

A log record captures a discrete statement or occurrence. A useful structured record has stable field names and types, such as severity, service, timestamp, and trace identifier. Merely encoding arbitrary fields as JSON does not make the record consistently structured. Stable fields make filtering, parsing, and correlation reliable. A log can explain why a particular operation failed, while the associated trace can show where it occurred in the request path.

Events are occurrences with a time and context, often useful for recording an important state transition. OpenTelemetry's logs documentation treats events as a special type of log, so do not design a separate event pipeline unless the platform's chosen backend explicitly needs one. A deployment marker or payment authorization failure may be an event-like record. It can be correlated with a metric change or trace, but it does not replace either signal.

### Correlation depends on context and consistent attributes

A trace ID is the common key for connecting spans and, when instrumentation records it, relevant log records. Resource attributes describe the entity emitting telemetry, such as service name or deployment environment. Span attributes add operation-specific context. Teams should use a consistent naming convention for service and environment fields across deployments. Otherwise, a query for production checkout may split across several spellings.

Avoid putting unbounded or sensitive values into metric dimensions. A user ID, full URL, or raw exception text can create many unique time series or expose private data. Prefer bounded labels such as route template, response class, and region. Put request-specific details in access-controlled traces or logs only when the operational need and retention policy justify them. Instrumentation is part of the data handling design, not just application code.

Sampling can reduce trace volume, but it affects what evidence is available. If a team samples traces, it should understand whether the sampling decision is made before or after seeing the outcome. A head-based decision is made early and may retain or drop a request without knowing its final status. A tail-based decision can consider completed trace data but requires the pipeline to buffer enough information. Neither approach guarantees that every request is retained. Metrics can indicate a problem even when a particular trace was not sampled.

| Signal | Best first question | Useful evidence | Common limitation |
|---|---|---|---|
| Metrics | Is the issue broad, changing, or alert-worthy? | Rate, error ratio, duration distribution, resource use | Aggregation hides an individual request's path |
| Traces | Which operation or dependency added latency? | Span timing, parent-child path, trace context | Missing propagation or sampling can leave gaps |
| Logs | What did a component report at a specific time? | Structured message, severity, trace identifier | Inconsistent fields make queries brittle |
| Events | What notable change happened around the incident? | Deployment or state-change record | An event alone does not explain the full request |

## How it works in practice

The engineer starts with a service-level latency panel, grouped by service and route template. The panel shows that checkout latency increased after a deployment, while its request volume stayed similar. The next step is to inspect a slow trace, not to infer the cause from a CPU panel. The trace has a root checkout span, a child inventory call, and a payment authorization span. Most of the extra time is inside the payment span.

A representative trace view might show this structure:

```text
checkout POST /orders       2.8 s
  inventory GET /reserve    0.1 s
  payment POST /authorize   2.5 s
    connection wait         2.2 s
```

This view narrows the investigation. The engineer then checks structured logs associated with the trace identifier and the payment service. A log reports that the connection pool had no free connection. A separate metric for active connections is near its configured capacity. The three observations support a capacity or pool contention hypothesis. The engineer checks whether the deployment changed pool configuration and compares the affected region with a healthy region before proposing a rollback or configuration correction.

The platform team should make the observation path repeatable. First, verify that each service emits a stable service identity and environment attribute. Second, confirm that the HTTP instrumentation propagates trace context to downstream services. Third, ensure logs include trace and span identifiers when emitted within an active request. Fourth, chart request rate, error rate, and latency percentiles with bounded dimensions. Fifth, document which component owns each dashboard and alert. A common naming convention is more valuable than a large collection of nearly identical panels.

For example, the team can record an application log in a structured form such as the following. Field names are illustrative and should match the telemetry conventions already adopted by the organization.

```json
{
  "severity": "ERROR",
  "service.name": "payment-api",
  "deployment.environment": "production",
  "trace_id": "4bf92f3577b34da6a3ce929d0e0e4736",
  "message": "connection acquisition timed out"
}
```

The log gives an operator a searchable explanation, but it does not prove that the pool is the only cause. Check whether the payment dependency is reachable, whether a recent traffic shift changed concurrency, and whether retries are multiplying work. A retry may create additional spans and logs, so examine the entire trace and request rate rather than a single error line.

When a trace is absent, do not immediately conclude that no request occurred. Verify sampling policy, exporter health, collector receiver and exporter status, and context propagation. Compare with the metric for total requests and with the application's own access logs. Instrumentation failures can be localized if the platform monitors its telemetry pipeline as well as the workload. A collector that cannot export data creates an observability incident even when the application is healthy.

A useful incident record captures the time window, affected service and region, relevant dashboard links, one representative trace, correlated logs, and the change history. Avoid copying personal data or credentials into the ticket. Once the service is restored, add a metric or alert only if it represents a durable failure mode. If the problem was a missing trace propagation boundary, correct instrumentation and test it across the service call. Do not paper over missing evidence with a dashboard that reports a misleading aggregate.


### Worked case: one alert, two plausible causes

A checkout service reports a latency increase at 14:06. The dashboard shows application latency rising from its usual range, while the infrastructure dashboard shows no matching CPU or memory increase. A deployment completed at 13:58, and a database connection warning began at 14:04. The incident channel has three proposals: roll back immediately, scale the service, or inspect a request trace.

Each proposal fits part of the evidence. A recent deployment makes a regression plausible. Scaling might help if requests are queued on saturated workers, but the resource graphs do not support that explanation yet. The database warning could be a cause, a consequence of slower requests, or unrelated noise. The on-call engineer follows one affected request ID across the application log and trace. The span timeline shows most elapsed time in a database call; application processing spans remain short. The deployment diff changed a query filter, and the database log records a full scan for the affected request pattern. This connects the symptom to a specific change more strongly than timing alone.

The team rolls back the query change, watches the same latency and database signals, and confirms that the long span disappears. The error rate and request volume remain stable, which argues against a traffic spike as the primary cause. They preserve the trace and deployment revision in the incident record, then add a representative query case to the integration suite. A log line without a request identifier would have made this comparison much weaker. A dashboard aggregate identifies where to look, but a trace and correlated records help test competing explanations. The resolution is supported by a reversible action and a measured result, not simply by the fact that the rollback happened near the improvement.

:::predict Which evidence most strongly distinguishes a database regression from a capacity problem, and what action should follow?

The affected request trace places most elapsed time in the database span, and the changed filter corresponds to a recorded full scan. Roll back that change, compare the same signals, and retain the evidence; do not scale solely because latency rose.
:::

:::warning Common pitfalls
- **Using averages alone.** A small group of very slow requests can disappear in the mean. Inspect a distribution and representative traces.
- **Treating a trace as a complete record by default.** Sampling, missing SDKs, and broken context propagation can create gaps. Check pipeline health and service boundaries.
- **Putting request IDs in metric labels.** High-cardinality values can create many time series. Keep request-specific context in appropriately controlled traces or logs.
- **Assuming JSON is automatically structured.** Validate stable field names and types before building queries on them.
- **Using logs to estimate fleet-wide rates.** A counter or histogram is better for trends and alert thresholds; use logs for individual explanations.
- **Capturing too much sensitive context.** Define redaction, access, and retention controls before recording request attributes.
:::

:::exam-lens Exam focus
- Match a diagnostic question to metrics, traces, logs, or event records.
- Explain how spans and propagated context connect operations across services.
- Distinguish an aggregated measurement from an individual request record.
- Recognize why stable attributes and structured logs improve correlation.
- Identify sampling and cardinality as practical limits on observability data.
:::

## Summary

- Metrics show aggregate behavior and support trends and alerts.
- Traces connect timed operations into a request path when context propagates.
- Logs explain discrete component activity and correlate through consistent identifiers.
- Events are represented as a special kind of log in OpenTelemetry's model.
- Stable resource attributes make cross-service queries easier to maintain.
- Check instrumentation and collection health when expected telemetry is missing.
