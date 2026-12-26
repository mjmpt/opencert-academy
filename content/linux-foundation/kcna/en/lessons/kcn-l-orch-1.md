---
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-1
lang: en
origin: ai-draft
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
id: kcn-l-orch-1
title: Service discovery and stable cluster endpoints
summary: Services and DNS give clients stable names for changing Pod endpoints.
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/service/
  title: Service
  checked: '2026-12-12'
  expect:
  - ClusterIP
  - targetPort
- url: https://kubernetes.io/docs/concepts/services-networking/dns-pod-service/
  title: DNS for Services and Pods
  checked: '2026-12-12'
  expect:
  - headless Services
  - fully qualified domain name
---

:::brief Scenario
A regional online retailer has split its checkout application into a Deployment and a database StatefulSet. During a routine rollout, the checkout Pods receive new addresses and one application replica continues trying an address copied from an old incident ticket. The platform operator needs a stable in-cluster destination and a way to confirm that traffic reaches only ready application replicas.
:::

## What you need to know

### Pods are replaceable endpoints

A Pod receives an IP address from the cluster network, but that address belongs to the Pod instance. A controller can replace a Pod after failure or during a rollout, and the replacement can have a different address. Clients that store a Pod IP therefore depend on an implementation detail with a short lifecycle. Kubernetes networking gives each Pod cluster reachability, while higher-level objects provide stable ways to select and reach changing workloads.

A Service is an API object that defines a logical group of endpoints and a policy for reaching them. Its selector commonly matches labels on Pods. The Service's identity remains stable while matching Pods are created, removed, or replaced. Clients can address the Service instead of tracking every replica. The selector is a query over labels, so a typo or mismatched label can leave the Service with no endpoints even though the Service object exists.

The relationship is declarative. The operator sets labels on the workload template and a matching selector on the Service. Kubernetes controllers observe those objects and update endpoint data as Pods become eligible or stop matching. This is different from manually editing a list of Pod addresses after every rollout. It also means selectors deserve review: a broad selector can send traffic to a different workload that happens to carry the same labels.

### Service virtual addresses and types

The default Service type is `ClusterIP`. It exposes a virtual IP for use inside the cluster. A client can connect to that stable address and the cluster's service implementation routes traffic to an eligible backend. The virtual IP is not an address assigned to one Pod. It is an abstraction backed by the cluster networking implementation.

`NodePort` builds on a ClusterIP Service and exposes a port on each node, allowing traffic to reach the Service through a node address and allocated port. `LoadBalancer` asks the platform or cloud integration to provision an external load balancer when one is available. The details and cost of that external resource depend on the environment. `ExternalName` maps a Service name to a DNS name through a CNAME response; it does not create a proxy or select Pods. These types answer different exposure needs, not different ways to select workload labels.

For checkout-to-database traffic, an internal ClusterIP is usually the natural abstraction. A public entry point should be deliberately exposed through an appropriate ingress or load-balancer design. Creating a NodePort or LoadBalancer for every internal component expands the reachable surface and makes ownership harder to reason about.

### DNS provides names for Services

Cluster DNS lets Pods resolve Service names. Within the same namespace, a client can usually use the Service name alone. A fully qualified Service name includes the Service, namespace, and cluster domain, commonly in the form `service.namespace.svc.cluster-domain`. The actual cluster domain is configurable, so scripts should not hard-code an assumed suffix when they can use the appropriate short name or configuration.

DNS records follow the Service type and configuration. A normal Service name resolves to its Service address. A headless Service, configured with `clusterIP: None`, does not allocate a cluster IP and instead returns endpoint addresses through DNS. Headless Services are useful when clients need to discover individual backends, such as StatefulSet members, rather than connect through one virtual IP. A headless Service changes discovery behavior; it does not itself provide health-aware application logic in the client.

Service DNS names support readable configuration and reduce dependence on Pod addresses. DNS caching still matters. Clients may retain a prior answer for a time, and an application must handle connection failures and reconnect when backends change. Name resolution is one part of discovery, not a guarantee that every resolved endpoint is healthy at the instant a request is sent.

### EndpointSlices show the selected backends

Kubernetes tracks Service backends in EndpointSlice objects. These objects represent network endpoints associated with a Service and can include readiness and address-family information. They are the scalable API representation for endpoint data. When debugging a Service with no traffic, inspect its selector, the labels on candidate Pods, Pod readiness, and the associated EndpointSlices.

EndpointSlices are not a replacement for the Service abstraction in ordinary client configuration. Applications generally use the Service name and port. Operators inspect slices to see which addresses the control plane currently associates with that Service. A missing slice or an unexpected endpoint set is useful evidence, but it should be interpreted alongside Pod conditions and the Service selector.

### Ports describe different points in the path

