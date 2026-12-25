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

:::brief Branch Address Plan: Fitting Six Subnets Into One `/24` Without Overlap
A new branch office is allocated `192.168.40.0/24` and needs six distinct subnets: Users (100 hosts), Voice (50 phones), Servers (20 hosts), Management (10 devices), and two point-to-point router links (2 hosts each). Equal-sized fixed subnets would waste space and fail to fit all six. Using the **interesting-octet block-size method** and **Variable-Length Subnet Masking (VLSM)** lets you divide the `/24` cleanly, keep every block aligned, and still summarize the entire branch as one route at HQ.
:::

## The 5-step interesting-octet method (works for ANY prefix)

Forget converting every octet to binary under exam time pressure. Locate the **interesting octet** (the single octet where the mask is neither `255` nor `0`):

1. Identify the interesting octet and its decimal mask value (`M`).
2. Compute **block size** = `256-M` (256 minus the interesting-octet mask).
3. **Network ID**: largest multiple of the block size `<=` the host's value in that octet (zero out all octets to the right).
4. **Broadcast address**: `(network ID + block size-1)` in the interesting octet (set all octets to the right to `255`).
5. **Usable host range**: `network ID + 1` through `broadcast-1`.

| Prefix | Last-octet mask | Block size | Usable hosts (`2^h` minus `2`) | Typical role |
|---|---|---|---|---|
| **`/24`** | `0` | `256` | `254` | Standard campus VLAN |
| **`/25`** | `128` | `128` | `126` | Half-`/24` user floor |
| **`/26`** | `192` | `64` | `62` | Voice VLAN / mid-size department |
| **`/27`** | `224` | `32` | `30` | Small server subnet |
| **`/28`** | `240` | `16` | `14` | Management / printer VLAN |
| **`/29`** | `248` | `8` | `6` | DMZ / small router transit |
| **`/30`** | `252` | `4` | `2` | Traditional WAN point-to-point link |
| **`/31`** | `254` | `2` | **`2`** (RFC 3021) | Point-to-point router link (no network/broadcast) |
| **`/32`** | `255` | `1` | `1` | Loopback interface / host route |

### Worked non-`/24` examples (exam favorites)

- **`172.16.45.200/20`**: mask `255.255.240.0`, interesting octet = **3rd**, block size = `256-240 = 16`. Multiples of 16: `0, 16, 32, 48`. `45` sits in `32..47`. Network = `172.16.32.0`, broadcast = `172.16.47.255`, usable = `172.16.32.1` to `172.16.47.254`.
- **`10.77.130.255/18`**: mask `255.255.192.0`, interesting octet = **3rd**, block size = `256-192 = 64`. `130` sits in `128..191`. Network = `10.77.128.0`, broadcast = `10.77.191.255`. Notice **`10.77.130.255` is a completely valid usable host address**, NOT a broadcast. Always check the full prefix range, never just the last octet.

### Equal-size FLSM splitting vs VLSM efficiency

When an exam question asks "how many equal `/27` subnets can you carve out of one `/24`, and how many hosts fit in each?", apply quick bit-borrowing math:
- **Borrowed bits (`s`)**: moving from `/24` to `/27` borrows **`3` bits** (`27 minus 24 = 3`), yielding **`2^3 = 8` equal subnets**.
- **Remaining host bits (`h`)**: `32 minus 27 = 5` host bits, yielding **`2^5 minus 2 = 30` usable hosts per subnet**.
- **Why VLSM replaces fixed equal subnets**: splitting `192.168.40.0/24` into equal `/27` blocks wastes 28 addresses on every `/30` WAN link while failing to fit the 100-host User VLAN (`30 < 100`). Using **VLSM** assigns `/25` (`126` hosts) to Users, `/26` (`62` hosts) to Voice, and `/30` (`2` hosts) to WAN links inside the exact same `/24` space.

## Interactive VLSM subnetting workbench: verify the Voice `/26` block

In the branch VLSM plan below, Users (`100` hosts) takes `192.168.40.0/25` (`.0` through `.127`), so Voice (`50` phones) starts immediately at `192.168.40.128/26`. Calculate its exact boundaries for IP phone `192.168.40.155/26`:

```oca-lab
{
  "id": "ccna-l-1-3b-vlsm-subnet",
  "type": "subnet",
  "title": "Calculate VLSM Boundaries for Branch Voice Subnet 192.168.40.155/26",
  "prompt": "Compute the dotted-decimal mask, network ID, broadcast address, and usable host count for the branch Voice VLAN containing phone 192.168.40.155/26.",
  "trademark": "Illustrative IPv4 VLSM subnetting drill. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "cidr": "192.168.40.155/26",
  "questions": [
    { "field": "mask", "label": "Subnet mask (dotted decimal)", "answer": "255.255.255.192", "explain": "/26 borrows 2 bits in the fourth octet (128 + 64 = 192), giving a block size of 256 - 192 = 64." },
    { "field": "network", "label": "Network address", "answer": "192.168.40.128", "explain": "Multiples of 64 are 0, 64, 128, 192. 155 sits inside 128..191, so the network ID is 192.168.40.128." },
    { "field": "broadcast", "label": "Broadcast address", "answer": "192.168.40.191", "explain": "128 + 64 - 1 = 191 is the directed broadcast; usable phone IPs run .129 through .190." },
    { "field": "hosts", "label": "Usable host addresses", "answer": "62", "explain": "A /26 leaves 6 host bits: 2^6 - 2 = 62 usable addresses (plenty for 50 IP phones)." }
  ]
}
```

