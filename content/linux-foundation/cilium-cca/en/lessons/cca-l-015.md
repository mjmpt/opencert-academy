---
id: cca-l-015
exam: cilium-cca
objective_ids:
- cilium-cca-service-mesh-3
lang: en
title: Separate gateway infrastructure from application routes
summary: Compare Gateway API role separation with the compact Ingress model, then select an API that fits a change
  owner and routing requirement.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/network/servicemesh/gateway-api/gateway-api/
  title: Gateway API Support (Cilium)
  checked: '2026-12-13'
  expect:
  - Gateway API is a Kubernetes SIG-Network subproject
  - Cilium supports Gateway API v1.6.3
- url: https://kubernetes.io/docs/concepts/services-networking/ingress/
  title: Ingress (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Ingress exposes HTTP and HTTPS routes
  - Ingress exposes HTTP and HTTPS routes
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

:::brief Scenario
A regional retailer has one public Cilium entry point for its storefront and account services. The network team owns addresses, TLS certificates, and listener exposure, while each application team owns its hostname and path rules. The current Ingress objects mix both responsibilities, so an application change can request a shared edge change. The platform lead must decide whether Gateway API better represents these ownership boundaries.
:::

## What you need to know

### The difference is in the API model

Kubernetes Ingress is a namespaced resource for HTTP and HTTPS routing. It is intentionally compact. An Ingress can name hosts, paths, backend Services, and TLS configuration, while an ingress controller supplies implementation behavior. The API does not include every traffic-management feature. Controller-specific annotations often fill those gaps, which can make a manifest depend on one implementation.

Gateway API uses multiple resources with explicit relationships. A `GatewayClass` identifies the controller implementation. A `Gateway` describes an instance of infrastructure, including listeners and the routes allowed to attach. A route such as `HTTPRoute` describes application traffic rules and refers to a parent Gateway. This separation lets infrastructure owners control listener exposure while route owners propose host and match rules.

Gateway API is not a replacement binary or a routing protocol. It is a Kubernetes API model. The controller still has to implement the resources, and the cluster must have the corresponding CRDs installed. Cilium's current documentation lists support for `GatewayClass`, `Gateway`, `HTTPRoute`, and other route types. Support details can change by Cilium version, so check the documentation for the version deployed rather than assuming every Gateway API field is implemented.

### Why role separation matters

Consider a shared HTTPS listener. The platform team can create a Gateway with a listener on port 443 and restrict which namespaces may attach routes. The storefront team can then manage an HTTPRoute in its own namespace. That team can change `/shop` routing without editing the shared listener or holding broad network privileges. A route attachment policy becomes part of the platform boundary.

This split improves review ownership, but it does not automatically grant safe access. The Gateway owner must choose allowed route namespaces and kinds deliberately. A route can reference a backend Service in its own namespace. Cross-namespace references have additional controls and may require a `ReferenceGrant`, depending on the reference. Review namespace permissions, listener hostname constraints, and route status before treating a route as active.

The resource split also helps platform migration. A team can keep the externally managed Gateway stable while moving an application route or changing its backend. However, a common API does not guarantee identical controller behavior. Gateway API is designed to improve portability and expressiveness, but implementations can have different supported features and operational requirements.

### Compare the two APIs by task

| Requirement | Ingress | Gateway API |
|---|---|---|
| Basic host and path routing | Directly represented in one resource | Represented in an HTTPRoute attached to a Gateway |
| Separate edge and application ownership | Often relies on convention or controller-specific setup | Explicit Gateway and route resources with attachment rules |
| Controller selection | `ingressClassName` selects an implementation | GatewayClass selects a controller, Gateway uses its class |
| Extended routing features | Commonly relies on annotations | Uses typed route resources and defined extension points |
| Existing small deployment | Often straightforward to retain | Requires CRDs, controller support, and a migration plan |
| Portability | Base API is broad but limited | Designed for richer portable networking APIs, subject to implementation support |

Use Ingress when its model meets the requirement and a migration would add complexity without a clear benefit. Use Gateway API when multiple owners need explicit separation, when the required route type is supported, or when the organization needs a structured path to richer routing. Do not select solely because the API is newer. Determine the actual supported feature set and the cost of operating the controller.

## How it works in practice

A platform team has already enabled Cilium Gateway API support and installed the standard CRDs. The exact installation choices depend on the cluster's Cilium version and networking setup. In this example, the platform defines a GatewayClass and a public Gateway in `edge-system`. An application route in `storefront` attaches to it. The example is illustrative: verify that listener policies, address allocation, and supported fields match the deployed Cilium version.

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: public-web
  namespace: edge-system
spec:
  gatewayClassName: cilium
  listeners:
  - name: https
    protocol: HTTPS
    port: 443
    hostname: shop.example.net
    tls:
      mode: Terminate
      certificateRefs:
      - name: shop-example-net
    allowedRoutes:
      namespaces:
        from: Selector
        selector:
          matchLabels:
            edge-access: public
      kinds:
      - group: gateway.networking.k8s.io
        kind: HTTPRoute
```

The namespace label is a platform-controlled attachment gate. It does not replace Kubernetes RBAC. Operators should prevent application teams from labeling arbitrary namespaces if doing so would expose the public listener.

An application team can define its route and point to a Service in the same namespace:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: storefront
  namespace: storefront
spec:
  parentRefs:
  - name: public-web
    namespace: edge-system
    sectionName: https
  hostnames:
  - shop.example.net
  rules:
  - matches:
    - path:
        type: PathPrefix
        value: /shop
    backendRefs:
    - name: web
      port: 8080
```

The change process is more than applying YAML. First, confirm that the cluster recognizes the resource kinds. If `kubectl` reports that `httproutes.gateway.networking.k8s.io` is unknown, the CRD is missing or not established. Second, confirm the Cilium Gateway controller is enabled and that its prerequisites are met. Cilium documents kube-proxy replacement and the L7 proxy as prerequisites. Third, apply the platform resource, then the route. Fourth, inspect status rather than inferring success from a successful API write.

```sh
kubectl get gatewayclass
kubectl get gateway -n edge-system
kubectl describe gateway public-web -n edge-system
kubectl describe httproute storefront -n storefront
kubectl get service -n edge-system
```

During a real change, run commands separately and verify output at each stage. On the Gateway, check that the class is `cilium`, the configuration is accepted and programmed, and the listener reports attached routes. On the HTTPRoute, inspect parent conditions. `Accepted` indicates that the route configuration was accepted. `ResolvedRefs` indicates whether referenced objects such as the backend Service were found and valid. A route can be syntactically valid but unusable because the Gateway is absent, a namespace is not allowed, or the backend reference is unresolved.

Finally test the public hostname through the expected load balancer address and confirm TLS behavior. Cilium's Gateway controller creates a LoadBalancer Service by default, so the environment must provide a load-balancer implementation or use another documented exposure model. DNS must point to the assigned address. A healthy route status does not establish that external DNS, firewall policy, or the client path is correct.

### Worked diagnostic: identify the owner of a rejected route

When an application route fails to attach, compare the route namespace and kind with the Gateway listener's `allowedRoutes` rules. If the listener uses a namespace selector, confirm the namespace has the platform-controlled label and that application teams cannot grant that label to themselves outside the approved process. If the route references a backend in another namespace, inspect the reference and any required ReferenceGrant separately. Do not respond to a rejected route by allowing every namespace to attach to the public listener.

Once attachment is accepted, check that the backend reference resolves and that the route hostname fits the listener. Then test the expected address and hostname and inspect the response. This preserves the role split: platform owners manage the listener and attachment gate; application owners manage permitted routes. Record which team owns each correction, because a route rejection may be the intended result of the boundary rather than a controller failure.

:::predict An HTTPRoute is rejected by a shared HTTPS Gateway. The listener allows routes only from namespaces labeled `edge-access=public`, and the application namespace lacks that label. Should the application team add the label itself or ask for cluster-wide attachment permission?
No. The label is a platform-controlled attachment gate. Ask the platform owner to review the route request and apply the label only if the namespace is approved. Then recheck route acceptance and backend references. Do not broaden listener permissions to work around one rejected attachment.
:::

:::warning Common pitfalls
- **Treating Gateway API as automatically portable.** Check the controller's supported versions, route types, and fields before relying on a feature.
- **Assuming the Gateway owns every application rule.** Put route rules with their application owner and retain listener controls with the infrastructure owner.
- **Applying routes before installing CRDs.** Confirm the API resources exist before debugging controller behavior.
- **Granting every namespace attachment permission.** Use a deliberate namespace policy and protect the labels that satisfy it.
- **Reading `Accepted` as proof of end-to-end reachability.** Check `ResolvedRefs`, listener status, address assignment, DNS, and a client request.
:::

:::exam-lens Exam focus
- Distinguish the GatewayClass, Gateway, and route responsibilities.
- Explain how Gateway API separates infrastructure configuration from application routing.
- Compare that separation with Ingress, which places host, path, backend, and TLS intent in an Ingress resource.
- Recognize that controller support, CRDs, attachment policy, and environment requirements still matter.
:::

## Summary

- Ingress is a compact API for HTTP and HTTPS routes, with behavior implemented by a controller.
- Gateway API separates controller class, gateway infrastructure, and application route resources.
- Explicit attachment policy supports safer ownership boundaries when configured carefully.
- Cilium must support and be configured for the resources that a cluster applies.
- Resource status and an external request both matter when validating a routing change.
