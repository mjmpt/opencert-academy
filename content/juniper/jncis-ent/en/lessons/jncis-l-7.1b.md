---
id: jncis-l-7.1b
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-7.1]
lang: en
title: "BGP path selection and the attributes that drive it"
summary: "Walk the BGP best path algorithm in order: weight and local preference, AS path length, origin, MED, EBGP over IBGP, IGP metric, and oldest route."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/bgp/topics/topic-map/bgp-peering-sessions.html
    title: "BGP Peering Sessions (Juniper Networks)"
    checked: 2026-12-10
    expect: ["BGP Peering Sessions"]
  - url: https://www.rfc-editor.org/rfc/rfc4271
    title: "RFC 4271, A Border Gateway Protocol 4 (IETF)"
    checked: 2026-12-10
    expect: ["Border Gateway Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Two provider links advertise the same prefixes and traffic keeps leaving through the expensive link despite a shorter AS path on the preferred link, while a third path with a low MED loses unexpectedly. The engineer must walk the best path algorithm step by step for the received routes and show which attribute actually decided each prefix.
:::

## What you need to know

### Core ideas for this ticket

**Local preference**: LOCAL_PREF is an optional transitive attribute inside one AS, higher wins, and it is the primary administrative steering tool for outbound traffic inside the network. IBGP carries it between internal peers. EBGP borders strip it toward providers. Setting local pref by import policy on border routers shapes the whole AS decision before AS path length is even compared. Higher local pref wins inside the AS.

**AS path length**: AS_PATH lists AS numbers a route traversed, and shorter paths win after local pref. AS sets count as one step regardless of members. Longer provider paths with many prepends lose to shorter paths even when the long path is physically closer, because BGP has no topology beyond the AS sequence. Prepending is the outbound version of the same lever toward neighbours. Shorter AS path wins after local pref.

**ORIGIN and MED**: ORIGIN ranks route source: IGP injection first, EGP historically second, incomplete redistribution last. MED, the multi exit discriminator, is an optional non transitive hint from a neighbouring AS about its preferred entry point, lower wins, compared only for paths from the same neighbouring AS unless always compare med changes that rule. Deterministic med groups paths by neighbouring AS to make comparison order stable. Origin ranks source; MED compares within one neighbour AS.

### How the pieces fit together

**EBGP over IBGP and IGP metric**: After MED, a route learned over EBGP beats an IBGP learned route at the remaining steps. The IGP metric to the BGP next hop then decides, lower wins, which is why next hop reachability and IGP cost silently steer BGP inside the AS. Router ID and cluster rules break remaining ties, and oldest route stability applies for EBGP paths on Junos. EBGP first, then IGP cost to next hop.

**Next hop and attributes in detail**: NEXT_HOP is the IP address of the border router that advertised the route, changed at EBGP boundaries by default and preserved inside IBGP. ATOMIC_AGGREGATE and AGGREGATOR mark aggregation loss of topology detail. Communities carry policy tags across sessions where configured. show route detail lists every attribute for the selected path and the reason codes for rejected paths, which is the evidence object for selection tickets. Detail output is the selection receipt.

**Policy setting attributes**: Import policy on a border sets local pref, MED, prepends, and communities for inbound paths. Export policy does the reverse toward providers. Because local pref never leaves the AS, inbound policy at every border must agree or the same prefix selects differently at different routers. Consistent policy templates across borders are the operational fix for most selection surprises. Set attributes at borders, consistently.

### Reading output and choosing safely

Run the algorithm as a filter sequence and every surprise in the ticket resolves to one step. Junos first discards unreachable next hops and routes that fail import policy. Weight, a Cisco style local concept Junos does not use in the same way, is not a Junos BGP step to lean on. Local preference then decides inside the AS: higher wins, and because it is non transitive, outbound EBGP to providers never carries it. AS path length comes next, shorter wins, and confederation segments and sets count differently from plain AS sequences in detailed reads. Origin ranks IGP sourced routes above EGP sourced routes above incomplete redistributed routes. MED compares only between paths from the same neighbouring AS by default, lower wins, which explains the ticket path losing to a shorter AS path from another provider. EBGP learned routes beat IBGP learned routes at equal steps, the lowest IGP metric to the next hop wins next, and the oldest EBGP route wins the final tie on Junos for stability. Deterministic comparison grouping matters when MED arrives from multiple neighbours, because order of comparison can change outcomes without deterministic med enabled.

Apply the distinctions in this order. Higher local pref wins inside the AS. Shorter AS path wins after local pref. Origin ranks source; MED compares within one neighbour AS. EBGP first, then IGP cost to next hop. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Set local preference 200 on routes imported from the second provider, apply the policy to the EBGP group, then read the selected BGP routes and the received routes from that neighbour.

```text
set policy-options policy-statement prefer-link2 term provider2 from neighbor 198.51.100.2
set policy-options policy-statement prefer-link2 term provider2 then local-preference 200
set policy-options policy-statement prefer-link2 term provider2 then accept
set protocols bgp group ebgp-peers import prefer-link2
show route protocol bgp detail
show bgp neighbor 198.51.100.2 received-routes
```

Local preference 200 beats the default 100 at every internal router that receives the route over IBGP, so the shorter AS path argument never gets heard for those prefixes. That is the intended steering for outbound traffic inside the enterprise. The received-routes read proves what the neighbour actually sent before policy, and the detail read proves the selected path attributes after policy. MED surprises are diagnosed the same way: compare MED values only between paths from the same neighbouring AS, and check whether deterministic med behaviour is configured when comparison order matters. Prepending on export policy is the mirror tool for inbound traffic toward the AS. In the ticket, name the deciding step per prefix, not just the winning neighbour. Exam options list attributes out of order and expect the algorithm sequence to filter them.

### Comparison

| Step | Attribute | Winner |
|---|---|---|
| Local pref | LOCAL_PREF | Higher value |
| AS path | AS_PATH length | Shorter path |
| Origin | ORIGIN code | IGP, then EGP, then incomplete |
| MED | Multi exit discriminator | Lower, same neighbour AS |

:::warning Common pitfalls
- **Comparing MED across different provider ASs.** By default MED only decides within one neighbouring AS.
- **Setting local pref on export to a provider.** It is non transitive and never leaves the AS.
- **Blaming AS path length for a local pref decision.** Local pref is compared first.
- **Expecting Junos weight to steer BGP.** Weight is not the Junos lever; local pref is.
- **Reading only the best path.** Received routes and detail reasons prove the algorithm steps.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Higher local pref wins inside the AS.
- Use the evidence field that proves the step you changed: Origin ranks source; MED compares within one neighbour AS.
- Reject options that fix the wrong layer when the output points here: EBGP first, then IGP cost to next hop.
- Sequence observation, one change, commit, and fresh verification: Set attributes at borders, consistently.
:::

## Summary

- Local preference: Higher local pref wins inside the AS.
- AS path length: Shorter AS path wins after local pref.
- ORIGIN and MED: Origin ranks source; MED compares within one neighbour AS.
- EBGP over IBGP and IGP metric: EBGP first, then IGP cost to next hop.
- Next hop and attributes in detail: Detail output is the selection receipt.
- Policy setting attributes: Set attributes at borders, consistently.

:::predict Two border routers receive 203.0.113.0/24 from the same provider. Router A shows local preference 180 and AS path 64520 64530; router B shows local preference 120 and AS path 64520. The ticket says outbound traffic must use A. Which route wins inside the AS, and what evidence settles the AS-path objection?
Router A wins because local preference is compared before AS path length, and 180 exceeds 120. Verify both paths in the same router’s BGP detail output and confirm the import policy set the intended local preference. The shorter AS path on B matters only if earlier attributes tie.
:::
