---
id: jncis-l-9.1
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-9.1]
lang: en
title: "High availability concepts: LAG, RTG, virtual chassis, VRRP and BFD"
summary: "Explain link aggregation, redundant trunk groups, virtual chassis, VRRP gateway redundancy, and BFD fast failure detection as distinct HA layers."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/interfaces-ethernet-switches/topics/topic-map/switches-interface-aggregated.html
    title: "Aggregated Ethernet Interfaces Overview (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Link Aggregation Group"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/multicast-l2/topics/topic-map/redundant-trunk-groups.html
    title: "Redundant Trunk Groups (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Redundant Trunk"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/virtual-chassis/index.html
    title: "Virtual Chassis User Guide for Switches (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Virtual Chassis"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/high-availability/topics/topic-map/vrrp-understanding.html
    title: "Understanding VRRP (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Virtual Router Redundancy Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc5880
    title: "RFC 5880, Bidirectional Forwarding Detection (IETF)"
    checked: 2026-12-10
    expect: ["Bidirectional Forwarding Detection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A campus access layer keeps losing gateway and uplink connectivity during single link and device failures, and the team must choose among LAG bundles, redundant trunk groups, virtual chassis stacking, VRRP for gateways, and BFD for fast detection. The ticket asks what each mechanism protects, at which layer it acts, and what it cannot do for the other layers.
:::

## What you need to know

### Core ideas for this ticket

**Link aggregation groups**: A LAG bundles physical Ethernet links into one logical ae interface, configured with aggregated devices and member interfaces ether-options. LACP, IEEE 802.3ad, negotiates membership dynamically with system ID and priority, or static bundles use no protocol. All members share speed and duplex, flows hash across members, and one member failure removes capacity without dropping the logical interface. MC-LAG extends the pattern across two chassis with ICCP coordination. LAG protects links; LACP negotiates members.

**Redundant trunk groups**: An RTG on EX switches pairs a primary trunk and a secondary trunk between the same switches. When the primary fails, the secondary takes over and inherits known MAC locations, avoiding relearn floods on first traffic. Junos documentation describes the legacy takeover as automatic after about one minute, so RTG is a simple topology tool, slower than LACP bundling or RSTP alternates for the same failure. RTG swaps trunks; takeover is slower than LAG.

**Virtual chassis**: A Virtual Chassis interconnects member switches over Virtual Chassis ports into one logical managed switch, with a master Routing Engine, a backup, and linecard members. Interfaces appear chassis wide for configuration, LAG members can span members, and the control protocol VCCP maintains the fabric. Mastership loss still promotes the backup, and features such as NSR require the dual Routing Engine Virtual Chassis pattern on EX platforms. VC presents many switches as one logical switch.

### How the pieces fit together

**VRRP**: VRRP elects a master router per virtual router group for a virtual IP gateway address and a virtual MAC. Priority decides mastership, highest wins with default 100, preempt lets a recovered higher priority router reclaim the master role, and advertisement timers detect master failure. Backup routers track interfaces with priority cost adjustments so a failed uplink demotes a master that can no longer forward well. Hosts see one gateway throughout. VRRP hands the gateway between routers.

**BFD**: Bidirectional Forwarding Detection, RFC 5880, exchanges small control packets between neighbours at negotiated transmit and receive intervals, with detection time equal to interval times multiplier. Routing protocols bind BFD sessions to adjacencies and react in hundreds of milliseconds on failure instead of waiting for hello expiry. BFD does not forward traffic and does not replace protocols; it makes their failure detection faster. Authentication protects multihop sessions where spoofing matters. BFD detects failure fast; protocols react.

**Layer discipline**: Each mechanism owns one failure layer: LAG owns member links, RTG owns trunk pairs, Virtual Chassis owns member devices, VRRP owns gateway mastership, BFD owns neighbour liveness timing. Combining mechanisms is normal, for example LAG members inside a Virtual Chassis with VRRP on IRB interfaces and BFD on routed adjacencies. Overlap without layer intent creates competing timers and confusing tickets. One failure, one mechanism, one layer.

### Reading output and choosing safely

Assign each failure to exactly one mechanism and the design stops overlapping. A single physical link failure inside a bundle is a LAG problem: member links share one logical ae interface, LACP negotiates membership, and traffic rehashes over surviving members without any routing change. A trunk failure between access and distribution on EX switches without bundling is an RTG problem: the secondary trunk takes over the primary MAC locations after the RTG switch over, commonly documented as about a minute for legacy behaviour, which is slower than LACP and suited to simple access designs. A whole switch failure is a virtual chassis problem: members operate as one logical switch with a routing engine pair, so uplinks and ports on surviving members keep forwarding. A gateway failure is a VRRP problem: hosts keep one virtual gateway address while master and backup routers hand over mastership by priority and preempt rules. Detection speed across all of them is a BFD problem: sessions at millisecond to second intervals signal routing protocols to reconverge far faster than hello timers. In the ticket, name failure layer, mechanism, and detection trigger in one line per scenario. Exam options offer a correct mechanism at the wrong layer, so layer discipline is the answer skill.

Apply the distinctions in this order. LAG protects links; LACP negotiates members. RTG swaps trunks; takeover is slower than LAG. VC presents many switches as one logical switch. VRRP hands the gateway between routers. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Create link aggregation group ae0 with LACP, bind two member links, configure the bundle as a trunk, then read bundle and LACP state.

```text
set interfaces ae0 aggregated-ether-options lacp administrative-key 1
set interfaces ge-0/0/0 ether-options 802.3ad ae0
set interfaces ge-0/0/1 ether-options 802.3ad ae0
set interfaces ae0 unit 0 family ethernet-switching interface-mode trunk
show interfaces ae0
show lacp interfaces
```

The ae0 interface is the logical link every VLAN and routing statement references, while ge-0/0/0 and ge-0/0/1 are only members. Administrative key matching on both ends with the same speed members lets LACP form the bundle, and show lacp interfaces proves negotiated state per member. A member failure rehashes flows over the survivor with no Layer 3 event, which is the capacity and resilience benefit in the ticket. RTG, Virtual Chassis, VRRP, and BFD layer beside this bundle rather than replace it: RTG where trunks cannot bundle, Virtual Chassis where members span devices, VRRP on the IRB gateway addresses, BFD on routed adjacencies. Verification reads bundle state, member state, and trunk VLAN list as three separate proofs. Exam options test that layering directly by offering VRRP to fix a bundle member fault or LACP to fix a gateway fault.

### Comparison

| Mechanism | Protects against | Detection |
|---|---|---|
| LAG with LACP | Member link failure | LACP and link state |
| RTG | Primary trunk failure | Link down on primary |
| Virtual Chassis | Member switch failure | VCCP and mastership |
| VRRP | Gateway router failure | Advertisements stop |
| BFD | Neighbour failure | Missed control packets |

:::warning Common pitfalls
- **Bundling links of different speeds.** LACP membership then refuses or degrades the bundle.
- **Using RTG where LAG fits.** Takeover speed and capacity differ by design.
- **Expecting VRRP to protect routed uplinks.** VRRP protects the host gateway role only.
- **Running BFD with mismatched intervals.** Detection time is interval times multiplier on both ends.
- **Configuring LAG on one side only.** Static versus LACP mismatch leaves members suspended.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: LAG protects links; LACP negotiates members.
- Use the evidence field that proves the step you changed: VC presents many switches as one logical switch.
- Reject options that fix the wrong layer when the output points here: VRRP hands the gateway between routers.
- Sequence observation, one change, commit, and fresh verification: One failure, one mechanism, one layer.
:::

## Summary

- Link aggregation groups: LAG protects links; LACP negotiates members.
- Redundant trunk groups: RTG swaps trunks; takeover is slower than LAG.
- Virtual chassis: VC presents many switches as one logical switch.
- VRRP: VRRP hands the gateway between routers.
- BFD: BFD detects failure fast; protocols react.
- Layer discipline: One failure, one mechanism, one layer.

:::predict A campus switch reports ae2 up, but LACP shows one member collecting and distributing while the other is detached. Hosts also report intermittent gateway loss. What is proved, what remains unproved, and which layer should be checked before changing VRRP priority?
The logical bundle is up, but both members are not proven active. Check member speed, physical state, and LACP partner/key agreement first. Then inspect VRRP master and tracking state. Changing priority cannot repair a detached LAG member or demonstrate that the gateway path is healthy.
:::
