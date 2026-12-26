---
id: otca-l-010
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-2.1
lang: en
title: Spans, trace identity, and causal relationships
summary: Read span fields and use trace IDs, parent IDs, and links to interpret distributed operations.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/specs/otel/trace/data-model/
  title: Traces Data Model (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - A distributed trace describes the path of a logical operation
  - A Span represents one operation
  - Links allow additional types of span relationships
- url: https://opentelemetry.io/docs/specs/otel/trace/api/
  title: Tracing API (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - A Span represents a single operation within a trace
  - the TraceId MUST be the same as the parent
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
A delivery platform receives a checkout request, calls inventory, and then schedules an asynchronous shipment job. During a latency incident, the dashboard shows fragments and the team is unsure whether the missing parent span means a new trace began. The on-call engineer needs to interpret identifiers and relationships without mistaking data gaps for separate operations.
:::

## What you need to know

### A span records one operation

A span is the basic unit used to describe one operation in a trace. It has a name, a span context, start and end timestamps, and may include attributes, events, links, and status. The span context contains identifiers and trace-related fields used to correlate and propagate the operation. A span name should identify a class of operation, such as `POST /checkout`, while attributes describe details of one occurrence.

A trace is not necessarily exported as one complete object. It is a logical collection of spans that share a trace ID and have recorded relationships. Instrumentation creates spans during operations. The SDK may sample, process, and export them. A backend or consumer groups received spans and reconstructs the trace view. Batches can contain spans from different traces, and spans from one trace can arrive in separate batches or out of order.

### Identifier roles

A `TraceId` identifies the trace and is shared by spans that belong to it. A `SpanId` identifies one span within that trace. The pair identifies a span. A child span keeps the parent's trace ID and gets its own span ID. Its parent span ID points back to the direct parent. A root span has no parent and starts a new trace with a new trace ID.

The parent relationship records direct causality. It is not simply a visual nesting preference. For a server span created from an incoming client context, the server span normally has the same trace ID and records the incoming span as its remote parent. A downstream call creates another span with a new span ID and the same trace ID. A consumer can join these spans by their IDs even if they arrive in different orders.

Links express additional causal relationships. A link references another span context but does not change the linked span's trace membership. This is useful when one operation relates to multiple earlier operations, such as a batch job consuming messages from several producer traces. The consumer span can remain a root in a new trace and link to each producer context. A link does not behave like a parent pointer and does not merge traces.

| Field or relationship | Meaning | What it does not mean |
|---|---|---|
| `TraceId` | Shared identifier for spans in one trace | A span identifier or a guarantee that every span was collected |
| `SpanId` | Identifier for one operation span | A globally sufficient identifier without its trace ID |
| `ParentSpanId` | Direct causal parent, when present | A list of child spans or proof that a trace is complete |
| Link | Reference to a causally related span context | Parentage or membership in the linked span's trace |
| Timestamp | Locally observed operation interval | A substitute for causal identifiers across clock-skewed hosts |

### A trace can be incomplete

A missing parent span can result from sampling, failed or delayed export, filtering, retention, or a query that selects only part of the trace. If a child references a parent that is not present in the collected data, the trace view is incomplete. It does not prove that the child started a different trace. The child's trace ID and parent ID provide the evidence that it was related to an earlier span, even though the parent record is unavailable.

Conversely, seeing every parent referenced by the available spans does not prove the trace is complete. Spans do not list all expected children. An operation may still be running, or a child may have been dropped. Treat trace completeness as a property of collection and query scope, not something guaranteed by a root span appearing in a screen.

## How it works in practice

The on-call engineer examines a checkout trace. The abbreviated identifiers below are labels for teaching; real IDs have specified lengths and formats. The checkout server span is the root for the incoming request. It creates a client span for inventory. Inventory creates a server span, then a database client span.

```text
checkout SERVER: TraceId=T, SpanId=A, ParentSpanId=empty
checkout CLIENT: TraceId=T, SpanId=B, ParentSpanId=A
inventory SERVER: TraceId=T, SpanId=C, ParentSpanId=B
inventory DB CLIENT: TraceId=T, SpanId=D, ParentSpanId=C
```

To reconstruct the trace, the backend groups by `TraceId=T`, indexes each span by `SpanId`, and connects each non-empty parent ID to the matching span when available. It can render A before B even if B arrived first, because relationship fields are identifiers rather than arrival-order instructions. The engineer examines timestamps for duration, names for operation class, attributes for relevant request properties, and status for known outcome. Events can mark timestamped happenings within a span, such as an exception event, without becoming separate parent spans.

Now suppose span C appears, but B does not. C still carries trace ID T and parent ID B. The dashboard should show a fragment or unresolved parent. The operator checks the exporter and collector path for B, sampling decisions, retention, and query filters. Creating an artificial root for C would erase the known causal relationship. If B was intentionally not recorded, downstream context may still have carried its span context so C could preserve trace identity and parentage.

For the asynchronous shipment job, the team decides that the job should begin a separate trace because its processing lifecycle may occur much later. The message carries the producer's span context. The consumer starts a root span with a new trace ID and adds a link to the producer context. The traces remain distinct, while the link lets an analyst follow the causal handoff. If one batch includes messages from several requests, multiple links can represent the several causes without selecting one producer as the sole parent.

### Read fields before diagnosing the timeline

First compare trace IDs. Different trace IDs usually indicate separate traces, though a link may connect them causally. Then compare a span's parent ID with known span IDs in the same trace. Next inspect span kind and name to understand whether the operation represents a server, client, or internal task. Finally interpret timestamps and attributes. Clock skew between machines can make wall-clock order look surprising, while parent IDs still describe the intended direct causal edge.

Do not infer child existence from a parent record. Parent spans do not contain a complete inventory of descendants. Also avoid using a request identifier as a replacement for trace and span identifiers. Business identifiers may be useful attributes, but trace identity and parentage are carried by the span context fields.

### Evidence review and decision

A checkout trace view contains checkout server span A and inventory server span C. C has trace ID T and parent span ID B, but B is absent from the query. Two explanations compete: the inventory operation began a new trace, or an upstream span was sampled out, delayed, filtered, or otherwise unavailable. Since C retains T and names B as parent, the identifiers support a missing record in the same trace. The operator checks query filters and export evidence before changing instrumentation. A later batch job is different: it deliberately starts a new trace and links to the producer context, preserving causal reference without claiming direct parentage.

```oca-lab
{
  "id": "otca-010-evidence-branch",
  "type": "branch",
  "title": "Reconstruct the fragmented checkout trace",
  "prompt": "Use the incident evidence to select the best next operational decision at each step.",
  "start": "step-one",
  "nodes": {
    "step-one": {
      "prompt": "The checkout server span has trace ID T and span ID A. The inventory server span has trace ID T, span ID C, and parent span ID B. Span B is absent from the selected view. Choose the sound interpretation.",
      "choices": [
        {
          "label": "Treat C as a fragment of trace T with an unresolved parent, then check sampling, export, retention, and query filters for B.",
          "explain": "The matching trace ID and explicit parent ID preserve the known relationship. Missing data does not turn C into a root.",
          "next": "relationship",
          "verdict": "best",
          "outcome": "Evidence based decision selected"
        },
        {
          "label": "Rewrite C as a root because its parent record is not visible.",
          "explain": "That erases the parent relationship already carried by C and confuses query completeness with trace identity.",
          "verdict": "avoid",
          "outcome": "Unsupported decision avoided"
        }
      ]
    },
    "relationship": {
      "prompt": "A shipment consumer processes messages from two producer traces and should form its own processing trace. How should it retain causal context?",
      "choices": [
        {
          "label": "Assign both producer span IDs as the consumer span parent.",
          "explain": "A span has a direct parent relationship, not multiple parent IDs. Links are the appropriate relationship for these multiple causes.",
          "verdict": "avoid",
          "outcome": "Unsupported decision avoided"
        },
        {
          "label": "Start a new root trace and add links to both producer span contexts.",
          "explain": "Links represent multiple causal references while keeping the consumer trace separate. Neither producer is falsely selected as the sole direct parent.",
          "verdict": "best",
          "outcome": "Evidence based decision selected"
        }
      ]
    }
  }
}
```

:::predict A child span carries trace ID T and parent span ID B, but B is missing from the view. Should the operator create a new root span for the child?
No. Keep the child in trace T with its unresolved parent reference. Check sampling, export, retention, and query filters to explain the absent record. The available identifiers already establish the relationship.
:::

:::warning Common pitfalls
- **Assuming a trace is one exported record.** A trace is reconstructed from individual spans that share a trace ID and relationships.
- **Treating a missing parent as a new root.** Check trace ID and parent ID; collection gaps commonly create fragments.
- **Using a link as a parent edge.** A link adds a causal reference but does not establish parentage or merge trace IDs.
- **Reading timestamps as the only ordering signal.** Clock differences can distort cross-process wall-clock order; inspect causal identifiers too.
- **Assuming the root proves completeness.** Sampling, loss, filtering, and delayed work can hide other spans.
:::

:::exam-lens Exam focus
- Identify the role of trace ID, span ID, and parent span ID in a trace.
- Distinguish direct parent-child causality from a link to another span context.
- Interpret a missing parent as a possible incomplete trace rather than automatic evidence of a separate trace.
- Explain why spans can be assembled independently of export order.
:::

## Summary

- A span describes one operation and carries its own span ID within a trace.
- Child spans retain the trace ID and point to their direct parent span ID.
- A trace is a logical collection reconstructed from spans, not necessarily one exported payload.
- Links express additional causal relationships without changing trace membership.
- Collection gaps and clock skew require reading identifiers and timestamps together.
