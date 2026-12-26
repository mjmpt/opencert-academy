---
id: acnt-l-4.1
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-4.1]
lang: en
title: "Collision domains and broadcast domains"
summary: "Hubs create one shared collision domain. Switch ports split collision domains. VLANs and router interfaces split broadcast domains. Trunks extend a VLAN domain across switches. Domain type in the stem selects the fixing device."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-09
    expect: ["Ethernet"]
  - url: https://standards.ieee.org/ieee/802.1Q/6047/
    title: "IEEE 802.1Q, Virtual Bridged Local Area Networks (IEEE)"
    checked: 2026-12-09
    expect: ["Virtual Bridged Local Area Networks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An office complains that file transfers crawl whenever many staff work at once, and the old hub based segments show constant collisions on the monitoring graph. After the refresh to switches, collisions vanish, yet the team still splits departments into VLANs. The technician must explain both improvements separately: switches removed collisions, and VLAN boundaries limited broadcast scope. Two different domain problems, two different fixes.
:::

## What you need to know

### Collision domains explained

A collision domain is the set of devices whose signals can collide on a shared medium. On a hub or coaxial Ethernet segment, every connected device shares one domain. When two senders transmit together, frames collide, the Ethernet backoff algorithm retries after a random delay, and throughput falls under load. CSMA/CD governed half duplex Ethernet this way. Modern switched full duplex links give each port a private or non colliding path: a switch port with one device in full duplex mode has effectively no collisions. That is why the crawl vanished after switching. The exam test is counting. A hub with ten devices is one collision domain. A switch with ten ports has ten collision domains, one per port, and with full duplex the practical collision count is zero. Repeaters extend a collision domain; they never divide it. When a stem mentions simultaneous transmissions corrupting each other, slowdowns under load and a shared medium, it is describing one large collision domain waiting for a switch.

### Broadcast domains explained

A broadcast domain is the set of devices that receive each other broadcast frames. Switches flood broadcast frames out every port in the same VLAN, so one VLAN on one or many switches forms one broadcast domain. Routers stop broadcasts: a broadcast addressed to a local subnet never crosses a router interface. VLANs let one switch carry several broadcast domains, partitioning traffic and security zones without extra hardware. Large broadcast domains waste bandwidth and host cycles, because every broadcast interrupts every NIC in the domain, and ARP chatter grows with host count. Small domains contain faults and storms to fewer hosts. Exam counting mirrors collision counting with a twist. One switch, one VLAN, twenty ports: one broadcast domain. Same switch, three VLANs: three broadcast domains. Two switches joined by a trunk carrying the same VLAN: still one broadcast domain for that VLAN, because the trunk extends it. The VLAN membership, not the box count, defines the domain.

### Devices that split or extend domains

Hubs and repeaters extend collision domains and do not affect broadcast domains. Switches split collision domains per port and leave broadcast domains intact within a VLAN. Routers split both: each interface has its own collision behaviour on its links and its own broadcast domain. Multilayer switches split broadcast domains when they route between VLANs. Wireless access points extend the wired broadcast domain into the air for associated clients, so a client and a wired PC in the same VLAN hear each other broadcasts. Exam stems often ask how many domains a small diagram contains, counting hubs, switch ports and router interfaces. Work the diagram device by device. Mark each router interface as a broadcast boundary. Mark VLAN boundaries inside switches. Mark each switch port as a collision boundary. Repeaters and hub segments merge everything attached into one of each. The methodical count beats intuition every time, especially when a trunk ties two switches into shared VLANs.

### Why domain sizing is a design skill

Designers split domains for performance, security and fault containment. Smaller broadcast domains limit ARP and broadcast noise, keep department traffic private at layer 2, and contain a broadcast storm or looping fault to fewer victims. Smaller collision domains are mostly history on modern full duplex switched networks, but the concept still explains half duplex links, old segments and WiFi contention, where clients genuinely share one radio channel and collisions of a wireless kind still occur. Too much splitting has costs: more gateways to manage, more routing, and more address planning. The exam expects the balanced statement. Switches solved collisions. Routers and VLANs bound broadcasts. A stem about efficiency under load points to collision domains and switching. A stem about every PC receiving ARP traffic or a storm affecting a whole floor points to broadcast domain size. Naming the affected domain type is half the answer; naming the device that splits it is the other half.

## How it works in practice

The office refresh is counted before and after. The counts below are the numbers the technician reports to management.

```text
Before refresh (hub based)
 24 PCs on one hub segment
 collision domains: 1
 broadcast domains: 1
 symptom: slowdowns when many staff active

After refresh (switch plus VLANs)
 24 access ports on switches, full duplex
 collision domains: 24 (one per port), none active
 VLANs: Staff, Printers, Guest
 broadcast domains: 3
 trunk between switches: carries all 3 VLANs,
 same domain per VLAN across both switches
```

The report separates the two wins. Collisions disappeared because each port became its own full duplex domain. Broadcast noise fell because three VLANs replaced one large domain, and the guest VLAN no longer hears staff ARP traffic. Management sometimes asks why VLANs were needed if switches already fixed speed. The domain counts answer that question without any product discussion. A useful paper exercise is counting domains on a fresh diagram before reading any options. Draw each hub segment as one merged shape, each switch port as its own collision cell, and each VLAN as one broadcast boundary, then label router interfaces as hard stops. The labelled picture answers counting questions mechanically.

### Comparison

| Device action | Collision domain | Broadcast domain |
| --- | --- | --- |
| Hub or repeater | Extends one shared domain | No effect, passes broadcasts |
| Switch port | One domain per port | Shared within the VLAN |
| VLAN boundary on switches | No direct effect | New domain per VLAN |
| Router interface | Own link behaviour per side | Broadcasts stop here |
| Trunk between switches | Separate links per side | Extends same VLAN domain |
| Access point | Clients share the radio channel | Joins the wired VLAN domain |

Count collision domains per segment and broadcast domains per VLAN. Trunks extend VLANs; routers end them.

### Counting domains in a training room
A training room has one unmanaged switch, eight instructor stations, and two uplinks to campus. A diagram labels each switch port as a separate broadcast domain. A trainee argues the label is correct because each port has its own collision domain. The observation about collision domains is valid for switched full-duplex links, but does not establish ten broadcast domains. With all access ports in one VLAN, a broadcast from one station is forwarded to the other member ports. A router interface or VLAN boundary is needed to separate that broadcast scope. The diagram confused two different boundaries.

A collision domain concerns where simultaneous Ethernet transmissions can contend for the medium. A hub repeats signals and places attached devices in one shared collision domain. A switch creates separate collision domains per port. On modern full-duplex point-to-point links, collisions are not expected, but the term still helps compare a shared hub segment with switched links. A broadcast domain concerns where layer 2 broadcasts are delivered. A VLAN defines a logical broadcast domain across assigned switch ports, and a router interface separates that VLAN from another IP network. A trunk carries multiple VLANs between devices; it extends those VLANs rather than collapsing them into one.

The technician checks VLAN membership and confirms the stations are in VLAN 10. The two uplinks are trunks carrying VLAN 10 to the campus switch. There is one local broadcast domain for the room's VLAN 10, not one per port and not necessarily one for the entire campus if upstream VLAN boundaries differ. The exact count follows VLAN membership and routing topology, not the number of sockets. If the instructor asks for isolation, placing a station on another switch port alone is insufficient. Assigning it to a separate VLAN and providing the intended layer 3 boundary changes broadcast scope. Evidence should include endpoint VLANs, allowed VLANs on trunks, and the router or multilayer-switch interfaces that connect VLANs.

:::warning Common pitfalls
- Saying a switch removes broadcast domains when it only splits collisions.
- Counting two switches joined by a trunk as two broadcast domains for the same VLAN.
- Forgetting that a hub merges collision domains instead of splitting them.
- Blaming collisions on a modern full duplex switched network without evidence.
- Making broadcast domains huge and then blaming hosts for slow ARP responses.
:::

:::predict A switched training room has eight full-duplex endpoint ports in VLAN 10 and two trunk uplinks that carry VLAN 10; the diagram labels every port as a separate broadcast domain. How many local broadcast domains does the room create for VLAN 10?
The room has one local broadcast domain for VLAN 10. Each switched port is a separate collision domain, but ports in the same VLAN share broadcast scope. The trunks extend VLAN 10 to upstream switches, so the campus topology may extend that same logical domain beyond the room.
:::

:::exam-lens Exam focus
- Count collision domains in hub and switched diagrams.
- Count broadcast domains by VLAN and router interfaces.
- Explain which device splits which domain type.
- Link load slowdowns to collisions and floor wide noise to broadcasts.
:::

## Summary

- Hubs create one shared collision domain.
- Switch ports split collision domains.
- VLANs and router interfaces split broadcast domains.
- Trunks extend a VLAN domain across switches.
- Domain type in the stem selects the fixing device.
