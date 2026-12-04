---
id: ccna-l-1.3b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.3]
lang: en
title: "Subnetting and VLSM: calculating subnets, hosts per subnet and an address plan"
summary: "A repeatable method to find the network, broadcast and usable range for any prefix, split a block into equal subnets, and plan variable-length subnets for a small enterprise."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR)"
    checked: 2026-11-23
    expect: ["Classless Inter-domain Routing"]
  - url: https://www.rfc-editor.org/rfc/rfc3021
    title: "RFC 3021, Using 31-Bit Prefixes on IPv4 Point-to-Point Links"
    checked: 2026-11-23
    expect: ["31-Bit Prefixes"]
  - url: https://www.rfc-editor.org/rfc/rfc5737
    title: "RFC 5737, IPv4 Address Blocks Reserved for Documentation"
    checked: 2026-11-23
    expect: ["Documentation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A company receives 192.168.40.0/24 for a new branch. The branch needs a user network with 100 hosts, a voice network with 50 phones, a server network with 20 hosts, a management network with 10 devices and two point-to-point router links. Your task is to divide the /24 so that nothing overlaps and all networks fit, and to document each range so the help desk can use it.

## What you need to know

### The method

Subnetting is arithmetic on the **interesting octet**, the octet where the mask stops being 255 or 0. Follow these steps for any address and prefix:

1. Write the prefix. Find the interesting octet.
2. The **block size** is 256 minus the mask value in that octet.
3. The **network address** is the largest multiple of the block size that is less than or equal to the address in that octet.
4. The **broadcast address** is the network address plus block size minus 1 (in that octet).
5. **Usable range**: network plus 1 up to broadcast minus 1.

Useful mask table for the last octet:

| Prefix | Mask (last octet) | Block size | Usable hosts |
|---|---|---|---|
| /24 | 0 | 256 | 254 |
| /25 | 128 | 128 | 126 |
| /26 | 192 | 64 | 62 |
| /27 | 224 | 32 | 30 |
| /28 | 240 | 16 | 14 |
| /29 | 248 | 8 | 6 |
| /30 | 252 | 4 | 2 |
| /31 | 254 | 2 | 2 (point-to-point, RFC 3021) |
| /32 | 255 | 1 | single host |

### Example 1: find the subnet of a host

Host 172.16.45.200/20. A /20 mask is 255.255.240.0. The interesting octet is the third. Block size is 256 minus 240, which is 16. Multiples of 16: 32, 48. The third octet is 45, so the network is 172.16.32.0. The broadcast is 172.16.47.255. Usable range is 172.16.32.1 to 172.16.47.254.

### Example 2: how many subnets and hosts

Borrowing bits from a /24 to get at least 6 subnets: 2^3 = 8, so borrow 3 bits and use /27. Each subnet has 2^5 minus 2, which is 30 usable hosts.

### Variable-length subnet masks (VLSM)

**VLSM** means using different prefix lengths inside one block so each subnet is sized for its need. Procedure:

1. List subnets by size, largest first.
2. Choose the smallest block that holds each requirement plus the two reserved addresses.
3. Assign blocks in order, starting at the beginning of the address space, each aligned on its block size.
4. Stop and check nothing overlaps.

Aligning matters: a /26 must start on a multiple of 64.

## How it works in practice

The branch plan from 192.168.40.0/24.

| Network | Hosts needed | Prefix chosen | Block | Network address | Usable range | Broadcast |
|---|---|---|---|---|---|---|
| Users | 100 | /25 (126) | 128 | 192.168.40.0 | .1 to .126 | .127 |
| Voice | 50 | /26 (62) | 64 | 192.168.40.128 | .129 to .190 | .191 |
| Servers | 20 | /27 (30) | 32 | 192.168.40.192 | .193 to .222 | .223 |
| Management | 10 | /28 (14) | 16 | 192.168.40.224 | .225 to .238 | .239 |
| Link A | 2 | /30 | 4 | 192.168.40.240 | .241 and .242 | .243 |
| Link B | 2 | /30 | 4 | 192.168.40.244 | .245 and .246 | .247 |

Free space remains from 192.168.40.248 to .255 for growth. Every block starts on a multiple of its size, and each ends where the next one starts.

Apply the plan on the branch router. The SVI for users takes the first usable address as the gateway:

```
BR1(config)# interface Vlan10
BR1(config-if)# description USERS
BR1(config-if)# ip address 192.168.40.1 255.255.255.128
BR1(config-if)# interface Vlan20
BR1(config-if)# description VOICE
BR1(config-if)# ip address 192.168.40.129 255.255.255.192
BR1(config-if)# interface GigabitEthernet0/0/1
BR1(config-if)# description LINK-A-TO-HQ
BR1(config-if)# ip address 192.168.40.241 255.255.255.252
BR1(config-if)# no shutdown
```

Verify:

```
BR1# show ip interface brief | include Vlan|Gi0/0/1
Vlan10             192.168.40.1    YES manual up     up
Vlan20             192.168.40.129  YES manual up     up
GigabitEthernet0/0/1 192.168.40.241 YES manual up    up
BR1# show ip route connected
C        192.168.40.0/25 is directly connected, Vlan10
C        192.168.40.128/26 is directly connected, Vlan20
C        192.168.40.240/30 is directly connected, GigabitEthernet0/0/1
```

Summarization is the other side of the same method. If a router at HQ must advertise the whole branch, it advertises 192.168.40.0/24 as a single route because the plan keeps all branch networks inside one aligned block. Plans that scatter small subnets across many blocks defeat summarization.

### Example 3: the same method with a shorter prefix

Host 10.77.130.9/18. The mask is 255.255.192.0, so the interesting octet is the third and the block size is 256 minus 192, which is 64. Multiples of 64 are 0, 64, 128, 192. The third octet 130 sits in the block that starts at 128. The network is 10.77.128.0, the broadcast is 10.77.191.255, and the usable range is 10.77.128.1 to 10.77.191.254. That is 2^14 minus 2, which is 16,382 hosts. Notice that the broadcast address ends in .255 and the third octet is 191, so a host at 10.77.191.255 is the broadcast, not a host. A common exam trick is to give an address ending in .255 or .0 that is still a valid host because the prefix is shorter than /24. In 10.77.130.255/18 the address is a normal host. Always check the whole range, not only the last octet.

### Point-to-point links

For a link between two routers a /30 wastes two addresses. RFC 3021 allows a /31, which has no network or broadcast address and gives exactly two usable addresses. In IOS XE it is configured as `ip address 192.168.40.240 255.255.255.254`. Use it only when you have confirmed both ends support it.

### Checking an overlap quickly

Two prefixes overlap if one contains the other. 192.168.40.128/26 covers .128 to .191. A host at 192.168.40.150 belongs to Voice. If someone configures 192.168.40.150/27 elsewhere, the ranges overlap and routing becomes ambiguous.

## Common pitfalls

- **Starting small subnets first.** Placing the /30 links first blocks alignment of larger blocks. Allocate largest to smallest.
- **Unaligned blocks.** A /26 at .32 is invalid, because .32 is not a multiple of 64.
- **Forgetting growth.** Size for the next two years, not the day-one count.
- **Using /31 where the platform or peer does not support it.** Check both ends. /30 is always safe on point-to-point links.
- **Wrong gateway convention.** Pick the first or last usable address and keep it consistent in all subnets.
- **Misreading the interesting octet.** For /20 it is the third octet, not the fourth.

## Exam focus

- Compute network, broadcast and usable range for a given address and prefix, also for prefixes shorter than /24.
- Choose the smallest prefix that fits a host count.
- Build a VLSM plan with no overlap from a requirements list.
- Spot a configuration with a wrong mask or an address that is not usable (network or broadcast).

## Summary

- Block size is 256 minus the mask in the interesting octet. Networks start at multiples of it.
- Usable hosts equal 2^h minus 2, except /31 links and /32 hosts.
- VLSM assigns the largest subnets first and aligns each block.
- A plan kept in one aligned block summarizes into a single route.
- Check for overlap before you commit a plan to devices.
