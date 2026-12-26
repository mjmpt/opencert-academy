---
id: jncis-l-4.2
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-4.2]
lang: en
title: "Configuring static, aggregate and generated routes, load balancing and filter-based forwarding"
summary: "Configure and verify Junos static, aggregate and generated routes, martian handling, load balancing export policy, and filter-based forwarding."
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
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-policy/topics/example/logical-systems-filter-based-forwarding.html
    title: "Example: Configuring Filter-Based Forwarding on Logical Systems (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Filter-Based Forwarding"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
The branch ticket from the concepts lesson now becomes a change window: install the static and aggregate routes, add a conditionally generated default, turn on equal cost load balancing for the data centre prefixes, and steer backup traffic through a forwarding instance. The engineer must sequence configuration, commit, and verification so each feature can be proved on its own before the next one lands.
:::

## What you need to know

### Core ideas for this ticket

**Static and aggregate statements**: Static routes live under routing-options static route with next-hop, discard, reject, or next-table values. Aggregates live under routing-options aggregate route with discard or other next hop options and optional preference. Both are verified in the routing table as active routes, by protocol Static and Aggregate, before any forwarding claim is made. Configure the route, then prove it active.

**Generated route pattern**: A generated route references a policy statement: set routing-options generate route prefix policy policy-name, plus options such as discard or preference. The policy accepts while its condition route exists, so the generated route appears and disappears with the network state it tests. The discard next hop on the generated route drops traffic that matches the generated prefix with no better route. Policy decides; generated route follows.

**Martian configuration checks**: Martian ranges are read with show route martian and configured exceptions under routing-options martians. A new aggregate must be checked against martian ranges so reserved space is not summarised into a forwarding path. Packets to martian destinations are dropped by the martian handling even when a summary route matches, which test traffic reveals quickly. Check summaries against martians before commit.

### How the pieces fit together

**Load balancing export policy**: Load balancing is a policy-statement in policy-options with a load-balance per-packet or per-flow action, applied as an export policy under routing-options forwarding-table. Equal cost routes in the routing table then program as a unilist in the forwarding table. Verify with show route forwarding-table for the destination and count next hops there. Export policy programs the forwarding table.

**Filter-based forwarding application**: FBF needs three pieces in order: a forwarding instance with routes and resolved next hops, a rib-group import so interface routes reach that instance, and an input firewall filter whose term selects the instance. The filter attaches at the receiving interface family inet, and counters prove steered packets before any end to end claim. Instance, rib-group, filter, in that order.

**Verification order**: Verify in dependency order: routing table active routes, forwarding table installation, filter counters, then user traffic. Each proof is narrower than the next, and a failure at an early layer explains all later failures. Commit check and show commands from a fresh operational session keep candidate and running state separate throughout the window. Active first, installed second, steered third.

### Reading output and choosing safely

Sequence the window by dependency, because each feature hides the next one if it lands first. Routes come first: static next hops, the aggregate, and the policy behind the generated route, verified active in the routing table. Load balancing comes next, because it changes only what the forwarding table installs from equal cost routes already present, and its proof is a forwarding table read, not a routing table read. Filter-based forwarding comes last, because it depends on a working forwarding instance with resolved next hops and on filter counters to prove steering. Martian checks run throughout, since a new summary or generated default must not swallow reserved ranges. Commit check before each commit catches hierarchy errors while rollback is still free. Keep one fresh terminal per verification command so candidate state never masquerades as running state. That order maps directly to exam scenario options, which usually offer the four features in scrambled sequence and ask which step proves the last change.

Apply the distinctions in this order. Configure the route, then prove it active. Policy decides; generated route follows. Check summaries against martians before commit. Export policy programs the forwarding table. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Install the static and aggregate routes, build a policy that accepts only while an exact default route exists, generate a discard default from that policy, and export a load-balance policy to the forwarding table, then validate and commit.

```text
set routing-options static route 203.0.113.0/24 next-hop 192.0.2.2
set routing-options aggregate route 198.51.100.0/22 discard
set policy-options policy-statement has-default term ok from route-filter 0.0.0.0/0 exact
set policy-options policy-statement has-default term ok then accept
set policy-options policy-statement has-default term rest then reject
set routing-options generate route 0.0.0.0/0 policy has-default discard
set policy-options policy-statement balance then load-balance per-flow
set routing-options forwarding-table export balance
commit check
commit
```

The generated default is the subtle piece: route-filter 0.0.0.0/0 exact matches only a true default route, the accept term installs the generated route while that condition holds, and the reject term plus the discard next hop make its absence and its match both quiet. The aggregate discard route summarises the partner /24s while more specific routes win by longest match. The load-balance export policy changes nothing in the routing table; it changes what the forwarding table installs for equal cost prefixes, so verification must read show route forwarding-table and count the unilist members. FBF from the concepts lesson follows the same discipline with its instance, rib-group, and filter counters. Commit check catches a mistyped policy name before activation. In the ticket, record active route, forwarding entry, and counter movement as separate proofs, because exam options credit only the proof that matches the feature configured.

### Comparison

| Feature | Configuration home | Proof command |
|---|---|---|
| Static and aggregate | routing-options | show route detail |
| Generated | routing-options generate | show route protocol generate |
| Load balancing | forwarding-table export | show route forwarding-table |
| FBF | instance plus filter input | show firewall filter counters |

:::warning Common pitfalls
- **Generating a default with a matching policy that always accepts.** The generated route then never tracks state.
- **Matching orlonger where exact is required.** A near default prefix then triggers a full default.
- **Proving load balancing in the routing table.** Equal routes there are normal; the unilist is the proof.
- **Steering before the forwarding instance resolves.** Packets move tables and then drop.
- **Skipping commit check on policy names.** A typo silently leaves the old behaviour running.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Configure the route, then prove it active.
- Use the evidence field that proves the step you changed: Check summaries against martians before commit.
- Reject options that fix the wrong layer when the output points here: Export policy programs the forwarding table.
- Sequence observation, one change, commit, and fresh verification: Active first, installed second, steered third.
:::

:::predict On the change window, show route lists both equal-cost next hops for 203.0.113.0/24, but show route forwarding-table shows one next hop and the user still exits through the primary circuit. Which layer should you inspect next, and what output proves the load-balance policy took effect?
Inspect the forwarding-table export policy attachment and the forwarding entry for 203.0.113.0/24. Confirm the policy is attached under routing-options forwarding-table export, then check whether the installed entry is a unilist containing both resolved next hops. The routing table already proves equal-cost candidates exist; changing route metrics before checking the forwarding-table export would target the wrong layer.
:::

## Summary

- Static and aggregate statements: Configure the route, then prove it active.
- Generated route pattern: Policy decides; generated route follows.
- Martian configuration checks: Check summaries against martians before commit.
- Load balancing export policy: Export policy programs the forwarding table.
- Filter-based forwarding application: Instance, rib-group, filter, in that order.
- Verification order: Active first, installed second, steered third.
