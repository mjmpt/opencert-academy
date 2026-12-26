---
id: ica-l-004
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-2
lang: en
title: Install ambient components and enroll workloads
summary: Install ambient control and data plane components in order, verify readiness,
  then enroll a workload namespace safely.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/ambient/install/helm/
  title: Install ambient mode with Helm
  checked: '2026-12-13'
  expect:
  - base chart
  - ztunnel chart
- url: https://istio.io/latest/docs/ambient/overview/
  title: Ambient mode overview
  checked: '2026-12-13'
  expect:
  - The ztunnel (Zero Trust tunnel) component is a purpose-built, per-node proxy
  - Waypoint proxies run outside of application pods
- url: https://istio.io/latest/docs/ambient/usage/add-workloads/
  title: Add workloads to the mesh
  checked: '2026-12-13'
  expect:
  - there is no need to restart applications
  - istio.io/dataplane-mode=ambient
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
A software company is enabling ambient mode for a new staging cluster before a production rollout. The change ticket requires an installation sequence, an explicit workload enrollment step, and evidence that traffic is being handled by the intended data plane. The operator must also preserve a safe removal path because the staging cluster hosts integration tests.
:::

## What you need to know

### Components have distinct jobs

Ambient installation is not a single proxy deployment. The base chart installs Istio custom resource definitions and cluster roles. Istiod provides the control plane that configures proxies. The CNI node agent detects ambient workloads and configures traffic redirection between pods and the ztunnel node proxy. The ztunnel chart deploys the ambient node proxy. A waypoint is an additional Envoy deployment used when workloads need Layer 7 functions.

The order follows dependencies. Base components come first. The control plane and CNI node agent are installed before ztunnel in the documented Helm workflow. The waypoint is not a prerequisite for every ambient workload. Install one when the workload's required features call for Layer 7 processing. An ingress gateway is a separate choice for north-south traffic and is not the same thing as ambient enrollment.

### Helm values and profiles

Istio's ambient Helm instructions recommend Helm for production ambient installation because components are packaged separately. That separation gives operators control over upgrade steps for the control plane and data plane components. The `profile=ambient` value configures ambient settings for the applicable charts. Helm profiles set groups of values; they do not behave exactly like `istioctl` profiles that group components to install or remove. Do not copy flags from one installation method into another without checking the chart documentation.

Helm values can be supplied as individual `--set` parameters or through a values file. A file is easier to review and reuse for a controlled environment, while command line settings may be suitable for a small, explicit change. Record the chart version and values used so a future operator can reproduce the deployment. Validate the chart configuration against the target Istio release rather than mixing latest documentation examples with an older exam or cluster version.

The Kubernetes Gateway API CRDs are not present on most clusters by default. They are required only if the deployment uses that API. The ambient installation guide demonstrates checking for the Gateway API CRD and installing the required release when absent. Installing unrelated CRDs “just in case” broadens the change without helping a mesh that does not use them.

### Enrollment is a separate action

Installing ambient components makes the cluster capable of ambient mode. It does not automatically put every namespace or pod into the ambient data plane. Workload enrollment uses the documented namespace or pod label. That boundary allows a gradual rollout and limits the scope of initial testing. After enrolling existing workloads, use the rollout process to ensure pods are configured for the selected mode.

Readiness must be checked at more than one layer. Helm release status shows whether releases deployed. Kubernetes pod status shows whether the node agents, control plane, and ztunnel pods are ready. Application probes and service requests show whether enrolled workloads can communicate. A running ztunnel pod is necessary evidence, but it does not prove that the correct namespace is enrolled or that application policy is effective.

| Component or action | Purpose | Evidence to collect |
| --- | --- | --- |
| `base` chart | Installs Istio CRDs and cluster roles | Helm release is deployed; expected CRDs exist |
| `istiod` chart | Supplies the mesh control plane | Control plane pods are ready |
| `cni` chart | Detects ambient pods and configures redirection | CNI pods are ready on nodes; enrollment events are healthy |
| `ztunnel` chart | Provides the ambient per-node proxy | ztunnel pods are ready on workload nodes |
| Namespace enrollment | Selects workloads for ambient data plane | Target pods restart or are reconciled and pass traffic tests |
| Waypoint, if needed | Supplies selected Layer 7 functions | Requests exercise the waypoint and expected L7 policy |

### Removal can affect live traffic

Before removing ambient components, first remove enrolled workloads from the ambient data plane using the documented cleanup procedure. Istio's Helm guidance warns that uninstalling CNI or ztunnel does not remove existing traffic redirection rules from enrolled pods. Removing those components too early can interrupt workload connectivity. The operational order matters just as much as the installation order.

## How it works in practice

The staging operator checks cluster access, platform prerequisites, and the Helm client before changing the cluster. The operator configures the Istio chart repository and updates its index:

```shell
helm repo add istio https://blob.istio.io/istio-release/charts
helm repo update
```

The team pins versions in its change record and uses a reviewed values file where configuration needs to persist. The following commands show the documented component order. They are illustrative; production automation should use the organization's pinned chart versions and reviewed values.

```shell
helm install istio-base istio/base -n istio-system --create-namespace --wait
helm install istiod istio/istiod -n istio-system --set profile=ambient --wait
helm install istio-cni istio/cni -n istio-system --set profile=ambient --wait
helm install ztunnel istio/ztunnel -n istio-system --wait
```

If the team uses Kubernetes Gateway API, it checks that the required CRDs are installed before applying Gateway resources. If it does not use the API, it leaves that cluster wide change out of the ticket. It also decides separately whether an ingress gateway chart is needed. A Gateway API based design may not require a separately managed Istio ingress gateway chart.

