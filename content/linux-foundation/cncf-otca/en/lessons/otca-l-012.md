---
id: otca-l-012
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-2.2
lang: en
title: Extending existing libraries through OpenTelemetry APIs
summary: Bridge existing logging and application libraries into OpenTelemetry while preserving ownership boundaries
  and stable instrumentation interfaces.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/specs/otel/logs/api/
  title: Logs API (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - log appenders
  - LoggerProvider
- url: https://opentelemetry.io/docs/specs/otel/trace/api/
  title: Tracing API (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - TracerProvider
  - instrumentation scope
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
A regional hospital group is standardizing telemetry across a patient scheduling platform. The platform already uses a mature logging framework and several vendor-neutral database libraries. Replacing those libraries would delay the rollout, while sending raw log lines directly to a new backend would lose trace correlation and create a second configuration system.
:::

## What you need to know

### Extension points preserve existing application code

OpenTelemetry is designed to work with instrumentation libraries and existing application components. A bridge or appender can translate events from a logging framework into OpenTelemetry `LogRecord` data. A logging library can therefore retain its established call sites while an adapter forwards records through an OpenTelemetry logger and its configured SDK pipeline. The logs API documentation specifically describes log appenders as a use of the API.

The extension point matters because mature systems rarely replace every dependency at once. A bridge lets an operations team add common resource attributes, export policy, and correlation behavior at the telemetry boundary. It does not automatically make every legacy field useful or safe. The team must decide how severity, timestamps, body, attributes, and exception details map to the OpenTelemetry log data model. It must also decide whether the existing appender remains active. Leaving both the old and new destinations enabled can duplicate records.

### Instrumentation libraries should remain reusable

An instrumentation library can obtain API instruments from a provider and emit spans or measurements for its operations. It should not force a particular exporter or backend on the consuming application. This separation lets the application choose a supported SDK configuration for its deployment and lets the instrumentation library focus on describing useful operations.

Instrumentation scope identifies the library or component producing telemetry. Resource attributes identify the service or process. A database client instrumentation scope might identify the package and version; the resource can identify `service.name=scheduling-api` and the environment. This separation is useful when the same library runs in several services. Operators can compare service behavior without losing the source of the instrumentation.

### Correlation requires context, not string matching

Logs can carry trace context so a backend can associate a record with the active trace and span. A bridge should use the supported context integration in its language and framework. It should not try to infer trace identifiers from message text or attach the last observed trace to every log. That could associate unrelated records, especially with concurrent requests.

Context propagation and log correlation are related but distinct. Propagation moves context across process boundaries. Correlation records the relevant trace and span identifiers with a log emitted while that context is active. If the framework adapter does not observe the active context, log export may still succeed while trace navigation remains unavailable. Test correlation under concurrent requests, not only in a single-threaded local example.

### Keep the compatibility boundary explicit

Bridges introduce a mapping boundary. An old logging framework may expose custom levels, structured key-value pairs, or exception fields that do not map one-to-one to OpenTelemetry fields. Document the mapping and test representative records. Prefer stable semantic attributes where applicable, and avoid turning unbounded values such as user IDs or request bodies into metric dimensions. Logs can also contain sensitive information, so apply redaction before records leave the process.

The OpenTelemetry API does not promise that a bridge is installed, that an SDK is active, or that a backend has accepted a record. Those are deployment and pipeline concerns. An application can compose an API bridge with the SDK logger provider, processors, and exporter. If the provider is absent or configured for no-op behavior, code can call the API without observable exported output. Operational checks must follow the record through each layer.

| Approach | What it preserves | Main operational check |
|---|---|---|
| Existing logger plus OTel appender | Existing logging call sites | Confirm one intended destination and field mapping |
| Direct OpenTelemetry logging API | Explicit OTel log fields in application code | Confirm context and SDK provider are active |
| Vendor-specific logging agent | Agent-managed collection path | Confirm supported compatibility and duplicate suppression |
| Replacing the logging framework | A new framework contract | Plan application changes and migration coverage |

## How it works in practice

The hospital team starts with a staging service and a single request flow. It configures the approved OpenTelemetry SDK logger provider in the process startup module. The existing logging framework receives an OpenTelemetry appender that translates records to the API. Resource identity is set once for the service, while the instrumentation scope identifies the bridge or library that emitted the record.

For a scheduling request, the framework logs a structured event while the request context is active. The appender maps the event's severity, message body, and approved attributes. If trace context is available through the supported integration, the record includes the active trace association. The exporter then sends it through the configured pipeline. The bridge should not create a new provider for every log event.

The team tests one success event and one handled exception. It verifies severity mapping, timestamp behavior, the intended resource, and the instrumentation scope. It checks that trace and span identifiers match the request's trace, and that concurrent requests do not cross-associate records. It confirms the legacy appender no longer sends the same event to an obsolete destination. Finally, it checks that a deliberately sensitive field is removed before export.

Use a migration checklist rather than changing every service simultaneously:

```text
1. Inventory active logging appenders and destinations.
2. Define field and severity mappings for the bridge.
3. Configure the SDK provider and approved exporter at startup.
4. Verify resource identity and instrumentation scope separately.
5. Test trace correlation with concurrent requests.
6. Confirm redaction, delivery, and duplicate handling in staging.
7. Roll out by service and monitor missing or repeated records.
```

If the records appear in the backend but lack trace links, inspect context integration and the appender's access to the active context. If no records arrive, check whether the bridge is attached, whether an SDK provider is registered, whether the pipeline is enabled, and whether export errors are reported. Do not solve every symptom by changing the application logger. Each layer has a separate responsibility.

:::predict A database library already uses OpenTelemetry API calls, but a service team wants to add useful database operation attributes without forking the library. What is the safer extension point?
Add instrumentation around the existing library boundary or use an appropriate instrumentation library. Keep the existing code reusable and avoid a fork that couples application changes to the dependency.
:::

:::warning Common pitfalls
- **Replacing a mature framework before testing a bridge.** A bridge can preserve call sites while a staged migration proceeds.
- **Running both old and new appenders unknowingly.** Inventory destinations and detect duplicate events.
- **Putting service identity in instrumentation scope.** Use resource attributes for the service and scope for the emitting library.
- **Associating logs by parsing message text.** Use supported context integration for trace correlation.
- **Assuming successful API calls prove backend delivery.** Check provider, pipeline, exporter, and backend independently.
- **Forwarding every legacy field unchanged.** Review sensitive fields and field cardinality before export.
:::

:::exam-lens Exam focus
- Identify API bridges as extension points for existing logging libraries.
- Explain how a provider supplies API instruments to instrumentation code.
- Distinguish the responsibility of an appender from that of an SDK exporter.
- Separate resource attributes and instrumentation scope metadata.
- Diagnose why a log can be emitted without being correlated or exported.
:::

## Summary

- OpenTelemetry APIs allow existing libraries to integrate without selecting a backend.
- Logging appenders can bridge established frameworks to the OpenTelemetry logs API.
- The application owns SDK and exporter composition; libraries use API instruments.
- Context integration is needed for reliable log and trace correlation.
- Verify mappings, duplicate handling, redaction, provider setup, and delivery in staging.
