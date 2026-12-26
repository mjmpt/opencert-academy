---
id: ica-l-006
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-3
lang: en
title: Customize chart settings with Helm values
summary: Find the supported chart values, keep overrides in a values file, and inspect the rendered resources before
  upgrading a release.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/setup/install/helm/
  title: Install with Helm (Istio)
  checked: '2026-12-13'
  expect:
  - custom values file
  - helm show values
  - helm template
- url: https://istio.io/latest/docs/setup/additional-setup/customize-installation/
  title: Customizing the installation configuration (Istio)
  checked: '2026-12-13'
  expect:
  - complete API for customizing the configuration
  - Customize Kubernetes settings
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
A media company runs Istio through Helm and needs to increase the `istiod` CPU request after a capacity review. A previous operator set the value on the command line, but the command was not recorded in the team's deployment repository. The next maintenance window needs a durable override, a reviewable rendering, and an update to the existing Helm release without replacing the installation by hand.
:::

## What you need to know

### Helm values customize a chart release

Istio's Helm installation is composed of charts, including the base chart for cluster-wide custom resource definitions and the `istiod` chart for the discovery service. A Helm release name identifies an installation of a chart in a namespace. Values customize that chart's defaults. Helm accepts individual `--set` parameters or a values file. A file is easier to review when a change has several related settings or must be repeated consistently across environments.

The chart is the schema boundary for values. A key that looks plausible is not necessarily supported by the chart version in use. Start with `helm show values` for the chart you plan to use. Confirm the value's path, type, and default, then compare it with the values from the release already installed. This avoids applying an obsolete parameter or accidentally changing an unrelated default.

The Istio installation customization guide also describes a higher-level `IstioOperator` API for settings managed through `istioctl`. That API has validated fields for component enablement and Kubernetes settings such as resource requests. It also exposes a Helm pass-through for settings that remain in chart values. When a setting is available directly through the higher-level API, prefer that field in an `IstioOperator` configuration. When managing a Helm release directly, use the values supported by the relevant chart and keep the chart version consistent with the maintenance plan.

### Preview and update the same release

`helm template` renders the chart locally. It is useful for inspecting resources before they are sent to the cluster. Pass the same chart, namespace, and values file that the install or upgrade will use. A render made with different inputs does not validate the proposed change.

For an existing release, Helm's upgrade workflow applies new values to that named release. Be deliberate about the release name and namespace. Updating a release under a different name can create another installation rather than modify the control plane the team intended to change. Check `helm list` and `helm status` to confirm the release and its current status before proceeding.

A values file normally specifies only the needed overrides. Review Helm's behavior for existing values and the exact command flags selected by the team. Avoid treating the values file as a full dump of defaults. If a team stores every default in its repository, a future chart update may leave old defaults pinned unintentionally. A smaller override file makes intentional differences easier to identify.

| Method | Best use | Review point |
|---|---|---|
| `--set key=value` | A small, temporary single-value adjustment | Confirm exact key and shell quoting |
| `--values file.yaml` | A repeatable, multi-setting change | Review the file and chart version together |
| `helm show values` | Discover chart defaults and supported keys | Run against the same chart version |
| `helm template` | Inspect locally rendered Kubernetes objects | Render with the exact upgrade inputs |
| `helm upgrade` | Change an existing named Helm release | Confirm release name and namespace |

## How it works in practice

The platform team verifies its installed chart and release before preparing the override. It can inspect chart defaults and current release metadata with:

```sh
helm show values istio/istiod
helm list -n istio-system
helm status istiod -n istio-system
```

Suppose the supported chart values show a `pilot.resources` map, and the intended change is a CPU request adjustment only. The team records the value in `istiod-values.yaml`:

```yaml
pilot:
  resources:
    requests:
      cpu: 750m
```

The value is an example of a chart override and must be checked against the exact chart version selected for the cluster. Do not copy it blindly to another release. Before applying, render with the same release, chart, namespace, and file:

```sh
helm template istiod istio/istiod \
  --namespace istio-system \
  --values istiod-values.yaml > istiod-rendered.yaml
```

The reviewer checks that the rendered `istiod` Deployment contains the intended request and that the file does not unintentionally alter other fields. The team also checks the rendered API versions against its Kubernetes cluster and compares the output with the current release configuration. Rendering helps expose unexpected output but does not prove that the cluster can schedule the resulting pod.

During the change window, the operator updates the existing release using the approved file:

```sh
helm upgrade istiod istio/istiod \
  --namespace istio-system \
  --values istiod-values.yaml \
  --wait
```

