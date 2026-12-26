---
id: ica-l-028
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-troubleshooting-3
lang: en
title: Follow a request through the data plane
summary: Use proxy status and Envoy configuration to locate the point where a request
  diverges from its intended route.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/ops/diagnostic-tools/proxy-cmd/
  title: Debugging Envoy and Istiod (Istio)
  checked: '2026-12-13'
  expect:
  - SYNCED
- url: https://istio.io/latest/docs/ops/common-problems/
  title: Common Problems (Istio)
  checked: '2026-12-13'
  expect:
  - Common Problems
  - troubleshooting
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
A media company deploys a new `DestinationRule` for its catalog service. Requests from one client deployment return connection errors, while requests from a second namespace succeed. The operator needs to determine whether traffic reaches the expected proxy, whether Envoy has a matching route and cluster, and whether usable endpoints are present.
:::

## What you need to know

### Treat the request as a path

A mesh request crosses several boundaries. The application resolves a service name and opens a connection. In sidecar mode, outbound traffic is redirected to the client pod's Envoy proxy. Envoy selects a listener and route, chooses a cluster, and sends traffic to an endpoint. The receiving workload's proxy then handles inbound traffic before the application receives it. An ingress gateway adds another proxy hop for external requests. A failure at any point can look like an application timeout, so identify the source pod, destination, port, protocol, and time before inspecting configuration.

Istio provides `istioctl proxy-status` to view mesh synchronization and `istioctl proxy-config` to inspect generated Envoy configuration. The first helps locate a proxy with a distribution issue. The second shows what a particular proxy has installed. Inspect the client proxy first for an outbound failure, then inspect the server proxy if evidence shows the request reached the destination workload. In ambient mode, use the relevant ztunnel or waypoint diagnostics for that path; sidecar commands alone do not describe every ambient dataplane hop.

### Understand the Envoy objects

Listeners accept traffic on addresses and ports. HTTP listeners use route configuration to match hosts and paths. A route selects a cluster. Clusters describe upstream destinations and discovery behavior. Endpoints are the actual addresses available to a cluster. A route can exist while its cluster has no healthy endpoints. A healthy endpoint list does not help if the request selects a different cluster. Follow the dependency chain rather than dumping every proxy object without a question.

A `DestinationRule` influences policy for traffic after service discovery, including subsets and connection settings. A `VirtualService` selects routing behavior. If a subset name in the route has no corresponding labels on destination workloads, the resulting cluster may have no usable endpoints. A policy object can be valid YAML and still produce a path that does not match the operator's assumptions. Compare the route's destination host and subset with the rule and with workload labels.

### Read proxy diagnostics in context

Choose the exact pod and namespace. Names without a namespace can accidentally target a resource in the current context or a different workload. `proxy-config routes` can reveal the route selected for a host, while `proxy-config clusters` shows whether the corresponding cluster exists. `proxy-config endpoints` can show the addresses and health reported for a cluster. These commands are read-only observations of the proxy's current configuration. They do not repair the resource or force a new update.

When a proxy is missing expected configuration, compare its `proxy-status` row with a healthy peer. If the affected proxy is stale, investigate its control-plane connection and delivery state. If it is synchronized, compare the installed listener, route, cluster, and endpoints. Differences between equivalent replicas can expose rollout skew, workload labels, namespace scope, or selection differences. Capture outputs before changes and repeat the same commands after the correction.

### Separate mesh failure from application failure

A successful proxy connection does not prove that the application returned the expected response. Envoy may connect to an endpoint that returns an application error. Conversely, an application container can be healthy while the proxy has no route or endpoint. Correlate application logs, pod readiness, Kubernetes service endpoints, and proxy diagnostics. Use a request identifier if the application emits one, and keep the source and destination namespaces explicit.

A direct pod request can be useful as a controlled comparison, but it changes the path and may bypass policy or routing behavior. Treat it as a diagnostic experiment, not as evidence that the normal service path works. Do not disable mesh security or traffic policy broadly to see whether errors disappear. Narrow, reversible observations are safer and preserve useful evidence.

## How it works in practice

