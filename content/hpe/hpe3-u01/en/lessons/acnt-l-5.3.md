---
id: acnt-l-5.3
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-5.3]
lang: en
title: "IP routing basics"
summary: "Routers forward by longest prefix match, hop by hop. Connected routes cover attached subnets automatically. Static routes suit small networks and default gateways. No matching route means a dropped packet. Read the entry for the failing destination first."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Internet Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc1918.txt
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-12-09
    expect: ["Address Allocation for Private Internets"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A clinic adds a second subnet for imaging devices, and the new PCs reach the file server but never the internet. The gateway device answers pings, yet its routing table lacks a path beyond the local networks. Adding one static default route pointed at the provider fixes the clinic in minutes. The lesson is the routing table itself: routers know only what their tables say, and every entry is a claim about where a network lives.
:::

## What you need to know

### How routers forward

A router receives a packet, reads the destination IP address, and looks for the longest matching prefix in its routing table. Longest match wins over shorter matches, so a /24 route beats the 0.0.0.0/0 default route for destinations inside that /24. The chosen entry names a next hop or an exit interface, and the router builds a new layer 2 frame toward that next hop, decrementing TTL. Guards against loops come from TTL expiry and, where needed, route policy. Forwarding is hop by hop: each router repeats the decision independently, so paths can differ in each direction. Hosts participate only in the first decision, on link versus gateway. Exam stems give small routing tables and ask for the exit interface or next hop for a destination. Apply longest prefix match mechanically to the listed entries, including the default route when nothing longer matches. If no entry matches and no default exists, the packet drops and an ICMP unreachable may return.

### Connected, static and learned routes

Connected routes appear automatically for subnets attached to router interfaces, with the interface itself as the exit. Static routes are configured by an administrator naming network, prefix and next hop or interface, ideal for small networks and default routes toward providers. Learned routes arrive from routing protocols exchanging reachability between routers, scaling beyond manual entry. Administrative distance or metric breaks ties when multiple entries claim the same prefix from different sources, preferring directly connected, then static, then dynamic in typical defaults, with exact values varying by vendor. Floating statics with higher distance provide backup defaults. Exam fundamentals focus on recognising route types in show output and on the default route role. A table with only connected routes explains local success and remote failure instantly. A table with a static default explains internet reachability. A duplicate prefix entry raises the metric question, answered by longest match first, then preference values.

### Reading a route entry

A route entry carries destination prefix, next hop address, exit interface, metric or distance and age or type flags, in vendor specific layouts. Reading exercises give a table and a destination, expecting three answers: matched prefix, next hop and exit interface. Work them in order. Find every prefix containing the destination. Choose the longest prefix. Report its next hop and interface. Example entries: 192.168.10.0/24 connected on vlan10, 192.168.20.0/24 via 192.168.10.1 on vlan10, 0.0.0.0/0 via 203.0.113.1. A packet for 192.168.20.15 matches the /24 static and exits toward the next hop. A packet for 198.51.100.9 matches only the default. A packet for 192.168.10.5 matches the connected route. NAT at the edge translates private sources on the way out and reverses on return, which is why private addressing works publicly. Exam stems rarely require protocol internals beyond this reading skill and the longest match rule.

### Common routing faults

Four faults dominate. One: missing default route, so internet destinations drop at the first router. Two: wrong next hop IP, often not on link or pointing at a silent device, so ARP or forwarding fails at hop one. Three: wrong prefix length in a static route, summarising too broadly or too narrowly, capturing traffic that should take another exit. Four: asymmetric expectations, where return traffic lacks a route back because only the forward path was configured. Two way reachability needs entries on every router along both directions of travel. Diagnostics follow the table: show the route for the destination, ping the next hop, ping beyond by number. The clinic case was fault one compounded by fault four awareness: local routes existed, the default did not. Small networks live safely on connected plus static routes, which is why fundamentals exams emphasise them over protocol mathematics.

## How it works in practice

The clinic gateway table is read destination by destination. Each line applies longest prefix match before any device is touched.

```text
Clinic gateway routing table (simplified)
 192.168.10.0/24  connected   exit vlan10   (Accounts LAN)
 192.168.20.0/24  connected   exit vlan20   (Imaging LAN)
 198.51.100.0/30  connected   exit wan1     (provider link)
 (no default route was configured)

Destination decisions before fix
 192.168.20.15  -> longest match /24, exit vlan20 (works)
 203.0.113.5    -> no match, no default, dropped

Fix added
 ip route 0.0.0.0/0 198.51.100.2
Destination decisions after fix
 203.0.113.5    -> default route, next hop provider router
```

One static default route completed the table, and internet access followed for both subnets because return traffic from the provider side already routed to the clinic public address. The exercise generalises: read the table aloud for the failing destination, and the missing or wrong entry names itself. Routing questions are table reading questions with a story attached. Metric reading deserves one more pass. When two routes share a prefix length, the lower metric or administrative preference wins, which is how a floating static route waits behind a primary path until the primary next hop fails. Longest match decides between different prefix lengths before preference is consulted.

### Comparison

| Route type | Source | Typical use | Show output clue |
| --- | --- | --- | --- |
| Connected | Interface subnets automatically | Local LANs on the router | Exit interface, no next hop |
| Static | Administrator entry | Small nets, default routes, backups | Configured next hop |
| Default 0.0.0.0/0 | Static or DHCP learned | All unknown destinations | Matches everything unmatched |
| Learned dynamic | Routing protocol exchanges | Larger routed networks | Protocol code in the entry |

Longest prefix match first, preference values second. The default route wins only when nothing longer matches.

A routing table is evaluated against the destination, not the source subnet or the order in which entries appear on a screen. The address 192.168.40.200 lies inside both listed prefixes, so the more specific /25 wins. An address such as 192.168.40.50 matches the /24 but not the /25 and uses the connected route. Check the actual forwarding table after a route change because a configured route may be rejected when its next hop is unresolved. Also confirm return routing. A successful one-way trace does not prove that the destination can send replies back through a valid path.

:::predict A router has routes for 192.168.40.0/24 and 192.168.40.128/25. The latter uses a verified tunnel next hop. Where does traffic for 192.168.40.200 go?
It follows 192.168.40.128/25 because that is the longest matching prefix. The connected /24 is less specific.
:::

:::warning Common pitfalls
- Configuring local routes and forgetting the default route to the provider.
- Pointing a static route at a next hop outside the connected subnet.
- Summarising a static prefix too broadly and stealing another exit path.
- Testing only the forward path and ignoring return reachability.
- Reading the first table row instead of applying longest match.
:::

:::exam-lens Exam focus
- Apply longest prefix match to a given routing table.
- Distinguish connected, static, default and learned routes.
- Read next hop and exit interface from an entry.
- Diagnose missing default and wrong next hop faults.
:::

## Summary

- Routers forward by longest prefix match, hop by hop.
- Connected routes cover attached subnets automatically.
- Static routes suit small networks and default gateways.
- No matching route means a dropped packet.
- Read the entry for the failing destination first.
