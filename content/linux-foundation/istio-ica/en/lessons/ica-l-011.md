---
id: ica-l-011
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-2
lang: en
title: Route mesh requests by host, path, and workload version
summary: Use VirtualService matches and destinations to select the intended in-mesh
  service endpoint.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/request-routing/
  title: Request Routing (Istio)
  checked: '2026-12-13'
  expect:
  - PathPrefix
- url: https://istio.io/latest/docs/reference/config/networking/virtual-service/
  title: Virtual Service reference (Istio)
  checked: '2026-12-13'
  expect:
  - VirtualService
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
A regional online retailer runs `checkout` and `catalog` inside one Kubernetes cluster. A new search interface should reach `catalog` only when callers request `/v2/search`; existing product pages must continue using the stable handler. The service team needs a mesh route that distinguishes the request shape without changing Kubernetes Services or exposing the route at the ingress.
:::

## What you need to know

### A route describes a request decision

Istio uses a `VirtualService` to express routing rules for traffic addressed to one or more hosts. The host identifies the service name the caller uses. An HTTP route can then match request attributes, such as a URI prefix or header, and send matching traffic to a destination. This separates the stable service identity from the decision about which workload receives a request.

For in-mesh HTTP traffic, a request to `catalog.shop.svc.cluster.local` can be matched and routed to a destination host and optional subset. A destination can name a Kubernetes service, while a subset is a named group of its endpoints defined elsewhere in a `DestinationRule`. This lesson focuses on the routing decision. The subset is useful when a team has already labeled workload versions and configured the corresponding destination policy.

Routes are evaluated in order. A specific condition should appear before a broad catch-all. If a broad prefix match is first, a later specialized match may never be considered for requests it already captures. Treat the route list as executable policy, not as an unordered collection of examples.

### Match the layer that expresses the requirement

URI matching can use exact, prefix, or regular-expression forms. Header matching can select requests carrying a value, and method matching can distinguish verbs. These are HTTP-level decisions. A TCP route instead matches a port and forwards a connection without interpreting HTTP paths. Choose the protocol-aware route that fits the request and ensure the service port is recognized as HTTP by the mesh configuration.

Host matching and URI matching solve different problems. A host selects the service name or domain to which the rule applies. A URI condition narrows requests for that host. A header condition can support controlled behavior such as sending requests with a testing header to a test subset. Such a header is a routing signal, not proof of user identity. Authentication and authorization remain separate controls.

When a route names multiple destinations with weights, Istio distributes traffic among those destinations according to the configured proportions. That is a traffic shifting pattern. A route with a single destination and a request match is ordinary request routing. Keep these ideas distinct when diagnosing unexpected destinations.

### Scope and ownership matter

A `VirtualService` may be scoped by its namespace and may reference hosts that are visible through service discovery. Teams should confirm the service host spelling and namespace before applying a route. A short Kubernetes service name can resolve differently depending on where the resource is placed. Using a fully qualified service name in examples makes the intended destination explicit.

Multiple routing resources can affect the same host, and gateways can also be attached to a `VirtualService`. For internal-only behavior, avoid attaching an ingress gateway as a gateway unless external entry traffic is intended. Mesh routing is not the same as configuring an ingress gateway listener. A request can be valid inside the mesh while remaining unreachable from outside the cluster.

## How it works in practice

The retailer has a Kubernetes Service named `catalog` in namespace `shop`. Its pods all carry the stable application label. The team first checks that the service port is HTTP and that callers address the same service host used in the rule. Then it creates a route with the narrow URI condition first and a default destination second:

```yaml
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: catalog-routes
  namespace: shop
spec:
  hosts:
    - catalog.shop.svc.cluster.local
  http:
    - match:
        - uri:
            prefix: /v2/search
      route:
        - destination:
            host: catalog.shop.svc.cluster.local
            port:
              number: 8080
    - route:
        - destination:
            host: catalog.shop.svc.cluster.local
            port:
              number: 8080
```

This example shows the decision point, but both destinations currently reach the same service. The application must serve the requested path. Routing does not create an endpoint or rewrite application behavior by itself. A more useful rollout can point the matched path to a named subset, provided the `DestinationRule` defines that subset and the corresponding pods have matching labels.

The operator applies and inspects the resource in a controlled environment:

```sh
kubectl apply -f catalog-routes.yaml
kubectl get virtualservice catalog-routes -n shop -o yaml
istioctl analyze -n shop
```

Next, the operator sends a request from a mesh workload and checks the response plus proxy configuration or access logs. A successful `kubectl apply` only confirms that Kubernetes accepted the object. It does not prove that the route matches the request, that the destination has healthy endpoints, or that the selected port speaks HTTP. The validation should include a request for `/v2/search`, a request for a normal page, and a request from a caller in the actual namespace.

