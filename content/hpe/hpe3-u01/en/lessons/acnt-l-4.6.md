---
id: acnt-l-4.6
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-4.6]
lang: en
title: "Layer 2 loops and spanning tree"
summary: "Ethernet has no TTL, so loops amplify broadcasts endlessly. Spanning tree elects a root and blocks redundant ports. Blocked ports provide failover without circulation. Storm symptoms include flapping MAC tables. Remove the physical loop first, then verify tree state."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.1Q/6047/
    title: "IEEE 802.1Q, Virtual Bridged Local Area Networks (IEEE)"
    checked: 2026-12-09
    expect: ["Virtual Bridged Local Area Networks"]
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-09
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A caretaker plugs both ends of a spare patch cable into the same access switch to tidy a cupboard, and within a minute the whole floor loses network service. Frames loop endlessly, MAC tables flap, and broadcasts multiply. The fix takes seconds once the cause is named: layer 2 has no TTL, loops amplify traffic without limit, and spanning tree exists precisely to block redundant paths until a failure needs them.
:::

## What you need to know

### Why layer 2 loops are dangerous

Ethernet frames carry no hop count or TTL. On a looped topology a broadcast frame circles forever, returning to the same switch on another port, being flooded again each time, and multiplying when parallel paths exist. Switches also relearn the same source MAC on alternating ports, so unicast forwarding flaps and destinations become unreachable. The result is a broadcast storm: bandwidth saturates, CPUs spike on hosts and switches, and legitimate traffic drowns. Loops arise from redundant links patched without control, both ends of one cable in one switch, rogue desktop switches bridging two wall ports, or disabled spanning tree. The exam contrast with layer 3 is essential. IP packets carry TTL, so routing loops expire. Ethernet frames carry no such protection, so layer 2 loops must be prevented topologically. Any stem describing instant network collapse after a cabling tidy, flapping MAC tables or storm traffic points at a loop first.

### Spanning tree spells the remedy

The IEEE 802 family of spanning tree protocols builds a loop free logical topology from a physical network that may contain redundant links. Switches elect a root bridge, exchange bridge protocol data units advertising path costs, choose root ports toward the root and designated ports on each segment, and place remaining redundant ports in a blocking or discarding state. Blocked ports forward nothing but listen, ready to unblock when the active path fails, which gives both safety and failover. Root placement matters: the root should sit at the intended core so traffic patterns are predictable, often set by bridge priority. Port costs follow link speed on modern defaults, so faster links win the tree. RSTP converges far faster than classic STP by adding proposal and agreement handshakes. MSTP maps many VLANs onto fewer tree instances for scale. Exam answers name the mechanism: elect a root, block redundant ports, converge on failure. Debugging checks root election, port states and blocked ports with show spanning-tree.

### Symptoms, evidence and recovery

Loop evidence is distinctive. MAC tables flap entries between ports. Broadcast counters climb steeply. Hosts see duplicate broadcasts and ARP storms. Links show high utilisation with tiny useful throughput. Recovery starts by removing the physical loop, the extra patch cable or rogue switch, then confirming spanning tree states return to stable root and designated roles with expected blocked ports. Clearing nothing else usually suffices once the loop is gone, because storms stop when circulation stops. Prevention combines spanning tree everywhere, storm control thresholds on access ports, loop detection features, and cabling discipline so spare leads never bridge live ports. BPDU guard on edge ports converts an accidental incoming bridge signal into a shutdown rather than a topology event. Exam stems often ask for the first recovery action, and the correct answer is remove the loop source, not reboot the core. Evidence questions ask which show output proves a loop, and flapping MAC entries with broadcast growth answered that way.

### Redundancy done safely

Redundancy is desirable, loops are not, and spanning tree reconciles the two. Uplinks from access to distribution come in pairs, core links provide alternate paths, and the tree keeps one active path per segment while parked ports wait. Failover then means recomputation: ports transition through listening and learning states in classic STP, or rapid proposal cycles in RSTP, until traffic uses the new path. Designers influence the outcome with root priority at the core, port costs on links with unequal speeds, and instance mapping in MSTP designs. Access layer edge ports use PortFast style behaviour in classic terms, or RSTP edge designation, so endpoints do not wait through timers at boot, while guard features protect against misuse. A stem asking what happens when the active uplink fails expects convergence onto the previously blocked port. A stem asking why one link shows blocked in show output expects the loop free tree answer. Redundant links showing blocked state is success evidence, not a fault.

## How it works in practice

The cupboard incident is reconstructed as a timeline. The evidence lines are the ones a technician collects before and after removing the cable.

