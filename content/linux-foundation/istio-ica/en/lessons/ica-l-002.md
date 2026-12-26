---
id: ica-l-002
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-1
lang: en
title: Install Istio components with Helm in dependency order
summary: Add the Istio chart repository, install base CRDs before istiod, and verify Helm releases and Kubernetes
  resources.
origin: ai-draft
sources:
- url: https://istio.io/v1.26/docs/setup/install/helm/
  title: Install with Helm
  checked: '2026-12-13'
  expect:
  - helm install
  - istio-base
- url: https://istio.io/v1.26/docs/setup/install/istioctl/
  title: Install with Istioctl
  checked: '2026-12-13'
  expect:
  - default profile
  - manifest generate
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
A logistics company standardizes Kubernetes add-ons through Helm releases recorded by its GitOps team. The mesh change is assigned to an operator who must install Istio into a new cluster while preserving clear ownership of each component. The deployment ticket requires the custom resource definitions first, then the control plane, with an auditable status check after each stage.
:::

## What you need to know

### Helm represents each chart installation as a release

Helm packages Kubernetes resources into charts and tracks an installation as a release with a name and namespace. Istio’s Helm procedure separates the installation into components. The base chart supplies Istio custom resource definitions and related shared resources. Those definitions must exist before the control plane and mesh configuration resources that depend on them. The discovery chart installs `istiod`, the control plane service that distributes configuration and workload certificates.

Installation order matters because Kubernetes cannot create a custom resource before its custom resource definition is registered. Applying the control plane first can produce failures that look like invalid Istio configuration even though the actual issue is missing API types. A sound procedure installs base, checks that the release is deployed, installs `istiod`, and checks that release and deployment status are healthy.

Istio’s official Helm guide also describes optional charts such as the gateway chart and the CNI plugin. They are separate components with their own placement and configuration decisions. A gateway is not automatically required just because the control plane exists. The CNI plugin has an ordering requirement: if the design uses it, install it at the documented point before proceeding with the control plane. Follow the version-specific guide for the exact release and chart values.

### Repository and version alignment

Before installing, add or inspect the Istio chart repository according to the official release instructions. Review the chart versions that Helm will resolve. A team may pin a chart version for repeatability and should avoid silently combining versions across components. The examples use Istio v1.26. Check the release documentation before a change because chart repositories can change over time.

Helm values customize a chart. `helm show values` can display a chart’s supported values, but a setting for one component may not apply to another chart. Keep values files scoped and reviewed. Do not assume that a value used by `istiod` also configures the gateway. A small, explicit values file is easier to reason about than a long command line with many overrides.

### Choose Helm when release tracking fits operations

Helm is useful when a team wants standard chart lifecycle commands and release records for each component. `istioctl` offers an Istio-specific installation workflow with profiles and a configuration API. The tools can both install Istio, but their ownership and configuration models differ. Do not install the same resources independently with both tools unless following a documented migration process. Competing managers can disagree about field ownership, pruning, and the intended source of truth.

A Helm release in deployed status is an important checkpoint, but it does not prove that the control plane pods are ready or that the data plane is configured. Check the release, Kubernetes deployment, pods, service, and relevant events. If a chart install times out, inspect the cause before repeating it. A timeout may leave resources present, and a second attempt can complicate diagnosis.

| Component or method | Purpose | Operational sequence |
|---|---|---|
| `istio/base` chart | Installs shared resources including CRDs | Install before components that use Istio APIs |
| `istio/istiod` chart | Installs the control plane | Install after base is deployed |
| `istio/gateway` chart | Installs a gateway deployment | Add only when ingress or egress design requires it |
| `istioctl install` | Istio-specific installer with profiles | Use its own configuration and lifecycle workflow |

## How it works in practice

The engineer has a new cluster with Helm configured for the correct context. First, verify the context and release plan. Add the official Istio chart repository using the documented repository URL for the selected release, then refresh repository metadata. The commands below show the Helm component sequence from the official installation guide. Use the chart version corresponding to the chosen Istio release in an operational runbook.

Install the base chart and create its namespace if needed:

```sh
helm install istio-base istio/base \
  --namespace istio-system \
  --create-namespace
```

Check the release:

```sh
helm list --namespace istio-system
helm status istio-base --namespace istio-system
```

Confirm the base release is deployed before moving on. If the target installation is revisioned, follow the version-specific guide and include its required revision settings for the base chart. The simple example omits revision-specific values because the ticket describes a default installation.

Install the control plane only after the base step succeeds:

```sh
helm install istiod istio/istiod \
  --namespace istio-system \
  --wait
```

`--wait` asks Helm to wait for resources to become ready within its configured timeout. It does not replace independent verification. Check both Helm and Kubernetes:

