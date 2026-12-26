---
id: ica-l-003
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-2
lang: en
title: Select a data plane for a workload group
summary: Compare sidecar and ambient data planes by workload behavior, feature needs, rollout boundaries, and operational
  ownership.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/overview/dataplane-modes/
  title: Istio data plane modes
  checked: '2026-12-13'
  expect:
  - sidecar mode
  - ambient mode
- url: https://istio.io/latest/docs/ambient/overview/
  title: Ambient mode overview
  checked: '2026-12-13'
  expect:
  - At the base, the ztunnel secure overlay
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
A regional retailer runs hundreds of small Kubernetes services and wants mesh encryption without changing each application deployment. A few checkout services also rely on HTTP routing rules and request level authorization. The platform team must select a data plane that supports both groups while keeping the rollout reversible.
:::

## What you need to know

### Sidecar mode

In sidecar mode, an Envoy proxy runs alongside an application container in each enrolled pod. The proxy participates in the workload's inbound and outbound traffic path. Istio can program that proxy with routing, security, and telemetry configuration from the control plane. The application does not need to implement those mesh behaviors itself, but its pod does carry an additional proxy container and its resources.

The sidecar model places the proxy boundary close to each workload. That can be useful when the team needs per workload Layer 7 behavior, or when its existing operating model already manages sidecar injection and proxy lifecycle. A sidecar also means proxy resource requests, startup readiness, and version compatibility are part of the application pod's operating considerations. A pod that is not enrolled does not get the sidecar's interception simply because Istio is installed in the cluster.

### Ambient mode

Ambient mode separates the data plane into node level and optional workload independent components. The ztunnel proxy runs per node and supplies the secure Layer 4 overlay for enrolled workloads. It handles workload identity, mutual TLS, Layer 4 authorization, and telemetry. It does not terminate application HTTP traffic or inspect HTTP headers.

When a workload needs Layer 7 functions, the operator can deploy a waypoint proxy. A waypoint runs outside application pods and is managed and scaled separately. This makes ambient a layered model: ztunnel provides the baseline secure transport, while waypoints provide selected Layer 7 behavior. A workload that only needs the baseline does not need a waypoint. Do not assume that ambient automatically gives every workload the same Layer 7 capabilities as a sidecar configuration.

Istio's documentation allows sidecar and ambient workloads to coexist in a mesh that supports ambient mode. That gives teams a migration path. Coexistence does not remove the need to identify which workloads are enrolled in which mode, test policy behavior, and understand where traffic is intercepted. Treat the mode choice as an explicit property of each rollout group rather than a cluster wide assumption.

### Choose by behavior and constraints

Start from the traffic features and operational boundary. If the requirement is encrypted workload to workload transport and Layer 4 authorization, ztunnel can meet the baseline ambient use case. If the requirement includes HTTP route matching or Layer 7 authorization in ambient, plan for a waypoint. If the existing deployment depends on per pod Envoy behavior or an extension that the team has validated only with sidecars, retain sidecars until that dependency is verified against ambient.

Also consider how the organization deploys workloads. Ambient avoids adding a proxy container to each application pod, but introduces node agents and their CNI traffic redirection. Sidecars put proxy lifecycle beside each workload and can make resource effects visible per pod. Neither choice eliminates operational work. They move it to different places.

| Decision factor | Sidecar mode | Ambient mode |
| --- | --- | --- |
| Proxy placement | Envoy alongside each enrolled application | ztunnel per node, with optional waypoints outside application pods |
| Baseline traffic function | Proxy handles traffic for its workload | ztunnel provides secure Layer 4 overlay |
| Layer 7 behavior | Available through sidecar configuration | Requires a waypoint for features that need Layer 7 processing |
| Application pod footprint | Includes a proxy container | No sidecar container is added for ambient enrollment |
| Operational attention | Injection, proxy resources, and pod lifecycle | Node agent, redirection, ztunnel, and optional waypoint lifecycle |
| Migration option | Can coexist with ambient workloads | Can be enabled for selected workloads in a supported mesh |

These are architectural distinctions, not a universal performance ranking. Capacity, network plugins, policy requirements, and Istio version all affect the result. Verify the supported installation procedure and behavior for the target cluster and release before changing a production workload.

## How it works in practice

