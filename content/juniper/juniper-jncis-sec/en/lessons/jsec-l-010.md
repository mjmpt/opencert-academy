---
id: jsec-l-010
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ipsec-1
lang: en
title: Route traffic through a site-to-site IPsec tunnel
summary: Trace route-based VPN traffic from a security policy and route through st0 to the IPsec security association,
  then verify the return path.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/topic-map/security-route-based-ipsec-vpns.html
  title: Route-Based IPsec VPNs (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - finds a route through a secure tunnel interface (st0
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/task/srx-troubleshooting-vpn-tunnel-that-is-down.html
  title: Troubleshoot a VPN Tunnel That is Down (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - Run the show security ipsec security-associations command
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
A manufacturer connects a small distribution office to its central inventory network through two SRX gateways. Both IKE and IPsec associations are active, but users report that the inventory server times out after a route change. The administrator must trace a packet through route selection, policy, and tunnel state without broadening access as a guess.
:::

## What you need to know

### Route-based VPN forwarding

A route-based VPN uses a secure tunnel interface, commonly an `st0` unit, as the routed path to a VPN peer network. The VPN object is bound to the tunnel interface. A route for the remote destination points to that interface, while security policies govern whether traffic from one zone may reach the other. The route chooses the forwarding path. The policy controls whether the flow is permitted.

This separation helps when a site has several remote networks or when routing protocols exchange reachability through the VPN. Multiple policies can govern traffic that uses the same tunnel. A route-based design can also support hub-and-spoke arrangements and primary and backup paths. It does not remove the need for compatible peer proposals, selectors, security zones, or remote-side configuration.

An `st0` interface is not a WAN interface. It represents the secure tunnel path inside the device. It must be assigned to an appropriate security zone, and route and policy configuration must agree with the intended design. Juniper documents limits and reserved interface ranges for specific HA uses, so administrators should use a unit allocated for ordinary VPN work and confirm platform-specific configuration constraints before deployment.

### Follow the packet through the decision points

For outbound traffic, first identify its source zone and destination address. The security policy must match the source and destination zones, address objects, and application, then permit the flow. A route lookup selects the outgoing interface for the destination. If that route points to the bound `st0` unit, the device can send matching traffic to the VPN tunnel for encapsulation. IKE and IPsec state provide the negotiated protection used on that path.

These checks are related but not interchangeable. An active SA does not install a correct route or permit a firewall policy. A permit policy does not prove that the destination route uses the tunnel. A route through `st0` does not prove that the remote side has a route back. Troubleshoot each control in sequence and preserve the original source and destination addresses while you inspect them.

At the remote gateway, the decapsulated packet must be accepted by the reverse-direction policy and routed to the destination LAN. The server’s host firewall and local routing can still reject the connection. For TCP failures, check whether a handshake reaches the server. For a controlled ping test, confirm that policy permits ICMP and that endpoints answer it. A failed ping by itself does not prove IPsec is down.

### Policy-based comparison

In a policy-based design, the policy itself references the VPN tunnel. This makes the policy and delivery mechanism more tightly linked. It can suit a narrowly defined tunnel where policy-based selection is required by the design or a peer. Route-based VPNs instead use routing through `st0` to select tunnel delivery, with policies separately regulating traffic. The correct choice depends on topology, routing needs, peer interoperability, and required traffic selectors.

Do not migrate a working peer design solely because one model appears simpler. Some third-party peers have requirements for separate SAs or selector behavior. Confirm both endpoints’ supported settings and plan a maintenance window for any architecture change. The control-plane handshake and the packet-forwarding design must be understood together.

| Design element | Route-based VPN | Policy-based VPN |
|---|---|---|
| Tunnel selection | Route points to the VPN-bound `st0` unit | Security policy references the VPN tunnel |
| Policy role | Permits or denies traffic independently of delivery | Policy participates in selecting the tunnel |
| Common fit | Multiple networks, dynamic routing, hub-and-spoke | Specific policy-coupled selection requirements |
| Main verification | Route, `st0` zone, policy, and SAs | Matching policy, tunnel reference, and SAs |

## How it works in practice

For the inventory outage, the administrator writes down the test tuple: client `10.44.8.25`, server `10.80.12.40`, and TCP port `443`. The administrator checks the client VLAN’s zone, the route to `10.80.12.40`, and the matching policy from the client zone to the VPN zone. Then the administrator checks whether the `st0` unit is bound to the expected VPN and zone. The example below is an operational checklist, not a complete configuration template:

```text
show route 10.80.12.40
show security policies hit-count
show security ike security-associations
show security ipsec security-associations
show interfaces st0.12 terse
```

A route lookup should resolve through the intended tunnel unit in a route-based design. If it resolves to the internet interface or a different routing instance, fix the routing decision through the approved change process. If the route is correct but the policy does not match, correct the specific zone, address, or application object. Do not temporarily permit all traffic between zones to test a single application.

The next check is the return route. On the central gateway, the route to `10.44.8.0/24` must lead to the branch tunnel. The reverse security policy must permit the required flow from the VPN zone toward the server zone. The server must have a valid route back to its gateway. A one-way path can produce timeouts even with SAs present and counters increasing in only one direction.

Check the SA output for the expected remote gateway and the relevant VPN. Then generate a small approved test flow while observing counters or logs. If the SA is absent, return to IKE or Phase 2 checks rather than changing the route blindly. If both SAs exist and traffic counters do not move, verify that the test packet matches the policy and route. If outbound counters move but replies do not, investigate the remote policy, route, host firewall, and asymmetric routing.

The troubleshooting workflow begins by asking whether the IPsec SA is active. Juniper’s operational command for that check is `show security ipsec security-associations`. Use the IKE association command as a separate check when no data SA appears. Capture the output before and after the test with timestamps. The comparison helps distinguish a static configuration problem from a tunnel that negotiates only when traffic triggers it.

A practical change record should include the route prefix, next hop, tunnel unit, policy names, peer address, and observed association state. It should also state the expected source and destination zones. Avoid writing keys or private certificate material into the record. After a successful correction, retest both directions and record which exact service was verified. Restore any temporary diagnostic logging that was approved for the window.

:::warning Common pitfalls
- **Assuming an active SA means traffic will pass.** Check routing, policy, zones, and the return path.
- **Treating `st0` as the internet-facing interface.** It is the internal routed tunnel interface.
- **Adding a broad permit rule to test one service.** Match the documented source, destination, and application.
- **Checking only the local gateway.** The remote route, reverse policy, and endpoint gateway can block replies.
- **Using ping as the only service test.** Test the application protocol and confirm ICMP is actually permitted.
- **Confusing policy-based and route-based selection.** Identify how this VPN chooses traffic before editing policies.
:::

:::predict The site-to-site IPsec SA is present and both peers report it up, but the application subnet cannot reach its service. The route table points toward the tunnel interface, while security policy counters remain unchanged. Should the operator rebuild IKE first?
No. Existing IKE and IPsec associations show negotiation completed. Verify route lookup, security policy match, selector coverage, and counters using an approved test flow. Unchanged policy counters suggest traffic is not matching that policy or reaching the expected path, rather than a missing IKE control channel.
:::

:::exam-lens Exam focus
- Explain how a route through `st0` directs traffic into a route-based VPN.
- Separate route selection from security-policy authorization.
- Compare route-based and policy-based tunnel selection.
- Trace both outbound and return traffic through the peer gateways.
- Use IKE and IPsec association state as distinct troubleshooting evidence.
:::

## Summary

- Route-based VPN forwarding depends on a route to the VPN-bound `st0` unit.
- Security policy still decides whether the flow is allowed between zones.
- The remote gateway and endpoint need a working return path.
- Active associations do not prove that routes or policies are correct.
- Trace one concrete source and destination through both gateways before changing configuration.
