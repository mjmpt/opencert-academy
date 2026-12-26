---
id: cca-l-004
exam: cilium-cca
objective_ids:
- cilium-cca-architecture-2
lang: en
title: Datapath models and packet routing choices
summary: Compare tunnel and native routing and trace how Cilium processes traffic on a node.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/network/concepts/routing/
  title: Routing (Cilium)
  checked: '2026-12-13'
  expect:
  - all cluster nodes form a mesh of tunnels
  - routing subsystem of the Linux kernel
- url: https://docs.cilium.io/en/stable/overview/intro/
  title: Introduction to Cilium and Hubble (Cilium)
  checked: '2026-12-13'
  expect:
  - Overlay networking
  - Native routing mode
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
A media company moves a Kubernetes workload from a lab network to a production network shared with managed routers. The platform team must choose whether Cilium should encapsulate traffic between nodes or use the existing routed fabric, and explain what changes in the packet path and operational requirements.
:::

## What you need to know

### A datapath is the packet handling path

Cilium's datapath applies networking functions to packets for endpoints on a node. These include forwarding, service load balancing, policy enforcement, and visibility. Cilium uses eBPF programs in the Linux kernel to implement these functions. The control components configure the datapath, while packets are handled locally by the kernel and Cilium's attached programs.

The distinction matters during troubleshooting. If a Pod cannot reach a remote Pod, first establish whether the packet is local to the node or must cross nodes. Then consider endpoint configuration, policy, service translation if a Service is involved, and the route or tunnel between nodes. A working Kubernetes Service object does not itself prove that the underlay can carry the packet.

### Overlay routing encapsulates node-to-node traffic

In tunnel or overlay mode, Cilium wraps inter-node traffic in an encapsulation protocol. The Cilium documentation states that nodes form a mesh of tunnels, with VXLAN or Geneve available. VXLAN is the documented default. The outer packet travels over ordinary node-to-node IP connectivity, while the inner packet retains the workload communication. This lets the physical network remain unaware of individual PodCIDRs.

The operational advantage is that the underlay generally needs reachability between nodes and permission for the encapsulation traffic. It does not need routes for every Pod range. The cost is additional headers and the corresponding reduction in effective packet MTU. A network firewall that permits ordinary node traffic but blocks the selected UDP encapsulation can break cross-node traffic even when node health checks pass.

### Native routing uses the host routing system

In native routing mode, Cilium does not encapsulate packets for the native path. It delegates packets that are not addressed to a local endpoint to the Linux routing subsystem. The network must be able to route the Pod addresses. The node's routing table, cloud integration, or a routing protocol must provide the necessary next hop or routes.

This mode can fit a routed fabric that already knows PodCIDRs, or a cloud networking integration that makes Pod IPs routable. It avoids tunnel overhead, but moves more responsibility to underlay route distribution and firewall design. Cilium's documentation describes `routing-mode: native` and an `ipv4-native-routing-cidr` setting for native routing. The chosen CIDR describes where native routing applies; it does not magically teach every router how to reach each Pod range.

For native routing, check that every relevant node can forward packets for remote Pod addresses. A route on the sending node is not sufficient if the return path is absent. Confirm the network's route advertisements, route table limits, and allowed source ranges with the network team. Where nodes share a layer 2 network, direct node route automation may apply. Across routed boundaries, route distribution such as BGP may be needed, depending on the design.

| Decision | Encapsulation (overlay) | Native routing |
|---|---|---|
| Underlay knowledge of PodCIDRs | Usually not required | Required through routes or provider integration |
| Inter-node packet form | Workload packet carried in VXLAN or Geneve | Workload packet routed by the Linux and network routing systems |
| Main network prerequisite | Node reachability plus allowed tunnel traffic | End-to-end routing for Pod addresses and return paths |
| Typical tradeoff | Easier underlay integration, extra header overhead | No tunnel overhead, more route integration work |
| First failure check | Tunnel reachability, protocol, and firewall | PodCIDR route presence and symmetry |

### Packet processing is layered

When a Pod sends traffic, its network interface leads into the node's endpoint path. Cilium's eBPF logic can enforce policy and apply service load balancing. For a service destination, the datapath may select a backend and translate the destination before forwarding. If the backend is local, the packet can be delivered within the node. If the backend is remote, the selected routing model carries the packet to its node. At the receiving node, Cilium handles the endpoint side and policy context.

This sequence is a reasoning model, not a promise that every packet traverses identical hooks in every configuration. Features such as host routing, encryption, tunneling, kube-proxy replacement, and cloud IPAM alter details. Use the installed release's architecture and troubleshooting documentation when a hook, interface, or setting matters. For exam decisions, connect the high-level outcome to its dependency: overlay needs tunnel transport; native needs routable Pod addresses.

