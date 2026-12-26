---
id: otca-l-023
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-3.4
lang: en
title: Assemble Collector pipelines by signal
summary: Route traces, metrics, and logs through explicitly enabled Collector components.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/collector/configuration/
  title: Collector configuration (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - After each pipeline component is configured you must enable it
  - receivers, processors, exporters and pipelines are defined through component identifiers
- url: https://opentelemetry.io/docs/collector/components/
  title: Collector components (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Each component has a specific role in the data pipeline
  - Connect two pipelines, acting as both exporter and receiver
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
A regional health service has moved its checkout API to containers. The platform team receives OTLP traces, metrics, and logs, but its first Collector configuration exports traces only. A change request asks for all three signals to reach the central gateway, while keeping a separate diagnostic path available during rollout.
:::

## What you need to know

### Components have distinct jobs

A Collector pipeline connects components that handle telemetry. A receiver accepts data from a source or protocol. A processor can inspect or modify data as it passes through. An exporter sends data to a destination. A connector joins pipelines and acts as an exporter on one side and a receiver on another. An extension adds Collector capabilities, such as a health check, but does not process telemetry in a pipeline.

These roles matter during fault isolation. If an OTLP receiver is not named in an enabled pipeline, configuring its listening protocol alone does not make that receiver part of a running data path. If an exporter is configured but omitted from a pipeline, telemetry will not be sent through it. Component configuration and pipeline activation are separate tasks.

### Pipelines are signal-specific

The `service.pipelines` section declares the active routes. Common pipeline keys are `traces`, `metrics`, and `logs`. Each pipeline lists receivers, processors, and exporters. The receiver accepts that pipeline's signal; processors run in the listed order; exporters receive the resulting telemetry. A component can be shared by multiple pipelines where supported and appropriate, but each pipeline is still an independently declared route.

A receiver such as `otlp` can accept multiple signal types. The configuration must still include a traces pipeline, a metrics pipeline, and a logs pipeline if all three are required. Do not infer signal delivery from the receiver's capabilities. Look at the service section and trace the path from receiver through processors to exporter for each signal.

### Component identifiers and distributions

Component identifiers use a type and may include a name, such as `otlp` or `otlp/edge`. The type selects the implementation, while a name distinguishes multiple instances of that type. For example, two OTLP receivers can use different endpoints and distinct identifiers. Pipeline references must match the configured identifiers exactly.

Collector distributions do not necessarily contain every component in the broader ecosystem. A configuration can be syntactically sensible yet fail at startup because the chosen binary lacks a referenced receiver, processor, exporter, connector, or extension. Confirm the components included in the deployed distribution before designing a route. This is especially important when examples use a contrib component but production runs a smaller distribution.

### Extensions are enabled separately

Extensions are declared in their own configuration section and enabled under `service.extensions`. A health-check extension is not a substitute for an exporter, and an extension does not become active just because its configuration block exists. Keep the extension list distinct from signal pipeline component lists. Bind diagnostic endpoints only where intended, and apply the deployment's network controls to them.

## How it works in practice

The health service receives OTLP over gRPC and HTTP. Its gateway accepts all three signals. The following excerpt shows the routing structure. It assumes the selected Collector distribution includes these components and that endpoint details match the deployment.

```yaml
receivers:
  otlp/checkout:
    protocols:
      grpc:
        endpoint: 127.0.0.1:4317
      http:
        endpoint: 127.0.0.1:4318

processors:
  batch/checkout: {}

exporters:
  otlp/gateway:
    endpoint: telemetry-gateway.internal:4317
    tls:
      insecure: false

service:
  pipelines:
    traces:
      receivers: [otlp/checkout]
      processors: [batch/checkout]
      exporters: [otlp/gateway]
    metrics:
      receivers: [otlp/checkout]
      processors: [batch/checkout]
      exporters: [otlp/gateway]
    logs:
      receivers: [otlp/checkout]
      processors: [batch/checkout]
      exporters: [otlp/gateway]
```

First, identify the ingress component identifier, `otlp/checkout`. The name is not cosmetic: every pipeline references that exact instance. Next, check each signal route. All three routes include the receiver, batch processor, and gateway exporter. If logs are absent from `service.pipelines`, they are not routed just because the receiver supports OTLP logs.

Second, check the processing order. The pipeline lists the processor between receiver and exporter. If more than one processor is present, the order in the list is the order in which the Collector passes data through them. Order can affect results: a filter placed before enrichment cannot use an attribute that the enrichment processor adds later.

Third, validate the actual assembled configuration with the Collector binary and environment used for deployment. Configuration validation can catch structural errors, but it does not prove that a network endpoint is reachable or that a backend accepts the data. A staged smoke test should verify each signal with a known test event and inspect receiver, processor, and exporter telemetry.

### Comparison table

| Component | Place in the path | Typical operational question |
|---|---|---|
| Receiver | Entry point | Is the protocol enabled and listening on the intended interface? |
| Processor | In-path handling | Is the data altered, filtered, or grouped in the intended order? |
| Exporter | Destination | Can the Collector authenticate and deliver to the backend? |
| Connector | Between pipelines | Is one pipeline's output deliberately consumed by another? |
| Extension | Collector capability | Is the feature enabled under the service section and safely reachable? |

A connector is useful when the output of one pipeline should become input to another, such as generating a derived signal. It is not required just to send the same received signal to a normal backend. Keep the topology simple until there is a concrete routing or conversion need.

### Review the complete route before rollout

During a change review, draw the intended path for each signal and compare it with the YAML. This catches omissions that are easy to miss in a long file. Record which listener accepts traffic, which processors run, and which exporter receives the result. If one exporter is shared across signals, confirm that it supports each signal and uses the expected endpoint and authentication settings. Do not rely on a comment or component name as evidence that a path is active.

A safe rollout also separates configuration correctness from service behavior. The Collector can start successfully while the remote destination rejects credentials or network traffic. Conversely, an exporter can be reachable while the pipeline reference is wrong. Test one signal at a time with controlled telemetry, then confirm receipt at the intended backend. Keep the rollback file with the same component identifiers as the deployed revision, so operators can compare changes without guessing which instance a route uses.

When a pipeline has several processors, write down the data dependency between them. For example, enrichment may add a region attribute that a later filter uses. Reversing those processors changes the filter's input and can change which records leave the Collector. Likewise, a batch processor groups records for export, but it does not route data to another signal. The component list describes execution order; it is not merely an unordered inventory.

### Route review: an apparently healthy receiver with missing logs

At a retail service gateway, application teams say traces and metrics appear in the backend but log records from the same deployment do not. Collector process health is green. The change ticket says the OTLP receiver was enabled for all signal types, so one early explanation is that the application is not sending logs. A second is that an exporter rejects the log payload. A third is that the Collector has no active logs route.

The operator checks sanitized application SDK diagnostics and sees log export attempts to the configured OTLP endpoint. On the Collector, receiver accepted-log counts rise during a controlled request, but the backend log-ingest count remains flat. Trace and metric pipeline counters advance normally. The configuration has a receiver that supports OTLP logs, and a configured exporter, but `service.pipelines` contains only `traces` and `metrics`. The declarations therefore do not create an active logs path. This is stronger evidence than the green process check or the comment claiming all signals are enabled.

The team adds an explicit logs pipeline referencing the same receiver and the intended exporter, then validates the assembled configuration against the deployed distribution. In staging, it sends one synthetic log record with a unique, non-sensitive marker. Collector pipeline counters and backend search both show the marker. It then removes the marker and checks that no debug exporter or temporary route remains. The incident is resolved by wiring the missing signal path, not by changing application retries or replacing the receiver. The ticket captures the exact pipeline reference and the two checks that prove both Collector routing and backend acceptance.

```oca-lab
{
  "id": "otca-l-023-signal-route-branch",
  "type": "branch",
  "start": "route-evidence",
  "nodes": {
    "route-evidence": {
      "prompt": "Synthetic logs reach the OTLP receiver, but backend log counts stay flat. Which check best identifies the next boundary?",
      "choices": [
        {
          "label": "Increase the application retry interval",
          "outcome": "This changes client timing without showing whether the Collector routes logs.",
          "verdict": "avoid",
          "explain": "Receiver counters already show arrival. Establish the configured route before changing client behavior."
        },
        {
          "label": "Inspect service.pipelines for a logs pipeline referencing the receiver and exporter",
          "next": "route-resolution",
          "outcome": "Correct. Receiver acceptance does not prove that a signal route is active.",
          "verdict": "best",
          "explain": "A pipeline declaration is required for the logs signal to traverse configured processors and exporter."
        }
      ]
    },
    "route-resolution": {
      "prompt": "The logs pipeline is absent, while traces and metrics pipelines are present. What is the strongest resolution check after adding it?",
      "choices": [
        {
          "label": "Validate configuration, then send a uniquely marked synthetic log and find it in backend search",
          "outcome": "Correct. This checks both route validity and final destination acceptance.",
          "verdict": "best",
          "explain": "A valid configuration and a backend-visible marker provide evidence at distinct boundaries."
        },
        {
          "label": "Treat a green Collector process check as proof of delivery",
          "outcome": "The process can be healthy while a signal pipeline is missing.",
          "verdict": "avoid",
          "explain": "Process health does not prove signal wiring or backend ingestion."
        }
      ]
    }
  },
  "title": "Follow logs through a Collector pipeline"
}
```

:::predict The receiver reports accepted logs and the backend has no new log records. What configuration evidence separates a missing pipeline from an exporter rejection?
Inspect `service.pipelines` for an explicit logs route referencing the receiver and exporter, then compare pipeline and exporter counters. Receiver support alone does not activate a signal route.
:::

:::warning Common pitfalls
- **Configuring a component but not enabling it.** Reference it from the correct `service` pipeline or extension list.
- **Assuming one pipeline covers every signal.** Declare each required signal route explicitly.
- **Using a component missing from the deployed distribution.** Check the binary's component inventory before release.
- **Typing a different identifier in the pipeline.** Match the configured type/name identifier exactly.
- **Treating a valid config as a delivery test.** Verify connectivity, credentials, and backend acceptance separately.
- **Putting extensions in pipeline lists.** Enable extensions through `service.extensions`, since they do not carry signal data.
:::

:::exam-lens Exam focus
- Identify the receiver, processor, exporter, connector, and extension roles.
- Trace each signal through its own service pipeline.
- Recognize that configured components require explicit activation.
- Explain why component availability depends on the Collector distribution.
:::

## Summary

- A Collector pipeline connects components into a signal route.
- Receivers accept data, processors handle it in order, and exporters deliver it.
- traces, metrics, and logs need explicit pipeline declarations when all are required.
- Component identifiers in pipeline references must match configured identifiers.
- Extensions are enabled under the service section outside signal pipelines.
- Configuration validation and delivery testing answer different questions.
