---
id: cca-l-027
exam: cilium-cca
objective_ids:
- cilium-cca-bgp-external-networking-1
exam_version: Not stated on the current public exam page or exam-language guide
lang: en
title: Plan predictable egress for cluster workloads
summary: Trace outbound traffic, choose source address handling, and verify an egress requirement before changing
  cluster routing.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/network/egress-gateway/egress-gateway/
  title: Egress Gateway (Cilium)
  checked: '2026-12-13'
  expect:
  - routes all IPv4 and IPv6 connections originating from pods
  - masqueraded with selected, predictable IPs
- url: https://docs.cilium.io/en/stable/network/concepts/masquerading/
  title: Masquerading (Cilium)
  checked: '2026-12-13'
  expect:
  - automatically masquerade the source IP address
  - Masquerading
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

A regional hospital runs a claims processor in Kubernetes. A partner firewall allows requests only from a registered source address, and recent node replacement changed the address the partner sees. The network ticket asks for stable outbound identity while keeping ordinary pod communication intact. Before selecting a Cilium feature, the operator needs to trace the packet and clarify who owns routing and address translation.

## What you need to know

### Define the requirement at the destination

“Pods need internet access” is not a complete egress requirement. Record the source workloads, destination CIDRs or services, expected source address, return path, and whether the destination is inside the cluster, the private network, or a public network. Ask whether the remote system must identify individual pod addresses or only a known cluster egress address. Include IPv4 or IPv6, protocol, and any source allowlist maintained outside Kubernetes.

This inventory avoids mixing three different functions: selecting permitted traffic, choosing a route, and translating a source address. Network policy can constrain which endpoints may communicate. Routing determines the next hop. Source network address translation, or SNAT, changes the source seen beyond the translation point. A successful policy decision alone does not ensure that the remote network has a return route.

### Understand ordinary masquerading

Pod addresses commonly come from private ranges that external networks do not route. Cilium masquerading rewrites the source of traffic leaving the cluster to a node address. The destination can then reply to a routable node address, provided the surrounding network routes that address correctly. The remote service sees the translated address rather than the original pod address.

Native routing changes which destinations are translated. Cilium excludes destinations in the local node's pod allocation range by default. Operators can configure a wider native routing CIDR when pod addresses are routed across that network. In some public cloud environments, Cilium detects the VPC range when the native routing CIDR is not configured. Do not assume this behavior applies identically to every installation. Inspect the active configuration and the network design.

Masquerading is not a source-address reservation service. If a partner requires a durable, narrow allowlist, a node address may still change during scaling, failover, or node replacement. The change request must establish how the address is provisioned and routed, and what happens when the selected node is unavailable.

### Use an egress gateway for selected workloads

Cilium Egress Gateway routes matching pod traffic destined for selected external CIDRs through gateway nodes. Matching packets are masqueraded to selected predictable addresses associated with those nodes. This can fit a partner allowlist when only designated workloads and destinations require that path. The address must be provisioned and configured on network-facing interfaces in a way supported by the environment. The external network must also send return traffic correctly.

This feature has prerequisites and boundaries. The documentation requires BPF masquerading and kube-proxy replacement. It is incompatible with the `kvstore` identity allocation mode, Cluster Mesh, and CiliumEndpointSlice. The gateway chosen by a policy must be in the same cluster as the selected pods. New pods can briefly send traffic before policy enforcement applies, so a strict allowlist rollout needs a plan for startup traffic and validation.

An egress gateway does not replace policy. It is a path and source address mechanism. Keep the workload selector and destination scope narrow, and separately enforce which workloads are allowed to initiate the connection. Network operators should agree on address ownership, failover, and route advertisement before enabling the policy.

### Compare the common approaches

| Approach | What the remote system sees | Suitable requirement | Main operational check |
|---|---|---|---|
| Ordinary masquerading | A node address for translated traffic | General outbound connectivity | Confirm node routing and actual source address |
| Native pod routing | Pod address for destinations in configured routable ranges | Networks that route pod CIDRs directly | Confirm return routes and CIDR scope |
| Egress Gateway | Selected gateway address for matching workloads and destinations | Predictable egress identity for a subset of traffic | Confirm feature prerequisites, address provisioning, and gateway reachability |

