---
id: otca-l-011
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-2.2
lang: en
title: Composing providers for application-wide telemetry
summary: Build one application-wide telemetry entry point from signal-specific providers, then control how libraries
  obtain instrumentation.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/specs/otel/trace/api/
  title: Tracing API (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - TracerProvider
  - Get a Tracer
- url: https://opentelemetry.io/docs/specs/otel/metrics/api/
  title: Metrics API (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - MeterProvider
  - Get a Meter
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
A regional online retailer has three Java services that each construct telemetry objects during startup. One service sends traces to the shared gateway, another records metrics only to a local console, and the third creates a tracer inside each request handler. The operations team needs consistent behavior and a safe way to add a second exporter during a migration.
:::

## What you need to know

### API and SDK are separate responsibilities

OpenTelemetry separates the API used by application and instrumentation code from the SDK that implements recording, processing, and export. Application code can depend on API types such as a `Tracer`, `Meter`, or `Logger`. A configured SDK supplies providers that return those instruments. This boundary lets library authors instrument operations without choosing a vendor backend or shipping an exporter configuration inside the library.

The provider is a composition point. A `TracerProvider` creates tracers, while a `MeterProvider` creates meters. The provider can be configured by the application owner, then passed to application components or installed as the process-wide provider where supported by the language. Each instrumentation library asks for its own instrumentation handle through the provider. The handle is identified with a scope name, commonly a library or component name, and may include a version. This metadata helps a backend distinguish telemetry emitted by different instrumentation packages.

### Composition keeps configuration at the application boundary

A service commonly assembles resources, processors, readers, exporters, and propagators around the relevant SDK provider. Those are SDK concerns. The application may create a trace provider with a batch processor and an OTLP exporter, and a meter provider with a periodic reader and an OTLP metric exporter. It can then expose only the API providers to business modules. The signal pipelines remain distinct because traces and metrics have different data models and processing needs.

This structure is composable because each layer has a narrow job. A library creates spans or instruments through the API. The provider controls which implementation the API resolves to. SDK pipeline components decide what is recorded and where it is exported. An exporter translates SDK data to a destination protocol or backend. Replacing an exporter should not require rewriting every library that uses the API, provided the application keeps the same instrumentation contract.

Providers also give a deliberate place for no-op behavior. If an application has not installed an SDK, API implementations can behave as no-op instruments, allowing instrumentation code to remain present without requiring a configured exporter. A no-op result is not proof that telemetry reached a backend. During rollout, verify provider installation and exported data separately.

### Instrumentation scope is not a resource

An instrumentation scope describes the code that emitted telemetry, such as a database client instrumentation package. A resource describes the entity producing telemetry, such as `service.name`, deployment environment, or host identity. These answer different questions: scope identifies the instrumentation source, while resource identifies the observed service or process. Setting a library name as `service.name` makes dashboards and service maps misleading.

Keep provider construction centralized. If every feature creates its own provider, it can create duplicated pipelines, inconsistent resource attributes, excess connections, and difficult shutdown behavior. A reusable library should usually request API instruments from the application's provider rather than own process-wide SDK setup. The application is the composition root because it knows deployment configuration, privacy requirements, and destinations.

## How it works in practice

The retailer begins by making one startup module responsible for the SDK. It constructs signal providers once, attaches a shared resource policy, configures exporters, and exposes the API handles to the service modules. The precise builder and shutdown method vary by language, so use the language SDK documentation for executable code. The structural flow is:

```text
process startup
  -> resource and SDK configuration
  -> TracerProvider -> trace processor -> trace exporter
  -> MeterProvider  -> metric reader -> metric exporter
  -> application and libraries receive API handles
request handling
  -> library obtains tracer by instrumentation scope
  -> tracer creates spans using the configured provider
```

For example, the service's database package should receive or look up a tracer named for that instrumentation package. It should not create a new exporter when a query starts. The HTTP client package uses a different scope name, while both scopes are served by the same configured trace provider. An operator can then filter telemetry by scope while retaining the same service resource.

Next, the team adds a second trace destination for a staged migration. It changes SDK composition in startup, perhaps by configuring an additional supported processor or routing layer. It does not patch every call to `Start` in application code. Before rollout, the team checks for duplicate delivery, exporter failure behavior, data retention rules, and whether both destinations receive the same resource identity. The OpenTelemetry API itself does not guarantee that any backend accepts or stores the data.

Finally, operators verify each boundary. Confirm the application installed the intended SDK provider. Confirm the instrumentation scope appears as expected. Inspect one exported span and one metric in a staging backend. Compare service identity attributes with deployment metadata. A missing signal may come from an API that resolved to no-op behavior, an SDK pipeline that is not enabled, an exporter connection problem, or backend filtering. These failures require different fixes.

| Component | Responsibility | Example decision |
|---|---|---|
| API instrument | Records telemetry through a stable interface | Which operation should create a span? |
| Provider | Supplies instruments to code | Which SDK implementation is active? |
| SDK pipeline | Processes and routes recorded data | Which processor or reader is configured? |
| Exporter | Sends data outside the process | Which supported protocol or destination is used? |
| Resource | Identifies the producing entity | Which service and environment emitted it? |
| Instrumentation scope | Identifies the emitting instrumentation | Which library created this span? |

:::predict A library creates spans after an application installs an SDK, but the application team wants to choose exporters and processors centrally. Which layer should own that composition?
The application configures and composes the SDK at its boundary. The reusable library can depend on the API and emit telemetry without choosing an application-specific exporter or processor.
:::

:::warning Common pitfalls
- **Creating providers in request handlers.** Build providers at process setup so requests share a controlled pipeline.
- **Putting `service.name` in the instrumentation scope.** Keep service identity on the resource and library identity on the scope.
- **Expecting an API call to export by itself.** Confirm an SDK and exporter pipeline are configured.
- **Making each library choose its backend.** Let the application compose SDK implementations and destinations.
- **Assuming traces and metrics share identical pipeline components.** Configure each signal according to its SDK model.
- **Treating a second exporter as a code-neutral change in every case.** Check processor ordering, duplicate delivery, failures, and privacy before rollout.
:::

:::exam-lens Exam focus
- Explain how providers connect API instruments to SDK implementations.
- Distinguish application instrumentation from SDK and exporter configuration.
- Describe why an application should compose providers centrally.
- Separate resource identity from instrumentation scope identity.
- Recognize that API instrumentation can exist without an active exporting SDK.
:::

## Summary

- API instruments let applications and libraries record telemetry without selecting a backend.
- Signal providers create the tracers, meters, or loggers used by instrumentation.
- The application composes SDK pipelines and exporters at startup.
- Resources describe the emitting entity; instrumentation scopes describe the emitting code.
- Verify provider setup, pipeline behavior, and backend receipt as separate steps.
