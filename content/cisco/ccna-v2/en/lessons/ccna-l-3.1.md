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

:::brief Branch Routing Escalation: Payroll Traffic Taking the Backup WAN Instead of Primary Fiber
Branch users complain that payroll traffic to `172.16.5.20` crawls over the slow backup WAN link instead of primary fiber. `Branch` holds a default route (`0.0.0.0/0`), an OSPF route to `172.16.0.0/16` over fiber, a forgotten static route to `172.16.5.0/24` over the backup link, and a hidden EIGRP route to `172.16.5.0/24`. Applying **Longest Prefix Match**, **Administrative Distance (AD)**, and **Metric** in the exact IOS order solves the ticket cleanly.
:::

## Anatomy of a Cisco IOS XE routing table entry

```text
O     172.16.0.0/16 [110/3] via 10.1.1.2, 00:12:44, GigabitEthernet0/0/1
```

| Field | Example | Meaning |
|---|---|---|
| **Route Code** | `O` | Source protocol (`C` Connected, `L` Local `/32` or `/128`, `S` Static, `S*` Candidate Default, `O` / `O IA` / `O E2` OSPF, `D` EIGRP, `B` BGP) |
| **Prefix / Mask** | `172.16.0.0/16` | Destination address block covered |
| **`[AD / Metric]`** | `[110/3]` | **First number = Administrative Distance (`110`)**, **Second number = Protocol Metric (`3`)** |
| **Next Hop** | `via 10.1.1.2` | Upstream neighbor IP (in IPv6, typically neighbor's `FE80::` link-local IP) |
| **Age & Egress** | `00:12:44, Gi0/0/1` | Time in RIB and physical exit interface |

## The strict 3-rule forwarding & RIB selection order

Do not confuse **RIB installation** (deciding which routes enter the routing table) with **packet forwarding** (picking which installed route carries a packet):

1. **Packet Forwarding -> Longest Prefix Match (ALWAYS FIRST)**: compare every **installed** route whose prefix matches the destination IP and pick the **most specific (longest) mask** (`/32` > `/24` > `/16` > `/0`), **regardless of AD or routing protocol**.
2. **RIB Installation -> Lowest Administrative Distance (AD)**: when two *different* sources advertise the **exact same prefix and mask length** (e.g., Static `/24` vs EIGRP `/24`), only the lower-AD source enters the RIB. AD is strictly local to the router and never advertised to neighbors.
3. **RIB Installation -> Lowest Metric**: within the **same** routing protocol for the exact same prefix, lowest metric wins (e.g., OSPF cumulative cost = `Reference BW / Interface BW`; default Reference BW = `100 Mbps`, so 100M, 1G, and 10G all tie at cost `1` unless you raise `auto-cost reference-bandwidth`). Equal-cost routes install together for **ECMP load balancing**.

### Default Cisco IOS XE Administrative Distances (memorize)

| Route Source | Default AD |
|---|---|
| **Connected (`C`)** | **`0`** |
| **Static (`S`)** | **`1`** |
| **eBGP** | **`20`** |
| **Internal EIGRP (`D`)** | **`90`** |
| **OSPF (`O`)** | **`110`** |
| **IS-IS** | **`115`** |
| **RIP** | **`120`** |
| **External EIGRP (`D EX`)** | **`170`** |
| **iBGP** | **`200`** |
| **Unknown / Unusable** | **`255`** (never installed) |

The **Default Route (`0.0.0.0/0` in IPv4, `::/0` in IPv6)** is the **Gateway of Last Resort** (`S*`): it matches every address with length `0` and is chosen **only** when zero more-specific routes match. Without a match and without a default route, the router drops the packet and may send ICMP Destination Unreachable.

## Interactive Cisco IOS XE CLI console: trace why `172.16.5.20` takes the backup WAN on `Branch#`

Inspect `Branch#`'s RIB directly to see Longest Prefix Match and Administrative Distance in action:

```oca-lab
{
  "id": "ccna-l-3-1-rib-cli",
  "type": "terminal",
  "title": "Inspect Longest Prefix Match and AD on Cisco Router Branch",
  "prompt": "Branch#",
  "welcome": "Cisco IOS XE 17.9 Router Branch (lab console)\nTicket: Traffic to payroll server 172.16.5.20 rides backup WAN (198.51.100.2) instead of fiber (10.1.1.2).\nTry real IOS XE commands: show ip route, show ip route 172.16.5.20, show ip route ospf, show ip route static",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show ip route": "Gateway of last resort is 203.0.113.1 to network 0.0.0.0\n\nS*    0.0.0.0/0 [1/0] via 203.0.113.1\n      10.0.0.0/8 is variably subnetted, 2 subnets, 2 masks\nC        10.1.1.0/30 is directly connected, GigabitEthernet0/0/1\nL        10.1.1.1/32 is directly connected, GigabitEthernet0/0/1\nO     172.16.0.0/16 [110/3] via 10.1.1.2, 00:12:44, GigabitEthernet0/0/1\n      172.16.0.0/16 is variably subnetted\nS        172.16.5.0/24 [1/0] via 198.51.100.2",
    "show ip route 172.16.5.20": "Routing entry for 172.16.5.0/24\n  Known via \"static\", distance 1, metric 0\n  Routing Descriptor Blocks:\n  * 198.51.100.2\n      Route metric is 0, traffic share count is 1",
    "show ip route ospf": "O     172.16.0.0/16 [110/3] via 10.1.1.2, 00:12:44, GigabitEthernet0/0/1",
    "show ip route static": "S*    0.0.0.0/0 [1/0] via 203.0.113.1\nS     172.16.5.0/24 [1/0] via 198.51.100.2"
  },
  "tasks": [
    {
      "prompt": "Display the full IPv4 routing table with show ip route",
      "accept": ["^show\\s+ip\\s+route$"],
      "hint": "Run: show ip route",
      "success": "Spotted all three matching prefixes for 172.16.5.20: S* 0.0.0.0/0, O 172.16.0.0/16 (fiber 10.1.1.2), and S 172.16.5.0/24 (backup 198.51.100.2)."
    },
    {
      "prompt": "Ask IOS XE directly which route wins for destination 172.16.5.20 using show ip route 172.16.5.20",
      "accept": ["^show\\s+ip\\s+route\\s+172\\.16\\.5\\.20$"],
      "hint": "Run: show ip route 172.16.5.20",
      "success": "Confirmed 172.16.5.0/24 (static, AD 1) wins by Longest Prefix Match (/24 > /16 > /0) and routes via backup 198.51.100.2."
    },
    {
      "prompt": "Filter to OSPF-learned entries only using show ip route ospf",
      "accept": ["^show\\s+ip\\s+route\\s+ospf$"],
      "hint": "Run: show ip route ospf",
      "success": "Verified healthy OSPF route 172.16.0.0/16 [110/3] via 10.1.1.2. Remember to also remove the hidden EIGRP /24 competitor (AD 90) when deleting the stale static /24!"
    }
  ]
}
```

## Watch out for hidden AD competitors during remediation

Why did the EIGRP route to `172.16.5.0/24` not appear in `show ip route`? Because Static (`AD 1`) beat EIGRP (`AD 90`) for the **exact same `/24` prefix**, so EIGRP sat hidden outside the RIB. The instant you run `no ip route 172.16.5.0 255.255.255.0 198.51.100.2`, EIGRP's `172.16.5.0/24` pops into the RIB and **still beats OSPF's `172.16.0.0/16`** by Longest Prefix Match (`/24 > /16`). Always re-run `show ip route 172.16.5.20` after removing a stale route and clean up any hidden competing `/24` entry too.

### Recursive lookups, CEF forwarding, and IPv6 RIB parity

Three routing table mechanics appear repeatedly in real troubleshooting and CCNA scenarios:
- **Recursive next-hop resolution**: when a route shows `via 198.51.100.2` without an exit interface (`S 172.16.5.0/24 [1/0] via 198.51.100.2`), IOS XE performs a **recursive lookup** in the RIB to find which connected interface reaches `198.51.100.2`. If the WAN link holding `198.51.100.0/30` goes `down/down`, `198.51.100.2` becomes unresolvable and IOS XE withdraws the static route automatically.
- **Equal-Cost Multipath (ECMP) vs CEF per-destination hashing**: when two paths share the same prefix, same protocol, and identical lowest metric (for instance two OSPF `[110/3]` paths), IOS XE installs both next hops under one RIB entry and populates the **CEF (Cisco Express Forwarding) FIB** (`show ip cef 172.16.5.20`) so packets forward in hardware without interrupting CPU.
- **Reading `show ipv6 route`**: IPv6 follows the identical Longest Prefix Match -> Lowest AD -> Lowest Metric order (`show ipv6 route 2001:db8:acad:10::50`), using **`::/0`** for the default route, **`L .../128`** for local interface receive entries, and **`FE80::`** link-local addresses as dynamic routing next hops.

### Change-window verification and exam-option differentiation

Before closing the `Branch` payroll routing ticket, remove both the stale static `172.16.5.0/24` route and the backup EIGRP advertisement, then run `show ip route 172.16.5.20` to confirm IOS XE resolves `172.16.0.0/16 [110/3] via 10.1.1.2, GigabitEthernet0/0/1`, run `show ip cef 172.16.5.20` to confirm hardware adjacency, and verify bidirectional traffic with `traceroute 172.16.5.20 source <branch-lan-ip>`. On CCNA exam questions, immediately eliminate any choice that compares Administrative Distance before prefix length, compares raw OSPF cost against EIGRP composite metrics across protocols, or forgets that `/32` (`L`) host routes represent local router interface IPs rather than remote hosts.

Installed routes:
- `S* 0.0.0.0/0 [1/0] via 203.0.113.1`
- `S  10.20.0.0/16 [1/0] via 192.168.1.2`
- `D  10.20.30.0/24 [90/2816] via 192.168.2.2`
- `O  10.20.30.0/26 [110/20] via 192.168.3.2`

:::predict Decide which installed route forwards a packet to `10.20.30.5` before checking:
The router forwards via **`192.168.3.2` (`O 10.20.30.0/26`)**. Even though OSPF has the highest AD (`110`) and Static has AD `1`, **Longest Prefix Match ALWAYS wins first** (`/26 > /24 > /16 > /0`).
:::

:::warning Common routing table pitfalls on CCNA 200-301 v2.0
- **Comparing AD before prefix length**: AD only breaks ties between **identical** prefix lengths; a `/26` with AD `110` ALWAYS beats a `/24` with AD `1`.
- **Comparing metrics across different protocols**: OSPF cost (`3`) and EIGRP composite metric (`2816`) use completely different math; AD decides between protocols.
- **Reading `[110/3]` backwards**: first number is **AD** (`110`), second is **metric** (`3`).
- **Forgetting `L` local host routes (`/32` in IPv4, `/128` in IPv6)**: IOS XE installs both a `C` subnet route and an `L` host route for every active router interface IP.
- **Overlooking hidden lower-priority routes**: removing a static `/24` can immediately promote a previously hidden EIGRP/RIP `/24` into the RIB.
:::

:::exam-lens CCNA 200-301 v2.0 objective 3.1 routing table checklist
- Decode every field of `show ip route` and `show ipv6 route` (`C`, `L`, `S`, `S*`, `O`, `O IA`, `O E2`, `D`, `B`, `[AD/Metric]`, next-hop IP, exit interface).
- Apply **Longest Prefix Match -> Lowest AD -> Lowest Metric** accurately to any multi-route forwarding scenario.
- Recall default IOS XE ADs (`Connected 0`, `Static 1`, `eBGP 20`, `EIGRP 90`, `OSPF 110`, `RIP 120`, `External EIGRP 170`, `iBGP 200`) and verify single-destination selection with `show ip route <ip>`.
:::
