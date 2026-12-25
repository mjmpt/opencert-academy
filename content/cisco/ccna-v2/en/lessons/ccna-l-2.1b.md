---
id: ccna-l-2.1b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.1]
lang: en
title: "802.1Q trunks: tagging, native VLAN, allowed VLANs, DTP and router on a stick"
summary: "How trunks carry several VLANs on one link, how to configure and verify them, and what goes wrong with native VLAN mismatches and pruned VLAN lists."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3, Standard for Ethernet"
    checked: 2026-11-23
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Campus Trunk Incident: VLAN 30 Drops Across the Uplink While Syslog Screams Native VLAN Mismatch
Right after linking Floor-2 switch `SW-F2` to the data-center distribution switch `SW-DC`, VLANs 10 and 20 work cleanly yet VLAN 30 users cannot reach any server, and `%CDP-4-NATIVE_VLAN_MISMATCH` fills syslog. Simultaneously, a remote branch needs Router-on-a-Stick subinterfaces for three VLANs. Reading the four output blocks of `show interfaces trunk` exposes every 802.1Q trunk fault in seconds.
:::

## IEEE 802.1Q tagging, native VLAN, and allowed VLAN rules

An **IEEE 802.1Q trunk** carries multiple VLANs over a single physical link by inserting a **4-byte 802.1Q header** (`TPID 0x8100` + 3-bit 802.1p CoS priority + 1-bit DEI + **12-bit VLAN ID** supporting usable VLANs `1..4094`: `1..1005` normal range, `1006..4094` extended range) into Ethernet frames, growing max Ethernet frame size from `1518` to `1522` bytes.

- **Native VLAN**: the single VLAN transmitted **untagged** across an 802.1Q trunk (default **VLAN 1**). Both ends **must match**; a mismatch causes silent **VLAN hopping/leakage** (frames sent untagged from VLAN 1 land inside VLAN 999 on the peer) and repeated `%CDP-4-NATIVE_VLAN_MISMATCH` and STP inconsistency warnings. Best practice: assign an unused dedicated native VLAN (such as `999`) identically on both ends.
- **Allowed VLAN list**: trunks permit VLANs `1..4094` by default. Restricting with `switchport trunk allowed vlan 10,20,30,999` limits broadcast propagation. **Critical syntax rule**: when adding a new VLAN to an existing live trunk, always include the **`add`** keyword (`switchport trunk allowed vlan add 30`); omitting `add` overwrites the entire list and drops every other VLAN immediately.

## DTP negotiation matrix (Cisco Dynamic Trunking Protocol)

| Switch A Mode | Switch B `trunk` | Switch B `dynamic desirable` | Switch B `dynamic auto` | Switch B `access` |
|---|---|---|---|---|
| **`trunk`** | Trunk | Trunk | Trunk | **Mismatch (broken)** |
| **`dynamic desirable`** | Trunk | Trunk | Trunk | Access |
| **`dynamic auto`** | Trunk | Trunk | **Access (no trunk)** | Access |
| **`access`** | **Mismatch (broken)** | Access | Access | Access |

Hardening best practice: never rely on DTP. Explicitly configure **`switchport mode trunk`** + **`switchport nonegotiate`** on switch-to-switch trunks and **`switchport mode access`** on host ports so a rogue endpoint cannot negotiate a trunk. (Older Catalyst models supporting legacy ISL require `switchport trunk encapsulation dot1q` before `switchport mode trunk`.)

### Reading all four blocks of `show interfaces trunk` methodically

Knowing what each section of **`show interfaces trunk`** proves eliminates guesswork during a VLAN outage:
1. **Block 1 (`Mode`, `Encapsulation`, `Status`, `Native vlan`)**: confirms `802.1q` trunking succeeded and reveals whether the local **Native VLAN** matches the peer switch.
2. **Block 2 (`Vlans allowed on trunk`)**: reflects the manual `switchport trunk allowed vlan` filter configured on the port (`1..4094` by default). If VLAN 30 is missing here, add it explicitly with `add`.
3. **Block 3 (`Vlans allowed and active in management domain`)**: intersects Block 2 with VLANs that actually **exist and are active** in the switch's local VLAN database (`show vlan brief`). If VLAN 30 appears in Block 2 yet disappears in Block 3, the VLAN was never created (`vlan 30`) or was shut down locally.
4. **Block 4 (`Vlans in spanning tree forwarding state and not pruned`)**: shows which allowed, active VLANs are currently **forwarding** under STP and not blocked by VTP pruning or an inconsistent port state. Only VLANs surviving all four blocks carry user traffic across the wire.

## Interactive Cisco IOS XE CLI console: diagnose the 4 blocks of `show interfaces trunk`

Inspect `SW-F2#` to verify trunk operational status, native VLAN alignment, allowed vs active VLANs, and STP forwarding across `Gi1/0/49`:

