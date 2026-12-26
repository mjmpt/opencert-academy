---
id: ica-l-005
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-3
lang: en
title: Customize an Istio installation with a reviewed configuration
summary: Use a versioned installation configuration to make deliberate Istio control plane, mesh, and component
  changes.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/setup/install/istioctl/
  title: Install with Istioctl (Istio)
  checked: '2026-12-13'
  expect:
  - strongly recommended for production
  - manifest generate
- url: https://istio.io/latest/docs/reference/config/istio.operator.v1alpha1/
  title: IstioOperator Options (Istio)
  checked: '2026-12-13'
  expect:
  - desired installed state of Istio components
  - customization of the default profile values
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
A regional health network is preparing its production cluster for an Istio rollout. The platform team needs access logs sent to standard output and wants the ingress gateway enabled through the same reviewed change. An operator proposes a series of command-line overrides, but the change board needs a repeatable configuration artifact that can be inspected before installation.
:::

## What you need to know

### Installation configuration is desired state

An Istio installation has a baseline profile and deliberate customizations. With `istioctl`, the configuration input can be an `IstioOperator` YAML resource. Its `spec` describes the desired installed state of Istio components and customizes values supplied by the selected profile. An empty specification results in default component values, so omitted settings should not be read as disabled. Choose a profile for the intended environment, then set only the differences that the environment requires.

The `istioctl install` command applies the selected configuration to the cluster identified by the active Kubernetes context. That makes context selection part of the change review. Before an operator runs an installation, confirm the cluster, namespace, release version, and approved configuration revision. A valid file aimed at the wrong cluster is still an operational failure. Keep the config file in the same version-controlled change as the rationale and review record.

### Choose the right configuration layer

Installation settings are grouped by their function. `meshConfig` contains settings consumed internally by control plane components, such as access logging configuration. `components` controls installation components and their Kubernetes resource settings, including whether a component is enabled. `values` is a validated pass-through for chart values, but settings represented directly in the installation API should be expressed at that higher-level field instead. This keeps the configuration readable and reduces dependence on lower-level chart names.

A setting should live at the layer that owns its meaning. For example, enabling an egress gateway is a component decision. Configuring a mesh-wide access log path belongs to mesh configuration. A Kubernetes resource request or limit belongs with that component's resource settings. Treating every setting as an opaque chart value makes review harder and can hide a field that the API already models directly.

`istioctl` also accepts `--set` parameters for short experiments. The documentation notes that command-line overrides and a file are equivalent ways to express settings, while recommending `-f` for production. A file gives reviewers a complete artifact and makes repeated installations less dependent on shell history. Keep short-lived exploration separate from the configuration used to manage a production mesh.

### Inspect generated resources before applying

A configuration describes user intent. A generated manifest shows the Kubernetes resources that result from that intent and the charts shipped with the selected release. `istioctl manifest generate` can render a manifest for inspection and change tracking. Supply the same profile and overrides you plan to use for installation, otherwise the rendered output does not represent the proposed change.

Review generated output for unexpected resources, missing components, namespace assumptions, and changes caused by a release update. The configuration is useful for tracking intended settings. The rendered manifest also captures chart-level output, which can change even if the user configuration does not. This makes manifest review valuable during upgrades and when a control plane change needs a clear audit trail.

| Artifact or setting | What it expresses | Review use |
|---|---|---|
| Profile | Baseline set of Istio components and values | Confirm it fits the environment |
| `IstioOperator` spec | User-selected installation customization | Review intended differences in source control |
| Generated manifest | Rendered Kubernetes resources for the chosen input | Inspect actual resources and track rendering changes |
| `--set` override | Individual setting passed during a command | Useful for compact tests, harder to audit alone |

## How it works in practice

For the health network, the team stores a small configuration file with the mesh and component decisions. This example enables the ingress gateway and sends access logs to standard output. It does not change the default profile or unrelated component values.

