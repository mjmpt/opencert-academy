---
id: acnt-l-1.1
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-1.1]
lang: en
title: "Networking, LAN and WAN basics"
summary: "A network joins hosts with protocols so they can share services and connections. A LAN is a short, owned, switched local network. A WAN joins distant LANs over carrier links using routing. Switches forward by MAC address inside a LAN; routers forward by IP address between networks. Boundary ownership decides who fixes a fault: the organisation or the carrier."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-09
    expect: ["Ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A small distributor opens a second warehouse across town. Office staff there need the same inventory application that runs at headquarters, printers must work in both buildings, and the manager asks a simple question during the kickoff: is this one network or two, and what equipment connects them? The technician must explain LAN and WAN in plain terms and name every component the design will need, before anyone orders cables or a circuit.
:::

## What you need to know

### What networking means

A network is a set of hosts and devices that exchange data using agreed rules called protocols. Hosts include laptops, phones, printers, cameras and servers. The rules define addressing, framing, error handling and timing, so equipment from different vendors can interoperate. Networking exists for three everyday reasons. People share services, such as files, printers and applications. People share one internet connection instead of paying for many. And devices reach each other without walking a disk or cable from desk to desk. A useful way to picture any network is to ask three questions. Which devices send and receive traffic? Which paths carry that traffic between them? And which services, such as name resolution or address assignment, make the exchange usable? Every exam objective in this course returns to those three questions at a different layer. Keep the scale words separate in your mind: a host is an endpoint, a link is one connection, a LAN is a local network, and a WAN joins distant LANs. Confusing a device with the network it sits on is the most common beginner error.

### LAN: one local area

A Local Area Network (LAN) covers a small geographic area, typically one building or one floor of a campus. Links are short, fast and owned by the organisation. Ethernet over twisted pair copper and fiber is the standard LAN medium, and switching is the standard LAN technique. Because the owner controls the cabling, a LAN can offer high speed, low delay and predictable behaviour. Typical LAN components are access switches for endpoints, uplinks between closets, and often a router or multilayer switch that connects VLANs and the internet edge. A LAN is usually one broadcast domain per VLAN, which keeps broadcast traffic local. When a ticket says users in the same office cannot reach a server, the fault is almost always inside the LAN: a cable, a switch port, a VLAN assignment or an address setting. The LAN is also the part you can physically walk and test with a laptop and a cable. That physical reachability is why LAN troubleshooting starts locally, at layer 1 and layer 2, before anyone blames a distant provider.

### WAN: joining distant sites

A Wide Area Network (WAN) joins LANs across a city, a country or the world. The organisation usually does not own the long distance links. It rents them from a carrier as internet access, a private leased circuit, MPLS, SDWAN over broadband, or a VPN tunnel over the public internet. WAN links are slower and cost more per bit than LAN links, and they add delay. Routing is the core WAN function: routers forward packets between networks using IP addresses and routing tables, and they choose one path when several exist. Because distance and cost matter, WAN design cares about bandwidth per site, failover, and which applications justify priority. A warehouse inventory app works fine over a modem speed circuit that would ruin video calls, so traffic type drives the circuit choice. The exam likes the contrast: LAN equals owned, short, switched, broadcast based. WAN equals rented, long, routed, unicast between networks. If a question mentions different buildings, cities or a provider circuit, it is asking about WAN concepts even when the words LAN and WAN never appear in the stem.

### Components you will meet everywhere

Five component roles recur in almost every question. A network interface card or port is where a host attaches to the medium. A switch forwards frames inside a LAN using MAC addresses and serves many endpoints. A router forwards packets between IP networks using IP addresses and a routing table. A wireless access point attaches wireless clients to a wired LAN, usually through a switch port with Power over Ethernet. A firewall sits on a path and permits or denies traffic by policy, often combined with routing at the edge. Around those boxes sit the services and cabling that make them useful: structured cabling and patch panels, DHCP for addresses, DNS for names, and gateways that give local hosts a route out. Servers provide applications but follow the same forwarding rules as any host. Name the role, not the brand, when you answer. If a device forwards by MAC address within one broadcast domain, think switch. If it forwards by IP address between subnets, think router. That single distinction resolves a large share of fundamentals questions.

## How it works in practice

A technician draws the warehouse link on one page. The drawing below shows the decision path used in the ticket: identify the scope, name the forwarding device at each boundary, and note who owns each link.

```text
Warehouse ticket notes
  HQ LAN (owned cabling): 60 hosts -> access switch -> core switch
  Warehouse LAN (owned cabling): 25 hosts -> access switch -> core switch
  Between sites (carrier circuit): HQ router <-> warehouse router
  Rule used at each boundary:
    same broadcast domain? forward by MAC (switch)
    different IP network? forward by IP (router)
  Owner check:
    inside each building  -> we maintain it
    carrier circuit       -> provider maintains it
Hosts needing the inventory app: unicast IP traffic HQ server to warehouse PCs
Printers: local to each LAN, reached through each site switch
```

The drawing settles the kickoff question. There are two LANs and one WAN link between them. Each LAN keeps its own switches and broadcast domain. The routers at the edge are the only devices that need IP routes across the circuit. When the carrier later asks who owns a fault, the notes already give the answer: cabling faults inside each building are ours, and circuit faults between the routers are the provider's. Writing the boundary rule on the ticket stops the common mistake of treating the whole setup as one flat network.

### Comparison

| Question | LAN answer | WAN answer |
| --- | --- | --- |
| Who owns the links? | The organisation owns short local cabling | A carrier provides long distance circuits |
| Typical speed and cost | Fast and cheap per bit | Slower and costly per bit |
| Main forwarding device | Switch, by MAC address | Router, by IP address |
| Broadcast scope | One broadcast domain per VLAN | Broadcasts do not cross routers |
| Example | Office floor with 80 PCs and printers | Two branch offices joined by a circuit |

Use the table as a sorting test. Any stem detail that points to ownership, distance or a provider circuit moves the answer toward WAN ideas, even if the question never uses the term.

:::warning Common pitfalls
- Calling a whole multi site setup one LAN because the same application runs everywhere.
- Describing a router as a big switch because both sit in a rack and have ports.
- Forgetting that broadcast traffic stops at a router, so a name server question can fail across sites.
- Assuming the carrier maintains the office cabling at each end of a WAN circuit.
- Naming products instead of roles when a question only asks which device forwards by MAC or by IP.
:::

:::exam-lens Exam focus
- Distinguish LAN scope, ownership and forwarding from WAN scope, ownership and routing.
- Name the role of hosts, switches, routers, access points and firewalls in a small diagram.
- Decide whether traffic stays local or crosses a router boundary.
- Match a ticket symptom to the side of a boundary that owns the fault.
:::

### Case review: separating a LAN fault from a WAN fault

The warehouse opening ticket records four useful observations: local printers answer inside each building, headquarters users reach the inventory server, the warehouse cannot reach that server, and the carrier handoff reports an alarm. A missing application route is one possible explanation, but it does not explain the carrier alarm. A failed access switch is another possibility, but local printer traffic demonstrates that at least the warehouse switching domain is operating. The technician should preserve these observations separately instead of collapsing them into “the network is down.”

The next evidence should identify the boundary. Confirm the warehouse client address, mask, default gateway, and whether a second warehouse client has the same result. Check the switch port link and VLAN assignment, then check whether the gateway can reach the headquarters next hop. The carrier circuit status and interface counters belong in the same timeline. If local hosts communicate and the gateway has a healthy LAN interface, the remaining fault is more likely at routing or the WAN handoff. If the gateway itself is unreachable from multiple clients, the local LAN or gateway becomes the stronger explanation. A single successful ping is not proof that the application path works, because ICMP and the application may follow different policies.

Ownership follows the boundary evidence. The internal team owns endpoint configuration, switch ports, VLANs, gateway configuration, and the service route it administers. The carrier owns the contracted circuit up to its demarcation point. The ticket should state the last known good point, timestamp, interface state, and tests from each side. That detail lets the carrier act without asking the site team to repeat basic checks. It also prevents an unnecessary circuit dispatch when the actual cause is an incorrect default gateway on one workstation.

For a small design, the LAN is the local switched network in a building or site. A WAN connects separated LANs through routed infrastructure and a service arrangement. The labels describe scope and administration, not a particular cable color or speed. A site may use Ethernet inside the building and fiber for the carrier handoff, yet it remains a LAN connected to a WAN. When a question asks who provides the long-distance connection, look for the carrier or service provider. When it asks how a workstation reaches another subnet, look for the router or layer 3 gateway.

:::predict The warehouse LAN can print locally, but its gateway cannot reach the carrier next hop and the carrier reports a circuit alarm. Which team should receive the first escalation, and what two facts belong in the ticket?
The carrier should receive the first escalation because the local LAN evidence is healthy and the alarm is at the contracted handoff. Include the timestamped carrier alarm and the last successful local test, including the gateway interface or next-hop result.
:::

## Summary

- A network joins hosts with protocols so they can share services and connections.
- A LAN is a short, owned, switched local network.
- A WAN joins distant LANs over carrier links using routing.
- Switches forward by MAC address inside a LAN; routers forward by IP address between networks.
- Boundary ownership decides who fixes a fault: the organisation or the carrier.