No row is universally preferred. Choose based on the actual source identity requirement and the network's ability to route both directions. Avoid using a broader CIDR or more workloads than the ticket calls for.

## How it works in practice

The hospital change request identifies namespace `claims`, label `app=processor`, destination `198.51.100.40/32`, and an approved egress address on a designated gateway node. The example uses a documentation-only destination range and illustrative labels. The operator first verifies that the installed Cilium version supports the planned fields and that BPF masquerading, kube-proxy replacement, identity mode, and interface provisioning satisfy the documented prerequisites.

The policy selector should include the workload identity and namespace. A destination CIDR limits which external traffic is redirected. A simplified policy shape is:

```yaml
apiVersion: cilium.io/v2
kind: CiliumEgressGatewayPolicy
metadata:
  name: claims-partner-egress
spec:
  selectors:
  - podSelector:
      matchLabels:
        app: processor
    # Include the namespace as an identity-relevant pod label.
  destinationCIDRs:
  - 198.51.100.40/32
  egressGateway:
    # Set the gateway node and egress address using the supported
    # fields for the installed Cilium release and site design.
```

This fragment is an intent sketch, not an apply-ready resource. Consult the current API reference for exact gateway selection fields, and use the `io.kubernetes.pod.namespace` label when selecting a namespace. A cluster-scoped `CiliumEgressGatewayPolicy` must not set `metadata.namespace`. Validate selectors against the actual pod labels before rollout.

The change sequence starts outside Kubernetes: reserve and configure the address on the gateway node, confirm the upstream router knows the path, and make sure return traffic can reach that node. Then review the selected pod and destination scope. Apply in a controlled environment and observe a test connection at both ends. The remote firewall log should record the expected source address. A packet capture or flow record inside the cluster can help confirm the original workload and destination, while external logs confirm the translated identity.

Check Cilium status and relevant policy state after rollout. Test an existing pod and a newly started pod because policy enforcement has a documented startup delay. Also test a destination outside the selected CIDR to ensure unrelated traffic does not take the partner path. Watch for connection failures during gateway node maintenance and document how the address and route move during recovery.

If the requirement is merely access to an internal VPC service, first determine whether that destination is natively routed and should preserve pod source identity. Applying a fixed egress path to all destinations can add unnecessary translation and operational dependencies. If the partner requires one source address, ordinary masquerading may not meet the durability requirement. The design decision follows from the observed remote source and return route, not from the feature name.

## Common pitfalls

- **Allowing a changing node address at the partner.** Confirm the real source seen remotely and arrange stable address ownership when the requirement demands it.
- **Treating a policy as a route.** Verify next hops and return routes separately from network policy enforcement.
- **Selecting every pod or every destination.** Narrow the selector and destination CIDRs to the approved application flow.
- **Forgetting startup behavior.** Test newly created pods and account for the interval before the egress policy applies.
- **Ignoring prerequisites.** Check BPF masquerading, kube-proxy replacement, identity allocation mode, and incompatibilities first.
- **Assuming the example fragment is universal.** Confirm API fields and address provisioning against the installed release and infrastructure.

## Exam focus

- Distinguish workload selection, routing, and source NAT in an egress design.
- Identify when ordinary masquerading may expose a variable node address.
- Choose an egress gateway when selected workloads need a predictable external source address.
- Recognize the role of native routing CIDRs and return routes.
- Check documented feature prerequisites and operational limits before deployment.

## Summary

- Start with source workloads, destination scope, source identity, address family, and return path.
- Ordinary masquerading usually presents a node address for translated outbound traffic.
- Native routing can preserve pod addresses when the surrounding network routes them.
- Egress Gateway can steer selected pod traffic and SNAT it to a predictable gateway address.
- Egress design depends on infrastructure provisioning and routing beyond Kubernetes.
- Validate both existing and newly created pods, plus traffic outside the selected destination range.
