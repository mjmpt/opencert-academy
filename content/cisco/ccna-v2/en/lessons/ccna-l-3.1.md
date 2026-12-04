---
id: ccna-l-3.1
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-3.1]
lang: en
title: "Reading a routing table: codes, prefix, administrative distance, metric and default route"
summary: "How IOS chooses the next hop for a packet using longest prefix match, administrative distance and metric, how to read each field of show ip route and show ipv6 route, and when the default route is used."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-24
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR) (IETF)"
    checked: 2026-11-24
    expect: ["Classless Inter-domain Routing"]
  - url: https://www.rfc-editor.org/rfc/rfc2328
    title: "RFC 2328, OSPF Version 2 (IETF)"
    checked: 2026-11-24
    expect: ["OSPF Version 2"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A ticket arrives from the branch team: "Traffic to the payroll server 172.16.5.20 goes over the backup WAN link instead of the fiber." The branch router has a default route to the internet, an OSPF route to 172.16.0.0/16 learned over the fiber, a static route to 172.16.5.0/24 that someone added during a test last month pointing at the backup link, and an EIGRP route to 172.16.5.0/24 from an old partner connection. You must read the routing table, say which entry the router uses for 172.16.5.20, and explain why, before anyone changes the configuration in tonight's change window.

## What you need to know

### What a routing table is for

A router forwards each packet by looking up its destination address in the routing table. Each entry says: for this prefix, send the packet to this next hop, out this interface. The table is built from three kinds of sources: directly connected networks, static routes an administrator typed, and routes learned from routing protocols such as OSPF. Only the best route for each prefix is installed in the table, and the lookup then picks among the installed routes.

### Reading one line

```text
O     172.16.0.0/16 [110/3] via 10.1.1.2, 00:12:44, GigabitEthernet0/0/1
```

| Field | Value | Meaning |
|---|---|---|
| Code | `O` | Learned by OSPF |
| Prefix and mask | `172.16.0.0/16` | The destination range this entry covers |
| `[110/3]` | AD 110, metric 3 | Administrative distance, then the protocol's metric |
| `via 10.1.1.2` | Next hop | The neighbor router that gets the packet |
| `00:12:44` | Age | How long the route has been in the table |
| `GigabitEthernet0/0/1` | Exit interface | Where the packet leaves |

### Common route codes

| Code | Source |
|---|---|
| `C` | Connected network on an up interface |
| `L` | Local: the router's own interface address, as a /32 (IPv4) or /128 (IPv6) |
| `S` | Static route |
| `S*` | Static default route, candidate default |
| `O` | OSPF intra-area |
| `O IA` | OSPF inter-area |
| `O E2`, `O E1` | OSPF external routes |
| `D` | EIGRP |
| `B` | BGP |

The legend at the top of `show ip route` lists all codes, so you do not need to memorize rare ones.

### The decision order

1. **Longest prefix match.** For each packet, the router uses the most specific installed route that contains the destination. A /24 beats a /16, and a /16 beats the default /0, whatever protocol each came from.
2. **Administrative distance (AD).** When two sources offer the *same* prefix and length, the source with the lower AD wins, and only that route is installed.
3. **Metric.** When one protocol knows several paths to the same prefix, the lowest metric wins. Equal metrics can be installed together for equal-cost load balancing.

Steps 2 and 3 decide what enters the table. Step 1 decides which table entry a packet uses.

### Default administrative distances

| Source | AD |
|---|---|
| Connected | 0 |
| Static | 1 |
| eBGP | 20 |
| EIGRP (internal) | 90 |
| OSPF | 110 |
| RIP | 120 |
| EIGRP (external) | 170 |
| iBGP | 200 |
| Unusable | 255 |

AD is local to the router and is never sent to neighbors. You can change it, which is how floating static routes work.

### Metrics

Each protocol has its own metric, so metrics from different protocols are not compared. OSPF uses **cost**, calculated by default as a reference bandwidth of 100 Mbps divided by the interface bandwidth, and summed along the path. With the default reference, every link of 100 Mbps or faster gets cost 1, which is why many networks raise the reference bandwidth.

### The default route

The default route `0.0.0.0/0` (IPv4) or `::/0` (IPv6) matches every destination, but it is the least specific route possible. It is used only when nothing more specific matches. IOS shows it as the **gateway of last resort** at the top of the table. Without a default route and without a matching entry, the router drops the packet and may send an ICMP unreachable message.

### IPv6 tables

`show ipv6 route` uses the same logic and similar codes. Next hops are often **link-local** addresses (`fe80::`), with the exit interface shown, because routing protocols for IPv6 use link-local addresses between neighbors.

## How it works in practice

You collect the table on the branch router:

```text
Branch# show ip route
Gateway of last resort is 203.0.113.1 to network 0.0.0.0

S*    0.0.0.0/0 [1/0] via 203.0.113.1
      10.0.0.0/8 is variably subnetted, 2 subnets, 2 masks
C        10.1.1.0/30 is directly connected, GigabitEthernet0/0/1
L        10.1.1.1/32 is directly connected, GigabitEthernet0/0/1
O     172.16.0.0/16 [110/3] via 10.1.1.2, 00:12:44, GigabitEthernet0/0/1
      172.16.0.0/16 is variably subnetted
S        172.16.5.0/24 [1/0] via 198.51.100.2
```

### Working the decision

- The EIGRP route to 172.16.5.0/24 does not appear. Static and EIGRP offered the same /24; static has AD 1, EIGRP has AD 90, so only the static route was installed.
- For 172.16.5.20, three installed routes match: the default /0, the OSPF /16 and the static /24. Longest prefix match picks the /24.
- The /24 points at 198.51.100.2, the backup link. That explains the ticket.

### Confirming for one destination

```text
Branch# show ip route 172.16.5.20
Routing entry for 172.16.5.0/24
  Known via "static", distance 1, metric 0
  Routing Descriptor Blocks:
  * 198.51.100.2
```

This command shows exactly which entry a destination uses, with AD and next hop. It is faster and safer than reading the whole table by eye.

### The fix

Removing the leftover test route in the change window lets the OSPF /16 cover the payroll server again:

```text
Branch(config)# no ip route 172.16.5.0 255.255.255.0 198.51.100.2
```

After the change, `show ip route 172.16.5.20` should show "Known via ospf 1, distance 110" and next hop 10.1.1.2. The EIGRP /24 would then appear, because it no longer competes with a lower-AD static, and it would win by longest match. So the team also removes the stale partner EIGRP route before closing the ticket, and checks the result again.

## Common pitfalls

- **Comparing AD before prefix length.** Longest match comes first. A /24 from any source beats a /16 from a source with lower AD.
- **Comparing metrics across protocols.** An OSPF cost and an EIGRP metric are on different scales; AD decides between protocols.
- **Reading `[110/3]` backwards.** The first number is AD, the second is the metric.
- **Forgetting hidden competitors.** A route that lost on AD is not shown; removing the winner can bring it into the table.
- **Assuming the default route is always used.** It is used only when no more specific route matches.

## Exam focus

- Read a `show ip route` or `show ipv6 route` line and name the source, prefix, AD, metric, next hop and exit interface.
- Pick the route a packet uses with longest match, then AD, then metric.
- Recall the default ADs for connected, static, OSPF and the other common sources.
- Identify the gateway of last resort and when it applies.
- Explain why a route offered by a protocol is missing from the table.

## Summary

- The routing table holds the best route per prefix from connected, static and dynamic sources.
- A packet uses the longest matching prefix in the table.
- Between sources for the same prefix, the lowest administrative distance wins.
- Within one protocol, the lowest metric wins, and equal metrics can share traffic.
- The default route matches everything and is used only as a last resort.
