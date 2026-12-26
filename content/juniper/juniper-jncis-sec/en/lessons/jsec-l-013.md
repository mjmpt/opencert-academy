---
id: jsec-l-013
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ipsec-3
lang: en
title: Choose a site-to-site VPN topology
summary: Compare route-based and policy-based site-to-site VPNs and trace how route selection, security policy,
  and tunnel mode work together.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/topic-map/security-ipsecvpn-overview.html
  title: IPsec VPN Overview
  checked: '2026-12-13'
  expect:
  - two LANs (site-to-site VPN)
  - entire original IP packet
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/topic-map/security-route-based-ipsec-vpns.html
  title: Route-Based IPsec VPNs
  checked: '2026-12-13'
  expect:
  - route-based VPN
  - secure tunnel interface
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
A regional health provider connects a clinic SRX to its data center across an untrusted internet circuit. The clinic uses a new subnet, and the network team expects to add a second data center path next quarter. The change reviewer must choose a VPN model that supports clear routing and policy controls without treating the public WAN as trusted.
:::

## What you need to know

### The tunnel protects traffic between gateways

A site-to-site VPN connects two routed networks through a public or otherwise shared WAN. Each security gateway represents its local site and negotiates with the other gateway. Juniper describes the tunnel as the IPsec connection between participants, which is distinct from the protocol term “tunnel mode.” This distinction matters because an operational VPN can be called a tunnel even though tunnel mode describes packet encapsulation.

In tunnel mode, the original IP packet, including its original header, is encapsulated inside a new packet. The outer header carries the gateway addresses needed to cross the WAN. At the receiving gateway, IPsec processing validates and removes the encapsulation before forwarding the inner packet toward its destination. Juniper devices use tunnel mode for IPsec tunnels. ESP is commonly selected because it can provide confidentiality and integrity protection. The algorithms and authentication method must match the peer and platform.

IKE manages peer authentication and negotiates security associations. The IKE security association protects the negotiation channel. The IPsec security association describes how user packets are protected. A VPN can therefore have a reachable peer but still fail to pass protected data if its IPsec parameters or traffic selectors do not agree. Conversely, correct cryptographic settings do not create a route to the remote LAN or authorize a security policy.

### Route-based VPN separates forwarding from the tunnel

In a route-based design, an IPsec VPN is bound to a secure tunnel interface, commonly an `st0.x` unit. A route for the remote LAN points to that interface. Normal destination-based forwarding chooses the route, and a security policy controls whether the traffic is permitted between zones. This separation is useful when several policies need to use one tunnel or when dynamic routing, failover paths, or hub-and-spoke forwarding are required.

Think of the route as the forwarding decision and the policy as the authorization decision. A route can direct a packet toward `st0.13`, but a policy can still deny it. A permit policy cannot make an unreachable destination use the VPN if the routing table points elsewhere. Both checks are required. The st0 unit is also bound to a specific VPN, so a route through that unit is associated with that VPN’s negotiated security associations.

A route-based design often makes future growth easier. A branch can advertise or learn multiple remote prefixes across the tunnel, subject to platform and design support. A second tunnel can have its own interface and route preference. Confirm platform and release support before relying on a particular routing protocol or topology.

### Policy-based VPN ties matching traffic to a VPN

A policy-based design selects traffic for the VPN through policy configuration. The policy identifies the traffic that should be protected and associates that selection with the VPN behavior. This can fit a small fixed connection with narrow traffic requirements. It can become harder to operate when many prefixes, policies, or redundant paths must be managed, because the traffic selection and VPN association are more tightly coupled.

Do not infer that a policy-based VPN is simply a normal zone policy with encryption added. Juniper configuration behavior and feature support differ by process, platform, and Junos release. The current Juniper overview notes that policy-based IPsec is not supported with the `iked` process on listed SRX platforms. The design must be checked against the actual platform and release. A legacy configuration that commits on one release is not proof of support for a newly deployed device.

### Subnet overlap changes the design

When local and remote sites use overlapping address space, ordinary routing cannot distinguish which site owns a destination address. A route-based VPN can be used in supported designs with translation or other routing controls, but simply adding a route does not resolve ambiguous addressing. Inventory the real prefixes first, determine whether renumbering or NAT is appropriate, then validate the selected traffic and return path. Never solve overlap by broadening a policy to all addresses.

### Topology drives operational tradeoffs

A direct site-to-site connection is simple when two sites need a single protected path. A hub-and-spoke design terminates multiple site tunnels at a central gateway. If a spoke must reach another spoke, the hub needs routes between the tunnel interfaces and policies permitting that transit. The VPN itself does not automatically make every connected site mutually reachable.

