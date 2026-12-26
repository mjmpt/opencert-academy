---
id: jn-l-6.1
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-6.1]
lang: en
title: "Routing fundamentals on Junos: routing tables, route preference and active route selection"
summary: "How Junos stores routes in tables such as inet.0 and inet6.0, how the default preference values decide which protocol's route becomes active, and how to read show route output."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-overview/topics/concept/routing-protocols-routing-databases-overview.html
    title: "Routing databases overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["inet.0", "inet6.0"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-overview/bgp/topics/concept/routing-protocols-default-route-preference-values.html
    title: "Default route preference values (Juniper documentation)"
    checked: 2026-11-24
    expect: ["static", "170", "150"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-overview/topics/concept/routing-protocols-route-preferences-overview.html
    title: "Route preferences overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["preference"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli-reference/topics/ref/command/show-interfaces-terse.html
    title: "show interfaces terse (Juniper documentation)"
    checked: 2026-12-26
    expect: ["Admin", "Link"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli-reference/topics/ref/command/show-route-forwarding-table.html
    title: "show route forwarding-table (Juniper documentation)"
    checked: 2026-12-26
    expect: ["Next-hop interface", "Netif"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
After a core redesign, traffic from a data center router to the 10.50.0.0/16 campus network still takes an old path through a firewall that was meant to be bypassed. OSPF has learned the new, shorter path, and the OSPF neighbor list looks fine. The engineer finds a static route for the same prefix, added two years ago as a "temporary" fix. The change review asks two questions: why did the static route win over a better OSPF path, and how can the static route stay in place as a backup without winning? The answers come from how Junos stores routes and picks the active one.
:::

## What you need to know

### Forwarding in one line

A router forwards each packet by looking up its destination in the forwarding table, choosing the longest matching prefix, and sending the packet to that route's next hop. The forwarding table contains only **active** routes. So the real question in any routing problem is: which route is active for this prefix, and why?

### Routing tables

Junos keeps routes in several tables, each with a clear purpose.

| Table | Contents |
|---|---|
| `inet.0` | IPv4 unicast routes; the main table for most work |
| `inet6.0` | IPv6 unicast routes |
| `inet.3` | IPv4 next hops for MPLS label-switched paths, used by BGP to resolve next hops |
| `mpls.0` | MPLS label switching information |
| `inet.1`, `inet.2` | Multicast forwarding cache and multicast RPF checks |
| `<instance>.inet.0` | IPv4 routes of a routing instance, such as `GUEST.inet.0` |

When you run `show route` without naming a table, Junos shows all tables that have matching routes. Add `table inet.0` to focus on one.

### Route preference

Several protocols can offer a route to the same prefix. Junos compares their **preference** values and makes the route with the **lowest** preference active. Preference is Junos's equivalent of what other vendors call administrative distance.

| Route source | Default preference |
|---|---|
| Directly connected and local | 0 |
| Static | 5 |
| OSPF internal | 10 |
| IS-IS level 1 internal | 15 |
| IS-IS level 2 internal | 18 |
| RIP | 100 |
| Aggregate and generated | 130 |
| OSPF AS external | 150 |
| IS-IS level 1 external | 160 |
| IS-IS level 2 external | 165 |
| BGP | 170 |

In the scenario, the static route (5) beats OSPF internal (10), no matter how good the OSPF path is. Metric is only compared between routes of the same protocol.

### Tie breakers and changing preference

If two routes have the same preference, Junos uses further rules, such as a secondary preference, metrics and protocol-specific attributes (BGP has a long list). You rarely need the full list for this level; remember that preference is compared first and metric later.

You can change preference per static route, per protocol or with routing policy. Raising a static route's preference above OSPF's makes it a **floating static route**: it stays in the routing table but becomes active only if the OSPF route disappears.

### Reading show route

`show route` lists every route for a prefix. The active route is marked with `*`. Each entry shows the protocol and preference in brackets, such as `[Static/5]` or `[OSPF/10]`, the age, the metric and the next hop. The line with `>` marks the next hop in use when there are several.

`show route` options worth knowing: `exact` (only that prefix), `detail` and `extensive` (more information, including why a route is inactive), `protocol static` (routes from one source), `terse` (compact list), `summary` (counts per table and protocol) and `hidden` (routes Junos cannot use, for example because the next hop does not resolve).

### Routes the device creates itself

When you configure an address on an interface, Junos adds two routes to `inet.0` without any routing protocol: a **direct** route for the subnet, such as `192.0.2.0/24`, and a **local** route for the interface's own address, such as `192.0.2.1/32`. Both have preference 0. The local route points to the Routing Engine, so packets to the router's own address are delivered to it. Seeing these two routes in `show route protocol direct` and `show route protocol local` is a quick check that an interface address was committed correctly.

## How it works in practice

### Finding the reason

```text
user@dc-rtr> show route 10.50.0.0/16 exact

inet.0: 1294 destinations, 1310 routes (1294 active, 0 holddown, 0 hidden)

10.50.0.0/16       *[Static/5] 104w2d 11:02:41
                    > to 10.1.1.2 via ge-0/0/1.0
                    [OSPF/10] 00:41:12, metric 20
                    > to 10.1.2.2 via ge-0/0/2.0
```

Both routes are in `inet.0`. The static route is active because 5 is lower than 10. The OSPF route stays in the table as an inactive alternative.

### Making the static route a backup

```text
[edit]
user@dc-rtr# set routing-options static route 10.50.0.0/16 preference 200
user@dc-rtr# commit comment "CHG-6102 float old static behind OSPF"

user@dc-rtr> show route 10.50.0.0/16 exact

10.50.0.0/16       *[OSPF/10] 00:42:30, metric 20
                    > to 10.1.2.2 via ge-0/0/2.0
                    [Static/200] 00:00:08
                    > to 10.1.1.2 via ge-0/0/1.0
```

A preference of 200 is higher than OSPF internal (10) and also above OSPF external (150) and BGP (170), so the static route loses to these eligible routes for the same prefix at their default preferences. Traffic now follows OSPF. If the OSPF route disappears and the static next hop remains reachable, the static route can take over in this example.

### Checking what forwarding uses

```oca-lab
{
  "id": "jn-l-6.1-path",
  "type": "terminal",
  "guidedCLI": true,
  "title": "Trace the selected path",
  "prompt": "Guided simulation with abbreviated output. Both links are connected. Verify the selected route and the forwarding entry before reporting that the path changed.",
  "hostTitle": "user@dc-rtr",
  "envBadge": "Junos OS simulation",
  "welcome": "Guided simulation with abbreviated output. Both links are connected. Verify the selected route and the forwarding entry before reporting that the path changed.",
  "placeholder": "Enter the current Junos command",
  "inputLabel": "Junos CLI command",
  "tasks": [
    {
      "id": "step1",
      "prompt": "Display terse interface status to check the two candidate paths.",
      "promptText": "user@dc-rtr>",
      "hint": "show interfaces terse",
      "accept": [
        "^show\\s+interfaces\\s+terse$"
      ],
      "output": "Interface               Admin Link Proto    Local                 Remote\nge-0/0/1                up    up\nge-0/0/1.0              up    up   inet     10.1.1.1/30\nge-0/0/2                up    up\nge-0/0/2.0              up    up   inet     10.1.2.1/30"
    },
    {
      "id": "step2",
      "prompt": "Look up the exact 10.50.0.0/16 route in the routing table.",
      "promptText": "user@dc-rtr>",
      "hint": "show route 10.50.0.0/16 exact",
      "accept": [
        "^show\\s+route\\s+10\\.50\\.0\\.0/16\\s+exact$"
      ],
      "output": "10.50.0.0/16       *[OSPF/10] 00:42:30, metric 20\n                    > to 10.1.2.2 via ge-0/0/2.0\n                    [Static/200] 00:00:08\n                    > to 10.1.1.2 via ge-0/0/1.0"
    },
    {
      "id": "step3",
      "prompt": "Inspect the forwarding table for destination 10.50.1.1.",
      "promptText": "user@dc-rtr>",
      "hint": "show route forwarding-table destination 10.50.1.1",
      "accept": [
        "^show\\s+route\\s+forwarding\\-table\\s+destination\\s+10\\.50\\.1\\.1$"
      ],
      "output": "Routing table: default.inet\nInternet:\nDestination        Type RtRef Next hop           Type Index    NhRef Netif\n10.50.0.0/16       user     0 10.1.2.2           ucst   584        4 ge-0/0/2.0"
    }
  ]
}
```

Both interfaces report up. That alone cannot identify the selected path. In the exact prefix lookup, the asterisk marks the active OSPF route. The forwarding entry for the test destination also points to `10.1.2.2` through `ge-0/0/2.0`. These two views agree. A more specific prefix covering the test destination could produce a different forwarding result even with the same active route for the /16.

Record the destination, next hop, interface and observation time. The table lookup tells you where the router intends to send packets. Confirm end-to-end delivery separately with a permitted test from a representative client and a check of the return path.

### Worked diagnostic: route presence is not the same as active forwarding

A pre-change lookup for `10.50.0.0/16` shows both `[Static/5]` and `[OSPF/10]`, with the star on the static entry. That confirms the old route is active even though OSPF learned the intended path and has a lower metric. Junos compares preference before metric across these route sources. After the reviewed change raises the static preference to 200, the star moves to OSPF; the static route remains as an inactive alternative. Verify the exact prefix in `inet.0`, then confirm the forwarding entry uses the OSPF next hop. Do not infer the result from a healthy neighbor alone, because adjacency state does not show which route won. If traffic still follows the old link, compare the active route and forwarding entry before changing another protocol setting.

:::predict The exact lookup for `10.50.0.0/16` marks `[Static/5]` active and `[OSPF/10]` inactive, although the OSPF metric is 20. What explains the selection and what should be verified after the approved preference change?
Static preference 5 is lower than OSPF preference 10, so it wins before metric comparison. After raising the static route's preference to 200, confirm OSPF is starred for the exact prefix and that the forwarding entry uses the OSPF next hop. A Full neighbor alone does not establish active forwarding.
:::

:::warning Common pitfalls
- **Comparing metrics across protocols.** An OSPF metric of 20 and a static route have nothing to compare; preference decides.
- **Thinking higher preference wins.** In Junos, lower preference wins.
- **Forgetting longest match.** Preference only matters between routes for the same prefix. A /24 from BGP beats a /16 static for addresses inside the /24.
- **Reading only the first line of `show route`.** Inactive routes below it explain what will take over if the active route fails.
- **Ignoring hidden routes.** A static route with an unreachable next hop is hidden and never active. Use `show route hidden`.
- **Looking in `inet.0` for instance routes.** Routes of a routing instance live in its own table.
:::

:::exam-lens Exam focus
- Name the main routing tables and what they hold, especially `inet.0` and `inet6.0`.
- Recall default preferences: direct 0, static 5, OSPF internal 10, OSPF external 150, BGP 170.
- Decide which route is active when several protocols offer the same prefix.
- Read `show route` output: active marker, protocol and preference, next hop.
- Explain a floating static route.
:::

## Summary

- Only active routes reach the forwarding table, and longest match decides between prefixes.
- IPv4 unicast routes live in `inet.0`, IPv6 in `inet6.0`, instance routes in `<instance>.inet.0`.
- For the same prefix, the lowest preference wins: direct 0, static 5, OSPF 10, BGP 170.
- Metrics break ties only within a protocol, after preference.
- A static route with a high preference floats behind dynamic routes as a backup.
- `show route` marks the active route with `*` and shows `[protocol/preference]`.
