---
id: jn-l-7.1
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-7.1]
lang: en
title: "Routing policy: default policies, import and export, terms, match conditions, actions and route filters"
summary: "What routing policy controls, the default policy of each protocol, how a policy chain is evaluated term by term, how route filters match prefixes, and where policies are applied."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-policy/topics/concept/policy-routing-policies-overview.html
    title: "Routing policies overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["import", "export", "default routing policies"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-overview/topics/concept/routing-policy-overview.html
    title: "Routing policy overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["export"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional ISP connects a new business customer over BGP. The customer will send its two public prefixes, and the ISP must announce them upstream. The provisioning ticket lists the rules: accept only the customer's registered prefixes, nothing more specific than a /24; never announce the ISP's internal management subnets to anyone; and add a community so the upstream team can identify customer routes. A newer engineer asks the obvious question: "Is that a firewall filter?" It is not. Filters act on packets. This ticket is about which **routes** enter and leave the routing table, which is the job of routing policy.
:::

## What you need to know

### What routing policy controls

Routing policy decides which routes a protocol accepts into the routing table and which routes it advertises, and it can change route attributes on the way. It never touches individual data packets.

- An **import policy** is applied to routes coming in from a protocol, before they are placed in the routing table. It can accept, reject or modify them.
- An **export policy** is applied to routes going out from the routing table to a protocol, which then advertises them to neighbors. It can also be used to export routes into the forwarding table, for example to enable load balancing.

The routing table sits in the middle: protocols import into it, and protocols export from it.

### Default policies

Every protocol has a **default policy** that applies when no user policy decides. You must know the defaults to predict what happens without configuration.

| Protocol | Default import | Default export |
|---|---|---|
| BGP | Accept all BGP routes received from configured neighbors | Accept active BGP routes (advertised to BGP neighbors, following BGP rules) |
| OSPF | Accept all OSPF routes | Reject everything; OSPF floods its own link-state information, but other routes need an export policy |
| IS-IS | Accept all IS-IS routes | Reject everything, as for OSPF |
| RIP | Accept all RIP routes from neighbors | Reject everything; even RIP routes need an export policy to be advertised |

For link-state protocols, import policy is limited. OSPF routers must share the same link-state database, so you cannot use import policy to stop LSAs. An OSPF import policy can only keep external routes out of the local routing table.

### Policy structure

A policy is defined under `[edit policy-options policy-statement <name>]` and is made of one or more **terms**. Each term has:

- `from`: match conditions. If there is no `from`, the term matches every route.
- `to`: optional conditions about where the route is going, such as a neighbor.
- `then`: actions.

Common match conditions are `protocol`, `route-filter`, `prefix-list`, `neighbor`, `interface`, `area`, `community`, `as-path` and `tag`. Within one `from`, different conditions must all match (logical AND). Several values of the same condition form a list, and one of them must match (logical OR).

### Actions

| Kind | Examples | Effect |
|---|---|---|
| Terminating | `accept`, `reject` | Stop evaluating; the route is accepted or rejected |
| Flow control | `next term`, `next policy` | Skip to the next term or the next policy |
| Modifying | `metric`, `preference`, `local-preference`, `community add`, `as-path-prepend`, `next-hop self` | Change attributes; evaluation continues unless a terminating action is also present |

### How a policy chain is evaluated

Several policies can be applied together as a chain, for example `export [ CUSTOMER-OUT BLOCK-MGMT ]`. Junos evaluates as follows:

1. The first policy's terms are checked in order.
2. If a term matches and has a terminating action, evaluation stops.
3. If a term matches with only modifying actions, the next term is checked.
4. If no term in a policy reaches a terminating action, the next policy in the chain is evaluated.
5. If no user policy decides, the protocol's default policy decides.

That last step surprises people. A policy that only adds a community, with no `accept`, still lets the default policy decide whether the route is advertised.

### Route filters

A **route filter** matches prefixes with a match type that controls how specific a route may be.

| Match type | Matches for `route-filter 203.0.113.0/24 <type>` |
|---|---|
| `exact` | Only 203.0.113.0/24 |
| `orlonger` | 203.0.113.0/24 and every more specific prefix inside it |
| `longer` | Only prefixes more specific than /24 inside it |
| `upto /26` | Prefixes inside it from /24 to /26 |
| `prefix-length-range /25-/26` | Prefixes inside it with length /25 or /26 only |

A **prefix list** is a named list of prefixes, reused across policies. Used with `from prefix-list`, it matches the listed prefixes exactly; with `prefix-list-filter` you can add the match type `exact`, `longer` or `orlonger`. When you need `upto` or a length range, use route filters, as in the example below. Several route filters in one term form a list, and the longest matching filter is the one that decides.

### Load balancing with an export policy

By default Junos installs one next hop per prefix in the forwarding table even if several equal-cost paths exist. A policy with `then load-balance per-packet`, applied with `routing-options forwarding-table export`, installs all equal-cost next hops. Despite the name, current platforms balance per flow, so packets of one flow stay on one path.

## How it works in practice

### The customer BGP policies

```text
set policy-options policy-statement ACME-IN term NETS from route-filter 198.51.100.0/24 exact
set policy-options policy-statement ACME-IN term NETS from route-filter 203.0.113.0/23 upto /24
set policy-options policy-statement ACME-IN term NETS then community add CUSTOMER
set policy-options policy-statement ACME-IN term NETS then accept
set policy-options policy-statement ACME-IN term REST then reject
set policy-options community CUSTOMER members 64500:100
set policy-options policy-statement NO-MGMT term MGMT from route-filter 10.255.0.0/16 orlonger
set policy-options policy-statement NO-MGMT term MGMT then reject
set protocols bgp group CUSTOMERS neighbor 192.0.2.10 import ACME-IN
set protocols bgp group UPSTREAM export NO-MGMT
```

