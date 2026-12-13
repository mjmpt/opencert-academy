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

## Scenario

A regional healthcare software team reports intermittent failures between its checkout API and a pricing service after a rollout. The pricing Pods received new labels, while the Service still selects the old label. The platform operator must trace the request path, restore service discovery, and keep the pricing endpoint internal.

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

## Common pitfalls

- **Treating a Service as a process health check.** Verify readiness and application behavior on the selected Pods.
- **Assuming the Service port equals the container listener.** Compare `port`, `targetPort`, and the actual process bind address.
- **Using a public Service to fix internal discovery.** Keep internal APIs on ClusterIP unless external exposure is a documented requirement.
- **Assuming every NetworkPolicy is enforced.** Confirm the CNI supports policy and test traffic from representative namespaces.
- **Allocating overlapping address ranges.** Review Pod, Service, Node, VPN, and peered network ranges before provisioning.
- **Debugging all network layers at once.** Test DNS, endpoints, Pod reachability, policy, and ingress as distinct boundaries.

## Exam focus

- Distinguish Pod communication, Service discovery, and external access paths.
- Select a Service type that matches the required exposure boundary.
- Diagnose empty endpoints by comparing labels, selectors, readiness, and ports.
- Explain why NetworkPolicy depends on implementation support.
- Include non-overlapping Pod, Service, and Node ranges in cluster architecture decisions.

## Summary

- Pod networking, Service routing, and external entry are separate layers.
- Service selectors and ports must match the intended ready Pods.
- ClusterIP is the default internal Service type.
- A policy object only filters traffic when the network implementation enforces it.
- Address-range planning and endpoint evidence reduce avoidable network outages.
