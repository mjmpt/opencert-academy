---
id: jncis-l-3.1b
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-3.1]
lang: en
title: "Port security, MACsec, and storm control on Junos switches"
summary: "Configure port security with MAC limits and retention, describe MACsec link security, and apply storm control to bound broadcast traffic."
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
Security review finds three access layer gaps: a port that accepts unlimited MAC addresses, an uplink between buildings with no link encryption, and broadcast storms from a faulty network card. The engineer must limit learned MACs per port with a violation action, describe what MACsec does and does not protect, and set storm control thresholds that drop excess broadcast while sparing normal traffic.
:::

## What you need to know

### Core ideas for this ticket

**Port security and MAC limiting**: Junos limits learned MAC addresses per interface under switch-options interface-mac-limit, with a maximum count and a packet action such as drop-and-log or shutdown. Retention timers can expire learned entries, and static MACs can be pinned for known devices. Limit plus action plus retention form the port security set.

**Violation actions**: Shutdown disables the port on violation, making the event visible and manual to clear. Drop and protect variants discard offending frames while keeping the link up. Security policy decides which suits a classroom port versus a critical server port. Shutdown alarms; drop contains quietly.

**MACsec purpose**: MACsec encrypts and authenticates point to point Ethernet links using IEEE 802.1AE, protecting traffic between directly connected nodes from wiretapping and tampering. Keys come from static connectivity association keys or dynamic 802.1X derived keys, negotiated by MKA. MACsec protects the link hop, not end to end paths.

### How the pieces fit together

**MACsec overhead and placement**: MACsec adds tag and integrity bytes, so interface MTU must leave headroom, commonly 32 bytes of overhead to allow for. It applies per physical or logical link as supported, and both ends must configure matching connectivity associations. Both ends, matching keys, MTU checked first.

**Storm control**: Storm control under forwarding-options storm-control-profiles caps broadcast, multicast, or unknown unicast traffic as a percentage or rate per interface. Excess frames are dropped, bounding the damage from a faulty card or loop while normal traffic passes. Percentages bound floods; the profile attaches per interface.

**Applying profiles**: A storm control profile names the traffic types and levels, then interfaces reference the profile. Applying too low a level drops legitimate bursts, while too high a level barely protects. Start from measured baselines in show interfaces rates. Measure first, then profile, then attach.

### Reading output and choosing safely

Map each threat to one Junos home before configuring anything, because the three features live in three hierarchies. MAC flooding attacks the learning table, so the answer is a per port MAC limit under switch-options with a packet action for excess sources. A faulty network card or a loop attacks bandwidth with broadcast traffic, so the answer is a storm control profile under forwarding-options, sized from a measured baseline and bound per interface. Wiretapping on a building uplink attacks confidentiality on the wire, so the answer is MACsec on that link, with matching connectivity associations on both ends and MTU headroom for the tag. A limit set below phone plus PC counts breaks normal desks, a storm level set without a baseline drops legitimate bursts, and MACsec on only one end passes nothing. Measure first with interface statistics, then profile, then attach, then watch the counters that prove hits. Exam options deliberately offer the right feature in the wrong hierarchy, so name feature, hierarchy, and verification command as one answer.

Baseline measurement is the step most tickets skip and most exam scenarios punish. Run interface statistics during a normal busy period and note broadcast and unknown unicast rates per interface before choosing a storm percentage. A 20 percent profile that is generous on a quiet access port can be destructive on a trunk carrying legitimate multicast or discovery bursts. The same logic applies to MAC limits: inventory phone, PC, and any bridge behind the port before setting the count, because a phone presenting two MAC addresses is normal design, not an attack. MACsec baselines differ again: confirm both ends support the association mode, confirm key hierarchy expectations, and confirm MTU headroom with sized frames before production links carry the overhead. Measurement first converts three security features from slogans into sized controls.

Apply the distinctions in this order. Limit plus action plus retention form the port security set. Shutdown alarms; drop contains quietly. MACsec protects the link hop, not end to end paths. Both ends, matching keys, MTU checked first. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Limit one classroom port to three MAC addresses with drop-and-log on violation, create a broadcast storm profile at 20 percent, attach it to a server port, then read the interface counters.

```text
set switch-options interface ge-0/0/5.0 interface-mac-limit 3
set switch-options interface ge-0/0/5.0 interface-mac-limit packet-action drop-and-log
set forwarding-options storm-control-profiles campus-storm broadcast bandwidth-percentage 20
set interfaces ge-0/0/7 unit 0 family ethernet-switching storm-control campus-storm
show ethernet-switching interface ge-0/0/5.0
show interfaces ge-0/0/7 statistics
```

The switch-options statements cap ge-0/0/5.0 at three learned MAC addresses, enough for a phone, a PC, and a spare, and log and drop frames from any further source so a flooding tool cannot exhaust the table. The storm profile bounds broadcast traffic on ge-0/0/7 to 20 percent of link capacity, so a faulty card cannot consume the uplink even though it still passes ordinary traffic. MACsec for the building uplink is configured separately under the security macsec hierarchy with a connectivity association on each end, matching keys in static mode or 802.1X derived keys in dynamic mode, and the interface MTU must leave headroom for the MACsec tag and integrity check value. Verification reads the ethernet-switching interface view for limit hits and the interface statistics for storm drops. Exam options test those three locations as separate answers, so keep port security, MACsec, and storm control in separate buckets and name the hierarchy for each.

### Comparison

| Threat | Feature | Junos location |
|---|---|---|
| MAC flooding | Port security limit | ethernet-switching-options port-security |
| Wiretap on uplink | MACsec | security macsec connectivity-association |
| Broadcast storm | Storm control | storm-control-profiles |

:::warning Common pitfalls
- **Setting MAC limits below phone plus PC counts.** A phone bridge carries two MACs on one port by design.
- **Expecting MACsec to encrypt routed paths end to end.** Protection ends at each link hop.
- **Skipping the MTU check for MACsec.** Oversized frames drop silently on the secured link.
- **Setting storm levels without baselines.** Legitimate broadcast bursts then drop as false positives.
- **Using shutdown on server ports casually.** One violation then takes a production host offline.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Limit plus action plus retention form the port security set.
- Use the evidence field that proves the step you changed: MACsec protects the link hop, not end to end paths.
- Reject options that fix the wrong layer when the output points here: Both ends, matching keys, MTU checked first.
- Sequence observation, one change, commit, and fresh verification: Measure first, then profile, then attach.
:::

:::predict An access port reports a MAC limit violation immediately after a desk phone and its attached workstation return from a move; the learned table shows two expected addresses and one stale address from yesterday. Is the limit itself the leading fault?
The evidence points first to stale learned state or a port design that legitimately carries both phone and workstation MAC addresses. Compare the configured limit and violation action with the approved endpoint topology, then inspect current learned entries and aging behavior. Clear or age out the stale entry only through the supported operational process. Raise the limit only if the documented port role requires it; a blanket increase would hide unexpected devices.
:::

## Summary

- Port security and MAC limiting: Limit plus action plus retention form the port security set.
- Violation actions: Shutdown alarms; drop contains quietly.
- MACsec purpose: MACsec protects the link hop, not end to end paths.
- MACsec overhead and placement: Both ends, matching keys, MTU checked first.
- Storm control: Percentages bound floods; the profile attaches per interface.
- Applying profiles: Measure first, then profile, then attach.
