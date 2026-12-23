---
id: netp-l-2.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.1]
lang: en
title: "Routing technologies: static, dynamic and protocol types"
summary: "How routers build and use a routing table, and how static routes, RIP, OSPF, EIGRP and BGP differ."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2328
    title: "RFC 2328, OSPF Version 2 (IETF)"
    checked: 2026-11-23
    expect: ["link-state"]
  - url: https://www.rfc-editor.org/rfc/rfc4271
    title: "RFC 4271, A Border Gateway Protocol 4 (IETF)"
    checked: 2026-11-23
    expect: ["autonomous system"]
  - url: https://www.rfc-editor.org/rfc/rfc2453
    title: "RFC 2453, RIP Version 2 (IETF)"
    checked: 2026-11-23
    expect: ["distance vector"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Static default route outage halts traffic across backup ISP
A company has a head office and three branches. Each branch router has a default route to the head office, and the head office router has a static route to each branch LAN. The business now adds a fourth branch and a second WAN link. After the new link goes live, traffic to branch 2 takes a path through branch 3 and a user complains about slow file access. The static routes can no longer keep up with the topology. The engineer has to choose between more static routes and a dynamic routing protocol, and then pick the right one.
:::

## Compare static routing, distance-vector, link-state, and path-vector

### How a router decides

A router forwards each packet by looking up the destination in its **routing table**. The table is built from three sources: directly connected networks, static routes and routes learned dynamically. For each destination the router picks the **longest prefix match** (the most specific route). If nothing matches, it uses the **default route** `0.0.0.0/0`, or drops the packet and sends ICMP "destination unreachable".

A routing table entry holds the prefix, the next hop (or exit interface), the metric and the source (administrative distance).

### Static routing

An administrator enters each route manually.

- **Pros**: simple, predictable, no protocol overhead, secure.
- **Cons**: does not adapt to failure, grows hard to maintain, error prone.
- **Use**: stub networks with one exit, a default route to an ISP, a backup route (**floating static route**) with a higher administrative distance that appears only when the primary disappears.

### Dynamic routing

Routers exchange information and calculate paths automatically. Protocols differ in how they learn and what they measure.

| Protocol | Type | Scope | Metric | Notes |
|---|---|---|---|---|
| RIP v2 | Distance vector | IGP | Hop count (max 15) | Slow convergence, small networks, UDP 520 |
| OSPF | Link state | IGP | Cost (based on bandwidth) | Open standard, areas, fast convergence, IP protocol 89 |
| EIGRP | Advanced distance vector | IGP | Composite of bandwidth and delay | Originally Cisco, now documented |
| IS-IS | Link state | IGP | Metric | Used in large provider networks |
| BGP | Path vector | EGP | Path attributes and policy | Internet routing between autonomous systems, TCP 179 |

- An **Interior Gateway Protocol (IGP)** runs inside one organization's autonomous system. An **Exterior Gateway Protocol (EGP)**, which in practice means BGP, connects autonomous systems.
- **Distance vector** protocols learn routes from neighbours' tables and know only distance and direction. **Link-state** protocols (OSPF) flood the topology so each router builds a complete map and runs the shortest path first algorithm (RFC 2328). **Path vector** (BGP, RFC 4271) carries the list of autonomous systems a route has crossed, which prevents loops and allows policy.
- **Convergence** is the time for all routers to agree after a change. Link-state and BGP with tuning converge faster than classic RIP.

### Administrative distance

When two protocols offer a route to the same prefix, the lower administrative distance (AD) wins. These are typical defaults on common platforms:

| Source | AD |
|---|---|
| Connected | 0 |
| Static | 1 |
| eBGP | 20 |
| EIGRP | 90 |
| OSPF | 110 |
| IS-IS | 115 |
| RIP | 120 |
| iBGP | 200 |

Values vary by vendor, but the order is what the exam expects.

### Metric versus distance

AD chooses between **sources**. The metric chooses between **paths** within one protocol. If a metric ties, routers may load-balance across **equal cost multipath (ECMP)** routes.

### OSPF essentials

OSPF routers form neighbour relationships on a link using Hello packets (multicast `224.0.0.5`), then exchange link-state advertisements. Large networks are divided into **areas** around a **backbone area 0**. On multi-access segments, a designated router and a backup are elected to reduce flooding.

### BGP essentials

BGP peers over TCP port 179. **eBGP** connects different autonomous systems and **iBGP** works within one. Policy uses attributes such as AS path length and local preference. Small businesses use BGP mainly to connect to two ISPs (multihoming) or to a cloud provider.

```oca-walkthrough
{
  "id": "netp-l-2-1-route-selection",
  "mode": "flow",
  "platform": "IPv4 Forwarding Engine",
  "title": "How a router selects the winning path",
  "caption": "Prefix specificity always beats administrative distance, which in turn beats protocol metric.",
  "trademark": "Illustrative schematic aligned to the CompTIA Network+ (N10-009) exam domain topics. CompTIA and Network+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "nodes": [
    {
      "id": "lpm",
      "label": "1. Longest Prefix Match",
      "sub": "/24 beats /16"
    },
    {
      "id": "ad",
      "label": "2. Admin Distance (AD)",
      "sub": "Lower trust value wins"
    },
    {
      "id": "metric",
      "label": "3. Protocol Metric",
      "sub": "Cost / hop count"
    },
    {
      "id": "fwd",
      "label": "4. Forward Packet",
      "sub": "Next-hop egress"
    }
  ],
  "steps": [
    {
      "label": "1. Compare prefix length first",
      "note": "A /24 route always wins over a /16 route for matching destinations regardless of protocol.",
      "activeNodes": [
        "lpm"
      ]
    },
    {
      "label": "2. Break prefix ties with AD",
      "note": "For identical prefixes, Static (AD 1) beats OSPF (AD 110) and RIP (AD 120).",
      "activeNodes": [
        "ad"
      ]
    },
    {
      "label": "3. Break same-protocol ties with metric",
      "note": "Within one routing protocol, the lowest metric (cost, bandwidth, or hops) wins.",
      "activeNodes": [
        "metric"
      ]
    },
    {
      "label": "4. Install and forward",
      "note": "The winning route populates the forwarding table (FIB) and forwards packets to the next hop.",
      "activeNodes": [
        "fwd"
      ]
    }
  ]
}
```

## Trace route selection with longest prefix match and AD

For the company the engineer reviews the routing table before making a decision:

```
R-HQ# show ip route
S    10.2.0.0/24 [1/0] via 192.0.2.2
S    10.3.0.0/24 [1/0] via 192.0.2.6
C    10.1.0.0/24 is directly connected, GigabitEthernet0/1
S*   0.0.0.0/0 [1/0] via 198.51.100.1
```

With a new link the engineer would need several more static routes on every router, plus a plan to remove them if a link fails. Instead OSPF is enabled on all five routers:

```
router ospf 1
 router-id 1.1.1.1
 network 10.1.0.0 0.0.0.255 area 0
 network 192.0.2.0 0.0.0.255 area 0
 passive-interface GigabitEthernet0/1
```

`passive-interface` stops Hellos on the user LAN while still advertising the network. After convergence the table shows learned routes:

```
O    10.2.0.0/24 [110/20] via 192.0.2.2, 00:02:14, GigabitEthernet0/0
O    10.3.0.0/24 [110/30] via 192.0.2.6, 00:02:14, GigabitEthernet0/2
```

`O` marks OSPF routes, `110` is the administrative distance and `20` the cost. The engineer corrects the slow path by setting the interface cost so the direct link has the lower total. On Linux hosts and servers you verify the same logic:

```
$ ip route
default via 10.1.0.1 dev eth0
10.1.0.0/24 dev eth0 proto kernel scope link src 10.1.0.25
$ ip route get 10.3.0.15
10.3.0.15 via 10.1.0.1 dev eth0 src 10.1.0.25
```

For a backup default route to a secondary ISP the engineer adds a floating static route with AD 250:

```
ip route 0.0.0.0 0.0.0.0 203.0.113.1 250
```

It stays out of the table while the primary route (AD 1 or learned via BGP) exists, and takes over automatically if that route disappears.

### Choosing a routing method

| Situation | Choice |
|---|---|
| Single exit, stub site | Static default route |
| Backup path for a static route | Floating static route |
| Several sites, mixed vendors | OSPF |
| Very small, legacy | RIP v2 |
| Connect to ISPs or cloud, apply policy | BGP |

Verify neighbor states, area IDs, authentication keys, and matching hello/dead timers whenever OSPF routers get stuck below FULL adjacency during planned maintenance windows.

:::predict A router learns `10.10.0.0/16` via OSPF and `10.10.4.0/24` via RIP. Which route wins for destination `10.10.4.55`?
The `/24` RIP route wins because longest prefix match always takes precedence over administrative distance when comparing different prefix lengths.
:::

:::warning Avoid trusting administrative distance before checking prefix length
- **Forgetting the return route.** Packets reach the destination but replies have nowhere to go.
- **Mixing up AD and metric.** AD ranks sources, metric ranks paths.
- **Static routes that point to the wrong next hop.** The next hop must be reachable on a directly connected network.
- **Overlapping or unsummarized prefixes.** Longest prefix match picks the more specific route, which can attract traffic unexpectedly.
- **Running routing protocols on user ports.** Use passive interfaces and authentication to prevent rogue neighbours.
- **Assuming RIP scales.** The hop limit of 15 caps the network diameter.
:::

:::exam-lens Distinguish dynamic routing families, metrics, and selection rules
- Explain longest prefix match, default route and routing table sources.
- Compare static and dynamic routing and name a use for floating static routes.
- Classify RIP, OSPF, EIGRP and BGP as distance vector, link state or path vector, and IGP or EGP.
- Use administrative distance and metric to predict the route that is installed.
- Identify OSPF areas and BGP autonomous systems in a scenario.

Key takeaways:

- Routers forward by longest prefix match and fall back on the default route.
- Static routes are simple but do not adapt, and dynamic protocols adapt but need design.
- OSPF is a link-state IGP using cost, BGP is a path-vector EGP between autonomous systems.
- Administrative distance picks the protocol and the metric picks the path.
- A floating static route is a backup with a higher distance.
:::
