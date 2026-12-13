---
id: cca-l-011
exam: cilium-cca
objective_ids:
- cilium-cca-service-mesh-1
lang: en
title: Route an application with Cilium Ingress or Gateway API
summary: Choose an ingress routing resource based on the scope and routing behavior the cluster team needs.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/network/servicemesh/ingress/
  title: Kubernetes Ingress Support (Cilium)
  checked: '2026-12-13'
  expect:
  - standard Kubernetes Ingress resource definition
  - path-based routing and for TLS termination
- url: https://docs.cilium.io/en/stable/network/servicemesh/gateway-api/gateway-api/
  title: Gateway API Support (Cilium)
  checked: '2026-12-13'
  expect:
  - designed to be role-oriented, portable, expressive, and extensible
  - Cilium supports Gateway API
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

A regional retailer runs a web storefront and an order API in one Kubernetes cluster. The operations ticket asks for HTTPS at the edge and path routing for `/shop` and `/orders`. The platform team already uses Cilium and wants to choose a resource that fits this small, centrally operated entry point.

## What you need to know

### The routing decision

Kubernetes Ingress is the familiar API for HTTP and HTTPS entry into services. Cilium can implement this resource when its Ingress controller is enabled. The resource identifies the class of controller that should act on it, names hosts and paths, and directs matching requests toward service backends. In Cilium, `ingressClassName: cilium` selects the Cilium implementation. Cilium also accepts the older class annotation for backward compatibility, but a new manifest should use the current field.

Ingress works well when the need is a conventional host and path map, the organization has an established Ingress workflow, and a single platform group owns the routing objects. It can terminate TLS and route based on HTTP paths. The API is intentionally compact. When teams need richer traffic management or a clearer division of responsibility between infrastructure operators and application teams, evaluate Gateway API.

Gateway API models service networking through a set of related resources. A GatewayClass identifies a controller implementation. A Gateway represents a deployed listener configuration. An HTTPRoute describes application routing rules and attaches to a Gateway. This separation lets a platform operator provide an approved shared entry point while an application team manages routes within its permitted namespace or attachment scope. The model is role-oriented, and it is designed for portability and extension across implementations.

Do not treat the two choices as independent data planes. Cilium implements both through its L7 proxy capabilities. Its documentation lists prerequisites for each, including kube-proxy replacement and the L7 proxy. A Gateway created in a cluster still depends on the environment being able to expose its service. By default, the Cilium Gateway API controller creates a LoadBalancer service, so the cluster needs a way to provide that service type. Cilium Ingress also creates a LoadBalancer service by default, with configuration alternatives described in its documentation.

### Match the API to the ownership model

The choice is not simply “old API versus new API.” Start with who owns the listener, who owns application routes, and what behavior is required. If one team maintains a few stable host and path rules, Ingress may meet the need with less resource coordination. If platform operators and application owners need distinct resources and permissions, Gateway API expresses that division more clearly.

Next, check the exact feature needed against the installed Cilium and Gateway API versions. Gateway API is versioned independently from Cilium. A cluster may have a Cilium controller but lack the Gateway API custom resource definitions. Cilium’s support page names the resource types it supports and the version current to that documentation. Experimental channel resources and fields have a different stability level from standard channel resources. Do not select an experimental feature simply because a sample manifest exists.

The route still needs a reachable address and a healthy backend service. A syntactically valid route does not establish that DNS points to the right address, that a load balancer can allocate an address, or that pods are ready. Treat the routing object as one part of the end-to-end path. Check its accepted or programmed status conditions where provided, then test from a client path that resembles actual use.

## How it works in practice

For the retailer’s simple request, first check whether Cilium Ingress is enabled and whether its exposure mode fits the cluster. Confirm that the Ingress class is explicitly set. A representative object could look like this:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: storefront
  namespace: retail
spec:
  ingressClassName: cilium
  rules:
    - host: shop.example.net
      http:
        paths:
          - path: /shop
            pathType: Prefix
            backend:
              service:
                name: shop-web
                port:
                  number: 8080
          - path: /orders
            pathType: Prefix
            backend:
              service:
                name: orders-api
                port:
                  number: 8080
```

This example makes the host and prefix paths visible in one resource. It is not a complete TLS configuration, and the service names and ports must match objects in the namespace. Before applying it, inspect the active Ingress controller settings and confirm that the cluster can expose the controller service. Then apply the reviewed manifest and inspect the resulting resource and service:

```sh
kubectl apply -f storefront-ingress.yaml
kubectl -n retail get ingress storefront
kubectl -n kube-system get svc
```

After the address is available, ensure the DNS record resolves to the intended edge address. Use a request with the target host header to check each path. A failure at `/orders` may indicate a bad backend name, a service with no ready endpoints, or a route mismatch. It does not automatically mean that Cilium’s data plane is broken. Work from the client toward the backend and verify each handoff.

If the organization needs platform-controlled listeners and delegated routes, prototype the same application with Gateway API in a non-production namespace. The GatewayClass must refer to the Cilium controller, a Gateway defines the listener, and an HTTPRoute attaches rules to that Gateway. Confirm the required CRDs are installed before applying these objects. Use the supported standard API resources unless the requirement specifically depends on an experimental feature and the team accepts its lifecycle risk.

For either resource, distinguish configuration acceptance from successful application traffic. First confirm that the controller recognizes the object. Next verify the generated or selected service and its address. Finally send requests for a known host and path and check application logs or service endpoints. Record which team owns the DNS change, the routing object, the listener, and rollback. This avoids a common handoff failure where every team assumes another team controls the public hostname.

## Comparison

| Need | Kubernetes Ingress with Cilium | Gateway API with Cilium |
|---|---|---|
| Conventional host and path routing | Direct fit with a compact resource | Supported through Gateway and HTTPRoute resources |
| Platform and application ownership split | Often kept together in Ingress workflows | Explicit role-oriented resource model |
| Existing team standard | Useful when current tooling already centers on Ingress | Useful when adopting Gateway API as the shared interface |
| Prerequisite check | Cilium Ingress controller and exposure mode | Gateway API CRDs, Cilium support, and exposure mode |
| Behavioral scope | Standard Ingress routing and TLS termination | Resource set designed for more extensible service networking |

## Common pitfalls

- **Leaving the controller class implicit.** Set `ingressClassName` so the intended controller owns the resource.
- **Assuming the resource creates public reachability by itself.** Confirm the LoadBalancer, NodePort, or configured exposure path and DNS separately.
- **Confusing controller readiness with backend health.** Check service endpoints and perform a request after the controller accepts the rule.
- **Applying Gateway resources before installing their CRDs.** Verify the API types exist in the target cluster first.
- **Copying an experimental Gateway API example into a stable environment.** Confirm the release channel and controller support for each field.

## Exam focus

- Choose Ingress for straightforward host and path routing managed through the standard Ingress resource.
- Recognize Gateway API's split among GatewayClass, Gateway, and route resources.
- Relate the API choice to controller ownership, team boundaries, and feature requirements.
- Check controller prerequisites and external service exposure before diagnosing a route failure.

## Summary

- Cilium supports Kubernetes Ingress and Gateway API as ingress routing options.
- Ingress is a compact fit for conventional host and path rules.
- Gateway API separates controller class, listener configuration, and application routes.
- Both choices require a functioning Cilium configuration and a reachable exposure mechanism.
- Validate resource status, service address, DNS, backend endpoints, and real requests as separate steps.
