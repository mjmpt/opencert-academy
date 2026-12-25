---
id: ccna-l-2.1c
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.1]
lang: en
title: "EtherChannel and LACP: bundling links, modes, load balancing and verification"
summary: "How to bundle links into a port channel with LACP, which settings must match, how traffic is balanced, and how to read show etherchannel summary."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1AX/6768/
    title: "IEEE 802.1AX, Link Aggregation"
    checked: 2026-11-23
    expect: ["Link Aggregation"]
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Uplink Capacity Upgrade: Adding Two Redundant Links Without Spanning Tree Blocking Half Your Bandwidth
The 1 Gbps uplink from distribution switch `DS1` to `CORE1` saturates every morning at 09:00. Simply plugging in a second cable causes Spanning Tree to block it to prevent a Layer 2 loop. Bundling both links with **EtherChannel (IEEE 802.1AX LACP)** presents them to STP as **one single logical Port-Channel**, doubling aggregate capacity across multiple flows while delivering sub-second link failover.
:::

## EtherChannel protocols and valid mode combinations

| Protocol | Standard | Valid forming pairs | Pairs that DO NOT form |
|---|---|---|---|
| **LACP** | **IEEE 802.1AX** (vendor-neutral, preferred) | `active` + `active`, `active` + `passive` | `passive` + `passive` |
| **PAgP** | Cisco proprietary | `desirable` + `desirable`, `desirable` + `auto` | `auto` + `auto` |
| **Static** | None (no negotiation packets) | `on` + `on` | `on` + `active`/`passive`/`desirable`/`auto` |

Never mix `on` with LACP or PAgP: the `on` side bundles unconditionally while the dynamic side receives no LACPDUs and drops members to stand-alone `(I)`, risking Layer 2 loops or blackholed traffic. LACP supports up to **8 active member links** (plus up to 8 hot-standby links `(H)` chosen by lower `lacp system-priority` and `lacp port-priority`).

### Mandatory parameter matching across all member interfaces

Every physical interface in a `channel-group` must match identically on both ends, or IOS XE places mismatched members into **suspended `(s)`** state:
- **Speed and duplex** (never mix 1G and 10G ports).
- **Layer 2 vs Layer 3 mode** (`switchport` vs `no switchport`).
- **Switchport mode** (all `access` or all `trunk`).
- **Access VLAN** (if access), or **Native VLAN + Allowed VLAN list** (if trunk).

After adding physical ports to `channel-group N`, apply subsequent VLAN, description, and trunk edits on **`interface Port-channelN`** so all members stay synchronized automatically.

### Per-flow hash load balancing

EtherChannel distributes frames **per flow** (computed via a global hash such as `port-channel load-balance src-dst-ip`), guaranteeing every packet of a single TCP stream stays on one physical member in strict order. A single large backup stream uses at most 1 Gbps of a 2 Gbps bundle; aggregate 2 Gbps throughput appears across multiple concurrent source/destination flows.

## Interactive Cisco IOS XE CLI console: inspect `show etherchannel summary` flags on `DS1#`

Audit Port-Channel `Po1` (L2 trunk to core) and `Po2` (L3 routed bundle) on `DS1#` to interpret every bundle and member flag accurately:

