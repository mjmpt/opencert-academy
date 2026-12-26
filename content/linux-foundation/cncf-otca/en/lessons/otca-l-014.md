---
id: otca-l-014
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-2.3
lang: en
title: Configure SDKs with declarative configuration
summary: Use a structured SDK configuration file when many settings need one reviewable model, and handle environment
  substitution explicitly.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/languages/sdk-configuration/declarative-configuration/
  title: Declarative configuration
  checked: '2026-12-13'
  expect:
  - Declarative configuration uses a YAML file instead of environment variables
  - All environment variables are ignored unless you explicitly add them to the config file
- url: https://opentelemetry.io/docs/specs/otel/configuration/sdk-environment-variables/
  title: Environment Variable Specification
  checked: '2026-12-13'
  expect:
  - OTEL_CONFIG_FILE
  - all other environment variables besides those referenced in the configuration file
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
A media company is migrating three services from different instrumentation setups to a common deployment platform. The observability team needs to review resource identity, propagators, samplers, and exporters together. Simple environment variables have become difficult to compare because each service uses a different set and some required settings have no corresponding variable in its SDK.
:::

## What you need to know

### The declarative configuration model

OpenTelemetry declarative configuration describes SDK components in a structured YAML file. It can be useful when a service needs many settings or a setting that is not exposed through environment variables. A configuration model gives reviewers one place to inspect resource attributes, context propagators, trace sampling, processors, and exporters. It also makes omissions visible during review. A file is not automatically safer or more portable than environment variables. Implementations must support the feature, and the documentation notes that support remains experimental across language implementations even though the schema is stable.

Check the current compliance matrix for each language and implementation version before adopting the file format. A common configuration can still require language-specific deployment decisions. Do not copy a configuration file into several services until each SDK can parse the selected schema version and supports the components it names. Validate changes in a non-production environment and inspect SDK startup diagnostics for parse or component errors.

### File selection and environment substitution

Set `OTEL_CONFIG_FILE` to the path of the configuration file. The SDK uses the configuration model from that file to create the configured components. When this variable is set, other environment variables are ignored unless the file explicitly references them for substitution. This is a key operational difference from treating environment variables as overlays. A deployment that sets `OTEL_SERVICE_NAME` outside the file should not assume that value automatically changes the resource. Add a substitution reference or define the resource value in the configuration itself.

Use substitutions for values that legitimately vary by deployment, such as a Collector endpoint or service metadata. Keep the structure stable when possible so that one reviewed file works across environments. A default expression can supply a local or development endpoint when a variable is absent, but production deployment should still set and validate the intended destination. The substitution syntax is part of the configuration format. It is not shell expansion performed by a shell around the process.

### Component structure and boundaries

The model organizes configuration by component responsibility. Resource configuration attaches identity to emitted telemetry. Propagator configuration determines how context is extracted and injected. A tracer provider contains sampling and span processing. Meter and logger providers configure their own readers or processors and exporters. This structure helps explain why changing one block does not necessarily configure every signal. An exporter under the tracer provider concerns traces; metric readers and log processors are separate paths.

A batch processor buffers data before export. An OTLP HTTP exporter uses HTTP transport and signal endpoints. OTLP gRPC has a different endpoint convention. Use the schema reference for required fields and defaults. Use language documentation for actual implementation support. Avoid inferring that a valid YAML document will work with every SDK merely because the schema accepts it.

| Approach | Strong fit | Main operational risk |
|---|---|---|
| Environment variables | Small set of portable deployment settings | Support and value parsing can differ by SDK |
| Declarative file | Many related settings or structured-only options | Unsupported implementation or ignored external variables |
| Direct code configuration | Application-specific behavior and explicit composition | Configuration becomes coupled to application releases |

## How it works in practice

The media company uses a Collector endpoint injected by the deployment platform and a stable configuration model for traces, metrics, and logs. A simplified file can look like this, provided the selected SDK implements these components and schema version:

```yaml
file_format: "1.2"
resource:
  attributes:
    - name: service.name
      value: ${OTEL_SERVICE_NAME}
    - name: deployment.environment.name
      value: ${DEPLOYMENT_ENV}
propagator:
  composite:
    - tracecontext:
    - baggage:
tracer_provider:
  sampler:
    parent_based:
      root:
        always_on:
  processors:
    - batch:
        exporter:
          otlp_http:
            endpoint: ${OTEL_EXPORTER_OTLP_ENDPOINT:-http://localhost:4318}/v1/traces
```

The file above demonstrates the shape of the model. For a production rollout, use the official example and complete the meter and logger provider sections as required by the service. Put `OTEL_CONFIG_FILE` in the process environment so the SDK knows which file to parse. Set each referenced variable in the deployment. Ensure that substitutions are available to the process and do not contain unintended whitespace or malformed values.

Review the file as a configuration change. Ask which resource attributes will label the telemetry, what sampling policy is active, which propagators are enabled, and where each signal is sent. Check the file format version, the specific SDK's support matrix, and any experimental components. Deploy to one canary instance and verify exporter connectivity plus resource identity in received telemetry. A successful process start alone does not prove that the configured exporter delivered data.

The team discovers that the old deployment still sets `OTEL_TRACES_SAMPLER` outside the file. The configuration file has its own sampler block, and no substitution reads that variable. The outside setting is ignored while file configuration is active. The team chooses one source of truth: it records the intended sampler in the file, removes the stale deployment value, and documents the rollout. This avoids a misleading manifest where operators believe one value is effective while the SDK uses another.

During migration from environment variables, start with the published migration configuration as a reference. Compare the old process environment with the resulting structured model, including resource attributes, propagators, exporter protocol, endpoint, batching, and signal coverage. Test one signal at a time if the service currently exports only traces. Then test metrics and logs before changing production traffic. Record unsupported settings and their replacements instead of silently dropping them. Keep the final file alongside version-controlled deployment configuration, but avoid putting secrets into that repository. Use secret references supported by the deployment platform and confirm that the process can read the referenced values. Include a short validation checklist with the change so another operator can repeat the canary checks.

:::predict A process sets `OTEL_CONFIG_FILE` and also sets `OTEL_TRACES_SAMPLER` outside the YAML file. The file contains a sampler block but no substitution for that variable. Which sampler should the operator expect to take effect?
The sampler configured in the declarative file. With `OTEL_CONFIG_FILE` active, other environment variables are ignored unless the configuration explicitly references them.
:::

:::warning Common pitfalls
- **Assuming the file merges with every environment variable.** Explicitly reference needed variables or define their values in the file.
- **Assuming every SDK supports declarative configuration.** Confirm the language compliance matrix and installed version.
- **Treating a stable schema as universally stable implementation support.** The schema and implementation adoption have different status.
- **Configuring a trace exporter and expecting metrics and logs to follow.** Review each provider and signal pipeline.
- **Using the wrong endpoint form for HTTP or gRPC.** Match exporter type and endpoint syntax.
- **Migrating without comparing effective settings.** Inventory the old environment and validate the new model in a canary.
:::

:::exam-lens Exam focus
- Explain when a structured configuration file is useful.
- State the effect of setting `OTEL_CONFIG_FILE` on other environment variables.
- Identify the separate resource, propagator, provider, processor, and exporter responsibilities.
- Compare schema stability with implementation support across languages.
:::

## Summary

- Declarative configuration places structured SDK settings in a YAML model.
- `OTEL_CONFIG_FILE` selects the file, and unreferenced environment variables are ignored.
- The schema is stable, while implementation support still varies and may be experimental.
- Configure traces, metrics, and logs through their respective provider structures.
- Migrate by comparing effective settings, validating support, and testing a canary.
