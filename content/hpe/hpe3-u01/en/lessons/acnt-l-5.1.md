---
id: acnt-l-5.1
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-5.1]
lang: en
title: "IPv4 addressing and subnetting"
summary: "IPv4 addresses pair with a mask that splits network and host bits. Network and broadcast addresses are reserved in every subnet. Borrowed bits create subnets at power of two step sizes. RFC 1918 ranges cover private LAN addressing. Plan tables prevent assignment errors before configuration starts."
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
A small law firm grows from one network of 30 hosts to four departments that must not share broadcast space. The technician must carve the existing 192.168.10.0/24 into four subnets, leave room to grow, and document network, gateway and broadcast addresses for each department. One arithmetic slip here assigns the network address to a PC and breaks the whole plan.
:::

## What you need to know

### IPv4 address structure

An IPv4 address is 32 bits written as four decimal octets. The address splits into a network part and a host part according to the subnet mask, a row of one bits then zero bits. Common notation pairs the address with CIDR prefix length, such as 192.168.10.25/24, meaning 24 network bits and 8 host bits. Host bits determine capacity: 8 host bits give 256 addresses, minus network and broadcast gives 254 usable hosts. Every subnet reserves its all zeros host portion as the network address and its all ones host portion as the broadcast address. Usable host addresses sit between those two reserved values. The first usable address commonly serves as the default gateway. Exam arithmetic always starts with that split. Identify mask, count host bits, compute capacity, then locate network and broadcast ends before assigning any host. Stems that skip the mask are testing whether you notice the missing fact rather than guessing an assignment.

### Private and public ranges

RFC 1918 reserves private ranges for networks that are not routed on the public internet: 10.0.0.0/8, 172.16.0.0/12 covering 172.16.0.0 to 172.31.255.255, and 192.168.0.0/16. Office and home LANs use these ranges with NAT translating them to a public address at the edge. Public ranges are globally unique and routable. Loopback 127.0.0.0/8 names the local host itself, with 127.0.0.1 as the classic test address. Link local 169.254.0.0/16 appears when DHCP fails and the host self assigns in its absence of configuration. Multicast occupies 224.0.0.0/4. Exam stems use ranges as identification exercises: given an address, classify it as private, public, loopback or link local. The boundary traps are the second octet of the 172.16 block, where only 16 to 31 are private, and the link local range, which signals a DHCP failure story rather than a designed address plan.

### Subnetting method

Subnetting subdivides one network by borrowing host bits for subnet identity. A /26 borrows two bits from a /24, creating four subnets of 64 addresses each, stepping by 64 in the interesting octet. The reliable method runs in fixed order. Write the mask as bits and count host bits. Compute addresses per subnet as two to the power of host bits. Compute step size as 256 minus the interesting mask octet when the boundary falls inside an octet. List network addresses by stepping. Mark broadcast as network plus size minus one. Usable range sits strictly between. Test plausibility at each stage: step sizes must be powers of two, broadcast of one subnet precedes network of the next, and gateway choices fall inside usable ranges. Written bit rows prevent the classic errors, such as assigning .64 as a host in a /26 whose network is .64, when .64 is reserved. The exam rewards method written down over mental speed.

### Reading an address plan

A good plan document lists, per subnet: network address, mask or prefix, broadcast address, gateway address, usable range and allocated hosts. Reading such a table answers most operational questions. Is 192.168.10.70 inside the third department subnet? Compare it with the listed range. Which address is the gateway? The plan says. Does a host with mask /25 seeing a server on the other half explain a failure? Yes, because the halves are different subnets needing a gateway. Overlaps and gaps in the plan are findings in themselves during audits. Static devices such as printers and servers deserve fixed addresses inside the usable range, recorded on the plan, while DHCP scopes carve the remaining pool with reservations where stability matters. Exam stems present plan fragments and ask for the missing or wrong value. Work from the table structure, not from memory of handy numbers, and verify every candidate host address against network and broadcast boundaries.

## How it works in practice

The law firm plan is carved from 192.168.10.0/24 into four /26 subnets. The working follows the fixed method: mask, size, step, boundaries.

```text
Base network 192.168.10.0/24 -> four /26 subnets
 Mask /26: host bits 6, addresses per subnet 64, step 64

 Subnet 1 (Accounts):   network .0    usable .1 to .62    broadcast .63
 Subnet 2 (Cases):      network .64   usable .65 to .126   broadcast .127
 Subnet 3 (Admin):      network .128  usable .129 to .190  broadcast .191
 Subnet 4 (Future):     network .192  usable .193 to .254  broadcast .255

 Gateway in each subnet: first usable address (.1, .65, .129, .193)
 Static printers: recorded inside usable ranges, outside DHCP pools
Check: broadcast .63 then network .64, no gaps, no overlaps
```

Each department of 30 hosts fits inside 62 usable addresses with growth room to spare. The reserved future subnet avoids renumbering when the fifth team arrives. Notice what the plan prevents: no host receives a network or broadcast address, every gateway sits inside its subnet, and DHCP pools can now be scoped per department without overlap. That documented certainty is the deliverable, more than the arithmetic itself. VLSM extends the same method when departments need unequal sizes. Allocate the largest subnet first, then step downward, always aligning each network address to its size boundary. The exam may test that ordering indirectly by presenting a plan where a small subnet was carved from the middle of a larger need.

### Comparison

| Prefix | Mask | Usable hosts | Step in last octet |
| --- | --- | --- | --- |
| /24 | 255.255.255.0 | 254 | 256 |
| /25 | 255.255.255.128 | 126 | 128 |
| /26 | 255.255.255.192 | 62 | 64 |
| /27 | 255.255.255.224 | 30 | 32 |
| /28 | 255.255.255.240 | 14 | 16 |

Host count halves with each borrowed bit. Choose the prefix from required hosts plus growth, then verify boundaries.

Keep the calculation visible in the ticket. A /26 leaves six host bits, so each block contains 64 addresses. In the last octet, boundaries occur at 0, 64, 128, and 192. The two addresses therefore share the 128 block. The all-zero host value is the network identifier and the all-one value is the broadcast, so the endpoints cited are usable. A route would not repair a local layer 2 or neighbor-resolution problem. If the switch table places the endpoints in different VLANs, compare that membership with the address plan before moving a port.

:::predict A host at 10.44.18.130/26 cannot reach 10.44.18.190/26. Neither address is duplicated and the plan confirms both values. Are these hosts in different subnets?
No. Both addresses fall in 10.44.18.128/26, with usable hosts .129 through .190. Check local VLAN membership, link state, and neighbor resolution rather than adding a route.
:::

:::warning Common pitfalls
- Assigning the network or broadcast address to a host interface.
- Forgetting to subtract network and broadcast when counting usable hosts.
- Borrowing bits without recomputing step size in the interesting octet.
- Treating 172.20.x.x and 172.40.x.x as equally private.
- Placing a gateway outside the subnet it serves.
:::

:::exam-lens Exam focus
- Split addresses into network and host parts using the mask.
- Compute subnet size, step, network and broadcast boundaries.
- Classify private, loopback and link local ranges.
- Verify a host address against usable ranges in a plan.
:::

## Summary

- IPv4 addresses pair with a mask that splits network and host bits.
- Network and broadcast addresses are reserved in every subnet.
- Borrowed bits create subnets at power of two step sizes.
- RFC 1918 ranges cover private LAN addressing.
- Plan tables prevent assignment errors before configuration starts.
