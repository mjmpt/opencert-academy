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

:::brief Campus Dual-Stack Rollout: Assigning a Provider `/48` and Explaining Automatic `FE80::` Addresses
Your ISP delegates `2001:db8:acad::/48` for the campus IPv6 rollout. Before you finish assigning VLAN prefixes, a junior engineer asks why every router interface already shows an `FE80::` address and why hosts never receive IPv6 default gateways until one global command is added. Mastering IPv6 compression, address scopes, `/64` subnetting, Neighbor Discovery, and IOS XE verification eliminates every common IPv6 deployment stall.
:::

## IPv6 notation, compression rules, and standard prefix sizing

An IPv6 address is **128 bits**, represented as eight 16-bit hexadecimal groups (`hextets`) separated by colons. Two strict rules shorten notation:
1. **Omit leading zeros** inside any hextet (`0db8` -> `db8`, `0000` -> `0`). Never drop trailing zeros (`1000` stays `1000`).
2. **Replace one contiguous run of all-zero hextets with `::`**, **at most once** per address (using `::` twice makes the number of missing groups ambiguous and is illegal).

Example: `2001:0db8:0000:0000:0000:0000:0000:0001` compresses to **`2001:db8::1`**. Conversely, when expanding a compressed address back into 8 full hextets during ACL or routing audits, count the explicit groups present and insert `0000` groups until all 8 hextets exist (for instance `2001:db8:acad::10` expands to `2001:0db8:acad:0000:0000:0000:0000:0010`).

### Hexadecimal nibbles and subnet planning on `/48` to `/64`

Because IPv6 allocates **64 bits** to the network prefix on every LAN and **64 bits** to the interface identifier, subnetting stays clean on 4-bit nibble boundaries instead of messy binary masking:
- **Campus `/48` delegation (`2001:db8:acad::/48`)**: leaves bits `49` through `64` (**16 bits**, four full hex digits) as the **Subnet ID** (`0000` to `ffff`), providing `65,536` `/64` VLANs. Naming the fourth hextet after the VLAN ID (such as `:10::/64` for VLAN 10 and `:20::/64` for VLAN 20) makes packet captures self-documenting.
- **Branch `/56` delegation (`2001:db8:acad:ab00::/56`)**: leaves 8 bits (`ab00::/64` through `abff::/64`) for **256** `/64` subnets.
- **Why `/64` stays mandatory on LANs**: SLAAC and Neighbor Discovery assume a 64-bit interface ID; shortening or lengthening a user subnet to `/80` or `/96` breaks client autoconfiguration.

| Standard prefix length | Bits remaining | Typical operational allocation |
|---|---|---|
| **`/32`** | 96 | ISP / regional allocation |
| **`/48`** | 80 | Enterprise campus site (`65,536` standard `/64` VLAN subnets) |
| **`/56`** or **`/60`** | 72 or 68 | Small office / branch delegation (`256` or `16` `/64` subnets) |
| **`/64`** | 64 | **Every standard LAN / VLAN** (mandatory for SLAAC) |
| **`/127`** | 1 | Point-to-point router links (RFC 6164; many teams also use `/64`) |
| **`/128`** | 0 | Single host or router loopback interface |

Each hex digit equals **4 bits**: inside a `/60` delegation such as `2001:db8:acad:1230::/60`, the first 60 bits lock the first 15 hex digits, leaving the 16th hex digit (`0` through `f`) to form **16 `/64` subnets** (`1230::/64` to `123f::/64`).

## IPv6 address types and Neighbor Discovery (no broadcast)

| Address type | Prefix / Value | Scope & role |
|---|---|---|
| **Global Unicast (GUA)** | **`2000::/3`** (`2xxx` or `3xxx`) | Globally routable Internet unicast (like public IPv4) |
| **Link-Local** | **`FE80::/10`** | Single link only; **never routed**; auto-created on every IPv6 interface; used for ND and routing next hops |
| **Unique Local (ULA)** | **`FC00::/7`** (in practice **`FD00::/8`**) | Internal private addressing (RFC 4193); not routed on public Internet |
| **Multicast** | **`FF00::/8`** | One-to-many delivery; **completely replaces IPv4 broadcast** |
| **Loopback** | **`::1/128`** | Local host stack (equivalent to `127.0.0.1`) |
| **Unspecified** | **`::/128`** | "No address yet" during startup/DAD (`::/0` is default route) |
| **Anycast** | Assigned from unicast space | Same IP on multiple servers; routing delivers to nearest instance |

