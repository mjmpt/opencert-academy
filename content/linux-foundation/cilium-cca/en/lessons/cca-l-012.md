---
id: cca-l-012
exam: cilium-cca
objective_ids:
- cilium-cca-service-mesh-1
lang: en
title: Select a routing API during an ingress migration
summary: Compare Ingress and Gateway API when multiple teams share cluster entry points.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/network/servicemesh/gateway-api/gateway-api/
  title: Gateway API Support (Cilium)
  checked: '2026-12-13'
  expect:
  - designed to be role-oriented, portable, expressive, and extensible
  - The below CRDs from Gateway API
- url: https://docs.cilium.io/en/stable/network/servicemesh/ingress/
  title: Kubernetes Ingress Support (Cilium)
  checked: '2026-12-13'
  expect:
  - shared loadbalancer for all Ingress resources
  - active connections to backends of the Ingress may be terminated
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Not stated on the current public exam page or exam-language guide
---

:::brief Scenario
A healthcare software company has six product teams sharing a Cilium cluster. Each team submits changes to one centrally managed Ingress, and reviews are delayed because listener ownership and application routing are mixed together. The platform group is evaluating Gateway API for a staged migration while keeping the existing customer endpoints stable.
:::

## What you need to know

### Ingress describes a compact routing rule

The Kubernetes Ingress API gives teams a common way to describe HTTP entry rules. Cilium recognizes the standard Ingress resource when its controller is enabled and selected, for example with `ingressClassName: cilium`. An Ingress can define host and path matches and direct traffic to service backends. Cilium supports TLS termination through this controller. Its documentation also describes shared and dedicated load balancer modes.

In shared mode, multiple Ingress resources use a shared load balancer configuration. That can reduce the number of external load balancer resources, but the shared configuration creates coordination concerns. Cilium documents possible conflicts such as overlapping path prefixes. Dedicated mode gives an Ingress a separate load balancer, which can avoid some shared-resource conflicts but uses more separate exposure resources. Changing a resource's load balancer mode can reconfigure its address and may terminate active backend connections. That makes a mode change a planned migration, not a harmless formatting edit.

Ingress remains appropriate when its compact model matches the team’s responsibilities and routing needs. Existing automation, policy review, and operator familiarity are useful operational facts. The exam decision is to choose based on requirements, not on the assumption that one API must replace the other in every cluster.

### Gateway API separates responsibilities

Gateway API defines multiple resources for service networking. A GatewayClass selects the controller implementation. A Gateway describes a listener and the infrastructure entry point. An HTTPRoute carries application-level matching and forwarding rules and attaches to a Gateway under the controller’s attachment rules. This structure makes ownership boundaries easier to express. A platform team can manage the shared Gateway while application teams propose route resources for their services.

The role-oriented model does not remove the need for review. The platform team still decides which listeners are exposed, which namespaces can attach routes, how hostnames are allocated, and how changes are audited. Application route authors still need to coordinate DNS, backend service names, TLS ownership, and rollout timing. The API makes separation clearer, but organizational policy must define the permitted boundary.

Gateway API also has a separately versioned set of custom resource definitions. The cluster must have the needed CRDs and a controller that supports the versions and features in use. Cilium documentation identifies the resources it supports. Standard and experimental release channels are distinct. Experimental fields may have a different stability expectation, so an operator should verify the channel before choosing an example manifest. A controller upgrade and a CRD upgrade should be planned together using the relevant compatibility guidance.

### Preserve the service contract during migration

An ingress migration is successful when clients continue to reach the intended applications with the expected hostname, paths, TLS behavior, and response semantics. The API object is an implementation detail from a client’s point of view, but its address and route behavior can affect clients during a transition. Inventory current hosts, path precedence, certificates, backend services, health checks, and DNS TTL or change procedures before recreating rules.

Do not assume that translating every Ingress field has a direct one-to-one mapping. Compare desired behavior with features supported by the installed controller. Test overlapping paths and host matches explicitly. If a team depends on a controller-specific annotation, identify the equivalent behavior or decide to keep that route on Ingress until a supported replacement exists. Removing an annotation without an equivalent may alter traffic even if the new resource is valid.

## How it works in practice

For the company, start with a route inventory rather than immediately replacing the shared object. List each hostname, path, backend service, TLS secret or certificate source, and owning team. Mark duplicate hosts or ambiguous path prefixes. Have the platform group identify which listener settings must remain centrally controlled. Have product teams confirm their backend service names and health checks.

Build a migration matrix for one low-risk service. For example:

| Existing behavior | Validation before migration | Target ownership |
|---|---|---|
| `portal.example.net` on HTTPS | Certificate and DNS target confirmed | Platform owns listener, portal team owns route |
| `/account` to `account-web` | Prefix behavior and service port tested | Portal team owns HTTPRoute |
| `/reports` to `reporting-api` | API readiness and authentication checked | Reports team owns HTTPRoute |
| Shared edge address | Load balancer and rollback method documented | Platform team owns Gateway |

In a test namespace, confirm the required Gateway API CRDs are present and that Cilium is configured for Gateway support. Cilium documentation lists prerequisites including kube-proxy replacement, the L7 proxy, and an exposure path for the Gateway service. Apply a GatewayClass and Gateway that match the supported Cilium configuration, then attach one HTTPRoute. Verify that the controller reports the route as accepted or programmed where status conditions are available. Confirm that the backend service has ready endpoints before testing traffic.

Do not cut DNS over just because the route object was accepted. Send requests to the test address with the intended Host header and paths. Validate the TLS certificate from the client view, then check application logs to confirm which backend handled each request. Compare response codes and headers with the existing route. If a proxy or DNS change is required, schedule it with an explicit rollback value and a named operator.

For production, migrate one hostname or a controlled subset at a time. Keep the prior Ingress configuration available during the observation window. Make the cutover reversible and monitor both connection errors and application-level failures. Avoid changing Ingress load balancer mode in the same change unless necessary, because the documented reconfiguration can cause address reassignment and terminate active connections. Close the migration only after the service owners confirm that client behavior, alerting, and operational ownership are correct.

## Comparison

| Decision area | Ingress | Gateway API |
|---|---|---|
| Main resource shape | One resource describes host and path rules | Related resources split class, listener, and route |
| Team boundary | Often combines listener and application rule ownership | Can delegate route ownership while centralizing Gateway control |
| Shared exposure | Cilium offers shared or dedicated Ingress load balancer modes | Gateway represents an entry point with attached routes |
| Migration concern | Shared prefix conflicts and mode changes can affect traffic | CRD version, controller support, attachment, and feature channel must align |
| Good selection signal | Existing workflow is simple and fits its needs | Teams need a clearer role split or extensible routing model |

### Worked diagnostic: follow the route condition that is failing

Suppose a migrated HTTPRoute exists and the Gateway is programmed, but traffic does not reach the application. Read the route's parent status and separate `Accepted` from `ResolvedRefs`. If the route is not accepted, check that it references the intended Gateway and listener and that the listener permits the route's namespace and kind. If it is accepted but references are unresolved, check the exact backend Service name, namespace, and port, and review whether a cross-namespace reference requires an approved ReferenceGrant.

Only after the controller accepts the route and resolves its references should you move to address, DNS, TLS, and client-path checks. Compare one known positive path and one negative path with the old Ingress behavior. Keep the old route available during the agreed rollback window when the traffic mapping allows it. This sequence identifies the failing handoff without deleting unrelated Gateway resources or loosening attachment policy.

:::predict The new HTTPRoute reports `Accepted=True` but `ResolvedRefs=False`. Its backend reference names `pricing-api`, while the Service in the application namespace is named `pricing`. Should you widen `allowedRoutes` or recreate the Gateway?
No. The condition and object names point to an unresolved backend reference. Confirm the intended Service name, namespace, and port, correct the route reference through review, and recheck `ResolvedRefs`. Do not change listener attachment permissions or Gateway infrastructure to address a backend reference mismatch.
:::

:::warning Common pitfalls
- **Migrating every hostname at once.** Move a low-risk route first and verify behavior before expanding the change.
- **Assuming route acceptance proves client reachability.** Check the service address, DNS, TLS, backend endpoints, and real requests.
- **Ignoring Ingress path overlap.** Inventory prefixes and test their precedence before consolidating or splitting routes.
- **Changing load balancer mode without a traffic plan.** Address reassignment or connection termination may occur during reconfiguration.
- **Using a Gateway API field without checking its channel.** Confirm the installed CRDs and Cilium support for that field.
:::

:::exam-lens Exam focus
- Explain when a compact Ingress resource meets a straightforward routing requirement.
- Identify Gateway API's role-oriented separation of shared Gateway and application route.
- Compare the APIs using ownership, extensibility, existing workflow, and controller support.
- Recognize migration checks for CRDs, exposure, route attachment, DNS, TLS, and backend health.
:::

## Summary

- Ingress and Gateway API can both provide ingress routing with Cilium.
- Cilium Ingress supports shared and dedicated load balancer modes, each with operational tradeoffs.
- Gateway API separates controller selection, listener infrastructure, and application route rules.
- A safe migration preserves host, path, TLS, and backend behavior while changing one route at a time.
- Confirm CRDs, controller support, resource status, external reachability, and rollback before production cutover.
