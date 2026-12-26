---
id: ccst-l-4.5
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-4.5]
lang: en
title: "Basic switching concepts"
summary: "Explain MAC address tables, MAC filtering, and VLAN basics including broadcast scope and trunk versus access ports."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc894.txt
    title: "Transmission of IP Datagrams over Ethernet Networks (RFC 894)"
    checked: 2026-12-09
    expect: ["Standard for the Transmission of IP Datagrams over Ethernet Networks", "Ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc826.txt
    title: "Ethernet Address Resolution Protocol (RFC 826)"
    checked: 2026-12-09
    expect: ["Address Resolution Protocol", "Ethernet address"]
  - url: https://www.kernel.org/doc/html/latest/networking/index.html
    title: "Networking (Linux Kernel Documentation)"
    checked: 2026-12-09
    expect: ["Networking", "Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A laboratory switch begins the morning knowing no addresses. Within minutes, plugged in PCs, a printer, and a router gateway all appear in its forwarding table. By afternoon the tutor moves one PC to a different wall point and the same address appears on a new port while traffic keeps flowing. Switching is learned behaviour with a short memory. Understanding that memory explains normal traffic flow, duplicate address mysteries, port security reactions, and why VLANs exist. The exam expects MAC table logic without memorising vendor screen layouts field by field.
:::

## What you need to know

### How a switch learns and forwards

A switch builds a MAC address table mapping source MAC addresses to ingress ports and VLAN identifiers. Every frame arriving on a port teaches the switch that the source lives beyond that port in that VLAN. When a frame arrives for a known destination, the switch forwards it only out the learned port. Unknown unicast frames flood inside the VLAN until learning catches up. Broadcast frames flood to all ports in the VLAN by definition. Multicast handling varies from flooding to snooping designs that constrain delivery to interested ports.

Table entries age out after an inactivity interval, commonly a few minutes by default on many platforms. A quiet device may need reflooding until it speaks again. A moved device teaches its new port on the next outbound frame, which is why reconnecting a moved PC usually heals forwarding without administrator action. A device that never transmits cannot be learned, so silent test equipment may appear unreachable until it answers or sends. Polling discovery tools therefore ping first and read tables second.

Full duplex switched links removed collision domains from ordinary Ethernet. Each switch port is its own collision domain with a dedicated path. Bandwidth on a port is shared only with the device at the other end. Congestion then appears as output queue drops on busy ports rather than collisions across a shared cable. Hubs, by contrast, repeated bits to everyone and taught nothing. Exam contrasts between hub and switch behaviour remain profitable.

### MAC filtering and port security ideas

MAC filtering compares frame source addresses against allowed lists. Static entries can pin a MAC address to a port for a fixed lab or server connection. Port security limits the number of MAC addresses allowed per port and reacts to violations by dropping traffic, generating alerts, or shutting the port down errdown style depending on configuration. A desk switch cascaded from a secured port can violate a one address limit with several devices behind it. Ticket symptoms then show link lights with silent data paths.

Filtering by MAC address is a weak identity control because addresses can be spoofed by software on many operating systems. It suits lab discipline, simple device pinning, and damage limitation. It does not replace 802.1X authentication, certificates, or firewall policy for real access control. Static secure addresses survive reboots on ports configured to save them. Sticky learning records dynamically learned addresses into running configuration where supported. Engineer direction is required before changing security reactions on production ports.

Address table exhaustion attacks flood a switch with fabricated source addresses until the table fills and behaviour degrades toward flooding. Port security limits, storm control for broadcast rates, and monitoring of table size defend small networks. Entry level staff recognise the symptom pattern instead: traffic works on a quiet day and melts under unknown load. Escalation includes switch model, table counts when the engineer asks, recent cabling changes, and any new device introduced that morning.

### VLANs split one switch into logical broadcast domains

A virtual LAN partitions switch ports into separate broadcast domains inside one physical switch. Frames in one VLAN do not broadcast into another. Routers or layer 3 switches route between VLANs. Access ports belong to one untagged VLAN for end devices. Trunk ports carry tagged frames for many VLANs between switches and to routers, using 802.1Q tags by default on Cisco style designs. A native VLAN carries untagged frames on a trunk and must match at both ends or leaks and mismatches follow.

Typical assignment gives users one VLAN, voice phones a voice VLAN, printers a device VLAN, servers a server VLAN, and management a restricted VLAN. Benefits include smaller broadcast domains, clearer firewall placement, and physical flexibility when staff move between wall points wired to the right port groups. Costs include design discipline for address plans, trunk consistency, and gateway placement. A PC patched to a printer VLAN wall point receives the wrong DHCP scope and can appear cabled yet unusable.

Moving a device between ports in the same VLAN is transparent after relearn. Moving between VLANs changes gateway, DHCP scope, firewall path, and often application reachability. Documentation must therefore record VLAN per port alongside switch and jack labels. Show commands for VLAN membership and MAC tables, requested from the engineer, confirm assumptions made from symptoms. Entry level staff gather labels and states. Engineers change modes and trunks.

## How it works in practice

Read the live neighbour cache on a PC, then interpret what the nearby switch must have learned from the traffic it forwards.

```
Windows neighbour view
arp -a

Linux neighbour view
ip neighbor show

Switch table concept
MAC aa:bb:cc:11:22:33 learned on Gi1/0/8 VLAN 20
Frame to that MAC exits only Gi1/0/8 in VLAN 20
Unknown unicast floods inside VLAN 20
```

The PC cache proves which gateway MAC address it uses for remote frames. The switch table concept explains delivery after that cache resolves: source learning pins each sender to a port and VLAN, known destinations exit one port, and unknowns flood within the VLAN boundary. Move the PC and the next outbound frame relearns its port. Move it to a different VLAN port and addressing changes because the broadcast domain changed. Observation on the host plus table logic on the switch explains the whole symptom set.

| Mechanism | Scope | Effect on traffic | Support clue |
| --- | --- | --- | --- |
| Source learning | Port plus VLAN | Known unicast exits one port | Moved device relearns quickly |
| Flooding | VLAN broadcast domain | Unknown and broadcast reach all ports | Quiet devices may need a poll |
| Port security | Single access port | Limits MAC count, violation action | Link up with silent data path |
| Access port | One untagged VLAN | End device connection | Wrong VLAN gives wrong DHCP scope |
| Trunk port | Many tagged VLANs | Switch to switch or router link | Native VLAN must match both ends |

:::predict A moved PC now appears on a new switch port, but its address and gateway changed after the move. What should the technician verify?
Compare the new port's VLAN assignment with the documented port map, because a different broadcast domain can supply a different DHCP scope and gateway.
:::

:::warning Common pitfalls
- Expecting a switch to route between VLANs without a layer 3 device.
- Calling a management IP address a forwarding table entry for hosts.
- Unplugging devices and expecting learned entries to vanish instantly. Aging timers govern expiry.
- Treating MAC filtering as strong authentication against spoofing.
- Patching a PC into a printer VLAN port and blaming DHCP servers.
:::

:::exam-lens Exam focus
- Switches learn source MAC addresses per port and VLAN.
- Known unicast exits one port. Unknown unicast floods in the VLAN.
- Broadcast stays inside the VLAN broadcast domain.
- VLANs need routers or layer 3 switches between them.
- Access ports carry one VLAN. Trunks carry many tagged VLANs.
:::

## Summary

- Learning explains self healing after moves.
- Aging explains reflooding for quiet devices.
- Port security explains link up but data silent patterns.
- VLAN maps belong beside port maps in documentation.
- Engineer show commands confirm table and VLAN state.