Key well-known link-local multicast groups (`FF02::/16`):
- **`FF02::1`**: all IPv6 nodes on the local link (replaces broadcast).
- **`FF02::2`**: all IPv6 routers on the local link.
- **`FF02::5` / `FF02::6`**: OSPFv3 all routers / DRs.
- **`FF02::1:FFxx:xxxx`**: **solicited-node multicast**, built from the last 24 bits of a unicast address and used by **ICMPv6 Neighbor Discovery (RFC 4861)** (NS/NA messages replace IPv4 ARP; RS/RA messages deliver prefix and default gateway).

## Interactive Cisco IOS XE CLI console: verify IPv6 interfaces and routes on `R1#`

Inspect IPv6 addressing and connected/local routes on campus router `R1#` after deploying `2001:db8:acad:10::1/64` on `Vlan10`:

```oca-lab
{
  "id": "ccna-l-1-4-ipv6-cli",
  "type": "terminal",
  "title": "Verify IPv6 Interfaces, Link-Local Addresses, and Connected Routes on R1",
  "prompt": "R1#",
  "welcome": "Cisco IOS XE 17.9 Router R1 (lab console)\nSite prefix: 2001:db8:acad::/48. Global command 'ipv6 unicast-routing' is enabled.\nTry real IOS XE commands: show ipv6 interface brief, show ipv6 route connected, show ipv6 neighbors",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show ipv6 interface brief": "GigabitEthernet0/0/0   [up/up]\n    FE80::1\n    2001:DB8:ACAD:FF00::\nVlan10                 [up/up]\n    FE80::1\n    2001:DB8:ACAD:10::1\nVlan20                 [up/up]\n    FE80::A2B4:39FF:FE12:3402\n    2001:DB8:ACAD:20::1",
    "show ipv6 int brief": "GigabitEthernet0/0/0   [up/up]\n    FE80::1\n    2001:DB8:ACAD:FF00::\nVlan10                 [up/up]\n    FE80::1\n    2001:DB8:ACAD:10::1\nVlan20                 [up/up]\n    FE80::A2B4:39FF:FE12:3402\n    2001:DB8:ACAD:20::1",
    "show ipv6 route connected": "IPv6 Routing Table - default - 6 entries\nC   2001:DB8:ACAD:10::/64 [0/0]\n     via Vlan10, directly connected\nL   2001:DB8:ACAD:10::1/128 [0/0]\n     via Vlan10, receive\nC   2001:DB8:ACAD:20::/64 [0/0]\n     via Vlan20, directly connected\nL   2001:DB8:ACAD:20::1/128 [0/0]\n     via Vlan20, receive\nC   2001:DB8:ACAD:FF00::/127 [0/0]\n     via GigabitEthernet0/0/0, directly connected",
    "show ipv6 route local": "L   2001:DB8:ACAD:10::1/128 [0/0]\n     via Vlan10, receive\nL   2001:DB8:ACAD:20::1/128 [0/0]\n     via Vlan20, receive\nL   FF00::/8 [0/0]\n     via Null0, receive",
    "show ipv6 neighbors": "IPv6 Address                              Age Link-layer Addr State Interface\nFE80::2                                     1 0050.56a1.0099  REACH Gi0/0/0\n2001:DB8:ACAD:10::55                        0 0050.56a1.0011  REACH Vl10"
  },
  "tasks": [
    {
      "prompt": "Display every IPv6-enabled interface alongside its FE80:: link-local and GUA addresses",
      "accept": ["^show\\s+ipv6\\s+int(erface)?\\s+brief$"],
      "hint": "Run: show ipv6 interface brief",
      "success": "Verified both FE80:: link-local (notice FE80::1 can safely repeat on Gi0/0/0 and Vlan10) and 2001:DB8:ACAD:: GUA addresses."
    },
    {
      "prompt": "Verify directly connected /64 prefixes and /128 local host routes in the IPv6 RIB",
      "accept": ["^show\\s+ipv6\\s+route\\s+connected$"],
      "hint": "Run: show ipv6 route connected",
      "success": "Confirmed C (/64 connected) and L (/128 local) entries for Vlan10, Vlan20, and the /127 uplink."
    },
    {
      "prompt": "Inspect the ICMPv6 Neighbor Discovery cache (IPv6 replacement for ARP)",
      "accept": ["^show\\s+ipv6\\s+neighbors$"],
      "hint": "Run: show ipv6 neighbors",
      "success": "Verified REACHable Layer 2 MAC mappings learned via ICMPv6 Neighbor Solicitation / Advertisement."
    }
  ]
}
```

## Enabling IPv6 forwarding and manual link-local addresses

