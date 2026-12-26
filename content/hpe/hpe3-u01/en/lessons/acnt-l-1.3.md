---
id: acnt-l-1.3
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-1.3]
lang: en
title: "Unicast, multicast and broadcast traffic"
summary: "Unicast serves one receiver and crosses routers by routing. Broadcast serves every local host and stops at routers. Multicast serves joined group members and needs membership handling. Receiver set plus scope identify the type in any stem. IPv6 replaced broadcast with multicast."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-09
    expect: ["Ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc4861.txt
    title: "RFC 4861, Neighbor Discovery for IP Version 6 (IETF)"
    checked: 2026-12-09
    expect: ["Neighbor Discovery"]
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, LLDP (IEEE)"
    checked: 2026-12-09
    expect: ["Station and Media Access Control Connectivity Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
During a morning outage, three tickets arrive together. A user cannot reach one printer, a training video stalls for forty staff at once, and the help desk hears that every PC on a floor suddenly shows a settings prompt. The technician suspects three different delivery problems, not one network fault. Sorting the tickets requires knowing whether each flow is unicast, multicast or broadcast, and how far each type is allowed to travel.
:::

## What you need to know

### Unicast: one sender, one receiver

Unicast is one to one delivery. A web request, a file transfer to one server, and a phone call between two endpoints are all unicast. The sender addresses a single destination, and every forwarding decision aims at that one host. Unicast dominates internet and office traffic because most conversations involve one client and one server. switches learn which port holds a unicast destination MAC address and forward only there, so unicast traffic stays off unrelated ports. Routers forward unicast packets hop by hop toward the destination network. Reliability features such as acknowledgements in TCP assume a unicast conversation with two ends. When an exam stem says one computer requests a webpage from one server, the delivery type is unicast even if the words one to one never appear. Troubleshooting unicast means checking the specific path and the specific receiver: address, route, port and service. A unicast fault usually affects one conversation, not a whole floor.

### Broadcast: one sender, everyone local

Broadcast is one to all delivery inside a local scope. The sender addresses every host, and every host in the broadcast domain receives and inspects the frame or packet. Classic uses are address discovery, such as ARP asking who owns an IP address, and older name services. Broadcast is simple and robust for discovery, but expensive at scale: every NIC wakes up, every host spends cycles, and a noisy broadcast source can burden a whole VLAN. That cost is why broadcast domains are kept small and why routers never forward broadcasts. IPv6 removed broadcast entirely and replaced its jobs with multicast, which the exam may test. The floor wide settings prompt in the scenario smells like broadcast: one message reached everyone on that VLAN at once. If a stem says all hosts on the subnet received the traffic, or asks which device stops broadcasts, the answer is broadcast traffic and the router boundary.

### Multicast: one sender, a subscribed group

Multicast is one to many delivery for members of a group. One sender streams to a multicast group address, and only hosts that joined the group receive the stream, along with network devices that forward it toward subscribers. Video distribution, market data feeds and some discovery protocols use multicast because sending forty separate unicast copies wastes bandwidth. The network must learn group membership, usually with IGMP for IPv4 and MLD for IPv6, and switches can constrain forwarding with IGMP snooping so streams do not flood every port. Multicast is scoped by group address and TTL, and routers forward it only when multicast routing is configured. The stalling training video is the classic multicast stem: many viewers, one stream, wasteful if repeated unicast. Exam traps pair multicast with broadcast wording. The difference is membership: broadcast reaches everyone whether they asked or not, multicast reaches only subscribers. Choose multicast when the stem stresses many receivers who want the same stream.

### Telling the three types apart fast

Ask who receives the traffic and whether the receivers asked for it. One receiver who requested it is unicast. Everyone in the local domain, asked or not, is broadcast. A defined group of receivers who joined is multicast. Then ask how far it travels. Unicast crosses routers by IP routing. Broadcast never crosses a router. Multicast crosses routers only with multicast routing enabled. Address ranges reinforce the pattern at layer 3: IPv4 broadcast uses the subnet broadcast address, multicast groups use 224.0.0.0 to 239.255.255.255, and IPv6 uses no broadcast address at all. Switch behaviour also differs: unicast is forwarded to one learned port, broadcast is flooded inside the VLAN, and multicast is forwarded to member ports when snooping is active. A stem mentioning ARP points to broadcast. A stem mentioning one server streaming a video to many staff points to multicast. A stem mentioning a single client and server conversation points to unicast. Speed comes from naming the receiver set first and the scope second.

## How it works in practice

The help desk sorts the three tickets by receiver set before touching any equipment. The notes below show the two question test used on each ticket.

```text
Ticket sort by receiver set
 1. Printer unreachable from one PC:
    receiver set = one printer -> unicast
    check that PC, its port, the printer address
 2. Training video stalls for 40 staff:
    receiver set = subscriber group -> multicast
    check group membership, snooping, stream source
 3. Every PC on floor shows a settings prompt:
    receiver set = whole VLAN -> broadcast
    find the sender; check for a loop or rogue device
Scope rule applied to all three:
    broadcast stops at the router
    multicast crosses only with routing configured
    unicast crosses by normal IP routing
```

The sort sends each ticket to a different owner and tool. The printer ticket becomes a single path check. The video ticket becomes a membership and snooping check on the switches. The settings prompt becomes a hunt for one broadcast sender on that VLAN. None of the tickets needed a cable replacement, which is the practical payoff: naming the delivery type first prevents shotgun hardware swaps.

### Comparison

| Feature | Unicast | Broadcast | Multicast |
| --- | --- | --- | --- |
| Receivers | Exactly one host | Every host in the domain | Joined group members |
| Typical use | Web, files, calls | ARP and discovery | Streaming to many viewers |
| Crosses a router? | Yes, by routing | No, never forwarded | Only if multicast routing runs |
| Switch behaviour | Forward to one learned port | Flood inside the VLAN | Forward to member ports |
| IPv6 note | Normal unicast exists | No broadcast exists | Replaces broadcast jobs |

Receiver set decides the row. Scope across a router confirms it. Most stems give away both facts in the first two sentences.

:::warning Common pitfalls
- Calling a stream to forty viewers broadcast when they joined a multicast group.
- Assuming broadcasts cross a router like unicast packets do.
- Blaming a switch for a unicast fault that sits on one host or one port.
- Forgetting that IPv6 has no broadcast address and uses multicast instead.
- Flooding a VLAN with multicast because IGMP snooping was never enabled.
:::

:::exam-lens Exam focus
- Identify delivery type from the receiver set in the stem.
- State which types cross routers and under what conditions.
- Link ARP to broadcast and streaming to multicast.
- Explain why large broadcast domains waste host and switch resources.
:::

### Case review: identify the receiver set before the address type

A help desk reports that every workstation in one classroom displays a duplicate address warning after a device is connected. The switch log shows one broadcast ARP request from the affected VLAN, and a capture shows a response associated with the disputed address. The first tempting explanation is that the switch is forwarding the request beyond the classroom. That is not established by the capture: an Ethernet broadcast is normally delivered throughout its local broadcast domain, and a router does not forward it as an ordinary broadcast to other networks. A second possibility is a stale client cache. That may explain an old display, but it does not explain a newly observed response on the wire.

The technician should record the source and destination MAC addresses, sender protocol address, VLAN, and timestamp for the request and response. Then check the switch MAC table to locate the responding interface and ask the device owner whether the address is statically configured or leased. Do not clear every cache first, since that removes useful evidence and may create a burst of new address requests. If the responding MAC belongs to a known printer with a manually assigned address inside the active DHCP pool, the conflict is a configuration overlap. If it maps to a workstation whose lease differs from its configured address, the endpoint configuration is the stronger lead. The same address symptom can therefore have distinct causes, and the receiver scope plus ownership evidence resolves them.

Traffic class describes who is intended to receive a packet. Unicast has one destination. Broadcast targets all eligible members of a local broadcast domain. Multicast targets receivers that joined a group, with membership and forwarding behavior determining which links carry it. A switch may flood an unknown unicast frame while learning a destination, but that forwarding behavior does not change the packet’s intended unicast destination. Do not label every frame seen on several ports as broadcast. On IPv6, Neighbor Discovery uses multicast groups and solicited-node behavior instead of IPv4-style broadcast. A support engineer should therefore check the protocol and address family before applying an IPv4 broadcast assumption.

When documenting a suspected storm, distinguish rate from type. A high count of broadcast frames can indicate a loop or excessive discovery traffic, but the count alone does not prove which. Compare the rate across ports and VLANs, identify the originating systems, and correlate with topology changes. LLDP provides neighboring-device information that can help administrators understand physical adjacency, but it is link-local discovery and does not replace a routed path inventory. Preserve the capture interval and interface counters so another technician can reproduce the conclusion.

:::predict A capture shows an IPv4 ARP request delivered across one VLAN and no routed interface forwards it. What traffic class is this, and what evidence identifies the likely source of a duplicate-address reply?
It is a local broadcast. Map the reply’s source MAC address to the switch MAC table and then verify the owning device’s address configuration or lease.
:::

## Summary

- Unicast serves one receiver and crosses routers by routing.
- Broadcast serves every local host and stops at routers.
- Multicast serves joined group members and needs membership handling.
- Receiver set plus scope identify the type in any stem.
- IPv6 replaced broadcast with multicast.