```oca-lab
{
  "id": "ccna-l-2-1c-lacp-cli",
  "type": "terminal",
  "title": "Verify LACP Port-Channel Status, Member Flags, and STP Integration on DS1",
  "prompt": "DS1#",
  "welcome": "Catalyst 9300 Distribution Switch DS1 (lab console)\nTicket: Verify new LACP trunk Po1 and inspect why member Gi1/0/46 on Po2 is not bundled.\nTry real IOS XE commands: show etherchannel summary, show lacp neighbor, show spanning-tree interface Port-channel1, show etherchannel load-balance",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show etherchannel summary": "Flags:  D - down        P - bundled in port-channel\n        I - stand-alone s - suspended\n        H - Hot-standby (LACP only)\n        R - Layer3      S - Layer2\n        U - in use      f - failed to allocate aggregator\n\nGroup  Port-channel  Protocol    Ports\n------+-------------+-----------+----------------------------------------\n1      Po1(SU)         LACP      Gi1/0/47(P)    Gi1/0/48(P)\n2      Po2(RU)         LACP      Gi1/0/45(P)    Gi1/0/46(I)",
    "show etherchannel load-balance": "EtherChannel Load-Balancing Configuration:\n        src-dst-ip\n\nEtherChannel Load-Balancing Addresses Used Per-Protocol:\nNon-IP: Source XOR Destination MAC address\n  IPv4: Source XOR Destination IP address",
    "show lacp neighbor": "Flags:  S - Device is requesting Slow LACPDUs  F - Device is requesting Fast LACPDUs\n        A - Device is in Active mode            P - Device is in Passive mode\n\nChannel group 1 neighbors\n                  LACP port                        Admin  Oper   Port        Port\nPort      Flags   Priority  Dev ID          Age    key    Key    Number      State\nGi1/0/47  SA      32768     0050.56bb.0100   12s   0x0    0x1    0x12F       0x3D\nGi1/0/48  SA      32768     0050.56bb.0100   12s   0x0    0x1    0x130       0x3D\nChannel group 2 neighbors\nGi1/0/45  SA      32768     0050.56cc.0200    8s   0x0    0x2    0x12D       0x3D",
    "show spanning-tree interface Port-channel1": "Vlan                Role Sts Cost      Prio.Nbr Type\n------------------- ---- --- --------- -------- --------------------------------\nVLAN0010            Root FWD 3         128.1001 P2p\nVLAN0020            Root FWD 3         128.1001 P2p\nVLAN0030            Root FWD 3         128.1001 P2p",
    "show spanning-tree interface Po1": "Vlan                Role Sts Cost      Prio.Nbr Type\n------------------- ---- --- --------- -------- --------------------------------\nVLAN0010            Root FWD 3         128.1001 P2p\nVLAN0020            Root FWD 3         128.1001 P2p\nVLAN0030            Root FWD 3         128.1001 P2p"
  },
  "tasks": [
    {
      "prompt": "Check bundle and member flags across all port-channels with show etherchannel summary",
      "accept": [
        "^show\\s+etherchannel\\s+summary$"
      ],
      "hint": "Run: show etherchannel summary",
      "success": "Verified Po1(SU) L2 trunk has both Gi1/0/47(P) and Gi1/0/48(P) bundled, while L3 Po2(RU) shows Gi1/0/46(I) stand-alone!"
    },
    {
      "prompt": "Inspect LACP partner neighbors with show lacp neighbor to see why Gi1/0/46 is stand-alone (I)",
      "accept": [
        "^show\\s+lacp\\s+neighbor$"
      ],
      "hint": "Run: show lacp neighbor",
      "success": "Confirmed Gi1/0/46 receives ZERO LACPDUs from the peer (peer missing LACP config, set to static 'on', or patched to wrong switch)."
    },
    {
      "prompt": "Verify Spanning Tree sees Po1 as one single forwarding logical link with show spanning-tree interface Port-channel1",
      "accept": [
        "^show\\s+spanning-tree\\s+interface\\s+(Port-channel1|Po1)$"
      ],
      "hint": "Run: show spanning-tree interface Port-channel1",
      "success": "Confirmed STP treats Po1 as one single FWD port with lower aggregate cost (3 vs 4 for a single 1G link)."
    }
  ]
}
```

## Reading `show etherchannel summary` failure flags

| Observed flag | Exact meaning | Root cause to investigate |
|---|---|---|
| **`Po1(SU)`** | Layer 2 (`S`) and in Use (`U`) | Healthy L2 EtherChannel |
| **`Po2(RU)`** | Layer 3 (`R`) and in Use (`U`) | Healthy L3 routed EtherChannel (`no switchport`) |
| **`Po1(SD)`** | Layer 2 (`S`) and Down (`D`) | All member links down or unbundled |
| **`(P)`** | Bundled in Port-Channel | Member healthy and carrying traffic |
| **`(s)`** | **Suspended** | Local/peer parameter mismatch (different allowed VLAN, native VLAN, speed, or duplex) |
| **`(I)`** | **Stand-alone** | No LACPDUs received (peer not configured for LACP, `passive`/`passive`, or `on` mismatch) |
| **`(H)`** | **Hot-standby** | LACP link > 8 active cap waiting for an active member to fail |

### Layer 2 vs Layer 3 LACP configuration syntax

```text
! Layer 2 LACP Trunk Bundle
DS1(config)# interface range GigabitEthernet1/0/47 - 48
DS1(config-if-range)# switchport mode trunk
DS1(config-if-range)# switchport trunk allowed vlan 10,20,30
DS1(config-if-range)# channel-group 1 mode active
DS1(config-if-range)# exit
DS1(config)# interface Port-channel1
DS1(config-if)# switchport trunk native vlan 999

! Layer 3 Routed LACP Bundle
DS1(config)# interface Port-channel2
DS1(config-if)# no switchport
DS1(config-if)# ip address 10.1.255.5 255.255.255.252
DS1(config)# interface range GigabitEthernet1/0/45 - 46
DS1(config-if-range)# no switchport
DS1(config-if-range)# channel-group 2 mode active
```

