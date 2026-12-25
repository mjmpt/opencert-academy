---
id: ccna-l-1.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.3]
lang: en
title: "IPv4 addressing: classes, public and private ranges, special addresses and address assignment faults"
summary: "How IPv4 addresses and masks work, which ranges are private or special, and how to spot a wrong address, mask or gateway from a host or router."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol"
    checked: 2026-11-23
    expect: ["Internet Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets"
    checked: 2026-11-23
    expect: ["10.0.0.0"]
  - url: https://www.rfc-editor.org/rfc/rfc3927
    title: "RFC 3927, Dynamic Configuration of IPv4 Link-Local Addresses"
    checked: 2026-11-23
    expect: ["Link-Local"]
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR)"
    checked: 2026-11-23
    expect: ["Classless Inter-domain Routing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Floor-2 Outage Ticket: One Laptop on `169.254.37.12`, Another Cannot Reach Its Own File Server
Two tickets land simultaneously on the second floor. Laptop A shows `169.254.37.12` and reaches nothing beyond its local link. Laptop B holds a valid corporate IP (`10.20.8.77/24`) yet drops traffic to file server `10.20.9.15/23` right next door. Reading IPv4 prefixes, RFC 1918 boundaries, APIPA behavior, and subnet mask alignment turns both tickets into deterministic 60-second diagnoses.
:::

## IPv4 structure, subnet masks, and CIDR vs legacy classes

An IPv4 address is **32 bits** written as four dotted-decimal octets (`0..255`). The **subnet mask** (or CIDR prefix length `/n`) divides those 32 bits into the **network portion** (mask `1` bits) and the **host portion** (mask `0` bits). Two devices communicate directly via Layer 2 ARP only when their network bits match; otherwise the sender forwards packets to its **default gateway**.

Every ordinary subnet reserves two addresses:
- **Network ID**: all host bits `0` (identifies the subnet in routing tables).
- **Directed broadcast address**: all host bits `1` (reaches every host in that subnet).
- **Usable hosts**: `2^h` minus `2`, where `h = 32-n` (`/24` -> `254`, `/26` -> `62`, `/30` -> `2`).

Modern IPv4 uses **CIDR (RFC 4632)** so any prefix length can be routed freely, replacing legacy classful boundaries. Still know the historical first-octet classes for exam questions:
- **Class A**: `1..126` (`/8`), **Class B**: `128..191` (`/16`), **Class C**: `192..223` (`/24`), **Class D**: `224..239` (multicast), **Class E**: `240..255` (experimental/reserved). Note `127.0.0.0/8` is reserved for loopback.

## RFC 1918 private blocks and special-purpose IPv4 ranges

Public IPv4 addresses are globally unique on the Internet; **RFC 1918 private addresses** are reused freely inside internal networks and translated via NAT at the Internet edge:

| RFC 1918 Private Block | Exact IPv4 Range | CIDR Prefix | Common trap boundary |
|---|---|---|---|
| **10 block** | `10.0.0.0` to `10.255.255.255` | **`10.0.0.0/8`** | Entire `10.x.x.x` space |
| **172.16 block** | `172.16.0.0` to `172.31.255.255` | **`172.16.0.0/12`** | **`172.15.x.x` and `172.32.x.x` are PUBLIC** |
| **192.168 block** | `192.168.0.0` to `192.168.255.255` | **`192.168.0.0/16`** | `192.169.x.x` is public |

| Special-purpose range | RFC / Role | Operational meaning |
|---|---|---|
| **`127.0.0.0/8`** | Loopback (`127.0.0.1`) | Tests local OS TCP/IP stack without touching the NIC |
| **`169.254.0.0/16`** | Link-Local / APIPA (RFC 3927) | Auto-assigned when **DHCP receives no reply**; never routed |
| **`0.0.0.0/0`** | Unspecified / Default route | "Match any destination not matched by a more specific route" |
| **`255.255.255.255`** | Limited broadcast | Stays inside local Layer 2 broadcast domain; routers never forward |
| **`224.0.0.0/4`** | IPv4 Multicast (`224..239`) | Group delivery (e.g., OSPF `224.0.0.5` / `224.0.0.6`) |
| **`192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24`** | Documentation (RFC 5737) | Safe example ranges used in RFCs and Cisco exams |

## Diagnosing host configuration faults by exact symptom

| Observed symptom | Most likely IPv4 fault | Where to check first |
|---|---|---|
| Host has `169.254.x.x` (`255.255.0.0`, no gateway) | **DHCP failed** (never blame the host IP stack) | Switch port VLAN, trunk allowed VLANs, DHCP relay (`ip helper-address`), pool exhaustion |
| Local subnet pings work; remote subnets fail | **Missing or wrong default gateway** (or gateway outside host subnet) | Compare host gateway against router SVI in `show ip interface brief` |
| Some nearby hosts unreachable; asymmetric routing | **Mismatched subnet mask** between hosts on same VLAN | Compare prefix lengths on host, server, and router SVI |
| `ping 8.8.8.8` succeeds; `ping www.cisco.com` fails | **Wrong or unreachable DNS server** | `ipconfig /all` / `nslookup` |
| Intermittent drops + OS IP conflict warning | **Duplicate IPv4 address** (often host given gateway IP) | Switch ARP table & DHCP exclusion ranges |

## Resolving both Floor-2 tickets step by step

**Ticket 1 (Laptop A on `169.254.37.12`)**: verify the access switch port VLAN first, then trace upward toward the DHCP server:

```text
SW3# show interfaces GigabitEthernet1/0/14 switchport | include Access Mode VLAN
Access Mode VLAN: 20 (VLAN0020)
SW3# show vlan brief | include ^20
20   USERS-2F      active    Gi1/0/14, Gi1/0/15
```

Here VLAN 20 exists locally, yet the uplink trunk only allowed VLANs 10 and 30. Adding VLAN 20 to the uplink trunk lets `DHCPDISCOVER` reach the relay SVI and delivers a valid `10.20.8.x` lease immediately.

**Ticket 2 (Mask mismatch between Laptop B and Server)**:
- Laptop B: `10.20.8.77/24` -> treats `10.20.8.1..254` as local, so it sends packets for `10.20.9.15` to its **default gateway**.
- Server: `10.20.9.15/23` -> treats `10.20.8.1..10.20.9.254` as local, so it ARPs **directly** for Laptop B, creating asymmetric paths that stateful firewalls drop. Aligning both endpoints to the exact VLAN prefix fixes the fault.

### Standard bottom-up ping verification ladder

```text
ping 127.0.0.1            # 1. Local TCP/IP stack
ping <own IP>             # 2. Local NIC / driver
ping <default gateway>    # 3. Local VLAN, ARP, and gateway SVI
ping <remote IP>          # 4. Routing & NAT past the gateway
ping <hostname>           # 5. DNS name resolution
```

On Cisco IOS XE routers, `show ip interface brief` verifies active interface IPs quickly; IOS XE also blocks overlapping subnets on the same router (`% 10.1.1.0 overlaps with Vlan10`), alerting you immediately to an addressing plan mistake. Always distinguish **APIPA (`169.254.0.0/16`)** (indicates local DHCP discovery failed after Layer 2 connected) from **local-only reachability** (gateway ping works, remote IP fails, pointing to a missing default route or wrong gateway IP) and **IP-works/DNS-fails** (`ping 8.8.8.8` succeeds while hostname lookups fail).

Consider these four addresses: `10.255.0.1`, `172.16.254.1`, `172.32.1.10`, `192.168.100.5`.

:::predict Diagnose before checking: which address is PUBLIC, not RFC 1918 private?
**`172.32.1.10`** is a **public** Internet address. RFC 1918's `/12` block runs strictly from **`172.16.0.0` through `172.31.255.255`**; `172.32.0.0` begins public space.
:::

:::warning Common IPv4 addressing pitfalls on CCNA 200-301 v2.0
- **Treating `172.32.x.x` or `172.15.x.x` as RFC 1918 private**: only `172.16.0.0` through `172.31.255.255` (`/12`) is private.
- **Counting network ID and broadcast address as usable hosts**: a `/30` holds 4 total addresses but only **2 usable host IPs**.
- **Troubleshooting a `169.254.x.x` address as a Windows/OS TCP/IP bug**: APIPA proves the host stack works and DHCP failed along the path (VLAN, trunk, relay, or exhausted scope).
- **Configuring a host gateway outside the host's subnet**: a host in `10.20.8.0/24` cannot reach gateway `10.20.9.1`.
- **Reusing `192.168.1.0/24` at two branch sites connected over a site-to-site VPN**: overlapping private prefixes break clean routing and force ugly NAT workarounds.
:::

:::exam-lens CCNA 200-301 v2.0 objective 1.3 IPv4 fundamentals checklist
- Classify any IPv4 address rapidly as public, RFC 1918 private (`10/8`, `172.16/12`, `192.168/16`), loopback (`127/8`), APIPA (`169.254/16`), multicast (`224/4`), default (`0.0.0.0/0`), or documentation (`192.0.2/24`, `198.51.100/24`, `203.0.113/24`).
- Explain subnet mask network/host boundaries, CIDR vs historical classful defaults, and usable host counts (`2^h` minus `2`).
- Match host symptoms (`169.254`, local-only reachability, asymmetric mask mismatch, IP-works/DNS-fails) to exact root causes and run the 5-step ping ladder and `show ip interface brief`.
:::
