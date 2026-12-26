---
id: otca-l-020
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-3.1
lang: en
title: Configure and validate a Collector
summary: Assemble Collector components into signal-specific pipelines and validate configuration before rollout.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/collector/configuration/
  title: OpenTelemetry Collector configuration
  checked: '2026-12-13'
  expect:
  - To validate a configuration file, use the validate command
  - required components are not added by default
  - The service section is used to configure what components are enabled
- url: https://opentelemetry.io/docs/collector/architecture/
  title: OpenTelemetry Collector architecture
  checked: '2026-12-13'
  expect:
  - Each pipeline includes the following
  - Receivers, processors, and exporters used in a pipeline must support the particular data type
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
A software company is consolidating telemetry from a new checkout service. The Collector process starts, but no traces reach the observability backend after a configuration change. The change added an OTLP receiver and exporter, yet the service section contains no trace pipeline. You need to inspect component definitions, pipeline wiring, and validation before the next rollout.
:::

## What you need to know

### Configuration has component definitions and service wiring

Collector configuration describes components and how they are enabled. Component definitions appear under top-level sections such as `receivers`, `processors`, and `exporters`. The `service` section enables configured components and assembles them into pipelines. A component definition alone does not mean the Collector will use it. Conversely, a pipeline cannot use a component that is not configured in the relevant component section.

The service section can define pipelines for traces, metrics, and logs. A pipeline name starts with its signal type. A suffix can distinguish multiple pipelines for the same signal, such as `traces/checkout`. Pipeline names are local identifiers. The receivers, processors, and exporters listed in a pipeline must be configured and available in the Collector distribution.

### The data path is ordered

Receivers accept telemetry or collect it from a source. The Collector passes received data into each matching pipeline. Optional processors execute in the configured sequence. They can enrich, filter, batch, or otherwise transform data, depending on the processor. Exporters send the processed data to a destination. With multiple exporters, each receives a copy of each data element that reaches the export stage.

This order matters when troubleshooting. If data reaches the receiver but is filtered by a processor, the backend will not see it. If an exporter is configured but omitted from the pipeline, it receives nothing from that pipeline. If the receiver and pipeline signal types do not match, configuration loading reports an unsupported signal error. Understand the configured path before changing endpoint settings.

### Component availability and configuration providers

Collector distributions can contain different component sets. A valid-looking component name may fail if the executable does not include that receiver, processor, or exporter. Use the documentation for the actual distribution and version. Keep component configuration aligned with the binary that runs in each environment.

The Collector can read configuration from a file and supports other providers, including environment variables and HTTP or HTTPS URIs. It can also merge multiple configuration sources. Each source can be full or partial, but the merged configuration still has to include the required pieces. Required components are not silently supplied as defaults. When reviewing a multi-file setup, inspect the effective merged configuration, not just one fragment.

### Validation and safe change control

The Collector provides a `validate` command for checking a configuration. Validation is useful before deployment because it can catch structural and component problems. It cannot prove that a remote backend is reachable, that credentials are accepted, or that a real application emits the expected signal. Pair configuration validation with a controlled end-to-end check.

Treat configuration as a deployment artifact. Make a narrow change, validate it with the same Collector distribution that will run it, and record which file or providers were used. During rollout, observe startup errors, receiver activity, processor effects, exporter failures, and backend ingestion. Keep a working revision available for rollback. If configuration comes from remote or environment providers, preserve an audit trail of the resolved version without exposing secrets.

## How it works in practice

The checkout service sends trace data over OTLP HTTP. The Collector receives it, batches it, and forwards it to a central OTLP endpoint. Component names and fields must match the distribution's supported schemas, and the endpoint must match the backend deployment.

```yaml
receivers:
  otlp:
    protocols:
      http:
        endpoint: 127.0.0.1:4318

processors:
  batch:

exporters:
  otlp/central:
    endpoint: telemetry.internal:4317

service:
  pipelines:
    traces/checkout:
      receivers: [otlp]
      processors: [batch]
      exporters: [otlp/central]
```

