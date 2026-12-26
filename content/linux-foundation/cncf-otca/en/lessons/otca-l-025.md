---
id: otca-l-025
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-4.1
lang: en
title: Preserve trace context across service boundaries
summary: Diagnose and repair a broken trace when work crosses HTTP and asynchronous boundaries.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/specs/otel/context/
  title: OpenTelemetry Context specification
  checked: '2026-12-13'
  expect:
  - carries execution-scoped values across API boundaries
  - Context MUST be immutable
- url: https://opentelemetry.io/docs/concepts/signals/
  title: OpenTelemetry signals concepts
  checked: '2026-12-13'
  expect:
  - signals
  - traces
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
A regional online retailer sees a slow checkout request in its API trace, but the inventory lookup and payment job appear as separate traces. The API publishes a message to a queue, and a worker handles it several seconds later. The incident lead asks the observability engineer to retain causal trace links without putting customer data into message headers.
:::

## What you need to know

### Context is the in-process carrier

OpenTelemetry Context carries execution-scoped values between logically related execution units and across API boundaries. A tracing API uses the active context to determine whether a new span is a child of an existing span. Context is not itself a trace exporter, a storage system, or a global request database. It is the carrier used by APIs and instrumentation to associate current execution with values such as the active span and baggage.

Context implementations are immutable. Updating a value creates a new context while preserving the original values and applying the requested update. This matters when code switches between requests or tasks. Reusing a mutable map as if it were the active context can leak one customer’s trace state into another task. The language API may make context operations explicit or implicit. Follow the language’s OpenTelemetry instrumentation conventions rather than manipulating low-level context directly without a need.

### Propagation serializes context for a boundary

An in-process context does not automatically cross a network call. A propagator injects selected context values into a carrier, commonly request headers, and another process extracts them to establish the remote operation’s parent context. For HTTP, the carrier is the request header collection. For a message broker, it is the message properties or headers supported by the client integration. Both ends need compatible propagation behavior.

Trace context and baggage have different purposes. Trace context carries identifiers and flags needed to continue or link trace work. Baggage carries application-defined key-value data across process boundaries. Baggage is not a replacement for span attributes, and it can travel to downstream services. Only put values in baggage when downstream components need them and policy allows their disclosure. Do not put credentials, payment details, email addresses, or raw customer identifiers in propagation fields.

### Synchronous and asynchronous work differ

In a synchronous request, the client injects the active context into outgoing headers and the server extracts it before starting server-side work. When propagation is successful, the server span is causally related to the client span. If either side omits injection or extraction, the service may still produce spans, but the backend cannot place them in the same trace tree.

An asynchronous queue introduces a time gap and often a process boundary. The producer should inject the context into message metadata before publishing. The consumer should extract that metadata while processing the message, then create its processing span with the extracted context. This preserves causal relationship even when no thread or request remains active. A batch consumer may receive messages from several traces. In that case, blindly choosing one message’s context as the parent for all work can misrepresent causality. Instrumentation may instead use links to associate the consumer span with multiple message contexts.

| Work pattern | Carrier | Relationship to inspect |
|---|---|---|
| HTTP request to service | Request headers | Server span follows extracted remote context |
| Queue publish and consume | Message metadata | Consumer work follows or links to producer context |
| New scheduled task | Explicitly selected context | Task starts a new trace or links to the triggering operation |

### Treat propagation as a controlled data path

Propagation headers cross trust boundaries. A public endpoint may receive caller-supplied values, so teams should use the configured propagator and trust policy appropriate to the deployment. Validate where external context is accepted. Do not assume that a syntactically valid trace identifier proves the sender is trusted. Baggage can be forwarded automatically, so review which components can set it and which downstream systems receive it.

Sampling decisions and trace identifiers also travel through trace context. A downstream service can continue a trace even if it does not export every span. Missing spans therefore do not always mean propagation failed. Check whether the spans were created, whether sampling retained them, and whether the backend received them. Keep these questions separate during incident review.

Context lifetime must match the work lifetime. A background task that outlives a request needs a deliberate handoff: capture the context at task creation, serialize it into the task carrier, and restore it only while processing that task. Do not retain request context indefinitely in a global variable, where later work could inherit the wrong parent. If a queue retry creates a new attempt, record the retry as its own operation and preserve its causal relationship to the original message.

Propagation configuration should be consistent across libraries and deployment environments. A service may have manual instrumentation, framework instrumentation, and a messaging integration active together. Verify that only the intended instrumentation owns each boundary and that duplicate wrappers are not creating duplicate spans or injecting conflicting metadata. During a rollout, compare behavior across old and new service versions. Compatibility problems often show up only at mixed-version boundaries, such as a new producer sending headers to an older consumer.

