---
id: jncis-l-5.1
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-5.1]
lang: en
title: "OSPF concepts: link-state database, packets, router ID, adjacencies and DR election"
summary: "Explain the OSPF link-state database, packet types, router ID selection, adjacency building, and designated router election on broadcast networks."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/ospf/topics/topic-map/configuring-ospf-areas.html
    title: "Configuring OSPF Areas (Juniper Networks)"
    checked: 2026-12-10
    expect: ["OSPF Areas"]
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
Two new routers come up with OSPF enabled but never exchange routes, and a third router on the same broadcast segment keeps becoming designated router after every reload. The ticket asks the engineer to explain what each OSPF packet does, how neighbours progress to full adjacency, how the router ID is chosen, and how DR and BDR election is actually decided on a multiaccess segment.
:::

## What you need to know

### Core ideas for this ticket

**Link-state database**: Every OSPF router in an area maintains the same link-state database built from flooded LSAs. Each LSA describes links, prefixes, or router properties, and sequence numbers, ages, and checksums decide freshness. SPF runs over the local database copy, so two routers seeing different databases compute different trees from identical configuration. Same area, same LSDB, same tree.

**Packet types**: OSPF uses five packet types: Hello for discovery and keepalive, Database Description for header exchange, Link State Request for pulls, Link State Update for flooding, and Link State Acknowledgment for confirmation. All ride IP protocol 89, to multicast 224.0.0.5 for all SPF routers or 224.0.0.6 for DR and BDR. Knowing which packet stalls tells you which adjacency state the neighbour is stuck in. Hello discovers; the other four synchronise databases.

**Router ID**: The router ID is a 32 bit value written as an IPv4 address. Junos uses the configured routing-options router-id first, then the highest loopback address, then the highest IP address among active interfaces. The ID is stable per router, appears as the advertising router in its LSAs, and breaks ties in DR election. Changing it requires restarting OSPF adjacencies to renumber originated LSAs cleanly. Configured, then loopback, then interface address.

### How the pieces fit together

**Adjacency building**: Neighbour discovery becomes an adjacency only where the design needs database exchange: on broadcast and point to point segments, not toward every neighbour on NBMA style networks. States progress from Init through 2-Way, ExStart, Exchange, Loading, and Full. A neighbour stuck below Full is exchanging nothing useful, and the stuck state names the failing step. 2-Way is talk; Full is database sync.

**DR and BDR election**: On broadcast and NBMA segments, routers elect a designated router and a backup. Election uses interface priority first, highest wins with default 128, then router ID, highest wins. Priority zero routers never become DR or BDR. The DR forms adjacencies with every router and floods network LSAs, cutting the adjacency mesh from quadratic to linear. Priority first, router ID second, zero excluded.

**Flooding and ageing**: LSAs flood area wide, are acknowledged, and are reflooded before the 3600 second max age. A router also refloods its own LSAs on change. Stale information ages out, which is why databases converge after changes without operator action. Sequence number and checksum comparisons protect against old copies winning during reconvergence. Age forces refresh; sequence decides freshness.

### Reading output and choosing safely

Build the adjacency in packet order and the neighbour state machine explains itself. OSPF runs over IP protocol 89 with no setup handshake of its own: Hello packets discover neighbours and keep the adjacency alive. Once hellos match area, timers, and authentication, neighbours move through exstart and exchange phases using Database Description packets to compare link-state headers without sending whole LSAs. Link State Request packets pull the missing LSAs, Link State Update packets flood them, and Link State Acknowledgment packets confirm receipt. The link-state database on every router in the area must converge to the same contents before the SPF tree agrees, and mismatched LSDBs are the classic cause of routes that exist on one router and vanish on another. Router ID has no negotiation: each router picks its own by configured router-id, then the highest loopback address, then the highest active interface address, and a stable ID matters because it names the router in every LSA it originates and breaks DR ties. DR election then runs on the broadcast segment only, by priority first and router ID second, with priority zero meaning ineligible. In the ticket, capture neighbour state and the exchange stall point before changing any timer.

Apply the distinctions in this order. Same area, same LSDB, same tree. Hello discovers; the other four synchronise databases. Configured, then loopback, then interface address. 2-Way is talk; Full is database sync. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Set a stable router ID, place the interface in area 0.0.0.1 with DR priority 200, then read neighbours, interfaces, and the database headers.

```text
set routing-options router-id 192.0.2.1
set protocols ospf area 0.0.0.1 interface ge-0/0/1.0
set protocols ospf area 0.0.0.1 interface ge-0/0/1.0 priority 200
show ospf neighbor
show ospf interface
show ospf database
```

