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
id: kcn-l-orch-1b
title: Pod networking and NetworkPolicy
summary: NetworkPolicy controls allowed Pod traffic by direction, peer, and port when
  the network plugin enforces it.
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies
  checked: '2026-12-12'
  expect:
  - isolation
  - ingress
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/compute-storage-net/network-plugins/
  title: Network Plugins
  checked: '2026-12-12'
  expect:
  - Container Network Interface (CNI) plugins
  - cluster networking
---

:::brief Scenario
A healthcare software team runs a public API, an internal billing worker, and a metrics collector in one Kubernetes namespace. After a new diagnostics Pod is added, its operator can reach the API and billing service even though the ticket only authorized metrics access. The platform engineer must reason about the cluster network path and add a policy that permits the required connections while preserving the API's intended ingress.
:::

## What you need to know

### The Kubernetes networking model

Kubernetes networking describes connectivity between Pods and between Pods and Services. The model expects each Pod to have its own cluster IP and permits Pods to communicate without network address translation between them in the ordinary cluster model. A Service adds a stable virtual destination for a changing set of backends. These abstractions describe the intended behavior. The cluster network implementation, often supplied by a Container Network Interface plugin, provides the actual interfaces, routing, service forwarding, and policy enforcement.

The API objects do not prove that the underlying network is healthy. A Pod can be Running while an interface, route, DNS query, or backend listener is failing. A NetworkPolicy can describe allowed traffic, but it has effect only when the network implementation supports and enforces NetworkPolicy. When diagnosing an incident, identify the source Pod, destination Pod or Service, protocol, port, direction, namespace, and relevant policy before changing configuration.

Pod-to-Pod traffic and Service traffic are related but not identical paths. A Service name resolves through cluster DNS, then traffic is directed through the Service's virtual address or implementation-specific handling toward an endpoint. Direct Pod addressing bypasses the Service's stable discovery layer. Network policy selection and enforcement concern Pod traffic, and a policy must match the intended source and destination Pods and ports.

### NetworkPolicy selects Pods and allows traffic

A NetworkPolicy is namespaced and selects Pods using `podSelector`. It can declare ingress rules, egress rules, or both. The policy does not create a route or listener. It changes the permitted traffic set for the selected Pods when the network plugin implements the API. A selector with an empty `podSelector` selects all Pods in that policy's namespace. A selector with labels selects only Pods matching those labels.

For a selected Pod, ingress isolation starts when an ingress policy selects it. Egress isolation starts when an egress policy selects it. A Pod that is not isolated for a direction allows traffic for that direction under the NetworkPolicy model. Once isolated, traffic in that direction is allowed when it matches at least one applicable rule from policies selecting that Pod. Policies are additive. A second policy does not override or subtract an allow from another policy.

This behavior makes the first policy consequential. A policy that selects a Pod and has no rules for a direction isolates that direction without allowing peers through that policy. An empty `ingress: []` or `egress: []` therefore differs from omitting the direction entirely. In an additive model, adding a narrow allow rule can restore only the connections matching that rule, while broad existing rules still remain effective.

### Read rule peers and ports carefully

An ingress rule describes traffic entering selected destination Pods. Its `from` peers identify allowed sources. An egress rule describes traffic leaving selected source Pods. Its `to` peers identify allowed destinations. Peer selectors can use Pod labels, namespace labels, IP blocks, or combinations defined by the API. A `namespaceSelector` and `podSelector` in the same peer entry select matching Pods within matching namespaces. Separate peer entries form alternatives; fields within one peer entry combine to narrow the match.

Ports constrain the allowed connection's destination port and protocol. If a port is omitted, the rule does not narrow by port. `protocol` can identify TCP, UDP, or SCTP. A port can be numeric or refer to a named port on the selected Pod. NetworkPolicy does not inspect URL paths, HTTP methods, process identity, or application payloads. It is a layer 3 and layer 4 control, not an application firewall.

By default, the policy model allows traffic not isolated by a policy in the relevant direction. Organizations often use a default-deny pattern by selecting all Pods and defining no allows for a direction, then add specific allow policies. This can break DNS, metrics, health checks, or dependency calls if the required flows are not enumerated. A policy should be rolled out with a traffic inventory and a recovery plan, especially where ingress and egress are independently isolated.

### Policy does not replace other controls

NetworkPolicy complements Services, firewalls, cloud security groups, routing controls, and application authentication. It cannot make an unavailable endpoint healthy. It does not allocate addresses, publish DNS names, or expose a Service externally. A successful connection can also require external controls to allow the traffic path. Authentication and authorization remain necessary even when network access is restricted.

Policies should be scoped to workload labels that are stable and owned by the application team. A label selector that matches no Pods may create a false sense of protection. A selector that matches more Pods than expected can cause outages or an unintended allow. Inspect the selected Pods and test both an allowed and a denied path from representative workloads. The cluster's policy engine and CNI documentation determine enforcement details beyond the API semantics.

### Debug in layers