```yaml
apiVersion: install.istio.io/v1alpha1
kind: IstioOperator
spec:
  profile: default
  meshConfig:
    accessLogFile: /dev/stdout
  components:
    ingressGateways:
    - name: istio-ingressgateway
      enabled: true
```

First, check the current context and the namespace expected by the cluster's installation procedure. Then review the file in version control. The `profile` field establishes the baseline. `meshConfig.accessLogFile` sets the mesh logging destination. The component entry explicitly enables the named gateway. This is a focused customization. It leaves unrelated profile values under the release defaults.

Before applying, render the manifest using the same inputs and save the output with the change evidence:

```sh
kubectl config current-context
istioctl manifest generate -f istio-install.yaml > rendered-istio.yaml
```

Review the rendered file for gateway resources and the expected control plane objects. Also compare it with the last approved rendering. A change in the rendered output can result from an explicit configuration edit or from chart changes in the Istio release package. If the manifest is as expected, install from the reviewed configuration:

```sh
istioctl install -f istio-install.yaml
```

After installation, check the resulting workloads and confirm the gateway is available. If validation or installation reports an invalid setting, do not compensate with an undocumented `--set` value. Correct the checked-in source, regenerate the manifest, and repeat review. This preserves a single explanation for how the cluster reached its current configuration.

The team records the configuration commit, selected Kubernetes context, rendered manifest, installation output, and post-install checks in the change ticket. The manifest is evidence, not a substitute for verifying cluster health. A rendered resource can be syntactically valid while a scheduling or permissions issue prevents its workload from becoming ready.

Keep the file focused on settings owned by Istio installation. Application teams may need separate manifests for their workloads, traffic rules, or authorization policies. Mixing those application resources into the installation artifact can blur who approves a control plane change and who owns service behavior. A reviewer should be able to identify the blast radius from the artifact's purpose. If a change touches both platform installation and application routing, split the review into linked changes with clear ordering and rollback steps.

Treat generated output as versioned evidence when the organization needs to compare upgrades. A diff can reveal a new cluster-scoped resource or a changed container argument that does not appear in the small overlay. The diff is especially useful when the selected profile or bundled chart changes between releases. It cannot explain the operational effect by itself, so relate every material resource change to the release notes and the service owner's maintenance plan.

:::warning Common pitfalls
- **Applying against an unverified context.** Confirm the active cluster before any installation command.
- **Treating a profile as a production guarantee.** A profile is a baseline. Inspect its components and customize only what the workload requires.
- **Putting every value under `values`.** Prefer the direct installation API field when one exists, and reserve the pass-through for chart settings without a higher-level field.
- **Reviewing a manifest generated with different inputs.** Include all intended profile and override values in the render command.
- **Keeping only command history.** Store production choices in a reviewed file so another operator can reproduce them.
:::

:::exam-lens Exam focus
- Map a requested installation change to the profile, mesh configuration, or component configuration layer.
- Explain why a production install benefits from a configuration file rather than scattered command-line overrides.
- Distinguish the user configuration from the rendered Kubernetes manifest.
- Verify target context and inspect generated output before applying changes.
:::

:::predict A reviewed IstioOperator file enables the ingress gateway, but the generated manifest does not contain the expected gateway Deployment. The active profile is `minimal`, and the file sets `spec.values` for an unrelated access log field. Which evidence should the operator inspect first?
Inspect the rendered component configuration and explicitly enable the gateway in the `components` section. The minimal profile does not install every component, and an unrelated values pass-through does not enable a gateway. Keep the access log setting at its appropriate mesh configuration layer, regenerate, and compare the desired resources before applying.
:::

## Summary

- An `IstioOperator` configuration records desired Istio installation state and profile customizations.
- Use the configuration field that matches the setting's purpose.
- `istioctl manifest generate` helps inspect and track rendered resources before installation.
- Keep profile, overrides, context, and rendered evidence aligned with the reviewed change.
