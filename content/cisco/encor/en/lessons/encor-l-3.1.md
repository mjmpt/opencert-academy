---
id: encor-l-3.1
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-3.1]
lang: en
title: "Layer 2 troubleshooting: trunks, EtherChannels and RSTP"
summary: "802.1Q trunks separate native VLAN, allowed list and encapsulation decisions. EtherChannel members must match settings and negotiation mode to bundle. RSTP uses root, designated, alternate and backup roles with fast handshakes. Spanning tree output distinguishes intended blocking from a real fault. Layer 2 checks precede gateway and routing conclusions in every ticket."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.1Q/10323
    title: "IEEE 802.1Q-2022, Bridges and Bridged Networks (IEEE)"
    checked: 2026-12-10
    expect: ["802.1Q-2022"]
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-10
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
After a wiring closet refresh, users on VLAN 30 cannot reach servers while VLAN 20 works normally. The new access switch shows its uplink as a trunk, yet the server VLAN is missing from the trunk and one EtherChannel member sits suspended. Spanning tree reports a recent topology change on the same ports. The engineer must isolate trunk allowed VLAN faults, EtherChannel negotiation faults and RSTP port role issues in an order that proves each layer before changing the next one.
:::

## What you need to know

### Trunking carries tagged VLANs between switches

An 802.1Q trunk carries frames formultiple VLANs over one link by inserting a VLAN identifier tag into each frame. Access ports carry one untagged VLAN for endpoints, while trunk ports carry tagged traffic for switch to switch and switch to router links. The configuration therefore has three separate decisions that exam stems love to mix. Native VLAN defines which untagged frames a trunk accepts. Allowed VLAN list defines which tagged VLANs may cross. Encapsulation selects 802.1Q tagging on platforms that offer a choice. A VLAN can exist in the VLAN database and on access ports while still failing to cross a trunk whose allowed list excludes it. That partial state produces the classic symptom: local users in the VLAN work, remote users in the same VLAN fail. Dynamic Trunking Protocol negotiations also matter on older designs, where a port intended as a trunk may negotiate to access mode after a cable move. Verification reads the operational trunk state, allowed and active VLAN lists and native VLAN on both ends. Matching both ends is the requirement, because a one sided native VLAN mismatch silently merges or drops untagged traffic

### EtherChannel aggregates links with rules

An EtherChannel bundles physical links into one logical interface so traffic uses aggregate capacity and a single spanning tree port cost applies to the bundle. All member links must share compatible speed, duplex, VLAN mode and trunk settings, otherwise negotiation refuses the bundle or suspends a member. LACP is the standards based negotiation protocol, with active and passive modes. PAgP is the Cisco negotiation protocol found in exam scenarios with desirable and auto modes. Static mode on means no negotiation and both ends must agree manually, which creates a mismatch hazard when one end negotiates dynamically. The match rule is strict: active pairs with active or passive, desirable pairs with desirable or auto, while on pairs only with on. A suspended member in show output points at that mismatch or at a settings difference between members. Hashing on Ethernet addresses, IP addresses or ports distributes flows across members, so one flow stays on one member while different flows spread. Exam answers that claim EtherChannel guarantees per packet balance across members misstate the hashing model. The bundle also behaves as one spanning tree port, so root and designated decisions use the logical interface rather than each physical member

### RSTP roles, states and rapid convergence

Rapid Spanning Tree Protocol keeps the loop prevention goal of classic STP while converging faster through proposed and agreed handshakes between switches. Roles classify each port: root port toward the root bridge, designated port away from the root on a segment, alternate port as a backup root path, backup port as a backup designated path on shared media and disabled or discarding ports that pass no user traffic. States progress through discarding, learning and forwarding, although portfast access ports can enter forwarding quickly for endpoints. Edge ports connected to hosts should use portfast treatment so a workstation link up event does not trigger unnecessary topology churn. Root bridge election uses bridge priority and MAC address, with the lowest priority value winning and a default priority that operators often lower on an intended root. Topology change notifications flush MAC tables in the affected region, which explains brief unknown unicast flooding after a genuine change. Exam output reading connects those facts: root port, designated ports, edge status and recent topology change counters. A port in discarding state with a sound cable is usually doing its loop prevention job, not failing

### A Layer 2 troubleshooting order

The order matters because each layer can imitate the next one. Start with physical and logical link state on both ends: interface status, speed and duplex, VLAN assignment and trunk operational mode. Next confirm allowed VLAN lists and native VLAN match on trunk ends. Next confirm EtherChannel member state and negotiation mode, because a suspended member changes capacity and can remove the only path for a VLAN. Next read spanning tree roles and states for the affected VLAN and confirm that the root bridge is the intended device. Only after those checks does MAC table aging, ARP and gateway reachability become primary suspects. The exam rewards that sequence because options often present a gateway fix for a trunk fault or a spanning tree fix for a VLAN list fault. Real tickets follow the same rule. A user who cannot reach a server on another switch needs a path through trunk, bundle and spanning tree before an IP conversation makes sense. Documenting the failing layer in the ticket, with the exact show output line, stops the next engineer from restarting the investigation at layer one

## How it works in practice