Start with identity and naming. Verify that the client Pod is running in the expected namespace, that the destination Service exists, and that its selector has endpoints. Resolve the name from the client context. Then test the correct Service port and protocol. If name resolution fails, investigate DNS before attributing the issue to a NetworkPolicy. If DNS succeeds but a connection times out, inspect policies and the network implementation. If a connection is refused, check whether a process is listening at the target port.

Compare observed labels with policy selectors and read all policies that select either endpoint. Because allows are additive, one permissive policy can explain why traffic remains possible. Conversely, an isolated Pod may be blocked because the only allow rule selects the wrong namespace or port. Use the smallest reproducible test and avoid printing application Secrets or credentials into diagnostic output.

## How it works in practice

The team assigns labels to the metrics collector and diagnostics client. This policy allows only TCP port 9090 from Pods labelled `role: diagnostics` in the `ops` namespace to Pods labelled `app: metrics` in the `apps` namespace. The policy selects the destination metrics Pods, so it governs ingress to them. It does not grant those Pods egress to other destinations, and it does not override any other policy that selects them.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: metrics-from-diagnostics
  namespace: apps
spec:
  podSelector:
    matchLabels:
      app: metrics
  policyTypes:
    - Ingress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: ops
          podSelector:
            matchLabels:
              role: diagnostics
      ports:
        - protocol: TCP
          port: 9090
```

The namespace selector and Pod selector are in the same peer entry, so both conditions apply: the source Pod must have the diagnostics label and reside in the `ops` namespace. If they were separate peer entries, either peer could match, broadening access. Before applying the policy, inspect the labels and existing rules. After it is applied, confirm the cluster network plugin enforces NetworkPolicy and test from both an authorized diagnostics Pod and a Pod that should be denied.

```bash
kubectl get pods -n apps -l app=metrics --show-labels
kubectl get pods -n ops -l role=diagnostics --show-labels
kubectl get networkpolicy -A
kubectl describe networkpolicy metrics-from-diagnostics -n apps
kubectl get endpointslices -n apps -l kubernetes.io/service-name=metrics
```

For a timeout, map the flow before editing rules: source namespace and labels, destination namespace and labels, destination port, protocol, and direction. Check whether a policy selects the destination for ingress or the source for egress. Then consider the plugin, routes, Service endpoints, and process listener. This ordering avoids broadening a policy to compensate for an unrelated DNS or port error.

## Comparison

| Mechanism | Main role | Selects or targets | Does not provide |
|---|---|---|---|
| Service | Stable discovery and forwarding to backends | Pod labels through a selector | Pod replacement immunity for direct Pod IP clients |
| NetworkPolicy | L3/L4 allow rules for Pod traffic | Pods in one namespace, plus peers and ports | Routing, DNS, HTTP path filtering, or identity authentication |
| CNI network plugin | Implements Pod connectivity and may enforce policy | Cluster network configuration and API behavior | Application-level authorization |
| DNS | Resolves Service and Pod names | Names and namespace/service records | Proof that a connection is allowed or healthy |

:::warning Common pitfalls
- **Assuming every cluster enforces NetworkPolicy.** Confirm support in the installed network plugin.
- **Reading a policy as a deny rule.** Policies add allowed flows; applicable allows accumulate.
- **Mixing separate peer entries with combined selectors.** Separate entries are alternatives, while selectors in one peer entry narrow together.
- **Forgetting direction.** Ingress governs traffic into selected Pods; egress governs traffic leaving them.
- **Using a broad default-deny policy without inventorying DNS and dependencies.** Enumerate required flows before isolating production workloads.
- **Treating a NetworkPolicy as a firewall for HTTP paths or user identities.** Use application controls for those decisions.
:::

:::exam-lens Exam focus
- Trace a Pod, Service, DNS, and endpoint path without confusing their roles.
- Determine which Pods a policy selects and which direction it isolates.
- Interpret peer selectors and ports to decide whether a flow is allowed.
- Apply the additive policy model when multiple policies select a Pod.
- Identify when DNS, endpoint readiness, CNI support, or application listeners require separate troubleshooting.
:::

:::predict The diagnostics Pod resolves `metrics.apps` to a Service address and connects to port 9090, while a direct test from an unrelated Pod also succeeds. The destination Pods carry `app=metrics`, the authorized client has `role=diagnostics` in `ops`, and the only reviewed ingress policy allows that client. Which competing explanation should the operator resolve before widening or rewriting the policy?
Check whether the cluster network plugin enforces NetworkPolicy and inspect every policy selecting the metrics Pods. A Service connection and a successful unrelated test can indicate another additive allow or absent enforcement. DNS success alone proves neither policy enforcement nor authorization.
:::

## Summary

- Kubernetes provides a Pod networking model, while a network implementation supplies the actual connectivity.
- NetworkPolicy selects Pods and describes allowed ingress or egress flows.
- Applicable policies add allows; they do not cancel another policy's permission.
- Selector placement, namespace labels, direction, protocol, and port determine whether a rule matches.
- Enforcement depends on the network plugin, and policy does not replace DNS, routing, or application security.
