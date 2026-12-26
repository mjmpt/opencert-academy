---
id: cnpe-l-001
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-1.1
lang: en
title: Build dependable workload network paths
summary: Trace pod, Service, and external traffic paths, then correct a selector and port mismatch without exposing
  an internal backend.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/
  title: Services, Load Balancing, and Networking, Kubernetes
  checked: '2026-12-13'
  expect:
  - Each pod in a cluster gets its own unique cluster-wide IP address
  - NetworkPolicy is a built-in Kubernetes API
- url: https://kubernetes.io/docs/concepts/services-networking/service/
  title: Service, Kubernetes
  checked: '2026-12-13'
  expect:
  - The Service API, part of Kubernetes, is an abstraction to help you expose groups of Pods over a network
  - ClusterIP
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
A regional healthcare software team reports intermittent failures between its checkout API and a pricing service after a rollout. The pricing Pods received new labels, while the Service still selects the old label. The platform operator must trace the request path, restore service discovery, and keep the pricing endpoint internal.
:::

## What you need to know

### The cluster network model

Kubernetes networking has several separate paths. Containers in one Pod share a network namespace and can reach one another through `localhost`. Pods communicate across nodes through the cluster's Pod network, normally provided by a network plugin. A Service gives clients a stable name and virtual address for a changing set of back-end Pods. External clients need another entry point, such as a Gateway, Ingress, or a supported external load balancer.

These layers solve different problems. A healthy Pod IP does not prove a Service selector is correct. A Service with ready endpoints does not prove an external load balancer or DNS record works. Troubleshoot one boundary at a time: resolve the Service name, inspect the Service and EndpointSlices, test a selected Pod, then test the external route if one is involved.

The network design also depends on address planning. Pod, Service, and Node address ranges must not overlap. Overlap with a corporate VPN, cloud subnet, or another cluster can cause traffic to take an unintended route. Record the ranges in the platform's network design and verify them before cluster creation. In a multi-cluster environment, include peering and private endpoint ranges in the review, because independent teams can otherwise allocate the same blocks.

### Services and endpoint membership

A Service usually selects Pods by matching labels. A controller updates EndpointSlices as matching Pods become available or disappear. The Service's `port` is the client-facing port; `targetPort` is the port on a selected Pod. A named target port can decouple the Service from a numeric container port when different revisions use different port numbers, as long as each selected Pod provides the same port name.

The default Service type is `ClusterIP`, which is reachable inside the cluster. `NodePort` opens a port on each node, while `LoadBalancer` asks the platform integration to provision an external load balancer. These choices affect exposure and infrastructure ownership. Do not select an external type just to solve an internal discovery problem. HTTP routing across several services may fit a Gateway or Ingress controller, while an internal API may need only a ClusterIP Service.

A NetworkPolicy is an API for restricting traffic, but its effect depends on network-plugin support. Creating a policy object in a cluster whose plugin does not enforce it does not create an effective boundary. Confirm enforcement in the actual cluster and test both allowed and denied flows. A Service routes to endpoints; it does not itself authorize a caller.

### Resilience and observability

A stable Service name hides Pod churn from clients, but it does not make an application highly available by itself. Replicas need suitable placement, readiness behavior, and capacity. If every replica lands on one node or zone, a node failure can remove all endpoints at once. The platform team should pair network design with scheduling constraints and workload health checks.

When a request fails, useful evidence includes DNS resolution, Service selectors, EndpointSlice addresses, Pod readiness, and network policy decisions. `kubectl get endpoints` is familiar but EndpointSlices are the underlying scalable representation. Avoid declaring a network incident based only on an application timeout. That symptom may come from an empty endpoint set, a wrong `targetPort`, a policy, an upstream dependency, or a failing process.

## How it works in practice

The operator first checks the live labels and Service selector in the affected namespace:

```sh
kubectl -n commerce get pods --show-labels
kubectl -n commerce get service pricing -o yaml
kubectl -n commerce get endpointslice -l kubernetes.io/service-name=pricing
```

Suppose the Pods carry `app.kubernetes.io/name=pricing`, but the Service selects `app=pricing-v1`. The mismatch explains why EndpointSlices contain no ready backends. Correct the Service selector through the reviewed manifest, rather than editing only the live object:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: pricing
  namespace: commerce
spec:
  type: ClusterIP
  selector:
    app.kubernetes.io/name: pricing
  ports:
    - name: https
      protocol: TCP
      port: 443
      targetPort: 8443