```oca-lab
{
  "id": "ccna-l-2-1b-trunk-cli",
  "type": "terminal",
  "title": "Diagnose Missing VLAN 30 Across an 802.1Q Trunk on SW-F2",
  "prompt": "SW-F2#",
  "welcome": "Catalyst 9200 IOS XE Switch SW-F2 (lab console)\nTicket: VLAN 30 users cannot reach servers across uplink Gi1/0/49; CDP logs show native VLAN mismatch.\nTry real IOS XE commands: show interfaces trunk, show interfaces Gi1/0/49 switchport, show vlan brief",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show interfaces trunk": "Port        Mode         Encapsulation  Status        Native vlan\nGi1/0/49    on           802.1q         trunking      1\n\nPort        Vlans allowed on trunk\nGi1/0/49    10,20,30,999\n\nPort        Vlans allowed and active in management domain\nGi1/0/49    10,20,999\n\nPort        Vlans in spanning tree forwarding state and not pruned\nGi1/0/49    10,20,999",
    "show int trunk": "Port        Mode         Encapsulation  Status        Native vlan\nGi1/0/49    on           802.1q         trunking      1\n\nPort        Vlans allowed on trunk\nGi1/0/49    10,20,30,999\n\nPort        Vlans allowed and active in management domain\nGi1/0/49    10,20,999\n\nPort        Vlans in spanning tree forwarding state and not pruned\nGi1/0/49    10,20,999",
    "show interfaces Gi1/0/49 switchport": "Name: Gi1/0/49\nSwitchport: Enabled\nAdministrative Mode: trunk\nOperational Mode: trunk\nAdministrative Trunking Encapsulation: dot1q\nOperational Trunking Encapsulation: dot1q\nNegotiation of Trunking: Off\nTrunking Native Mode VLAN: 1 (default)\nTrunking VLANs Enabled: 10,20,30,999",
    "show interfaces GigabitEthernet1/0/49 switchport": "Name: Gi1/0/49\nSwitchport: Enabled\nAdministrative Mode: trunk\nOperational Mode: trunk\nAdministrative Trunking Encapsulation: dot1q\nOperational Trunking Encapsulation: dot1q\nNegotiation of Trunking: Off\nTrunking Native Mode VLAN: 1 (default)\nTrunking VLANs Enabled: 10,20,30,999",
    "show vlan brief": "VLAN Name                             Status    Ports\n---- -------------------------------- --------- -------------------------------\n1    default                          active    \n10   STAFF                            active    Gi1/0/1, Gi1/0/2\n20   VOICE                            active    Gi1/0/3\n999  NATIVE-UNUSED                    active",
    "show int Gi1/0/49 switchport": "Name: Gi1/0/49\nSwitchport: Enabled\nAdministrative Mode: trunk\nOperational Mode: trunk\nAdministrative Trunking Encapsulation: dot1q\nOperational Trunking Encapsulation: dot1q\nNegotiation of Trunking: Off\nTrunking Native Mode VLAN: 1 (default)\nTrunking VLANs Enabled: 10,20,30,999",
    "show int GigabitEthernet1/0/49 switchport": "Name: Gi1/0/49\nSwitchport: Enabled\nAdministrative Mode: trunk\nOperational Mode: trunk\nAdministrative Trunking Encapsulation: dot1q\nOperational Trunking Encapsulation: dot1q\nNegotiation of Trunking: Off\nTrunking Native Mode VLAN: 1 (default)\nTrunking VLANs Enabled: 10,20,30,999"
  },
  "tasks": [
    {
      "prompt": "Display all four 802.1Q trunk verification tables using show interfaces trunk",
      "accept": [
        "^show\\s+int(erfaces)?\\s+trunk$"
      ],
      "hint": "Run: show interfaces trunk",
      "success": "Spotted TWO faults immediately: Native vlan is 1 (peer SW-DC uses 999), and VLAN 30 is in 'Vlans allowed' yet MISSING from 'Vlans allowed and active'!"
    },
    {
      "prompt": "Check the local VLAN database with show vlan brief to confirm why VLAN 30 is missing from the active block",
      "accept": [
        "^show\\s+vlan\\s+brief$"
      ],
      "hint": "Run: show vlan brief",
      "success": "Confirmed VLAN 30 was never created in SW-F2's local VLAN database (creating 'vlan 30' brings it into active & forwarding blocks)."
    },
    {
      "prompt": "Verify DTP negotiation status and native VLAN on Gi1/0/49 with show interfaces Gi1/0/49 switchport",
      "accept": [
        "^show\\s+int(erfaces)?\\s+(GigabitEthernet|Gi)1/0/49\\s+switchport$"
      ],
      "hint": "Run: show interfaces Gi1/0/49 switchport",
      "success": "Confirmed Negotiation of Trunking: Off (nonegotiate set) and Native Mode VLAN: 1, ready to fix with switchport trunk native vlan 999."
    }
  ]
}
```

## Fixing the trunk and configuring Router-on-a-Stick (ROAS)

