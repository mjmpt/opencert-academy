---
id: jncis-l-1.2b
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-1.2]
lang: en
title: "Inter-VLAN routing concepts and design choices"
summary: "Explain when inter-VLAN traffic needs a router or Layer 3 switch, how IRB interfaces work, and how to choose between routed and bridged designs."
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
Hosts in the staff VLAN can reach each other but not the students VLAN or the server VLAN, and the ticket asks whether a switch setting alone can fix it. The engineer must explain why Layer 2 cannot forward between VLANs, show the IRB design that gives each VLAN a Layer 3 interface, and compare that design with routing on a separate router over trunks. The change plan must also keep default gateways consistent for every host in each VLAN.
:::

## What you need to know

### Core ideas for this ticket

**VLANs stop at Layer 2**: A switch forwards frames only inside a VLAN, so a frame addressed to a host in another VLAN has no Layer 2 path. The sending host instead sends the packet to its default gateway MAC, and some Layer 3 device must accept it and route it onward. Inter VLAN traffic always needs a Layer 3 hop.

**IRB interfaces**: An Integrated Routing and Bridging (IRB) interface on a Layer 3 switch is a routed interface attached to a VLAN, typically irb unit matching the VLAN ID. Each VLAN gets one IRB interface with its subnet address, which becomes the default gateway for hosts in that VLAN. One IRB interface per routed VLAN, addressed in that VLAN subnet.

**Router on a stick**: The alternative design routes between VLANs on a separate router connected by trunks, with one logical subinterface per VLAN. It works well when routing capacity lives on the router, at the cost of trunk links carrying all inter VLAN traffic. Subinterfaces per VLAN on trunks emulate the IRB design.

### How the pieces fit together

**Gateway consistency**: Every host in a VLAN must point at the Layer 3 interface address in its own VLAN, by static configuration, DHCP option, or a first hop redundancy protocol. A gateway address from another VLAN is unreachable at Layer 2, so the symptom is total loss of off VLAN access for that host. The gateway must live in the same broadcast domain as the host.

**Subnet per VLAN**: Each VLAN normally maps to one IP subnet, so hosts, the gateway, and any ACLs share one addressing plan. Mixing subnets in one VLAN breaks the simple gateway rule and forces secondary addresses or proxy behaviour that exams rarely intend. One VLAN, one subnet, one gateway is the clean design.

**Where routing decisions happen**: Once a packet reaches the IRB interface or router, normal route lookup applies: longest prefix match, administrative distance, and policies. Inter VLAN design therefore ends where ordinary routing begins, and tools such as show route prove the second half of the path. After the gateway hop, standard routing takes over.

### Reading output and choosing safely

Trace the gateway decision host by host, because inter VLAN faults are usually addressing faults in disguise. A student host needs the staff subnet. Its own routing logic finds the destination off subnet, so it does not ARP for the staff host. It ARPs for its default gateway in the students VLAN, which is the IRB address for students or the router subinterface address in the router on a stick design. The gateway accepts the packet, routes it, and sends it into the staff VLAN, where ARP resolves the final host. Every step has a matching check: host gateway setting, ARP entry on the gateway interface for local hosts, direct routes for each VLAN subnet, and routes beyond the server VLAN. If hosts in one VLAN fail while hosts in another succeed, compare their gateway addresses first. A gateway taken from the wrong subnet is unreachable at Layer 2, so the host loses all off VLAN access even though local traffic works. DHCP scopes must hand out the matching gateway per VLAN, and static hosts must be corrected by hand. Exam scenarios hide that one wrong gateway value among routing details, so check broadcast domain membership before touching any route.

Apply the distinctions in this order. Inter VLAN traffic always needs a Layer 3 hop. One IRB interface per routed VLAN, addressed in that VLAN subnet. Subinterfaces per VLAN on trunks emulate the IRB design. The gateway must live in the same broadcast domain as the host. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Attach IRB interfaces to the two VLANs, address each IRB unit in its VLAN subnet, then verify the direct routes and the ARP entries the gateway holds.

```text
set vlans staff vlan-id 10 l3-interface irb.10
set vlans students vlan-id 20 l3-interface irb.20
set interfaces irb unit 10 family inet address 192.0.2.1/24
set interfaces irb unit 20 family inet address 192.0.2.129/25
show route protocol direct
show arp interface irb.10
```

