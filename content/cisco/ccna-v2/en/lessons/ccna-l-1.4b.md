---
id: ccna-l-1.4b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.4]
lang: en
title: "IPv6 address assignment: SLAAC, modified EUI-64, DHCPv6 and troubleshooting"
summary: "How hosts get IPv6 addresses by SLAAC or DHCPv6, how modified EUI-64 builds an interface identifier from a MAC address, and how to diagnose a host that has no usable address."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture"
    checked: 2026-11-23
    expect: ["Modified EUI-64"]
  - url: https://www.rfc-editor.org/rfc/rfc4862
    title: "RFC 4862, IPv6 Stateless Address Autoconfiguration"
    checked: 2026-11-23
    expect: ["Stateless Address Autoconfiguration"]
  - url: https://www.rfc-editor.org/rfc/rfc8415
    title: "RFC 8415, Dynamic Host Configuration Protocol for IPv6 (DHCPv6)"
    checked: 2026-11-23
    expect: ["Dynamic Host Configuration Protocol for IPv6"]
  - url: https://www.rfc-editor.org/rfc/rfc4861
    title: "RFC 4861, Neighbor Discovery for IP version 6"
    checked: 2026-11-23
    expect: ["Neighbor Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Campus IPv6 Ticket: Laptops Get Global Addresses, Yet One Linux Server Stays Link-Local Only
Right after turning up IPv6 on VLAN 10, Windows and macOS laptops acquire global `2001:db8:acad:10::` addresses and browse IPv6 sites immediately, while a new Linux server sits with only an `FE80::` link-local address. Meanwhile, Security asks why laptop IPv6 addresses rotate periodically and how to force centralized DHCPv6 leasing. Answering both requires mastering SLAAC, Modified EUI-64 bit math, Router Advertisement (RA) flags, and Duplicate Address Detection (DAD).
:::

## Three dynamic/static IPv6 addressing models

| Assignment model | Who creates the GUA | Who provides DNS / domain | Where default gateway comes from |
|---|---|---|---|
| **Static** | Administrator manually | Administrator manually | Manually configured (or RA) |
| **SLAAC only** (RFC 4862) | Host combines `/64` RA prefix + 64-bit IID | RDNSS option in RA (or manual) | **Router's `FE80::` link-local address from RA** |
| **Stateless DHCPv6** | Host via **SLAAC** (`A=1, M=0, O=1`) | **DHCPv6 server** (DNS, domain, NTP) | **Router's `FE80::` link-local address from RA** |
| **Stateful DHCPv6** (RFC 8415) | **DHCPv6 server** leases & tracks (`M=1`) | **DHCPv6 server** | **Router's `FE80::` link-local address from RA** |

**Crucial CCNA fact**: **DHCPv6 never assigns a default gateway**. Regardless of whether a network uses SLAAC, Stateless DHCPv6, or Stateful DHCPv6, clients always learn their default router from the router's **ICMPv6 Router Advertisement (RA)**, and that default gateway is the router's **`FE80::` link-local address**.

### Operational comparison: Stateless vs Stateful vs Relay scopes

Choosing the right dynamic IPv6 model depends on auditing and management requirements:
- **SLAAC only** works cleanly on unmanaged IoT or guest segments where RDNSS carries DNS resolvers inside the RA and no centralized lease database is needed.
- **Stateless DHCPv6 (`A=1, M=0, O=1`)** keeps address generation fast on endpoints via SLAAC while pulling centralized DNS suffixes, NTP servers, or VoIP options from a DHCPv6 server.
- **Stateful DHCPv6 (`M=1`, plus `no-autoconfig` on the prefix if SLAAC must be blocked)** gives security teams an explicit lease binding table (`show ipv6 dhcp binding`) mapping MAC/DUID identifiers to leased addresses, similar to enterprise DHCPv4. Note that without `no-autoconfig` on `ipv6 nd prefix`, many clients keep the `A=1` bit active and acquire *both* a SLAAC address and a Stateful DHCPv6 lease simultaneously.

## How SLAAC works and how Modified EUI-64 builds a 64-bit IID

1. Host creates its own `FE80::` link-local address and verifies uniqueness via **Duplicate Address Detection (DAD)** (sending an ICMPv6 Neighbor Solicitation for its own tentative IP).
2. Host sends a **Router Solicitation (RS)** to `FF02::2` (all routers) or waits for a periodic **Router Advertisement (RA)** (every 200 seconds by default on IOS XE).
3. Router replies with an RA carrying the **`/64` prefix** plus the **A (Autonomous)**, **M (Managed)**, and **O (Other)** flags.
4. Host appends a 64-bit **Interface Identifier (IID)** (either **Modified EUI-64** or a randomized **RFC 4941/8981 privacy address**, which explains why modern laptops rotate outbound IPv6 addresses), runs DAD, and installs the router's link-local IP as default gateway.

### Modified EUI-64 calculation in 3 mechanical steps

Given a 48-bit MAC address `00:1A:2B:3C:4D:5E`:
1. **Split in half**: `001A2B` and `3C4D5E`.
2. **Insert `FFFE` in the middle**: `001A:2BFF:FE3C:4D5E`.
3. **Invert the 7th bit (the U/L bit, value `2` in the second hex digit of byte 1)**:
   - Byte 1 = `00` (`0000 0000`) -> flip bit 7 -> `0000 0010` = **`02`** (XOR the second hex nibble with `2`!).
   - Result IID: `021A:2BFF:FE3C:4D5E` -> with `2001:db8:acad:10::/64` becomes **`2001:db8:acad:10:21a:2bff:fe3c:4d5e`**.
   - Quick nibble shortcut (`XOR 2`): `0<->2`, `1<->3`, `4<->6`, `5<->7`, `8<->A`, `9<->B`, `C<->E`, `D<->F` (so `A4` flips straight to `A6`).

On IOS XE, `ipv6 address 2001:db8:acad:10::/64 eui-64` generates the router interface's own IID via Modified EUI-64.

## Configuring RA flags, DHCPv6 pools, and relays on IOS XE

```text
! Stateless DHCPv6 (SLAAC for IP + DHCPv6 for DNS)
R1(config)# ipv6 dhcp pool USERS-V6
R1(config-dhcpv6)# dns-server 2001:db8:acad:30::53
R1(config-dhcpv6)# domain-name corp.example
R1(config-dhcpv6)# exit
R1(config)# interface Vlan10
R1(config-if)# ipv6 address 2001:db8:acad:10::1/64
R1(config-if)# ipv6 nd other-config-flag          ! Sets O=1 (Stateless DHCPv6)
R1(config-if)# ipv6 dhcp server USERS-V6
```

- For **Stateful DHCPv6** (`M=1`), configure **`ipv6 nd managed-config-flag`** (and optionally suppress SLAAC with `ipv6 nd prefix <prefix> no-autoconfig`) plus `address prefix` in the pool.
- When the DHCPv6 server sits on another subnet, DHCPv6 client messages sent to **`FF02::1:2`** require a relay on the client-facing SVI: **`ipv6 dhcp relay destination 2001:db8:acad:30::67`**.

### Verifying RA flags and solving the Linux server ticket

```text
R1# show ipv6 interface Vlan10
  Hosts use stateless autoconfig for addresses.
  Hosts use DHCP to obtain other configuration.
  ND router advertisements are sent every 200 seconds
```

Checklist when a host shows only `FE80::`:
1. Confirm router has **`ipv6 unicast-routing`** enabled and sends RAs on the SVI (`show ipv6 interface Vlan10`).
2. Confirm the advertised prefix length is exactly **`/64`** and the **A flag** is on.
3. Check the host OS: server Linux images often disable RA acceptance (`net.ipv6.conf.eth0.accept_ra = 0`) when forwarding or static networking is assumed.
4. Check for **DAD failure** (`DUPLICATE` state in `show ipv6 interface` or host logs), which leaves a conflicting static IP disabled.

### Change-window verification and exam-option differentiation

Before releasing an IPv6 VLAN into production, check `show ipv6 interface Vlan10` to confirm the exact RA interval and advertised flags (`Hosts use stateless autoconfig` vs `Hosts use DHCP to obtain addresses` when `M=1`). If clients sit on a different VLAN from the central DHCPv6 server, verify `ipv6 dhcp relay destination` points to a reachable server IPv6 address and that the server has a return route back to the relay subnet.

On CCNA exam questions, separate these three high-frequency distractors immediately:
- **EUI-64 bit flip**: always invert the **7th bit** (`XOR 2` on the second hex character of the first byte), never the 8th bit (`XOR 1`).
- **Gateway delivery**: reject any option claiming DHCPv6 Option 3 supplies the IPv6 default gateway; Router Advertisements always supply the router's **`FE80::`** link-local gateway.
- **Privacy addresses vs broken DHCPv6**: temporary rotating IPv6 client addresses on Windows and macOS come from **RFC 4941 / 8981 privacy extensions** running alongside SLAAC, not from short DHCPv6 lease timers.

Prefix `2001:db8:10:20::/64`, MAC address `A4:11:22:33:44:55`.

:::predict Compute the Modified EUI-64 address before checking:
Split + insert `FFFE` gives `A411:22FF:FE33:4455`. Flip bit 7 (`4 XOR 2 = 6`) -> `A611:22FF:FE33:4455`. Full compressed IPv6 address: **`2001:db8:10:20:a611:22ff:fe33:4455`**.
:::

:::warning Common IPv6 SLAAC and DHCPv6 pitfalls on CCNA 200-301 v2.0
- **Expecting DHCPv6 to deliver the default gateway**: clients ALWAYS learn their default gateway (`FE80::`) from the router's **ICMPv6 RA**.
- **Flipping the 8th bit instead of the 7th bit in EUI-64**: flipping bit 7 XORs the second hex digit with **`2`** (`00 -> 02`, `A4 -> A6`), never `1`.
- **Confusing M and O flags**: **`M=1`** (`managed-config-flag`) = Stateful DHCPv6 (IP + options); **`O=1, M=0`** (`other-config-flag`) = Stateless DHCPv6 (SLAAC IP + DHCPv6 DNS/options).
- **Advertising a `/48` or `/80` LAN prefix and expecting SLAAC to work**: SLAAC strictly requires **`/64`**.
- **Reporting rotating laptop IPv6 addresses as a DHCP bug**: modern OSes deliberately generate temporary randomized privacy IIDs for outbound sessions.
:::

:::exam-lens CCNA 200-301 v2.0 objective 1.4 IPv6 assignment checklist
- Compute a Modified EUI-64 interface ID from any 48-bit MAC address cleanly (`FFFE` insertion + 7th-bit U/L inversion).
- Map RA flags (`A`, `M`, `O`) to SLAAC-only, Stateless DHCPv6 (`ipv6 nd other-config-flag`), and Stateful DHCPv6 (`ipv6 nd managed-config-flag`), remembering RAs always supply the `FE80::` default gateway.
- Troubleshoot hosts stuck on link-local-only addresses (`ipv6 unicast-routing`, `/64` prefix, host `accept_ra`, DAD `DUPLICATE` state, `ipv6 dhcp relay destination`).
:::
