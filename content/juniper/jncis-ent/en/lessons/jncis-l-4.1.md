---
id: jncis-l-4.1
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-4.1]
lang: en
title: "Protocol independent routing concepts: static, aggregate and generated routes, and martians"
summary: "Explain static, aggregate and generated routes, martian addresses, and when a route exists without a routing protocol."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/static-routing/topics/topic-map/config_static-routes.html
    title: "Configuring Static Routes (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Static Routes"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/static-routing/topics/topic-map/config-route-aggregation.html
    title: "Configuring Route Aggregation (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Route Aggregation"]
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A branch router loses its dynamic route to a partner network during a maintenance window, and the engineer must add a small set of static routes, summarise two partner prefixes into one aggregate, and stop traffic for a reserved range from leaking toward the partner. The ticket asks which of static, aggregate and generated routes fits each case, what happens to packets that match only the summary, and which addresses a router should never forward.
:::

## What you need to know

### Core ideas for this ticket

**Static routes**: A static route is an operator configured entry in routing-options static, with a destination prefix and one or more next hops, plus optional preference and metric. It needs no neighbour and no protocol exchange, which makes it ideal for a stub branch, a default route, or a discard route to a reserved range. Its weakness is manual upkeep: when the path changes, the entry stays wrong until someone edits it. Static means operator written and always present while its next hop resolves.

**Aggregate routes**: An aggregate route summarises contributing routes behind one prefix, configured under routing-options aggregate. The summary is installed while at least one more specific contributing route matches, and it carries attributes such as community, AS path controls, preference, and metric. With a discard next hop, unmatched traffic inside the summary is dropped silently instead of following a default elsewhere. Aggregate exists only while a contributing route exists.

**Generated routes**: A generated route under routing-options generate is installed while a policy condition accepts. The policy commonly tests for a default route, a protocol route, or a route filter match, and the generated route can carry discard or a next hop. Teams use generated routes for conditional defaults and for summaries that must appear only when a condition route is present, a behaviour an aggregate cannot express. Generated means policy condition decides existence.

### How the pieces fit together

**Martian addresses**: Martian addresses are reserved or bogon ranges such as loopback networks used as sources, multicast ranges as unicast destinations, and other special purpose blocks that must never appear as ordinary forwarding destinations. Junos installs martian handling by default for the default tables, dropping or rejecting packets addressed to martian destinations. Operators add martian statements for ranges a peer should never send. Martians are addresses a router must refuse, not forward.

**Next hop types**: Static and aggregate routes can point at an IP next hop, an interface, a routing table through next-table, or the discard and reject keywords. Discard drops packets silently. Reject drops packets and allows an ICMP unreachable where appropriate. Choosing between them changes feedback to senders and the size of black holes during faults, so the choice is a policy decision, not a detail. Discard is silent; reject answers; next-table hands off.

**Installation and preference**: A route reaches the forwarding table only after it becomes active in the routing table, which depends on protocol preference, next hop resolution, and policies. Static routes use a default administrative preference of 5, better than dynamic protocols, so an overlooked static can shadow a corrected dynamic route. Checking show route for the exact prefix beats reading the configuration when behaviour surprises. Preference decides which installed route forwards.

### Reading output and choosing safely

Separate the three route kinds by what creates them, because the ticket symptom follows from that origin. A static route exists because an operator wrote it, so it persists until the operator removes it and disappears from use only when its next hop cannot resolve. An aggregate route is computed from contributing routes in the routing table: when at least one contributing route exists, the summary exists, and when the last contributor vanishes, the summary is withdrawn. That on and off behaviour is the key difference from a permanent static summary. A generated route is computed from a policy condition instead: a policy statement tests the table, for example for the presence of a default route or a specific prefix, and the generated route exists only while the condition accepts. Martian handling sits beside all three, because a router that forwards traffic sourced from or destined to reserved addresses creates loops and leaks. In the ticket, state origin, lifetime, and next hop for each route. Exam scenarios swap those three fields between static, aggregate and generated options, so name all three before choosing.

Apply the distinctions in this order. Static means operator written and always present while its next hop resolves. Aggregate exists only while a contributing route exists. Generated means policy condition decides existence. Martians are addresses a router must refuse, not forward. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Add one static route through a next hop, one discard static for a reserved partner range, and one discard aggregate summarising four /24 prefixes, then read the installed routes.

```text
set routing-options static route 203.0.113.0/24 next-hop 192.0.2.2
set routing-options static route 198.51.100.0/24 discard
set routing-options aggregate route 198.51.100.0/22 discard
show route 203.0.113.0/24 detail
show route 198.51.100.0/22 detail
show route martian | match "198.51.100"
```

