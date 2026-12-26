---
id: encor-l-2.2
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-2.2]
lang: en
title: "Data path virtualization with VRFs: separate routing on one device"
summary: "Each VRF owns a routing table and the interfaces attached to it. Identical prefixes can coexist because lookups stay inside one table. Route distinguishers prevent collisions and route targets control sharing. Shared services need explicit leaks or per VRF service interfaces. Verification checks interface, route and ping inside the same VRF."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4364.txt
    title: "RFC 4364, BGP/MPLS IP Virtual Private Networks (IETF)"
    checked: 2026-12-10
    expect: ["BGP/MPLS IP Virtual Private Networks"]
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A logistics company shares one pair of distribution routers between warehouse scanners, office users and a guest wireless network. Overlapping address plans cause route leaks: scanner traffic occasionally follows the office default route and guest clients can suddenly reach an internal test server. The team wants separate routing and forwarding tables on the same devices, with clear interface assignment and leak free defaults. The change introduces VRF instances per traffic type and a verification plan that proves isolation before scanners rely on it in production.
:::

:::predict The scanner and office VRFs both contain 10.44.8.0/24, and a scanner packet follows its VRF default route instead of the office route; what is the most direct explanation?
Route lookup is scoped to the scanner VRF, where the more specific destination route is absent. The duplicate prefix in the office VRF is not considered unless an explicit route leak or shared forwarding path exists.
:::

## What you need to know

### A VRF is a separate routing table with attached interfaces

A Virtual Routing and Forwarding instance, VRF, is a data path virtualization construct inside one router. Each VRF owns its own routing table, its own set of attached interfaces and its own forwarding decisions. Two VRFs can contain identical IP addresses, such as 10.10.0.0 networks at two partner sites, without conflict because a route lookup happens inside the VRF attached to the incoming interface. The global routing table is the default instance that exists on most platforms, often left for management or legacy traffic that was never migrated. The exam wiring rule is simple: an interface joined to a VRF sends and receives traffic only through that VRF table. A physical interface, a VLAN subinterface or a tunnel interface each belongs to exactly one VRF at a time. That assignment is the data path decision. Everything else, including route leaking, default routes and quality policy, operates inside the chosen table. When a stem reports that identical subnets coexist on one router, the mechanism is VRF separation. When a stem reports that traffic leaks between tenants, look for a route target import mistake, a shared interface or a deliberate leak that was configured too broadly

### Route targets and route distinguishers

MPLS VPN designs attach two identifiers to a VRF. The route distinguisher makes otherwise identical prefixes unique across providers by prepending a value, forming a VPN IPv4 address. Route targets are communities that control which VRFs may import or export routes. An export route target marks routes leaving a VRF, and an import route target decides which marked routes enter a local VRF. The exam expects that functional separation: distinguisher prevents collision, targets control sharing. Local VRF to VRF leaking on one router uses route import statements in forwarding table configuration and is a deliberate administrative action, never an accident of the data plane. In a purely local design with interfaces in different VRFs and no MPLS core, route targets may not be needed for basic isolation, because interface attachment alone separates forwarding. The objective wording asks students to configure and verify data path virtualization, so the IOS XE pattern is vrf definition, address family attachment, interface assignment and per VRF show commands. Route target questions usually involve a provider VPN or a hub design, where the stem mentions leaking routes between sites that share a customer VPN

### Defaults, management and shared services

Separate tables create an operational problem: shared services. A router with finance, operations and guest VRFs still needs a management address reachable by operators, possibly a shared DNS or NTP service and possibly an internet breakout for one tenant only. Each shared need requires an explicit design: put management interfaces in the global table and never leak tenant routes there, place a shared service interface in each VRF, or leak specific routes both ways with route maps that match only the intended prefixes. The default mistake is accidental: a static default route in one VRF points at an interface that belongs to another VRF, and the platform either rejects the configuration or forwards unexpectedly after a change. Exam stems test this by asking which traffic can ping which address after VRFs are assigned. The disciplined method is to draw three columns, global, tenant A and tenant B, list interfaces under each column and then list routes that are allowed to cross columns. If a service is not listed as a crossing, it must be reachable inside its own column. That table also exposes the classic fault where a guest VRF has no default route, so local wireless works and internet access fails. Isolation was achieved. Availability was not

