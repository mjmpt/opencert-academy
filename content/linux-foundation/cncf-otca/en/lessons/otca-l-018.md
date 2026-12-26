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

:::brief Scenario
A healthcare scheduling team sees separate traces for a browser request, its API call, and a message consumer. Each service exports spans, but teams cannot follow one request across the boundaries. The incident review needs a safe way to preserve trace identity without treating propagated metadata as trusted authorization data. A team will update HTTP middleware and its queue consumer, then validate the resulting parent relationships with synthetic traffic.
:::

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

### Incident review: a worker span starts a new trace

A fulfillment team reports that traces stop at the message broker. The API span is present, and workers process messages, but the worker spans appear as unrelated roots. The team has three explanations: the worker instrumentation is missing, the message carrier loses context, or the tracing backend displays related spans separately. Before changing code, the operator captures one API trace ID, the outgoing message headers, the worker's extracted context, and the worker span's parent ID. This evidence distinguishes a missing relationship from a missing operation.

The API span contains a child publish operation. Its trace ID is `4f...` in the trace view, and the message payload is present in the broker audit record. The first worker attempt creates a span with trace ID `a1...` and no parent. This confirms that worker code ran, so missing worker instrumentation is not the best explanation. The operator checks the supported propagator configuration on both services and finds that the producer injects trace context into message headers, but a broker adapter allowlist forwards only a subset of headers. The trace context header is absent at worker extraction.

A second explanation is that the worker extracted the context but intentionally started a new root. The worker diagnostic record shows no extracted remote span context. A controlled message sent through a test queue with the required headers produces the expected trace ID and a parent relationship to the producer span. That test makes a backend display issue less likely. The team then repeats through the production adapter in a canary path and captures headers at both sides. The context disappears between producer and consumer, narrowing the defect to the carrier handling boundary.

The resolution is to preserve the standard propagation fields across the broker adapter and verify injection and extraction using the language's propagators API. The team does not invent a private header or copy a trace ID into an unrelated business field. It also checks baggage separately. Trace context establishes correlation; baggage can carry additional propagated values and therefore needs its own privacy and size review. A successful trace ID match does not prove that every baggage value is appropriate to forward.

Asynchronous work complicates parent-child interpretation. A worker may process a message long after the producer span ended. The propagated context can still provide the causal parent. When a batch combines independent messages, choosing one arbitrary message as the parent can imply a false single-parent history. Links can represent associations when supported by the instrumentation model. The team documents its batch semantics and checks that its trace backend can display those links; it does not force a tree where the work is many-to-one.

A regression check uses two messages with distinct trace IDs and verifies that each worker operation retains the matching context. It then tests the actual production adapter path, because a unit test of injection alone would miss header filtering. The operator records the boundary and header names, not payload secrets. The final incident note separates the discovered propagation break from a separate sample whose worker span was dropped by sampling. That distinction prevents a single fix from being credited with resolving two different causes.

:::predict A worker span exists, has no parent, and carries a new trace ID. The producer's outgoing message has trace context, but the worker-side message does not. A controlled direct test with preserved headers links correctly. Where is the strongest supported fault location?
The message transport or adapter boundary is the strongest candidate because the context is present before handoff and absent before extraction. Verify the production path and its header forwarding rules. Do not conclude that instrumentation is missing or that the backend is broken when the worker span exists and a preserved-header test links correctly.
:::

```oca-lab
{
  "id": "otca-l-018-context-boundary-branch",
  "type": "branch",
  "title": "Find where message context disappears",
  "prompt": "Follow trace context through producer, message carrier, and worker extraction using the supplied evidence.",
  "start": "producer",
  "nodes": {
    "producer": {
      "prompt": "The producer span has trace ID 4f... and injects context. The outgoing message contains the expected context header. What should you inspect next?",
      "choices": [
        {
          "label": "Capture the same header at the consumer boundary and compare it with the worker's extracted context.",
          "next": "consumer",
          "verdict": "best",
          "outcome": "The handoff boundary is tested directly",
          "explain": "Injection is evidenced, but extraction depends on the carrier surviving the broker and adapter. Inspect both sides before changing worker instrumentation."
        },
        {
          "label": "Replace the standard propagation header with a private business payload field.",
          "verdict": "avoid",
          "outcome": "A nonstandard and potentially unsafe contract is introduced",
          "explain": "Use the configured propagators and supported carrier. A private payload field can be filtered, misused, or expose context in the wrong place."
        }
      ]
    },
    "consumer": {
      "prompt": "The production adapter removes the context header. A controlled path that preserves it creates the correct trace ID and parent. What is the best resolution?",
      "choices": [
        {
          "label": "Change the backend display settings because the worker span is a new root.",
          "verdict": "avoid",
          "outcome": "The proven carrier loss remains",
          "explain": "The consumer never receives the header, and the preserved-header test links correctly. Display settings do not restore missing context."
        },
        {
          "label": "Update the adapter forwarding policy for the required propagation fields and verify the full production path with two distinct test traces.",
          "verdict": "best",
          "outcome": "The context contract is restored and checked end to end",
          "explain": "Evidence locates the break at the adapter. Distinct test contexts confirm that one message does not inherit another message's identity."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Starting a new root span when extracted remote context should be the parent. Confirm extraction occurs before creating the server span.
- Copying a header as an opaque string but never invoking extraction. A carrier alone does not update the active context.
- Reusing the remote parent span ID as the local server span ID. Each operation should have its own span identity.
- Assuming context automatically crosses queues or custom transports. Explicitly propagate through their metadata carrier.
- Putting secrets or regulated data in baggage. Keep baggage minimal and treat it as externally supplied input.
- Treating trace headers as identity or authorization evidence. Use the service's authenticated security controls for those decisions.
:::

:::exam-lens Exam focus
- Explain the distinction between in-process Context and serialized propagation across processes.
- Identify injection at the sender and extraction at the receiver.
- Recognize W3C Trace Context and `traceparent` as the default trace propagation mechanism.
- Follow a remote parent into a new local server span without reusing span identifiers.
- Distinguish trace correlation metadata from baggage and from security identity.
:::

## Summary

- Context carries execution-scoped values inside a process and is immutable.
- Propagators serialize and restore selected values using a carrier.
- HTTP middleware commonly injects outbound context and extracts inbound context.
- W3C Trace Context `traceparent` supports parent-child trace relationships.
- Message systems require equivalent propagation through message metadata.
- Never use trace context or baggage as authorization proof, and do not propagate secrets.