ACME-IN accepts the registered /24 exactly and the /23 with its two /24 halves, tags them with a community and rejects everything else. NO-MGMT rejects management routes; anything else falls through to the BGP default export policy, which advertises active BGP routes.

### Testing before trusting

```text
user@isp-pe1> test policy ACME-IN 0.0.0.0/0
user@isp-pe1> show route receive-protocol bgp 192.0.2.10
user@isp-pe1> show route advertising-protocol bgp 198.51.100.1
```

`test policy` shows which routes in the routing table the policy would accept. `receive-protocol` shows what the neighbor sent, and `advertising-protocol` shows what this router sends to a BGP neighbor after export policy.

### Worked diagnostic: an exact route filter rejects a more-specific prefix

The customer import policy accepts `198.51.100.0/24` with an `exact` route filter and accepts prefixes from `203.0.113.0/23` through `/24` with `upto /24`. A received `198.51.100.0/24` is accepted and tagged; a received `198.51.100.128/25` is rejected by the final `REST` term because it is more specific than the exact match. The two routes can belong to the same address block while receiving different policy outcomes. Inspect the received route, the matching filter type, and the final reject before broadening the policy. If the customer is authorized to announce the /25, update the approved prefix requirement first and choose an appropriate match type. Do not replace `exact` with `orlonger` merely because one observed route was rejected; that would admit every more-specific prefix inside the block.

:::predict The received BGP route `198.51.100.128/25` is rejected, while the registered `198.51.100.0/24` is accepted and tagged. The term uses `route-filter 198.51.100.0/24 exact`, followed by `REST then reject`. What evidence explains the difference?
The `/25` is more specific and does not match the `exact` filter; it reaches the final reject term. The `/24` matches exactly and is accepted after the community action. Confirm the approved customer prefix list before changing the match type; `orlonger` would broaden the accepted set.
:::

```oca-lab
{
  "id": "jn-l-7.1-test-policy-match-and-export",
  "type": "branch",
  "title": "Test policy match and export evidence",
  "prompt": "Trace the received route through its match type and the applied policy chain.",
  "trademark": "Illustrative Junos routing-policy exercise based on the lesson's supplied configuration and output.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "`ACME-IN` has an exact filter for `198.51.100.0/24`, a `203.0.113.0/23 upto /24` filter, then `REST then reject`. The neighbor sends `198.51.100.128/25`. What result follows?",
      "choices": [
        {"label": "It matches the exact /24 and is accepted with the CUSTOMER community.", "verdict": "avoid", "outcome": "A /25 is more specific than the exact /24 and does not match that route filter.", "explain": "The exact term does not include more-specific prefixes."},
        {"label": "It reaches the final REST term and is rejected because neither listed filter matches it.", "verdict": "best", "outcome": "The /25 is outside the exact /24 match and outside the separate 203.0.113.0/23 block.", "explain": "The explicit final reject makes the unmatched customer outcome clear.", "next": "second"},
        {"label": "It is accepted by the BGP default import policy before ACME-IN runs.", "verdict": "avoid", "outcome": "The configured import policy is applied to routes received from this neighbor.", "explain": "Trace the user policy before considering a protocol default."}
      ]
    },
    "second": {
      "prompt": "`NO-MGMT` rejects `10.255.0.0/16 orlonger` and is applied as export to the upstream. A separate active BGP route `198.51.100.0/24` is not matched. What should the export check show?",
      "choices": [
        {"label": "The management prefix is rejected, while the unmatched active BGP route can fall through to the BGP default export policy; verify with `show route advertising-protocol`.", "verdict": "best", "outcome": "The reject term blocks only matching management routes and does not terminate other prefixes.", "explain": "Check the actual advertised set rather than inferring it from the local route table."},
        {"label": "Every route is rejected because any export policy rejects unmatched routes by default.", "verdict": "avoid", "outcome": "The lesson states that if no user policy decides, the BGP default export accepts active BGP routes.", "explain": "Do not apply a blanket reject assumption to this policy chain."},
        {"label": "The local route table alone proves the upstream received the route.", "verdict": "avoid", "outcome": "A local active route does not establish the post-policy advertised set.", "explain": "Use the neighbor-specific advertising-protocol view."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using a firewall filter to control routes.** Filters act on packets; routing policy acts on routes.
- **Forgetting the default policy.** A policy with no terminating action lets the default decide, which may advertise or accept more than you wanted.
- **Expecting OSPF to advertise static routes by itself.** OSPF's default export rejects them; you need an export policy.
- **Trying to filter OSPF LSAs with import policy.** Import can only keep external routes out of the local routing table.
- **Choosing the wrong route filter type.** `exact` misses more specific routes; `orlonger` can accept far too many.
- **Forgetting a final reject term on a customer import policy.** Without it, BGP's default import accepts everything else the customer sends.
:::

:::exam-lens Exam focus
- Explain the difference between import and export policy and where each applies.
- Recall default policies for BGP, OSPF, IS-IS and RIP.
- Trace a route through terms and a policy chain to the final result.
- Pick the route filter match type for a requirement.
- Recognize terminating, flow control and modifying actions.
:::

## Summary

- Routing policy controls routes, not packets: import into the routing table, export out of it.
- Defaults: BGP imports and exports its routes; OSPF and IS-IS export nothing extra; RIP exports nothing.
- Terms have `from` (all conditions must match) and `then` (actions); a term without `from` matches all.
- Terminating actions end evaluation; otherwise the next term, the next policy, then the default policy decide.
- Route filter types `exact`, `orlonger`, `longer`, `upto` and `prefix-length-range` control specificity.
- A forwarding-table export policy with `load-balance per-packet` enables equal-cost load balancing.