The pipeline is explicitly a traces pipeline. The OTLP receiver is configured for HTTP and referenced by the pipeline. The batch processor is present in the processor section and then listed in the pipeline. The exporter is configured and listed as the destination. If the service section is missing, the Collector has no pipeline that connects these pieces.

For a local file, an operator can validate the configuration with the documented command:

```shell
otelcol validate --config=collector.yaml
```

Use the command for the installed Collector executable and its distribution. If the deployment uses multiple `--config` arguments or providers, validate the same assembled configuration path that production will use. A successful validation addresses configuration acceptance. Follow it by launching the Collector in a test environment and sending a controlled trace from the checkout service or a test client. Confirm receipt at the backend and check that the expected resource and span attributes survived processing.

For a missing-data incident, work from both ends of the pipeline. First verify the application is configured to export the correct signal and uses an endpoint reachable from its runtime. Next confirm that the receiver listens on that address and protocol. Check Collector startup logs for a pipeline or component loading error. Confirm the pipeline signal name, receiver, processor sequence, and exporter list. Then review processor rules that might drop records and exporter errors such as authentication or connectivity failures. Finally check backend ingestion and filtering.

Do not broaden receiver exposure as a quick diagnostic unless the security design permits it. A listener bound to all interfaces can accept connections beyond the local host, depending on networking and firewall policy. Prefer a scoped, approved test path and restore intended access controls after diagnosis. Keep credentials in the deployment's secret mechanism rather than in a shared configuration sample.

## Comparison

| Configuration area | Declares | Does not establish by itself |
| --- | --- | --- |
| `receivers` | How telemetry enters or is collected | That a pipeline uses the receiver |
| `processors` | Processing component settings | That the processor runs in a pipeline |
| `exporters` | Destination component settings | That any data is routed to it |
| `service.pipelines` | Signal-specific component flow | That endpoints, credentials, or remote systems work |

### Incident review: configuration accepted, no trace delivery

A checkout Collector restart succeeds after a change, yet the backend receives no new traces. The ticket says the receiver and exporter were added to the file. The operator keeps the last known working revision and compares the effective configuration, not just the edited fragment. Three explanations are plausible: the service pipeline does not connect the components, the endpoint is unreachable, or a processor removes the data. A successful process start narrows the problem but does not prove a complete telemetry path.

The component sections contain an OTLP receiver and an exporter named `otlp/central`. The service section defines a metrics pipeline but no traces pipeline. This is the first concrete mismatch because the ticket concerns traces. The operator adds a trace pipeline that references the configured receiver, the intended processor, and the exporter, then runs the Collector's documented validation command with the same binary and configuration providers used by the deployment. Validation succeeds. That result supports structural acceptance; it does not establish backend reachability or ingestion.

The first competing explanation, an invalid endpoint, remains possible. The operator checks the Collector's exporter errors and backend arrival records during a controlled request. The backend endpoint is reachable and reports an accepted trace after the pipeline is wired. The second competing explanation is filtering. The processor configuration contains no rule that drops the test service, and a temporary canary path with the processor enabled exports the representative trace. This does not justify removing the processor globally; it shows that this specific test is not excluded by its current conditions.

A later review finds that production merges a base file with an environment-specific fragment. The fragment overrides the exporter endpoint for one region. The local single-file validation had checked only the base file, so it could not catch the effective production target. The team validates the same provider set used in deployment and captures the resolved, non-secret configuration identity. It then rolls the corrected regional configuration to a canary and confirms a trace at the intended backend before expanding.

The resolution keeps the distinction among declaration, wiring, and operation clear. A component definition declares settings. A service pipeline enables and connects components for a signal. Validation checks configuration acceptance for the chosen distribution. A controlled trace checks actual delivery. These are four separate pieces of evidence, and none should be substituted for another. When multiple exporters are listed, each receives data reaching that stage, so an accidental extra exporter can duplicate telemetry or expose it to an unintended destination. Review the full effective pipeline before adding another destination.

