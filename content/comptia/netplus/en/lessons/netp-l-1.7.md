---
id: netp-l-1.7
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.7]
lang: en
title: "IPv4 addressing and subnetting"
summary: "Address classes, private and special ranges, CIDR notation, subnet masks and the arithmetic of splitting a network into subnets."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-11-23
    expect: ["private internets"]
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR) (IETF)"
    checked: 2026-11-23
    expect: ["prefix"]
  - url: https://www.rfc-editor.org/rfc/rfc3927
    title: "RFC 3927, Dynamic Configuration of IPv4 Link-Local Addresses (IETF)"
    checked: 2026-11-23
    expect: ["169.254"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief New floor runs out of IPv4 addresses after a flat /24 fills up
A growing company has been given the block `192.168.10.0/24` for its office and needs four separate networks: 50 staff, 25 servers and printers, 12 guests and a management network with 6 devices. The network engineer must split the single `/24` into subnets of the right sizes without overlap, and leave room to grow. Getting this wrong means devices that cannot reach each other or a block that runs out in six months.
:::

## Calculate IPv4 subnet masks, CIDR blocks, and usable hosts

### The anatomy of an IPv4 address

An IPv4 address is 32 bits, written as four octets in decimal, such as `192.168.10.37`. The **subnet mask** tells which bits identify the network and which identify the host. `255.255.255.0` has 24 ones followed by 8 zeros, written **/24** in CIDR (Classless Inter-Domain Routing) notation (RFC 4632). Everything in the network portion must match for two hosts to be on the same subnet. A host that finds the destination outside its subnet sends the packet to its default gateway.

### Classes and private ranges

Classful addressing is historical but names remain on the exam.

| Class | First octet | Default mask | Purpose |
|---|---|---|---|
| A | 1 to 126 | /8 | Very large networks |
| B | 128 to 191 | /16 | Medium networks |
| C | 192 to 223 | /24 | Small networks |
| D | 224 to 239 | n/a | Multicast |
| E | 240 to 255 | n/a | Reserved |

`127.0.0.0/8` is loopback (`127.0.0.1` points to the local host).

**Private addresses** (RFC 1918) are not routed on the public Internet and are reused by every organization:

| Range | CIDR | Addresses |
|---|---|---|
| 10.0.0.0 to 10.255.255.255 | 10.0.0.0/8 | 16,777,216 |
| 172.16.0.0 to 172.31.255.255 | 172.16.0.0/12 | 1,048,576 |
| 192.168.0.0 to 192.168.255.255 | 192.168.0.0/16 | 65,536 |

Other special ranges: `169.254.0.0/16` is link-local, automatically assigned when DHCP fails (APIPA, RFC 3927). `100.64.0.0/10` is shared address space for carrier-grade NAT. `224.0.0.0/4` is multicast. `0.0.0.0` means "this host" or "any", and `255.255.255.255` is the limited broadcast.

### The subnetting method

For any prefix length `n`:

- **Host bits** = 32 minus n.
- **Addresses per subnet** = 2^(host bits).
- **Usable hosts** = 2^(host bits) minus 2 (the network address and the broadcast address are reserved).
- **Block size** (increment) = 256 minus the interesting octet of the mask.

| Prefix | Mask | Block size | Usable hosts |
|---|---|---|---|
| /24 | 255.255.255.0 | 256 | 254 |
| /25 | 255.255.255.128 | 128 | 126 |
| /26 | 255.255.255.192 | 64 | 62 |
| /27 | 255.255.255.224 | 32 | 30 |
| /28 | 255.255.255.240 | 16 | 14 |
| /29 | 255.255.255.248 | 8 | 6 |
| /30 | 255.255.255.252 | 4 | 2 |
| /31 | 255.255.255.254 | 2 | 2 (point-to-point, RFC 3021) |

To find the network, broadcast and range for a host such as `192.168.10.77/26`: the block size is 64, so subnets start at 0, 64, 128 and 192. 77 falls in the block starting at 64. The network address is `192.168.10.64`, the broadcast is `192.168.10.127` (next block minus 1), and the usable range is `.65` to `.126`.

```oca-lab
{
  "id": "netp-l-1-7-subnet-26",
  "type": "subnet",
  "title": "Calculate an IPv4 /26 branch subnet",
  "prompt": "Compute the subnet mask, network address, broadcast address, and usable host count for the target CIDR block.",
  "trademark": "Simulated browser lab aligned to the CompTIA Network+ (N10-009) exam domain topics. CompTIA and Network+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "cidr": "192.168.10.64/26",
  "questions": [
    {
      "field": "mask",
      "label": "Subnet mask (dotted decimal)",
      "answer": "255.255.255.192",
      "explain": "26 network bits put 2 bits in the last octet: 128 + 64 = 192."
    },
    {
      "field": "network",
      "label": "Network address",
      "answer": "192.168.10.64",
      "explain": "Block size is 64, so .64 starts the second /26 subnet."
    },
    {
      "field": "broadcast",
      "label": "Broadcast address",
      "answer": "192.168.10.127",
      "explain": "Next subnet starts at .128, so broadcast is .127."
    },
    {
      "field": "hosts",
      "label": "Usable host addresses",
      "answer": "62",
      "explain": "64 total addresses minus network (.64) and broadcast (.127) equals 62."
    }
  ]
}
```

## Verify network IDs, broadcast addresses, and host ranges

Sort the requirements from largest to smallest and give each the smallest block that fits (variable length subnet masking, VLSM).

| Network | Hosts needed | Prefix | Block | Subnet |
|---|---|---|---|---|
| Staff | 50 | /26 (62 usable) | 64 | 192.168.10.0/26 |
| Servers | 25 | /27 (30 usable) | 32 | 192.168.10.64/27 |
| Guests | 12 | /28 (14 usable) | 16 | 192.168.10.96/28 |
| Management | 6 | /29 (6 usable) | 8 | 192.168.10.112/29 |

Verify there is no overlap: Staff covers .0 to .63, servers .64 to .95, guests .96 to .111, management .112 to .119. The remaining `192.168.10.120` to `.255` is free for growth. Note the management network needs exactly 6 hosts plus a gateway address, so 6 usable hosts is not enough once the gateway is counted. A careful engineer would choose /28 instead, giving 14 usable.

Now check the result on a host. On Windows:

```
C:\> ipconfig
Ethernet adapter Ethernet:
   IPv4 Address. . . . . . . . . . . : 192.168.10.37
   Subnet Mask . . . . . . . . . . . : 255.255.255.192
   Default Gateway . . . . . . . . . : 192.168.10.1
```

`192.168.10.37` with mask `.192` is in the block starting at 0, so the network is `192.168.10.0` and the gateway `.1` is in the same subnet. If the gateway were `192.168.10.65`, the host would not be able to reach it directly.

On Linux the same information appears with:

```
$ ip -br addr
eth0   UP   192.168.10.37/26
$ ip route
default via 192.168.10.1 dev eth0
192.168.10.0/26 dev eth0 proto kernel scope link src 192.168.10.37
```

A quick formula for the number of subnets: borrowing `b` bits from the host portion gives 2^b subnets. Splitting `/24` into `/26` borrows 2 bits, so 4 subnets of 64 addresses.

### Same subnet or not?

| Host A | Host B | Mask | Same subnet? |
|---|---|---|---|
| 10.1.1.30 | 10.1.1.40 | /27 | No (30 in .0 to .31, 40 in .32 to .63) |
| 172.16.5.10 | 172.16.6.10 | /23 | No (172.16.4.0 to 172.16.5.255 is one /23, so 6.10 is outside) |
| 192.168.1.200 | 192.168.1.250 | /26 | Yes (both in .192 to .255) |

Notice the second row: with /23 the blocks are 4.0 to 5.255, 6.0 to 7.255, so 5.10 and 6.10 are in different subnets despite looking close. Always compute the block, never guess.

Double-check the block size (256 minus the interesting octet value) on paper before touching DHCP scopes. One wrong mask boundary causes overlapping subnets and asymmetric return routing.

:::predict How many usable IPv4 host addresses fit inside a /26 subnet?
A /26 leaves 6 host bits (64 total addresses). Subtracting the network address and broadcast address yields 62 usable host addresses.
:::

:::warning Avoid assigning the network or broadcast address to a server interface
- **Forgetting to subtract two.** The network and broadcast addresses cannot be assigned to hosts (except /31 point-to-point).
- **Overlapping subnets.** Allocate largest first and check that each block starts at a multiple of its size.
- **Using the wrong gateway.** The gateway must be inside the host's subnet.
- **Sizing for today.** Plan 25 to 50 percent growth.
- **Mixing up private and APIPA addresses.** A `169.254.x.x` address means DHCP failed, not that the network is private by design.
- **Misreading masks.** `255.255.255.224` is /27, not /28. Memorize the table or count bits.
:::

:::exam-lens Perform fast, error-free CIDR and usable-host calculations
- Determine network, broadcast, first and last usable address from an IP and mask.
- Choose a subnet mask for a given number of hosts or subnets.
- Recognize RFC 1918, APIPA, loopback and multicast addresses.
- Decide whether two hosts are on the same subnet.
- Convert between dotted decimal masks and CIDR notation.

Key takeaways:

- An IPv4 address has 32 bits, split by the mask into network and host portions.
- Usable hosts equal 2^host bits minus 2, and the block size equals 256 minus the interesting octet of the mask.
- RFC 1918 defines 10/8, 172.16/12 and 192.168/16 as private space.
- VLSM gives each network the smallest block that fits, largest first.
- `169.254.0.0/16` signals a failed DHCP, and 127.0.0.0/8 is loopback.
:::