Then the operator checks `helm status istiod -n istio-system` and the `istiod` Deployment's readiness. If the upgrade fails, collect Helm's status and Kubernetes events before making another change. Do not reinstall the base chart as a reaction to a control plane release issue. The base chart serves a distinct role by managing cluster-wide CRDs, and the operator should follow the documented installation and upgrade sequence for the release.

The ticket retains the values file revision, the chart reference, the rendered manifest, the exact command, and the post-change status. This makes later review possible even if an operator rotates or leaves the team. It also helps distinguish the intended values from defaults supplied by a later chart version.

When multiple clusters use the same release pattern, keep environment differences explicit. A shared baseline values file can describe common settings, while a small environment-specific file can describe approved differences. The operator should pass these files in a consistent order and render with that same order. Otherwise two operators can review different effective values while looking at the same individual file. Record the resulting command or automation inputs in the change record.

Resource requests also need a capacity check. Raising a CPU request can make scheduling more predictable for the control plane, but it can leave a pod pending if cluster nodes lack allocatable capacity. Compare the proposed request with current node capacity and existing workloads. After the upgrade, inspect both the Deployment rollout and pod events. A completed Helm operation is evidence that Helm finished its action; Kubernetes readiness confirms whether the workload is serving as expected.

:::warning Common pitfalls
- **Guessing a chart key.** Inspect the values for the exact chart and release before creating an override.
- **Applying values to the wrong release.** Confirm the name and namespace with Helm before running an upgrade.
- **Rendering with different inputs from the upgrade.** Use the same namespace, chart, and values file in both steps.
- **Copying every default into an override file.** Keep only intended changes unless pinning defaults is a deliberate policy.
- **Assuming a successful render means a healthy control plane.** Verify the upgraded release and Kubernetes workload readiness after the operation.
:::

:::exam-lens Exam focus
- Choose a values file for repeatable chart customization and use chart defaults to find valid keys.
- Identify why chart version, release name, and namespace must match during review and upgrade.
- Distinguish Helm chart values from `IstioOperator` fields for component and Kubernetes settings.
- Use local rendering to inspect resources before changing a running installation.
:::

```oca-lab
{
  "id": "ica-l-006-helm-values-branch",
  "type": "branch",
  "title": "Review Helm values before upgrading istiod",
  "prompt": "Use the recorded release, namespace, and readiness evidence to choose the next controlled administration step.",
  "start": "key",
  "nodes": {
    "key": {
      "prompt": "The ticket requests a CPU request change. `helm show values` for the pinned chart shows the supported resource path, but an older team file uses a different key. What should the reviewer do?",
      "choices": [
        {
          "label": "Keep the old key because the release previously accepted the file.",
          "verdict": "avoid",
          "outcome": "Historical acceptance does not prove the current chart supports that key",
          "explain": "Chart schemas and versions matter. Compare the override against the exact pinned chart values and current release configuration before rendering."
        },
        {
          "label": "Update the small override to the supported path shown for the pinned chart, then render with the exact release inputs.",
          "verdict": "best",
          "outcome": "The override is aligned to the chart under review",
          "explain": "The chart version is the authority for its supported values. A corrected, minimal override makes the intended change reviewable and avoids carrying an obsolete key.",
          "next": "render"
        }
      ]
    },
    "render": {
      "prompt": "The corrected render shows the requested CPU value, but also changes an unrelated gateway field because a second values file was included. What should happen before the change window?",
      "choices": [
        {
          "label": "Remove or justify the unintended override, render again with the exact final values-file order, and review the diff.",
          "verdict": "best",
          "outcome": "The reviewed artifact matches the intended change",
          "explain": "Helm combines values inputs, so file order and all supplied files affect effective settings. Re-render after correcting the source and verify only approved changes remain."
        },
        {
          "label": "Proceed because the requested CPU value is present in the rendered Deployment.",
          "verdict": "avoid",
          "outcome": "One correct field does not make unrelated changes safe",
          "explain": "The render exposed an unapproved difference. Resolve it before upgrading the named release, then verify status and readiness after the change."
        }
      ]
    }
  }
}
```

:::predict A rendered Helm manifest contains the intended CPU request, but the existing `istiod` release is in namespace `istio-system` and the proposed upgrade command targets `mesh-system`. Should the operator run the upgrade because the render looks correct?
No. The rendered resource value is only one part of the evidence. Confirm the existing release name and namespace with Helm, then render again with the exact inputs intended for the upgrade. Targeting a different namespace can create or address a different release, leaving the intended control plane unchanged.
:::

## Summary

- Helm values customize a named Istio chart release.
- Query the target chart's defaults before writing a value override.
- Render with the same inputs planned for the release update.
- Verify Helm release status and workload readiness after applying a customization.
