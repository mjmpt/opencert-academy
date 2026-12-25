---
id: ccna-l-2.2b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.2]
lang: en
title: "Edge ports for access points, virtualized hosts, appliances and IoT devices"
summary: "Port configuration for controller-based and standalone access points, hypervisor hosts, network appliances and IoT devices, with the safety settings each one needs."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://standards.ieee.org/ieee/802.1AX/6768/
    title: "IEEE 802.1AX, Link Aggregation"
    checked: 2026-11-23
    expect: ["Link Aggregation"]
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, Station and Media Access Control Connectivity Discovery"
    checked: 2026-11-23
    expect: ["Station and Media Access Control Connectivity Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Hospital Wing Deployment: Four Completely Different Edge Devices on One Access Switch
In one maintenance window, a hospital floor switch must onboard local-mode lightweight APs, a FlexConnect branch AP, a dual-NIC hypervisor host carrying three clinical VLANs, and legacy IoT infusion-pump monitors. Applying one generic access-port template breaks either the FlexConnect SSIDs or the hypervisor VMs, while leaving IoT sensors unsegmented violates clinical security policy.
:::

## Matching Cisco switchport templates to every edge device role

| Edge device category | Switchport mode | Required VLANs | Mandatory extras & guardrails |
|---|---|---|---|
| **Desktop / printer** | Static Access | 1 Data VLAN | `portfast`, `bpduguard`, Port Security |
| **IP phone + PC** | Static Access + Voice | Data (untagged) + Voice (tagged) | `portfast`, `bpduguard`, PoE, CDP/LLDP-MED |
| **IoT sensor / medical device** | Static Access | **Dedicated isolated IoT VLAN** | `portfast`, `bpduguard`, `port-security max 1`, `storm-control`, strict L3 ACL |
| **Lightweight AP (Local Mode)** | **Static Access** | **1 AP Management VLAN** | `portfast`, PoE+ (`power inline auto`); all SSIDs tunnel via **CAPWAP** to WLC |
| **Lightweight AP (FlexConnect) / Autonomous AP** | **802.1Q Trunk** | **Native = AP Mgmt** + allowed SSID VLANs | `spanning-tree portfast trunk`, PoE+, exact native VLAN match |
| **Hypervisor host (ESXi/Hyper-V/KVM)** | **802.1Q Trunk** (often LACP Po) | **Identical cluster VM VLANs** | `spanning-tree portfast trunk`, **NO `port-security max 1`** |
| **Network appliance (Firewall / WLC / LB)** | Trunk or Routed (often LACP) | Per appliance architecture | Matching LACP mode, identical allowed/native VLANs, MTU/jumbo if needed |

### Why Local Mode APs vs FlexConnect APs use different switchports

- **Local-Mode Lightweight AP**: tunnels 100% of client traffic inside **CAPWAP** straight back to the Wireless LAN Controller (WLC), where the WLC maps clients onto their VLANs. Therefore the access switch port only ever sees the AP's own IP in the **AP Management VLAN** -> configure a simple **access port**.
- **FlexConnect (local switching) or Autonomous AP**: bridges wireless client frames directly onto the local switch tagged with each SSID's VLAN while keeping AP management untagged -> configure an **802.1Q trunk** with `switchport trunk native vlan <mgmt>` and `switchport trunk allowed vlan <mgmt,ssid1,ssid2>`.

## Complete multi-role Catalyst configuration on `SW-H2`

```text
! 1. Local-Mode Lightweight AP (single VLAN via CAPWAP)
SW-H2(config)# interface GigabitEthernet1/0/10
SW-H2(config-if)# description AP-LOCAL-H2-01
SW-H2(config-if)# switchport mode access
SW-H2(config-if)# switchport access vlan 50
SW-H2(config-if)# spanning-tree portfast
SW-H2(config-if)# power inline auto

! 2. FlexConnect AP (trunk with native management VLAN 50 + local SSID VLANs 60,70)
SW-H2(config)# interface GigabitEthernet1/0/11
SW-H2(config-if)# description AP-FLEX-H2-02
SW-H2(config-if)# switchport mode trunk
SW-H2(config-if)# switchport trunk native vlan 50
SW-H2(config-if)# switchport trunk allowed vlan 50,60,70
SW-H2(config-if)# spanning-tree portfast trunk
SW-H2(config-if)# power inline auto

! 3. Isolated IoT Medical Sensor (strict MAC cap + broadcast storm control)
SW-H2(config)# interface GigabitEthernet1/0/12
SW-H2(config-if)# description IOT-PUMP-ROOM-14
SW-H2(config-if)# switchport mode access
SW-H2(config-if)# switchport access vlan 80
SW-H2(config-if)# spanning-tree portfast
SW-H2(config-if)# spanning-tree bpduguard enable
SW-H2(config-if)# switchport port-security
SW-H2(config-if)# switchport port-security maximum 1
SW-H2(config-if)# switchport port-security violation restrict
SW-H2(config-if)# storm-control broadcast level 5.00

! 4. Hypervisor Cluster Host (LACP trunk carrying identical cluster VLANs, NO max-1 MAC cap)
SW-H2(config)# interface range GigabitEthernet1/0/20 - 21
SW-H2(config-if-range)# switchport mode trunk
SW-H2(config-if-range)# switchport trunk allowed vlan 110,120,130
SW-H2(config-if-range)# spanning-tree portfast trunk
SW-H2(config-if-range)# channel-group 5 mode active
```

Verify every role and confirm no unused ports remain active in VLAN 1 (unused ports should be placed in `shutdown` inside a blackhole/parking VLAN):

```text
SW-H2# show interfaces status
Port      Name              Status       Vlan   Duplex Speed Type
Gi1/0/10  AP-LOCAL-H2-01    connected    50     a-full a-1000 10/100/1000BaseTX
Gi1/0/11  AP-FLEX-H2-02     connected    trunk  a-full a-1000 10/100/1000BaseTX
Gi1/0/12  IOT-PUMP-ROOM-14  connected    80     a-full a-100  10/100/1000BaseTX
Po5       HYP-HOST-3        connected    trunk  a-full a-2000
```

### 4-step checklist when a new AP fails to join its WLC

1. **PoE & VLAN**: confirm `Oper: on` in `show power inline` and matching management VLAN.
2. **DHCP lease**: confirm the AP received an IP, mask, and gateway on VLAN 50.
3. **WLC reachability**: verify routing and UDP 5246/5247 (CAPWAP) firewall rules between VLAN 50 and the WLC.
4. **WLC discovery**: verify DHCP **Option 43**, DNS (`CISCO-CAPWAP-CONTROLLER`), or static WLC IP on the AP.

### Hypervisor trunks, IoT isolation, and unused-port hygiene

Different non-PC edge devices break in distinct ways when given a generic desktop template:
- **Hypervisor NIC teaming and `portfast trunk`**: an ESXi or KVM host hosting twenty virtual machines originates frames from twenty different virtual MAC addresses on the same physical port. Leaving `switchport port-security` enabled with the default `maximum 1` trips a security violation (`err-disabled`) the moment the second VM powers on. Pair `switchport mode trunk` with `spanning-tree portfast trunk` (never plain `portfast`, which IOS XE ignores on an operational trunk unless `trunk` is specified) so the virtual switch links recover immediately on reboot without waiting 30 seconds, while matching either static teaming (`no channel-group`) or active 802.3ad LACP (`channel-group 5 mode active`) on both the Catalyst switch and the hypervisor vSwitch.
- **IoT segmentation and storm-control boundaries**: medical infusion pumps, badge readers, and HVAC controllers often run unpatchable embedded OS kernels and broadcast chatty discovery traffic. Isolating them in a dedicated VLAN with `switchport port-security maximum 1`, `violation restrict` (which drops unauthorized MACs and increments syslog/SNMP counters without locking out a life-safety device completely unless policy demands `shutdown`), `storm-control broadcast level 5.00`, and an SVI ACL permitting only the exact clinical server IP and TCP/UDP ports contains lateral movement without disrupting patient care.
- **Unused port parking**: any unpatched wall jack on `SW-H2` must be configured with `switchport mode access`, assigned to an isolated unused parking VLAN (for example VLAN `999`, never VLAN `1`), and placed in `shutdown` so nobody can walk into a hallway and plug into clinical VLANs.
- **Native VLAN consistency on FlexConnect AP trunks**: when a FlexConnect AP uses an 802.1Q trunk with untagged AP management in VLAN `50`, both the Catalyst port (`switchport trunk native vlan 50`) and the AP's FlexConnect VLAN mapping in the WLC must agree on VLAN `50` as native. If the switch defaults to native VLAN `1` while the AP expects `50`, the AP drops off the WLC immediately after downloading FlexConnect config, even though its initial boot worked.

### Change-window verification and exam-option differentiation

Before handing `SW-H2` back to hospital operations, verify `show interfaces status` shows `connected` with the exact VLAN or `trunk` per role, `show etherchannel summary` shows `Po5(SU)` with `(P)` on both hypervisor links, `show port-security interface Gi1/0/12` confirms `Secure-up` with `Maximum MAC Addresses: 1`, and `show power inline` confirms every AP negotiates full PoE+ wattage (`25.5 W` or `30 W` class) rather than running degraded on `15.4 W` 802.3af (which disables secondary 5/6 GHz radios or USB ports). On CCNA exam questions, eliminate choices that put FlexConnect APs on access ports, put `port-security max 1` on multi-VM hypervisor trunks, or leave unused ports unshut in VLAN 1.

An engineer configured `Gi1/0/11` as `switchport mode access` in VLAN 50 instead of a trunk.

:::predict Diagnose before checking: why does the FlexConnect AP join the WLC fine, yet clients on the Guest SSID (VLAN 70) get `169.254.x.x`?
Because the AP's untagged management traffic sits in VLAN 50, the AP boots and registers with the WLC normally. However, when FlexConnect tags Guest client frames with **VLAN 70**, the access port drops every tagged frame. Switching `Gi1/0/11` to an 802.1Q trunk with `native vlan 50` and `allowed vlan 50,60,70` fixes Guest Wi-Fi immediately.
:::

:::warning Common edge-role configuration pitfalls on CCNA 200-301 v2.0
- **Putting a FlexConnect or autonomous multi-SSID AP on an access port**: management works while locally switched SSID VLANs drop silently.
- **Putting `switchport port-security maximum 1` on a hypervisor trunk**: shuts down the host uplink as soon as the second VM sends traffic.
- **Placing unpatchable IoT devices in the corporate user VLAN**: gives a compromised sensor direct Layer 2 access to employee laptops.
- **Leaving unused access ports `no shutdown` in VLAN 1**: always `shutdown` unused jacks and assign them to an unused parking VLAN.
- **Enabling LACP on switch ports toward a hypervisor configured for static NIC teaming (route based on originating virtual port)**: LACP requires matching 802.3ad LACP on the hypervisor vSwitch/vDS.
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.2 multi-role edge port checklist
- Select access vs 802.1Q trunk vs LACP Port-Channel for Local-Mode APs, FlexConnect/Autonomous APs, hypervisor hosts, appliances, and IoT sensors.
- Apply role-appropriate safeguards (`portfast`, `portfast trunk`, `bpduguard`, `port-security`, `storm-control`, PoE+, unused port parking) without breaking multi-MAC hosts.
- Troubleshoot AP WLC-join failures (PoE -> DHCP -> routing/CAPWAP -> Option 43/DNS) using `show interfaces status`, `show power inline`, and `show port-security interface`.
:::
