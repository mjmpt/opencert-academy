---
id: ccna-l-3.2
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-3.2]
lang: en
title: "Troubleshooting IPv4 and IPv6 static routes: default, network, host and floating static"
summary: "Configuring each kind of static route on IOS for IPv4 and IPv6, the next hop forms and when each is needed, and the mistakes that make static routes fail silently, including a floating static that never takes over."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-24
  - url: https://www.rfc-editor.org/rfc/rfc8200
    title: "RFC 8200, Internet Protocol, Version 6 (IPv6) Specification (IETF)"
    checked: 2026-11-24
    expect: ["IPv6"]
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR) (IETF)"
    checked: 2026-11-24
    expect: ["Classless Inter-domain Routing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A branch router has a fiber link to the ISP and an LTE router as backup. Engineers configured a static default route via the fiber, a floating static default via LTE, a network route to a partner subnet and a host route to a monitoring server. Last week the fiber provider had an outage beyond the branch's own equipment. The fiber interface stayed up, traffic did not move to LTE, and the branch was offline for three hours. The incident review asks you to explain why, check the other static routes for hidden faults, and propose a fix for the next change window.

## What you need to know

### Why static routes still matter

Static routes are simple, predictable and use no protocol traffic. They are common for default routes toward an ISP, for stub sites with one exit, for backup paths and for host routes to specific servers. Their weakness is that they do not react to failures beyond the local interface unless you add tracking.

### Types of static route

| Type | IPv4 example | IPv6 example |
|---|---|---|
| **Default** | `ip route 0.0.0.0 0.0.0.0 203.0.113.1` | `ipv6 route ::/0 2001:db8:f::1` |
| **Network** | `ip route 10.80.0.0 255.255.0.0 10.1.1.2` | `ipv6 route 2001:db8:80::/48 2001:db8:1::2` |
| **Host** | `ip route 10.9.9.9 255.255.255.255 10.1.1.2` | `ipv6 route 2001:db8:9::9/128 2001:db8:1::2` |
| **Floating static** | `ip route 0.0.0.0 0.0.0.0 198.51.100.1 5` | `ipv6 route ::/0 2001:db8:e::1 5` |

IPv4 static routes use a dotted-decimal mask. IPv6 static routes use prefix length notation. The number at the end of a floating static is its administrative distance.

### Floating static routes

A **floating static** has a higher administrative distance than the primary route for the same prefix. While the primary is in the table, the floating route stays out. If the primary disappears, the floating route is installed. The AD must be higher than the primary's AD: above 1 for a primary static, above 110 if the primary is learned by OSPF.

### Next hop forms

| Form | Example | Notes |
|---|---|---|
| **Next-hop IP** | `ip route 10.80.0.0 255.255.0.0 10.1.1.2` | Router does a recursive lookup to find the exit interface |
| **Exit interface** | `ip route 10.80.0.0 255.255.0.0 Serial0/1/0` | Fine on point-to-point links; on Ethernet it makes the router ARP for every destination |
| **Fully specified** | `ip route 10.80.0.0 255.255.0.0 GigabitEthernet0/0/1 10.1.1.2` | Interface and next hop together |

For IPv6, a **link-local** next hop is only meaningful on one link, so it must be fully specified, for example `ipv6 route ::/0 GigabitEthernet0/0/0 fe80::1`.

### IPv6 prerequisites

A router does not forward IPv6 packets until `ipv6 unicast-routing` is configured. Without it, IPv6 static routes may appear in the configuration but the router behaves like a host.

### When a static route is installed

A static route with a next-hop IP is installed if the next hop is reachable through another route. A static route with an exit interface is installed while that interface is up. Neither checks the path beyond the next device. That is the root cause of the branch outage: the fiber interface stayed up, so the primary default route stayed in the table, and the floating static never floated.

### Tracking the real path

The usual fix is to tie the primary route to a reachability test. On IOS this is done with IP SLA and object tracking. IP SLA sends probes, a track object follows the probe result, and the static route is removed when the track goes down. This goes a little beyond the CCNA objectives, but it explains the failure you troubleshoot.

## How it works in practice

You start with the configuration and the table.

```text
Branch# show running-config | include ip route|ipv6 route
ip route 0.0.0.0 0.0.0.0 203.0.113.1
ip route 0.0.0.0 0.0.0.0 198.51.100.1 5
ip route 10.80.0.0 255.255.255.0 10.1.1.2
ip route 10.9.9.9 255.255.255.255 10.1.1.6
ipv6 route ::/0 fe80::1

Branch# show ip route static
S*    0.0.0.0/0 [1/0] via 203.0.113.1
      10.0.0.0/8 is variably subnetted
S        10.80.0.0/24 [1/0] via 10.1.1.2
```

### Faults found

1. **Default route never failed over.** Primary AD 1, floating AD 5 is correct, but nothing removes the primary when the ISP path fails beyond the interface.
2. **Partner route has the wrong mask.** The partner owns 10.80.0.0/16, but the route uses 255.255.255.0, so only 10.80.0.0/24 is covered. Hosts in 10.80.1.0 and above fall to the default route.
3. **Host route missing from the table.** 10.1.1.6 is not on any connected subnet, so the recursive lookup fails and the route is not installed. The correct next hop is 10.1.1.2.
4. **IPv6 default route is invalid.** A link-local next hop without an exit interface is rejected or never usable. It needs the interface.

### The corrected configuration

```text
ip sla 1
 icmp-echo 203.0.113.1 source-interface GigabitEthernet0/0/0
 frequency 10
ip sla schedule 1 life forever start-time now
track 1 ip sla 1 reachability
!
no ip route 0.0.0.0 0.0.0.0 203.0.113.1
ip route 0.0.0.0 0.0.0.0 203.0.113.1 track 1
ip route 0.0.0.0 0.0.0.0 198.51.100.1 5
no ip route 10.80.0.0 255.255.255.0 10.1.1.2
ip route 10.80.0.0 255.255.0.0 10.1.1.2
no ip route 10.9.9.9 255.255.255.255 10.1.1.6
ip route 10.9.9.9 255.255.255.255 10.1.1.2
no ipv6 route ::/0 fe80::1
ipv6 route ::/0 GigabitEthernet0/0/0 fe80::1
```

In a real network the probe target should be something beyond the ISP's first device, for example a server the provider agrees you may ping, so the test covers the path that failed.

### Verifying

```text
show ip route static
show ipv6 route static
show ip route 10.80.1.5
show track 1
```

During the next change window the team shuts the fiber interface on the ISP side in a test, watches `show track 1` go down, and confirms that `show ip route 0.0.0.0` now shows the LTE next hop with AD 5.

## Common pitfalls

- **Floating static with an AD lower than or equal to the primary.** It then competes with or replaces the primary.
- **Expecting a static route to detect a remote failure.** It stays while its next hop is resolvable or its interface is up.
- **Wrong mask.** The route installs, but for the wrong range, which is hard to spot without checking.
- **Unreachable next hop.** The route silently does not install; check with `show ip route static`.
- **IPv6 link-local next hop without an interface**, or forgetting `ipv6 unicast-routing`.

## Exam focus

- Configure and recognize default, network, host and floating static routes for IPv4 and IPv6.
- Explain why a floating static needs a higher AD than the primary route.
- Choose next-hop IP, exit interface or fully specified forms, including link-local IPv6 next hops.
- Troubleshoot a static route that is configured but not installed or not used.
- Remember that return routes are needed on the far side for two-way traffic.

## Summary

- Default routes use 0.0.0.0/0 or ::/0; host routes use /32 or /128.
- A floating static has a higher AD and enters the table only when the primary leaves.
- Static routes do not detect failures beyond the next hop unless you add tracking.
- IPv6 link-local next hops must include the exit interface.
- Check masks, next-hop reachability and return routes when a static route seems to do nothing.
