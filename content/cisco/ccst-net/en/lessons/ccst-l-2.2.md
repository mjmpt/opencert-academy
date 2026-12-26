---
id: ccst-l-2.2
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-2.2]
lang: en
title: "IPv4 subnet formats and slash notation"
summary: "Identify IPv4 subnet formats using subnet masks, slash notation, network and broadcast addresses, broadcast domains, and calculator method."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Windows Commands)"
    checked: 2026-12-09
    expect: ["subnet mask", "default gateway", "Dynamic Host Configuration Protocol (DHCP)"]
  - url: https://www.rfc-editor.org/rfc/rfc1918.txt
    title: "Address Allocation for Private Internets (RFC 1918)"
    checked: 2026-12-09
    expect: ["private address space"]
  - url: https://man7.org/linux/man-pages/man8/ip-address.8.html
    title: "ip-address(8) Linux manual page"
    checked: 2026-12-09
    expect: ["protocol address management", "ip address command"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A technician inherits a switch closet with no documentation. One PC shows 192.168.10.77 with mask 255.255.255.0. Another shows 192.168.11.20 with the same mask. A printer at 192.168.10.250 refuses traffic from the second PC yet works for the first. A junior assumes the printer is broken. Subnet arithmetic says otherwise: the first PC and printer share a network, the second PC sits on the neighbouring network, and traffic between them needs a router. Slash notation compresses that arithmetic into one number, and the exam expects fluent conversion between masks and prefix lengths.
:::

## What you need to know

### Network, broadcast, and usable host range

An IPv4 address has 32 bits written as four decimal octets. A subnet mask marks which bits belong to the network part and which belong to the host part. A mask bit of 1 means network. A mask bit of 0 means host. The network address has all host bits set to zero. The broadcast address has all host bits set to one. Usable host addresses sit between those two for ordinary subnets. For example 192.168.10.0/24 has mask 255.255.255.0, network 192.168.10.0, broadcast 192.168.10.255, and usable hosts 192.168.10.1 to 192.168.10.254.

Slash notation states the count of network bits. /24 means 24 network bits and 8 host bits, giving 256 addresses in total and 254 ordinarily usable. /25 means 25 network bits and 7 host bits, giving 128 addresses and 126 usable, and it splits a former /24 into .0 and .128 networks. /16 gives 65536 addresses. /30 gives 4 addresses with 2 usable, a classic point to point router link size. Larger host counts need smaller prefix numbers, because fewer mask bits are spent on the network part.

Hosts must agree on address and mask together. A host at 192.168.10.77/24 believes 192.168.10.250 is local. A host at 192.168.11.20/24 believes the same printer is remote and sends its frames to a default gateway. If no router path exists, communication fails even with perfect cabling. Mismatched masks are a classic subtle fault: one side says local, the other side says remote, and one direction of traffic may still appear to work through a router while the other fails.

### Broadcast domains and the role of the mask

A broadcast domain is the set of interfaces that receive a layer 2 broadcast frame. Switches forward broadcasts out every port in the same VLAN. Routers do not forward ordinary broadcasts between subnets. One subnet normally equals one broadcast domain, although a VLAN design can map several subnets onto one broadcast domain in poor practice. DHCP broadcast requests therefore stay inside the local subnet unless a relay agent forwards them. A PC that works only after a static address is set may be failing DHCP broadcast delivery across a routed boundary without a relay.

Subnetting splits one large network into smaller broadcast domains to limit broadcast traffic, improve addressing structure, and align with physical sites. Costs follow: each new subnet needs router interfaces or gateway addresses, address plans must avoid overlap, and summarisation needs thought for routing tables. Variable length subnet masking assigns different prefix lengths to different needs, such as /24 for a user VLAN, /27 for a small server group, and /30 for router links. Examination items reward calculating the block size from the interesting octet.

The interesting octet is the first octet where the mask is neither 0 nor 255. Block size equals 256 minus the mask value in that octet. With mask 255.255.255.192 the block size is 64, so networks begin at .0, .64, .128, and .192 in the last octet. With mask 255.255.224.0 the block size is 32 in the third octet. Network boundaries always fall on multiples of the block size. That single rule solves most calculator free items.

### Calculator method without a calculator

Step one: decide the needed host count. Add two for network and broadcast unless the item states a special case. Step two: choose host bits so that two raised to the host count, minus two, covers the need. Sixty hosts need seven host bits because 2 to the power 7 minus 2 equals 126, while six bits give only 62. Step three: prefix length equals 32 minus host bits. Step four: find the network by masking the address, or verify a candidate network by checking that it is a multiple of the block size.

Worked boundary checks catch errors. Address 192.168.10.130 with mask /25 belongs to network 192.168.10.128, broadcast 192.168.10.255, usable .129 to .254. The same address with /24 belongs to network 192.168.10.0. Address 10.20.30.40 with mask 255.255.255.224 has block size 32 in the last octet, so its network is .32 and broadcast is .63. Writing network, broadcast, first usable, and last usable for every subnet prevents off by one answers on exam paper and in ticket notes.

Documentation habits mirror the method. Record address, prefix length, mask, gateway, network, and broadcast for each subnet. Record which addresses are reserved for network devices, servers, printers, and DHCP pools. Reserve ranges so DHCP never hands out the gateway address. Most addressing incidents in small sites are documentation failures compounded by a mask typo on one device. The subnet calculator is a verification tool, never a substitute for understanding block boundaries.

## How it works in practice

Use Windows to read a live address and mask, then apply the block size rule to find its network and broadcast addresses by hand.

```
Windows address check
ipconfig

Hand calculation for 192.168.10.130 with mask 255.255.255.192
Block size in last octet: 256 minus 192 equals 64
Networks: .0, .64, .128, .192
130 falls in the .128 block
Network 192.168.10.128, broadcast 192.168.10.191
Usable range .129 to .190
```

The mask 255.255.255.192 is a /26. Host bits equal six, giving 64 addresses total and 62 usable. Address .130 sits inside the .128 network. A peer at .70 sits in the .64 network, so traffic between .130 and .70 crosses a router despite falling inside the same former /24 habit range. The calculation explains the printer behaviour in the scenario without touching the printer. Live ipconfig output supplies the address and mask inputs. Block arithmetic supplies the verdict.

| Prefix | Mask | Total addresses | Usable hosts |
| --- | --- | --- | --- |
| /16 | 255.255.0.0 | 65536 | 65534 |
| /24 | 255.255.255.0 | 256 | 254 |
| /25 | 255.255.255.128 | 128 | 126 |
| /26 | 255.255.255.192 | 64 | 62 |
| /30 | 255.255.255.252 | 4 | 2 |

:::predict Evidence: 192.168.10.77/24 reaches 192.168.10.250, while 192.168.11.20/24 does not. Which device handles traffic from the second PC to the printer?
The second PC treats the printer as remote because its /24 network is 192.168.11.0 and the printer is in 192.168.10.0/24. It sends the traffic to its default gateway. Confirm that the gateway has a route to the printer subnet and that the printer's return path uses a valid gateway. The address and mask evidence already rules out a same-subnet exchange; replacing the printer would not repair a missing routed path.
:::

:::warning Common pitfalls
- Treating the network address or broadcast address as an ordinary host address.
- Using class defaults instead of the stated mask.
- Forgetting the minus two for network and broadcast when sizing subnets.
- Assuming same first three octets always means same subnet. The mask decides.
- Handing static addresses inside the DHCP pool and creating duplicate address faults.
:::

:::exam-lens Exam focus
- Mask 1 bits are network bits. Mask 0 bits are host bits.
- Slash number counts network bits out of 32.
- Block size equals 256 minus the mask value in the interesting octet.
- Usable hosts normally equal total addresses minus two.
- One subnet normally equals one broadcast domain, and routers stop broadcasts.
:::

## Summary

- Every subnet needs network, broadcast, first usable, and last usable identified.
- Prefix length and mask are two notations for one boundary.
- Host sizing adds two, then rounds up to a power of two.
- Mismatched masks create one way local beliefs that fail in practice.
- DHCP pools must exclude gateways and reserved infrastructure addresses.
