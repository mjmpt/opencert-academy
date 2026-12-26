---
id: cca-l-028
exam: cilium-cca
objective_ids:
- cilium-cca-bgp-external-networking-2
exam_version: Not stated on the current public exam page or exam-language guide
lang: en
title: Connect a Cilium cluster to external routers
summary: Compare BGP route advertisement with native routing and egress gateway designs, then verify the advertised
  path.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/network/bgp-control-plane/bgp-control-plane/
  title: Cilium BGP Control Plane (Cilium)
  checked: '2026-12-13'
  expect:
  - advertise routes to connected routers
  - do not use it to establish reachability within the cluster
- url: https://docs.cilium.io/en/stable/network/bgp-control-plane/bgp-control-plane-configuration/
  title: BGP Control Plane Resources (Cilium)
  checked: '2026-12-13'
  expect:
  - CiliumBGPClusterConfig
  - Defines prefixes that are injected into the BGP routing table
- url: https://docs.cilium.io/en/stable/network/bgp-control-plane/bgp-control-plane-operation/
  title: BGP Control Plane Operation Guide (Cilium)
  checked: '2026-12-13'
  expect:
  - cilium bgp peers
  - expected number of routes are being advertised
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
A manufacturing company runs a Kubernetes cluster on its own rack servers. External applications must reach selected services, and the network team wants the ToR routers to learn the relevant cluster routes dynamically. The cluster currently has working pod-to-pod traffic, but no reliable path from the corporate network to service addresses. The change needs a clear boundary between Cilium's BGP control plane, the packet datapath, and the routers that carry traffic.
:::

## What you need to know

### BGP advertises reachability

Border Gateway Protocol communicates routing information between routers. Cilium's BGP Control Plane can advertise routes to connected routers, making pod networks or Services reachable from outside the cluster in networks that support BGP. This feature does not program Cilium's datapath and does not establish reachability within the cluster. BGP can tell a router where a prefix is reachable; it does not, by itself, make a node forward packets correctly or configure every firewall and return path.

Treat the design as two coordinated planes. The control plane establishes peer sessions and advertises selected prefixes. The data plane forwards packets once the network has a route. A healthy session is necessary for dynamic advertisement, but it does not prove that the correct prefix was selected, accepted, installed by the router, or usable by the destination. Confirm each boundary with the responsible network team.

### Understand Cilium's resources

The BGP configuration uses Kubernetes custom resources. `CiliumBGPClusterConfig` selects one or more nodes and defines BGP instances and peers. It identifies the local ASN, peer ASN, peer address, and a reference to peer settings. `CiliumBGPPeerConfig` can hold settings shared by peers. `CiliumBGPAdvertisement` defines which prefixes are injected into the BGP routing table. `CiliumBGPNodeConfigOverride` allows node-specific configuration.

Resource boundaries matter during review. A selector that matches no nodes means no intended speakers receive the configuration. A peer reference that names a missing resource prevents the expected peer settings from being applied. Multiple cluster configurations selecting the same node can conflict. Check the resource status and the selected node labels instead of assuming that accepted YAML implies an active session.

The BGP Control Plane is enabled through the Cilium installation configuration. The documented Helm value is `bgpControlPlane.enabled=true`; after changing it, the Cilium agents must receive the updated configuration. The exact release and installation method determine the command and change procedure, so follow the matching version's installation guide.

### Choose what to advertise

An external connectivity requirement should state whether external clients need pod CIDR reachability, service reachability, or only outbound access. Advertising a route does not equal providing a stable source address for outbound connections. If a partner allowlists the source of a pod's outbound session, evaluate masquerading or Egress Gateway separately. If an external client initiates a connection to a service, service advertisement and a correct return path may be the relevant need.

Address families must align. Cilium can advertise IPv4 and IPv6 in single-stack or dual-stack configurations, but it can advertise only the family supported by the configured Cilium agent. An IPv6-only agent cannot advertise IPv4 routes, and the converse also applies. Confirm peer address family and advertised family during planning.

| Design option | Route information exchanged | Common fit | Key check |
|---|---|---|---|
| BGP Control Plane | Cilium advertises configured prefixes to external peers | Dynamic external reachability for pod networks or Services | Confirm sessions, selected advertisements, router acceptance, and return routes |
| Static routing | Network operator installs routes manually | Small or stable networks with limited changes | Keep next hops and prefix changes synchronized |
| Native routing without BGP | Existing network routes pod ranges by another mechanism | Environments with centrally managed routes or directly connected networks | Confirm every required router has the pod routes |
| Egress Gateway | Selected outbound traffic uses gateway nodes and source addresses | Workloads need predictable egress identity | Confirm egress requirements and feature prerequisites |

