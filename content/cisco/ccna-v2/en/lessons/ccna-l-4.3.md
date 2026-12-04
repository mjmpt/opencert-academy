---
id: ccna-l-4.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.3]
lang: en
title: "NAT and PAT on IOS XE: static, dynamic and overload"
summary: "Inside and outside, local and global addresses, configuring static NAT, dynamic NAT and PAT on IOS XE, reading the translation table, and the common reasons translation fails."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc3022
    title: "RFC 3022, Traditional IP Network Address Translator (IETF)"
    checked: 2026-11-25
    expect: ["Network Address Port Translation"]
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-11-25
    expect: ["10.0.0.0"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A small company has 80 PCs on 192.168.1.0/24, a web server at 192.168.1.10 that customers must reach from the internet, and an ISP link with one public address on the router interface (203.0.113.5) plus one spare public address (203.0.113.6). After a router replacement last weekend, PCs can browse only intermittently and the web server cannot be reached from outside. The ticket asks you to configure NAT correctly on the new IOS XE router and leave the verification output.

## What you need to know

### Why NAT exists

Private IPv4 ranges from RFC 1918 (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16) are not routed on the internet. NAT rewrites the source address of outgoing packets to a public address, and reverses the change for replies. **PAT** (also called NAT overload or NAPT) also rewrites ports, so many inside hosts share one public address.

### The four address terms

| Term | Meaning | Example |
|---|---|---|
| **Inside local** | Real address of the inside host | 192.168.1.25 |
| **Inside global** | Public address that represents the inside host | 203.0.113.5 |
| **Outside local** | How the outside host appears to inside hosts | 93.184.216.34 |
| **Outside global** | Real address of the outside host | 93.184.216.34 |

"Local" is the view from inside; "global" is the view from outside. In normal designs the outside local and outside global addresses are the same.

### Types of NAT

| Type | Mapping | Use |
|---|---|---|
| **Static NAT** | One inside local to one inside global, permanent, both directions | Servers reachable from outside |
| **Static PAT** (port forwarding) | One public address and port to one inside address and port | Publish one service without a spare public IP |
| **Dynamic NAT** | Inside hosts take free addresses from a pool, one to one while in use | Rare today; pool runs out |
| **PAT (overload)** | Many inside hosts to one public address, tracked by port | Internet access for a whole site |

### Marking inside and outside

Every NAT configuration starts by telling the router which interfaces face inside and outside. Translation happens as packets move between them.

```text
interface GigabitEthernet0/0/1
 description LAN
 ip nat inside
interface GigabitEthernet0/0/0
 description ISP
 ip nat outside
```

### Static NAT

```text
ip nat inside source static 192.168.1.10 203.0.113.6
```

Static PAT for one port, sharing the interface address:

```text
ip nat inside source static tcp 192.168.1.10 443 203.0.113.5 443
```

### Dynamic NAT

```text
access-list 1 permit 192.168.1.0 0.0.0.255
ip nat pool PUB 203.0.113.20 203.0.113.30 netmask 255.255.255.0
ip nat inside source list 1 pool PUB
```

The ACL selects which inside addresses may be translated. When all pool addresses are in use, new hosts cannot get out until an entry times out.

### PAT

```text
access-list 1 permit 192.168.1.0 0.0.0.255
ip nat inside source list 1 interface GigabitEthernet0/0/0 overload
```

PAT can also use a pool: `ip nat inside source list 1 pool PUB overload`. Each session is tracked by its inside address and port and mapped to a unique port on the public address.

### Translation timeouts

Dynamic and PAT entries do not live forever. The router removes an entry after a period without traffic, with different default timeouts for TCP, UDP and DNS sessions. Static entries never time out. Timeouts explain why a dynamic NAT pool frees up again after users go idle, and why `show ip nat translations` looks different from one minute to the next. If a long-lived application session drops after a quiet period, a translation timeout is one thing to check.

### NAT and the order of operations

On an IOS router an inbound ACL on the inside interface is checked before translation, so it must match the private inside local addresses. An ACL on the outside interface sees the public inside global addresses. Writing the ACL for the wrong side of the translation is a common reason a correct NAT configuration still seems broken.

## How it works in practice

### What was wrong

```text
Router# show running-config | include ip nat
 ip nat outside
 ip nat inside
ip nat inside source list 1 pool PUB
ip nat pool PUB 203.0.113.5 203.0.113.5 netmask 255.255.255.252
```

Three faults:

1. The `ip nat inside` and `ip nat outside` commands were on the wrong interfaces after the replacement: the LAN was outside and the ISP was inside.
2. The PCs used dynamic NAT with a one-address pool and no `overload`, so only one PC at a time could translate. That explains "intermittent".
3. There was no static NAT for the web server.

### The corrected configuration

```text
interface GigabitEthernet0/0/1
 no ip nat outside
 ip nat inside
interface GigabitEthernet0/0/0
 no ip nat inside
 ip nat outside
!
no ip nat inside source list 1 pool PUB
no ip nat pool PUB
ip nat inside source list 1 interface GigabitEthernet0/0/0 overload
ip nat inside source static 192.168.1.10 203.0.113.6
```

The ISP must route 203.0.113.6 to the router, which it does because both addresses are in the customer's assigned block.

### Reading the translation table

```text
Router# show ip nat translations
Pro  Inside global       Inside local         Outside local       Outside global
---  203.0.113.6         192.168.1.10         ---                 ---
tcp  203.0.113.6:443     192.168.1.10:443     198.51.100.7:52114  198.51.100.7:52114
tcp  203.0.113.5:1025    192.168.1.25:51000   93.184.216.34:443   93.184.216.34:443
tcp  203.0.113.5:1026    192.168.1.31:49822   93.184.216.34:443   93.184.216.34:443
```

- The first line is the permanent static entry for the server.
- The second is a customer session to the web server.
- The last two are PAT: two PCs share 203.0.113.5 with different ports.

`show ip nat statistics` shows hits, misses and the inside and outside interfaces, which is a quick way to confirm the interface roles. `clear ip nat translation *` clears dynamic entries after a change.

## Common pitfalls

- **Inside and outside reversed** on the interfaces. Check `show ip nat statistics`.
- **ACL that does not match the inside hosts**, for example a wrong wildcard mask.
- **Missing `overload`.** Dynamic NAT without overload gives one address per host.
- **No return route** to the public address on the ISP side.
- **Forgetting static NAT for servers.** PAT alone does not allow sessions started from outside.

## Exam focus

- Define inside local, inside global, outside local and outside global.
- Configure static NAT, dynamic NAT with a pool, and PAT with overload on IOS XE.
- Mark interfaces with `ip nat inside` and `ip nat outside`.
- Read `show ip nat translations` and `show ip nat statistics`.
- Troubleshoot translations that do not happen or that run out.

## Summary

- NAT maps private addresses to public ones; PAT adds port mapping so many hosts share one address.
- Inside local is the real private address; inside global is the public address that represents it.
- Static NAT publishes servers; PAT with overload gives a whole site internet access.
- Interface roles and the ACL that selects inside hosts must be right.
- The translation table and statistics show whether NAT works as designed.
