---
id: ccna-l-1.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.4]
lang: en
title: "IPv6 addressing: address types, prefix sizing, global unicast, link-local, ULA and multicast"
summary: "The structure of an IPv6 address, the address types you meet in a network, how prefixes are sized, and how to verify addresses on an interface."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc8200
    title: "RFC 8200, Internet Protocol, Version 6 (IPv6) Specification"
    checked: 2026-11-23
    expect: ["IPv6"]
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture"
    checked: 2026-11-23
    expect: ["Modified EUI-64"]
  - url: https://www.rfc-editor.org/rfc/rfc4193
    title: "RFC 4193, Unique Local IPv6 Unicast Addresses"
    checked: 2026-11-23
    expect: ["Unique Local"]
  - url: https://www.rfc-editor.org/rfc/rfc4861
    title: "RFC 4861, Neighbor Discovery for IP version 6"
    checked: 2026-11-23
    expect: ["Neighbor Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Your provider delivers a /48 IPv6 prefix. The security team wants IPv6 enabled on the campus routers, and a junior engineer asks why every interface already has an address starting with FE80 before anyone configured anything. You must explain the address types, pick prefix sizes for VLANs and links, and show the addresses on a router.

## What you need to know

### Notation

An IPv6 address is 128 bits, written as eight groups of four hexadecimal digits separated by colons. Two rules shorten it:

- Leading zeros in each group can be dropped.
- One run of all-zero groups can be replaced by `::`, once per address.

`2001:0db8:0000:0000:0000:0000:0000:0001` becomes `2001:db8::1`. The documentation prefix is 2001:db8::/32 (RFC 3849) and appears in examples.

### Structure and prefix length

The prefix length works like CIDR: `2001:db8:10:1::/64` says the first 64 bits are the network. Usual planning:

| Prefix | Use |
|---|---|
| /32 | Typical allocation to a service provider or large organization |
| /48 | Typical allocation to a site |
| /64 | One LAN or VLAN. Always /64 for SLAAC |
| /127 | Point-to-point links (some use /64 for simplicity) |
| /128 | A single host or loopback |

A /48 contains 65,536 subnets of /64, which is why IPv6 has no need for VLSM on LANs. Fix the subnet at /64 and number subnets in the fourth group.

### Address types

| Type | Prefix | Scope and use |
|---|---|---|
| **Global unicast (GUA)** | 2000::/3 | Routable on the Internet, like a public IPv4 address |
| **Link-local** | FE80::/10 | One link only, never routed. Used by neighbor discovery and routing protocol next hops |
| **Unique local (ULA)** | FC00::/7 (in practice FD00::/8) | Private use inside an organization (RFC 4193) |
| **Multicast** | FF00::/8 | One to many. Replaces broadcast |
| **Loopback** | ::1/128 | The local host |
| **Unspecified** | ::/128 | "No address yet" during startup |
| **Anycast** | From the unicast space | Same address on several devices, nearest one answers |

IPv6 has **no broadcast**. Functions that used broadcast now use multicast, such as FF02::1 (all nodes), FF02::2 (all routers) and FF02::5 and FF02::6 (OSPF routers, DRs).

### Link-local addresses

Every IPv6-enabled interface gets a link-local address automatically, unless you configure one. It is valid only on that link, so the same address can exist on many interfaces. When you ping a link-local address you must name the interface because the address alone is ambiguous. Routers use the neighbor's link-local address as the next hop in routing protocols and in static routes on multi-access links.

### Neighbor discovery

IPv6 replaces ARP with **Neighbor Discovery (ND)** over ICMPv6 (RFC 4861). Neighbor Solicitation and Neighbor Advertisement resolve addresses. Router Solicitation and Router Advertisement tell hosts the prefix, the gateway and flags. Solicitations go to the **solicited-node multicast** address (FF02::1:FFxx:xxxx) built from the last 24 bits of the target address.

## How it works in practice

Plan the campus from 2001:db8:acad::/48. Use the fourth group as the subnet number:

| Subnet | Prefix |
|---|---|
| Users VLAN 10 | 2001:db8:acad:10::/64 |
| Voice VLAN 20 | 2001:db8:acad:20::/64 |
| Servers VLAN 30 | 2001:db8:acad:30::/64 |
| Router link | 2001:db8:acad:ff00::/127 |

Enable IPv6 routing and configure an SVI:

```
R1(config)# ipv6 unicast-routing
R1(config)# interface Vlan10
R1(config-if)# ipv6 address 2001:db8:acad:10::1/64
R1(config-if)# no shutdown
R1(config-if)# end
```

Verify:

```
R1# show ipv6 interface brief
Vlan10                 [up/up]
    FE80::A2B4:39FF:FE12:3400
    2001:DB8:ACAD:10::1
GigabitEthernet0/0/0   [up/up]
    FE80::A2B4:39FF:FE12:3401
    2001:DB8:ACAD:FF00::
```

Two things to read. First, each interface has a link-local address (FE80::...) in addition to the global one. Second, `ipv6 unicast-routing` is what makes the device a router: it enables forwarding and sends Router Advertisements. Without it the device acts as a host and does not forward packets.

You can set the link-local address by hand to make it readable:

```
R1(config-if)# ipv6 address FE80::1 link-local
```

Ping a neighbor's link-local address. IOS XE asks for the output interface because the address alone does not say which link to use:

```
R1# ping FE80::2
Output Interface: GigabitEthernet0/0/0
```


### Reading an address

`2001:db8:acad:10::1/64`: network is `2001:db8:acad:10::` (first 64 bits), host part is `::1`. To find if two addresses share a /64, compare the first four groups.

### Prefix lengths that are not on a group boundary

Prefixes such as /56 or /60 appear in provider delegations. Each hexadecimal digit is 4 bits, so a /60 ends in the middle of the fourth group. Take 2001:db8:acad:1230::/60. The first 60 bits cover three full groups and the first digit of the fourth group, so the subnets inside it differ in the last hexadecimal digit of the fourth group: 2001:db8:acad:1230::/64 through 2001:db8:acad:123f::/64, sixteen /64 subnets. A /56 gives the last two digits of the fourth group, 256 subnets. When you split a prefix, count the bits you borrow in hex digits and write them in the right group.

### Checking the routing table

Connected and local routes appear for each address you configure. In IPv6 the routing table shows both the /64 and a /128 for the router's own address.

```
R1# show ipv6 route connected
C   2001:DB8:ACAD:10::/64 [0/0]
     via Vlan10, directly connected
L   2001:DB8:ACAD:10::1/128 [0/0]
     via Vlan10, receive
```

The code C is the connected network and L is the local address. A missing C route means the interface is down or has no address.

## Common pitfalls

- **Forgetting `ipv6 unicast-routing`.** The router has addresses but does not forward IPv6 or send Router Advertisements.
- **Using prefixes other than /64 on LANs that use SLAAC.** SLAAC needs a 64-bit interface identifier.
- **Compressing `::` twice.** Only one run of zeros can be replaced.
- **Pinging a link-local address without the interface.** It fails because the link is unknown.
- **Expecting IPv6 broadcast.** Use the all-nodes multicast address FF02::1 when you need to reach every host on a link.
- **Treating ULA as routable on the Internet.** It is private, like RFC 1918.

## Exam focus

- Identify an address type from its first bits (2000::/3, FE80::/10, FC00::/7, FF00::/8).
- Expand and compress addresses correctly and find the network portion for a given prefix length.
- Choose prefix sizes: /64 for LANs, /48 per site, /127 or /64 for links.
- Verify addresses with `show ipv6 interface brief` and explain the role of `ipv6 unicast-routing`.

## Summary

- IPv6 addresses are 128 bits. Drop leading zeros and replace one run of zeros with `::`.
- LANs use /64. A /48 site gets 65,536 of them.
- Link-local addresses are automatic and never routed. Global unicast addresses start with 2000::/3. ULA is FC00::/7.
- Multicast replaces broadcast. Neighbor Discovery replaces ARP.
- `ipv6 unicast-routing` turns the device into an IPv6 router.
