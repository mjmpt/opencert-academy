---
id: otca-l-007
exam: cncf-otca
objective_ids:
- cncf-otca-1.4
lang: en
title: Trace a service outcome across telemetry signals
summary: Correlate traces, metrics, and logs to explain a user-visible failure and choose a defensible operational
  response.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/concepts/observability-primer/
  title: Observability primer (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Observability lets you understand a system from the outside
  - A span represents a single unit of work or operation
- url: https://opentelemetry.io/docs/concepts/signals/
  title: Signals (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - traces
  - metrics
  - logs
- url: https://opentelemetry.io/docs/concepts/observability-primer/#reliability-and-metrics
  title: Reliability and metrics (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Metrics are aggregations over a period of time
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
A regional online pharmacy receives reports that some prescription orders remain in “processing” for several minutes. The API dashboard shows a normal request rate and no broad outage. The on-call engineer needs to determine whether the delay is in the order API, payment service, or database, then explain the finding to the incident lead without treating one graph as proof.
:::

## What you need to know

### Analyze the question before choosing a signal

Analysis starts with a question that can be answered from observable evidence. “Is the service healthy?” is too broad to guide a search. “Which operation consumed the added time for orders that stayed in processing?” narrows the investigation to a user outcome, a time window, and a request population. Record when reports began, which region and operation are affected, and what the user sees. A clear question prevents an engineer from collecting unrelated dashboards until one appears convincing.

OpenTelemetry describes observability as understanding a system from its external behavior and using telemetry to investigate questions about it. That does not mean telemetry proves every cause. Instrumentation has gaps, sampling can omit requests, clocks can differ, and a backend may aggregate data in ways that hide a small failing subset. Treat each signal as evidence with a scope. Check whether its time range and population match the incident before drawing a conclusion.

### Use signals for complementary views

A metric aggregates numeric measurements over time. Request rate, error rate, and duration distributions help establish whether the incident is broad, when it began, and whether it is getting worse. Aggregation makes metrics efficient for trends, but an average can hide a slow tail. Compare percentiles or buckets if the instrumentation and backend expose them. A metric usually cannot identify the exact dependency call for one delayed order.

A trace represents one request’s path through operations and services. A span is a unit of work in that trace. Parent and child relationships show which operation called another, while span timing helps locate where elapsed time accumulated. Trace data is useful for a representative slow order, but one trace is not a frequency estimate. Inspect several affected examples and compare them with successful requests.

A log is a timestamped event or message. It can contain a detailed error, state transition, or business operation result. An isolated log line may not say which request produced it. Correlate logs with trace and span identifiers when available, and do not assume that matching timestamps alone establish causation in a busy system. Resource attributes identify the emitting service or deployment; span attributes describe the operation. Their distinct roles help you avoid confusing “which service emitted this?” with “what happened in this operation?”

### Read outcomes, not just component status

An HTTP endpoint returning success does not guarantee that the user’s goal completed. The pharmacy API could acknowledge an order before downstream processing finishes. An operational measure should reflect the behavior users rely on, such as the share of orders reaching the accepted state within the expected interval. Pair that outcome measure with diagnostic indicators. The outcome shows impact; traces and logs help locate a contributing operation.

Keep observations separate from hypotheses. “The payment span took 2.8 seconds in 18 sampled delayed traces” is an observation. “The payment provider caused the incident” is a hypothesis that needs more evidence, such as errors, provider status, or a controlled comparison. A trace can show time spent waiting on a call, but it does not by itself reveal why the remote system was slow. This distinction makes an incident update accurate and useful.

### Compare evidence by purpose

| Evidence | Best question | Main limitation |
|---|---|---|
| Metric time series | When and how widely did behavior change? | Aggregation can hide individual paths and tail behavior. |
| Trace | Where did this request spend time or fail? | A sample may not represent all affected traffic. |
| Log event | What state change, error, or detail was recorded? | It may lack request context when not correlated. |
| User outcome measure | Did the service deliver the expected result? | It identifies impact, not necessarily the technical cause. |

## How it works in practice

The engineer starts with a ten-minute incident window and filters the pharmacy order service metric by region and operation. The request volume is stable, but the high-percentile duration rises and the order completion indicator falls. This pairing shows that a subset of requests is slow and that the delay affects the business result. The engineer avoids claiming a total outage because most orders still complete.

Next, the engineer opens several traces associated with orders that exceeded the expected interval. The root span is the incoming order request. Its child spans show a short validation operation, a payment authorization call, and a database write. In affected examples, payment authorization occupies most of the elapsed time. Successful examples have a much shorter payment span. This comparison supports the statement that the delay is concentrated around the payment call, while leaving open whether the cause is local queuing, network delay, or the remote provider.

The engineer follows the trace identifier into structured logs. A subset includes a timeout event and a retry state. The trace and log together explain why an order remained in processing: the request waited on authorization and then entered retry handling. The engineer checks whether errors cluster in the same region and deployment before proposing a mitigation. If only one deployment shows the pattern, a recent rollout is a reasonable lead. If every deployment is affected, a shared dependency or network path deserves attention.

An incident note should preserve the measured scope and uncertainty. For example:

```text
Impact: order completion is delayed for a subset of requests in region-a.
Evidence: completion indicator declined after 14:05 UTC; high-percentile API
duration rose in the same interval. Sampled delayed traces spend most elapsed
time in payment authorization. Correlated logs show timeout and retry events.
Next check: compare provider response timing and deployment versions.
```

This note separates confirmed user impact from a technical lead. It also suggests the next evidence that could distinguish local queueing from a remote delay. If the provider confirms normal response times, inspect connection pools, retry policy, and network metrics. If the provider reports higher-than-usual response times, the team can consider a controlled fallback or queueing strategy, subject to the pharmacy’s correctness and compliance requirements.

The result is an operational decision, not merely a chart description. The incident lead may pause a rollout, route traffic to a healthy region, or keep the current service while gathering evidence. Choose a response based on impact, reversibility, and the risk of losing or duplicating orders. Before and after any change, compare the same user outcome measure and ensure that trace volume or sampling settings have not changed in a way that creates a false improvement.

:::predict Queue depth rises, completed worker duration remains stable, and the completion measure falls. Which explanation is best supported so far, and what should you inspect next?
The evidence favors delay before worker execution over slower work once started. Check worker availability and scheduling evidence, then validate the user outcome after a controlled mitigation.
:::

### Worked case: explain a delayed customer outcome

A support team reports that file exports remain queued for several minutes. The worker request metric looks healthy, and a separate error panel shows no sharp rise. The incident engineer considers three explanations: workers are saturated, object storage is slow, or the export completion event is not being recorded. The question is whether affected exports are delayed in processing or merely absent from the completion view.

The engineer compares the user-facing completion measure with queue depth and worker duration for the affected region. Completion falls while queue depth rises, but the worker duration distribution for completed work remains stable. That weakens the claim that each export operation became slower. Several traces show short worker spans followed by a gap before a storage operation begins. This points toward scheduling or queue wait, but sampled traces cannot establish how common the gap is. A correlated log records that the worker accepted the job, while a later event marks the export complete. The event identifiers match the trace context for the examined sample.

The team checks worker availability and finds fewer ready workers after a capacity change. Storage spans that do occur have normal durations. They restore the previous worker capacity in one region and watch the same completion measure and queue depth. Completion begins recovering and the queue shrinks. The evidence supports reduced worker availability as the immediate operational cause. It does not prove why the capacity change reduced readiness, so that remains a follow-up investigation. The incident note separates observed timing, controlled response, and unresolved mechanism.

This case illustrates why a healthy component panel can coexist with a poor user outcome. A request can be accepted without finishing, and a trace can show only the portions that were instrumented and sampled. Use the user outcome to establish impact, metrics to establish scope, traces to inspect a path, and logs to verify state transitions. After the mitigation, confirm that the completion event population and the telemetry configuration did not change. Otherwise, an apparent recovery could come from a reporting change rather than service behavior.

:::warning Common pitfalls
- **Treating a single trace as representative.** Inspect multiple affected requests and a healthy comparison before generalizing.
- **Using average duration alone.** Averages can conceal a slow subset; inspect distributions and user outcome measures.
- **Calling a slow child span the root cause.** It locates elapsed time, but additional evidence is needed to explain why it was slow.
- **Correlating only by wall-clock time.** Prefer trace and span identifiers because busy services emit many concurrent events.
- **Equating HTTP success with user success.** Measure the completion state the user needs, including asynchronous work.
- **Ignoring instrumentation coverage.** Missing spans or logs can mean a blind spot, not that an operation did not occur.
:::

:::exam-lens Exam focus
- Choose metrics to understand the trend and extent of a change, then use traces to inspect an individual request path.
- Use correlated logs to add event detail while checking that they belong to the relevant request.
- Distinguish a measured outcome from a hypothesis about its cause.
- Recognize sampling, aggregation, and missing instrumentation as limits on an analysis.
:::

## Summary

- Start analysis with a user-centered question and a defined time window.
- Metrics establish trends and scope, traces expose request paths, and logs add event detail.
- Compare affected traces with successful examples before generalizing.
- State what telemetry demonstrates separately from what remains a causal hypothesis.
- Confirm whether the user’s expected outcome completed, even when an endpoint returned success.
