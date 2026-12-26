---
id: jncis-l-5.2
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-5.2]
lang: en
title: "Configuring, monitoring and troubleshooting OSPF"
summary: "Configure OSPF areas and interfaces in Junos, apply routing policy, and troubleshoot adjacencies and routes with OSPF operational commands."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/ospf/topics/topic-map/configuring-ospf-areas.html
    title: "Configuring OSPF Areas (Juniper Networks)"
    checked: 2026-12-10
    expect: ["OSPF Areas"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/ospf/topics/topic-map/ospf-overview.html
    title: "OSPF Overview (Juniper Networks)"
    checked: 2026-12-10
    expect: ["OSPF"]
  - url: https://www.rfc-editor.org/rfc/rfc2328
    title: "RFC 2328, OSPF Version 2 (IETF)"
    checked: 2026-12-10
    expect: ["OSPF Version 2"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A data centre migration adds a new OSPF area and two routers form neighbours but routes arrive with the wrong type and cost, while a third neighbour stays below Full. The engineer must configure areas and interfaces, apply an export policy for redistributed routes, and work the troubleshooting order from neighbour state to database to route to forwarding.
:::

## What you need to know

### Core ideas for this ticket

**Area and interface configuration**: OSPF is enabled per logical interface under protocols ospf area, with area ID, interface name, and optional priority, cost, authentication, and stub statements. Passive interfaces run OSPF logic without sending hellos, suited to loopbacks and stub LANs. The interface must carry an IP address in the expected subnet on both ends, because hello matching checks network mask on broadcast media. Area plus interface enables OSPF.

**Neighbour troubleshooting**: show ospf neighbor reports address, interface, state, ID, priority, and dead time expired counters. State and the stuck point localise the fault: hello mismatches stop at Init, MTU or option mismatches stall Exchange, and database faults stall Loading. Clearing and re reading the neighbour after one fix proves movement instead of repeating guesses. State names the failing packet step.

**Database and route checks**: show ospf database displays LSAs by type and area, with advertising router, sequence, and age. show route protocol ospf displays installed OSPF routes with type tags for intra area, inter area, and external paths. Comparing the two separates flooding faults from policy faults: absent LSA means flooding or area design, present LSA with absent route means policy or preference. LSA present plus route absent means policy.

### How the pieces fit together

**Cost and policy application**: Interface cost is set per interface under the area interface hierarchy, or auto calculated from bandwidth. Routing policy applies at redistribution export, at area boundaries for summarisation behaviour, and through import policies where supported. Metric type for external routes decides whether cost is comparable across redistribution points. Change cost deliberately, because SPF reacts area wide. Cost steers SPF; policy shapes redistribution.

**Authentication and options**: OSPF authentication types in Junos include none, simple, and MD5 based cryptographic authentication per area or interface. Hello and dead timers, network type, and area options such as stub must match between neighbours where the protocol requires it. Options mismatches in Database Description packets stall exchange at ExStart, which is why that state deserves an options check first. Mismatch below Full is often options.

**Monitoring commands**: The core set is show ospf neighbor, show ospf interface, show ospf database, show route protocol ospf, and show route forwarding-table for the installed entry. Traceoptions under protocols ospf log packet and state events during a window. Record the same five outputs before and after a fix so movement, not opinion, closes the ticket. Five commands cover neighbour to forwarding.

### Reading output and choosing safely

Troubleshoot OSPF from the wire toward the route, in that order, and each layer clears the next. Start at the interface: is OSPF enabled on the right logical interface and area, with matching subnet, hello and dead timers, area ID, and authentication type on both ends. Then read neighbour state: Down means hellos fail, Init means one way hello hearing, 2-Way off DR pairs is normal on broadcast segments, and ExStart or Loading names exchange faults such as MTU mismatch. Then compare databases: LSDB headers must agree per router and age, and a missing LSA type points at area type or DR problems. Only then read routes: intra area, inter area, and external routes carry different types and costs, and policy can change metric or preference at redistribution. Forwarding is the last proof. Changing timers or priorities before reading neighbour state destroys the evidence the exam expects you to use, because most OSPF scenarios are one mismatch in that first layer pair.

Apply the distinctions in this order. Area plus interface enables OSPF. State names the failing packet step. LSA present plus route absent means policy. Cost steers SPF; policy shapes redistribution. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Set the router ID, enable two interfaces in the backbone with an explicit cost on one, make the loopback passive, and export static routes through a policy, then read neighbours and databases.

```text
set routing-options router-id 192.0.2.1
set protocols ospf area 0.0.0.0 interface ge-0/0/0.0
set protocols ospf area 0.0.0.0 interface ge-0/0/1.0 cost 10
set protocols ospf area 0.0.0.0 interface lo0.0 passive
set policy-options policy-statement redistribute-static term statics from protocol static
set policy-options policy-statement redistribute-static term statics then accept
set protocols ospf export redistribute-static
show ospf neighbor
show ospf database
```

The explicit cost 10 on ge-0/0/1.0 overrides the bandwidth derived cost and steers SPF toward or away from this link area wide, so the ticket must record it as a design decision. The passive loopback participates as a prefix without hellos, which is correct for a router ID address. The export policy accepts only static protocol routes into OSPF, turning them into external LSAs at this ASBR; tighter terms would change which prefixes appear. Verification reads neighbour state first, database LSA types second, and OSPF routes third. A neighbour stuck in ExStart sends troubleshooting to MTU and options, not to policy. A full neighbour with missing external routes sends it to the export term. That mapping from state to layer is the exam method for every OSPF scenario in this domain.

### Comparison

| Layer | Command | Fault it proves |
|---|---|---|
| Interface | show ospf interface | Wrong area, passive, timers |
| Neighbour | show ospf neighbor | Hello or exchange stall |
| Database | show ospf database | Flooding or area type fault |
| Route | show route protocol ospf | Policy or cost fault |

:::warning Common pitfalls
- **Changing hello timers to fix an Init neighbour.** Area, mask, or authentication mismatch is the usual cause.
- **Calling 2-Way a fault on a broadcast segment.** Non DR pairs stop there by design.
- **Editing cost before reading SPF inputs.** One cost change moves paths for the whole area.
- **Redistributing without a restrictive export policy.** Every static route then floods as an external.
- **Proving OSPF with ping alone.** Neighbour, database, route, and forwarding each need their own read.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Area plus interface enables OSPF.
- Use the evidence field that proves the step you changed: LSA present plus route absent means policy.
- Reject options that fix the wrong layer when the output points here: Cost steers SPF; policy shapes redistribution.
- Sequence observation, one change, commit, and fresh verification: Five commands cover neighbour to forwarding.
:::

:::predict After a planned link change, the neighbor reaches Full and the LSDB contains the expected LSA, but the destination is absent from the forwarding table. What evidence should you collect before changing OSPF timers?
Read the route entry and its active or inactive reason, then compare the computed route and next hop with the forwarding-table entry. Full adjacency and an LSA establish database exchange, but they do not prove route selection or next-hop resolution. If the route is inactive because a competing route has better preference, changing Hello or dead timers cannot fix that selection result.
:::

```oca-lab
{
  "type": "branch",
  "id": "jncis-ent-5-2-ospf-area-triage",
  "title": "Restore OSPF area consistency safely",
  "prompt": "Follow the Hello and route evidence in order. Select a bounded correction and verify each resulting layer.",
  "start": "hello",
  "nodes": {
    "hello": {
      "prompt": "A point-to-point link is up, but no OSPF neighbor appears. The change record shows area 0.0.0.1 at one endpoint and area 0.0.0.2 at the other. What should happen first?",
      "choices": [
        {
          "label": "Align both interfaces to the area specified by the approved topology, then check for a neighbor and record its state.",
          "verdict": "best",
          "next": "install",
          "outcome": "The first mismatch is corrected at the OSPF interface level",
          "explain": "Area compatibility is required for Hello-based neighbour formation. The approved topology decides the intended area. Verify that a neighbour appears before investigating later database or route behavior."
        },
        {
          "label": "Increase the dead interval on both routers and wait for the next Hello cycle.",
          "verdict": "avoid",
          "outcome": "Timer tuning leaves the area mismatch in place",
          "explain": "The routers still disagree on area, so waiting longer cannot make their Hello parameters compatible. Keep the change narrow and correct the documented area assignment before evaluating timers."
        }
      ]
    },
    "install": {
      "prompt": "The neighbor is now Full and the expected LSA is visible, but the route is inactive due to an unresolved next hop. What evidence-led follow-up is appropriate?",
      "choices": [
        {
          "label": "Check route detail and next-hop resolution, then verify the resulting forwarding entry after correcting the underlying reachability if approved.",
          "verdict": "best",
          "outcome": "Database exchange and route installation are verified as separate steps",
          "explain": "Full state and the LSA confirm exchange. The inactive reason identifies next-hop resolution as the remaining dependency, so inspect that dependency before claiming service recovery."
        },
        {
          "label": "Reset the neighbor repeatedly until the route becomes active.",
          "verdict": "avoid",
          "outcome": "Repeated resets disrupt a healthy adjacency without addressing resolution",
          "explain": "The neighbor is already Full and the LSA is present. Repeated resets repeat successful synchronization but do not make an unresolved next hop reachable."
        }
      ]
    }
  }
}
```

## Summary

- Area and interface configuration: Area plus interface enables OSPF.
- Neighbour troubleshooting: State names the failing packet step.
- Database and route checks: LSA present plus route absent means policy.
- Cost and policy application: Cost steers SPF; policy shapes redistribution.
- Authentication and options: Mismatch below Full is often options.
- Monitoring commands: Five commands cover neighbour to forwarding.
