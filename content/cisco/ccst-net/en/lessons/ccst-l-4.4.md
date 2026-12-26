---
id: ccst-l-4.4
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-4.4]
lang: en
title: "Basic routing concepts"
summary: "Explain default gateways, local versus remote delivery, and layer 2 versus layer 3 switches in basic routing."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Windows Commands)"
    checked: 2026-12-09
    expect: ["subnet mask", "default gateway", "Dynamic Host Configuration Protocol (DHCP)"]
  - url: https://www.rfc-editor.org/rfc/rfc1918.txt
    title: "Address Allocation for Private Internets (RFC 1918)"
    checked: 2026-12-09
    expect: ["private address space"]
  - url: https://www.rfc-editor.org/rfc/rfc4861.txt
    title: "Neighbor Discovery for IP Version 6 (RFC 4861)"
    checked: 2026-12-09
    expect: ["Neighbor Discovery", "IPv6"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A clerk moves a laptop from the ground floor to a first floor desk. The cable is longer, the wall point is new, and the clerk phones to say the internet still works but the team file server does not. The file server sits on the ground floor subnet. The moving desk sits on a first floor subnet whose gateway is a layer 3 switch for one legacy corner. Half the story is addressing. The other half is device layer. Routing decides between networks. Switching decides inside one. The exam tests that sentence in many costumes.
:::

## What you need to know

### Local delivery needs no router

A host compares the destination IP address with its own address and mask. If the destination falls inside the local network, the host resolves the destination MAC address directly with ARP on IPv4 or neighbor discovery on IPv6 and sends frames straight to the peer. Switches forward those frames inside the broadcast domain. No default gateway participates. Same subnet file servers, printers, and access points therefore work during router outages, a useful isolation fact during incidents.

If the destination falls outside the local network, the host sends packets to its default gateway. The first hop frame goes to the gateway MAC address. The gateway reads the destination IP address, consults its routing table, and forwards the packet toward the next hop. Each router repeats the decision and rebuilds the link layer header. The final router delivers the packet on the destination LAN to the destination MAC address or gateway of that LAN. Local versus remote is a per packet mask comparison, not a device property.

Default gateway configuration errors present exactly as scenario logic predicts. A wrong gateway address sends remote traffic to a host or empty space that cannot route. A missing gateway leaves local traffic working while everything remote fails. A gateway address inside a different subnet than the host mask violates basic design even when some operating systems accept it. The ticket proof is simple: ping the gateway, then ping a remote host by address, then test the named service.

### Routing tables and next hop decisions

A routing table lists destination networks, prefix lengths or masks, next hop addresses, outgoing interfaces, and preference values called metrics or administrative distance depending on vendor language. Connected routes describe directly attached subnets. Static routes are typed by administrators for known paths. Dynamic protocols learn routes from neighbours. The default route 0.0.0.0/0 matches every destination not matched by a longer prefix. Longest prefix match is the governing rule: the most specific route wins regardless of order in a printed table.

Routers forward between broadcast domains and between network layer address scopes. They decrement the IPv4 time to live field. At zero the packet is discarded and an ICMP time exceeded message may return, behaviour traceroute exploits. IPv6 uses a hop limit with parallel purpose. Routers also participate in NAT at boundaries and access control lists that filter routed traffic. A layer 3 device therefore changes both path and sometimes packet treatment, unlike a pure switch.

Asymmetry deserves respect. Return traffic needs a route back. One way firewall rules, NAT state, and asymmetric provider paths break conversation symmetry even when outbound pings appear to leave correctly. Tickets that record only outbound tests miss return path faults. Test both directions with named endpoints and record where replies stop. Traceroute from each side, gathered with engineer guidance, turns asymmetry from folklore into coordinates.

### Layer 2 versus layer 3 switches

A layer 2 switch forwards frames by MAC address inside one or more VLAN broadcast domains. It learns source MAC addresses per port, floods unknown unicast and broadcast frames within the VLAN, and filters known destinations. It holds no IP routing table for ordinary host subnets, although it may own one management address for administration. That management address is for reaching the switch, not for routing host traffic. Confusing management addressing with gateway service is a recurring junior error.

A layer 3 switch routes packets between VLANs in hardware at wire speed in modern designs. Routed interfaces carry IP subnets directly. Switched virtual interfaces give each VLAN a gateway address on the switch. Static routes connect the switch to core routers or firewalls. Access ports still switch frames inside a VLAN. One chassis therefore does both jobs on different interface types. Exam items ask which device routes between VLANs. The answer is the layer 3 switch or router serving those VLAN gateways.

Choice follows scale and policy. Small sites route on a router or firewall at the edge and switch everything locally at layer 2. Campus designs route between building VLANs on distribution layer 3 switches and keep edge switches at layer 2. Cloud designs place routing in virtual appliances and provider fabrics. The entry level rule remains portable: frames inside a broadcast domain need switching, packets between subnets need routing, and the gateway address names the device that performs the second job.

## How it works in practice

Prove local versus remote delivery from a Windows PC. Ping a same subnet printer, the gateway, and a remote office server by address.

```
Windows delivery tests
ipconfig
ping 192.168.20.50
ping 192.168.20.1
ping 10.30.5.25
tracert 10.30.5.25
```

A reply from the printer proves local delivery with no router. A reply from the gateway proves first hop routing readiness. A reply from 10.30.5.25 proves the full routed path and return route. tracert shows each routing hop by address, confirming where the packet crosses networks. If the printer answers and the gateway does not, cabling, VLAN, or gateway addressing owns the fault. If the gateway answers and the remote server does not, routing tables, firewalls, tunnels, or the far LAN own the next checks.

| Decision point | Host behaviour | Device involved | Failure meaning |
| --- | --- | --- | --- |
| Destination in local subnet | Resolve peer MAC directly | Switches only | Link, VLAN, or peer fault |
| Destination remote | Frame to gateway MAC | Gateway router or layer 3 switch | Gateway or routing fault |
| Gateway replies, remote silent | Packet leaves correctly | Path devices beyond first hop | Route, firewall, tunnel, far LAN |
| Local works during router outage | No gateway in path | None for that flow | Expected behaviour, use as evidence |

:::predict A laptop reaches printer 192.168.20.50 and gateway 192.168.20.1, but remote server 10.30.5.25 does not respond. Which network function is implicated next?
Local switching and the first hop have evidence of success, so investigate the routed path, policy, and return route with the network engineer.
:::

:::warning Common pitfalls
- Sending same subnet traffic to the gateway in explanations.
- Treating a switch management IP address as a host gateway.
- Forgetting return routes when outbound tests succeed.
- Reading routing tables top to bottom instead of longest prefix first.
- Blaming the moved desk cable when only remote addressing changed.
:::

:::exam-lens Exam focus
- Mask comparison decides local versus remote per packet.
- Default gateway receives frames for remote destinations.
- Longest prefix match chooses the route.
- Layer 2 switches forward frames inside VLANs.
- Layer 3 switches route between VLANs and subnets.
:::

## Summary

- Local success during router outage is diagnostic gold.
- Wrong or missing gateway breaks remote traffic only.
- Routing tables hold connected, static, and learned routes.
- Return paths must be tested explicitly.
- Traceroute coordinates routed faults hop by hop.