The closet refresh left VLAN 30 off the uplink trunk allowed list and suspended one bundle member. The IOS XE checks below isolate the trunk state, bundle state and RSTP role for VLAN 30 before any configuration change.

```text
ACCESS2# show interfaces trunk
Gi1/1/1  on  802.1q  trunking  1,10,20
Gi1/1/2  on  802.1q  trunking  1,10,20
ACCESS2# show etherchannel summary
Flags:  S suspended  I in use
Group  Po1(P  SU) Protocol( LACP)
Po1      Gi1/1/1(P) Gi1/1/2(S)
ACCESS2# show spanning-tree vlan 30
VLAN0030 is executing the rstp compatible Spanning Tree protocol
Bridge Identifier has priority 32768, sys-id-ext 30
Port Gi1/0/7 is forwarding, role Designated
ACCESS2# show spanning-tree vlan 30 | include Root
```

The output proves three separate faults in the correct order. The trunk carries VLANs 1, 10 and 20 only, so VLAN 30 traffic cannot cross the uplink even though local access ports exist. The EtherChannel summary shows member Gi1/1/2 suspended, which explains asymmetric capacity and, after the trunk fix is applied to only one member, would create a member mismatch. The spanning tree line shows forwarding on the access port with a designated role, so RSTP is not the primary blocker for that port. The engineer fixes the allowed VLAN list on both bundle members, corrects the LACP mode on the suspended member, verifies the bundle returns to in use state and only then retests server reachability.

Cleared counters and a fresh spanning tree check confirm the repair. VLAN 30 frames cross the trunk, the bundle shows both members in use and no new topology change storm follows the access port link events. The after action note assigns the cause appropriately: the refresh template omitted VLAN 30 from the allowed list and copied a static channel mode to one member. That written cause prevents the team from recording spanning tree as the culprit and repeating the template error at the next closet.

### Comparison

| Check | Healthy signal | Fault signal |
| --- | --- | --- |
| Trunk allowed VLANs | Affected VLAN listed on both ends | VLAN exists locally but not on uplink |
| EtherChannel summary | All members marked in use | Member marked suspended or waiting |
| RSTP role and state | Forwarding with intended root path | Discarding role on the only path |
| Native VLAN | Same value on both trunk ends | Untagged frames land in different VLANs |

:::warning Common pitfalls
- Checking the VLAN database and declaring the trunk healthy without reading allowed VLAN lists.
- Fixing one EtherChannel member and leaving the other member with mismatched trunk settings.
- Expecting LACP active to bundle with a statically configured on peer.
- Calling a discarding spanning tree port broken when it is blocking a redundant loop path by design.
- Testing IP reachability before confirming that VLAN frames can cross the uplink at all.
:::

:::exam-lens Exam focus
- Read trunk output for mode, native VLAN and allowed VLANs on both ends.
- Match LACP and PAgP modes and name suspended member causes.
- Name RSTP roles and states from show spanning tree output.
- Apply the troubleshooting order: link, trunk, bundle, spanning tree, then IP.
:::

:::predict After a maintenance window, one access switch reports rising FCS errors on a single uplink. The interface is up and traffic still passes, while a second port on the same switch is clean. Which next check best separates a physical-path fault from a general switch load issue?
Correlate the affected interface counters and link events with the far-end interface, optics or cable checks, and error timing. Errors isolated to that link support a path problem; broad utilization alone does not explain interface-specific FCS growth.
:::

```oca-lab
{
  "id": "encor31-link-evidence",
  "type": "branch",
  "title": "Ethernet uplink evidence decision",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "Only one uplink shows increasing FCS errors over the same five minutes. It stays up. Where should the investigation begin?",
      "choices": [
        {
          "label": "Treat isolated FCS growth on this link as physical-path evidence.",
          "outcome": "Matched interface counters show errors only on this link.",
          "verdict": "best",
          "explain": "Keep the change scoped to supported cable or optic checks and record before and after counters.",
          "next": "step2"
        },
        {
          "label": "Change routing policy because the link remains up.",
          "outcome": "The link still receives damaged frames.",
          "verdict": "avoid",
          "explain": "Changing a route does not repair errors detected on the Ethernet frame."
        }
      ]
    },
    "step2": {
      "prompt": "The far end reports receive errors after an unsupported optic was fitted. What should the technician do in the change window?",
      "choices": [
        {
          "label": "Record optical and error readings, correct the mismatched component, and verify the counter rate.",
          "outcome": "The far end reports receive errors and the replacement optic is unsupported.",
          "verdict": "best",
          "explain": "Correct the media mismatch through the approved window and confirm the error delta stops increasing."
        },
        {
          "label": "Replace all access switches to remove a possible load problem.",
          "outcome": "Working access switches are taken offline unnecessarily.",
          "verdict": "avoid",
          "explain": "The errors are confined to the link with the replacement optic. A fleet replacement would obscure the effect of correcting that component."
        }
      ]
    }
  }
}
```

## Summary

- 802.1Q trunks separate native VLAN, allowed list and encapsulation decisions.
- EtherChannel members must match settings and negotiation mode to bundle.
- RSTP uses root, designated, alternate and backup roles with fast handshakes.
- Spanning tree output distinguishes intended blocking from a real fault.
- Layer 2 checks precede gateway and routing conclusions in every ticket.
