---
id: cca-l-016
exam: cilium-cca
objective_ids:
- cilium-cca-service-mesh-3
lang: en
title: Choose a safe path from Ingress to Gateway API
summary: Evaluate API capabilities, controller prerequisites, and migration evidence before changing a production
  ingress design.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/network/servicemesh/gateway-api/gateway-api/
  title: Gateway API Support (Cilium)
  checked: '2026-12-13'
  expect:
  - kube-proxy replacement
  - The Cilium operator watches all Gateway API resources
- url: https://docs.cilium.io/en/stable/network/servicemesh/ingress/
  title: Kubernetes Ingress Support (Cilium)
  checked: '2026-12-13'
  expect:
  - standard Kubernetes Ingress resource definition
  - shared mode saves resources
- url: https://kubernetes.io/docs/concepts/services-networking/gateway/
  title: Gateway API (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Gateway API is an add-on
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

## Scenario

A healthcare software team is replacing an aging edge proxy in a maintenance window. Its current Cilium Ingress routes work, but annotations differ across namespaces and no one can identify who may change shared listeners. The change request proposes moving every Ingress to Gateway API at once. The on-call engineer must decide whether to migrate now, what dependencies to prove first, and how to contain a failure.

## What you need to know

### API choice follows requirements

Ingress remains a valid choice for straightforward HTTP and HTTPS routing. It uses a familiar Kubernetes resource and a controller selected through `ingressClassName`. Cilium supports the standard Ingress resource definition with class `cilium`, including path routing and TLS termination. Existing users may also find controller annotations in their manifests. Those annotations can be useful, but they couple configuration to a controller and should be inventoried before an API change.

Gateway API is useful when the team needs a more expressive API with resource boundaries that map to different owners. The platform can manage a Gateway and its listener policy. Service teams can manage HTTPRoutes that attach under permitted rules. Other route resources express traffic protocols supported by the controller. This design creates clearer review boundaries, but it introduces more objects and relationships to troubleshoot.

The right decision is not a blanket rule that Gateway API always replaces Ingress. Ask whether the existing route needs a capability that the current Ingress controller cannot provide cleanly. Ask whether separating listener authority from application routing solves an actual governance problem. Check whether Cilium supports the required Gateway API feature in the installed release. If basic hostname and path rules meet the need, retaining Ingress can be the lower-risk choice.

### Controller capability is part of the design

Kubernetes APIs describe desired state. A controller watches resources and implements that state. Installing Gateway API CRDs only makes resource types available to the API server. It does not configure Cilium to process those resources or guarantee that a route reaches a backend. Cilium's documentation identifies kube-proxy replacement and the L7 proxy as Gateway API prerequisites. It also documents a default LoadBalancer Service for a Gateway. The environment must provide that service or use a supported alternative.

Cilium's Ingress controller also relies on kube-proxy replacement and the L7 proxy. It creates a LoadBalancer Service by default, with documented configuration options for shared or dedicated load balancers. Shared mode can conserve infrastructure resources; dedicated mode can reduce conflicts such as overlapping path prefixes. Changing the mode may reassign an address and terminate active backend connections during reconfiguration. A migration plan must account for exposure and connection impact, not just manifest conversion.

Gateway API's richer model does not erase operational differences among implementations. Confirm API versions and feature support against Cilium's current documentation. Cilium currently publishes a supported Gateway API version and a list of supported resources. Experimental fields may require experimental CRDs. Standard and experimental channels should not be mixed casually in production; select the channel based on the feature requirement and the organization's change policy.

### Treat migration as a sequence of evidence gates

A safe migration starts with an inventory. Record Ingress class, hostnames, path types, backend Services and ports, TLS secrets, annotations, load balancer mode, addresses, DNS records, and any controller-specific behavior. Classify each item as directly representable, requiring a different Gateway API resource, requiring a documented Cilium extension, or unresolved. Keep a test case for each externally visible route.

Next, validate platform readiness separately from application rules. Verify CRDs, Cilium configuration, controller health, address allocation, and certificate access. A Gateway may be accepted while not programmed, or it may be programmed without the route you expected. A route may be accepted while its backend reference is unresolved. Each signal narrows a different part of the fault domain.

Migrate a low-risk hostname first. Keep the old path available for a defined rollback window if address and DNS arrangements permit. Avoid two controllers claiming the same hostname or address without an intentional traffic split. Update DNS or upstream load balancer configuration only after the new address is stable and checks pass. Roll back by restoring the known-good route and traffic mapping, not by deleting unrelated cluster resources.

| Decision factor | Keep Ingress | Adopt Gateway API |
|---|---|---|
| Existing routes are simple and stable | Strong fit | Adds objects and migration work |
| Teams need separate listener and route ownership | May need conventions and annotations | Explicit resource split and attachment policy |
| A route feature is required | Verify controller-specific support | Verify the route type and field support in Cilium |
| Edge address changes are constrained | Avoid unnecessary exposure change | Plan address allocation and DNS transition |
| Multiple implementations are used | Standard Ingress behavior may still vary by controller | Gateway API improves common modeling, but conformance and feature support still need review |

## How it works in practice

The engineer stages a route for `portal.example.org` while keeping the existing Ingress for `legacy.example.org`. The platform team first confirms CRDs and enables Gateway API in its supported Cilium configuration. It creates a Gateway with a controlled listener. The application team creates an HTTPRoute referencing the platform Gateway and the existing in-namespace Service. The exact resources and values must match the installed Cilium and Gateway API versions.

Before applying, translate each old rule into a test matrix: hostname, path, expected backend, TLS certificate, and response check. Include a negative case, such as a path that should not match. Review whether the existing Ingress uses annotations for rewrites, timeouts, authentication, or other behavior. Do not silently drop such settings because there is no one-to-one mapping in the base Ingress API.

After applying, inspect controller and resource state:

```sh
kubectl get crd gateways.gateway.networking.k8s.io
kubectl get gatewayclass
kubectl get gateway -A
kubectl describe gateway public-web -n edge-system
kubectl get httproute -A
kubectl describe httproute portal -n portal
kubectl get service -n edge-system
```

A missing CRD indicates an installation problem. A GatewayClass mismatch means the intended controller may not own the Gateway. A Gateway without `Programmed=True` needs controller or configuration investigation. No address often means the LoadBalancer Service lacks an implementation or allocation. Listener status reports how many routes attached successfully. On the route, `Accepted` and `ResolvedRefs` answer different questions: the first concerns route acceptance, while the second checks references such as the backend Service.

Only then send a request through the expected address with the intended hostname. For a test environment, `curl --resolve portal.example.org:443:203.0.113.20 https://portal.example.org/health` supplies a temporary name-to-address mapping for the request. Replace the documentation-only address with the approved test address. Verify the certificate presented, response status, backend identity, and expected path behavior. The request should traverse the actual exposure path, because an in-cluster request may bypass the public load balancer or firewall.

Record the result, assigned address, applied manifest revision, conditions, and rollback mapping in the change ticket. Then migrate a second hostname only after the first has completed its observation period. The ticket should name a stop condition, such as unresolved references, a certificate mismatch, or unexpected backend responses. This reduces the chance that a conversion error becomes a multi-service outage.

## Common pitfalls

- **Bulk-converting annotations mechanically.** Inventory their behavior and map each one to a supported field or an explicit design decision.
- **Assuming CRDs enable the controller.** Check Cilium's feature configuration and prerequisites separately.
- **Ignoring address management.** Confirm the Gateway Service receives an address and understand DNS or upstream changes.
- **Testing only from inside the cluster.** Validate the client path, TLS certificate, hostname, and intended backend externally.
- **Changing shared and dedicated exposure modes during the same migration.** Separate changes so an address or connection interruption has a clear cause.
- **Removing the old route before proving the new one.** Keep a tested rollback mapping until the route is stable.

## Exam focus

- Select Gateway API when role separation or richer typed routing addresses a stated requirement.
- Recognize that Ingress remains suitable for basic HTTP and HTTPS routes.
- Explain why controller support, CRDs, L7 proxy configuration, and address allocation affect the choice.
- Interpret Gateway and HTTPRoute conditions as separate evidence during troubleshooting.
- Identify migration risks around annotations, listener attachment, load balancer addresses, TLS, and rollback.

## Summary

- API selection should match routing needs, ownership boundaries, and supported controller behavior.
- Ingress is simpler for basic routes, while Gateway API makes infrastructure and route ownership explicit.
- CRDs, Cilium configuration, and an external address path are separate prerequisites.
- Migrate one route at a time with status checks, client tests, and a defined rollback path.
- A valid Kubernetes object alone does not prove that users can reach the expected backend.
