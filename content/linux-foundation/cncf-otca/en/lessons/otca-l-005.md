---
id: otca-l-005
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-1.3
lang: en
title: Choose an instrumentation path for a service
summary: Compare library instrumentation with zero-code instrumentation and plan a safe rollout.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/concepts/instrumentation/
  title: Instrumentation (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Code-based solutions via official APIs and SDKs for most languages
  - Zero-code solutions
- url: https://opentelemetry.io/docs/concepts/instrumentation/libraries/
  title: Instrumentation libraries (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Instrumentation libraries
  - OpenTelemetry API
- url: https://opentelemetry.io/docs/concepts/instrumentation/zero-code/
  title: Zero-code instrumentation (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Zero-code instrumentation
  - typically as an agent or agent-like installation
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
A regional payment company has eight Java services and a release freeze approaching. The operations team needs traces for the existing HTTP and database framework calls, while developers need to avoid modifying payment behavior during the freeze. They must choose a first instrumentation method, prove its coverage, and identify gaps before proposing code changes.
:::

## What you need to know

### Instrumentation and signals

Instrumentation is the mechanism that creates telemetry from software or infrastructure. It can observe existing framework activity, or application code can record business-specific events. OpenTelemetry provides APIs, SDKs, and integrations so the resulting data can use common signal formats. Instrumentation does not itself guarantee that data reaches a backend. The application or agent must be configured to produce and export data, and the receiving pipeline must accept it.

The main signals answer different operational questions. A trace represents work across operations and services. A span records an operation with timing, attributes, and possibly events and status. Metrics summarize measurements over time, such as request counts or latency distributions. Logs record timestamped events, often with severity and structured attributes. Correlation between these signals helps an operator move from a latency alert to a trace and then to a relevant log record. No signal is a substitute for the others.

### Code-based and zero-code choices

Code-based instrumentation uses an OpenTelemetry API in application code. It gives developers control over where spans begin, which attributes are recorded, and how domain-specific events are represented. It is the natural choice when a useful operation is invisible to framework instrumentation, such as a payment authorization decision or a retry loop. It requires code review, release coordination, and testing.

Zero-code instrumentation, sometimes called automatic instrumentation, uses an agent, library integration, or runtime mechanism to observe supported frameworks without adding telemetry calls throughout the business code. It can provide useful coverage quickly for inbound requests, supported client calls, and common framework operations. The exact coverage depends on the language, runtime, integration, and version. Do not infer universal coverage from one successful test service.

A useful rollout often combines the approaches. Begin with automatic instrumentation to establish a broad baseline. Then add focused API instrumentation where business operations need clearer boundaries or attributes. The API can also make libraries instrumented by different teams interoperable. An instrumentation library should normally use the OpenTelemetry API and leave SDK and exporter choices to the application owner. This separation lets library authors emit telemetry without forcing every application to use one vendor or exporter.

### Instrumentation scope and ownership

A service name and deployment environment describe the emitting service. Instrumentation scope identifies the component that produced a telemetry record, commonly including a name and optional version. These are different kinds of identity. For example, an HTTP framework integration and a custom checkout module may emit spans for the same service but have different scopes. Scope helps maintainers understand the source of telemetry and investigate changes after a library upgrade.

Decide who owns each part. Application developers own business meaning and safe attributes. The platform team owns deployment configuration, endpoint, credentials, and routing policy. Security reviewers define prohibited data such as card numbers, access tokens, or customer secrets. An agent can attach process or runtime details, but operators should still review resource attributes and environment variables before telemetry leaves the workload.

### Comparing the paths

| Path | Best initial use | Main strength | Main limitation |
|---|---|---|---|
| Zero-code agent or integration | Broad coverage of supported framework operations | Fast rollout with limited source changes | Framework coverage and attributes vary by integration |
| API calls in application code | Domain operations and deliberate boundaries | Precise meaning and selected attributes | Requires code changes and release testing |
| Instrumentation library | Reusable package behavior across applications | Shared instrumentation without choosing an exporter | Library must not unexpectedly own application SDK configuration |
| Exporter or Collector configuration | Delivery of already-created telemetry | Changes destination and transport behavior | Does not create missing application observations |

## How it works in practice

Treat the initial rollout as an observable change with a baseline and a rollback. First inventory each service's runtime, framework, deployment method, and current telemetry. Confirm the supported OpenTelemetry integration for the exact runtime and versions. Select one non-production instance with representative request paths. Keep the existing application behavior unchanged while enabling the agent and a controlled export destination.

Next, set a stable service identity and configure the exporter endpoint using the deployment's secret management. Do not put credentials in source code or include request bodies in diagnostic data. Use a staging Collector or approved endpoint. Confirm that the service starts, that the exporter connects, and that a harmless test request creates a trace with the expected service identity. Check whether a supported database call appears as a child span. A missing child span may indicate unsupported instrumentation, an uninstrumented client, disabled propagation, or a request path that never called the database.

Compare observed spans with an explicit coverage checklist. For each representative request, record which boundaries appear, whether parent-child relationships make sense, and which attributes are present. Check both success and failure paths. A trace with a server span but no downstream client span still provides value, but it does not prove complete coverage. Verify that sampling and filtering settings do not hide the low-volume test request. Avoid generating production traffic solely to test instrumentation.

The following deployment sketch is illustrative. Actual agent flags and environment variables vary by language and runtime, so use the corresponding official language guide rather than copying these names into production:

```text
service.name = checkout-api
service.environment = staging
exporter.endpoint = approved-collector.example:4317
instrumentation.mode = automatic
```

Once baseline coverage is stable, identify a missing business operation. Suppose an authorization spans a request but is hard to distinguish from adjacent validation. Add a narrow span around the authorization operation in code, with a low-risk result category such as `approved` or `declined`. Do not record the payment instrument, authorization token, or full customer identifier. Make sure the API instrumentation follows the active context so the new span remains attached to the request trace. Test both outcomes and verify that the added span does not change application control flow.

Roll out in stages. Record the deployment revision, configuration, expected service identity, and test request. Compare process resource use and application health against the baseline. If telemetry causes startup failures, excessive volume, or unexpected sensitive attributes, disable the instrumentation configuration through the normal rollback path and preserve the incident evidence. After the pilot, expand by service group and monitor export errors and volume. Instrumentation is production code even when an agent supplies most of it.

:::predict Automatic instrumentation shows incoming requests and database calls, but the slow interval is an opaque custom operation. Which next step best addresses the observed gap?
Check supported coverage and ownership, then add a narrow manual operation span if the custom boundary is absent. Avoid duplicating existing spans or instrumenting unrelated helper calls.
:::

### Worked case: choose instrumentation for an inherited service

A team adopts an older Java service that exposes request metrics through an existing agent, but it has no useful trace detail around a slow report-generation operation. The team considers adding manual spans, enabling more automatic instrumentation, or changing the service to emit only logs. The key constraint is that the service is maintained by another group and a broad code change would delay a scheduled reliability fix.

The team first checks what the current zero-code path already captures in a staging environment. Incoming server requests and database client calls appear, but the report builder is a custom operation and remains one opaque interval. A trace shows that database time is low while most duration sits inside that interval. This evidence supports adding a narrow manual span at the report boundary. It does not support instrumenting every helper method, which would add volume without improving the operational question. Existing automatic instrumentation stays in place for libraries it already covers.

The owners review who controls the SDK and exporter configuration. The application team owns deployment settings; the service library must not silently replace the process provider. They add the smallest code change that records a stable operation name and a bounded report type. They leave customer identifiers and document titles out of attributes. A staging comparison confirms that the span nests beneath the request span and that duration remains visible in both normal and controlled failure paths. They can now distinguish report-building time from database time without replacing the established agent configuration.

This decision is specific to the observed blind spot. If the existing agent already provided the needed operation boundary, manual instrumentation would duplicate data. If source changes were unavailable, a supported extension or configuration option might be appropriate, but its coverage would need verification. Compare options by signal coverage, operational ownership, privacy, compatibility, and rollback cost. Record what the selected path captures and what remains invisible, so responders do not infer that missing spans mean missing work.

:::warning Common pitfalls
- **Assuming automatic means complete.** Check framework coverage with representative request paths and list the operations that remain invisible.
- **Expecting an exporter to create spans.** An exporter transports recorded telemetry. It cannot infer an application operation that was never instrumented.
- **Adding business fields without review.** Treat span attributes as data leaving the process. Use approved, low-cardinality categories and exclude secrets and personal data.
- **Forcing an SDK from a reusable library.** A library should generally depend on the API and let the application configure its SDK and exporter.
- **Treating missing telemetry as proof of no activity.** Check sampling, integration support, initialization, propagation, and export health before concluding that a request did not occur.
- **Enabling every integration at once.** Pilot one representative workload, inspect data and overhead, then expand with a rollback plan.
:::

:::exam-lens Exam focus
- Distinguish automatic instrumentation from API calls made in application code.
- Select code-based instrumentation when domain-specific boundaries or attributes are needed.
- Explain why a reusable instrumentation library should not dictate the application's exporter.
- Identify the role of instrumentation scope and service identity.
- Recognize that producing telemetry and exporting it are separate responsibilities.
:::

## Summary

- Instrumentation creates telemetry; configuration and an export path are also needed to deliver it.
- Automatic instrumentation can establish framework coverage quickly, subject to runtime and integration support.
- API calls represent application-specific operations that generic integrations may not know.
- Instrumentation libraries can use the API while leaving SDK choices to application owners.
- Validate coverage, attributes, privacy, and overhead with a staged rollout.