`port` is the port exposed by the Service. `targetPort` is the port on the selected endpoint to which traffic is directed. `targetPort` can be a number or a named container port. `nodePort`, when used by a NodePort Service, is the node-level port. These values can differ. A Service can accept connections on port 443 and direct them to a container listening on 8443.

Named ports can make a Service resilient to a backend port change if the Deployment and Service are updated consistently. They do not remove the need for compatible application listeners. A successful Service object creation does not prove that the process is listening, that a firewall permits traffic, or that a network policy allows it.

## How it works in practice

The retailer labels the checkout Pods from the Deployment template. The Service selector uses the same stable application label. This compact manifest assumes the application listens on TCP port 8080 inside each container and is illustrative of the Service relationship, not a complete production Deployment.

```yaml
apiVersion: v1
kind: Service
metadata:
  name: checkout
  namespace: retail
spec:
  type: ClusterIP
  selector:
    app: checkout
  ports:
    - name: http
      protocol: TCP
      port: 80
      targetPort: 8080
```

First verify the Service and its current endpoint set. Then test name resolution from a permitted diagnostic Pod in the same namespace. The exact diagnostic image and access method should follow the cluster's approved operations process.

```bash
kubectl get service checkout -n retail -o wide
kubectl describe service checkout -n retail
kubectl get pods -n retail -l app=checkout --show-labels
kubectl get endpointslices -n retail -l kubernetes.io/service-name=checkout
kubectl exec -n retail deploy/checkout -- getent hosts checkout
```

If the slice contains no endpoints, compare the Service selector with actual Pod labels, then check whether the Pods are Ready. If endpoints exist but requests fail, test the Service port and target port, listener state, policy rules, and application logs. A DNS lookup that succeeds only confirms name resolution. It does not establish that the TCP connection or application request succeeds.

For a client in another namespace, a qualified name makes the destination scope explicit:

```text
checkout.retail.svc.cluster.local
```

Here `cluster.local` is a common cluster domain example, not a universal constant. A client in `observability` can resolve `checkout.retail` when cluster DNS search paths are configured in the normal way. Cross-namespace naming does not grant network permission; policy and routing still determine whether the connection is allowed.

## Comparison

| Choice | Discovery or exposure | Typical fit | Key limitation |
|---|---|---|---|
| ClusterIP | Stable virtual IP and Service DNS inside the cluster | Internal application clients | Not an external entry point by itself |
| NodePort | Node address plus a node port, backed by the Service | Environments that intentionally expose node ports | Every node address and port becomes part of the access design |
| LoadBalancer | External address supplied by an integration, plus Service routing | A service that needs a platform-managed external endpoint | Provisioning and behavior depend on the platform |
| ExternalName | DNS alias to an external name | Referencing an external DNS name through a Service name | No proxying or Pod endpoint selection |
| Headless Service | DNS returns endpoint addresses without a virtual IP | Clients that need direct endpoint discovery | Client handles endpoint selection and connection behavior |

:::warning Common pitfalls
- **Saving a Pod IP in application configuration.** Use a Service name so Pod replacement does not require client reconfiguration.
- **Assuming the Service selector is correct because the object exists.** Compare selector keys and values with live Pod labels.
- **Confusing `port` with `targetPort`.** Trace the client-facing port to the actual process listener.
- **Treating a successful DNS lookup as proof of connectivity.** Check endpoints, policy, routing, listener state, and the application response.
- **Hard-coding the cluster DNS suffix.** Confirm the cluster domain or use a shorter in-cluster name where appropriate.
- **Using `ExternalName` as if it were a proxy.** It supplies DNS indirection only.
:::

:::predict Checkout resolves the Service name successfully, but requests fail after a rollout. EndpointSlices list two ready addresses, and the Service exposes port 80 with targetPort 8080. What evidence should be checked next to separate a listener or policy problem from DNS failure?
Test a connection to the Service from an approved diagnostic Pod and verify that the selected containers listen on 8080. Then inspect network policy and application logs. Successful name resolution and populated EndpointSlices rule out a missing DNS record and empty selector result, but they do not prove that traffic is permitted or that the process accepts connections.
:::

:::exam-lens Exam focus
- Select a Service type based on whether clients are internal or need external exposure.
- Explain how label selectors connect a Service to changing Pod replicas.
- Distinguish the Service port, target port, and node port.
- Use DNS names and EndpointSlices as evidence when diagnosing service discovery.
- Recognize that DNS discovery and network authorization are separate concerns.
:::

## Summary

- Pod addresses can change, while a Service gives clients a stable destination.
- A selector matches Pod labels, and EndpointSlices represent the selected backend endpoints.
- ClusterIP is the default internal Service type; other types change exposure or DNS behavior.
- DNS names improve discovery, but name resolution alone does not prove a request can succeed.
- `port`, `targetPort`, and `nodePort` describe different positions in the traffic path.
