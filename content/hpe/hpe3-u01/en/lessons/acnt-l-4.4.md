---
id: acnt-l-4.4
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-4.4]
lang: en
title: "MAC table based switching in action"
summary: "Switches learn source MAC locations per VLAN. Known destinations forward to one port or filter. Unknown and broadcast frames flood in the VLAN. Replies and moved hosts retrain the table. Table state at arrival decides every outcome."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-09
    expect: ["Ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc826.txt
    title: "RFC 826, Ethernet Address Resolution Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Ethernet Address Resolution Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An exam style lab gives a switch table with four entries and asks where six different frames will exit. The trainee who guesses fails half the questions, while the trainee who runs the three outcome rules answers instantly. The same rules explain real behaviour when a server moves ports during maintenance and traffic briefly floods before relearning.
:::

## What you need to know

### The forwarding decision algorithm

Every frame entering a switch port runs the same short algorithm. Step one: learn, by recording the source MAC, VLAN and ingress port. Step two: look up the destination MAC in that VLAN table. Step three: act on the lookup. Known destination on another port means forward out that one port. Known destination on the ingress port means filter, because the destination station shares the segment the frame arrived on, a sign of misaddressing or a hub behind the port. Unknown destination means flood out all ports in the VLAN except ingress. Broadcast frames flood by definition, and multicast follows group rules or floods when membership is unknown. The decision is per frame and per switch, so a path across three switches repeats the algorithm three times. Exam stems compress this into table questions. Write the three outcomes beside the table before reading the stem details and each frame becomes a lookup exercise rather than a reasoning puzzle.

### Worked outcomes for common frames

Take a table with stations A on port 1, B on port 2, and a server S on port 8, all in VLAN 10. A frame from A to B forwards to port 2 only. A frame from B to A forwards to port 1 only. A frame from A to an address not in the table floods to ports 2 through 24 except port 1, and the reply teaches the switch. A broadcast ARP request from A floods the same way, and every host receives it. A frame from A addressed to A itself filters, signalling a faulty NIC or test traffic. A frame arriving on port 3 from a new host C both learns C on port 3 and then follows its destination rule. Notice that learning happens on arrival regardless of destination outcome. That ordering matters in questions asking what the table will contain after a sequence of frames. Simulate frames in order, updating the table after each arrival, and later lookups use the new knowledge.

### Flooding side effects and limits

Flooding unknown unicast is necessary for discovery but costly at scale. A quiet host whose entry aged out receives a flood for its first returning frame. A host that never sources traffic, such as a silent server, can be flooded repeatedly until it replies. Attackers exploit flooding with MAC table overflow attacks, forcing the switch into fail open hub behaviour. Defences include port security limits, ageing tuning and loop prevention. Broadcast floods have the same cost profile multiplied by every host interrupt. Multicast flooding wastes bandwidth on uninterested ports unless IGMP snooping constrains delivery to member ports. The exam point is balance: flooding is correct switch behaviour, not a fault in itself. A stem describing unexpected frames on many ports after a table clear wants the flooding explanation. A stem describing one port receiving only its own traffic wants the known destination explanation. Judge behaviour against the table state, not against intuition.

### Evidence from frames and tables together

Frame captures and MAC tables corroborate each other. A capture on port 5 showing only frames for the attached host confirms known destination forwarding. A capture showing foreign traffic on a port suggests flooding because the destination was unknown or broadcast. Table entries changing after a host move confirm relearning. During maintenance, moving a server cable pauses traffic, the old entry ages or is overwritten by the next inbound frame on the new port, and steady forwarding resumes. Engineers accelerate this by sending traffic from the moved host or clearing the stale entry deliberately during a window. Exam stems reward this practical knowledge. A question asking why traffic flooded briefly after a server move wants unknown destination behaviour until relearning. A question asking how to prove a host location wants the MAC table row. Pair the capture symptom with the table state and the switching story becomes complete.

## How it works in practice

The lab table is simulated frame by frame. The table starts with three entries and grows as learning occurs.

```text
Initial table (VLAN 10): A=p1, B=p2, S=p8
 Frame 1: A -> B    action forward p2, learn A=p1 (known)
 Frame 2: B -> A    action forward p1, learn B=p2 (known)
 Frame 3: A -> NEW  action flood all except p1
          NEW replies -> learn NEW=p5, forward to p1
 Frame 4: A -> A    action filter (destination on ingress)
 Frame 5: C arrives on p3 -> learn C=p3, then act on lookup
 Frame 6: host moves p2 -> p11, sends frame
          table updates B=p11, old entry replaced
Rules in order: learn source, look up destination,
 forward known other, filter same port, flood unknown
```

Simulating in order answers every variant of the question family. Notice frame 3: the flood is correct behaviour, and the reply is what teaches the switch. Notice frame 6: one source frame from the moved host repairs the table. Technicians use that repair deliberately after moves, and examiners use it to test whether you understand learning direction. Source frames teach; destination lookups decide. A final simulation trick helps under time pressure. Circle every source address in the stem first, because sources are what the table learns, then match each destination against the growing table. Questions that look like routing puzzles are usually source learning sequences in disguise.

### Comparison

| Lookup result | Action | Typical trigger |
| --- | --- | --- |
| Known, different port | Forward to that port | Established conversation |
| Known, ingress port | Filter, drop silently | Same segment destination |
| Unknown unicast | Flood in VLAN | First frame or aged out entry |
| Broadcast | Flood in VLAN | ARP and discovery traffic |
| Multicast without knowledge | Flood or snooped delivery | Group traffic before learning |

Learn first, then decide. The table state at frame arrival time determines the outcome.

### Frame sequence from a relocated server
During a maintenance window, a file server moves from switch port 8 to port 21 in VLAN 60. The switch table initially lists its MAC on port 8. A client sends a frame to that MAC before the server has transmitted from its new connection. The switch forwards toward port 8 because the destination is known there; it does not infer a move from a destination address. Staff see a brief timeout and conclude the switch failed to learn. A second engineer expects immediate flooding because the cable moved. Both explanations omit learning direction.

A switch learns source addresses from frames that arrive. A frame sourced by the server on port 21 updates the table to port 21. Until that occurs, the old entry may remain and traffic may continue toward the old port. If the entry ages out first, client frames to the server become unknown unicast and flood within VLAN 60, excluding the ingress port. The server reply then teaches the new location. Broadcast traffic is flooded by design, while known unicast is sent only to its learned port. A destination lookup alone does not teach a switch where the destination lives.

The team checks the table with timestamps and confirms the server sent no frame after reconnection because its NIC was disabled during the move. Enabling the interface generates a source frame; the entry changes to port 21 and subsequent file requests succeed. Clearing the whole table would have caused unnecessary flooding for every silent device in that VLAN. The narrow fix was to restore the server link and verify source learning. A packet capture at the client and a table snapshot before and after the move provide useful evidence. If the MAC instead appears on alternating ports while the link is stable, investigate a loop or duplicate attachment. If it is absent everywhere, check whether the endpoint emitted traffic and whether the correct VLAN is in use.

:::warning Common pitfalls
- Guessing outcomes without simulating learning from earlier frames in the sequence.
- Treating initial flooding to a new host as a switch fault.
- Forgetting to filter frames addressed to a station on the ingress port.
- Assuming entries are permanent instead of aged and relearned.
- Confusing flooding with broadcasting only, when unknown unicast also floods.
:::

:::predict A server moves from port 8 to port 21, but the switch still lists its MAC on port 8; the server NIC has remained disabled and has sent no frame since the move. What evidence-based action will update the table?
Restore the server interface through the approved maintenance procedure and verify a source frame arrives on port 21. The switch learns location from source MAC addresses, so moving a cable alone does not update the entry. Then confirm the table maps the MAC to port 21 and test a client session.
:::

:::exam-lens Exam focus
- Run the learn then lookup forwarding algorithm.
- Predict outcomes for known, unknown, broadcast and same port frames.
- Simulate table updates across a frame sequence.
- Explain brief flooding after moves and ageing.
:::

## Summary

- Switches learn source MAC locations per VLAN.
- Known destinations forward to one port or filter.
- Unknown and broadcast frames flood in the VLAN.
- Replies and moved hosts retrain the table.
- Table state at arrival decides every outcome.