The l3-interface statements under each VLAN bind irb.10 and irb.20 to the staff and students forwarding domains, and the address statements give each gateway its subnet address. Direct routes for both /24 and /25 subnets appear because the IRB interfaces are up with addresses in those networks. The ARP table for irb.10 proves the gateway resolves hosts inside staff, which is the Layer 2 half of every off VLAN conversation. Hosts in staff use 192.0.2.1 as gateway and hosts in students use the irb.20 address, so each VLAN has exactly one correct default route source. When the router on a stick variant is chosen instead, the same addresses move to logical subinterfaces on the router trunk, and the switch keeps only trunk membership. Exam scenarios hinge on that placement choice and on the matching gateway subnet, not on any special inter VLAN protocol, because none exists.

### Comparison

| Design | Layer 3 location | Best fit |
|---|---|---|
| IRB on switch | Switch VLAN interfaces | Access layer routing at scale |
| Router on a stick | Router subinterfaces on trunks | Routing capacity on the router |
| Both ends | IRB plus router uplink | Server VLANs routed locally, rest upstream |

```oca-lab
{
  "id": "jncis-ent-12b-asymmetric-path",
  "type": "branch",
  "title": "Locate asymmetric VLAN evidence",
  "prompt": "Choose the next evidence-based administrative action at each stage.",
  "start": "asymmetric",
  "nodes": {
    "asymmetric": {
      "prompt": "Host A and B share VLAN 220. Both MACs are learned there, requests reach B, but replies do not reach A. Select the first discriminating check.",
      "choices": [
        {
          "label": "Change A to VLAN 221 because ping is asymmetric.",
          "verdict": "avoid",
          "outcome": "Keep proven VLAN intact",
          "explain": "Both endpoints are learned in VLAN 220. Moving A would separate hosts further."
        },
        {
          "label": "Check A\u2019s firewall and return path, and establish whether B emits a reply.",
          "next": "asymmetric-confirm",
          "verdict": "best",
          "outcome": "Boundary narrowed",
          "explain": "The switch evidence supports local Layer 2 delivery. Reply observation separates endpoint filtering from a return-path issue."
        }
      ]
    },
    "asymmetric-confirm": {
      "prompt": "A capture shows B sends the reply. Both MACs remain learned in VLAN 220 and links are clean. What next?",
      "choices": [
        {
          "label": "Inspect the routed return path and endpoint policy on A, carrying the capture as evidence.",
          "verdict": "best",
          "outcome": "Layer 2 ruled down",
          "explain": "Reply transmission plus correct local learning makes routing or endpoint policy more plausible than VLAN membership."
        },
        {
          "label": "Move the switch port to another VLAN to force relearning.",
          "verdict": "avoid",
          "outcome": "Unjustified membership change",
          "explain": "Relearning already works in the expected VLAN. A move would discard known-good evidence."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Expecting a VLAN trunk to route by itself.** Trunks carry frames; only a Layer 3 interface routes packets.
- **Addressing the gateway from another subnet.** Hosts cannot ARP for a gateway outside their broadcast domain.
- **Forgetting the l3-interface binding.** An addressed IRB that is not bound to the VLAN routes nothing for that VLAN.
- **Mixing two subnets in one VLAN.** The one gateway rule breaks and troubleshooting doubles.
- **Blaming routing policy for a Layer 2 gateway fault.** ARP inside the VLAN is the first check.
:::

:::predict Two hosts in one VLAN learn each other’s MAC addresses, yet only one direction of a ping succeeds. Both links are up with clean counters. Is missing VLAN membership the best explanation?
No. Bidirectional MAC learning in the same VLAN makes a membership omission unlikely. Compare the failing host firewall and return path, and establish whether the destination emits a reply. Keep the switch unchanged until asymmetric evidence identifies a Layer 2 fault.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Inter VLAN traffic always needs a Layer 3 hop.
- Use the evidence field that proves the step you changed: Subinterfaces per VLAN on trunks emulate the IRB design.
- Reject options that fix the wrong layer when the output points here: The gateway must live in the same broadcast domain as the host.
- Sequence observation, one change, commit, and fresh verification: After the gateway hop, standard routing takes over.
:::

## Summary

- VLANs stop at Layer 2: Inter VLAN traffic always needs a Layer 3 hop.
- IRB interfaces: One IRB interface per routed VLAN, addressed in that VLAN subnet.
- Router on a stick: Subinterfaces per VLAN on trunks emulate the IRB design.
- Gateway consistency: The gateway must live in the same broadcast domain as the host.
- Subnet per VLAN: One VLAN, one subnet, one gateway is the clean design.
- Where routing decisions happen: After the gateway hop, standard routing takes over.
