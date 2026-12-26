---
id: encor-l-3.3b
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-3.3]
lang: en
title: "Multicast services: RPF checks, PIM, IGMP, SSM, BIDIR and MSDP"
summary: "RPF forwarding requires arrival on the interface toward the source. PIM sparse mode builds shared trees at an RP and can switch to source trees. IGMPv3 adds source lists needed by source specific multicast. SSM removes the RP for known source applications. MSDP shares active sources between independent PIM domains."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc7761.txt
    title: "RFC 7761, Protocol Independent Multicast (IETF)"
    checked: 2026-12-10
    expect: ["Protocol Independent Multicast"]
  - url: https://www.rfc-editor.org/rfc/rfc3376.txt
    title: "RFC 3376, Internet Group Management Protocol Version 3 (IETF)"
    checked: 2026-12-10
    expect: ["Group Management Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc4607.txt
    title: "RFC 4607, Source-Specific Multicast for IP (IETF)"
    checked: 2026-12-10
    expect: ["Source-Specific Multicast"]
  - url: https://www.rfc-editor.org/rfc/rfc5015.txt
    title: "RFC 5015, Bidirectional Protocol Independent Multicast (IETF)"
    checked: 2026-12-10
    expect: ["Bidirectional Protocol Independent Multicast"]
  - url: https://www.rfc-editor.org/rfc/rfc3618.txt
    title: "RFC 3618, Multicast Source Discovery Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Multicast Source Discovery Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A training department streams live classes to rooms in three buildings. Receivers join the stream correctly in one building and see nothing in another, even though unicast routing tests pass everywhere. The multicast design uses PIM sparse mode with a rendezvous point in the main building, IGMP on access switches and a separate source specific feed for a partner. The engineer must prove the reverse path forwarding check, locate the missing join and explain why SSM and BIDIR change the tree model for specific applications.
:::

## What you need to know

### Multicast forwarding starts with the RPF check

Multicast routers forward a packet only when it arrives on the interface that the unicast routing table would use to send traffic back toward the source. That reverse path forwarding, RPF, check prevents loops in a service that has no single destination tree defined by one receiver. If the packet arrives on the wrong interface, the router drops it even though the group may be listed in outgoing interface state. Troubleshooting therefore separates unicast reachability to the source from RPF correctness: a default route pointing the wrong way can make every multicast packet fail the check while unicast tests to the source succeed through a different path. Multicast routing tables carry incoming interface, outgoing interface lists and upstream neighbor information, often displayed as incoming interface unknown when unicast routing to the source is missing. The exam expects that vocabulary: RPF neighbor, incoming interface and outgoing interface list. A symptom pattern of join present, source reachable by unicast to a different next hop than the RPF interface and zero packets forwarded points directly at the RPF decision. Fixing the unicast path toward the source, or the multicast RIB selection, restores forwarding without touching receiver joins

### PIM sparse mode builds shared and source trees

Protocol Independent Multicast sparse mode uses a rendezvous point, RP, as the meeting place for sources and receivers. A source first registers with the RP through its designated router, receivers join toward the RP to build a shared tree and traffic flows down the shared tree until a router decides to switch to a shortest path tree toward the source. That switch over threshold, often based on rate or configured behavior, explains why early packets may arrive through the RP path while later packets take the source tree. Registers, register stops, joins and prunes are the control messages students recognize in output. Anycast RP designs place several RPs for one group range and synchronize source activity between them. MSDP connects RPs across domains by advertising active sources, which lets independent PIM domains learn about external sources without sharing one global RP. Exam stems that mention a single RP failure taking down all groups point toward RP placement. Stems that mention two domains exchanging source activity point toward MSDP. Stems that mention receivers joining the RP path point toward PIM sparse mode fundamentals

### IGMP membership on the last hop

Hosts signal group interest with Internet Group Management Protocol messages on a local network. IGMPv2 supports membership reports, leaves and querier election on a subnet. IGMPv3 adds source lists, so a receiver can join a specific source and group pair, which is the membership model source specific multicast requires. The access switch or first hop router maintains group membership state per interface and forwards multicast only toward interfaces with members, subject to snooping behavior on Layer 2 switches. A receiver that sends no report creates no downstream join, and a router that hears no querier may age out membership state. Verification reads group membership tables, incoming and outgoing interfaces and querier status on the receiver subnet. The exam contrast between IGMP versions is functional: v2 joins a group, v3 can join a source within a group. A stem where a receiver wants one specific sender and must ignore other senders to the same group describes SSM with IGMPv3 source filtering. A stem where any sender to the group is acceptable describes classic any source multicast

### SSM, BIDIR and tree selection

Source Specific Multicast removes the RP from the model for applications where receiver and source are known. Receivers join a specific source and group, commonly signaled with IGMPv3 or MLDv3, and routers build a shortest path tree directly toward that source. No shared tree, no RP registration and no any source discovery are required. Bidirectional PIM, BIDIR, takes the opposite convenience path for many to many applications: sources send toward a designated forwarder on the shared tree, designated forwarders root the tree and no source shortest path switch over occurs. Exam answers distinguish the models by application shape. One known source to many receivers with simple distribution fits SSM. Many sources sending to many receivers on one group with a shared bidirectional tree fits BIDIR. General any source distribution with an RP fits PIM sparse mode. MSDP then appears when separate PIM sparse domains must share source activity. Naming the application shape first, one source or many sources and known or unknown senders, selects the model reliably and avoids memorizing configuration fragments without a reason

## How it works in practice

Building B receives no stream while Building A works. The checks below read the multicast routing table for the source, the RPF neighbor decision and the IGMP membership on the receiver VLAN.

```text
B-BLDG# show ip mroute 203.0.113.10 239.10.10.10
IP Multicast Routing Table
Flags: S sparse, C connected, P pruned
(203.0.113.10, 239.10.10.10), 00:12:44/00:02:31, flags: SP
  Incoming interface: Null, RPF neighbor: 0.0.0.0
  Outgoing interface list: GigabitEthernet1/0/10  FAST
B-BLDG# show ip igmp groups
IGMP Connected Group membership
Group address: 239.10.10.10
  Interface: Vlan110, Ref count: 3, Querier: 10.110.0.1
B-BLDG# show ip route 203.0.113.10
Routing entry for 203.0.113.10/32
  * 10.255.0.1, via GigabitEthernet1/1
```

The output isolates the fault with unusual clarity. Receivers are joined, because the IGMP group shows a reference count on the receiver VLAN. The multicast entry shows an outgoing interface, so the downstream side is built. The incoming interface reports Null with an RPF neighbor of 0.0.0.0, which means the router has no valid reverse path toward the source in the multicast RIB. The unicast route shows a path through the core, so the repair targets multicast route selection and RPF installation rather than receiver membership. After the multicast RIB issue is corrected, the incoming interface populates with the GigabitEthernet path toward the core and packets increment the outgoing counter.

The same check pattern then validates the partner SSM feed. The receiver joins a specific source entry, IGMPv3 source state appears on the access interface and no RP registration is expected for that group. The team records the model per application in the operations run book: classroom stream uses PIM sparse mode through the RP, partner feed uses SSM, file distribution experiments use BIDIR only where many senders justify it. Writing the model beside the group address prevents future operators from debugging an SSM group as if an RP were missing.

### Comparison

| Multicast model | Tree basis | Best exam signal |
| --- | --- | --- |
| PIM sparse mode | Shared tree at RP with source tree switch over | Any source, RP mentioned |
| SSM | Shortest path tree to one known source | IGMPv3 source join, no RP |
| BIDIR PIM | Shared bidirectional tree via designated forwarders | Many sources to many receivers |
| MSDP | Active source exchange between PIM domains | Separate domains, independent RPs |

:::warning Common pitfalls
- Debugging receiver joins when the mroute entry shows incoming interface Null from an RPF failure.
- Expecting an RP for an SSM group and searching for a registration that the model never uses.
- Treating IGMPv2 group joins as source specific when version 3 source lists are required.
- Switching a many sender application to SSM because shortest paths sound faster in isolation.
- Blaming unicast routing globally when only the multicast RIB lacks a source path.
:::

:::exam-lens Exam focus
- Read mroute output for incoming interface, RPF neighbor and outgoing list state.
- Select PIM sparse mode, SSM, BIDIR or MSDP from sender and domain shape.
- Use IGMP version differences: group joins versus source specific joins.
- Prove joins downstream separately from RPF correctness upstream.
:::

:::predict Users in one building cannot join a multicast training stream, while users in another building can. Unicast access to the source succeeds. What should the operations team compare to locate the multicast distribution gap?
Inspect IGMP membership on the affected access segment and multicast route state toward the source, then compare the working segment. Missing membership suggests receiver signaling; present membership with no upstream multicast state suggests a routing or source-tree issue.
:::

```oca-lab
{
  "id": "encor33b-multicast-membership",
  "type": "branch",
  "title": "Multicast membership decision",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "One building receives the multicast stream. The other has working unicast but no video. Which local evidence matters first?",
      "choices": [
        {
          "label": "Add a default route on the receiver VLAN.",
          "outcome": "The new route gives no evidence that receivers joined the group.",
          "verdict": "avoid",
          "explain": "A default unicast route cannot substitute for receiver membership on the affected VLAN."
        },
        {
          "label": "Check whether receivers joined the expected multicast group.",
          "outcome": "No group membership appears on the affected VLAN although receivers report joining.",
          "verdict": "best",
          "explain": "Verify host reports and IGMP handling on the segment, then confirm membership appears.",
          "next": "step2"
        }
      ]
    },
    "step2": {
      "prompt": "The correct group appears in IGMP membership, yet the receiver sees no packets. Which evidence should the operator compare with the working building?",
      "choices": [
        {
          "label": "Disable multicast filtering globally to force delivery.",
          "outcome": "Other segments may receive unwanted multicast traffic.",
          "verdict": "avoid",
          "explain": "Removing filtering does not establish whether the upstream tree carries this source and group."
        },
        {
          "label": "Verify the upstream multicast path and source-tree state for this group.",
          "outcome": "The group is present locally but no upstream multicast route is installed.",
          "verdict": "best",
          "explain": "Trace the approved multicast routing configuration and verify the group route before closing the ticket."
        }
      ]
    }
  }
}
```

## Summary

- RPF forwarding requires arrival on the interface toward the source.
- PIM sparse mode builds shared trees at an RP and can switch to source trees.
- IGMPv3 adds source lists needed by source specific multicast.
- SSM removes the RP for known source applications.
- MSDP shares active sources between independent PIM domains.
