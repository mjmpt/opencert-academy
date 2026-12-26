---
id: kca-l-008
exam: kca
exam_version: Current public KCA domains and competencies; no outline revision date stated
objective_ids:
- kca-2.3
lang: en
title: Configure Kyverno controller flags safely
summary: Locate controller-specific flags, choose a supported configuration path, and verify changes without disabling
  safeguards.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/installation/customization/
  title: Configuring Kyverno (Kyverno)
  checked: '2026-12-13'
  expect:
  - set on the main container in the form of arguments
  - The controller(s) to which a given flag is applicable
  - Allows Kyverno to work with insecure registries
- url: https://kyverno.io/docs/installation/installation/
  title: Installation (Kyverno)
  checked: '2026-12-13'
  expect:
  - Helm is the recommended and most flexible method
  - admission controller be among the controllers deployed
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
A regional retailer’s Kyverno reports controller is falling behind after a policy rollout. The platform team proposes raising a worker-related setting and also wants to change the metrics endpoint. Before editing the release values, the administrator must identify which controller owns each setting, how the chart delivers it, and how to verify the result without weakening admission controls.
:::

## What you need to know

### A flag belongs to a process

Kyverno is composed of separate controllers. The admission controller handles webhook callbacks and policy processing at admission. Background, reports, and cleanup controllers perform other work. Each controller runs as a workload with its own container process and service account. A command-line flag configures the process that receives it. A flag intended for one controller may have no effect or may be invalid when supplied to another.

Kyverno’s configuration reference lists container flags with the applicable controller letters. It describes these flags as arguments on the main container. Some flags apply across several controllers; others apply only to one. Read the applicability marker and the description before changing a setting. Do not copy an argument from a blog post or a different release without checking the matching documentation.

The distinction between flags and other configuration is important. Kyverno also uses Helm values, ConfigMap keys, environment variables, and Kubernetes resources. A chart value can generate a container argument, but the value name is not necessarily the flag name. A ConfigMap option is not a command-line argument. Use the supported chart interface for the deployed version and inspect the rendered workload to confirm what reaches the container.

### Defaults and risk

Defaults are part of the behavior. For example, the current configuration reference lists `metricsPort` with a default of `8000`. It applies to all listed controllers and controls the metrics port. The same reference lists `allowInsecureRegistry` as false, with applicability to admission, background, and reports controllers. It permits bypassing certificate checks for image operations and is documented for testing only, not production.

These examples show why a flag is an operational control, not a harmless tuning knob. A port change can affect a service target, monitoring scrape configuration, and network policy. A security-related flag can alter certificate verification. Before changing a value, identify all dependencies and state the desired result. If the proposed change would weaken verification, find the trust or connectivity problem instead of bypassing checks in production.

Controller separation also affects availability planning. Increasing replicas for the reports controller does not directly configure admission behavior. Kyverno documentation describes high availability on a per-controller basis and notes that replica counts do not automatically mean higher scale or performance for every controller. Tune only the controller responsible for the observed workload, and measure its effect.

### Configuration lifecycle

For production, Kyverno recommends Helm because it provides configuration options and Kubernetes resources together. Keep the release values under version control, review the chart and application versions, and render or inspect the resulting resources before rollout. Avoid hand-editing a running Deployment as the durable fix. A direct edit can be overwritten by Helm’s next reconciliation or upgrade and leaves no reliable record of desired configuration.

Use the version selector in Kyverno documentation to match the installed release. The flags table can change as features evolve. The chart version and Kyverno application version are related but distinct. Confirm the selected chart’s application version and values reference, then verify the exact argument names and supported values. This avoids applying a valid flag from a newer release to an older binary.

Plan rollout checks around the controller’s role. For an admission controller change, confirm its pods become ready and admission requests continue to behave as intended. For a reports controller change, inspect report creation and the monitoring scrape. Watch events and logs for unrecognized arguments or failed probes. Keep a rollback revision and a clear threshold for reverting the values.

### Separate the flag from adjacent controls

Container arguments configure process behavior. A ConfigMap configures documented Kyverno settings that the relevant process reads. A Kubernetes Service exposes a port and routes traffic to selected pods. A NetworkPolicy controls allowed connections. Changing one layer does not automatically update the others. If metrics become unreachable after changing a metrics flag, verify the container argument, Service target port, scrape configuration, and network path as separate components.

Likewise, a resource filter and a webhook rule are not interchangeable. Kyverno describes resource filters as a later processing filter after webhook delivery. Such controls affect which requests reach policy evaluation and can affect background reporting depending on configuration. Do not use a broad exclusion as a substitute for tuning a slow controller. Define the workload and desired scope before changing filters or flags.