On Cisco IOS XE, configuring `ipv6 address` on an interface is **not** enough to turn the device into an IPv6 router: you must enable **`ipv6 unicast-routing`** globally so the router forwards IPv6 packets and sends ICMPv6 Router Advertisements (RAs):

```text
R1(config)# ipv6 unicast-routing
R1(config)# interface Vlan10
R1(config-if)# ipv6 address 2001:db8:acad:10::1/64
R1(config-if)# ipv6 address FE80::1 link-local
R1(config-if)# no shutdown
```

Because link-local addresses are valid only on a single link, reusing `FE80::1` on every router interface makes default gateways easy to read, and pinging any `FE80::` neighbor requires specifying the **exit interface** (`Output Interface: GigabitEthernet0/0/0`).

### Neighbor Discovery (NDP) vs IPv4 ARP and dual-stack transitions

Understanding how IPv6 replaces IPv4 ARP explains several CLI outputs and failure modes:
- **Solicited-node multicast (`FF02::1:FFxx:xxxx`)**: instead of flooding an entire VLAN with Layer 2 broadcast `FF:FF:FF:FF:FF:FF` ARP requests, IPv6 maps each host's last 24 bits into `FF02::1:FFxx:xxxx`. Only devices matching those last 24 bits process the Neighbor Solicitation (`NS`), cutting multicast wake-ups on Wi-Fi and large VLANs.
- **Neighbor states in `show ipv6 neighbors`**: `REACH` confirms bidirectional reachability was recently verified; `STALE` means the timer expired and NDP will re-verify on the next outbound packet; `INCMP` indicates an unresolved Neighbor Solicitation with no reply yet (analogous to `Incomplete` in IPv4 ARP).
- **Unique Local (ULA `FC00::/7`) vs Global Unicast (`2000::/3`)**: ULAs (`FD00::/8` with a 40-bit pseudo-random global ID) give stable internal lab or management addressing without an ISP block, yet edge firewalls must block `FD00::/8` from leaking onto the public Internet because ULAs are not globally unique or NATed by default.

### Change-window verification and exam-option differentiation

Before turning up IPv6 on a production SVI, verify three items: confirm `ipv6 unicast-routing` exists globally, check `show ipv6 interface brief` to verify both `[up/up]` status and expected `FE80::` plus `2001:...` addresses, and inspect `show ipv6 route connected` to distinguish **`C` (`/64` connected subnet routes)** from **`L` (`/128` local router receive routes)**. On exam questions, never select an option proposing two `::` blocks in one address or recommending `/80` for an end-user SLAAC VLAN.

An engineer assigns `ipv6 address 2001:db8:acad:10::1/64` to `Vlan10` (`up/up`) on a fresh IOS XE router, yet clients on VLAN 10 never learn a global address or default gateway.

:::predict Diagnose before checking: why are LAN hosts failing to receive Router Advertisements?
The global command **`ipv6 unicast-routing`** was omitted. Without it, IOS XE behaves as an IPv6 host: it refuses to forward packets between interfaces and does **not** transmit ICMPv6 Router Advertisements.
:::

:::warning Common IPv6 addressing pitfalls on CCNA 200-301 v2.0
- **Forgetting `ipv6 unicast-routing`**: interfaces show `[up/up]` with valid GUAs, yet forwarding and Router Advertisements remain disabled.
- **Using `::` twice in one address (`2001:db8::1::5`)**: syntax error; `::` may appear at most **once**.
- **Deploying a LAN subnet longer than `/64` (such as `/80` or `/96`)**: breaks SLAAC, which requires a 64-bit interface ID.
- **Pinging an `FE80::` link-local address without specifying the egress interface**: ambiguous because `FE80::/10` exists on every link.
- **Treating `FC00::/7` / `FD00::/8` ULA addresses as globally routable**: ULAs are private internal addresses analogous to RFC 1918.
:::

:::exam-lens CCNA 200-301 v2.0 objective 1.4 IPv6 addressing checklist
- Compress and expand 128-bit IPv6 addresses accurately (dropping leading zeros and using `::` at most once) and calculate `/64` counts inside `/48`, `/56`, and `/60` delegations.
- Classify GUA (`2000::/3`), Link-Local (`FE80::/10`), ULA (`FC00::/7`), Multicast (`FF00::/8`, `FF02::1`, `FF02::2`, `FF02::1:FFxx:xxxx`), Loopback (`::1`), Unspecified (`::`), and Anycast.
- Configure `ipv6 unicast-routing` and interface addresses, and verify via `show ipv6 interface brief`, `show ipv6 route connected`, and `show ipv6 neighbors`.
:::