## How it works in practice

The media company currently has a lab where only node IPs are routed. A production network team offers to advertise PodCIDRs through its routers, with a controlled change window. Before choosing native routing, document the PodCIDR plan, router advertisements, node forwarding behavior, return routes, and filtering. Test one non-production node pair and capture a packet at both sides. A one-way route often appears as a timeout rather than an explicit error.

For an overlay design, verify node-to-node reachability and allow the encapsulation protocol selected in the Cilium configuration. With the default VXLAN mode, the documented transport is UDP port 8472. Geneve uses UDP port 6081. These values must match firewall policy and the configured protocol. Do not open both protocols automatically if the cluster uses only one. Also check the effective MTU along the path. Large transfers that stall while small requests work can indicate a path MTU issue, though application and congestion causes must also be ruled out.

A disciplined decision record might look like this:

```text
Workload range: 10.64.0.0/16
Node reachability: all worker node addresses route across production fabric
Pod route ownership: production routers advertise per-node PodCIDRs
Return path: confirmed from application and database subnets
Selected mode: native, after staged route test
Rollback trigger: missing route, asymmetric path, or policy regression
```

The addresses above are an example plan, not a universal Cilium default. Apply the relevant Cilium configuration using the installation method and version managed by the platform team. Change one environment at a time, validate both directions between representative endpoints, and verify service traffic separately from direct Pod traffic. Direct Pod connectivity tests the routing path; service tests also exercise service load balancing.

If the router team cannot carry PodCIDRs or route tables are constrained, the overlay may better fit the boundary. Validate tunnel transport, MTU, and firewall behavior before rollout. Conversely, if the cloud or network already routes Pod addresses as first-class destinations, native routing can use that integration without an overlay. Neither model removes the need to test policy and return traffic.

### Diagnostic follow-up: interpret an asymmetric route test

A staged native-routing test reaches the remote Pod from the source node, but the response never returns. The forward route alone is not enough to call native routing ready. Confirm that the return route exists from the destination side and that the production fabric advertises and filters the intended per-node PodCIDRs. Capture the route evidence at both sides during the change window. If the reverse path is missing, correct the route advertisement or return path through the network team's approved process, then repeat both directions.

For an overlay test, use the configured encapsulation protocol and verify node-to-node reachability through that transport. A firewall rule for VXLAN does not validate a cluster configured for Geneve, and permitting both by default adds unnecessary exposure. Check effective MTU along the path when large transfers stall but small requests work; also keep application and congestion causes in scope. Test direct Pod connectivity separately from Service traffic because the latter exercises service forwarding as well as routing.

Before approval, record the mode, PodCIDR plan, protocol, effective MTU, route ownership, return path, and rollback trigger. If the network cannot carry PodCIDRs or route tables are constrained, compare the overlay path against those constraints. If Pod addresses are already routed as destinations, verify that integration rather than assuming it. The decision should identify the tested path and its limits, not claim that one model is universally better.

:::predict A native-routing test reaches the remote Pod, but replies do not return. Which evidence is missing before the change can be approved, and which two directions must be tested?
The destination-side return route and its route or filtering evidence are missing. Test source-to-destination and destination-to-source paths before approval; a one-way route does not establish working connectivity.
:::

:::warning Common pitfalls
- **Assuming native mode distributes routes.** Confirm the router or provider integration that makes PodCIDRs reachable.
- **Allowing the wrong tunnel protocol.** Match the active VXLAN or Geneve setting and its UDP transport.
- **Ignoring return routes.** Validate both directions across all involved subnets.
- **Treating a Service test as a pure route test.** Check direct Pod reachability and Service behavior separately.
- **Ignoring encapsulation overhead.** Include effective MTU in throughput and large-packet testing.
:::

:::exam-lens Exam focus
- Explain how overlay mode carries inter-node packets without underlay PodCIDR routes.
- Identify native routing's dependency on reachable Pod addresses and Linux routing.
- Compare the operational simplicity of tunnels with native routing integration requirements.
- Trace where the node datapath can apply policy and service handling.
:::

## Summary

- The datapath is the kernel packet handling path configured by Cilium components.
- Overlay routing uses VXLAN or Geneve tunnels between nodes and adds packet overhead.
- Native routing delegates forwarding to the Linux and network routing systems.
- Choose based on underlay route capability, tunnel support, MTU, and operational ownership.
- Test direct Pod paths, Service paths, policy, and return traffic independently.
