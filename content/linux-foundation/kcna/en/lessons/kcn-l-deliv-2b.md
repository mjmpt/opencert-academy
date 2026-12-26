---
id: "kcn-l-deliv-2b"
exam: "kcna"
exam_version: "Updated KCNA domains and competencies, effective no earlier than 2025-11-24"
objective_ids: ["kcn-deliv-2"]
lang: "en"
title: "Tracing Kubernetes Service connectivity"
summary: "Debug Service selection, endpoints, port mapping, DNS, and policy from the original client context."
origin: "ai-draft"
sources:
  - url: https://kubernetes.io/docs/tasks/debug/debug-application/debug-service/
    title: "Debugging Services"
    expect:
      - "kubectl get endpoints"
      - "selector"
      - "nslookup"
    checked: 2026-12-12
  - url: https://kubernetes.io/docs/concepts/services-networking/service/
    title: "Services"
    expect:
      - "EndpointSlices"
      - "targetPort"
      - "clusterIP"
    checked: 2026-12-12
review:
  expert:
    by: ""
    date: ""
  second:
    by: ""
    date: ""
status: draft
---

:::brief Scenario
A logistics team deploys a new inventory API and confirms that every Pod is Ready. Requests from another namespace still time out, while direct requests to a Pod IP work. The platform engineer must determine whether the fault is in Service selection, port mapping, DNS, or network policy before changing application code.
:::

## What you need to know

### A Service connects a stable name to selected backends

Pod addresses can change as a workload is rescheduled or replaced. A Service gives clients a stable virtual address and DNS name while selecting backend Pods. For a typical selector-based Service, labels in the Service selector are matched against Pod labels. The resulting endpoints are represented through EndpointSlices. If the Service has no ready endpoints, inspect the selector and the Pods' labels and readiness before investigating external routing.

The Service's `port` is the port clients use on the Service. `targetPort` is the port to which traffic is directed on each backend Pod. They may have the same number, but need not. A named target port can refer to a named container port. A mismatch between the application listener, Pod port configuration, and Service targetPort can produce a Service that exists and resolves in DNS while connections fail.

A ClusterIP Service is reachable inside its cluster through its virtual IP and service name. It is not a public internet endpoint by default. A NodePort exposes a port on cluster nodes, subject to network reachability and cluster configuration. A LoadBalancer Service asks the environment to provision an external load balancer where supported. Choose the exposure type based on the intended client boundary, not as a debugging shortcut.

### Follow the request path in order

Debugging a failed request is easier when you test each layer independently. First confirm that the Service exists in the expected namespace and inspect its selector and ports. Then check EndpointSlices or endpoint output to see whether ready backends are selected. Next test name resolution from a client Pod in the same context as the failing caller. Finally test a connection to the Service name and port, then compare with a direct backend test where policy allows it.

A Service name without a namespace resolves according to the caller's namespace search behavior. A client in another namespace should use the qualified name, such as `inventory-api.fulfillment`, or a fully qualified cluster DNS name when needed. A successful DNS lookup proves name resolution returned an address. It does not prove that the backend is healthy or reachable.

If a Pod IP works but the Service address does not, focus on selector, endpoint, port mapping, and Service dataplane behavior. If the Service works from its own namespace but not from a different one, compare the caller's name, namespace, and network policies. If DNS fails but a known Service IP works, investigate DNS configuration and query behavior. Each comparison isolates a different stage.

### Endpoint selection depends on labels and readiness

A Service selector is a label query. A typo, stale label, or selector that matches no Pods leaves the Service without usable backends. Compare the selector shown by the Service with the labels on candidate Pods. Do not assume the Deployment's labels are the Pod labels. The Service selects Pods, and its selector must match labels on the Pod template's metadata.

Readiness affects whether a Pod is considered available for normal Service traffic. If all matching Pods fail readiness, the Service may have no ready endpoints even though the Pods are Running. Inspect Pod conditions and probe failures alongside endpoint data. Setting `publishNotReadyAddresses` changes endpoint publication behavior for specialized cases, but it does not make an unready application healthy. Do not use it as a general fix for a broken health check.

Some Services do not use selectors. Their endpoints can be managed separately, which supports backends outside the cluster or manually curated destinations. When no selector is present, the absence of automatically selected Pods may be intentional. Check the Service specification and endpoint management model before changing labels.

### Network policies and application listeners are separate layers

NetworkPolicy resources can control allowed Pod traffic when the cluster networking implementation enforces them. A policy can isolate a selected Pod and permit only traffic matching its ingress and egress rules. Inspect policies in both source and destination namespaces, including namespace and Pod selectors. A policy that allows traffic from the wrong labels can look like an application timeout.

