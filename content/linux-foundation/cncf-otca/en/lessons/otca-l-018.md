---
id: otca-l-018
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-2.6
lang: en
title: Carry trace context across service boundaries
summary: Use context and propagators to preserve parent-child relationships across HTTP and asynchronous work.
scenario: A healthcare scheduling team sees separate traces for a browser request, its API call, and a message consumer.
  Each service exports spans, but teams cannot follow one request across the boundaries. The incident review needs
  a safe way to preserve trace identity without treating propagated metadata as trusted authorization data.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/concepts/context-propagation/
  title: OpenTelemetry context propagation concepts
  checked: '2026-12-13'
  expect:
  - Propagation is the mechanism that moves context between services and processes.
  - The default propagator uses the headers specified by the W3C TraceContext specification.
  - traceparent
- url: https://opentelemetry.io/docs/specs/otel/context/
  title: OpenTelemetry Context specification
  checked: '2026-12-13'
  expect:
  - A Context MUST be immutable
  - Create a key
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A healthcare scheduling team sees separate traces for a browser request, its API call, and a message consumer. Each service exports spans, but teams cannot follow one request across the boundaries. The incident review needs a safe way to preserve trace identity without treating propagated metadata as trusted authorization data. A team will update HTTP middleware and its queue consumer, then validate the resulting parent relationships with synthetic traffic.

## What you need to know

### Context connects work inside a process

OpenTelemetry Context carries execution-scoped values across API boundaries and logically associated execution units. It is the in-process mechanism that lets instrumentation and application components agree on the active trace and span. When one operation calls another within a process, the current context can supply the parent for a child span. Context can also hold other cross-cutting values, including baggage when the application uses it.

The Context specification requires immutability. Updating a value creates a new context that retains existing entries and changes the selected entry. This avoids one library unexpectedly modifying another component's view of shared execution state. Language APIs differ: some make context explicit in method parameters, while others use an ambient or current context. Use the language's documented instrumentation API and avoid manually managing context when automatic instrumentation already does it correctly.

Context is not itself a network packet or a durable record. To cross a process boundary, a propagator serializes selected context values into a carrier and extracts them on the receiving side. For HTTP, headers are a common carrier. For messaging, the carrier is usually message metadata or headers. The sender and receiver must agree on the propagation format and must not strip the relevant fields.

### Inject and extract form a pair

On an outbound request, injection writes the current context into the carrier. On an inbound request, extraction reads the carrier and creates a context for downstream work. Instrumentation commonly performs both operations automatically. If custom middleware is necessary, use the propagators API rather than inventing a private header format.

The default propagator uses W3C Trace Context headers. The `traceparent` header carries trace identity, parent span identity, and trace flags in a defined representation. The receiving service extracts the remote parent context and starts its server span as a child in that trace. The server span gets its own span identity; it does not reuse the upstream span ID. This is how a distributed trace represents separate operations while retaining their causal relationship.

A missing or invalid header commonly leads to a new root trace, depending on SDK behavior and configuration. This can happen when a proxy removes headers, an ingress allowlist is incomplete, a message bridge fails to copy metadata, or the sender and receiver use incompatible propagators. Check at each boundary: outgoing carrier, intermediary behavior, incoming carrier, extracted context, and created span parent. A backend visualization is useful but should be backed by request-level checks.

### Trace context and baggage have different roles

Trace context establishes trace relationships and sampling flags. Baggage carries application-defined key-value data across service boundaries. Baggage may be useful for non-sensitive correlation such as a controlled tenant tier, but it is propagated data and can expand request headers. Do not put credentials, personal health information, or other secrets in baggage. Validate and constrain values at trust boundaries, and use authorization systems for access control.

Propagation does not authenticate the sender. A syntactically valid trace header must not grant access or prove that a request came from a trusted service. A malicious or misconfigured client can supply correlation metadata. Security decisions belong to authenticated identity, authorization policy, and trusted network controls. Trace context is observability metadata.

| Concern | Trace context | Baggage |
|---|---|---|
| Main purpose | Correlate spans across operations and services | Carry application-defined key-value context |
| Typical content | Trace ID, parent span ID, trace flags | Values selected by the application |
| Common carrier | W3C `traceparent` header | Baggage propagation header or message metadata |
| Security treatment | Do not use as caller identity | Avoid secrets and sensitive data; validate values |
| If absent | A new trace may begin at the boundary | Application correlation values are unavailable |

## How it works in practice

For the scheduling API, first confirm that inbound server instrumentation extracts context and outbound HTTP instrumentation injects it. Send one synthetic request through the gateway to the API and onward to the appointment service. In a controlled test, inspect whether the gateway's outbound request has a `traceparent` header and whether the appointment service creates a server span with the expected trace ID and the gateway client span as its remote parent. Do not log full production headers if they could contain baggage.

The flow is:

```text
incoming HTTP headers
        | extract with configured propagator
        v
server span and current Context
        | inject with configured propagator
        v
outgoing HTTP headers
        | receiver extracts
        v
child server span in the same trace
```

For a message queue, equivalent logic applies to message metadata. The producer injects context when publishing. The consumer extracts it before creating processing spans. If a batch consumer handles messages from several traces at once, one parent may not describe the relationship accurately; represent multiple causal inputs with links where the instrumentation and API support that model. Do not force unrelated work under one arbitrary parent.

When correlation fails, compare both sides' propagator configuration and inspect whether the carrier survives each intermediary. Validate with a test that asserts trace identity and parent identity, not merely that the header exists. Then test the normal automatic instrumentation path so the fix does not depend on custom code that production bypasses. Keep separate checks for authentication and authorization.

## Common pitfalls

- Starting a new root span when extracted remote context should be the parent. Confirm extraction occurs before creating the server span.
- Copying a header as an opaque string but never invoking extraction. A carrier alone does not update the active context.
- Reusing the remote parent span ID as the local server span ID. Each operation should have its own span identity.
- Assuming context automatically crosses queues or custom transports. Explicitly propagate through their metadata carrier.
- Putting secrets or regulated data in baggage. Keep baggage minimal and treat it as externally supplied input.
- Treating trace headers as identity or authorization evidence. Use the service's authenticated security controls for those decisions.

## Exam focus

- Explain the distinction between in-process Context and serialized propagation across processes.
- Identify injection at the sender and extraction at the receiver.
- Recognize W3C Trace Context and `traceparent` as the default trace propagation mechanism.
- Follow a remote parent into a new local server span without reusing span identifiers.
- Distinguish trace correlation metadata from baggage and from security identity.

## Summary

- Context carries execution-scoped values inside a process and is immutable.
- Propagators serialize and restore selected values using a carrier.
- HTTP middleware commonly injects outbound context and extracts inbound context.
- W3C Trace Context `traceparent` supports parent-child trace relationships.
- Message systems require equivalent propagation through message metadata.
- Never use trace context or baggage as authorization proof, and do not propagate secrets.
