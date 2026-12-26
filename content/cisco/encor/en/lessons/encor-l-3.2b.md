---
id: encor-l-3.2b
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-3.2]
lang: en
title: "OSPF areas, summarization, filtering, eBGP and policy based routing"
summary: "OSPF areas meet at the backbone and border routers exchange summaries. Area range summarization suppresses component detail beyond a boundary. Filtering blocks prefixes while summarization replaces them with aggregates. Direct eBGP combines TCP adjacency, prefix origination and provider policy. PBR selects a next hop from packet fields before the normal routing lookup."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2328.txt
    title: "RFC 2328, OSPF Version 2 (IETF)"
    checked: 2026-12-10
    expect: ["OSPF Version 2"]
  - url: https://www.rfc-editor.org/rfc/rfc4271.txt
    title: "RFC 4271, A Border Gateway Protocol 4 (IETF)"
    checked: 2026-12-10
    expect: ["Border Gateway Protocol 4"]
  - url: https://www.rfc-editor.org/rfc/rfc1997.txt
    title: "RFC 1997, BGP Communities (IETF)"
    checked: 2026-12-10
    expect: ["BGP Communities"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A plant network grows from one OSPF area into five areas, and route tables at the core begin to carry every branch subnet from every other branch. At the same time the border team adds a directly connected eBGP session to a provider and experiments with policy based routing for a legacy application. The engineer must configure multiple normal areas, summarize inside the design, filter what should not propagate, verify an eBGP adjacency between connected neighbors and describe where policy based routing changes forwarding decisions.
:::

## What you need to know

### Multiple normal areas and the backbone rule

OSPF divides a domain into areas that meet at a backbone area, area 0. Routers internal to one nonzero area connect through area border routers to the backbone, and inter area traffic travels through that hierarchy. Normal areas flood full link state advertisements inside the area, while summaries cross borders. The exam configuration pattern enables OSPFv2 for IPv4 or OSPFv3 for IPv6, assigns interfaces to areas by network statements or interface commands and verifies adjacency state Full on each link. The backbone rule explains several symptoms: two routers in different nonzero areas with no border router between them cannot exchange inter area routes directly, and a missing backbone connection partitions the domain even when local adjacencies look healthy. Stub and totally stubby options alter external and inter area information for leaf areas, but the objective wording says multiple normal areas, so students should not reach for stub behavior as the default answer. The design task is hierarchy with summaries at borders, not maximal suppression. Verification reads area ID per interface, neighbor state, database scope and route source types to confirm that the intended hierarchy exists rather than a flat accidental design

### Summarization and filtering control propagation

Route summarization replaces many branch prefixes with one aggregate at an area border router or autonomous system border. OSPF area range summarization advertises the aggregate into other areas while suppressing component routes beyond that boundary. Filtering with distribute lists or prefix lists can deny selected routes from installation or advertisement, depending on placement and direction. The operational difference matters: summarization creates a designed aggregate with a metric and a discard route to null, while filtering simply blocks information and can create holes when a component route is blocked without an aggregate to replace it. Exam stems signal summarization by asking which prefix should appear at the core after five branch subnets are combined. Filtering stems signal a forbidden prefix that must not enter a table at all. Both mechanisms need a verification step that reads the receiving router table, because a summary configured on the wrong router or in the wrong direction leaves the original detail in place. The design habit is to name the boundary, the aggregate, the components suppressed beyond that boundary and the routers that must never see detail. That statement is testable in output and prevents accidental black holes

### eBGP between directly connected neighbors

Border Gateway Protocol exchanges reachability between autonomous systems. An eBGP session between directly connected neighbors uses TCP port 179, exchanges open messages with autonomous system numbers, negotiates hold timers and then advertises network layer reachability information. The exam scope limits the task to directly connected neighbors, which removes the need for multihop configuration in the basic pattern. The IOS XE verification rhythm is neighbor state Established, advertised prefixes in the BGP table and best path selection toward the provider next hop. Policy enters through route maps and prefix lists that decide which customer prefixes may be advertised to the provider and which provider routes may enter the enterprise. Communities can mark routes for provider treatment, although the objective stays descriptive for community policy beyond recognition. The classic faults are mismatched autonomous system expectations, missing network statements or redistribution for local prefixes, prefix lists that deny everything and next hop reachability failures in the underlay. A provider session that establishes but advertises nothing usually has a policy or origination fault. A session stuck in Active usually has a reachability or port fault. Those distinctions follow from TCP first, BGP second, policy third

### Policy based routing changes the lookup

Policy based routing, PBR, adds a route map decision before or instead of the normal destination based lookup. A match clause selects packets by source, destination, DSCP, protocol or interface and a set clause chooses the next hop, exit interface, default neighbor or DSCP value. The objective asks students to describe PBR, so the exam expectation is mechanism and placement recognition rather than a full design exercise. The key contrast is that PBR can forward identical destinations through different paths based on source or packet marking, which the routing table alone cannot express. That power creates the main risk: a PBR policy that sends traffic toward a next hop unreachable in the normal table, or that loops packets back through the same device, must be guarded by reachability checks and a clear permit sequence. Verification uses route map counters and debug style evidence sparingly, plus end to end tests from a matching source. A stem that describes application specific path selection at one router points toward PBR. A stem that describes domain wide prefix exchange points toward a routing protocol or BGP policy

## How it works in practice

Area 20 summarizes four branch networks at its border router, the provider eBGP session runs from the edge router and one legacy application uses PBR toward a secondary next hop. The fragments below show the configuration evidence for each mechanism.

```text
ABR1(config-router)# network 10.20.0.0 0.0.255.255 area 20
ABR1(config-router)# area 20 range 10.20.0.0 255.255.0.0
EDGE1(config-router)# router bgp 65001
EDGE1(config-router-af)# neighbor 198.51.100.1 remote-as 64496
EDGE1(config-router-af)# neighbor 198.51.100.1 activate
EDGE1(config-router-af)# network 10.60.0.0 mask 255.255.255.0
EDGE1(config)# route-map LEGACY-PBR permit 10
EDGE1(config-route-map)# match ip address 110
EDGE1(config-route-map)# set ip next-hop 10.70.0.2
EDGE1# show ip bgp summary | include 198.51.100.1
198.51.100.1 4 65001 64496 12 3 0 0 5 00:41:22 12
```

Each output line answers a different layer of the scenario. The OSPF network statement and area range show that branch networks belong to area 20 and that only the /16 aggregate should cross the border. The BGP summary line shows a session with 12 received prefixes and 5 advertised prefixes, which proves adjacency and policy in one glance. The route map fragment shows the legacy application match and the explicit next hop, so PBR behavior can be tested from the matching source without disturbing destination based routing for other traffic. A single ticket can therefore be decomposed into area, BGP and PBR checks instead of one vague routing complaint.

Validation during the change window reads receiving tables rather than originating intentions. The core router shows the area 20 aggregate and not the four component /24 networks. The provider session shows the enterprise /24 advertised after the network statement and prefix policy align. The legacy host test increments the PBR route map counter and follows the secondary next hop, while a nonmatching host follows the normal routing table. Recording those three proofs in the ticket closes the scenario with evidence at the exact boundary each mechanism was supposed to control.

### Comparison

| Mechanism | Controls | Verification evidence |
| --- | --- | --- |
| OSPF area range | Aggregate advertised across an area border | Core table shows summary, not components |
| Prefix filtering | Selected prefixes denied at a boundary | Forbidden prefix absent from receiving table |
| eBGP session | Inter autonomous system prefix exchange | Neighbor Established with prefix counts |
| Policy based routing | Per packet next hop by match clause | Route map counter increments for matching source |

:::warning Common pitfalls
- Placing two nonzero OSPF areas adjacent with no backbone path and expecting direct inter area routes.
- Filtering a component prefix without creating the intended summary, leaving a reachability hole.
- Debugging BGP policy for a session stuck in Active when TCP reachability is the first fault.
- Advertising a summary range that is broader than the allocated branch block.
- Applying PBR without checking that the chosen next hop is reachable in the forwarding table.
:::

:::exam-lens Exam focus
- Configure and verify OSPFv2 or OSPFv3 interfaces in multiple normal areas with backbone transit.
- Summarize at area borders and filter selected prefixes with receiving table proof.
- Verify directly connected eBGP adjacency, advertised prefixes and prefix policy.
- Describe PBR match and set actions as an override to destination based forwarding.
:::

:::predict A route disappears from one region after a policy update. The prefix is still present in the originating BGP table, but the receiving router has no usable path. Which evidence distinguishes policy filtering from transport failure?
Check the BGP session state and received route details, then inspect the inbound policy and route attributes for that prefix. An established session with the prefix absent after policy processing supports filtering; a down session points to transport or neighbor reachability.
:::

## Summary

- OSPF areas meet at the backbone and border routers exchange summaries.
- Area range summarization suppresses component detail beyond a boundary.
- Filtering blocks prefixes while summarization replaces them with aggregates.
- Direct eBGP combines TCP adjacency, prefix origination and provider policy.
- PBR selects a next hop from packet fields before the normal routing lookup.