## Designing the complete branch VLSM plan (largest to smallest)

Always allocate **largest subnet first** so every block lands naturally on a multiple of its own block size with zero gaps or overlaps:

| Subnet | Needed | Prefix | Block | Network ID | Usable range | Broadcast |
|---|---|---|---|---|---|---|
| Users | 100 | `/25` (126) | 128 | `192.168.40.0` | `.1` to `.126` | `.127` |
| Voice | 50 | `/26` (62) | 64 | `192.168.40.128` | `.129` to `.190` | `.191` |
| Servers | 20 | `/27` (30) | 32 | `192.168.40.192` | `.193` to `.222` | `.223` |
| Management | 10 | `/28` (14) | 16 | `192.168.40.224` | `.225` to `.238` | `.239` |
| WAN Link A | 2 | `/30` (2) | 4 | `192.168.40.240` | `.241` to `.242` | `.243` |
| WAN Link B | 2 | `/30` (2) | 4 | `192.168.40.244` | `.245` to `.246` | `.247` |
| *Spare growth* | n/a | `/29` free | 8 | `192.168.40.248` | `.249` to `.254` | `.255` |

Because every branch subnet lives contiguously inside `192.168.40.0/24`, HQ only needs a single summary route (`192.168.40.0/24`) instead of six separate entries. Apply and verify on branch router `BR1`:

```text
BR1(config)# interface Vlan10
BR1(config-if)# ip address 192.168.40.1 255.255.255.128
BR1(config-if)# interface Vlan20
BR1(config-if)# ip address 192.168.40.129 255.255.255.192
BR1(config-if)# interface GigabitEthernet0/0/1
BR1(config-if)# ip address 192.168.40.241 255.255.255.252
BR1(config-if)# no shutdown

BR1# show ip route connected
C        192.168.40.0/25 is directly connected, Vlan10
C        192.168.40.128/26 is directly connected, Vlan20
C        192.168.40.240/30 is directly connected, GigabitEthernet0/0/1
```

On router-to-router links where both peers support **RFC 3021**, a **`/31`** (`255.255.255.254`) saves half the IP space by eliminating network/broadcast addresses and giving both addresses (`.240` and `.241`) to the two peers.

### Change-window verification and detecting overlapping VLSM blocks

Before deploying new subnet allocations onto campus SVIs or DHCP scopes, run three validation checks:
1. Confirm **power-of-two boundary alignment**: every `/25` starts at `.0` or `.128`, every `/26` at `.0, .64, .128, .192`, every `/27` at multiples of `32`, and every `/28` at multiples of `16`. Any start address not divisible by its block size overlaps a neighboring block.
2. Verify **router interface error guards**: when configuring SVIs on IOS XE (`ip address ...`), IOS checks for subnet overlap against active interfaces on the same router and rejects conflicting masks with `% ... overlaps with ...`.
3. Verify **DHCP scope boundaries match the router SVI prefix**: if the SVI uses `192.168.40.1/25` while the DHCP pool mistakenly leases `192.168.40.0 255.255.255.0`, clients assigned `.150` sit inside the Voice VLAN range and break local ARP reachability.

:::predict Verify before answering: is `10.77.130.0/18` a network address or a usable host IP?
It is a **usable host IP**. For `/18` (mask `255.255.192.0`, 3rd-octet block size `64`), the subnet starts at `10.77.128.0` and ends at `10.77.191.255`. Both `10.77.130.0` and `10.77.130.255` lie well inside the usable host range `10.77.128.1..10.77.191.254`.
:::

:::warning Common subnetting and VLSM pitfalls on CCNA 200-301 v2.0
- **Allocating small `/30` links first**: breaks power-of-two alignment for larger `/25` or `/26` blocks; always allocate **largest to smallest**.
- **Starting a `/26` at `.32`**: invalid because `32` is not a multiple of block size `64` (valid `/26` boundaries are `.0, .64, .128, .192`).
- **Rejecting `.0` or `.255` as unusable on prefixes shorter than `/24`**: in `/23`, `/20`, or `/18` subnets, intermediate `.0` and `.255` addresses are valid hosts.
- **Forgetting to add 2 (network + broadcast) when sizing a host count**: 30 hosts fit in a `/27` (32 minus 2 = 30), whereas 31 hosts require a `/26` (`62`).
- **Deploying `/31` without checking peer support**: legacy firewalls or appliances may reject `/31`; use `/30` unless RFC 3021 support is confirmed on both ends.
:::

:::exam-lens CCNA 200-301 v2.0 objective 1.3 VLSM & subnetting checklist
- Compute mask, block size, network ID, broadcast address, and usable host range rapidly for any prefix (both `/24`..`/32` and `/9`..`/23`).
- Select the smallest prefix that satisfies a required host or subnet count (`2^h` minus `2`, plus RFC 3021 `/31` point-to-point links).
- Build non-overlapping, properly aligned VLSM plans from largest to smallest subnet and spot overlapping or invalid host/broadcast assignments.
:::
