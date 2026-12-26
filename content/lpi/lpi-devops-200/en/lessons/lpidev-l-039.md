---
id: lpidev-l-039
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-704.4
lang: en
title: Read traces as causal records of service work
summary: Model a request as related spans and use span context, attributes, events, status, and links to locate
  latency across services.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/concepts/signals/traces/
  title: Traces (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - A span represents a unit of work or operation.
  - Spans are the building blocks of Traces.
- url: https://opentelemetry.io/docs/concepts/context-propagation/
  title: Context propagation (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Learn about the concept that enables Distributed Tracing
  - The default propagator uses the headers specified by the W3C TraceContext specification.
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
A regional online shop receives reports that checkout sometimes takes four seconds, although its web server access log shows a fast response. The request travels through a checkout API, an inventory service, and a payment adapter. The operations team needs a shared record that shows where each request spent time and which downstream operation failed.
:::

## What you need to know

### A trace is a request's causal path

Distributed tracing records work as spans and relates those spans into a trace. A trace is useful when one logical request crosses process or network boundaries. It does not replace metrics, which summarize measurements, or logs, which record events and detail. A trace lets an operator move from a slow request to the timed operations that contributed to it.

A span represents one bounded operation with a start and end. A server span might represent handling `POST /checkout`; child spans could represent reading inventory and authorizing payment. A trace identifier groups the request's spans. Each span has its own span identifier, and a child records its parent span identifier. The root span has no parent. This tree makes nested work visible, while timestamps show the duration and overlap of operations.

Do not treat every function call as a span. Instrument operations that help explain system behavior, such as a database call, a message publish, or a request to another service. Excessively fine-grained spans add volume and can obscure the useful boundaries. A stable, low-cardinality name such as `inventory.reserve` is easier to compare than a name containing a unique order number.

### Span fields answer different questions

The span context carries the trace ID, span ID, trace flags, and trace state. Context provides identity and correlation. It is not the complete span payload. Names, timestamps, status, attributes, events, links, resource information, and instrumentation scope describe the operation but are not all serialized as propagation context.

Attributes are key-value metadata about an operation. A checkout span might have an HTTP method, route template, deployment environment, or retry count. Semantic conventions provide shared names for common attributes, which helps tools interpret data consistently. Prefer bounded values. A customer email, raw SQL statement, or unique URL can expose private data or create an enormous number of distinct values. Use a route template instead of a path containing an order ID.

An event marks a meaningful instant within a span, such as a retry being scheduled. An attribute describes the operation or its current properties. Choose an event when the timestamp matters. Set span status to communicate the outcome where appropriate. A successful response does not automatically mean every internal operation was successful, so inspect child spans and error detail as well.

Links express causal relationships that do not fit a simple parent-child tree. For example, a consumer span may process a message long after the producer span ended. A link can connect the work without pretending the consumer is a synchronous child of the producer. A link does not merge trace IDs. Keep this distinction in mind when inspecting asynchronous workflows.

### Correlation requires propagation

Each service can produce locally valid spans that still fail to form one request trace if context is not carried across calls. OpenTelemetry instrumentation typically injects context into an outbound request and extracts it at the receiver. The default propagator uses W3C Trace Context headers. The `traceparent` value conveys version, trace ID, parent span ID, and trace flags. The receiver uses the incoming span as the parent of its new server span.

Propagation and export solve separate problems. Propagation sends a small correlation context in-band with a request or message. Export sends recorded telemetry to a Collector or backend. A trace can be propagated correctly while spans fail to export. Likewise, spans may export successfully but appear as separate traces when services do not propagate context.

At a trust boundary, evaluate incoming and outgoing context. A public client can supply forged trace headers. The service may need to start a new trace or sanitize untrusted context according to its policy. Do not send internal baggage or identifiers to third parties without a reason. Baggage is arbitrary propagated key-value data, so it must not contain credentials, personal information, or secrets.

### Compare the telemetry signals

| Signal | Best question | Example |
|---|---|---|
| Trace | Which operations made this request slow? | Checkout parent with inventory and payment children |
| Metric | How often is a condition occurring? | Request duration histogram by route |
| Log | What detailed event was recorded? | Payment adapter rejected a response |
| Span event | At what moment did an event occur in this operation? | A retry began during a database span |

Signals complement one another. A latency metric can reveal a broad regression. Trace exemplars or correlation can lead to a slow request. The related log can supply a specific diagnostic message. Do not expect a trace to contain every log line or every measurement.

## How it works in practice

The checkout team selects a slow trace and reads it from the root downward. The simplified record below is illustrative; timestamps are relative to the request start.

```text
trace_id=7bd2...
checkout.handle [0ms, 4020ms] status=ERROR
  inventory.reserve [24ms, 91ms] status=OK
  payment.authorize [95ms, 3978ms] status=ERROR
    payment.http POST /authorize [101ms, 3969ms] retry_count=2
      event: upstream timeout at 2100ms
```

The root span confirms that the user-facing operation took about four seconds. Inventory completed quickly. The payment child accounts for almost all elapsed time. The nested HTTP span and timeout event suggest the delay is downstream of the checkout process. The team can now compare that operation with payment service logs and metrics, using the trace and span identifiers if those signals are correlated.

Next, the operator checks whether payment spans from other services have the same trace identifier and whether their parent identifiers form the expected relationship. If they do not, inspect the HTTP client and server instrumentation for context injection and extraction. Compare the `traceparent` header at the service boundary in a controlled environment. Do not log full customer requests just to confirm propagation.

The team adds a bounded `deployment.environment` attribute and uses a route template rather than a full URL. It records retry count as an integer and the timeout as an event because its occurrence time matters. The team avoids adding customer email or order IDs to every span. If an asynchronous payment job runs after queueing, it creates its own trace and links the consumer operation to the producer context when the instrumentation supports that relationship.

For a manual review, check three things in sequence. First, confirm all spans belong to the same trace and inspect parent-child relationships. Second, compare start and end times to identify the operation that dominates latency. Third, inspect status, attributes, and timestamped events for evidence about the cause. This keeps investigation grounded in recorded data rather than assuming that the slowest service name is automatically at fault.

### Worked diagnostic: identify the span that dominates one request

The root checkout span lasts about four seconds. Its inventory child takes 67 ms, while the payment child takes almost the entire remaining interval and contains an upstream timeout event. This supports focusing on the payment call for this request. Confirm that all spans share the same trace ID and parent relationship, then compare the payment span with service logs or metrics at the same time. Inspect retry count and event time before assigning a cause to the downstream service. A single trace is a sample, not a fleet-wide latency distribution, and a span's status does not by itself identify why the operation failed. Preserve the trace ID under the approved access policy and avoid copying customer request content into the incident record.

:::predict The checkout trace lasts 4.0 seconds; inventory takes 67 ms and the payment child accounts for nearly all remaining time with an upstream-timeout event. Which boundary is the best first investigation, and what should be confirmed before attributing cause?
Investigate the payment call first. Confirm the shared trace and parent relationship, then correlate span timing, retry information, and timestamped payment logs or metrics. Treat this as evidence about one request, not proof that every payment request or the payment service has the same failure.
:::

:::warning Common pitfalls
- **Treating a span as the whole trace.** A span covers one operation. Follow trace and parent identifiers to inspect related work.
- **Confusing propagation with export.** Check request headers for context and exporter health for delivery as separate paths.
- **Putting unique or sensitive values in attributes.** Use bounded operational fields and apply data handling policy.
- **Modeling asynchronous work as a synchronous child.** Use a link when the causal relationship does not fit parent-child timing.
- **Creating spans for every tiny function.** Instrument meaningful operations so the trace stays useful and affordable.
:::

:::exam-lens Exam focus
- Explain how span IDs and parent IDs organize spans under one trace ID.
- Distinguish attributes, events, status, and links by the question each answers.
- Recognize that context propagation carries correlation across service boundaries.
- Separate propagation from telemetry export.
- Identify data exposure risks when accepting or forwarding trace context.
:::

## Summary

- A trace organizes spans that describe work for one logical request.
- Parent-child relationships show nested operations; links represent other causal connections.
- Attributes describe operations, while events preserve meaningful points in time.
- W3C Trace Context is the default propagation format in OpenTelemetry.
- Propagation correlates work; export delivers recorded spans to a consumer.
- Use bounded metadata and treat external trace context as untrusted input.
