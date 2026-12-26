---
id: acnt-l-5.5
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-5.5]
lang: en
title: "IPv6 addressing essentials"
summary: "IPv6 uses 128 bits in eight hex groups. Leading zeros drop and one :: may compress zero runs. Link local fe80::/10 stays on one link. SLAAC builds global addresses from advertisements. Multicast and Neighbor Discovery replace broadcast and ARP."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc8200.txt
    title: "RFC 8200, Internet Protocol, Version 6 (IETF)"
    checked: 2026-12-09
    expect: ["Internet Protocol, Version 6"]
  - url: https://www.rfc-editor.org/rfc/rfc4861.txt
    title: "RFC 4861, Neighbor Discovery for IP Version 6 (IETF)"
    checked: 2026-12-09
    expect: ["Neighbor Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A university enables IPv6 in one lab and students report oddities at once: addresses have four times the groups of IPv4, two addresses seem to belong to each interface, and pinging the gateway uses a link local address. The technician explains the design in one sitting: 128 bit groups, global and link local addresses side by side, and autoconfiguration replacing manual setup for most hosts.
:::

## What you need to know

### 128 bit structure and notation

An IPv6 address is 128 bits, written as eight groups of four hexadecimal digits separated by colons. Three compression rules tame the notation. Leading zeros inside a group may be dropped, so 0DB8 becomes DB8. A single run of all zero groups may collapse to a double colon, used at most once per address, so 2001:0DB8:0000:0000:0000:0000:0000:0001 compresses toward 2001:db8::1. Case is insignificant. Prefix length follows slash notation exactly as in IPv4, with /64 the standard LAN prefix because 64 bits remain for the interface identifier. Link local addresses always begin fe80::/10. Global unicast today sits in 2000::/3 for most allocations. Exam items test compression legality, prefix splitting and range recognition. A double colon appearing twice is invalid. A group longer than four hex digits is invalid. Counting groups after expansion must return to eight.

### Address types and scopes

IPv6 keeps unicast uniqueness and replaces broadcast with multicast. Unicast categories include global unicast for internet reachability, unique local addresses in fc00::/7 for private style use inside an organisation, and link local addresses in fe80::/10 valid only on the connected link. Multicast addresses begin ff00::/8, with ff02::1 being all nodes on the link, ff02::2 all routers, and solicited node multicast derived from unicast addresses. The unspecified address :: is the IPv6 unspecified source, and loopback is ::1. Anycast shares one address among a group of servers, nearest wins by routing. Hosts normally hold several addresses at once: a link local always, plus one or more globals. Exam stems ask which address a host uses to reach the gateway on its own link, answered by link local, and which categories survive routing across the internet, answered by global unicast. Scope discipline, link versus site versus global, is the tested habit.

### Autoconfiguration and Neighbor Discovery

IPv6 hosts autoconfigure through SLAAC. The host forms a link local address itself, verifies uniqueness, then listens for Router Advertisements from local routers carrying the global prefix, flags and MTU details. Combining prefix with an interface identifier built from a stable or randomised method yields a global address without DHCP. DHCPv6 remains available for managed addressing and other configuration, while DNS information arrives by advertisement options or DHCPv6. Neighbor Discovery replaces ARP: routers advertise, hosts solicit neighbours with ICMPv6 multicast, duplicate address detection protects uniqueness, and redirects refine paths. Echo request and reply live in ICMPv6 as well, so ping6 style tests show the same user experience. The exam contrast chain is compact: no broadcast, no ARP, no NAT in the classic IPv4 sense because address abundance returns end to end uniqueness to normal practice, and privacy extensions randomise identifiers on client hosts. Statefulness varies by design choice, so stems specify SLAAC or DHCPv6 when it matters.

### IPv6 pitfalls and exam traps

Four traps recur. One: treating fe80 link local addresses as internet routable, when they are strictly confined to one link and often require a zone or interface scope on the host. Two: expecting a /64 everywhere is optional, when LAN design assumes /64 for SLAAC to function as specified. Three: reading compressed addresses carelessly and miscounting zero groups, especially with ::. at start or end. Four: importing IPv4 habits, such as hunting for a broadcast address that does not exist, or expecting NAT to hide hosts. Transition mechanisms such as dual stack operation, where each host runs IPv4 and IPv6 together, tunnelling variants, and translation devices exist for mixed estates, but fundamentals questions mainly test recognition that dual stack keeps both protocol stacks active. Troubleshooting mirrors IPv4 method with IPv6 tools: verify global and link local assignment, router advertisements, neighbor cache, and ping the gateway link local address to prove the first hop.

## How it works in practice

The lab address plan is written uncompressed first, then compressed by the rules. Each address is classified before use.

```text
Lab IPv6 plan (prefix 2001:db8:85a3::/64)
 Host global (uncompressed):
  2001:0db8:85a3:0000:0000:0000:0000:0025
 Host global (compressed):
  2001:db8:85a3::25
 Host link local (always on the interface):
  fe80::25 (scope: this link only)
 Gateway link local used for first hop tests:
  fe80::1
 Listener groups on the link:
  ff02::1 all nodes, ff02::2 all routers
Checks: expand :: -> exactly eight groups,
 one :: per address, unique local fc00::/7 stays internal
```

Compression changed nothing about the address, only its typing length, which the expansion check proves. Classification drove usage: the global address reaches the internet, the link local address proves the first hop and stays on the lab link. Students stopped hunting for a broadcast address once multicast groups took over listener duties. Notation fluency plus scope discipline covers most IPv6 fundamentals items. Address planning mirrors IPv4 discipline at larger scale. Document the allocated global prefix, the /64 handed to each LAN, and the link local habit for first hop tests. Teams that write the IPv6 plan down solve scope questions from the document instead of from memory.

### Comparison

| Address kind | Range | Scope | Typical role |
| --- | --- | --- | --- |
| Global unicast | 2000::/3 in current allocations | Internet wide | Normal host and server addresses |
| Link local | fe80::/10 | One link only | First hop, autoconfig, ND |
| Unique local | fc00::/7 | Organisation internal | Private style addressing |
| Multicast | ff00::/8 | Group defined by scope bits | Replaces broadcast jobs |
| Loopback | ::1/128 | This host | Local tests |
| Unspecified | ::/128 | No address yet | Source during autoconfiguration |

Classify by prefix first, then by scope. Valid notation always expands to eight groups.

Use the address scope as evidence. A link-local address supports communication on its directly attached link, including neighbor discovery and router interaction. It does not establish that the host received a usable global prefix or a default route. Check whether advertisements arrive, whether the host has completed duplicate address detection, and whether the expected prefix appears in its address list. If those items are correct but a remote destination fails, inspect route selection and policy. Do not disable Neighbor Discovery to test a problem that may be limited to DNS or upstream routing. IPv6 uses multicast for local discovery, so the absence of an IPv4-style broadcast is expected.

:::predict An IPv6 host pings its router at fe80::1 on the local interface but has only a link-local address and no default route. What should the technician inspect next?
Inspect Router Advertisements, the advertised prefix and flags, and host address configuration. A link-local ping proves first-hop communication only, not a global address or routed path.
:::

:::warning Common pitfalls
- Using a link local address as an internet destination.
- Writing :: twice in one address or leaving a group longer than four hex digits.
- Searching for an IPv6 broadcast address that does not exist.
- Assigning LAN prefixes other than /64 where SLAAC is expected.
- Confusing unique local fc00::/7 with globally routable space.
:::

:::exam-lens Exam focus
- Compress and expand IPv6 notation by the three rules.
- Classify global, link local, unique local and multicast ranges.
- Explain SLAAC and the Router Advertisement role.
- Contrast Neighbor Discovery with ARP and note no broadcast.
:::

## Summary

- IPv6 uses 128 bits in eight hex groups.
- Leading zeros drop and one :: may compress zero runs.
- Link local fe80::/10 stays on one link.
- SLAAC builds global addresses from advertisements.
- Multicast and Neighbor Discovery replace broadcast and ARP.
