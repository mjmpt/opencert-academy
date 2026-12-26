---
id: otca-l-013
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-2.3
lang: en
title: Configure SDKs with environment variables
summary: Set service identity, resource attributes, sampling, and OTLP export through documented environment variables.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/languages/sdk-configuration/general/
  title: General SDK Configuration
  checked: '2026-12-13'
  expect:
  - Sets the value of the service.name resource attribute
  - parentbased_always_on
- url: https://opentelemetry.io/docs/specs/otel/configuration/sdk-environment-variables/
  title: Environment Variable Specification
  checked: '2026-12-13'
  expect:
  - OTEL_SDK_DISABLED
  - OTEL_PROPAGATORS
- url: https://opentelemetry.io/docs/languages/sdk-configuration/otlp-exporter/
  title: OTLP Exporter Configuration
  checked: '2026-12-13'
  expect:
  - A base endpoint URL for any signal type
  - Support for environment-variable configuration varies across languages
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
A regional payments company has added OpenTelemetry SDKs to its checkout and billing services. The services run in separate Kubernetes deployments, but their telemetry arrives with the same generic service name and traces are sampled differently between environments. The on-call team needs a consistent configuration that operations can change through deployment manifests without rebuilding application images.
:::

## What you need to know

### Configuration through the process environment

OpenTelemetry SDKs can read configuration from environment variables, though support varies by language implementation. A variable that appears in the shared specification is not proof that every SDK version supports it. Check the language compliance matrix and the exact implementation documentation before relying on a setting. This matters when an organization runs several languages. A rollout can otherwise look consistent in a manifest while one service silently ignores a variable.

Environment variables are useful when the application image should remain portable and deployment-specific values belong to the runtime. They fit container manifests, process supervisors, and deployment automation. Keep stable instrumentation behavior in application code where appropriate, and put environment identity, destination, and operational tuning in the environment. Avoid placing credentials directly in a broadly readable manifest. Use the platform's secret mechanism and confirm how the exporter expects headers.

### Resource identity and attributes

A resource describes the entity producing telemetry. Resource attributes are attached to emitted telemetry so a backend can group data by service, version, or deployment environment. `OTEL_SERVICE_NAME` sets `service.name`; the documented default is `unknown_service`. If both `OTEL_SERVICE_NAME` and `service.name` in `OTEL_RESOURCE_ATTRIBUTES` are present, the dedicated service-name variable takes precedence. Set a meaningful service name for every workload. A single shared value makes unrelated applications appear to be one producer.

`OTEL_RESOURCE_ATTRIBUTES` accepts comma-separated key-value pairs. For example, a deployment can provide a service version and environment label. Treat these values as identifying metadata, not as a place for per-request data. A deployment label should reflect the workload's stable environment, while request-specific information belongs on spans or other signal data. Use semantic convention names where applicable so tools can interpret the attributes consistently.

### Signal controls and exporter settings

The SDK specification includes signal-specific exporter settings and general settings such as sampler and propagator selection. The general configuration documentation lists `parentbased_always_on` as the default sampler value. Do not assume a chosen sampler name or value has identical operational effect in every SDK without checking implementation support. Sampling affects which spans are recorded or exported. It does not configure metric collection or log export in the same way.

OTLP exporter configuration separates a general endpoint from signal-specific endpoints. A general endpoint can be convenient when all signals use one Collector. Signal-specific values are useful when traces, metrics, and logs have different ingestion routes. Protocol and endpoint formats depend on the selected exporter protocol. Verify the language-specific exporter docs rather than copying an endpoint convention from a different SDK. A connection that reaches the wrong protocol or path can fail even though the application starts normally.

| Configuration need | Typical setting | Operational consideration |
|---|---|---|
| Identify the service | `OTEL_SERVICE_NAME` | Set per workload, not globally for unrelated apps |
| Add stable deployment metadata | `OTEL_RESOURCE_ATTRIBUTES` | Use valid key-value pairs and semantic names |
| Choose trace sampling behavior | `OTEL_TRACES_SAMPLER` and related values | Confirm SDK support and sampling consequences |
| Send telemetry to a Collector | `OTEL_EXPORTER_OTLP_ENDPOINT` | Match endpoint and protocol to the SDK exporter |
| Stop SDK telemetry generation | `OTEL_SDK_DISABLED` | This disables SDK signals, not every propagator behavior |

## How it works in practice

The platform team runs a Java checkout service and a Python billing service. Both send OTLP to a Collector inside the cluster, but each must retain its own service identity. The deployment configuration can supply common environment metadata and override service identity at the workload level. Use the protocol and endpoint values documented for the installed SDKs.

```yaml
# Shared deployment environment for a workload
- name: OTEL_EXPORTER_OTLP_ENDPOINT
  value: http://otel-collector.observability.svc:4318
- name: OTEL_EXPORTER_OTLP_PROTOCOL
  value: http/protobuf
- name: OTEL_RESOURCE_ATTRIBUTES
  value: deployment.environment.name=production,service.version=2026.12
- name: OTEL_TRACES_SAMPLER
  value: parentbased_traceidratio
- name: OTEL_TRACES_SAMPLER_ARG
  value: "0.10"
```

The snippet is illustrative and must be checked against the selected language SDK's supported variables and endpoint conventions. Do not assume that the service accepts the same protocol just because another language does. Set the service name separately in each application deployment:

```yaml
# checkout deployment
- name: OTEL_SERVICE_NAME
  value: checkout
```

