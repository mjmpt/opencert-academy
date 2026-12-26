---
id: jncis-l-1.1
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-1.1]
lang: en
title: "Layer 2 switching concepts: bridging components and frame processing"
summary: "Explain Junos bridging components, the Ethernet switching table, learning, filtering, flooding, and how frames are processed."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/multicast-l2/topics/topic-map/bridging-and-vlans.html
    title: "Bridging and VLANs (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Ethernet switching table"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/multicast-l2/topics/topic-map/layer-2-understanding.html
    title: "Layer 2 Networking (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Layer 2"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A branch office reports that two PCs on the same access switch cannot reach each other, while both can reach the file server. The ticket asks the engineer to explain what happens to a frame between the PCs, which Junos components learn, filter, and flood, and why the server path works but the local path fails. The answer must name the bridging components on an EX switch and the operational commands that prove each step, without guessing at cabling first.
:::

## What you need to know

### Core ideas for this ticket

**Bridging components**: Junos Layer 2 forwarding rests on the Packet Forwarding Engine, the Ethernet switching table (also called the MAC table or bridge table), VLAN forwarding domains, and the interfaces bound to them. The PFE makes the per frame decision at line rate, while the Routing Engine holds the learned table that the PFE consults for every destination address. Name the Ethernet switching table when the question is where a learned MAC address lives.

**Learning**: When a frame arrives, the switch records the source MAC address against the ingress interface and VLAN, with the time it was learned. That stored mapping is how later frames to that MAC can be sent to one port instead of every port, and entries age out after the configured timeout if the source stays silent. Learning writes source addresses into the table; it never writes destination addresses.

**Filtering**: Filtering means forwarding a frame only where it needs to go. If the destination MAC is known in the same VLAN, the switch forwards to the single learned interface and does not send copies elsewhere. Filtering is the benefit that turns a shared medium into separate per port paths. Known destination in the same VLAN means one egress port, not flooding.

### How the pieces fit together

**Flooding**: An unknown unicast, a multicast without a listener entry, and every broadcast are flooded out of all ports in the VLAN except the ingress port. Flooding guarantees delivery while the table fills, at the cost of bandwidth and of every host seeing traffic that was not meant for it. Flooding is scoped to one VLAN, never to the whole switch.

**Frame processing order**: A Junos switch receives a frame, checks the VLAN assignment for the ingress logical interface, learns the source, looks up the destination, then forwards, filters, or floods according to that lookup. Errors such as a bad frame check sequence are counted on the interface and the frame is dropped before any lookup matters. Order the steps receive, assign, learn, lookup, forward before answering sequence questions.

**Ports as collision domains**: Each full duplex switch port is its own collision domain, so hosts on access ports do not collide with each other. The remaining shared scope is the broadcast domain, which is exactly the VLAN, and that is why broadcast control starts with VLAN design. Full duplex removes collisions; the VLAN still defines broadcasts.

### Reading output and choosing safely

Walk one frame through the ticket to see where the evidence comes from. PC A sends to PC B on the same access switch. The receiving port, in the employee VLAN, learns PC A as the source and records the port it arrived on. The lookup then searches the employee VLAN table for PC B. If PC B has sent traffic recently, the entry exists and the frame goes to one port. If PC B has been silent, there is no entry, so the frame is flooded inside the employee VLAN and PC B still receives it, while every other port in that VLAN sees a copy. That is why the server path can work while the local path looks broken in a different way: the server is usually active and learned, so delivery is selective, whereas two quiet PCs depend on flooding and on correct VLAN membership. Bad frames fail before learning, because the FCS check on ingress drops them. In the ticket, note ingress VLAN, learned source port, lookup result, and error counters as four separate facts. A missing learned entry points at the link or ingress assignment. A learned entry on the wrong VLAN points at membership. A correct entry with errors pointing at cabling. Naming the failed step is the whole diagnosis.

Apply the distinctions in this order. Name the Ethernet switching table when the question is where a learned MAC address lives. Learning writes source addresses into the table; it never writes destination addresses. Known destination in the same VLAN means one egress port, not flooding. Flooding is scoped to one VLAN, never to the whole switch. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Start with the table itself, then narrow to one interface, then check error counters, then confirm the VLAN membership that scopes every lookup.

```text
show ethernet-switching table vlan employee-vlan
show ethernet-switching table interface ge-0/0/3
show interfaces ge-0/0/3 extensive
show vlans employee-vlan detail
```

The table output lists MAC address, VLAN name, and interface for each learned source, so the two PCs that cannot talk should each appear against their own access ports. If one PC is missing from the table, its frames are not being received or learned, and attention moves to the link and ingress VLAN. The extensive interface view separates a healthy link from CRC or framing errors that drop frames before learning. The VLAN detail view confirms which logical interfaces belong to employee-vlan, because flooding and filtering decisions are meaningless outside the correct forwarding domain. In the ticket, state the finding as one of three claims: the source was not learned, the destination was learned on the wrong VLAN, or the destination was learned correctly and the fault sits above Layer 2. Exam options reward that mapping of table evidence to the processing step that failed.

### Comparison

| Frame case | Destination lookup | Result |
|---|---|---|
| Known unicast | MAC found in same VLAN | Forward to one learned port |
| Unknown unicast | MAC not in table | Flood within the VLAN |
| Broadcast | ff:ff:ff:ff:ff:ff | Flood within the VLAN |
| Known but wrong VLAN | MAC learned elsewhere | Flood or drop, never leak across VLANs |

:::warning Common pitfalls
- **Expecting learning to fill destination entries.** The table stores source addresses seen on ingress ports; destinations are found only after their owners have sent traffic.
- **Flooding across the whole switch.** Flood scope is one VLAN, so a missing entry never sends a frame into another VLAN.
- **Blaming the table for a dead link.** Error counters and link state come first when a source never appears.
- **Treating broadcast and unknown unicast as different mechanisms.** Both flood within the VLAN; only the lookup differs.
- **Reading one port entry as proof for the VLAN.** Confirm membership for every port in the forwarding domain.
:::

:::predict On the access switch, ge-0/0/7 has link up, zero CRC errors, and a learned source MAC in VLAN 30, but the destination is learned only in VLAN 40. Is a trunk native VLAN mismatch the leading cause?
No. The endpoints are learned in separate forwarding domains, so compare access membership and VLAN mapping across the path first. A native VLAN mismatch is plausible only where untagged traffic crosses a trunk. The evidence currently points to domain separation. Verify each endpoint port and the path’s VLAN mapping before changing trunk behavior.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Name the Ethernet switching table when the question is where a learned MAC address lives.
- Use the evidence field that proves the step you changed: Known destination in the same VLAN means one egress port, not flooding.
- Reject options that fix the wrong layer when the output points here: Flooding is scoped to one VLAN, never to the whole switch.
- Sequence observation, one change, commit, and fresh verification: Full duplex removes collisions; the VLAN still defines broadcasts.
:::

## Summary

- Bridging components: Name the Ethernet switching table when the question is where a learned MAC address lives.
- Learning: Learning writes source addresses into the table; it never writes destination addresses.
- Filtering: Known destination in the same VLAN means one egress port, not flooding.
- Flooding: Flooding is scoped to one VLAN, never to the whole switch.
- Frame processing order: Order the steps receive, assign, learn, lookup, forward before answering sequence questions.
- Ports as collision domains: Full duplex removes collisions; the VLAN still defines broadcasts.
