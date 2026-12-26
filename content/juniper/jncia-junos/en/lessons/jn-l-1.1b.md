---
id: jn-l-1.1b
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-1.1]
lang: en
title: "IPv4 and IPv6 addressing, binary math, subnetting, supernetting and longest match"
summary: "How IPv4 and IPv6 addresses are built, how to convert decimal to binary, how to size and split subnets, how to summarize contiguous networks, and how a router picks the most specific route."
origin: ai-draft
sources:
  - url: https://learningportal.juniper.net/juniper/user_activity_info.aspx?id=14354
    title: "Junos, Associate (JNCIA-Junos) certification overview (Juniper)"
    checked: 2026-11-24
    expect: ["longest match routing"]
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR) (IETF)"
    checked: 2026-11-24
    expect: ["Classless Inter-domain Routing"]
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture (IETF)"
    checked: 2026-11-24
    expect: ["IPv6 Addressing Architecture"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A junior engineer at a regional ISP picks up a ticket: "New customer ACME-17 needs 50 hosts. Use free space in 10.20.30.0/24. Also check why traffic to 10.20.30.10 goes to the wrong customer." The router already has routes for 10.20.0.0/16 (an old aggregate toward the core) and 10.20.30.0/26 (an existing customer). The engineer must pick a mask, confirm which route wins for 10.20.30.10, and propose a summary route for the core. The same ticket asks for an IPv6 /64 for the new customer from 2001:db8:10::/48. This lesson walks through every calculation.
:::

## What you need to know

### IPv4 address structure

An IPv4 address has 32 bits, written as four decimal octets such as 10.20.30.10. A **prefix length** (/26) or **subnet mask** (255.255.255.192) says how many leading bits belong to the network. The rest identify a host. Classless addressing (CIDR, RFC 4632) lets the network boundary sit at any bit, not only at /8, /16 or /24 as in the old class system.

Special ranges to recognize: private space 10.0.0.0/8, 172.16.0.0/12 and 192.168.0.0/16; loopback 127.0.0.0/8; link-local 169.254.0.0/16; documentation ranges such as 192.0.2.0/24.

### Decimal to binary

Each octet has eight bit positions worth 128, 64, 32, 16, 8, 4, 2 and 1. To convert, subtract the largest value that fits and mark a 1, then continue.

- 192 = 128 + 64 = `11000000`
- 224 = 128 + 64 + 32 = `11100000`
- 30 = 16 + 8 + 4 + 2 = `00011110`

A mask is always a run of ones followed by zeros, so the possible octet values are 0, 128, 192, 224, 240, 248, 252, 254 and 255.

### Sizing a subnet

Usable IPv4 hosts in a subnet = 2^(host bits) minus 2. The two removed addresses are the network address (all host bits 0) and the broadcast address (all host bits 1). A /31 is a special case for point-to-point links (RFC 3021), and a /32 is a single host route, often used for loopback addresses.

| Prefix | Mask | Host bits | Usable hosts | Block size in last octet |
|---|---|---|---|---|
| /24 | 255.255.255.0 | 8 | 254 | 256 |
| /25 | 255.255.255.128 | 7 | 126 | 128 |
| /26 | 255.255.255.192 | 6 | 62 | 64 |
| /27 | 255.255.255.224 | 5 | 30 | 32 |
| /28 | 255.255.255.240 | 4 | 14 | 16 |
| /29 | 255.255.255.248 | 3 | 6 | 8 |
| /30 | 255.255.255.252 | 2 | 2 | 4 |

The **block size** (256 minus the mask octet) tells you where subnets start: a /26 starts at .0, .64, .128 and .192.

### Supernetting (aggregation)

Supernetting combines contiguous networks into one shorter prefix. It keeps routing tables small and hides detail from the core. Two /24 networks can be summarized into one /23 only if they are contiguous and the first one starts on a /23 boundary: 10.20.0.0/24 and 10.20.1.0/24 become 10.20.0.0/23, but 10.20.1.0/24 and 10.20.2.0/24 cannot form a single /23.

### Longest match routing

A destination may match several routes. The router uses the route with the **longest prefix**, the most specific one. Route preference and metrics only matter between routes for the same prefix. Longest match is decided first.

### IPv6 address structure

An IPv6 address has 128 bits, written as eight groups of four hexadecimal digits separated by colons (RFC 4291). Leading zeros in a group may be dropped, and one run of all-zero groups may be replaced by `::`, once per address. So `2001:0db8:0010:0000:0000:0000:0000:0001` becomes `2001:db8:10::1`. The normal subnet size is /64, which leaves 64 bits for the interface identifier. Common types: global unicast (2000::/3), link-local (fe80::/10, on every IPv6 interface), unique local (fc00::/7) and multicast (ff00::/8). IPv6 has no broadcast address.

## How it works in practice

### Step 1: pick the IPv4 mask

The customer needs 50 hosts. Five host bits give 30 usable addresses, not enough. Six host bits give 62, enough. So the prefix is 32 minus 6 = /26, mask 255.255.255.192.

```text
10.20.30.0/24 split into /26 blocks (block size 64):
  10.20.30.0/26     hosts .1 to .62     broadcast .63    (in use: existing customer)
  10.20.30.64/26    hosts .65 to .126   broadcast .127   <- free, assign to ACME-17
  10.20.30.128/26   hosts .129 to .190  broadcast .191
  10.20.30.192/26   hosts .193 to .254  broadcast .255

Longest match for 10.20.30.10:
  10.20.0.0/16      matches (16 bits)
  10.20.30.0/26     matches (26 bits)   <- chosen, longest prefix
  0.0.0.0/0         matches (0 bits)

Summary for the core:
  10.20.30.0/24 and 10.20.31.0/24 -> 10.20.30.0/23 (30 is even, so it starts a /23)
```

### Step 2: explain the "wrong customer" report

10.20.30.10 sits inside 10.20.30.0/26, so traffic goes to the existing customer on that /26. That is correct behavior, not a fault: the address belongs to that customer's block. The ticket's note was based on the /16, which only matters for addresses that no longer route.

### Step 3: verify on Junos

```text
user@edge> show route 10.20.30.10

inet.0: 812 destinations, 820 routes (812 active, 0 holddown, 0 hidden)

10.20.30.0/26      *[Static/5] 3w2d 04:11:20
                    > to 192.0.2.6 via ge-0/0/2.0
```

`show route` with an address returns the most specific matching route, which is longest match in action. Adding `exact` (`show route 10.20.30.0/26 exact`) shows only that exact prefix.

### Step 4: the IPv6 /64

From 2001:db8:10::/48 there are 16 bits between /48 and /64, so 65,536 possible /64 subnets: 2001:db8:10:0::/64 through 2001:db8:10:ffff::/64. The team assigns 2001:db8:10:17::/64 to ACME-17, matching the customer number for readability.

:::predict Junos reports `10.20.30.0/26` as the active match for destination `10.20.30.10`; the routing table also contains `10.20.0.0/16`. Which route explains the current forwarding, and why?

**Answer:** The `10.20.30.0/26` route is more specific and therefore wins by longest match. Preference is compared only between routes for the same prefix, not between this /26 and the /16.
:::

```oca-lab
{
  "id": "jn-l-1.1b-subnet-and-longest-match",
  "type": "branch",
  "title": "Resolve the customer subnet and route",
  "prompt": "Use the supplied synthetic prefix and route evidence to make the address plan.",
  "trademark": "Illustrative JNCIA-Junos learning exercise using synthetic values.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The route table contains `10.20.0.0/16` toward the core and `10.20.30.0/26` toward an existing customer. A lookup for `10.20.30.10` selects the /26. Which explanation is correct?",
      "choices": [
        {
          "label": "The /16 must win because an aggregate is preferred over a customer route.",
          "verdict": "avoid",
          "outcome": "The router already selected a more specific matching prefix; an aggregate does not override longest match.",
          "explain": "Longest prefix is selected before route preference is compared."
        },
        {
          "label": "The existing customer\u2019s `10.20.30.0/26` wins because it is the most specific matching route.",
          "verdict": "best",
          "outcome": "The target is within that block, so forwarding it to the existing customer is consistent with the route table.",
          "explain": "`10.20.30.10` is inside the /26, which matches 26 destination bits instead of 16.",
          "next": "second"
        },
        {
          "label": "The free `10.20.30.64/26` block wins because it was reserved for ACME-17.",
          "verdict": "avoid",
          "outcome": "The destination `.10` is outside the `.64/26` block; the future allocation cannot match it.",
          "explain": "Check the network and host ranges before choosing a matching route."
        }
      ]
    },
    "second": {
      "prompt": "ACME-17 needs 50 usable IPv4 addresses from `10.20.30.0/24`. The `.0/26` block is already in use. Which allocation fits without overlapping it?",
      "choices": [
        {
          "label": "Assign `10.20.30.0/26`, since its 62 usable addresses meet the host count.",
          "verdict": "avoid",
          "outcome": "The size is sufficient, but that exact block belongs to the existing customer and would overlap its allocation.",
          "explain": "A valid subnet must meet capacity and be unused in the address plan."
        },
        {
          "label": "Assign `10.20.30.128/27`, because it provides 30 usable addresses.",
          "verdict": "avoid",
          "outcome": "The block is free but cannot serve 50 hosts.",
          "explain": "Choose the smallest free prefix with at least 50 usable host addresses."
        },
        {
          "label": "Assign `10.20.30.64/26`, which has 62 usable addresses and is a free aligned block.",
          "verdict": "best",
          "outcome": "The address range `.65` through `.126` fits 50 hosts and does not overlap the existing `.0/26`.",
          "explain": "A /26 has six host bits and 62 usable addresses; `.64` is a /26 boundary."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Forgetting the minus 2.** 2^6 is 64, but only 62 addresses are usable in a /26.
- **Starting a subnet on the wrong boundary.** 10.20.30.50/26 is a host address, not a subnet start. The subnet is 10.20.30.0/26.
- **Summarizing non-contiguous or misaligned ranges.** A summary that covers networks you do not own can attract traffic you cannot deliver.
- **Using preference to explain a longest match result.** A /26 static route and a /16 OSPF route are different prefixes. Preference is never compared between them.
- **Compressing IPv6 with `::` twice.** It can appear only once in an address, or the address becomes ambiguous.
- **Expecting IPv6 broadcast.** There is none; IPv6 uses multicast for one-to-many delivery.
:::

:::exam-lens Exam focus
- Convert between decimal, binary and prefix length for masks.
- Choose the smallest prefix that fits a host count and list the resulting subnets.
- Decide whether networks can be summarized, and into which prefix.
- Pick the route a router uses for a destination when several prefixes match.
- Recognize valid IPv6 notation and the standard /64 subnet size.
:::

## Summary

- IPv4 addresses have 32 bits; the prefix length marks the network part.
- Usable hosts = 2^(host bits) minus 2; block size shows where subnets start.
- Supernetting joins contiguous, aligned networks into a shorter prefix.
- Longest match picks the most specific route, before preference is considered.
- IPv6 addresses have 128 bits in hex groups, with `::` allowed once; /64 is the normal subnet.
- `show route <address>` on Junos shows the route that longest match selects.