```sh
helm status istiod --namespace istio-system
kubectl get deployments,pods,services --namespace istio-system
kubectl get events --namespace istio-system --sort-by=.lastTimestamp
```

Compare the deployed release and workload state with the ticket. If the deployment is not ready, inspect pod events, image availability, resource requests, and cluster admission errors. Do not proceed to workload enrollment or install an optional gateway until the control plane is healthy.

If ingress is required, create a dedicated namespace and install the gateway chart as a separate release using approved values. Check the namespace labels and gateway configuration with the version-specific guide. This staged sequence lets the operator identify whether a problem belongs to shared APIs, the control plane, or the gateway component.

An alternative is `istioctl install`, which selects an installation profile and applies a consolidated Istio configuration. It is not a Helm release. Keep one management approach authoritative for the same resource set. During a planned transition, follow Istio’s documented adoption or migration guidance, back up relevant resources, and review ownership implications before making changes.

:::warning Common pitfalls
- **Installing `istiod` before the base chart.** The required API definitions may be missing; wait until the base release is deployed.
- **Assuming Helm status means every pod is healthy.** Check deployments, pods, services, and recent events as separate evidence.
- **Installing a gateway without a requirement.** Treat gateways as optional components with separate exposure and configuration decisions.
- **Using mismatched chart versions.** Pin the release family and review each chart version before installation.
- **Managing the same resources with Helm and `istioctl` at once.** Select an authoritative manager or use a documented migration plan.
- **Repeating a failed install without inspecting leftovers.** Examine release state and Kubernetes resources before retrying.
:::

:::exam-lens Exam focus
- Explain why the Istio base chart precedes the control plane chart.
- Recognize Helm release names, namespaces, and status commands.
- Distinguish the base, control-plane, and optional gateway components.
- Select Helm when chart-based lifecycle tracking matches the operational model.
- Verify both Helm release state and Kubernetes workload readiness.
:::

```oca-lab
{
  "id": "ica-l-002-helm-order-branch",
  "type": "branch",
  "title": "Install Helm components in dependency order",
  "prompt": "Use the recorded release, namespace, and readiness evidence to choose the next controlled administration step.",
  "start": "sequence",
  "nodes": {
    "sequence": {
      "prompt": "The change ticket calls for a new v1.26 installation. `istio-base` is absent, and no Istio CRDs are established. What should the operator do first?",
      "choices": [
        {
          "label": "Install the matching `istio/base` chart as the base release, then verify its Helm status and CRDs before installing `istiod`.",
          "verdict": "best",
          "outcome": "Base definitions are established before dependent control plane resources",
          "explain": "The base chart supplies CRDs needed by later Istio resources. Verify the pinned chart version, release name, namespace, and CRD establishment before moving to the control plane.",
          "next": "controlplane"
        },
        {
          "label": "Install `istiod` first, then install the base chart if Kubernetes reports unknown kinds.",
          "verdict": "avoid",
          "outcome": "The dependency order is reversed",
          "explain": "The control plane can depend on Istio API definitions. Installing it first can fail for a predictable dependency reason and complicate diagnosis."
        }
      ]
    },
    "controlplane": {
      "prompt": "The base release is deployed and the required CRDs report Established. The `istiod` release is still absent. What is the next step?",
      "choices": [
        {
          "label": "Install the gateway chart because gateways create the API definitions used by `istiod`.",
          "verdict": "avoid",
          "outcome": "An optional traffic component is mistaken for a prerequisite",
          "explain": "A gateway is a separately selected component and does not replace the base chart’s CRDs. Follow the documented chart sequence for the selected installation."
        },
        {
          "label": "Install the matching `istiod` chart in the planned namespace, then inspect Helm status and the Deployment readiness.",
          "verdict": "best",
          "outcome": "The control plane follows the verified base release",
          "explain": "The base release and CRDs are now in place. Install the matching control plane and verify both Helm’s release state and Kubernetes workload readiness before adding optional components."
        }
      ]
    }
  }
}
```

:::predict The `istiod` chart install reports that an Istio custom resource kind is unknown, while the Kubernetes API is otherwise healthy. Helm shows no deployed `istio-base` release in the target namespace. What is the next corrective action?
Install the matching Istio base chart first and verify that its CRDs are established, then install or retry `istiod` using the same pinned release and intended namespace. The evidence points to missing API definitions, not a bad control plane value or a general API outage. Confirm the CRDs and release status before proceeding.
:::

## Summary

- Helm installs Istio as separate component releases.
- Install base resources before `istiod` so required API definitions exist.
- Add gateways or CNI only when the design requires them and follow documented order.
- Keep chart versions aligned with the selected Istio release.
- A deployed Helm release is one check, not complete health evidence.
- Avoid competing ownership between Helm and `istioctl` for the same resources.
