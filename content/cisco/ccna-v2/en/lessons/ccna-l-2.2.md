---
id: ccna-l-2.2
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.2]
lang: en
title: "Edge ports for hosts: access VLANs, voice VLANs, PoE and port-level settings"
summary: "How to configure an access port for desktops, printers and IP phones, including the voice VLAN, PortFast and Power over Ethernet."
origin: ai-draft
sources:
  - url: https://www.cisco.com/c/en/us/products/collateral/switches/catalyst-9200-series-switches/catalyst-9200cx-architecture-wp.html
    title: "Catalyst 9200CX Architecture White Paper, Table 1 (Cisco)"
    checked: 2026-12-25
    expect: ["Host PSE Power", "71.3"]
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.3bt/6749/
    title: "IEEE 802.3bt, Power over Ethernet"
    checked: 2026-11-23
    expect: ["Power"]
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, Station and Media Access Control Connectivity Discovery"
    checked: 2026-11-23
    expect: ["Station and Media Access Control Connectivity Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Floor-3 Rollout: 40 Desks With Daisy-Chained IP Phones, PCs, and PoE Budget Limits
Forty new employee workstations each plug a PC into the rear switch port of a Cisco IP Phone, which then connects via a single cable to access switch `SW-F3`. Voice traffic must stay isolated from PC broadcasts for QoS and security, phones must draw PoE cleanly without exhausting the switch power supply, and plugging a stray desktop switch into a wall jack must never trigger a spanning-tree loop.
:::

## Standard access port hardening vs multi-VLAN voice access ports

A standard **access port** carries a single untagged VLAN (`switchport mode access` + `switchport access vlan 30`), disables DTP negotiation automatically, and pairs **`spanning-tree portfast`** (skips the 30-second STP listening/learning wait so DHCP/PXE boots cleanly) with **`spanning-tree bpduguard enable`** (instantly err-disables the port if anyone plugs in a rogue switch sending BPDUs).

### How `switchport voice vlan` works on one cable

An enterprise IP phone contains an internal 3-port mini-switch (uplink to Catalyst, internal phone CPU, rear jack to PC). Configuring **`switchport voice vlan 130`** keeps the Catalyst port in **static access mode** (never `switchport mode trunk`) while carrying **two VLANs simultaneously**:
- **PC data frames**: **untagged** in the **access VLAN (`30`)**.
- **IP phone voice frames**: **802.1Q tagged** in the **voice VLAN (`130`)** (and marked with CoS/DSCP priority for QoS).

How does the phone know to tag VLAN 130? Upon boot, the switch advertises the Voice VLAN ID to the phone via **CDP** (Cisco phones) or **LLDP-MED** (multi-vendor phones). If CDP/LLDP is disabled on that port, the phone stays stuck in the untagged data VLAN, pulls the wrong DHCP scope (missing Option 150 TFTP), and fails to register while the PC behind it works fine.

## Power over Ethernet (IEEE 802.3af / at / bt) standards

In PoE, the switch acts as **PSE (Power Sourcing Equipment)** and the phone, AP, or camera acts as **PD (Powered Device)**:

| IEEE Standard | Marketing Name | Max PSE Power (at switch port) | Guaranteed Power at PD (after 100 m loss) | Typical devices |
|---|---|---|---|---|
| **IEEE 802.3af** | PoE (Type 1) | **15.4 W** | 12.95 W | Basic IP phones, simple sensors |
| **IEEE 802.3at** | **PoE+ (Type 2)** | **30.0 W** | 25.5 W | Enterprise Wi-Fi APs, video phones, PTZ cameras |
| **IEEE 802.3bt Type 3, Class 6** | **PoE++ / UPOE** | **60 W** | 51 W | High-power Wi-Fi 6E/7 APs, video conferencing |
| **IEEE 802.3bt Type 4, Class 8** | **PoE++** | **90 W** | 71.3 W | Thin clients, smart building lighting, kiosks |

IOS XE PoE interface controls:
- **`power inline auto`** (default): detects PD resistance/class via IEEE or CDP/LLDP-MED and allocates power dynamically.
- **`power inline never`**: disables PoE completely (good for self-powered printers or uplinks).
- **`power inline static max <milliwatts>`**: pre-reserves a fixed wattage from the switch's total PoE budget even before the device boots.
- **`power inline police`**: shuts down or logs a PD drawing more power than allocated.

## Configuring and verifying 40 desk ports on `SW-F3`

```text
SW-F3(config)# vlan 30
SW-F3(config-vlan)# name DATA-F3
SW-F3(config-vlan)# vlan 130
SW-F3(config-vlan)# name VOICE-F3
SW-F3(config-vlan)# exit
SW-F3(config)# interface range GigabitEthernet1/0/1 - 40
SW-F3(config-if-range)# description DESK-PHONE-PC
SW-F3(config-if-range)# switchport mode access
SW-F3(config-if-range)# switchport access vlan 30
SW-F3(config-if-range)# switchport voice vlan 130
SW-F3(config-if-range)# spanning-tree portfast
SW-F3(config-if-range)# spanning-tree bpduguard enable
SW-F3(config-if-range)# power inline auto
```

Verify both VLAN membership and PoE budget consumption:

```text
SW-F3# show interfaces GigabitEthernet1/0/1 switchport
Name: Gi1/0/1
Switchport: Enabled
Administrative Mode: static access
Operational Mode: static access
Access Mode VLAN: 30 (DATA-F3)
Voice VLAN: 130 (VOICE-F3)

SW-F3# show power inline
Available:740.0(w)  Used:132.4(w)  Remaining:607.6(w)

Interface Admin  Oper       Power(Watts)   Device              Class Max
Gi1/0/1   auto   on         6.3            Cisco IP Phone 8851 3     30.0
Gi1/0/2   auto   on         6.3            Cisco IP Phone 8851 3     30.0
Gi1/0/3   auto   off        0.0            n/a                 n/a   30.0
```

Notice `show vlan brief` lists `Gi1/0/1` inside **both** VLAN 30 and VLAN 130 even though `Operational Mode` remains `static access`. Also confirm phone discovery with `show cdp neighbors Gi1/0/1 detail` or `show lldp neighbors Gi1/0/1 detail`.

### PoE allocation mechanics, LLDP-MED negotiation, and budget math

Understanding how IOS XE allocates PoE and prevents switch power exhaustion saves hours during floor cutovers:
- **IEEE 802.3af/at/bt hardware classification vs CDP/LLDP-MED**: before enabling 48 V DC power, the PSE performs low-voltage resistance detection (confirming a valid PD signature around 25 kOhm so it never damages a non-PoE PC NIC) and classification (Classes 0 through 8). A Class 3 phone initially reserves **15.4 W** from the switch's PoE budget at boot even if it actually draws only **6.3 W**. Once the phone boots and runs **CDP** or **LLDP-MED** power negotiation (`TLV`), the switch fine-tunes the allocation down to the exact requested wattage (for example 6.3 W or 7.1 W), freeing unused watts back into `Remaining` budget for the rest of the closet.
- **Planning switch PoE budgets for mixed 48-port switches**: a 48-port Catalyst switch with a single 740 W power supply provides `740 W` minus switch chassis overhead (check `Available` in `show power inline`). Forty Cisco 8851 phones drawing `6.3 W` consume roughly `252 W`, leaving generous headroom; however, adding twenty Wi-Fi 6E PoE+ (`30 W`) or PoE++ (`60 W`) access points quickly hits the `740 W` ceiling unless you add a second PSU or deploy UPOE+ switches. If the budget is exhausted, higher-numbered ports or lower-priority ports stay **`off`** (`Power denied`) and log `%ILPOWER-3-CONTROLLER_PORT_ERR`.
- **Voice QoS trust boundary on desk ports**: phones mark RTP audio with **DSCP EF (46)** / **CoS 5**, whereas untrusted PCs plugged behind the phone might mark bulk downloads with high CoS values. Catalyst access templates often add `mls qos trust device cisco-phone` or `auto qos voip cisco-phone` so the switch trusts DSCP/CoS markings arriving from the authenticated IP phone while remarking untagged PC traffic down to best-effort `0`.

### Change-window verification and exam-option differentiation

When turning up new Floor-3 desk jacks, run three verification checks in sequence: run `show interfaces Gi1/0/1 switchport` to verify `Operational Mode: static access`, `Access Mode VLAN: 30`, and `Voice VLAN: 130`; run `show power inline` to confirm `Oper: on` and healthy `Remaining` wattage; and run `show cdp neighbors Gi1/0/1 detail` (or `show lldp neighbors detail`) to confirm the phone pulled an IP in VLAN 130. On CCNA exam questions, reject answers recommending `switchport mode trunk` for standard desk IP phones, disabling CDP/LLDP globally on a voice switch, or enabling `spanning-tree portfast` without `bpduguard` on user wall jacks.

Both PC and phone get power and link up on `Gi1/0/5`, the PC pulls `10.30.0.45` and browses fine, yet the phone pulls `10.30.0.46` (data VLAN) instead of a `10.130.x.x` voice IP.

:::predict Diagnose before checking: why does the PC work perfectly while the Cisco IP Phone plugged into the same jack never registers?
Either **`switchport voice vlan 130`** was omitted on `Gi1/0/5`, or **CDP/LLDP** was disabled on that port (`no cdp enable` / `no lldp transmit`), preventing the switch from telling the phone to tag VLAN 130.
:::

:::warning Common access port, voice VLAN, and PoE pitfalls on CCNA 200-301 v2.0
- **Configuring `switchport mode trunk` for a desk IP phone**: unnecessary and insecure; use `switchport mode access` + `switchport access vlan` + `switchport voice vlan`.
- **Enabling PortFast without BPDU Guard**: a user plugging a small unmanaged switch into two wall jacks can form an instant broadcast storm.
- **Disabling CDP and LLDP globally on a voice switch**: breaks automatic Voice VLAN discovery and fine-grained PoE wattage negotiation for IP phones.
- **Forgetting total switch PoE budget**: 48 PoE+ ports at 30 W would demand 1,440 W; if the switch power supply provides only 740 W (`show power inline`), later ports stay `off` (power denied).
- **Leaving host ports in default VLAN 1**: always assign an explicit data VLAN and shut down unused ports.
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.2 host edge port checklist
- Configure access ports cleanly with `switchport mode access`, `switchport access vlan`, `switchport voice vlan`, `spanning-tree portfast`, and `spanning-tree bpduguard enable`.
- Explain how data (untagged) and voice (802.1Q tagged) share one access port and how CDP/LLDP-MED deliver the Voice VLAN ID to IP phones.
- Memorize PoE standards (`802.3af` 15.4 W, `802.3at` 30 W, `802.3bt` Type 3/Class 6 60 W / 51 W, Type 4/Class 8 90 W PSE / 71.3 W PD), PSE vs PD roles, `power inline` options, and `show power inline` / `show interfaces switchport` output.
:::