The change record includes the configuration source list, binary distribution, validation result, canary trace ID, receiver and exporter observations, and rollback reference. It excludes credentials and resolved secret values. If an endpoint is supplied through environment variables, the record names the variable source without printing its secret content. This gives another operator enough information to reproduce the check while keeping sensitive values out of a ticket.

:::predict Validation succeeds, but no trace appears. The effective deployment merges two config sources, and the local check used only the base file. What is the next diagnostic action?
Validate the same merged provider set and binary used in deployment, then send a controlled trace and inspect exporter errors and backend arrival. A successful base-file validation cannot establish the effective endpoint or pipeline. Keep processor filtering as a separate hypothesis and inspect its rules against the test resource.
:::

```oca-lab
{
  "id": "otca-l-020-effective-config-branch",
  "type": "branch",
  "title": "Validate the deployed trace pipeline",
  "prompt": "Use the effective configuration and delivery evidence to locate why a valid Collector has no incoming traces.",
  "start": "pipeline",
  "nodes": {
    "pipeline": {
      "prompt": "The receiver and exporter are defined, but the service section contains only a metrics pipeline. The incident concerns traces. What change should be evaluated?",
      "choices": [
        {
          "label": "Add a traces pipeline that references configured trace-capable components, then validate with the deployed Collector distribution.",
          "next": "providers",
          "verdict": "best",
          "outcome": "Trace routing is explicitly wired and checked",
          "explain": "Definitions alone do not enable a component. A signal-specific pipeline must connect the receiver, optional processors, and exporter."
        },
        {
          "label": "Change the exporter endpoint first because every missing signal is an endpoint failure.",
          "verdict": "avoid",
          "outcome": "The missing pipeline remains",
          "explain": "The current service configuration has no trace route. Endpoint investigation follows once the relevant pipeline exists."
        }
      ]
    },
    "providers": {
      "prompt": "Single-file validation succeeds, but deployment merges a regional fragment that overrides the endpoint. What is the next verification?",
      "choices": [
        {
          "label": "Treat base-file validation as proof that the regional backend received data.",
          "verdict": "avoid",
          "outcome": "The override and delivery path remain untested",
          "explain": "A successful parse of one source does not establish the merged target or remote ingestion."
        },
        {
          "label": "Validate the same provider set and binary as deployment, then send a controlled trace and inspect exporter and backend evidence.",
          "verdict": "best",
          "outcome": "Configuration acceptance and delivery are both checked",
          "explain": "The effective endpoint comes from merged inputs. Validation checks acceptance; a controlled trace checks the remote path."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Defining components but omitting them from `service.pipelines`. Configure and wire each component.
- Listing a component that the chosen Collector distribution does not include. Verify the binary's component inventory.
- Putting a metrics-only component in a trace pipeline or otherwise mixing unsupported signal types. Check component signal support.
- Assuming validation proves backend connectivity. Test telemetry delivery through the full path.
- Editing one file while production merges several providers. Validate the same complete configuration sources.
- Opening a receiver to every network interface during debugging without checking exposure and access policy.
:::

:::exam-lens Exam focus
- Distinguish component definitions from the service section that enables and connects them.
- Read a pipeline in receiver, processor, exporter order and identify its signal type.
- Predict configuration errors when a component is missing or does not support a pipeline's signal.
- Use the Collector validation command as a configuration check, then distinguish it from an end-to-end delivery test.
- Recognize that multiple configuration providers can be merged, and required components must be explicitly supplied.
:::

## Summary

- Collector configuration defines component settings and service pipeline wiring.
- Pipelines route one signal type through receivers, optional processors, and exporters.
- All referenced components must exist in the running distribution and support the pipeline signal.
- Validate configuration with the Collector command before rollout.
- Confirm actual delivery separately because validation does not test the entire remote path.
