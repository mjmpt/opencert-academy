---
id: jncis-l-9.2
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-9.2]
lang: en
title: "Configuring and troubleshooting high availability features"
summary: "Configure and verify LAG, RTG, virtual chassis, VRRP, graceful mechanisms, BFD, and in-service upgrade readiness in Junos."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/interfaces-ethernet-switches/topics/topic-map/switches-interface-aggregated.html
    title: "Aggregated Ethernet Interfaces Overview (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Link Aggregation Group"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/virtual-chassis/index.html
    title: "Virtual Chassis User Guide for Switches (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Virtual Chassis"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/high-availability/topics/topic-map/vrrp-understanding.html
    title: "Understanding VRRP (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Virtual Router Redundancy Protocol"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/high-availability/topics/topic-map/gres-understanding.html
    title: "Understanding Graceful Routing Switchover (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Graceful Routing Switchover"]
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
The campus HA design enters its change window: bundle uplinks with LACP, promote a Virtual Chassis pair, hand host gateways to VRRP, enable BFD on routed links, and prove GRES with NSR readiness before the next software upgrade. The engineer must configure and verify each layer in dependency order and leave evidence a reviewer can audit.
:::

## What you need to know

### Core ideas for this ticket

**LAG and RTG configuration**: LAG configuration creates the ae interface, LACP options, and member ether-options 802.3ad statements, then applies VLAN or routed configuration on the ae logical interface. RTG configuration on EX switches defines trunk groups with primary and secondary interfaces under ethernet-switching-options redundant trunk group in non ELS style guidance, or the documented ELS equivalent for the platform. Verify bundle members, negotiated state, and trunk carry lists separately. Bundle first, carry list second.

**Virtual chassis verification**: show virtual-chassis reports member roles, mastership, and VCP state. Request commands manage ports and membership during formation. Configuration appears chassis wide, so a port name includes member slot on EX platforms. Backup Routing Engine presence in a Virtual Chassis enables GRES, NSR, NSB, and NSSU patterns that standalone single engine switches cannot offer. Roles and VCPs prove the logical chassis.

**VRRP configuration**: VRRP configures per interface address under family inet address with vrrp-group, virtual-address, priority, preempt, and tracking options. Master election uses priority, highest wins. Tracked interface failure lowers effective priority by priority-cost so a impaired router yields mastership. show vrrp detail and show vrrp statistics prove mastership, state transitions, and advertisement health per group. Priority, preempt, tracking prove mastership.

### How the pieces fit together

**Graceful mechanisms configuration**: GRES enables under chassis redundancy graceful-switchover. NSR enables under routing-options nonstop-routing. NSB enables under protocols nsb on switches. Graceful restart enables per protocol only where NSR is absent. show system switchover reports readiness per Routing Engine. ISSU or NSSU procedures then follow vendor upgrade sequencing with compatibility checks and LAG member placement across line cards. GRES prerequisite, then NSR or NSB.

**BFD configuration**: BFD sessions configure under protocols bfd session with peer address, interval minimum transmit and receive, and multiplier statements, or bind at interface and protocol levels as the design requires. Detection time equals interval multiplied by multiplier, negotiated to the slower side. show bfd session detail proves state, intervals, and discriminator values per neighbour before routing protocol reactions are claimed. Intervals negotiated, state up, then react.

**Troubleshooting order**: The order is links and LACP, chassis fabric and mastership, gateway mastership, BFD sessions, protocol adjacencies, then switchover readiness. Each layer has one primary command and one logged state word. Changing timers or priorities before reading the layer beneath destroys evidence. Upgrade windows add pre checks for ISSU compatibility and backup synchronisation before any package installs. Detection upward, one proof per layer.

### Reading output and choosing safely

Verify HA in dependency order, from detection upward, because each layer assumes the one beneath it. Member links and LACP negotiation come first: bundle state and suspended members explain half of all LAG tickets. Virtual Chassis fabric and mastership come next, because port and LAG configuration assumes a stable logical chassis. VRRP mastership and tracking come after routed interfaces exist, proved by master election, virtual MAC ownership, and advertisement flow. BFD sessions come next, proved by negotiated intervals and up state per neighbour, before any routing protocol timer claim. GRES and NSR readiness close the window: switchover state fields must show the backup synchronised before upgrade procedures begin, and graceful restart per protocol must be absent where NSR applies. A failure at any layer invalidates proofs above it, which is why tickets that start at end to end ping waste windows. Record one command output per layer in the ticket: lacp interfaces, virtual chassis status, vrrp detail, bfd session, and system switchover. Exam scenarios present exactly those five layers with one fault planted, and the order above finds it without guessing.

