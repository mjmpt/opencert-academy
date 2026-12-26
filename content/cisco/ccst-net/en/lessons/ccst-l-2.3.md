---
id: ccst-l-2.3
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-2.3]
lang: en
title: "IPv6 addresses and prefix formats"
summary: "Identify IPv6 address types and prefix formats including compression, link local scope, loopback, global unicast, and autoconfiguration."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc8200.txt
    title: "Internet Protocol Version 6 Specification (RFC 8200)"
    checked: 2026-12-09
    expect: ["Internet Protocol Version 6", "IPv6 header"]
  - url: https://www.rfc-editor.org/rfc/rfc4861.txt
    title: "Neighbor Discovery for IP Version 6 (RFC 4861)"
    checked: 2026-12-09
    expect: ["Neighbor Discovery", "IPv6"]
  - url: https://www.rfc-editor.org/rfc/rfc4862.txt
    title: "IPv6 Stateless Address Autoconfiguration (RFC 4862)"
    checked: 2026-12-09
    expect: ["Stateless Address Autoconfiguration", "IPv6 addresses"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A modern laptop shows two addresses on one interface: a long hexadecimal address starting with 2400 and a shorter address beginning with fe80. A junior technician calls the second one invalid because it does not look like the addresses memorised from IPv4. Both are valid. One is a global unicast address routed across networks. The other is link local, usable only on the local link and paired with neighbor discovery. IPv6 removes NAT from the normal design, expands the address space beyond counting, and writes addresses in a wider hexadecimal form that rewards understanding compression rules.
:::

## What you need to know

### Format, compression, and leading zeros

An IPv6 address is 128 bits written as eight groups of four hexadecimal digits separated by colons, such as 2001:0db8:0000:0000:0000:ff00:0042:8329. Leading zeros inside a group may be omitted, so 2001:db8:0:0:0:ff00:42:8329 is the same address. One run of consecutive zero groups may be replaced by a double colon, once only in an address. The all zero address written as :: is the unspecified address. The loopback address is ::1. Compression errors in exam items include using :: twice, which makes the address ambiguous, or stretching a single zero group into :: where explicit zeros would be clearer.

Hexadecimal digits run 0 to 9 and a to f in each nibble. Each group holds 16 bits. Eight groups give the full 128 bits. Mixed notation with a trailing IPv4 address appears in transition contexts and should be recognised rather than feared. Case does not matter in hexadecimal groups. A prefix states the leading network bits, written as address slash length, such as 2001:db8:85a3::/48 for a site style allocation or 2400:cb00:2048:1::/64 for a single LAN. LANs commonly use /64, which leaves 64 interface identifier bits for hosts.

Prefix thinking replaces subnet mask thinking. Matching the first N bits decides whether two addresses share a network. A /64 LAN means the first four groups form the network part in typical allocations. Hosts build interface identifiers through stateless autoconfiguration, privacy extensions, or DHCPv6 assignment. Support staff read the prefix to decide local versus remote delivery, then use neighbor discovery to resolve the link local next hop.

### Address types and scopes

Global unicast addresses are routable across the internet, currently drawn from 2000::/3 in practice, with familiar allocations beginning 2001:, 2400:, and 2600:. Link local addresses begin with fe80::/10 and are valid only on one link. Every IPv6 interface has a link local address. Link local names often need a zone identifier on some systems when several interfaces exist, written with a percent sign and interface name on Linux style examples. Loopback ::1 never leaves the host. Unspecified :: appears as a source before an address exists. Multicast addresses begin with ff00::/8 and serve group delivery such as router solicitation and neighbor discovery.

Unique local addresses from fc00::/7 serve private style addressing inside one organisation. They are globally unique in the statistical sense yet not routed on the public internet. Documentation examples often use 2001:db8::/32, a reserved documentation prefix that must never appear in production. Exam items use documentation prefixes in scenarios, so recognise the reserved block by behaviour rather than treating every 2001 address as documentation. Production global addresses come from provider allocations.

Anycast addresses share one address among a group of servers, with routing delivering traffic to the nearest member. Broadcast does not exist in IPv6. Functions once served by broadcast, notably address resolution and router discovery, moved to multicast groups handled by neighbor discovery. A technician who searches IPv6 settings for a broadcast address will not find one, by design. Duplicate address detection still runs before an address is used, listening for conflicts on the link.

### Address assignment and neighbor discovery

Stateless address autoconfiguration, SLAAC, lets a host build a global address from a router advertised prefix plus a self formed interface identifier. Routers advertise prefixes in router advertisement messages. Hosts also form a link local address immediately and run duplicate address detection. DHCPv6 can supply addresses statefully, supply only DNS details while SLAAC supplies addresses, or run in a stateless mode for other parameters depending on flags. Managed flag and other configuration flag values in advertisements tell hosts which mode to follow.

Neighbor discovery replaces ARP with ICMPv6 messages. Neighbor solicitation asks who owns an address on the link. Neighbor advertisement answers with the link layer address. Router solicitation asks routers for prefixes and defaults. Router advertisement supplies them periodically and on request. Redirect messages inform a host of a better first hop on the same link. Ping for IPv6 still uses ICMPv6 echo, and firewall rules that block all ICMPv6 can break discovery and path message handling, unlike many IPv4 habits.

Dual stack hosts run IPv4 and IPv6 together. Happy eyeballs preferences in resolvers and browsers may try IPv6 first and fall back to IPv4. A site with broken IPv6 can therefore show delays while IPv4 answers fine, or the reverse. Support steps mirror IPv4 logic in IPv6 clothing: read global and link local addresses, read the default route, ping the gateway link local or global address, test name resolution, and inspect neighbor cache entries. The commands ip -6 address show and ip -6 neighbor show on Linux make each scope visible.

## How it works in practice

Inspect IPv6 scopes on Linux, then prove link local delivery to the gateway neighbor. Windows shows the same scopes inside ipconfig output.

```
Linux IPv6 checks
ip -6 address show
ip -6 route show
ip -6 neighbor show

Windows IPv6 check
ipconfig

Example global address
2400:cb00:2048:1:8d3:1ff:fe4e:5a7b /64
Default route via fe80 link local next hop
```

A global address beginning 2400 sits in global unicast space and is routable. The fe80 next hop is link local, which is correct for a first hop on the LAN. The neighbor cache should list the gateway MAC address against that link local entry after traffic flows. Pinging a global address by name tests DNS AAAA data plus discovery. Failure modes separate cleanly: no global address suggests advertisement or assignment faults, a global address with no route suggests gateway faults, and a resolved neighbor with no reply suggests link or firewall faults.

| Type | Prefix | Scope | Purpose |
| --- | --- | --- | --- |
| Global unicast | 2000::/3 in practice | Internet routable | Normal host addressing |
| Link local | fe80::/10 | One link | First hop and discovery |
| Loopback | ::1 | The host itself | Local testing |
| Multicast | ff00::/8 | Group delivery | Discovery and services |
| Unique local | fc00::/7 | One organisation | Private style addressing |

:::predict Evidence: the laptop has a global unicast address and a fe80 link local address on the same interface. Which address can support communication with a neighbor on the local link, and why is fe80 not invalid?
The fe80 address is valid for local-link communication and neighbor discovery. Its scope ends at that link, so it is not the address to use for a destination reached through a router. The global unicast address can be used for routed communication when the prefix and route permit it. Record both addresses with their scope instead of removing the link local address as a duplicate.
:::

:::warning Common pitfalls
- Using double colon twice in one address.
- Treating fe80 link local addresses as errors. Every interface has one.
- Searching IPv6 settings for a broadcast address. IPv6 uses multicast instead.
- Blocking all ICMPv6 at a firewall and breaking neighbor discovery.
- Confusing documentation prefix 2001:db8::/32 with a production allocation.
:::

:::exam-lens Exam focus
- IPv6 is 128 bits in eight hexadecimal groups.
- Double colon may appear once and compresses zero groups.
- Link local fe80::/10 is automatic on every interface.
- SLAAC builds global addresses from router advertisements.
- Neighbor discovery replaces ARP and uses ICMPv6.
:::

## Summary

- Prefix length decides local versus remote delivery.
- Global, link local, loopback, multicast, and unique local scopes must be named correctly.
- Duplicate address detection guards every new address.
- Dual stack faults can hide behind fallback between address families.
- Read the neighbor cache to prove link layer resolution in IPv6.