The configured router-id 192.0.2.1 ends loopback guessing and gives every LSA a stable origin name. The interface joins area 0.0.0.1, and priority 200 makes this router the likely DR on its broadcast segment against default 128 neighbours. show ospf neighbor reports state per neighbour: Full is the only state that carries database exchange, 2-Way on a broadcast segment means DR election excluded this pair, and ExStart or Exchange means MTU, mismatch in authentication, or a stuck exchange. show ospf database lists LSA type, advertising router, sequence, and age, which is the direct evidence for LSDB agreement. In the ticket, quote neighbour state, DR and BDR addresses, and one database header per router. Exam scenarios name a stuck state and expect the packet that belongs to that state, so learn the five packets as a sequence tied to the state machine.

### Comparison

| Packet | Job | Stall symptom |
|---|---|---|
| Hello | Discovery and keepalive | Neighbour never appears |
| Database Description | Header exchange | Stuck in ExStart or Exchange |
| Link State Request | Pull missing LSAs | Stuck in Loading |
| Link State Update | Flood LSAs | Routes missing across area |

:::warning Common pitfalls
- **Expecting adjacencies to reach Full with every neighbour.** On broadcast segments non DR pairs stop at 2-Way by design.
- **Blaming DR election for a stuck Exchange.** That state is a database exchange problem, not an election problem.
- **Letting router IDs float on interface addresses.** An interface flap then renumbers the router and churns LSAs.
- **Setting DR priority without checking router ID ties.** Equal priorities fall back to router ID.
- **Reading routes to prove synchronisation.** Compare database headers router by router instead.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Same area, same LSDB, same tree.
- Use the evidence field that proves the step you changed: Configured, then loopback, then interface address.
- Reject options that fix the wrong layer when the output points here: 2-Way is talk; Full is database sync.
- Sequence observation, one change, commit, and fresh verification: Age forces refresh; sequence decides freshness.
:::

:::predict A router receives the expected OSPF Hellos on a broadcast VLAN. The peer is 2-Way, while the elected DR and BDR are Full with this router. Is the 2-Way state evidence of a failed adjacency?
No. On a broadcast segment, two routers that are both DROther form 2-Way state with each other by design. They form Full adjacencies with the DR and BDR, which exchange the LSDB on their behalf. Verify the local DR and BDR roles and confirm Full state to those routers before treating the state as a fault. A missing neighbour entirely would point earlier in the Hello checks.
:::

```oca-lab
{
  "type": "branch",
  "id": "jncis-ent-5-1-ospf-broadcast-state",
  "title": "Triage OSPF broadcast adjacency evidence",
  "prompt": "Use the recorded neighbor roles and packet evidence to choose the next read-only check, then resolve the route symptom.",
  "start": "roles",
  "nodes": {
    "roles": {
      "prompt": "On VLAN 40, router A is DROther and router B is DROther. Both are Full with DR 192.0.2.10 and BDR 192.0.2.11, but A and B show 2-Way with each other. What should the operator record?",
      "choices": [
        {
          "label": "Record expected DROther-to-DROther 2-Way state and verify Full adjacency to the DR and BDR.",
          "next": "route",
          "verdict": "best",
          "outcome": "The broadcast adjacency pattern matches the elected roles",
          "explain": "On a broadcast network, DROther routers need not form Full adjacency with one another. Their Full sessions with the DR and BDR provide the database exchange path. The observed roles and states agree, so proceed to the actual route symptom."
        },
        {
          "label": "Raise router A priority and clear all adjacencies so A becomes DR.",
          "verdict": "avoid",
          "outcome": "An unnecessary role change adds churn without fixing evidence",
          "explain": "The recorded Full sessions to the existing DR and BDR show the expected database relationships. Changing priority does not improve a healthy DROther pattern and would trigger an avoidable election and adjacency reset."
        }
      ]
    },
    "route": {
      "prompt": "The destination LSA is present and the neighbor to the DR is Full, but the route is inactive because a static route has better preference. What is the next safe action?",
      "choices": [
        {
          "label": "Change OSPF dead interval so the LSA is refreshed sooner.",
          "verdict": "avoid",
          "outcome": "A healthy adjacency timer is being changed for a route selection issue",
          "explain": "The LSA is already present and the adjacency is Full. Timer changes do not override route preference, so first assess the intended static route and routing policy under the change procedure."
        },
        {
          "label": "Review the static route ownership and route preference with the service owner, then verify the selected route and forwarding entry after an approved change.",
          "verdict": "best",
          "outcome": "The route selection cause is addressed at its owning layer",
          "explain": "The inactive reason identifies a competing route, not a database synchronization fault. Confirm which path the service design requires, make only the approved route selection change, and verify both active route and forwarding entry."
        }
      ]
    }
  }
}
```

## Summary

- Link-state database: Same area, same LSDB, same tree.
- Packet types: Hello discovers; the other four synchronise databases.
- Router ID: Configured, then loopback, then interface address.
- Adjacency building: 2-Way is talk; Full is database sync.
- DR and BDR election: Priority first, router ID second, zero excluded.
- Flooding and ageing: Age forces refresh; sequence decides freshness.