```text
Timeline reconstruction
 T0 spare patch cable connects port 12 and port 13
    on the same access switch
 T1 broadcast counters climb, MAC table flaps
    between ports 12 and 13 for gateway MAC
 T2 floor hosts lose service, storm traffic dominates

Recovery checks
 remove the spare cable (loop source)
 show spanning-tree : root at core switch,
   uplinks designated, no flapping entries
 show mac-address-table: stable entries return
Steady state design: paired uplinks,
 one forwarding, one blocked and ready
```

Removing one cable ended the storm, which confirms the diagnosis retroactively. The steady state afterwards shows the intended pattern: redundant uplinks exist, one forwards and the other blocks under spanning tree control. That blocked port is the insurance policy for an uplink failure. Teaching new staff to respect blocked ports, and never to patch them live without a plan, prevents the next cupboard incident. One operational warning survives every technology refresh. Any cabling change that creates a second live path between the same switches must be treated as a spanning tree event, planned and verified, never as tidy housekeeping performed between other tasks.

### Comparison

| Concept | Layer 2 reality | Consequence |
| --- | --- | --- |
| TTL or hop limit | None in Ethernet frames | Loops circulate forever |
| Broadcast on a loop | Re flooded each lap | Storm saturates the VLAN |
| Root bridge election | Lowest priority wins | Predictable traffic centre |
| Blocked redundant port | Listens but forwards nothing | Failover path kept ready |
| RSTP convergence | Proposal agreement handshakes | Seconds instead of tens of seconds |

No TTL plus flooding equals storm risk. Spanning tree is the topological answer, storm control the seatbelt.

```oca-lab
{
  "id": "hpe-u01-46-loop-recovery",
  "type": "branch",
  "title": "Isolate and verify a loop",
  "start": "initial",
  "nodes": {
    "initial": {
      "prompt": "A closet change added a redundant uplink. Broadcast traffic rose, and a client MAC moved between uplinks. What is the safest first response?",
      "choices": [
        {
          "label": "Disable spanning tree so both uplinks forward.",
          "verdict": "avoid",
          "outcome": "Both uplinks may circulate the same frames.",
          "explain": "Removing loop protection can turn instability into a sustained storm."
        },
        {
          "label": "Check spanning tree roles, restore one known path, and verify stable MAC learning.",
          "next": "followup",
          "verdict": "best",
          "outcome": "The broadcast surge subsides on the known path.",
          "explain": "The loop hypothesis fits both storm and MAC movement evidence. A controlled topology change preserves a clear recovery path."
        }
      ]
    },
    "followup": {
      "prompt": "The storm has stopped with one uplink isolated. The ticket requires redundant service. What evidence is still missing?",
      "choices": [
        {
          "label": "Confirm intended root and port roles, then test documented failover.",
          "verdict": "best",
          "outcome": "You can demonstrate controlled failover.",
          "explain": "Stable forwarding plus expected roles shows redundancy is available without keeping a loop active."
        },
        {
          "label": "Leave the second link disconnected and close the ticket.",
          "verdict": "avoid",
          "outcome": "The closet still lacks tested redundancy.",
          "explain": "That restores service but leaves intended resilience unverified."
        }
      ]
    }
  },
  "trademark": "Illustrative network administration exercise. OpenCert Academy is not affiliated with any network equipment vendor."
}
```

When documenting recovery, include the before and after port roles, the selected root, the physical links retained, and a timestamp for the MAC table check. This gives the next shift a way to distinguish a stable redundant design from a temporary reduction in traffic. If users still report a single application failure after broadcast levels normalize, reopen that symptom as a separate service or policy investigation. A storm can obscure other faults, so resolving the loop does not automatically explain every ticket raised during the outage.

:::predict After the uplink change, broadcasts rise sharply and a client MAC alternates between both uplink ports. Which cause best fits these two observations?
A layer 2 forwarding loop is the leading cause. Inspect spanning tree and the changed topology, restore one controlled path, and verify stable MAC learning and broadcast levels.
:::

:::warning Common pitfalls
- Patching a spare cable between live ports without loop control.
- Rebooting the core during a storm instead of removing the loop source.
- Treating a blocked redundant port as a fault to be unblocked manually.
- Placing the spanning tree root at an edge switch by accident.
- Expecting IP style TTL behaviour from Ethernet frames.
:::

:::exam-lens Exam focus
- Explain why layer 2 loops storm without a TTL.
- Describe root election and blocked redundant ports.
- Read loop evidence in MAC flapping and broadcast counters.
- State recovery order: remove the source, verify the tree.
:::

## Summary

- Ethernet has no TTL, so loops amplify broadcasts endlessly.
- Spanning tree elects a root and blocks redundant ports.
- Blocked ports provide failover without circulation.
- Storm symptoms include flapping MAC tables.
- Remove the physical loop first, then verify tree state.