The failing client pod is `catalog-ui-7d9c8b7f5d-q2m8n` in namespace `storefront`. The destination service is `catalog` in namespace `inventory`, port `8080`. First locate the proxy and verify delivery:

```sh
istioctl proxy-status
istioctl proxy-config routes catalog-ui-7d9c8b7f5d-q2m8n -n storefront
istioctl proxy-config clusters catalog-ui-7d9c8b7f5d-q2m8n -n storefront
```

Assume the route selects `outbound|8080|v2|catalog.inventory.svc.cluster.local`. The cluster exists, but the endpoint command shows no addresses. Inspect the matching `DestinationRule` subset labels and the destination pods' labels. If the subset expects `version: v2` while the pods carry `track: v2`, Envoy cannot use those pods for that subset. Correct the selector or workload labels through the approved configuration path, then verify the route, cluster, and endpoints again.

To inspect endpoint membership for a specific cluster, run:

```sh
istioctl proxy-config endpoints catalog-ui-7d9c8b7f5d-q2m8n -n storefront \
  --cluster 'outbound|8080|v2|catalog.inventory.svc.cluster.local'
```

Read the output with the request path in mind. If endpoints are present and healthy but requests still fail, inspect destination-side inbound configuration, application logs, protocol expectations, and network policy. If the client has no route for the host, inspect the service and routing resources before changing endpoint health settings. A cluster name is a clue about the selected subset, not a guarantee that the application supports that version.

### Where to look by symptom

| Observation | Next inspection | Likely question |
|---|---|---|
| Proxy is stale in `proxy-status` | Connection and Istiod distribution evidence | Why has this proxy not acknowledged its configuration? |
| Route is absent | Listener, host match, and routing resources | Does this proxy select the expected host and gateway? |
| Route exists, cluster absent | Cluster view and destination host/subset | Does the route refer to a configured destination? |
| Cluster exists, endpoints empty | Endpoint view, labels, and service discovery | Do eligible workloads match the subset? |
| Healthy endpoints, errors continue | Destination proxy and application logs | Did the request reach the app, and what did it return? |

:::warning Common pitfalls
- **Inspecting an arbitrary replica.** Use the exact source pod from the failing request and compare it with a healthy peer.
- **Stopping after finding a route.** Continue to the selected cluster and its endpoint list.
- **Assuming a cluster with no endpoints means Istiod is down.** Check service membership and subset labels first.
- **Using a direct pod call as proof of mesh success.** It may bypass the route or policy under investigation.
- **Dumping all proxy state without a hypothesis.** Follow listener, route, cluster, and endpoint evidence in order.
:::

:::exam-lens Exam focus
- Identify the roles of listeners, routes, clusters, and endpoints in Envoy configuration.
- Select `proxy-status` to find synchronization issues and `proxy-config` to inspect installed state.
- Trace a subset route to its cluster and available endpoint addresses.
- Separate control-plane delivery, proxy routing, network reachability, and application response problems.
:::

:::predict A catalog request fails from storefront pod catalog-ui-7d9c8b7f5d-q2m8n. Its proxy route selects outbound|8080|v2|catalog.inventory.svc.cluster.local, the cluster exists, and the endpoint view is empty. The DestinationRule subset requires version=v2, but all ready catalog pods carry track=v2. A second namespace succeeds through a different route. Is this primarily a route, cluster, endpoint, or application failure, and what should be verified before changing labels?
The endpoint membership is the leading failure stage. The client has a matching route and cluster, but the subset selector expects version=v2 while ready pods carry track=v2, so those pods do not qualify. Verify the live DestinationRule, service selectors, pod labels, and intended subset contract with the service owner before correcting the reviewed source configuration. The successful second namespace is not proof this path is healthy because it selects a different route. Recheck the endpoint list and controlled request after correction.
:::

## Summary

- Diagnose a specific request path using its source pod, destination, port, and namespace.
- `proxy-status` shows synchronization; `proxy-config` shows generated proxy state.
- A route must lead to a cluster with usable endpoints for upstream traffic to proceed.
- Compare configuration and labels when subsets produce no endpoints.
- Use controlled comparisons without disabling policy or changing the path unknowingly.