```yaml
# billing deployment
- name: OTEL_SERVICE_NAME
  value: billing
```

During rollout, inspect the effective pod environment without exposing secret values. Confirm that each process has its intended service name, environment attributes, exporter protocol, and endpoint. Then check the Collector's received telemetry and the backend's resource labels. If data appears under `unknown_service`, investigate whether the variable reached the process and whether the SDK reads it. If only one language fails, compare its documented support and exporter behavior rather than changing the shared settings blindly.

For a sampling change, begin with a small canary and compare volume, trace completeness, and error investigations. A ratio sampler can reduce volume but may omit individual traces. Parent-based behavior helps preserve a parent decision in distributed traces, but downstream services still need compatible propagation and sampling configuration. Record the chosen policy and its purpose so a future operator can distinguish an intentional reduction from a broken exporter.

When the company adds a staging cluster, copy the stable service identity pattern while changing only environment-specific values. A rollout review should check that production does not inherit staging endpoints or sampling parameters. Keep credentials out of ordinary environment declarations. If headers authenticate to a remote Collector, mount them through the orchestrator's secret facility and use the exact exporter variable supported by the implementation.

Configuration review should also account for deployment ownership. The application team owns instrumentation and service identity, while the platform team usually owns the Collector address and secret distribution. Write down who can change each setting and how a rollback restores the previous value. This avoids an unreviewed emergency edit that changes sampling or routes telemetry to an unintended destination. After deployment, compare observed service names and export volume with the change record.

### Evidence review and decision

In the payments rollout, checkout and billing both appear as `unknown_service` in the backend, although their manifests contain distinct `OTEL_SERVICE_NAME` values. A second dashboard shows fewer traces after a sampler change. Candidate causes include variables not reaching the process, SDK-specific support differences, and an intentional reduction in recorded traces. The operator checks effective process configuration and SDK documentation, then verifies service labels in newly received telemetry. Only after identity is correct does the team compare canary trace volume and completeness with the prior setting. It rolls back if the change removes evidence needed for active error investigations.

```oca-lab
{
  "id": "otca-013-evidence-branch",
  "type": "branch",
  "title": "Resolve SDK deployment configuration evidence",
  "prompt": "Use the incident evidence to select the best next operational decision at each step.",
  "start": "step-one",
  "nodes": {
    "step-one": {
      "prompt": "Two workloads have distinct `OTEL_SERVICE_NAME` entries in deployment manifests, but newly received telemetry is labeled `unknown_service`. What evidence should the operator gather first?",
      "choices": [
        {
          "label": "Change the Collector to rename every `unknown_service` stream to checkout.",
          "explain": "Collector relabeling would merge or misidentify billing data and hide the source of the configuration problem.",
          "verdict": "avoid",
          "outcome": "Unsupported decision avoided"
        },
        {
          "label": "Inspect the effective environment inside each process and confirm the installed SDK reads the variable, then check newly received resource labels.",
          "explain": "The manifest alone does not establish process configuration or implementation support. Process and received-data checks test both likely failure points.",
          "next": "identity",
          "verdict": "best",
          "outcome": "Evidence based decision selected"
        }
      ]
    },
    "identity": {
      "prompt": "After fixing service identity, a canary sampler change reduces exported trace volume. What is the correct decision check?",
      "choices": [
        {
          "label": "Compare volume and trace completeness against the investigation need, then retain or roll back the canary based on that evidence.",
          "explain": "Sampling is an operational tradeoff. A lower volume is not automatically success if the traces needed to diagnose failures disappear.",
          "verdict": "best",
          "outcome": "Evidence based decision selected"
        },
        {
          "label": "Treat any reduction in trace volume as proof that the sampler is configured correctly.",
          "explain": "Lower volume does not prove correct sampling behavior or preserve useful error traces.",
          "verdict": "avoid",
          "outcome": "Unsupported decision avoided"
        }
      ]
    }
  }
}
```

:::predict Two manifests set different service names, but both workloads arrive as `unknown_service`. Should the team edit the Collector mapping before checking the running processes?
No. Inspect effective process variables and verify support in each installed SDK, then inspect newly received resource labels. A blanket Collector rename could conceal the cause and assign billing telemetry to the wrong service.
:::

:::warning Common pitfalls
- **Using one global service name.** Set `OTEL_SERVICE_NAME` per application so telemetry remains attributable.
- **Assuming every SDK implements every variable.** Check the language compliance matrix and implementation docs.
- **Putting service identity in two places with conflicting values.** Remember that `OTEL_SERVICE_NAME` takes precedence for `service.name`.
- **Mixing endpoint and protocol conventions.** Verify both against the installed language SDK and exporter.
- **Treating a sampler change as a harmless volume toggle.** Measure its effect on trace completeness and investigations.
- **Disabling telemetry to fix export errors.** Diagnose endpoint, protocol, and Collector health before turning off SDK signals.
:::

:::exam-lens Exam focus
- Identify the role of `OTEL_SERVICE_NAME` and resource attributes.
- Recognize that environment-variable support differs among language implementations.
- Distinguish general OTLP endpoints from signal-specific endpoint configuration.
- Explain why sampling changes require an operational review.
:::

## Summary

- Environment variables let deployments provide runtime-specific SDK settings.
- `OTEL_SERVICE_NAME` sets `service.name` and takes precedence over that key in resource attributes.
- `unknown_service` is the documented service-name default, so provide a useful identity.
- Exporter endpoint, protocol, and variable support must match the installed SDK.
- Validate effective process settings and received telemetry during a controlled rollout.