Build a small verification matrix for the retailer. Include an inbound HTTP request, one downstream HTTP call, one queue publish, one queue consume, and a retry. For each row, record the carrier, injection point, extraction point, expected parent or link, and privacy review. Use a test collector or local exporter to inspect synthetic telemetry. This is more useful than repeatedly inspecting a production dashboard because it isolates the boundary under investigation and avoids exposing real identifiers.

## How it works in practice

The retailer’s API creates a checkout span and calls inventory over HTTP. Its HTTP instrumentation injects the active trace context into outgoing request headers. Inventory server instrumentation extracts that context and starts its server span. The API then creates a queue message for payment authorization. Its messaging instrumentation injects context into message metadata. The worker extracts metadata before processing and creates a consumer span.

The response body is not the place to carry trace state. The HTTP instrumentation uses the header carrier. For the queue path, use the client library’s supported message propagation hooks. Avoid hand-copying only a trace ID: parent span identity and trace flags matter, and manual copying can break when the format changes.

During the incident, compare the checkout span’s trace ID with the inventory and payment spans. Inspect whether outgoing requests contain the configured propagation header, then inspect whether the receiving service extracts it. Avoid logging full baggage in production. In a restricted test environment, use known synthetic values and verify that the consumer span has the expected parent or link. After fixing the missing extraction hook, test both successful and rejected message paths.

The operational record should identify where context was lost: producer injection, transport preservation, consumer extraction, or span creation. A proxy or broker can remove metadata even when application code is correct. Capture a sanitized header or message-property sample and the component configuration. Do not copy production trace values into a public ticket.

### Trace break: separate missing context from a new root

A checkout request crosses an API gateway, an order service, and a payment adapter. The dashboard shows gateway and order spans, but payment spans appear as unrelated roots. The payment team suspects sampling because only some requests show the break. The gateway team suspects a proxy is removing headers. A third possibility is that the payment adapter creates a new trace because its instrumentation extracts a different propagation format.

For one controlled request, the incident lead records the trace identifier at gateway ingress, at the order service outbound boundary, and at payment ingress. The gateway and order service identifiers match. The outbound request contains the configured trace context header, but payment ingress records no extracted parent. The request path traverses a proxy that preserves the header in its access log, weakening the proxy-removal theory. A separate payment test with the same header format creates a child span, showing the adapter can extract that format when configured. The deployed payment process, however, lists a different propagator configuration than staging.

The team aligns the payment propagator with the agreed service boundary configuration and replays the controlled request. The resulting payment span shares the trace identifier and has the order span as its parent. They then test a request without incoming context to confirm that creating a new root remains expected in that case. No sampling change is made because the break occurred before trace assembly, not at retention. The incident notes preserve only synthetic identifiers and timestamps, avoiding business payload data. This resolution uses boundary evidence to distinguish context loss from legitimate new traces and from sampling gaps.

:::predict A downstream span is a new root, but the upstream request log contains a trace header. What boundary evidence should you inspect before changing sampling?
Compare the serialized context at the outbound boundary with extraction at downstream ingress, then verify propagator configuration. Sampling does not explain a parent that was never extracted.
:::

:::warning Common pitfalls
- **Creating a new root span in every service.** Confirm the active context is extracted before starting server work.
- **Assuming thread-local state follows queued work.** Inject into message metadata and extract in the consumer.
- **Copying only a trace identifier.** Use the supported propagator so the complete trace context is handled.
- **Putting private values in baggage.** Keep baggage minimal because downstream services may receive it.
- **Treating a missing backend span as proof of broken propagation.** Check sampling, export, and backend ingestion separately.
- **Using one message as the parent for a mixed batch.** Consider links when one operation relates to several independent contexts.
:::

:::exam-lens Exam focus
- Explain how Context carries execution-scoped state within a process.
- Distinguish in-process Context from serialized propagation across a boundary.
- Identify where injection and extraction belong for HTTP and message workflows.
- Recognize the privacy implications of baggage forwarding.
- Distinguish missing spans caused by sampling or export from a context break.
:::

## Summary

- Context associates active execution with values used by OpenTelemetry APIs.
- Propagators inject context into a carrier and extract it at the receiving boundary.
- Asynchronous workers need message metadata propagation because thread state does not cross the queue.
- Baggage can reach downstream services, so treat it as data that crosses trust boundaries.
- Check injection, transport, extraction, span creation, sampling, and export as separate stages.