```

After applying the approved change, check that EndpointSlices list the expected Pod addresses and that a client Pod can resolve `pricing.commerce`. Test the configured port from an authorized client. A successful DNS lookup proves name resolution, not application health, so also make an application-level request or inspect service telemetry. Check the `targetPort` against the process listener, not only the container's declared port. The declaration is descriptive and does not cause a process to bind that socket.

If the service remains unavailable, compare a direct Pod request with the Service request. Success through the Pod IP but failure through the Service points toward endpoint selection or service-proxy behavior. Failure both ways suggests the process, policy, or Pod network. Review NetworkPolicy objects and confirm the CNI implementation enforces them. Record the before-and-after endpoint count and the rollout revision in the incident ticket. This gives the next operator a concrete signal to compare if the issue returns.

For an external web endpoint, inspect the Gateway or Ingress route and its controller status separately. Confirm the selected backend Service, listener, host rule, and certificate. Keep the backend Service internal unless the design explicitly requires direct exposure. A broad load balancer can bypass host-based routing or security controls intended at the gateway layer.

### Exposure choice

| Requirement | Common Kubernetes object | Important review question |
|---|---|---|
| Stable in-cluster endpoint | ClusterIP Service | Do the selector and target port match ready Pods? |
| External TCP service | LoadBalancer Service | Is the cloud or bare-metal integration configured and approved? |
| HTTP routing for several backends | Gateway API or Ingress | Does the controller implement the selected API and policy? |
| Pod-level traffic restriction | NetworkPolicy | Does the installed network plugin enforce this policy? |

### Diagnostic follow-up: separate Gateway routing from backend health

A public request reaches the Gateway listener, but the client receives an unavailable response. The route status is accepted and names the `pricing` Service, while the Service has a ready EndpointSlice and the in-cluster request succeeds. The remaining evidence should be collected at the external route: confirm the host rule, listener, certificate, selected backend, and controller status. Do not expose the backend Service as a LoadBalancer just to make the public request work. That could bypass the host-based routing and controls intended at the Gateway layer.

If the route points to a different namespace or Service port than expected, compare the rendered route with the reviewed manifest and the Service port-to-targetPort mapping. If the route and backend match but the public path still fails, inspect the controller's events and service telemetry before changing the Pod selector. Keep internal service health, Gateway routing, and client-side name resolution as separate checks. Record which request path succeeded and which failed, including the host and port, so the team does not repeat a successful in-cluster test as proof that external routing works.

:::predict The `pricing` Service has ready endpoints and an in-cluster request succeeds, but a public request to the intended hostname fails. What should the operator verify next, and why should the Service not be made public as a shortcut?
Verify the Gateway or Ingress listener, host rule, selected backend Service and port, certificate, and controller status. Keep the backend internal because direct exposure could bypass the host-based route or controls; external and in-cluster paths are different tests.
:::

```oca-lab
{
  "id": "cnpe-l-001-route-diagnostic",
  "type": "branch",
  "title": "Trace the public request boundary",
  "prompt": "Follow evidence from the external listener to the internal Service.",
  "trademark": "Illustrative Kubernetes administration exercise based on Kubernetes documentation. OpenCert Academy is independent of the Kubernetes project.",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "A public request fails. The Gateway route is accepted, the pricing Service has ready endpoints, and an in-cluster request succeeds. What should be checked first?",
      "choices": [
        {"label": "Change the Pod selector and recreate all pricing Pods.", "verdict": "avoid", "outcome": "The action changes a path that already works inside the cluster.", "explain": "Ready endpoints and a successful in-cluster request make the public route the next boundary to inspect."},
        {"label": "Make the backend Service a public LoadBalancer so the client can reach it directly.", "verdict": "avoid", "outcome": "The shortcut may bypass the intended Gateway route and controls.", "explain": "Keep the backend internal unless the design explicitly requires direct exposure. Trace the external listener and route instead."},
        {"label": "Check the listener, host rule, certificate, selected Service and port, and controller status.", "verdict": "best", "outcome": "The check follows the failing external path while preserving the internal boundary.", "explain": "The internal Service path is healthy. Verify the Gateway or Ingress mapping and record the successful and failing request paths.", "next": "backend"}
      ]
    },
    "backend": {
      "prompt": "The host rule selects pricing, but the route backend port is 8443 while the Service exposes port 443 and maps to targetPort 8443. What is the next safe action?",
      "choices": [
        {"label": "Compare the reviewed route, Service port, and targetPort, then correct only the approved mapping and retest both paths.", "verdict": "best", "outcome": "The mismatch is corrected at the specific boundary and both paths are verified.", "explain": "A Service can map a client-facing port to a different backend port. Validate the mapping and use the reviewed manifest instead of editing an unrelated selector."},
        {"label": "Allow all traffic to every backend in the namespace.", "verdict": "avoid", "outcome": "The change broadens access beyond the route requirement.", "explain": "The evidence identifies a port mapping mismatch, not a need for namespace-wide access."},
        {"label": "Assume the accepted route proves the application is healthy and close the incident.", "verdict": "avoid", "outcome": "Route acceptance is not an application health check.", "explain": "Verify the external request and backend health separately. A controller accepting a route does not prove a user request succeeds."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a Service as a process health check.** Verify readiness and application behavior on the selected Pods.
- **Assuming the Service port equals the container listener.** Compare `port`, `targetPort`, and the actual process bind address.
- **Using a public Service to fix internal discovery.** Keep internal APIs on ClusterIP unless external exposure is a documented requirement.
- **Assuming every NetworkPolicy is enforced.** Confirm the CNI supports policy and test traffic from representative namespaces.
- **Allocating overlapping address ranges.** Review Pod, Service, Node, VPN, and peered network ranges before provisioning.
- **Debugging all network layers at once.** Test DNS, endpoints, Pod reachability, policy, and ingress as distinct boundaries.
:::

:::exam-lens Exam focus
- Distinguish Pod communication, Service discovery, and external access paths.
- Select a Service type that matches the required exposure boundary.
- Diagnose empty endpoints by comparing labels, selectors, readiness, and ports.
- Explain why NetworkPolicy depends on implementation support.
- Include non-overlapping Pod, Service, and Node ranges in cluster architecture decisions.
:::

## Summary

- Pod networking, Service routing, and external entry are separate layers.
- Service selectors and ports must match the intended ready Pods.
- ClusterIP is the default internal Service type.
- A policy object only filters traffic when the network implementation enforces it.
- Address-range planning and endpoint evidence reduce avoidable network outages.
