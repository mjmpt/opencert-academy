---
id: acnt-l-4.2
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-4.2]
lang: en
title: "Layer 2 devices and how they forward"
summary: "Layer 2 devices forward frames by MAC inside a VLAN. Switches learn source locations automatically. Known destinations are forwarded or filtered; unknown ones flood. Trunks carry tagged VLANs; access ports carry one untagged VLAN. LLDP and spanning tree supply topology and loop evidence."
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
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, LLDP (IEEE)"
    checked: 2026-12-09
    expect: ["Station and Media Access Control Connectivity Discovery"]
  - url: https://arubanetworking.hpe.com/techdocs/AOS-CX/10.16/HTML/fundamentals_8100-83xx-93xx-100xx/Content/Chp_Dev_disc/LLDP_cmds/sho-lld-nei-inf-10.htm
    title: "show lldp neighbor-info (HPE AOS-CX Fundamentals Guide)"
    checked: 2026-12-12
    expect: ["show lldp neighbor-info"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A trainee asks why a switch needs no configuration to forward traffic for a brand new PC, yet a second PC moved to another port still works minutes later. The answer is the learning process running silently on every switch port. Understanding layer 2 device duties, learning, flooding, filtering and trunking, explains behaviour that otherwise looks like magic during faults and exam questions alike.

## What you need to know

### What layer 2 devices do

Layer 2 devices move frames within a single broadcast domain using MAC addresses. The classic device is the Ethernet switch, descended from the bridge. It connects multiple ports, learns station locations, forwards frames to the right port, floods when the destination is unknown or broadcast, and filters frames whose destination already lives on the ingress port. Access points bridge wireless client frames onto the wired LAN at layer 2, presenting the same Ethernet behaviour to switches upstream. Media converters and repeaters operate lower, at layer 1, translating signal form without reading frames. Network interface cards are endpoints, not forwarding devices, although they filter incoming frames by MAC. Exam stems classify by behaviour. Reading MAC addresses and making port decisions means layer 2. Repeating bits means layer 1. Routing by IP means the device also works at layer 3, whatever its marketing name. A multilayer switch earns both labels because it performs both behaviours, often on different VLAN interfaces.

### Learning, flooding and filtering

Switch learning is automatic. When a frame arrives, the switch records the source MAC address against the ingress port and VLAN in its MAC address table, with an ageing timer. For the destination, three outcomes follow. If the destination MAC is known and lives on another port, the switch forwards only there. If the destination is known on the same port, it filters the frame and sends it nowhere, because the receiver already shares that segment. If the destination is unknown, or the frame is broadcast or multicast addressed, the switch floods it out all ports in the VLAN except the ingress port, and the reply teaches the missing location. This trio explains everyday evidence. First traffic to a quiet host floods a little. Established conversations go port to port. A moved PC relearns within seconds on the new port. Exam stems test the trio directly, usually by asking what a switch does with the first frame to an unknown MAC or with a frame addressed back out its arrival port.

### Trunks, access ports and tags

Layer 2 links come in two working styles. An access port belongs to one VLAN and carries untagged frames for that VLAN, which is what an endpoint PC expects. A trunk port carries tagged frames for many VLANs, using the 802.1Q tag to say which VLAN each frame belongs to, and an allowed VLAN list controls which tags pass. The native or untagged frame handling on a trunk is a classic mismatch fault: if both ends disagree about the native VLAN, untagged traffic lands in an unexpected domain. Access points commonly use a trunk style uplink when they offer multiple SSIDs mapped to different VLANs, with one untagged native VLAN for management. Switch to switch links that carry several VLANs are trunks by design. Exam stems cue the style with port roles. A PC port is access. A link between two switches carrying three VLANs is a trunk. A question asking how frames for VLAN 30 stay separate from VLAN 20 on one cable expects the 802.1Q tag answer.

### Layer 2 neighbours and management visibility

Layer 2 devices talk to each other with discovery and loop prevention protocols. LLDP advertisements let each switch learn the neighbour device, port and capabilities on every link, building a physical map from the device side. Spanning tree protocols detect redundant links and block selected ports so frames cannot loop forever. Port security features can limit learned MAC addresses per port for endpoint control. Operations teams read MAC tables, VLAN tables, spanning tree states and LLDP neighbour tables as the layer 2 evidence set. When a stem presents a topology question, LLDP is usually the intended evidence source because it reports directly connected truth. When a stem presents a loop or redundant link question, spanning tree state is the evidence. When a stem presents a moved or silent host question, the MAC table ageing and learning behaviour is the evidence. Naming the right evidence table is a layer 2 skill the exam tests repeatedly.

## How it works in practice

The switch behaviour is demonstrated with three frames. No configuration changes occur, because learning is automatic once ports carry traffic.

```text
Learning walk on one switch (VLAN 20)
 Frame 1: PC-A -> unknown server MAC
   learn: PC-A MAC on port 3
   flood: out all VLAN 20 ports except port 3
 Frame 2: server reply -> PC-A MAC
   learn: server MAC on port 7
   forward: only to port 3
 Frame 3: PC-A -> PC-A neighbour on port 3 segment
   filter: destination already on ingress port
Evidence commands:
 show mac-address-table
 show vlan
 show lldp neighbor-info
 show spanning-tree
```

Three frames demonstrate the whole layer 2 repertoire: learn the source, forward to the known port, filter the loop back, and flood only when knowledge is missing. The trainee question resolves itself. Nothing was configured for the new PC because the first frame it sent taught the switch exactly where it lived. In exam stems, narrate those three outcomes and the forwarding answer follows. Edge behaviour completes the picture. A port facing an endpoint learns a small number of MAC addresses close by, while an uplink trunk learns hundreds across the network. That difference explains why port security limits suit access ports and why MAC table capacity matters most on aggregation devices.

### Comparison

| Situation | Switch action | Why |
| --- | --- | --- |
| Destination MAC known on another port | Forward to that port only | Learned entry exists |
| Destination MAC known on ingress port | Filter, send nowhere | Receiver shares the segment |
| Destination MAC unknown | Flood in the VLAN | Must discover the receiver |
| Broadcast or multicast frame | Flood in the VLAN or to members | Group delivery by design |
| New source MAC arrives | Learn port and VLAN, start ageing | Builds the forwarding table |

Learn, forward, filter, flood. Four verbs cover almost every layer 2 forwarding stem.

## Common pitfalls

- Expecting manual configuration before a switch can forward for a new host.
- Forgetting that unknown unicast floods, which can look like broadcast behaviour.
- Calling a trunk port an access port because a PC cable fits the same socket.
- Ignoring native VLAN mismatches on trunk links as a fault source.
- Reading IP routing tables to answer a pure MAC forwarding question.

## Exam focus

- Describe learning, flooding, filtering and forwarding decisions.
- Distinguish access ports from tagged trunk ports.
- Name the layer 2 evidence tables used in troubleshooting.
- Place bridges, switches and AP bridging at layer 2.

## Summary

- Layer 2 devices forward frames by MAC inside a VLAN.
- Switches learn source locations automatically.
- Known destinations are forwarded or filtered; unknown ones flood.
- Trunks carry tagged VLANs; access ports carry one untagged VLAN.
- LLDP and spanning tree supply topology and loop evidence.
