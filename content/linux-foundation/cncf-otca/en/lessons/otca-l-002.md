---
id: otca-l-002
exam: cncf-otca
objective_ids:
- cncf-otca-1.1
lang: en
title: Correlate telemetry records during an incident
summary: Relate signal records through shared context while accounting for aggregation, sampling, and missing evidence.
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
A health scheduling platform receives reports that appointment confirmations sometimes arrive late. Its operations team already has a request-rate dashboard, but that chart cannot distinguish queue delays from notification-provider failures. A scheduled maintenance review asks the team to explain what each telemetry record says, how records relate, and where the evidence is incomplete.
:::

## What you need to know

### Data records have shared context

OpenTelemetry organizes telemetry into signals, each specialized for a kind of observation. The same application can emit traces, metrics, and logs. Context propagation lets components carry correlation information across process boundaries. A backend may then connect a log to a trace or show metric exemplars that point to traces, depending on the instrumentation and backend. Correlation is valuable because an operator can move between an aggregate symptom and a specific example.

A resource describes the entity producing telemetry, such as a service instance or host. Resource attributes can identify the service name, deployment environment, and version. They should describe the source, not a particular request. A span's attributes describe that operation, such as its route or peer service. Keeping these scopes clear allows a query to compare the same service across deployments without confusing a host identity with a request detail.

Instrumentation scope identifies the instrumentation library or component that produced telemetry. It helps distinguish data emitted by application code from data emitted by an instrumentation library. It is not the same as the resource: the service is the source being observed, while the instrumentation scope identifies the producer of a particular set of telemetry.

### Traces represent causal work

A trace is composed of spans that share trace context. A parent span can contain child spans for work performed by instrumented components. This structure provides a timeline and causal relationship, rather than only a list of independent durations. A span can record its operation name, timing, attributes, status, events, and links. A span status can convey whether the operation completed successfully or encountered an error according to instrumentation decisions.

Not all work must fit into a single parent-child tree. Links associate spans with other spans without asserting the same direct parent-child relationship. This matters for asynchronous processing, where a queued task may be caused by an earlier request but runs later or in a different worker. A trace should represent the relationships that actually exist. Artificially assigning a parent can make a diagram look tidy while communicating incorrect causality.

### Metrics make populations queryable

Metrics are measurements intended for aggregation. A counter suits a value that accumulates, such as completed jobs. A gauge suits a current value such as queue depth. A histogram suits a distribution such as delivery duration. The SDK and exporter shape how measurements are collected and delivered, while the backend calculates views such as rates or quantiles. Aggregation choices affect what questions can later be answered.

For an appointment platform, a queue-depth gauge can show a backlog growing from 12 to 900 tasks. A counter of provider failures can show whether errors increased. A duration histogram can show that the long tail worsened even if the average remained stable. A metric cannot normally tell the operator which exact appointment was delayed. Aggregate data is efficient for trends but discards per-event detail.

Metric attributes should use values with a controlled set of possibilities. `notification.channel=email` has a small expected set. `appointment.id=...` may have a new value for every record, creating a large number of series and disclosing sensitive data. Use a trace or a protected log record for a particular operation rather than turning a unique identifier into a metric dimension.

### Logs capture event details

A log record includes a timestamp and body and can include severity, attributes, and trace context. The body may be human-readable text or structured data. Structured fields such as `event.name=delivery.retry` and `retry.reason=provider_timeout` allow consistent queries. A free-text body can still help a human, but changing its phrasing can break brittle parsing. Use stable fields for machine analysis and concise messages for operators.

Logs can exist without tracing, and traces can exist without application logs. When the application emits trace identifiers in log records, the identifiers provide a join point. A log's timestamp alone is weaker evidence: clocks can differ, events can be delayed, and several requests can occur at once. Correlation identifiers and service identity make investigation more reliable.

### Profiles add a fourth view where supported

OpenTelemetry materials also discuss profiles, which describe program resource use such as CPU time or memory allocation. A profile can explain why an operation consumes CPU, while a trace shows its request path and a metric shows how broadly latency changed. Confirm support in the deployed components.

| Record or concept | Main question answered | Typical useful data | Scope |
|---|---|---|---|
| Resource | Which entity produced the telemetry? | Service, version, environment | Producer identity |
| Trace and spans | How did this operation proceed? | Parentage, timing, events | Individual work and relationships |
| Metric | How does a population behave? | Count, level, distribution | Aggregated measurements |
| Log record | What event or message was recorded? | Timestamp, severity, body | Individual event detail |
| Profile | Where is runtime resource use concentrated? | Samples of CPU or memory behavior | Program execution behavior |

## How it works in practice

The team defines a safe investigation path for delayed confirmations. It starts with a queue-depth gauge and a delivery-duration histogram grouped by service, channel, and deployment version. A chart shows that the queue grows after a new worker release. The metric gives the scope of the issue, but it does not identify a particular job.

The worker emits a trace for each delivery attempt, with spans for dequeue, provider request, and response handling. A long provider-request span suggests time waiting on the provider; a long gap before it suggests delay before the request began. Compare traces and verify expected spans, since instrumentation gaps can mislead.

For asynchronous work, the producer records the context when it places a task on the queue. The worker extracts that context when it processes the task. This can preserve trace continuity if the instrumentation and messaging integration support it. If a batch combines work from unrelated requests, a single parent is misleading. Links can express relationships to multiple originating contexts where supported. The team documents its chosen pattern so dashboards and operators interpret traces consistently.