These patterns solve different problems and can coexist. BGP is not automatically a replacement for NAT. Static routes are not a BGP peer. Native routing describes packet forwarding without Cilium encapsulation in relevant designs, not route distribution by itself.

## How it works in practice

For the manufacturing cluster, the network team confirms the local and peer ASNs, peer addresses, routable node interfaces, service exposure model, address family, and permitted prefixes. They also confirm how the external router sends return traffic. The Cilium administrator then maps the approved nodes to a selector and defines the peer and advertisement resources using the schema supported by the installed version.

A simplified cluster configuration illustrates the relationships:

```yaml
apiVersion: cilium.io/v2
kind: CiliumBGPClusterConfig
metadata:
  name: rack-speakers
spec:
  nodeSelector:
    matchLabels:
      rack: rack-a
  bgpInstances:
  - name: rack-a-router
    localASN: 65010
    peers:
    - name: tor-a
      peerASN: 65020
      peerAddress: 192.0.2.1
      peerConfigRef:
        name: tor-peer-settings
```

The addresses and ASNs above are examples from documentation address space. A complete deployment also defines the referenced peer configuration and an advertisement policy. Do not copy a partial example as an operational configuration. Review the release-specific resource documentation, permitted prefixes, route filters, and security requirements with the network team.

After applying the resources, inspect peer state:

```sh
cilium bgp peers
cilium bgp routes available ipv4 unicast
cilium bgp routes advertised ipv4 unicast
```

`cilium bgp peers` shows sessions across nodes. Confirm that each intended node has the expected peer and that its state is `established`. Then inspect local available routes and routes advertised to the peer. Compare the advertised prefixes and next hops with the change request. A peer may be established while the wrong prefix is advertised, so session state alone is not the acceptance test.

Finally, have the network team confirm that the router accepted and installed the route. Test from a permitted external host to the intended service, then verify the response path and application health. If traffic fails, narrow the fault domain: inspect Cilium resource status, peer state, advertised routes, router route tables, firewall rules, and endpoint service behavior. Avoid restarting every Cilium agent before determining which layer is failing.

For peer auto-discovery, the documented `DefaultGateway` mode can discover a default gateway and form a BGP session, typically to a ToR switch. The switch must support dynamic neighbors with a listen range, and its configuration must match the Cilium peer assumptions. In a multihomed setup, this mode establishes one session per address family using the lower-metric default route; it does not create multiple sessions for that same family. Configure peer addresses manually when the design requires multiple concurrent peers for one family.

### Worked diagnostic: an established peer is not route acceptance

The Cilium BGP peer is `established`, but the external client still cannot reach the selected service. This proves that a BGP session exists; it does not prove that the right prefix was selected, advertised, accepted by the router, or usable along the return path. Check the node selector and advertisement resource status, compare Cilium's available and advertised routes with the approved prefix list, then ask the network team whether the router installed the route. Finally test from an authorized external host and verify the service response. Keep these records separated in the change ticket so a healthy session cannot mask an empty advertisement or an external route-filter issue.

:::predict `cilium bgp peers` shows the expected peer as established, but the route view contains no expected service prefix. Should the team restart agents or ask the router team to change filters immediately?
Neither action is supported yet. Inspect the selected nodes, advertisement resource and Cilium's available and advertised routes first. Confirm which prefix the change intended to announce. Only after Cilium advertises the expected route should the network team check router acceptance, filters, and the return path.
:::

:::warning Common pitfalls
- **Expecting BGP to fix internal forwarding.** It advertises routes externally but does not program the datapath or create cluster reachability.
- **Advertising an unapproved prefix.** Review the advertisement scope and router filters before enabling a speaker.
- **Checking only the session.** Compare advertised routes, router-installed routes, and end-to-end traffic.
- **Ignoring node selection.** Verify that labels select the intended nodes and that no conflicting configuration selects them.
- **Mixing address families.** Align agent capability, peer transport, and route advertisements for IPv4 or IPv6.
- **Assuming auto-discovery creates all peers.** Understand its default-route and multihoming limits before relying on it.
:::

:::exam-lens Exam focus
- Explain what Cilium BGP advertises and what it does not configure.
- Identify the roles of cluster configuration, peer configuration, and advertisement resources.
- Choose between BGP, static routing, native routing, and egress-specific designs from the connectivity requirement.
- Confirm matching address families and node selectors.
- Use peer and route inspection to distinguish session health from route correctness.
:::

## Summary

- Cilium BGP distributes selected routes to external routers; it does not program Cilium's datapath.
- Cluster, peer, and advertisement resources define different parts of the control plane.
- External reachability requires correct route selection, router acceptance, forwarding, and return paths.
- The configured agent address family constrains what Cilium can advertise.
- Inspect peer state and advertised routes, then verify the router and an end-to-end flow.
- Choose BGP for dynamic route exchange, while keeping source NAT and egress identity as separate decisions.
