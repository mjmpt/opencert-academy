---
id: otca-l-009
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-2.1
lang: en
title: Reading the OpenTelemetry telemetry data model
summary: Distinguish a telemetry signal from the resource, instrumentation scope, and occurrence data that describe
  it.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/concepts/signals/
  title: Signals (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - The purpose of OpenTelemetry is to collect, process, and export signals
  - The purpose of OpenTelemetry is to collect, process, and export
- url: https://opentelemetry.io/docs/specs/otel/resource/data-model/
  title: Resource Data Model (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - identify the source of the telemetry
  - set of Attributes
- url: https://opentelemetry.io/docs/concepts/instrumentation-scope/
  title: Instrumentation scope (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - logical unit of software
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
A regional health services company has three copies of its appointment API running in separate clusters. Its dashboard groups errors by the library that emitted them, so operators cannot tell which service instance is unhealthy. The observability lead needs a reliable way to distinguish the emitting entity from the instrumentation and from each individual measurement or event.
:::

## What you need to know

### Signals are the kinds of data

OpenTelemetry organizes observability data into signals. Traces describe operations and their causal relationships. Metrics represent measurements aggregated over time, such as request counts or latency distributions. Logs record timestamped events or messages. These are different views of system behavior, not interchangeable labels. A trace can show the path of one failed request. A metric can show whether failures are increasing across a fleet. A log record can preserve details about a particular failure.

A signal has a data model that gives fields shared meaning. The model helps instrumentation, transports, collectors, and backends agree about what a field represents. It does not force every backend to store data in the same internal format. OTLP is a standard way to carry telemetry, while the logical data model describes the content independently of storage and transport choices.

### Resource, scope, and occurrence

A resource identifies the entity that produced telemetry. Depending on the deployment, that entity can be a service, process, container, host, or cloud resource. Resource attributes describe that source, such as its service name, deployment environment, or instance identifier. The same resource information can apply to many spans, metric points, or log records. It is not normally a description of one request alone.

Instrumentation scope describes the software unit that emitted a telemetry item. This is often an instrumentation library, package, module, or component. Scope answers “which instrumentation produced this?” Resource answers “which observed entity produced this?” They can differ. An auto-instrumentation library may create spans for an application process. The application process remains the resource; the library is the scope.

Occurrence-level attributes describe a particular observation. A span may include an HTTP method and route. A metric data point may include a bounded result category. A log record may have an event body and attributes identifying a failed dependency. These values can vary from one occurrence to another even when resource and scope stay constant. Putting a per-request identifier on a resource would misdescribe the source and create excessive resource variation.

### Signals and their basic units

A trace is assembled from spans. Each span represents one operation, with identifiers, timing, a name, attributes, events, links, status, and parent information as applicable. A metric consists of a named instrument and data points with values and attributes, collected according to an aggregation and temporality model. A log record has fields such as timestamps, severity, body, resource, scope, and attributes. Trace identifiers can also appear on log records so an operator can correlate an event with a trace.

| Model element | Answers | Example | Typical stability |
|---|---|---|---|
| Signal | What kind of observation is this? | trace, metric, or log | Signal type is fixed for the item |
| Resource | Which observed entity is the source? | service `appointments`, instance `pod-7` | Shared across many observations |
| Instrumentation scope | Which software instrumentation emitted it? | `otel-library` version `2.4` | Shared by output from that instrumentation |
| Occurrence data | What happened or was measured? | route `/slots`, duration, error message | Varies by operation or measurement |

### Names and attributes carry different roles

A telemetry name identifies a class of data. A span name should describe a repeatable operation, such as `GET /appointments/{id}`, rather than embedding a customer ID. The concrete customer identifier, if collection is justified and permitted, belongs in an attribute with appropriate privacy controls. Metric names identify measurements, while their attributes split those measurements into useful dimensions. Log bodies hold event content; structured attributes let systems filter or aggregate selected fields.

Semantic conventions provide shared names and meanings for common resources, operations, and attributes. Following conventions makes data easier to query across instrumentation libraries and services. A custom attribute can still be useful, but a custom spelling for a standard concept fragments searches and dashboards. Before inventing a field, check whether a convention already defines it and whether the value is suitable for the chosen signal.

## How it works in practice

The lead inventories one instance and identifies stable source details, instrumentation details, and request-specific observations. The resource uses service and instance attributes. The tracing instrumentation has its own scope identity. A span records the route template and response status for one request. A metric records a duration observation with a bounded route and status dimension. A log record records an event and, where available, trace correlation fields.

A simplified record inventory might look like this:

```text
Resource: service.name=appointments, service.instance.id=cluster-a/pod-7
Scope: name=company.otel.http, version=2.4.0
Span: name=GET /appointments/{id}, status=ERROR
Span attributes: http.request.method=GET, http.route=/appointments/{id}
Log: severity=ERROR, body="upstream timeout", trace_id=<trace identifier>
Metric: http.server.request.duration, unit=s, point attributes={http.route, status}
```

This is a conceptual view, not a complete OTLP serialization. The operator checks whether all pods share the same service name while retaining distinct instance identifiers. They then group spans and metrics by resource to compare replicas. Scope can identify whether one instrumentation release behaves differently. Request attributes remain attached to the relevant observation rather than being promoted to resource identity.

For a real incident, the sequence is practical. First, filter the error metric by service and deployment environment. Next, compare its resource dimensions to find whether one instance dominates. Open a representative trace and inspect its span attributes and status. Follow the trace identifier from a related log record when the logging pipeline preserves it. Finally, compare the scope version across affected and healthy telemetry. This uses each model layer for the question it can answer.

### Avoiding high-cardinality identity mistakes

Suppose every appointment request adds `customer.id` to a metric. The number of distinct time series can grow with the customer population, stressing storage and making broad service-level questions harder. A safer metric dimension is usually a bounded category, such as outcome or route template. If a sensitive identifier is needed for a narrowly controlled trace or audit record, apply data minimization, access controls, retention limits, and the organization’s privacy rules. OpenTelemetry data modeling does not itself authorize collecting personal data.

Keep resource values stable for the lifetime of the represented entity. A pod instance may get a new instance identifier when recreated, while the service name remains stable. Avoid placing rollout-specific or request-specific values on every resource unless they truly identify the source at the needed scope. Consistent resource conventions let a backend group observations without confusing source identity with workload activity.

:::predict A dashboard groups all appointment API telemetry under one service instance, but the emitting package names differ. Which field should distinguish the producing entity, and which should identify the emitting instrumentation?
Use resource attributes for the producing service or instance and instrumentation scope for the library or package. The two describe different roles, even when one library emits telemetry for many resources.
:::

:::warning Common pitfalls
- **Treating a scope as the service identity.** Scope identifies instrumentation. Use resource attributes to identify the observed service or process.
- **Putting request values on a resource.** A resource describes a source across many observations. Keep operation-specific values with the span, point, or log event.
- **Treating logs, metrics, and traces as duplicate copies.** They answer different operational questions and may complement one another.
- **Using unbounded identifiers as metric dimensions.** Prefer bounded categories for aggregation, and apply privacy review to identifiers in any signal.
- **Assuming the model dictates backend storage.** The model standardizes meaning; exporters and backends can represent it differently.
:::

:::exam-lens Exam focus
- Classify telemetry as trace, metric, or log data based on the question being answered.
- Distinguish source identity in a resource from emitting instrumentation scope.
- Identify whether a value describes the source or one telemetry occurrence.
- Explain why consistent semantic attribute names improve cross-service analysis.
:::

## Summary

- OpenTelemetry signals are traces, metrics, and logs, each with a distinct purpose.
- A resource describes the entity that is the telemetry source.
- Instrumentation scope describes the software unit that emitted telemetry.
- Occurrence data describes one operation, measurement, or event.
- Keep stable identity separate from request values and choose attributes with cardinality and privacy in mind.
