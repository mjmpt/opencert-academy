---
id: cca-l-024
exam: cilium-cca
exam_version: Not stated on the current public exam page or exam-language guide
objective_ids:
- cilium-cca-cluster-mesh-2
lang: en
title: Cross-cluster service discovery and balancing
summary: Compare MCS-API and Global Services, then validate exported endpoints and traffic.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/network/clustermesh/load-balancing/
  title: Load-balancing & Service Discovery, Cilium documentation
  checked: '2026-12-13'
  expect:
  - two options for cross-cluster service discovery and load-balancing
  - consistent global service properties
  - different Service properties in each cluster
- url: https://docs.cilium.io/en/stable/network/clustermesh/setup/
  title: Setting up Cluster Mesh, Cilium documentation
  checked: '2026-12-13'
  expect:
  - 'mcsapi:'
  - cilium clustermesh status --context $CLUSTER1 --wait
  - connectivity test in multi cluster mode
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
A retail company runs the same checkout service in two Kubernetes clusters. During a regional maintenance, the on-call engineer wants consumers in the first cluster to reach approved backends in the second, while preserving clear service ownership and a predictable DNS name. The team must choose between Cilium Global Services and the Multi-Cluster Services API, then verify which endpoints are actually available.
:::

## What you need to know

### Two supported approaches
Cilium documents two options for cross-cluster service discovery and load balancing: the Kubernetes SIG Multicluster MCS-API and Cilium Global Services. They can be used separately or together when the environment and service design justify both. They solve related needs but expose different configuration models, so choose based on the service contract rather than treating them as interchangeable labels.

MCS-API uses Kubernetes `ServiceExport` and `ServiceImport` resources. It offers consistent global service properties, status condition reporting, and a dedicated `clusterset.local` DNS domain. CoreDNS configuration is required for this domain; Cilium can manage that configuration automatically when its CoreDNS auto-configuration is enabled. MCS-API suits teams that want the standard resource model and explicit export/import lifecycle across clusters.

Global Services use Cilium-specific annotations on Kubernetes Services. This can be simpler in some environments, particularly when each cluster should retain different Service properties or the operator needs finer control over which backends are shared. Because it is Cilium-specific, teams should document the annotation behavior and ownership clearly. Do not select it solely because the word “global” sounds like universal discovery. The service still must be deliberately configured and consumers still require network policy permission.

### Discovery is not application readiness
Cross-cluster service discovery makes service information available through the selected model. Load balancing makes eligible backends available to consumers. Neither feature proves that an application can serve a particular request, that its data is current, or that a remote path meets a latency objective. Readiness probes, application health, database replication, and workload capacity remain separate considerations.

Use affinity controls when locality matters. Cilium documentation identifies service affinity controls to prefer local or remote backends. A local preference can reduce cross-region traffic, while remote backends may improve availability or capacity. The operator should understand the failure behavior: a preference is a routing choice, not a guarantee that remote endpoints are healthy. Test the desired behavior under both normal and degraded conditions.

The MCS-API and Global Services models can both coexist in an environment, but that does not mean every service needs both. Duplicating exposure mechanisms for the same workload may make ownership and troubleshooting harder. Define one authoritative publication model per service unless there is a specific migration or compatibility reason to support more than one. Record which cluster exports the service, which clusters import or consume it, and how the consumer resolves the service name.

| Capability | MCS-API | Global Services |
| --- | --- | --- |
| Configuration model | `ServiceExport` and `ServiceImport` resources | Cilium Service annotations |
| DNS behavior | Dedicated `clusterset.local` domain | Cilium global service behavior |
| Higher-level status conditions | Provided by the API model | Not the cited differentiator |
| Per-cluster Service properties | More consistent global properties | Different local properties can be useful |
| Good fit | Standardized multicluster service workflow | Direct annotation control or granular backend sharing |

### Dependencies that affect the outcome
Service discovery builds on a functioning Cluster Mesh. The clusters need working connectivity, unique cluster identity, compatible versions and datapath settings, and synchronized state. A service can be correctly exported but still fail if remote nodes cannot route pod traffic or policies deny the flow. Diagnose the service publication model and the underlying mesh separately.

For MCS-API, verify that the required CRDs and controllers are present in the supported installation, that the export exists in the source cluster, and that the importing cluster reports the expected resource state. The dedicated DNS suffix depends on the documented CoreDNS configuration. A DNS failure and an unreachable endpoint are different faults: resolve the name first, then inspect routing and policy.

For Global Services, inspect the Service metadata and ensure that the desired service is annotated consistently with the intended sharing behavior. Granular backend sharing can help avoid exporting every endpoint, but it also means that the annotation and cluster configuration must be reviewed together. Avoid copying annotations blindly between environments. Production and staging may have different cluster membership and trust boundaries.

## How it works in practice

A checkout team wants the `checkout` Service in `store-west` to be discoverable from `store-east`. The platform owner first confirms that Cluster Mesh is connected and that a test pod can reach remote pod addresses. The team chooses MCS-API because both clusters follow the standard export/import workflow and need a stable service-set DNS convention. It enables the required MCS support and DNS configuration through its managed Cilium configuration, following the current installation guide for its release.

The service owner publishes the service intentionally in the source cluster. A simplified resource shape is:

```yaml
apiVersion: multicluster.x-k8s.io/v1alpha1
kind: ServiceExport
metadata:
  name: checkout
  namespace: retail
```