After the Helm operations return, the operator inspects release status and pods:

```shell
helm ls -n istio-system
kubectl get pods -n istio-system
```

The operator confirms that the base, control plane, CNI, and ztunnel releases are deployed and that relevant pods are ready. If a node agent is not ready on a node where workloads run, the team stops before enrollment. This avoids turning a component health problem into an application connectivity incident.

The change then enrolls only the test namespace and exercises both a successful and a denied request. A representative enrollment command is:

```shell
kubectl label namespace integration istio.io/dataplane-mode=ambient
kubectl get pods -n integration
```

Ambient enrollment does not require restarting application pods. Teams should follow the current enrollment and migration guide for their version and workload controller. The operator records which test client called which service, which authorization result was expected, and the observed application response. For a service needing HTTP routing or Layer 7 authorization, the ticket adds a waypoint and tests that route separately.

If the test fails, the team checks the namespace label, the workload's pod state, CNI and ztunnel health on relevant nodes, and the policy or waypoint configuration. It does not immediately delete ztunnel as a troubleshooting shortcut. First it determines whether the failure belongs to control plane configuration, node redirection, workload readiness, or application behavior.

For cleanup, the operator removes the namespace or pod enrollment labels using the documented process, verifies application connectivity, and only then considers removing ambient charts. The platform team retains the CRDs unless its change explicitly includes their removal and all dependent resources are understood. Chart uninstall alone does not remove CRDs by design. This distinction prevents a cleanup task from unexpectedly deleting API definitions used by other teams.

:::warning Common pitfalls
- Installing charts in an arbitrary order. Install base before other components and follow the documented dependency sequence.
- Assuming installation enrolls every application. Ambient support and workload enrollment are separate operations.
- Declaring success from Helm status alone. Check pods, node coverage, workload readiness, and real service traffic.
- Installing a waypoint for every workload. Add one when Layer 7 requirements need it; ztunnel covers the baseline Layer 4 overlay.
- Removing CNI or ztunnel while workloads remain enrolled. Unenroll workloads and verify their traffic path first.
- Deleting Istio CRDs during routine chart removal. Helm chart deletion does not remove them automatically, and their removal can affect custom resources.
:::

:::exam-lens Exam focus
- Know the roles of base, istiod, CNI, ztunnel, and optional waypoint components.
- Recognize the documented ambient Helm sequence and that base components are installed first.
- Separate cluster capability installation from namespace or pod enrollment.
- Verify control plane, node data plane, and workload traffic before expanding rollout scope.
- Apply safe cleanup ordering so redirection dependencies do not disappear beneath enrolled workloads.
:::

```oca-lab
{
  "id": "ica-l-004-ambient-enrollment-branch",
  "type": "branch",
  "title": "Validate ambient installation and enrollment",
  "prompt": "Use the recorded release, namespace, and readiness evidence to choose the next controlled administration step.",
  "start": "ready",
  "nodes": {
    "ready": {
      "prompt": "Helm reports the ambient component releases deployed, but the ztunnel DaemonSet has one unavailable pod on a node hosting the pilot. Should the operator enroll the production namespace?",
      "choices": [
        {
          "label": "Enroll production and rely on the remaining ztunnel pods to cover the node.",
          "verdict": "avoid",
          "outcome": "Enrollment would expand before node coverage is healthy",
          "explain": "Ambient readiness must be checked across the nodes relevant to the workload. Resolve the unavailable pod and inspect its events before expanding the change."
        },
        {
          "label": "Hold enrollment, inspect the affected pod and node events, and verify ztunnel readiness across the pilot nodes.",
          "verdict": "best",
          "outcome": "The data plane is checked before workloads enter it",
          "explain": "A release-level deployed status can coexist with a node-level problem. Establish healthy ztunnel coverage before enrolling workloads.",
          "next": "enroll"
        }
      ]
    },
    "enroll": {
      "prompt": "The pilot nodes are healthy. A namespace has no `istio.io/dataplane-mode=ambient` label, and its application needs only Layer 4 connectivity. What is the next safe action?",
      "choices": [
        {
          "label": "Apply the documented ambient enrollment label to the pilot namespace and verify a representative workload’s traffic path.",
          "verdict": "best",
          "outcome": "Enrollment is explicit and validated at workload level",
          "explain": "The label opts the namespace into ambient mode. Validate actual workload behavior after enrollment; node proxy readiness alone does not prove that the namespace joined."
        },
        {
          "label": "Install a waypoint first because every ambient workload requires one for basic connectivity.",
          "verdict": "avoid",
          "outcome": "An optional Layer 7 component is treated as mandatory",
          "explain": "Ambient workloads can use the Layer 4 secure overlay without a waypoint. Add a waypoint when Layer 7 features are required by the workload."
        }
      ]
    }
  }
}
```

:::predict After ambient installation, the ztunnel DaemonSet is ready on every node, but a test namespace has no ambient enrollment label and its traffic does not appear in mesh observations. Is this evidence of a failed ztunnel installation?
No. The DaemonSet readiness proves the node proxy is present, while the missing namespace enrollment explains why the workload is outside ambient mode. Check the namespace and pod state, apply the documented ambient enrollment label to the intended namespace, and verify a representative workload’s traffic and proxy path. Add a waypoint only if the workload requires Layer 7 behavior.
:::

## Summary

- Ambient mode requires distinct control plane and data plane components.
- Base, istiod, CNI, and ztunnel have different responsibilities and an installation order.
- Enrollment is explicit and can be limited to a namespace or workload group.
- Waypoints are optional and serve workloads that need Layer 7 features.
- Unenroll and verify workloads before removing ambient components.