For primary and backup paths, routing must express which path is preferred and what conditions make it unusable. A second configured VPN does not guarantee failover. Check route preference, peer reachability, policy parity, and monitoring behavior. For dynamic routing across a tunnel, confirm protocol support and interface type for the target device and release.

## How it works in practice

The provider has clinic LAN `10.24.8.0/24`, data center LAN `10.80.0.0/16`, and public peer addresses assigned by its carrier. The operations team chooses route-based IPsec so route control remains explicit. The following is an abbreviated configuration outline, not a complete deployable peer configuration. Names, proposals, authentication material, zones, and interface addresses must be completed from the approved design.

```text
set interfaces st0 unit 13 family inet
set security ipsec vpn clinic-dc bind-interface st0.13
set routing-options static route 10.80.0.0/16 next-hop st0.13
set security policies from-zone clinic to-zone vpn policy clinic-to-dc match source-address clinic-net
set security policies from-zone clinic to-zone vpn policy clinic-to-dc match destination-address dc-net
set security policies from-zone clinic to-zone vpn policy clinic-to-dc match application any
set security policies from-zone clinic to-zone vpn policy clinic-to-dc then permit
```

This outline demonstrates the key relationships only. A complete SRX configuration also needs interface and zone membership, address objects, IKE gateway and policy, IPsec proposal and policy, a VPN referencing those objects, and a compatible peer configuration. Use the vendor configuration example for exact hierarchy and syntax on the selected release. Do not copy cryptographic settings without checking both endpoints.

Review the forwarding path in order. First, confirm that a clinic host uses the SRX as its gateway. Next, inspect the route lookup for `10.80.12.20`; it should resolve through the intended st0 unit. Then confirm that the policy from the clinic zone to the VPN zone matches the source, destination, and application. Finally, check IKE and IPsec state and generate controlled test traffic. Verify the return route and remote policy as well. A successful IKE negotiation alone proves peer negotiation, not end-to-end application access.

| Design choice | Traffic selection | Useful when | Review concern |
|---|---|---|---|
| Route-based VPN | Destination route selects st0; policy permits the flow | Multiple prefixes, routing protocols, redundant paths, hub-and-spoke | Validate route, policy, and return path independently |
| Policy-based VPN | Policy-matched traffic is associated with VPN behavior | Fixed, limited traffic sets on a supported platform | Confirm current release and process support |
| Direct site-to-site | One gateway pair protects traffic between two sites | Two sites and a simple topology | Plan address ranges, peer identity, and failure handling |
| Hub-and-spoke | Each spoke terminates at a hub; hub routes and policies transit | Centralized branch access | Add explicit spoke-to-spoke routing and authorization when required |

:::warning Common pitfalls
- **Treating tunnel status as application reachability.** Check route, policy, selectors, and both directions after confirming the SAs.
- **Assuming the VPN implies authorization.** A security policy still decides whether traffic is permitted.
- **Using route-based and policy-based terminology interchangeably.** Identify how the device selects protected traffic before troubleshooting.
- **Forgetting the return route.** The far site needs a path back to the source prefix and a matching policy.
- **Expecting hub-and-spoke transit automatically.** Add and verify routes and inter-zone policies at the hub.
- **Relying on old policy-based behavior without checking support.** Confirm process, platform, and Junos release in current documentation.
:::

:::exam-lens Exam focus
- Explain how tunnel mode encapsulates the original packet between gateway endpoints.
- Distinguish route-based forwarding through st0 from policy-based traffic selection.
- Separate the roles of routing, security policy, IKE, and IPsec SAs.
- Recognize why hub-and-spoke traffic needs explicit routing and policy controls.
- Check platform and release support before selecting a VPN mode.
:::

:::predict A design review shows several small, stable branch prefixes and a route-based VPN already using a secure tunnel interface. The change request proposes replacing it with policy-based tunnels to make routing simpler. Which design should the reviewer retain, and what evidence should guide that decision?
Retain the route-based design unless a documented requirement calls for policy-based behavior. The existing tunnel interface and stable prefixes provide a clear routing boundary, while policy-based VPNs couple protected traffic selection to policy configuration. Validate route ownership, security policy permission, and the remote peer's matching design before approving any topology change. The proposal alone is not evidence that the current route-based model is faulty.
:::

## Summary

- A site-to-site VPN protects traffic between security gateways across a shared WAN.
- Juniper IPsec tunnels use tunnel mode, which encapsulates the original packet.
- Route-based VPNs use a route through a bound st0 interface and a permitting policy.
- Policy-based selection couples protected traffic more closely to policy configuration.
- Tunnel establishment alone does not prove end-to-end reachability or authorization.
- Topology, address overlap, return routes, and release support belong in the design review.