### Verification from the data path outward

Verification starts at interface assignment, because every later lookup depends on it. Show commands list interfaces per VRF, routing tables per VRF and routes for a specific prefix inside a specific table. A ping issued from a VRF context proves the forwarding path for that tenant without entering the global table by accident. The exam style output often shows the same destination reachable in one VRF and unreachable in another, which is correct behavior rather than a fault. The engineer therefore verifies three facts in order: the interface sits in the intended VRF, the intended prefix exists in that VRF table with the intended next hop and a VRF aware ping follows the intended egress interface. Route leaking tests reverse the order: confirm the leaked prefix exists only in the importing VRF, confirm the route map matched the intended prefix length and confirm that no unintended default leaked with it. Those checks separate a deliberate shared service design from a security incident. Documenting the leak list in the change record prevents the next operator from removing a necessary leak or widening it during troubleshooting

## How it works in practice

The distribution routers split operations scanners, office users and guest wireless into three VRFs. The IOS XE fragments below create the operations VRF, attach its VLAN interface and verify a tenant route without touching the office table.

```text
DIST1(config)# vrf definition OPS
DIST1(config-vrf)# rd 65001:10
DIST1(config-vrf)# address-family ipv4
DIST1(config-vrf-af)# route-target import 65001:10
DIST1(config-vrf-af)# route-target export 65001:10
DIST1(config)# interface Vlan110
DIST1(config-if)# ip vrf forwarding OPS
DIST1(config-if)# ip address 10.110.0.1 255.255.255.0
DIST1# show ip route vrf OPS 10.110.5.0
Routing entry for 10.110.5.0/24
  Known via "static", distance 1
  * 10.110.0.254, via GigabitEthernet1/0/1
DIST1# ping vrf OPS 10.110.5.10
```

The output confirms the isolation decision in the correct order. The VRF definition exists, the scanner VLAN interface joins the OPS table and the route for the scanner server network resolves inside that table. The VRF aware ping then tests the actual tenant path instead of the global default path. Guest and office traffic remain unaffected because their interfaces belong to different tables, even though all three VLANs terminate on the same chassis. A ticket that reports scanner reachability can now be diagnosed inside OPS alone: interface table, OPS route table and OPS egress interface.

The team deliberately leaks only the DNS server route into OPS and GUEST, and records that leak in the change ticket with a route map that matches a single host prefix. The verification step shows the DNS prefix present in each importing VRF and shows the finance server prefix absent from GUEST. That negative check is the security proof the change board requested. It also gives operators a maintenance rule: any future leak needs a prefix list entry and a negative test, because interface separation alone no longer describes the design once leaks exist.

### Comparison

| VRF element | Purpose | Exam signal |
| --- | --- | --- |
| Interface assignment | Bind a port or VLAN to one table | Identical subnets coexist on one router |
| Route distinguisher | Make equal prefixes unique in a VPN | Overlapping customer address plans |
| Route target import | Control which routes enter a VRF | Leak between sites or tenants mentioned |
| Per VRF default route | Give one tenant its own exit path | Local traffic works, internet fails in one VRF |

:::warning Common pitfalls
- Assigning the same physical interface to two VRFs and expecting the router to choose per packet.
- Creating VRFs but leaving the static default route only in the global table.
- Leaking a full table between tenants to reach one DNS server.
- Testing reachability with a global ping and declaring a tenant VRF broken.
- Confusing a route distinguisher with a route target during a VPN sharing question.
:::

:::exam-lens Exam focus
- Assign interfaces, routes and defaults to a named VRF and predict reachability per tenant.
- Separate route distinguisher uniqueness from route target sharing control.
- Verify with per VRF route and ping output rather than global table checks.
- State leaks explicitly and test both the leaked prefix and a forbidden prefix.
:::

## Summary

- Each VRF owns a routing table and the interfaces attached to it.
- Identical prefixes can coexist because lookups stay inside one table.
- Route distinguishers prevent collisions and route targets control sharing.
- Shared services need explicit leaks or per VRF service interfaces.
- Verification checks interface, route and ping inside the same VRF.
