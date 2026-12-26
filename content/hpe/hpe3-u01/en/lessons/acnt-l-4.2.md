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
:::brief Scenario
A trainee asks why a switch needs no configuration to forward traffic for a brand new PC, yet a second PC moved to another port still works minutes later. The answer is the learning process running silently on every switch port. Understanding layer 2 device duties, learning, flooding, filtering and trunking, explains behaviour that otherwise looks like magic during faults and exam questions alike.
:::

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

### Change window: trace a VLAN without broadening it
An office adds a printer to an existing staff VLAN. The printer link comes up, and the switch learns its source MAC on port 17, but staff cannot print. The change record says the access port should be in VLAN 40. The first explanation is a bad NIC because link is up but service is unavailable. The second is a trunk failure because the print server sits in another closet. Table evidence resolves the first layer: the MAC appears in VLAN 1 on port 17, not VLAN 40. The cable and NIC are transmitting, while the port assignment is wrong. The trunk question remains relevant after correcting and validating the access side.

A VLAN is a logical layer 2 segment. An access port typically carries one untagged endpoint VLAN. A trunk carries tagged traffic for multiple VLANs between devices, subject to the allowed list and native VLAN behavior. Creating VLAN 40 globally does not automatically assign port 17 to it. Putting port 17 in VLAN 40 does not prove that the uplink carries VLAN 40. Each link has a distinct role. The MAC table should be read with VLAN and port together, because a correct address in the wrong VLAN is still evidence of incorrect segmentation.

The administrator changes only port 17 to the approved access VLAN, then checks operational mode, VLAN membership, and the learned MAC entry. The endpoint renews its address and reaches its gateway. The print server remains unreachable, so the second fault is examined separately: VLAN 40 is missing from the uplink allowed list. The network owner approves adding only VLAN 40 during the window. After the change, a test print succeeds and unrelated VLANs remain untouched. A broad trunk change could have expanded broadcast reach before confirming the endpoint-side issue. Verify endpoint port, trunk path, gateway, and application service in order, and tie each change to evidence.

```oca-lab
{
  "id": "hpe3-u01-4-2-branch-vlan-path",
  "type": "branch",
  "title": "Trace the printer VLAN path",
  "start": "access-evidence",
  "nodes": {
    "access-evidence": {
      "prompt": "The new printer on port 17 has link and a learned MAC in VLAN 1. The approved change specifies VLAN 40, and the uplink allowed list does not include VLAN 40. What is the safe first action?",
      "choices": [
        {"label": "Verify and correct port 17 as an access port in VLAN 40, then test its address and gateway.", "next": "uplink-evidence", "verdict": "best", "outcome": "Endpoint-side membership is corrected and measured first.", "explain": "The MAC entry proves the printer transmits in VLAN 1. Correcting the approved access assignment establishes whether the endpoint can join the intended segment."},
        {"label": "Add VLAN 40 to every trunk and change the printer port to trunk mode at once.", "verdict": "avoid", "outcome": "The change expands scope and hides the first fault.", "explain": "An endpoint port is expected to be access mode. Broad trunk edits add unrelated exposure and make it harder to determine which correction affected the result."}
      ]
    },
    "uplink-evidence": {
      "prompt": "The printer now receives a VLAN 40 address and reaches its gateway, but cannot reach the print server. The server path crosses an uplink that still excludes VLAN 40. What follows?",
      "choices": [
        {"label": "Confirm the path and approval, add only VLAN 40 to the required uplink, then verify the print service.", "verdict": "best", "outcome": "The remaining path gap is fixed with bounded scope.", "explain": "Endpoint membership and gateway checks now pass. The documented allowed-list gap is the remaining network evidence, so change that link narrowly and retest the application."},
        {"label": "Replace the printer because the first test still failed after its address changed.", "verdict": "avoid", "outcome": "A healthy endpoint would be replaced for an upstream path issue.", "explain": "The printer has a valid address and gateway reachability. The uplink evidence explains why remote service traffic cannot cross the VLAN path."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- Expecting manual configuration before a switch can forward for a new host.
- Forgetting that unknown unicast floods, which can look like broadcast behaviour.
- Calling a trunk port an access port because a PC cable fits the same socket.
- Ignoring native VLAN mismatches on trunk links as a fault source.
- Reading IP routing tables to answer a pure MAC forwarding question.
:::

:::predict A printer on port 17 has link and a learned MAC entry in VLAN 1, but the approved change assigns it to VLAN 40; the uplink does not yet allow VLAN 40. Which two checks and changes should happen in order?
Set and verify port 17 as an access port in VLAN 40, then verify and obtain approval to carry VLAN 40 on the uplink. Retest the printer after each step. The current MAC entry proves the endpoint is transmitting, but in the wrong VLAN. The missing trunk VLAN is a separate path issue and should be changed only after the access side is correct.
:::

:::exam-lens Exam focus
- Describe learning, flooding, filtering and forwarding decisions.
- Distinguish access ports from tagged trunk ports.
- Name the layer 2 evidence tables used in troubleshooting.
- Place bridges, switches and AP bridging at layer 2.
:::

## Summary

- Layer 2 devices forward frames by MAC inside a VLAN.
- Switches learn source locations automatically.
- Known destinations are forwarded or filtered; unknown ones flood.
- Trunks carry tagged VLANs; access ports carry one untagged VLAN.
- LLDP and spanning tree supply topology and loop evidence.