Logs provide the error detail. A structured record might include `event.name=delivery.retry`, `retry.reason=provider_timeout`, and the trace identifier. It should not include appointment notes, recipient addresses, access tokens, or message bodies. The operator opens a trace using the identifier and confirms the slow span. They then compare the affected deployment and the provider health report. This workflow separates observed facts from an assumed cause.

A short data review checks resource attributes. `service.name` identifies the worker service; `service.version` differentiates the release; `deployment.environment.name` distinguishes production from staging. Request-level attributes stay on spans. The team keeps metric dimensions bounded and reviews logs for accidental personal data. If a field is needed only for a protected audit record, it should not be copied indiscriminately to every signal.

The conclusion is limited: the queue grew after release, sampled traces show delay before provider response, and logs record provider timeouts. This supports a hypothesis, not proof that the provider alone caused the incident. Verify worker capacity, queue behavior, provider status, and sampling before changing production.

### Evidence quality checklist

When reading telemetry, identify its producer, operation, and whether it is aggregate or individual. Check resource identity, version, correlation context, and whether sampling or missing spans limit the conclusion.

:::predict A timeout log and a long child span have nearly identical timestamps, but no trace identifier is present. Can you claim they describe the same request?
No. The timing makes the log a lead, not a correlation. Seek a shared trace or request identifier, or label the association as unconfirmed and compare a controlled request.
:::

### Worked case: correlate before attributing a timeout

A report says that invoice previews time out after a deployment. The API error counter rises slightly, but the overall request rate is stable. The team considers three explanations: the new application version is slow, the document service is unavailable, or retries are amplifying a short transient delay. The metric establishes that failures increased, yet its service-wide aggregation cannot separate preview requests from unrelated API calls.

The engineer narrows the query by operation and deployment. Preview failures cluster on the new version. Traces from failed requests share a root request span and show repeated child calls to the document service. However, elapsed time is split between child calls and a wait before the second attempt. A comparison trace from an older deployment shows one short call. The trace supports a retry-path difference, but it does not prove that the document service is the initiating cause. Correlated logs show the first call ended in a timeout and the next attempt began after a backoff. The log message has the same trace identifier, so it belongs to this request rather than a nearby concurrent request.

The team reproduces the comparison with a controlled preview request against both versions in staging. The new version enters retry handling after the first timeout; the old version returns a failure promptly. The document service timing is similar in both tests. The resolution is to pause expansion of the new version and inspect its retry configuration. The finding is bounded: the new path increases time spent handling a timeout. It does not claim that the downstream service caused the deployment regression.

For correlation, retain the resource identity, operation, deployment, trace context, and event timestamp. Check each field’s meaning before joining records. A shared service name does not mean two records came from the same instance, and close timestamps do not establish that a log belongs to a trace. If identifiers are absent, state that the records are only temporally associated. Compare both a failed case and a successful control so common background work is not mistaken for the differentiating behavior.

```oca-lab
{
  "id": "otca-branch-002",
  "type": "branch",
  "title": "Correlate the invoice timeout",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A deployment is followed by invoice preview timeouts. The metric shows a small increase, but the population is mixed. What is the best first check?",
      "choices": [
        {
          "label": "Filter the metric by preview operation and deployment, then compare affected and healthy traces.",
          "next": "second",
          "outcome": "The evidence is narrowed to the relevant operation and configuration boundary.",
          "verdict": "best",
          "explain": "This check tests the leading distinction without assigning an unsupported cause."
        },
        {
          "label": "Restart every service and treat any improvement as proof the document service failed.",
          "outcome": "The original evidence remains ambiguous and the investigation gains risk or noise.",
          "verdict": "avoid",
          "explain": "This action either changes several variables or mistakes a signal boundary for end-to-end proof."
        }
      ]
    },
    "second": {
      "prompt": "The filtered traces show repeated downstream calls and a timeout log with matching trace context. What is the best resolution check?",
      "choices": [
        {
          "label": "Declare the downstream service the root cause from the slow child span alone.",
          "outcome": "The conclusion is not supported by the available evidence.",
          "verdict": "avoid",
          "explain": "Duration location, mismatched operation outcomes, and span naming each have limits that this choice ignores."
        },
        {
          "label": "Compare both versions with a controlled staging request and inspect retry behavior before naming the cause.",
          "outcome": "The finding stays bounded to tested behavior and a verified telemetry path.",
          "verdict": "best",
          "explain": "A controlled comparison distinguishes competing explanations and validates what the signal can establish."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Putting request attributes on the resource.** Keep producer identity separate from operation-specific details.
- **Assuming every log automatically belongs to a trace.** Correlation requires trace context to be recorded or otherwise linked.
- **Forcing asynchronous work into a false parent-child tree.** Model real causality and use links when they fit the relationship.
- **Reading an aggregate metric as an individual event.** Use traces or safe logs to inspect a particular operation.
- **Treating profile support as universal.** Confirm the language SDK, collector, and backend capabilities in the actual deployment.
:::

:::exam-lens Exam focus
- Distinguish resource identity, instrumentation scope, and span attributes.
- Explain how trace context supports cross-signal investigation.
- Select counters, gauges, or histograms for the measurement question.
- Identify limits caused by aggregation, sampling, or missing instrumentation.
:::

## Summary

- OpenTelemetry signals specialize in different forms of observability and can share correlation context.
- Resources identify telemetry producers; instrumentation scope identifies the telemetry producer library.
- Traces organize timed work and its relationships, while metrics aggregate measurements.
- Logs record events and can be correlated with traces when context is included.
- Profiles can expose runtime resource use where the ecosystem supports them.
- Sound investigations check telemetry coverage and privacy before concluding what caused an incident.