This declaration is illustrative of the MCS resource model; validate the installed CRD API version against the Kubernetes and Cilium versions in use. The operator confirms an import representation in the consumer cluster and checks the exported service using the documented `clusterset.local` name. The team does not assume that merely creating the export proves end-to-end availability. It checks status conditions, DNS resolution, endpoint selection, policy, and an application-level request.

If the same team instead needs separate Service properties by region and direct control over shared backends, it evaluates Global Services. It configures the Cilium-specific Service annotations described by the applicable Cilium documentation, then verifies from a consumer pod which cluster endpoints are eligible. This is especially important during a rollout: a stale or unintended backend can receive traffic even when the local Service looks healthy.

The operator records a baseline with one healthy local backend and one healthy remote backend. A controlled test confirms the expected selection behavior. Next, the team simulates a planned regional drain and watches whether traffic stays local, shifts remote, or fails according to the affinity and available endpoint settings. The test is bounded, reversible, and coordinated with the application owner. It validates the intended behavior without using live customer traffic as the first experiment.

For incident diagnosis, follow the request path in order. Confirm that the consumer resolves the intended name. Confirm that the imported service or global-service state reflects the expected source. Check whether endpoints are present and healthy. Finally check reachability and policy. This sequence prevents a DNS workaround from hiding a missing export or a routing failure. Capture the cluster contexts and resource names in the ticket so another operator can reproduce the inspection.

### Worked diagnostic: follow the publication path in order

The source cluster has a `ServiceExport` for `checkout`, and the consumer sees a `ServiceImport`, but the expected `clusterset.local` name does not resolve. This points to a discovery step that should be checked before endpoint reachability. Verify the supported MCS resources and the documented CoreDNS configuration in the consumer cluster. Do not switch publication models solely because the lookup failed. Once the name resolves, check that the imported service has the intended endpoints, then verify route and policy, and finally make a controlled application request. This ordering keeps a DNS issue from being confused with an unavailable remote backend or a denied flow.

```oca-lab
{
  "id": "cca-l-024-mcs-discovery-triage",
  "type": "branch",
  "title": "Trace a cross-cluster service failure",
  "prompt": "Separate name discovery from endpoint reachability.",
  "start": "dns",
  "nodes": {
    "dns": {
      "prompt": "The source cluster has a ServiceExport and the consumer has a ServiceImport, but the expected clusterset.local name does not resolve. What should be checked first?",
      "choices": [
        {"label": "Verify the supported MCS resources and the documented CoreDNS configuration in the consumer cluster.", "next": "path", "verdict": "best", "outcome": "Check the discovery dependency", "explain": "MCS-API uses the clusterset.local domain, which depends on the documented CoreDNS setup. Export and import objects alone do not prove resolution."},
        {"label": "Replace the MCS resources with Global Services without checking DNS or the service contract.", "verdict": "avoid", "outcome": "Switch models before locating the fault", "explain": "The evidence points to name resolution. Global Services is a different publication model and does not fix a missing DNS dependency by itself."}
      ]
    },
    "path": {
      "prompt": "The service name now resolves, but the controlled request still fails. Which sequence best narrows the next fault?",
      "choices": [
        {"label": "Change affinity first, then export every service in both clusters so a backend is likely to answer.", "verdict": "avoid", "outcome": "Broaden publication without diagnosis", "explain": "Affinity and broad export do not identify whether endpoints, routing, policy, or application health is failing."},
        {"label": "Check imported endpoint readiness, then mesh routing and policy, then the application response.", "verdict": "best", "outcome": "Continue along the request path", "explain": "After DNS succeeds, endpoint, reachability, policy, and application checks distinguish separate failure layers."}
      ]
    }
  },
  "trademark": "Illustrative, simulated cross-cluster service troubleshooting exercise."
}
```

:::predict `ServiceExport` and `ServiceImport` are present, but a consumer lookup for the expected `clusterset.local` service name fails. Which dependency should be checked first? If the name later resolves but the request still fails, where should diagnosis continue?
First verify the required CoreDNS configuration and the MCS resource state in the consumer cluster. After successful resolution, inspect endpoint availability, then mesh routing and policy, followed by application response. Do not treat export or import presence as proof of end-to-end readiness.
:::

:::warning Common pitfalls
- **Treating MCS-API and Global Services as identical.** Compare their resource and annotation models, then select the model that fits ownership and service requirements.
- **Assuming export means healthy.** Verify status, DNS, endpoint readiness, routing, policy, and application response separately.
- **Forgetting CoreDNS configuration.** The `clusterset.local` domain requires the documented DNS setup.
- **Publishing every service by default.** Export only intended services and document consumers and ownership.
- **Confusing affinity with health checking.** A local or remote preference does not replace endpoint and application health validation.
:::

:::exam-lens Exam focus
- Match MCS-API with `ServiceExport`, `ServiceImport`, status conditions, and `clusterset.local`.
- Match Global Services with Cilium Service annotations and finer backend-sharing control.
- Explain that either option or both may be used depending on needs and environment.
- Separate service discovery from datapath reachability, policy, and application readiness.
- Choose an appropriate validation sequence for DNS, endpoints, routing, and policy.
:::

## Summary

- Cluster Mesh supports MCS-API and Cilium Global Services for cross-cluster discovery and load balancing.
- MCS-API uses export/import resources and a dedicated DNS domain with CoreDNS requirements.
- Global Services use Cilium annotations and can allow different local Service properties or backend sharing.
- Select a publication model deliberately and preserve service ownership.
- Verify discovery, endpoints, routing, policy, and application health as distinct steps.
- Affinity influences backend preference but does not guarantee application availability.
