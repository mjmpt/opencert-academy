---
id: otca-l-006
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-1.3
lang: en
title: Add application-specific OpenTelemetry instrumentation
summary: Create useful spans and measurements around application operations while preserving context and data boundaries.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/concepts/instrumentation/
  title: Instrumentation (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Code-based solutions
  - Zero-code solutions
- url: https://opentelemetry.io/docs/concepts/instrumentation/libraries/
  title: Instrumentation libraries (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - OpenTelemetry API
  - Instrumentation libraries
- url: https://opentelemetry.io/docs/concepts/instrumentation/zero-code/
  title: Zero-code instrumentation (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - manual instrumentation
  - automatic instrumentation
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
A payment platform already has automatic spans for HTTP requests and database calls. During an incident, the support team cannot tell whether a slow request waited for a fraud check, a payment authorization, or a retry. The service team needs application-specific spans and a bounded metric that clarify the path without recording payment credentials or changing transaction decisions.
:::

## What you need to know

### Start with an operational question

Manual instrumentation is most useful when it answers a question that existing framework telemetry cannot answer. A span should represent a meaningful operation with a start and end, such as evaluating a fraud decision or reserving inventory. It should not be added merely because a function exists. Too many tiny spans increase volume and make traces difficult to read. A span around a stable operation boundary gives operators a useful duration and a place for carefully chosen attributes or events.

A trace is a connected view of work. The current context carries the active span and other cross-cutting values through the execution path. When application code starts a child span using that context, a backend can show the parent-child relation. Starting a span without the active context can create a separate trace or an incorrect root. In asynchronous work, use the language API's context propagation mechanisms instead of assuming thread-local state follows every callback or task.

### Span names, attributes, and events

Choose span names that describe operation type rather than a unique request value. A name such as `payment.authorize` is more useful than `payment.authorize.customer-98217`. Put stable details in attributes only when they help an operational question. Keep values low-cardinality where possible. Unique IDs, raw URLs with user data, and free-form exception messages can create large indexes or expose sensitive information.

Span attributes describe the operation or its environment. Events record a point-in-time occurrence within a span. Status communicates whether the operation completed successfully or encountered an error. Use these fields consistently. Do not mark an expected business result such as a declined card as a technical error by default. The application may have completed that decision correctly. Define the distinction between business outcomes and infrastructure failures with the service owners.

### Metrics complement traces

Metrics aggregate measurements and support fleet-level questions, such as whether authorization latency is rising across many requests. A counter records accumulating events, while a histogram records observations in configurable measurement ranges supported by the SDK and backend. An up-down counter is suitable when a value can increase and decrease, such as active work. Select an instrument based on the behavior of the quantity, not only on its name.

Metric attributes form time-series dimensions. Avoid values that create a new series for every request, such as account IDs or trace IDs. A bounded `result` attribute with values from an approved set may support a useful breakdown. Record units and descriptions so maintainers understand the measurement. The metric should complement a trace: the metric identifies a broad symptom, while sampled traces provide detailed examples of individual operations.

### API, SDK, and ownership

The OpenTelemetry API is the instrumentation surface used by application code and libraries. The SDK implements recording and processing behavior for an application. An application can configure providers, processors, readers, and exporters through its SDK. Keeping these concerns separate lets code record telemetry while deployment owners select the destination and processing policy. A library should not silently initialize or replace a process-wide SDK because that can conflict with the host application's configuration.

Use the language-specific API and SDK documentation for exact method signatures. Names differ across languages, and pseudocode must not be copied as compilable source. The sequence is stable: obtain a tracer or meter from the configured provider, create an operation measurement, set only approved metadata, and end or record it. If no SDK is installed, an API implementation may be a no-op, so code can compile while producing no exported data. Verify initialization and export separately.

### Choosing a signal for the question

| Operational question | Useful signal | Reason |
|---|---|---|
| How many authorization attempts failed this minute? | Counter with bounded result category | Aggregates event volume over time |
| What is the latency distribution across all requests? | Histogram | Preserves a distribution summary for aggregation |
| Which step made one request slow? | Trace with operation spans | Shows timing and relationships for an individual path |
| What did the application log at the failure point? | Structured log correlated with trace context | Preserves event detail and supports navigation from a trace |

## How it works in practice

Begin with an instrumentation design note. State the incident question, the operation boundary, the signal, the proposed attributes, and the data that must never be collected. For the payment case, define a span named `payment.authorize` and a counter named `payment.authorization.attempts`. Use a small result set such as `approved`, `declined`, and `error`. Do not attach account numbers, card data, tokens, or a trace ID as a metric dimension.

A language-neutral outline is:

```text
parent = current_context()
span = tracer.start_span("payment.authorize", parent)
try:
    result = authorization_client.authorize(request)
    span.set_attribute("payment.result", approved_or_declined(result))
    attempts.add(1, {"payment.result": approved_or_declined(result)})
    return result
catch transport_error:
    span.record_exception(transport_error)
    span.set_status(ERROR)
    attempts.add(1, {"payment.result": "error"})
    raise
finally:
    span.end()
```

This outline expresses lifecycle intent, not a language-specific API signature. The original exception remains visible to application logic because the catch block re-raises it. Ending the span in a finally-style path ensures that both success and failure have a duration. The code records a business result separately from a transport error. Review the exact SDK behavior for exception recording, status, and context in the chosen language before implementation.

Test with a local or staging exporter first. Send one approved test request and one controlled failure using a safe test dependency. Confirm the spans are children of the HTTP server span, have expected names, and end in both paths. Check the attributes against the privacy review. Confirm the counter increments once per attempt and that all result values come from the approved set. If traces are absent, verify that the SDK provider is registered, the exporter is configured, and the request path actually invokes the instrumented code.

Then use a controlled load test to check whether the new instrumentation creates excessive telemetry or measurably changes service behavior. Compare telemetry volume and process health before and after the change. Review both sampled and unsampled behavior because trace sampling can affect which span records are exported. Metrics can still provide aggregate counts while individual traces are sampled, depending on the SDK and pipeline configuration. Do not use a trace count as an exact request count unless the sampling and export design makes that interpretation valid.

For deployment, roll out to one instance or a small service group, compare the new measurements with the existing dashboards, then expand. Keep the change reversible through the established deployment configuration. If data unexpectedly contains a secret, disable or filter the affected telemetry, follow incident procedures, and remove the unsafe attribute at its source. A Collector transform can be a useful additional control, but it is not a reason to knowingly emit sensitive data from the application.

:::predict A span appears in application code but nothing reaches the staging backend. Which distinct configuration boundary should you inspect before changing the span attributes?
Verify that the SDK provider, processing or reader path, and exporter are configured and registered. Successful API calls alone do not prove export.
:::

### Worked case: add one useful operation measurement

A notification service has a dashboard for delivery attempts but cannot explain why a small set of messages take several seconds. The team considers adding a span around the queue client, a counter for every message identifier, or a histogram for delivery duration. A quick trace review shows the queue call is short and the delay occurs in the provider submission operation. The first candidate would measure the wrong boundary, and a counter dimension containing message IDs would create a distinct series for individual messages.

The team defines the question as “How long does provider submission take, and how often does it return an approved outcome or a technical failure?” They add a stable span around submission and a duration histogram with a bounded provider result category. The active request context is passed so the span remains a child of the message processing trace. The span name describes the operation rather than embedding a destination address. The result attribute uses a small reviewed set; message content, address, token, and exception text are excluded.

In staging, one successful submission and one controlled timeout are exercised. Both spans end, the failure span records an error status according to the chosen language SDK behavior, and the histogram records one observation for each attempt. The exception still reaches the retry handler. The team verifies that no provider credential appears in exported attributes and that the SDK is actually initialized. This separates instrumentation API usage from export configuration: code can compile and create measurements while no configured SDK sends them anywhere.

The rollout starts on a small instance group. Engineers compare the new duration distribution with existing queue age and delivery outcome measures. If the span count rises but user-visible completion does not change, the new data may be describing activity without improving the operational decision. If the histogram shows a tail, traces can help inspect individual examples, subject to sampling. The team keeps the change reversible and records the approved attribute set so later contributors do not add high-cardinality fields casually.

```oca-lab
{
  "id": "otca-branch-006",
  "type": "branch",
  "title": "Find a missing custom span",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A manual span is present in code but absent from the staging backend. What should be verified first?",
      "choices": [
        {
          "label": "Verify SDK provider registration and the configured processing or reader and exporter path.",
          "next": "second",
          "outcome": "The evidence is narrowed to the relevant operation and configuration boundary.",
          "verdict": "best",
          "explain": "This check tests the leading distinction without assigning an unsupported cause."
        },
        {
          "label": "Add a unique request identifier to every metric and wait for a new series.",
          "outcome": "The original evidence remains ambiguous and the investigation gains risk or noise.",
          "verdict": "avoid",
          "explain": "This action either changes several variables or mistakes a signal boundary for end-to-end proof."
        }
      ]
    },
    "second": {
      "prompt": "The provider and exporter are configured, but no span is exported. What is the best next check?",
      "choices": [
        {
          "label": "Rename the span repeatedly because naming controls whether it is exported.",
          "outcome": "The conclusion is not supported by the available evidence.",
          "verdict": "avoid",
          "explain": "Duration location, mismatched operation outcomes, and span naming each have limits that this choice ignores."
        },
        {
          "label": "Confirm the instrumented code path runs, then inspect sampling, processor or reader behavior, and exporter diagnostics.",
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
- **Starting a span without the active context.** Pass or propagate the current context so the operation stays in its request trace.
- **Using unique values in span names or metric attributes.** Keep names stable and dimensions bounded to control volume and protect identifiers.
- **Recording every function call.** Instrument meaningful operations tied to an operational question.
- **Treating a valid business outcome as an exception.** Define business results separately from technical failures.
- **Assuming API calls guarantee export.** Check that an SDK provider, processor or reader, and exporter are configured for the application.
- **Treating pseudocode as a language reference.** Consult the official API for the runtime and test both completion paths.
:::

:::exam-lens Exam focus
- Explain how application instrumentation adds business-specific telemetry beyond automatic integrations.
- Identify the importance of ending spans and preserving parent context.
- Select counters, histograms, traces, and logs according to the operational question.
- Distinguish the OpenTelemetry API from the SDK implementation and export configuration.
- Recognize cardinality and sensitive-data risks in attributes and metric dimensions.
:::

## Summary

- Add manual instrumentation at meaningful operation boundaries that answer a defined diagnostic question.
- Use context to preserve trace relationships and ensure spans end on success and failure.
- Use metrics for aggregate patterns and traces for the path of individual operations.
- Keep names stable, metric dimensions bounded, and sensitive data out of telemetry.
- Verify API usage, SDK initialization, export, and rollback as separate parts of the rollout.