```text
! Hardened Catalyst switch trunk (identical native & allowed VLANs on both ends)
SW-F2(config)# vlan 30
SW-F2(config-vlan)# name SERVERS
SW-F2(config-vlan)# exit
SW-F2(config)# interface GigabitEthernet1/0/49
SW-F2(config-if)# switchport mode trunk
SW-F2(config-if)# switchport nonegotiate
SW-F2(config-if)# switchport trunk native vlan 999
SW-F2(config-if)# switchport trunk allowed vlan 10,20,30,999
```

For small branch sites without a multilayer switch, configure **Router-on-a-Stick** using 802.1Q subinterfaces on one physical trunk link (the physical parent interface stays `no shutdown` with **no IP address**):

```text
BR1(config)# interface GigabitEthernet0/0/1
BR1(config-if)# no shutdown
BR1(config-if)# interface GigabitEthernet0/0/1.10
BR1(config-subif)# encapsulation dot1Q 10
BR1(config-subif)# ip address 10.2.10.1 255.255.255.0
BR1(config-subif)# interface GigabitEthernet0/0/1.20
BR1(config-subif)# encapsulation dot1Q 20
BR1(config-subif)# ip address 10.2.20.1 255.255.255.0
BR1(config-subif)# interface GigabitEthernet0/0/1.99
BR1(config-subif)# encapsulation dot1Q 99 native
BR1(config-subif)# ip address 10.2.99.1 255.255.255.0
```

Verify ROAS gateways with `show ip interface brief` and `show vlans`. Note that every inter-VLAN packet traverses the single physical link twice (ingress + egress), capping throughput under heavy east-west load.

### Change-window precautions and verifying Router-on-a-Stick vs switch trunks

When modifying live trunks during a maintenance window, protect your SSH management reachability and verify peer symmetry:
1. **Always check `switchport trunk allowed vlan` before editing**: typing `switchport trunk allowed vlan 30` instead of `switchport trunk allowed vlan add 30` drops every existing VLAN immediately (including your management VLAN) and locks you out of remote switches until local console recovery or `reload in` rollback.
2. **Check both sides of the native VLAN change**: moving a live trunk from native VLAN `1` to `999` triggers temporary `%CDP-4-NATIVE_VLAN_MISMATCH` and STP port-inconsistency logs until the peer switch updates to `999` as well. Verify both ends match with `show interfaces trunk` and `show cdp neighbors detail`.
3. **Verify ROAS native subinterface tagging**: in Router-on-a-Stick (`BR1`), the subinterface matching the switch's native VLAN must carry **`encapsulation dot1Q 99 native`** (while normal tagged VLANs omit `native`), and the parent interface `Gi0/0/1` must remain `no shutdown` with zero IP address configured directly on the parent.

### Exam-option differentiation: trunk faults vs DTP vs ROAS

Keep these three exam traps separate:
- **DTP pair `dynamic auto` + `dynamic auto`**: both ports listen passively and never send DTP initiation frames, so the link forms an **access** port rather than a trunk. Change at least one side to `trunk` or `dynamic desirable` (or hard-set `trunk` + `nonegotiate` on both).
- **DTP pair `trunk` + `access`**: creates a hard mismatch where one side tags 802.1Q frames and the other expects untagged access traffic, breaking connectivity.
- **VLAN present in Block 2 (`allowed`) yet absent in Block 3 (`allowed and active`)**: do not blame STP first; create **`vlan <id>`** in the switch's local VLAN database and confirm it becomes `active` in `show vlan brief`.

:::predict Diagnose before checking: what breaks if you type `switchport trunk allowed vlan 40` on a trunk carrying VLANs 10, 20, and 30?
Omitting **`add`** immediately **replaces** the entire allowed list with VLAN `40` alone, cutting off VLANs `10`, `20`, and `30` across the trunk (and potentially dropping your own SSH management session). Always type **`switchport trunk allowed vlan add 40`**.
:::

:::warning Common 802.1Q trunk and ROAS pitfalls on CCNA 200-301 v2.0
- **Forgetting `add` in `switchport trunk allowed vlan add <id>`**: wipes out every existing VLAN on the trunk.
- **Expecting two `dynamic auto` ports to form a trunk**: both sides wait passively, so the link stays an **access** port.
- **Missing `vlan <id>` in the local VLAN database**: the VLAN appears in `Vlans allowed on trunk` yet is missing from `Vlans allowed and active`, dropping all traffic.
- **Omitting `no shutdown` on the parent physical interface in ROAS**: every subinterface stays `administratively down` until the parent interface is enabled.
- **Forgetting `native` on the matching ROAS subinterface (`encapsulation dot1Q 99 native`)**: untagged frames in the native VLAN are dropped by the router.
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.1 802.1Q trunking checklist
- Configure 802.1Q trunks (`switchport mode trunk`, `switchport nonegotiate`, `switchport trunk native vlan`, `switchport trunk allowed vlan [add|remove]`) and predict DTP mode combinations.
- Read all four output blocks of `show interfaces trunk` to distinguish missing allowed VLANs, uncreated VLANs, and STP-blocked VLANs.
- Configure and troubleshoot Router-on-a-Stick subinterfaces (`encapsulation dot1Q <id> [native]`, parent `no shutdown`).
:::