The first static route forwards the partner prefix through 192.0.2.2 as long as that next hop resolves. The discard static for 198.51.100.0/24 gives traffic for the reserved range a silent drop instead of a leak toward a default route. The aggregate for 198.51.100.0/22 summarises the four underlying /24 prefixes: while any contributor exists, the summary is active, more specific routes still win by longest match, and traffic with no specific match reaches the discard next hop and is dropped without ICMP noise. Verification reads show route detail for protocol, preference, next hop state, and active status, because a configured route that is inactive forwards nothing. Martian ranges are checked the same way, by reading the martian table rather than guessing. In the ticket, separate configured, active, and forwarding as three claims. Exam options often prove only the first and ask about the third.

### Comparison

| Route kind | Created by | Exists while |
|---|---|---|
| Static | Operator configuration | Next hop resolves |
| Aggregate | Contributing routes | A contributor is present |
| Generated | Policy condition | Policy accepts |
| Martian handling | Built in and configured ranges | Always for listed ranges |

:::warning Common pitfalls
- **Leaving a static route after the path moves.** Its low preference value shadows the corrected dynamic route.
- **Summarising with a forwarding next hop by habit.** Unmatched traffic then leaks down a default instead of dropping at the summary.
- **Expecting an aggregate to survive loss of all contributors.** The summary withdraws with the last contributor.
- **Using reject where silence is required.** ICMP feedback can expose internal ranges to scanners.
- **Debugging forwarding from configuration alone.** Inactive routes forward nothing, whatever the candidate says.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Static means operator written and always present while its next hop resolves.
- Use the evidence field that proves the step you changed: Generated means policy condition decides existence.
- Reject options that fix the wrong layer when the output points here: Martians are addresses a router must refuse, not forward.
- Sequence observation, one change, commit, and fresh verification: Preference decides which installed route forwards.
:::

```oca-lab
{
  "id": "jncis-ent-41-aggregate-contributor-branch",
  "type": "branch",
  "title": "Diagnose an active discard aggregate",
  "prompt": "Use route detail to determine why one subnet is unreachable.",
  "start": "summary",
  "nodes": {
    "summary": {
      "prompt": "A /22 discard aggregate remains active after one /24 route disappears. Three other /24 routes are active, and only the missing /24 is unreachable. What evidence should direct the next step?",
      "choices": [
        {
          "label": "Inspect the exact destination lookup and the active more-specific routes, then verify which /24 contributor withdrew.",
          "next": "repair",
          "verdict": "best",
          "outcome": "The failure is scoped to the missing more-specific route",
          "explain": "Remaining contributors keep the aggregate active. A packet for the uncovered /24 can therefore match the summary’s discard next hop while the other active /24s use longer matches."
        },
        {
          "label": "Delete the aggregate immediately because any active discard route means all four subnets are being dropped.",
          "verdict": "avoid",
          "outcome": "A working summary and covered prefixes may be disrupted",
          "explain": "Longest prefix matching allows active /24 routes to take precedence over the /22. The observed loss is limited to the uncovered subnet and does not establish a summary-wide failure."
        }
      ]
    },
    "repair": {
      "prompt": "Route detail confirms the missing /24 is absent because its upstream static route was removed during a change. The summary is intended to remain. What is the bounded corrective action?",
      "choices": [
        {
          "label": "Replace the discard next hop on the aggregate with a default forwarding next hop to hide the missing route.",
          "verdict": "avoid",
          "outcome": "Unmatched destinations inside the summary could be forwarded elsewhere",
          "explain": "Changing summary behavior can leak traffic for unused addresses and does not restore the intended /24 route. Correct the missing route at its source."
        },
        {
          "label": "Restore the approved specific route with its documented next hop, verify that it becomes active, and repeat the destination lookup.",
          "verdict": "best",
          "outcome": "The intended more-specific forwarding path is restored",
          "explain": "The missing contributor explains why that subnet falls through to the discard summary. Restoring and checking the specific route tests the diagnosed cause without changing the other prefixes."
        }
      ]
    }
  },
  "trademark": "Illustrative Junos administration exercise. Juniper Networks and Junos are trademarks of Juniper Networks, Inc. OpenCert Academy is not affiliated with or endorsed by Juniper Networks."
}
```

:::predict A discard aggregate for 198.51.100.0/22 is active, one /24 contributor has withdrawn, and a packet to that withdrawn /24 is dropped while the other three /24 routes still forward. Is the aggregate failure the best explanation?
No. The active aggregate is expected while at least one contributor remains, and its discard next hop can catch traffic for uncovered addresses inside the summary. Confirm the exact destination lookup and the remaining contributing routes. More-specific active routes should still win for the three covered /24s, while the withdrawn /24 now matches only the discard summary. Restore the missing specific route if that subnet should be reachable.
:::

## Summary

- Static routes: Static means operator written and always present while its next hop resolves.
- Aggregate routes: Aggregate exists only while a contributing route exists.
- Generated routes: Generated means policy condition decides existence.
- Martian addresses: Martians are addresses a router must refuse, not forward.
- Next hop types: Discard is silent; reject answers; next-table hands off.
- Installation and preference: Preference decides which installed route forwards.