### LACP timers, hot-standby failover, and load-balancing tuning

Understanding LACP control-plane timers and hardware hashing prevents subtle performance and failover surprises during uplink upgrades:
- **LACP rate (`fast` vs `normal`)**: by default, IOS XE uses **slow/normal** LACPDU timers (sending one frame every **30 seconds** with a **90-second** timeout). On critical switch-to-core bundles where physical fiber may remain up across an upstream media converter or optical transport failure, configuring `lacp rate fast` on member interfaces switches LACPDU transmissions to **every 1 second** (3-second timeout). Note that LACP rate does **not** have to match on both ends (`show lacp neighbor` flags `S` vs `F` simply show what each partner requests).
- **LACP System Priority and Port Priority for `(H)` Hot-Standby links**: when a 10-port bundle connects two switches running LACP, only **8 members** can sit in `(P)` active forwarding simultaneously. The switch with the lower `lacp system-priority` (default `32768`) acts as the decision maker, selecting its 8 lowest `lacp port-priority` (default `32768`) interfaces as `(P)` and parking the remaining 2 ports as `(H)` hot-standby. Lowering `lacp port-priority 16384` on preferred optics guarantees those links stay active first and keeps hot-standby ports ready for instant promotion if an active fiber fails.
- **Tuning `port-channel load-balance` for real traffic mixes**: the Catalyst default on many platforms is `src-mac` or `src-dst-ip`. If a distribution switch sits behind one firewall MAC or NAT gateway IP, `src-mac` hashes every user session onto the exact same physical uplink member, starving the second fiber. Switching globally to `port-channel load-balance src-dst-mixed-ip-port` (or `src-dst-ip` plus `L4` ports where hardware supports it) spreads traffic across source/destination IPs and TCP/UDP ports, and `test etherchannel load-balance interface port-channel 1 ip <src> <dst>` proves which physical member a specific flow will choose before cutting traffic over.

### Change-window verification and exam-option differentiation

During a change window to bundle `Gi1/0/47` and `Gi1/0/48` into `Po1`, shut down the physical member interfaces (or stage the new Port-Channel during maintenance) before adding `channel-group 1 mode active`, apply trunk native and allowed VLAN rules onto `interface Port-channel1`, and bring both members up together. Verify three outputs before closing the ticket: `show etherchannel summary` must report **`Po1(SU)`** with **`(P)`** beside every member (never `(s)` or `(I)`), `show lacp neighbor` must list the expected peer Device ID on every member, and `show spanning-tree interface Port-channel1` must show STP treating the entire bundle as a single forwarding logical port with lower aggregate cost. On CCNA exam questions, immediately eliminate answers recommending `mode passive` on both switches, pairing `mode on` with `mode active`, changing VLANs on only one member port after bundling, or claiming EtherChannel doubles throughput for one single TCP session.

Both switches run `channel-group 1 mode active`, yet someone manually ran `switchport trunk native vlan 1` on `Gi1/0/48` while `Po1` uses native VLAN `999`.

:::predict Diagnose before checking: why does `Gi1/0/48` show `(s)` suspended while `Gi1/0/47` shows `(P)`?
Because member ports must have **identical** speed, duplex, trunk mode, native VLAN, and allowed VLAN list, IOS XE immediately places mismatched member `Gi1/0/48` into **`(s)` suspended** state until its settings match `Port-channel1`.
:::

:::warning Common EtherChannel & LACP pitfalls on CCNA 200-301 v2.0
- **Configuring `passive` on both ends (or `auto` + `auto` for PAgP)**: neither side initiates LACPDUs/PAgP frames, so the bundle never forms.
- **Mixing `mode on` with `mode active`**: incompatible; `on` only pairs with `on`.
- **Confusing `(s)` suspended with `(I)` stand-alone**: `(s)` = parameter mismatch (VLAN/speed/duplex); `(I)` = no LACP partner answering.
- **Editing individual physical members after bundling**: always apply trunk/VLAN changes on `interface Port-channelN`.
- **Expecting a single TCP file transfer to hit 2 Gbps across two 1G links**: per-flow hashing pins one flow to one physical member to prevent out-of-order packets.
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.1 EtherChannel checklist
- Distinguish LACP (IEEE 802.1AX: `active`/`passive`), PAgP (Cisco: `desirable`/`auto`), and Static (`on`) and identify every valid and invalid mode pairing.
- Configure L2 and L3 Port-Channels, list all mandatory matching member parameters, and explain global per-flow `port-channel load-balance` hashing.
- Interpret `show etherchannel summary` flags (`SU`, `RU`, `SD`, `P`, `s`, `I`, `H`) and `show lacp neighbor`.
:::