Apply the distinctions in this order. Bundle first, carry list second. Roles and VCPs prove the logical chassis. Priority, preempt, tracking prove mastership. GRES prerequisite, then NSR or NSB. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Bundle two members with active LACP, configure a VRRP gateway group with priority 150 on the IRB style routed interface, enable GRES and nonstop routing, then read LACP, VRRP, and switchover state.

```text
set interfaces ae0 aggregated-ether-options lacp active
set interfaces ge-0/0/0 ether-options 802.3ad ae0
set interfaces ge-0/0/1 ether-options 802.3ad ae0
set interfaces ge-0/0/2 unit 0 family inet address 192.0.2.1/24 vrrp-group 10 virtual-address 192.0.2.254
set interfaces ge-0/0/2 unit 0 family inet address 192.0.2.1/24 vrrp-group 10 priority 150
set chassis redundancy graceful-switchover
set routing-options nonstop-routing
show lacp interfaces
show vrrp detail
show system switchover
```

Active LACP on ae0 lets this side propose the bundle while the far side agrees key and speed, and show lacp interfaces proves each member negotiated instead of suspended. The VRRP group statement set attaches virtual address 192.0.2.254 and priority 150 to the existing interface address, so this router should win mastership at startup with preempt behaviour by policy, and show vrrp detail proves the state word and virtual MAC owner. GRES plus nonstop-routing then report readiness in show system switchover for the backup Routing Engine. BFD sessions on routed adjacencies follow the same proof pattern with negotiated intervals in show bfd session detail. Virtual Chassis status proves mastership beneath all of it on stacked designs. In the ticket, present the five layer outputs in dependency order. Exam scenarios plant one fault in one layer and offer fixes from other layers as distractors, so the layered read is the scoring skill.

### Comparison

| Layer | Primary command | Healthy word |
|---|---|---|
| LAG | show lacp interfaces | Synchronization negotiated |
| Virtual Chassis | show virtual-chassis | Master and backup roles stable |
| VRRP | show vrrp detail | Master with virtual MAC |
| BFD | show bfd session | Session up, intervals agreed |
| Switchover | show system switchover | GRES and NSR ready |

:::warning Common pitfalls
- **Proving HA with end to end ping only.** Each layer needs its own state word.
- **Bundling before checking member speed and key match.** Suspended members explain most LAG tickets.
- **Setting VRRP priority without tracking impaired uplinks.** A master with a dead uplink keeps the gateway.
- **Assuming GRES ready means NSR ready.** Read both fields in switchover output.
- **Running ISSU before readiness checks.** Backup synchronisation faults then surface mid upgrade.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Bundle first, carry list second.
- Use the evidence field that proves the step you changed: Priority, preempt, tracking prove mastership.
- Reject options that fix the wrong layer when the output points here: GRES prerequisite, then NSR or NSB.
- Sequence observation, one change, commit, and fresh verification: Detection upward, one proof per layer.
:::

## Summary

- LAG and RTG configuration: Bundle first, carry list second.
- Virtual chassis verification: Roles and VCPs prove the logical chassis.
- VRRP configuration: Priority, preempt, tracking prove mastership.
- Graceful mechanisms configuration: GRES prerequisite, then NSR or NSB.
- BFD configuration: Intervals negotiated, state up, then react.
- Troubleshooting order: Detection upward, one proof per layer.

:::predict In a change review, show lacp interfaces reports ae3 synchronized, show vrrp detail reports the local router master, and show system switchover reports NSR not ready. The upgrade checklist requires redundant control-plane readiness. Which result blocks the upgrade, and why do the first two not clear it?
NSR not ready blocks the upgrade prerequisite. LACP synchronization proves member negotiation, and VRRP master proves gateway election, but neither proves backup Routing Engine protocol-state synchronization. Record the failed switchover readiness check and resolve that layer before the software change.
:::
