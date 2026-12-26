---
id: gcd-l-032
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-4.2
lang: en
title: Correlate distributed traces and protect diagnostic evidence
summary: Correlate distributed traces and protect diagnostic evidence.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/logging/docs/routing/overview
  title: Route log entries (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Cloud Logging uses log sinks to route log entries
  - Each log sink contains one inclusion filter
- url: https://docs.cloud.google.com/logging/docs/buckets
  title: Configure log buckets (Google Cloud)
  checked: '2026-12-13'
  expect:
  - between 1 day and 3650 days
  - You can’t change the retention period of the _Required log bucket
- url: https://docs.cloud.google.com/logging/docs/log-analytics
  title: Analyze logs using Logs Explorer and Observability Analytics (Google Cloud)
  checked: '2026-12-13'
  expect:
  - use the Logs Explorer
  - Observability Analytics
- url: https://docs.cloud.google.com/trace/docs/trace-sampling
  title: Trace sampling (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Cloud Trace doesn’t support tail-based sampling
  - sampling decisions must be made in the components that send data to Cloud Trace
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
A retail platform sees intermittent checkout delays spanning its frontend, inventory API, and payment service. Each service has separate logs, and the operations team cannot tell whether the delay begins in one dependency or accumulates across the request. The team needs trace correlation and a retention design that limits exposure of sensitive diagnostic data.
:::

## What you need to know

### A trace describes one request across services
Distributed tracing records the path of a request as it moves through components. A trace contains spans. A span represents timed work, such as an inbound request, a database operation, or an outbound call. Parent and child relationships show how work is nested. When services propagate trace context, spans from separate components can be associated with the same trace. This lets an operator compare total latency with time spent in individual operations.

Cloud Trace collects latency data and displays it in near real time. Trace data complements logs and metrics. Metrics show whether a broad signal changes over time. Logs explain particular events and include structured context. Traces show timing and relationships for sampled requests. A metric alert can identify a latency increase; a trace can show that a downstream inventory call consumes most of one request’s time; a correlated log can provide the associated error details.

Trace completeness depends on instrumentation and context propagation. If one service does not propagate identifiers or emit spans, the trace may have a gap. A trace may also be incomplete because of sampling. Do not infer that a service was never called merely because a span is missing. Compare traces with service metrics and logs. Confirm that instrumentation captures the boundaries relevant to the question, such as inbound requests, outbound dependencies, and queue waits.

### Sampling and completeness
Sampling determines which requests and spans are sent to Cloud Trace. With head-based sampling, a component decides when it receives the span. Probabilistic sampling selects only a portion of eligible data. This can reduce ingestion, but it means an individual failure may not appear in the sampled set. Components should propagate the sampling decision so that services have a consistent chance to contribute to the same trace. A trace with only some spans can still be useful, but it must be interpreted as partial evidence.

Cloud Trace does not support tail-based sampling. Tail sampling delays a decision until a complete trace is available, which can retain all spans temporarily and requires related spans to reach the same collector. If a workload needs tail-based policies, an intermediary such as an OpenTelemetry Collector can receive and evaluate traces before relaying selected spans. That design adds operational requirements: collector capacity, routing by trace identifier, and temporary storage. It is not a Cloud Trace setting that can be turned on in the console.

A higher sample rate can improve the chance of observing rare behavior while increasing data volume. Always sampling may exceed quotas or storage cost limits. A low rate may miss rare failures. Set the sampling approach based on traffic, diagnostic needs, and limits documented for the services involved. Google Cloud services can make their own sampling decisions, and not every service samples in the same way. Treat each component’s documentation as authoritative for its behavior.

### Protect the evidence
Logs and traces can contain request attributes, resource identifiers, and accidental personal data. Instrumentation should avoid recording credentials, payment data, authorization headers, or unnecessary user identifiers. Use stable, non-sensitive correlation fields. Restrict access through IAM to teams with an operational need. For logs, choose buckets, routing, and retention based on policy. For trace data, review what the application exports and how long the service retains it under current product behavior. A data protection plan should include both telemetry content and who can query it.

Trace sampling is not a privacy control by itself. A sampled request can still contain sensitive attributes. Redact or omit the data before export, and do not rely on low probability to protect it. Similarly, routing logs to a central project does not automatically make access safe. Grant the destination project and query users only the permissions they need. Check the source service’s logging configuration and test a representative event to verify that sensitive fields are absent.

### Correlation strategy
Correlation is most reliable when services use shared trace context and structured logs include a trace identifier. A log entry can then be opened alongside its trace, and a trace span can be matched to the event that explains its status. Use consistent service names and deployment metadata across telemetry. Keep metric labels low-cardinality while allowing logs and spans to carry more specific context under appropriate access controls.

Use a trace to answer a bounded question. For example, compare the frontend span duration with its child service calls. If the inventory call is slow, inspect spans from the inventory service and then its correlated logs. If a trace is absent, check sampling and propagation before assuming no request occurred. A single trace is a sample, not a percentile summary. Use metrics to establish whether a pattern exists, then traces to understand selected examples.

### Comparison

| Telemetry | Strength | Limitation |
|---|---|---|
| Metric | Trend, threshold, and aggregation across many events | Limited per-request detail |
| Structured log | Event context and error explanation | Does not inherently show end-to-end timing relationships |
| Distributed trace | Request path and span timing across services | Sampling and missing instrumentation can leave gaps |
| Synthetic monitor | Repeatable external workflow check | Represents the configured test path and schedule |

## How it works in practice

The retail team instruments the frontend and both APIs with OpenTelemetry, propagates trace context on outbound calls, and includes the trace identifier in structured logs. It removes authorization headers and payment fields before export. Service name, region, and release are recorded as bounded dimensions. The team verifies a controlled checkout in staging and confirms that the trace contains an inbound span, inventory child span, and payment child span. It also confirms that logs from each service show the same trace identifier without customer secrets.

During an incident, the on-call engineer first checks a latency dashboard to confirm that the issue affects a meaningful portion of requests. The engineer opens representative traces from the affected interval and compares span durations. A long inventory child span directs investigation to that dependency. The engineer follows the trace identifier into the inventory logs and correlates the event with a recent deployment. If the trace lacks the payment span, the engineer checks propagation, sampling decisions, and the payment service’s instrumentation before declaring the payment service uninvolved.

The team chooses head-based probabilistic sampling for ordinary traffic and monitors ingestion and trace completeness. If a requirement calls for retaining traces based on errors after the full request is known, the team evaluates a collector-based tail-sampling architecture. It measures collector memory and throughput, routes spans with the same trace identifier consistently, and defines what happens if the collector is unavailable. It does not configure Cloud Trace as though native tail sampling were supported.

A privacy review checks span attributes and log payloads using synthetic data. The team grants trace and log access through role assignments to the incident response group. It separately configures log bucket routing and retention for audit evidence. A review records the telemetry owner, data classification, sampling policy, and access path. A scheduled test confirms that a sample request can be traced and that its logs remain queryable for the period required by policy.

```oca-lab
{
  "id": "gcd-032-trace-boundary",
  "title": "checkout trace handoff",
  "type": "branch",
  "start": "node-1",
  "nodes": {
    "node-1": {
      "prompt": "At the checkout boundary, frontend logs carry trace ID tr-7f2, payment logs carry request key pay-91, and the timeout is 2.4 seconds. Choose a safe correlation step.",
      "choices": [
        {
          "label": "Change the global trace sampling rate until a payment span appears.",
          "verdict": "avoid",
          "outcome": "More traces are sampled without repairing the broken link.",
          "explain": "Changing sampling cannot restore a missing trace context and can increase volume without resolving the boundary fault."
        },
        {
          "label": "Inspect timestamped boundary logs and verify trace-context propagation for tr-7f2 before assigning ownership.",
          "verdict": "best",
          "outcome": "The logs show whether the payment request kept its trace context.",
          "explain": "The boundary evidence tests propagation and correlation directly. Increasing sampling does not repair missing context and changes telemetry volume.",
          "next": "node-2"
        }
      ]
    },
    "node-2": {
      "prompt": "The boundary records show payment received pay-91 at the matching time but no trace context. What should the team do next?",
      "choices": [
        {
          "label": "Raise payment instance count because the customer saw a timeout.",
          "verdict": "avoid",
          "outcome": "Extra instances leave the missing context unresolved.",
          "explain": "The timeout alone gives no evidence that the payment service lacks capacity."
        },
        {
          "label": "Fix propagation in the checkout-to-payment client, then validate a known request across both services.",
          "verdict": "best",
          "outcome": "A new test request can be followed across both services.",
          "explain": "The correlated boundary identifies missing context; validate the instrumentation path before making a capacity change unsupported by the trace."
        }
      ]
    }
  }
}
```

:::predict A checkout trace ends at the payment service while the customer request timed out; the trace ID appears on the frontend log, but the payment log uses a different request field. What is the next diagnostic step?
Use the shared trace context and timestamps to verify propagation at the service boundary, then correlate the payment log with the trace ID before concluding that the payment service is the source.
:::

:::warning Common pitfalls
- **Treating an incomplete trace as proof that a dependency was not called.** Check sampling, propagation, and instrumentation coverage.
- **Assuming Cloud Trace offers tail sampling.** Use a collector architecture if delayed decisions are required.
- **Using a single trace to estimate a fleet-wide percentile.** Use metrics for aggregate distributions and traces for examples.
- **Treating sampling as redaction.** Remove sensitive attributes before telemetry leaves the service.
- **Assuming central routing grants safe access.** Apply least-privilege IAM at destinations and query interfaces.
:::

:::exam-lens Exam focus
- Explain how spans and propagated context connect work across services.
- Distinguish head-based sampling from tail-based sampling and identify Cloud Trace’s limitation.
- Use metrics, logs, traces, and synthetic checks together to investigate latency.
- Protect diagnostic data through instrumentation choices, routing, retention, and IAM.
:::

## Summary

- A distributed trace links timed spans for a request across instrumented services.
- Sampling and propagation affect whether traces are complete and representative.
- Cloud Trace requires sending components to make sampling decisions; it does not support tail-based sampling natively.
- Metrics identify trends, logs add event context, and traces explain selected request paths.
- Remove sensitive data before export and secure telemetry access independently of sampling.