## How it works in practice

The team wants to confirm where the current reports process gets its options before changing a Helm release. It first identifies the installed release and controller pods, then inspects the Deployment template:

```sh
helm list -n kyverno
kubectl -n kyverno get deployments
kubectl -n kyverno get deployment kyverno-reports-controller -o yaml
```

The administrator compares the container arguments and image tag with the release values and the matching Kyverno configuration reference. Suppose the ticket proposes changing `metricsPort`. The operator verifies the flag’s description, current default, applicability, and version support. The operator then checks the Service and monitoring configuration that consume the port. No value is changed until the impact is understood.

The durable change is made in the release’s reviewed Helm values using the key supported by that chart version. Because chart keys can vary, the operator obtains the correct value name from that release’s chart documentation rather than guessing it from the CLI flag. The rendered manifests are reviewed to confirm the intended argument appears on the reports controller and not on unrelated workloads. A staging rollout validates startup and metrics reachability before production approval.

For an image verification test, the team sees registry certificate errors and proposes enabling `allowInsecureRegistry`. The administrator rejects that production setting because it bypasses certificate checks and is documented for testing only. Instead, the team checks the registry certificate chain, trust configuration, DNS, and egress path. A controlled test can reproduce behavior in an isolated environment, but the production policy keeps certificate verification enabled.

Use a change record that connects the request to observable evidence:

| Review item | Example evidence |
|---|---|
| Intended controller | Reports controller Deployment and pod labels |
| Supported setting | Flag reference for the installed release and chart values documentation |
| Rendered configuration | Chart output shows the argument on the intended container |
| Dependencies | Service target port and monitoring scrape configuration |
| Rollout result | Ready pods, expected logs, and successful metrics scrape |
| Recovery path | Previous reviewed Helm values and release revision |

After rollout, verify the actual process arguments rather than assuming a Helm command changed them. Confirm controller readiness, review logs for parse errors, and observe the expected functional signal. For the reports controller, confirm reports continue to appear and monitoring can scrape the expected endpoint. Compare results with the baseline, then close the change only when the operational objective is met.

:::predict A change ticket proposes adding a Kyverno controller flag because policy reports stopped appearing after a rollout. Evidence: the controller Pod is Ready, its arguments contain the old value, and the same release has a new ConfigMap key but no documented flag change in the ticket. The deployment manifest and chart values disagree. Which evidence should you inspect first to distinguish an unapplied configuration change from a flag that does not control report delivery?

Compare the rendered workload arguments and mounted configuration with the documented flag for the exact controller and release. A Ready Pod proves only that the process is running. It does not show that the new setting reached the process or that the selected flag governs report delivery. The disagreement between values and the live Pod makes rendering and rollout propagation the leading explanation. Check the release-specific chart output, then inspect the controller arguments and relevant configuration source. If the proposed flag is absent from the documented interface, do not add it based on a guessed name. Trace report delivery through the relevant controller and configuration before changing anything. Record the observed inputs, rendered output, Pod arguments, and report behavior in the ticket. This creates a reversible diagnosis and avoids treating a healthy readiness probe as proof that every feature is configured.
:::

:::warning Common pitfalls
- **Putting a flag on the wrong controller.** Use the applicability column in the version-matched reference.
- **Guessing a Helm key from a CLI flag.** Verify the chart’s values schema and rendered output.
- **Changing a running pod directly.** Update reviewed release configuration so the desired state survives reconciliation.
- **Assuming a default is universal across versions.** Confirm the installed Kyverno and chart versions.
- **Using insecure registry behavior to hide certificate problems.** Repair trust and connectivity; reserve documented testing behavior for isolated tests.
- **Changing a metrics flag without its consumers.** Coordinate the container port, Service, scrape configuration, and network access.
:::

:::exam-lens Exam focus
- Explain that controller flags are process arguments and may have controller-specific applicability.
- Distinguish CLI flags, Helm values, ConfigMap keys, and Kubernetes Service settings.
- Use a version-matched reference to verify a flag’s default, scope, and effect.
- Identify safe verification signals after changing a controller configuration.
- Recognize that insecure registry settings bypass certificate checks and are for testing only.
:::

## Summary

- Kyverno runs separate controllers, and a flag affects the process that receives it.
- Read the controller applicability and version-specific flag documentation before editing.
- Helm values provide the durable release configuration; verify the rendered arguments.
- A setting can require coordinated changes to Services, monitoring, and network controls.
- Keep certificate verification enabled in production and troubleshoot trust failures directly.
- Validate readiness, logs, and functional output, with a reviewed rollback revision available.
