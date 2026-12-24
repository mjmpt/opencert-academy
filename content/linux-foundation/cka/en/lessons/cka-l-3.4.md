---
id: cka-l-3.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.4]
lang: en
title: "Gateway API: HTTP routing beyond Ingress"
summary: "Model ingress traffic with GatewayClass, Gateway, and HTTPRoute resources including delegation and priorities."
origin: ai-draft
sources:
  - url: https://gateway-api.sigs.k8s.io/guides/user-guides/multiple-ns/
    title: "Gateway API"
    checked: 2026-12-23
    expect: ["Cross-Namespace routing"]
  - url: https://gateway-api.sigs.k8s.io/reference/api-types/referencegrant/
    title: "ReferenceGrant (Gateway API)"
    checked: 2026-12-23
    expect: ["ReferenceGrant"]
  - url: https://gateway-api.sigs.k8s.io/guides/user-guides/traffic-splitting/
    title: "Traffic splitting (Gateway API)"
    checked: 2026-12-23
    expect: ["relative weights"]
  - url: https://gateway-api.sigs.k8s.io/reference/api-spec/
    title: "Gateway API specification"
    checked: 2026-12-23
    expect: ["ResolvedRefs", "RefNotPermitted"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Share a staging listener with one application namespace
The platform team owns a Gateway in `edge`. The reporting team owns an HTTPRoute and a Service in `reports`. The route must accept requests for `reports.example.com` under `/reports`. The platform team needs to keep routes from other namespaces off that listener. Verify both the resource attachment and an application request through the configured address.
:::

## Follow ownership through the Gateway API objects

Gateway API uses extension resources. Before using these manifests, confirm that your environment serves the Gateway API resources and has a compatible implementation. The CustomResourceDefinitions add types to the API. A Gateway controller watches resources for the classes it supports and programs the routing data plane. Installing the types alone leaves no implementation to reconcile the route. Read the class documented for your cluster and check its status before selecting it.

A GatewayClass is cluster-scoped. It identifies the implementation through its controller name and can expose controller-specific configuration. The namespaced Gateway refers to that class and describes listener ports, protocols, hostnames, and which route types or namespaces may attach. A namespaced HTTPRoute declares a parent and HTTP matching and forwarding rules. The backend can be an ordinary Service whose selected Pods provide the application. This separation lets the platform team manage the listener and delegate route changes without giving each application owner permission to modify it.

The route owner should obtain the Gateway namespace, listener name and permitted hostname from the platform owner before creating the Route. Those values are part of the application access contract. The platform owner should confirm that their implementation supports HTTPRoute for that listener. If the team later adds a second listener, maintain explicit section names in parent references where they are needed. This makes the selected listener visible in the reviewed manifest and gives the operator a concrete place to look in status when the Gateway accepts other applications successfully.

The cluster may report multiple Gateways. First identify the address and namespace of the one with the intended class and listener. A shared implementation can provision several entry points with distinct configurations. A successful request to a different gateway address does not verify this listener or route. Check the original client hostname against the listener and the HTTPRoute hostname.

## Attach to an approved listener across namespaces

This manifest adapts the upstream [Cross-Namespace routing](https://gateway-api.sigs.k8s.io/guides/user-guides/multiple-ns/) example. It uses its explicit listener admission and HTTPRoute parent reference, with a staged HTTP listener for this fixture. It assumes the `edge` and `reports` namespaces, the example `shared-gateway-class`, and the Service `reports-api` on Service port 8080 exist. Use an installed and approved class in your own staging environment.

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: shared-gateway
  namespace: edge
spec:
  gatewayClassName: shared-gateway-class
  listeners:
    - name: reports-http
      protocol: HTTP
      port: 80
      hostname: reports.example.com
      allowedRoutes:
        namespaces:
          from: Selector
          selector:
            matchLabels:
              kubernetes.io/metadata.name: reports
---
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: reports
  namespace: reports
spec:
  parentRefs:
    - name: shared-gateway
      namespace: edge
      sectionName: reports-http
  hostnames:
    - reports.example.com
  rules:
    - matches:
        - path:
            type: PathPrefix
            value: /reports
      backendRefs:
        - name: reports-api
          port: 8080
```

The parent reference names the Gateway's namespace and listener section. The listener independently allows Routes from only the namespace named by its selector. Both settings matter. If the owner changes the listener name, the original `sectionName` can no longer select it. If the namespace is outside the selector, a correctly written parent reference is insufficient to attach. The HTTPRoute and listener hostnames should overlap. The `/reports` path prefix matches paths such as `/reports/health` by segment. It does not match `/reports-extra`. The backend port is the Service port, which may forward to a different application target port.

The Route references a backend in its own namespace. If a team moves the Service into a different namespace, verify a [ReferenceGrant](https://gateway-api.sigs.k8s.io/reference/api-types/referencegrant/) in the Service's namespace authorizes the reference from that route type and source namespace. Listener admission governs Route attachment to the Gateway. The ReferenceGrant governs object references of the supported kinds, such as a cross-namespace backend. Keep the two checks separate during reviews. An unintended grant with a broad scope can permit more references than this application needs.

Changing the match or the backend has different observable results. A matched request can reach the wrong healthy application after a backend name is changed. An incorrect prefix can leave the request unmatched, or a more specific route can handle it. Record the request hostname and path, selected parent and returned application identity. If the intended application needs a path rewrite, review the implementation's filter support and configure it explicitly. A prefix match alone decides which rule applies. Sending a request below that prefix does not by itself remove the prefix before forwarding it.

:::predict A Gateway accepts routes from reports, but the HTTPRoute selects an old listener name. Which object fields would you compare first?
Compare `HTTPRoute.spec.parentRefs[].sectionName` with the target Gateway’s `spec.listeners[].name`. Check that the parent reference names the intended Gateway and namespace, then inspect the parent’s `Accepted` condition on the HTTPRoute.
:::

## Read status and send the intended request

After a reviewed staging apply, check the Gateway's listener status and the HTTPRoute status for the selected parent. Use the conditions documented by the [Gateway API specification](https://gateway-api.sigs.k8s.io/reference/api-spec/). Confirm the condition's observed generation corresponds to the current resource. An older success can predate the change you are testing. A Route can be accepted while references for its rules fail to resolve. Read both `Accepted` and `ResolvedRefs`, including their reasons and messages. A missing Service and a cross-namespace backend without permission call for different changes. Check the Gateway's published address and `Programmed` condition, then use an application request to verify the configured path actually responds.

```bash
kubectl get gatewayclass shared-gateway-class
kubectl -n edge get gateway shared-gateway -o yaml
kubectl -n reports get httproute reports -o yaml
kubectl -n reports get service reports-api
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-api
curl --max-time 5 --resolve reports.example.com:80:192.0.2.40 http://reports.example.com/reports/health
```

The address in the curl command is reserved for documentation. Replace it with the staging listener's assigned IPv4 address. The hostname remains in the URL so the request exercises the intended virtual host. If the listener uses HTTPS, use the expected hostname and a trusted certificate on that listener when verifying it. A response directly from the backend Service does not establish that the gateway matched the route. Record the expected response and which backend handled the request. The negative path `/reports-extra` should not hit this rule, although the listener may have another route for it. Attribute the result to the backend rather than relying on one fixed default response code.

If the Gateway has an address and the Route resolves its Service reference, inspect whether that Service actually has eligible endpoints. Reference resolution describes the existence and validity of the reference. It does not show that the backend Pods are ready or that a tested request will succeed. Compare the Service's port mapping and application readiness before changing a functioning Gateway listener.

## Plan a weighted update only after the base route works

The upstream [Traffic splitting guide](https://gateway-api.sigs.k8s.io/guides/user-guides/traffic-splitting/) uses weights on multiple backend references under one matching rule. In a split between two healthy Services, weights 9 and 1 designate a relative distribution of 90 and 10 percent. A single request does not verify that distribution. Confirm each backend is reachable, collect a representative sample in staging, and use the application's version or request evidence to check where traffic went. To roll back, restore the intended rule and verify this route's latest status and actual responses again.

:::exam-lens Verify class, listener, attachment and backend
Identify the responsible implementation and check the same parent and listener the HTTPRoute names. Status conditions and the actual host and path request give separate pieces of evidence.
:::