The retailer divides its services into two rollout groups. Catalog and inventory need authenticated encrypted service traffic and Layer 4 policy. Checkout needs HTTP based traffic shifting and a request path authorization rule. The team records those requirements before labeling any namespace.

First, the platform engineers install Istio with ambient support using the release's documented procedure. They validate the control plane, CNI node agent, and ztunnel health in a staging cluster. They confirm that the cluster's platform prerequisites and networking behavior are compatible. They do not begin by enrolling every production namespace.

Next, the team selects a low risk catalog namespace and enables ambient enrollment using the documented namespace label:

```shell
kubectl label namespace catalog istio.io/dataplane-mode=ambient
kubectl get pods -n catalog
```

Ambient enrollment does not require an application restart. The operator still checks workload health, confirms ztunnel is present on the nodes that host the workloads, and exercises a request between catalog services. A successful label command alone is not evidence that the traffic path works.

The team tests identity and policy behavior with a permitted request and a denied request. It checks service telemetry and application health, then watches for connection errors and latency changes. If a node lacks a healthy ztunnel or redirection is not configured correctly, the issue can affect traffic despite application containers appearing healthy. The platform team therefore treats node level components as part of the workload's dependency chain.

Checkout has an additional requirement: HTTP route based traffic shifting. The team deploys a waypoint for the required service account or namespace scope using the current waypoint guide. It then applies the routing configuration and verifies that requests follow the intended path. If the checkout feature requires Layer 7 processing, the waypoint is a deliberate dependency. The team tests that behavior separately from the baseline ztunnel overlay.

For rollback, the platform team removes ambient enrollment through its controlled rollout procedure and returns the workload group to its previously selected mode. It first verifies that the replacement data path is healthy, then drains or restarts workloads as required by the deployment. The exact transition steps depend on the migration guide and the installed version. Operators should not improvise by deleting node components while workloads still depend on their redirection state.

During review, the change request should show the target namespace, selected mode, required Layer 7 features, policy tests, health signals, and rollback trigger. That makes the decision auditable. It also exposes a common hidden dependency: a team may say it needs “the mesh” when its actual requirement is a particular HTTP policy or extension. Naming that requirement prevents both overprovisioning and a failed migration.

:::warning Common pitfalls
- Choosing ambient because it removes per pod proxies, then assuming HTTP routing works without a waypoint. Map every required feature to its data plane component before enrollment.
- Treating ztunnel as a replacement for every Envoy function. Ztunnel handles Layer 3 and Layer 4 duties, not application HTTP termination or header parsing.
- Enrolling a namespace and skipping verification. Confirm the actual traffic path and workload health after the label is applied.
- Assuming an installed Istio control plane means every pod is meshed. Enrollment and injection or ambient labeling determine which workloads participate.
- Migrating all services in one change. Start with a low risk group, test policy and telemetry, and expand only after the rollback path is clear.
- Comparing modes only by proxy count. Include CNI redirection, node agents, optional waypoints, resource requests, and operational ownership in the design review.
:::

:::exam-lens Exam focus
- Distinguish the per pod Envoy placement used by sidecar mode from the ambient node proxy model.
- Associate ztunnel with secure Layer 4 traffic handling and waypoints with Layer 7 capabilities.
- Recognize that sidecar and ambient workloads can coexist in a mesh that supports ambient mode.
- Select a mode from concrete application requirements and operational constraints, not from a blanket claim that one mode is always better.
- Include enrollment, component health, policy behavior, and rollback in an installation decision.
:::

:::predict A namespace enrolled in ambient mode has working encrypted service connections, but a requirement calls for HTTP header based authorization. The team proposes changing the namespace label to sidecar mode immediately. What evidence should guide the next design step?
Confirm that the requirement is genuinely Layer 7 and identify the workload scope, then evaluate an ambient waypoint for that scope or a planned sidecar migration using the version’s documented feature support. ztunnel provides the Layer 4 secure overlay and cannot inspect HTTP headers. Existing success at Layer 4 does not satisfy the separate HTTP policy requirement.
:::

## Summary

- Sidecar mode places an Envoy proxy beside each enrolled workload.
- Ambient mode uses ztunnel on nodes for the secure Layer 4 overlay.
- Waypoints run outside application pods and supply required Layer 7 behavior.
- A mesh can support workloads using both data plane modes.
- Choose and verify the mode against each workload group's feature and operations needs.