A Service cannot make an application listen on a port. Confirm the process binds to the intended interface and port inside the Pod. A process bound only to loopback may answer from its own container but not accept traffic arriving through the Pod network. Use application logs, container configuration, and approved diagnostics to establish the listener. Avoid broad policy changes until you have a clear test showing which traffic is denied.

### Compare observations by layer

| Test | What success establishes | What it does not establish |
|---|---|---|
| Service object inspection | The API object and declared ports exist | That any Pod matches or accepts traffic |
| EndpointSlice inspection | The Service has selected backend addresses | That the process listens or network policy permits traffic |
| DNS query from the client Pod | The name resolves in that client's context | That the returned address accepts connections |
| Direct Pod address test | The tested backend accepts that request path | That Service routing or all backends work |
| Service address test | The client can reach the virtual Service path | That external clients can reach it |

## How it works in practice

The inventory team reports that requests from namespace `shipping` fail. The engineer inspects the Service definition and endpoints in namespace `fulfillment`:

```sh
kubectl get service inventory-api -n fulfillment -o yaml
kubectl get endpointslices -n fulfillment -l kubernetes.io/service-name=inventory-api
kubectl get pods -n fulfillment --show-labels
```

The Service selects `app=inventory-api` and maps port `8080` to target port `8080`. The selected Pods carry the expected label and are Ready. From a diagnostic Pod in `shipping`, the engineer checks the qualified service name, then requests the Service port. The diagnostic image and commands should follow the team's approved practice.

```sh
kubectl exec -n shipping deploy/shipping-worker -- nslookup inventory-api.fulfillment
kubectl exec -n shipping deploy/shipping-worker -- wget -S -O- http://inventory-api.fulfillment:8080/health
```

If lookup returns a Service address but the request times out, DNS is not the first suspect. Compare access from the client to a backend Pod, if authorized, and inspect NetworkPolicies that select either side. If the direct Pod request succeeds but the Service request fails, recheck the Service port and targetPort, endpoint addresses, and cluster networking health. If the Service request works from a Pod in `fulfillment` but not from `shipping`, the namespace-specific name or policy is a stronger lead than the Deployment image.

For a selector mismatch, edit the declarative Service or Pod template through the normal review path. Do not patch every Pod manually, because a controller replaces Pods from its template. After reconciliation, check the endpoints again and repeat the same request from the original client location. Reusing the same source, destination, port, and test makes the before-and-after comparison meaningful.

A useful incident record states the caller namespace, name used, Service port, targetPort, selected endpoint addresses, and test result at each layer. Redact credentials and sensitive response data. This prevents a vague report such as “the network is down” from triggering changes to unrelated components. It also lets a second engineer reproduce the failure without guessing which client path was tested.

When a Service intentionally targets external addresses or has no selector, debugging differs from the selector-based case. Inspect the separately managed endpoints and verify their addresses and ports with the owning team. Do not add a selector merely to make the endpoints command look populated. The object design should match whether the backend is cluster-managed or external.

:::warning Common pitfalls
- Checking DNS and stopping there. Name resolution does not test endpoint reachability or application health.
- Comparing the Service selector only with Deployment labels. Verify the actual Pod labels selected by the Service.
- Confusing `port` and `targetPort`. Follow the client port to the container listener.
- Assuming Running Pods are eligible endpoints. Check readiness and endpoint data.
- Testing from an administrator workstation when the failure comes from a Pod in another namespace. Reproduce from the original network context.
- Opening broad network access before checking selectors and policy matches. Identify the denied path first.
:::

:::predict The inventory API Pods are Ready and direct Pod IP requests succeed. The Service resolves in DNS, but its EndpointSlice has no addresses after a label cleanup. Which check should come first, and what does the successful DNS lookup establish?
Compare the Service selector with the current Pod labels and inspect readiness as represented in the EndpointSlice. The empty address list is direct evidence that the Service has no eligible backends. Successful DNS resolution establishes that the Service name can be resolved, but it does not establish that the Service selects Pods or that a request can reach an application listener. Since direct Pod requests work, investigate the Service selection boundary before changing application code or cluster routing.
:::

:::exam-lens Exam focus
- Trace a request through DNS, Service selection, target port, and backend Pod.
- Identify selector and readiness causes for an empty or incomplete endpoint set.
- Distinguish Service exposure types and understand that ClusterIP is internal.
- Use client-context tests to separate name resolution from connectivity.
:::

## Summary

- Services provide stable access to selected backend Pods.
- Selectors must match Pod labels, and readiness affects usable backends.
- `port` is the Service port; `targetPort` is the backend port.
- DNS success is only one part of a successful request.
- Test from the failing client's namespace and compare each network layer.
- Match the repair to the configuration source that owns the Service or workload.
