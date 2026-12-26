---
id: otca-l-015
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-2.4
lang: en
title: Read traces as connected operations
summary: Follow a request through spans and distinguish trace structure from metrics and logs.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/concepts/signals/traces/
  title: Traces (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Spans are the building blocks of Traces.
  - Context Propagation is the core concept that enables Distributed Tracing.
- url: https://opentelemetry.io/docs/concepts/signals/
  title: Signals (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - The purpose of OpenTelemetry is to collect, process, and export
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
A regional online retailer receives tickets that checkout sometimes takes six seconds, while its service dashboard reports a normal average. An operator follows one slow request and finds that the browser-facing API, inventory service, and payment adapter each handled part of it. The team needs to determine which operation consumed time and whether the recorded operations belong to the same request.
:::

## What you need to know

### A trace describes one request path

OpenTelemetry treats a trace as a connected representation of work. One request may cross a web handler, a queue, several services, and a database client. The trace groups the work so an operator can inspect an end-to-end path instead of comparing unrelated timestamps by hand. A trace is not simply a single duration value. It preserves the relationships among operations and their timing.

A span is one unit of work. Examples include handling an HTTP request, calling a database, or processing a message. A span normally carries a name, start and end timestamps, a span context, attributes, and possibly events, links, and status. Its duration is derived from its start and end. The name should describe the operation at a useful level, such as `POST /checkout` or `inventory.reserve`, rather than include a unique customer or request identifier.

Every span context includes identifiers used to correlate work. Spans in the same trace share a trace ID, while each span has its own span ID. A child span records its parent relationship. A root span has no parent. This forms a tree when each operation has one parent. A trace can be incomplete if a service fails to create or export its span, or if context is not passed across a boundary. A missing child does not prove that the underlying operation did not happen.

### Timing and attributes answer different questions

The span interval shows when an operation started and ended. Nested spans may overlap, so adding every child duration to the parent duration can double count elapsed time. If a parent request lasts six seconds and a child database call lasts four seconds, the database call accounts for much of the observed wait, but other child work may overlap or occur outside that interval.

Attributes are key and value metadata attached to a span. They can identify properties such as the HTTP method, route template, response status, or deployment environment. Prefer stable, operationally useful values. Putting a raw customer ID, full URL with arbitrary path segments, or search text on every span can create sensitive data exposure and large volumes of distinct values. Use the approved semantic conventions where they apply so different services describe the same concepts consistently.

Span events record a timestamped occurrence within a span, such as a retry or a cache miss. An event does not create a child operation by itself. A separate child span is more useful when the work needs its own duration, attributes, or status. Span links express a causal association that does not fit a simple parent-child relationship. For example, a batch operation may link to the context of several messages it combines. Links help explain association without falsely placing every related operation beneath one parent.

Status communicates whether a span operation succeeded, failed, or has unset status. It is not a replacement for a useful error record. A failed operation should include appropriate diagnostic context while avoiding secrets and personal data. A successful child span also does not guarantee that the overall request succeeded; the parent can fail later in another step.

### traces, metrics, and logs have different jobs

Signals are complementary views of system activity. Traces help investigate an individual request path. Metrics aggregate measurements over time and are suited to trends, rates, and alert conditions. Logs record events and can preserve detailed messages. A metric alert can tell the on-call operator that latency rose. A trace can show which dependency delayed one request. A log can provide the application message emitted during a particular operation.

Logs can be correlated with active trace context, allowing an operator to move between a trace and related log records. Correlation is only useful when the instrumentation actually records the identifiers and exporters preserve them. Likewise, a trace backend cannot reconstruct a metric series that was never recorded. Choose each signal for the question it answers, and use correlation to connect the evidence rather than treating one signal as a substitute for all others.

| Signal | Main shape | Useful operational question | Typical limitation |
|---|---|---|---|
| Trace | Related spans with timing and parent context | Where did this request spend time? | May be sampled or incomplete |
| Metric | Aggregated measurement over time | Is error rate or latency changing broadly? | Usually lacks full per-request detail |
| Log | Timestamped event record | What message or event occurred here? | Correlation and schema vary by source |

## How it works in practice

The checkout operator takes a trace from a slow request and inspects it from the root downward. The following is an illustrative view, not an OpenTelemetry wire format:

```text
Trace: 7f...a2
POST /checkout       0 ms -------------------------------- 6000 ms  status=ERROR
  inventory.reserve 120 ms -------- 430 ms                status=OK
  payment.authorize  510 ms -------------------------------- 5480 ms status=ERROR
    payment.retry   3800 ms -- 4210 ms                     event=timeout
```

First, the operator confirms the child spans have the same trace ID as the root. The payment operation is long and ends in error, while inventory completes quickly. The retry event marks a point inside payment work, but it does not explain the complete span duration. The operator checks whether the parent-child edges and timestamps agree with the service call sequence.

Next, the operator compares attributes such as a normalized route, deployment version, and dependency name. They avoid using the customer email or complete URL as a grouping attribute. A deployment version helps determine whether the delay began after a rollout. A dependency attribute helps compare payment calls without creating one series for each transaction.

Then, the operator opens the correlated application log near the retry event. The log may include a structured error category and a safe request reference. If it has the same trace context, the operator can verify the timeout details without confusing another request that happened at the same time. The dashboard's latency metric establishes whether this is an isolated slow request or part of a wider change.

Finally, the operator records the evidence separately: trace timing identifies the slow operation, the metric shows scope over time, and the log describes the failure event. They check sampling and export health before concluding that no other slow operations exist. A trace selected for investigation is evidence about that trace, not a census of all requests.

### Choosing instrumentation boundaries

Instrument meaningful operations at service boundaries and around work whose latency or outcome needs separate analysis. A span per loop iteration or trivial helper creates noise and increases processing cost. A span around a database call can reveal dependency latency, while an event inside a span can mark a small retry decision. Use consistent names and attributes across releases so comparisons remain interpretable.

For asynchronous work, preserve the causal context when handing work to a queue or worker. If a message batch combines unrelated inputs, a single parent may misrepresent the relationships; links can represent associations when supported by the instrumentation model. Confirm how the language library handles context and asynchronous execution instead of assuming thread-local state follows every task.

### Incident review: one slow trace, three plausible causes

At 14:07 the checkout dashboard shows a six second p95 for one region, while the global average remains near its usual value. The support ticket includes a request timestamp and a route template, but no customer identifier. The on-call engineer samples a slow trace and records the root span interval, child intervals, span IDs, parent IDs, status, and service names before proposing a fix. That evidence matters because a slow parent does not establish that its longest-looking child caused the delay.

The first explanation is a slow database call. The trace shows `POST /checkout` lasting 5.8 seconds and a child `inventory.reserve` span lasting 4.9 seconds. That child is a strong lead, but its interval overlaps another child that waits on a remote dependency. The engineer checks start and end times instead of summing child durations. A timeline shows the inventory operation began early and returned at 14:07:05.4, while `payment.authorize` began at 14:07:03.8 and did not finish until 14:07:06.0. The root ends at 14:07:06.2. The inventory span accounts for none of the final 0.8 seconds.

The second explanation is an unusually slow payment dependency. The payment child carries a retry event and an error status on its first attempt, followed by a successful completion. A neighboring log record has the same trace ID and records a connection timeout followed by retry. This makes the payment path a candidate for the delay after inventory returned. The operator still avoids claiming that every slow checkout has the same cause. One trace is an example, not a population-wide measurement. A latency histogram grouped by region and route can establish whether the tail is concentrated there.

The third explanation is broken context propagation. Some traces have a checkout root but no payment child. The team compares trace IDs at the API boundary and payment adapter. In the slow sample, the IDs match and the payment span's parent ID points to the checkout operation. In a separate request, the outbound message lacks propagated context, so the worker span starts a new trace. That explains a missing relationship in that request, but it does not explain the measured 5.8 second trace where parentage is intact.

The resolution is to separate two findings in the incident record. Payment retry latency warrants investigation during the final interval. A propagation gap explains a different incomplete trace. The team keeps the instrumentation correction separate from the dependency investigation and checks both with controlled requests. It does not rename spans with request IDs or attach raw customer values to make searches easier. Stable route and service attributes support grouping; trace and span identifiers support correlation. This distinction keeps sensitive values out of telemetry while preserving useful evidence.

A reviewer should be able to reproduce the conclusion from the saved trace view and the associated timestamped event, without relying on a dramatic span name or an unverified dashboard screenshot. If the root and child clocks appear inconsistent, check timestamp source and instrumentation boundaries before inferring negative or impossible durations. If a span has no child, consider sampling, export loss, and missing instrumentation as well as the possibility that no child operation occurred. The trace describes recorded work and relationships, not every hidden action in the system.

:::predict The trace has a 5.8 second checkout root and a 4.9 second inventory child. A payment child overlaps inventory, has a retry event, and ends just before the root. Which conclusion is best supported?
The payment retry is the strongest explanation for the remaining delay in this sampled request. The long inventory child is relevant, but its duration overlaps the request and it completed before the final wait. Confirm prevalence with an aggregate latency view before generalizing. Preserve the separate context-propagation finding for requests whose worker spans have a different trace ID.
:::

```oca-lab
{
  "id": "otca-l-015-trace-evidence-branch",
  "type": "branch",
  "title": "Resolve a slow checkout trace",
  "prompt": "Use interval timing and correlation evidence to separate request delay from an unrelated trace gap.",
  "start": "timing",
  "nodes": {
    "timing": {
      "prompt": "The root lasts 5.8 seconds. Inventory lasts 4.9 seconds and ends before a payment child that retries and ends just before the root. What should the incident lead conclude first?",
      "choices": [
        {
          "label": "Add the inventory and payment durations and report that their sum is the request duration.",
          "verdict": "avoid",
          "outcome": "The sum can count overlapping time twice",
          "explain": "Child intervals can overlap and need not partition the parent. Compare start and end timestamps on the trace timeline."
        },
        {
          "label": "Treat the payment retry as the strongest explanation for the remaining delay in this sampled request, then compare more requests before generalizing.",
          "next": "correlation",
          "verdict": "best",
          "outcome": "A supported request-level cause is recorded",
          "explain": "The payment child overlaps the end of the root after inventory has returned. Its retry is direct evidence for the remaining wait. A sample does not establish population prevalence."
        }
      ]
    },
    "correlation": {
      "prompt": "A different worker span has a new trace ID, while the slow sample's payment span has the checkout trace ID and correct parent ID. What is the next action?",
      "choices": [
        {
          "label": "Keep the slow payment finding and investigate propagation for the separate worker request as a distinct issue.",
          "verdict": "best",
          "outcome": "Two evidence-backed findings remain distinct",
          "explain": "The slow sample has intact parentage. The separate trace ID indicates a correlation gap elsewhere and does not invalidate the measured payment retry."
        },
        {
          "label": "Treat the worker's new trace ID as proof that the payment retry did not happen.",
          "verdict": "avoid",
          "outcome": "Evidence from separate requests is conflated",
          "explain": "The worker gap and the sampled slow trace describe different requests. Preserve their separate trace IDs and investigate each boundary."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a trace as a single span.** Inspect the hierarchy and identify which operation each span represents.
- **Adding nested durations together.** Check intervals because child work can overlap with other activity.
- **Putting unique or sensitive values in attributes.** Use stable, necessary fields and follow data handling policy.
- **Assuming an event is a child span.** Use a child span when work needs its own duration and status.
- **Treating missing spans as proof that no work occurred.** Check instrumentation, context propagation, sampling, and export health.
- **Expecting a trace to replace metrics and logs.** Use each signal for its own evidence and correlate them when possible.
:::

:::exam-lens Exam focus
- Identify the role of a trace ID, span ID, parent relationship, and root span.
- Distinguish attributes, events, links, timing, and status within a span.
- Select traces for request paths, metrics for aggregate behavior, and logs for event records.
- Recognize that context, sampling, and export affect which spans appear together.
:::

## Summary

- A trace groups related work, and spans represent individual operations.
- Shared trace IDs and parent relationships connect operations across services.
- Span timing, attributes, events, links, and status provide different diagnostic details.
- Metrics, traces, and logs answer different operational questions.
- Correlation improves investigation, but incomplete telemetry must be considered.