If the team wants requests with `x-preview: enabled` to use a preview subset, it can add a header match before the default route. The route should be narrowly scoped to the intended host and should not rely on a client-controlled header for access control. A caller could set that header unless another control prevents it.

### Comparison: route match and destination

| Element | Question it answers | Example |
|---|---|---|
| `hosts` | Which service or domain does this rule cover? | `catalog.shop.svc.cluster.local` |
| `match` | Which requests take this route? | URI prefix `/v2/search` |
| `route.destination.host` | Which service receives the matched request? | `catalog.shop.svc.cluster.local` |
| `route.destination.subset` | Which named endpoint group receives it? | `preview`, defined in a `DestinationRule` |
| `gateways` | Which gateway or mesh context uses the rule? | Omitted for the mesh default context |

### Reading the request path

For an internal call, the client chooses a service host and sends an HTTP request with a path. Istio’s data plane receives the request and applies the route configuration delivered by the control plane. If a match succeeds, the proxy forwards to the configured destination. If no specialized match succeeds, a later default route can handle the request. The application still receives a normal request unless the route explicitly changes supported request properties.

This model provides a useful troubleshooting sequence. Confirm the request host and path first. Confirm the `VirtualService` host covers that name. Read HTTP routes in order. Check that the selected destination and port correspond to an existing service. If a subset is present, inspect its selector labels and endpoint membership through the associated `DestinationRule` and Kubernetes objects.

```oca-lab
{
  "id": "ica-l-011-decision-lab",
  "title": "Trace and verify the service change",
  "type": "branch",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A /v2/search request reaches stable. The broad /v2 route is first and both endpoint groups are ready. What change should come first?",
      "choices": [
        {
          "label": "Move the specific /v2/search rule before the broad /v2 route.",
          "verdict": "best",
          "next": "second",
          "outcome": "Search requests can reach the specific rule.",
          "explain": "Ordered rules can let the broad match capture the request first."
        },
        {
          "label": "Remove stable so only one group remains.",
          "verdict": "avoid",
          "outcome": "Ordinary users lose their stable destination.",
          "explain": "Removing healthy stable endpoints creates risk and does not correct route order."
        }
      ]
    },
    "second": {
      "prompt": "After reordering, what evidence closes the change?",
      "choices": [
        {
          "label": "Check only that Kubernetes accepted the object.",
          "verdict": "avoid",
          "outcome": "The selected backend remains unknown.",
          "explain": "Object acceptance does not prove which route handled traffic."
        },
        {
          "label": "Replay preview search, ordinary product, and unmatched requests and verify their destinations.",
          "verdict": "best",
          "outcome": "You verify both the exception and the fallback.",
          "explain": "Representative requests verify both the new match and fallback behavior."
        }
      ]
    }
  }
}
```

:::predict A checkout request to catalog.shop.svc.cluster.local with path /v2/search still reaches the stable handler; the VirtualService has a /v2/search rule after a broad /v2 prefix rule, and both destinations have healthy endpoints. What should be corrected?
Put the more specific /v2/search match before the broader /v2 match, then verify the destination of the specific rule and replay the same request. Healthy endpoints make backend failure less likely, while the ordered broad rule can capture the request before the specialized rule is evaluated. Do not change the Service selector or expose the route through ingress, because the evidence points to in-mesh rule ordering.
:::

:::warning Common pitfalls
- **Putting a catch-all first.** A broad route can capture traffic before a later path rule. Place specific matches earlier.
- **Using a service short name without checking namespace scope.** Write the fully qualified service host when clarity matters.
- **Assuming the route creates a version group.** Define the subset in a `DestinationRule` and label the target workloads.
- **Treating a header as authorization.** Headers can select traffic behavior, but access policy must be enforced separately.
- **Expecting a route to implement an application path.** The application must serve the URI or a configured rewrite must intentionally change it.
- **Calling a mesh-only rule an ingress configuration.** External traffic also needs the relevant gateway and listener configuration.
:::

:::exam-lens Exam focus
- Identify when to use HTTP URI, header, or method matching.
- Read route order and distinguish a specific rule from a default route.
- Trace a matched request from host through destination and optional subset.
- Separate internal mesh routing from ingress gateway exposure.
:::

## Summary

- A `VirtualService` associates hosts with ordered request-routing rules.
- HTTP matches select requests by attributes such as URI, header, or method.
- Destinations identify services, and optional subsets require matching policy configuration.
- A successful apply does not prove that a request matches or reaches healthy endpoints.
- Route selection is not authentication, authorization, or ingress exposure.
