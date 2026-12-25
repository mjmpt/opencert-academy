---
id: ccna-l-2.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.3]
lang: en
title: "CDP and LLDP: discovering neighbors and validating network documentation"
summary: "How CDP and LLDP advertise device identity, which commands list neighbors, how to compare the output with the network diagram, and when to turn discovery off."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, Station and Media Access Control Connectivity Discovery"
    checked: 2026-11-23
    expect: ["Station and Media Access Control Connectivity Discovery"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3, Standard for Ethernet"
    checked: 2026-11-23
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Documentation Audit: Stale Rack Diagram and an Invisible Non-Cisco Switch
During an infrastructure audit, the floor diagram claims `DS1` port `Gi1/0/24` feeds a small printer switch, yet traffic patterns suggest an entire floor uplink is attached there. Meanwhile, a newly installed Juniper switch on `Gi1/0/30` never appears in `show cdp neighbors`. Layer 2 neighbor discovery protocols (**CDP** and **LLDP**) let you map live physical cabling directly from the switches themselves without relying on outdated spreadsheets.
:::

## How Layer 2 discovery works: CDP vs LLDP

Both **CDP** and **LLDP** operate strictly at **Layer 2** using link-local multicast MAC addresses that bridges and routers **never forward**. That produces two critical exam properties:
1. They work **even before IP addresses are configured** on the link.
2. They reveal **only directly connected neighbors** (never devices two hops away behind a router or another managed switch).

| Property | CDP (Cisco Discovery Protocol) | LLDP (Link Layer Discovery Protocol) |
|---|---|---|
| Standard / Vendor | **Cisco proprietary** | **IEEE 802.1AB** (open, multi-vendor) |
| Default state on Cisco IOS XE | **Enabled** globally & per interface | **Disabled** globally (must run `lldp run`) |
| Advertise timer / Holdtime | **60 s** timer / **180 s** holdtime | **30 s** timer / **120 s** holdtime |
| Destination Multicast MAC | `01:00:0C:CC:CC:CC` | `01:80:C2:00:00:0E` |
| Information exchanged | Device ID, Platform, Capabilities, Local/Remote Port ID, Mgmt IP, IOS version, **Native VLAN**, **Duplex**, VTP domain | Chassis ID, System Name/Desc, Port ID, Capabilities, Mgmt IP, optional TLVs |
| IP phone support | Native Cisco Voice VLAN & PoE | **LLDP-MED** (Voice VLAN, PoE, E911 location) |

## Essential IOS XE configuration and verification commands

| Action | CDP command | LLDP command |
|---|---|---|
| Enable / disable globally | `cdp run` / `no cdp run` | `lldp run` / `no lldp run` |
| Per-interface control | `cdp enable` / `no cdp enable` | `lldp transmit`, `lldp receive` (or `no` forms) |
| Compact neighbor table | `show cdp neighbors` | `show lldp neighbors` |
| Full detail (IP, version, native VLAN) | `show cdp neighbors detail` | `show lldp neighbors detail` |
| Global / timer settings | `show cdp` (`cdp timer`, `cdp holdtime`) | `show lldp` (`lldp timer`, `lldp holdtime`) |
| Clear stale entries after re-cabling | `clear cdp table` | `clear lldp table` |

Remember the holdtime caveat: right after moving a patch cord, the old neighbor stays in the table for up to 180 s (CDP) or 120 s (LLDP) until it expires or you run `clear cdp table` / `clear lldp table`.

## Auditing live cabling and discovering the Juniper switch

```text
DS1# show cdp neighbors
Device ID        Local Intrfce     Holdtme    Capability  Platform  Port ID
CORE1            Gig 1/0/47        150        R S I       C9500     Twe 1/0/1
SW-F3            Gig 1/0/24        162        S I         C9200L    Gig 1/0/48
AP-F3-02         Gig 1/0/12        140        R T         C9120AXI  Gig 0
```

Look closely at the columns tested frequently on CCNA:
- **`Local Intrfce`**: the port on **this** switch (`DS1`'s `Gi1/0/24`).
- **`Port ID`**: the port on the **remote neighbor** (`SW-F3`'s `Gi1/0/48`).
- **`Capability`**: `R` = Router (or L3 switch), `S` = Switch, `P` = Phone, `T` = Trans Bridge (AP).

Running **`show cdp neighbors GigabitEthernet1/0/24 detail`** exposes the neighbor's management IP (`10.1.99.13`), Catalyst model, IOS XE version, **native VLAN (`999`)**, and **duplex (`full`)**, turning one command into both a topology audit and a native-VLAN/duplex mismatch check.

To see the non-Cisco Juniper switch on `Gi1/0/30`, enable **LLDP**:

```text
DS1(config)# lldp run
DS1(config)# interface GigabitEthernet1/0/30
DS1(config-if)# lldp transmit
DS1(config-if)# lldp receive

DS1# show lldp neighbors
Device ID           Local Intf     Hold-time  Capability      Port ID
jun-sw-12           Gi1/0/30       120        B,R             ge-0/0/10
```

## Security hardening: where to disable CDP and LLDP

Because discovery frames broadcast device hostnames, hardware models, software versions, management IPs, and native VLAN IDs in cleartext, attackers plugging into wall jacks or external ISP handoffs can harvest reconnaissance data effortlessly:
- **Keep enabled** on switch-to-switch/router links and ports connecting IP phones or APs that require Voice VLAN / PoE negotiation.
- **Disable per interface** on untrusted user ports, guest ports, and WAN/ISP-facing ports (`no cdp enable`, `no lldp transmit`, `no lldp receive`).
- **Avoid disabling globally** on an access switch that relies on CDP/LLDP-MED for IP phone Voice VLAN discovery.

Also note: if an unmanaged switch or hub sits between two managed switches, one port may show **multiple** neighbors at once; conversely, seeing zero neighbors does not automatically mean the link is down (the remote peer may simply have discovery disabled).

### Interpreting `detail` output for hidden L2 mismatches

Beyond verifying physical patch cords, `show cdp neighbors detail` and `show lldp neighbors detail` catch two classic Layer 2 configuration bugs in seconds:
- **Native VLAN mismatch**: CDP explicitly advertises each switch's trunk native VLAN ID. If `DS1`'s `Gi1/0/24` uses native VLAN `999` while `SW-F3`'s `Gi1/0/48` was left at default native VLAN `1`, IOS XE logs `%CDP-4-NATIVE_VLAN_MISMATCH` and `show cdp neighbors Gi1/0/24 detail` exposes `Native VLAN: 1` right on `DS1` before you even SSH to `SW-F3`.
- **Duplex mismatch on older copper uplinks**: if one port is hardcoded `100/full` and the partner is set to `auto` (which falls back to `100/half` when auto-negotiation fails), late collisions and slow throughput appear. CDP prints `%CDP-4-DUPLEX_MISMATCH` and displays the remote port's duplex in `detail` output.
- **Port-by-port voice verification**: when an IP phone fails to register, `show lldp neighbors Gi1/0/5 detail` shows `MED Information` (`Power: 6.3 W`, `Network Policy: Voice VLAN 130`), proving whether the phone and switch actually negotiated PoE and Voice VLAN TLVs.

### Change-window verification and exam-option differentiation

During a campus cabling audit or firewall cutover, run `show cdp neighbors` and `show lldp neighbors` across core and distribution switches, reconcile `Local Intrfce` (local port) against `Port ID` (remote port) in the rack spreadsheet, and run `clear cdp table` or `clear lldp table` after moving patch cables so stale 180-second or 120-second cache entries do not confuse documentation. Verify per-interface hardening by checking `show cdp interface` and `show lldp interface` on every WAN/ISP handoff and guest jack to confirm `no cdp enable`, `no lldp transmit`, and `no lldp receive` are applied. On CCNA exam questions, reject options claiming CDP discovers devices across a Layer 3 router hop, claiming LLDP is enabled by default on Cisco IOS XE, or confusing `Local Intrfce` with the neighbor's `Port ID`.

On `SW-A`, `show cdp neighbors` displays: `Device ID: SW-B | Local Intrfce: Gig 1/0/12 | Holdtme: 145 | Capability: S I | Platform: C9200L | Port ID: Gig 1/0/48`. Which switch owns port `Gig 1/0/48`?

:::predict Read this `show cdp neighbors` line carefully before answering:
**`SW-B`** owns `Gig 1/0/48`, and **`SW-A`** owns `Gig 1/0/12`. Reversing `Local Intrfce` and `Port ID` is the most common mistake when sketching topology diagrams from CDP/LLDP tables.
:::

:::warning Common CDP and LLDP pitfalls on CCNA 200-301 v2.0
- **Expecting Cisco IOS XE to run LLDP by default**: CDP is on by default; **LLDP is off** until you run `lldp run`.
- **Expecting CDP to discover Juniper, Aruba, or Linux switches**: CDP is Cisco proprietary; use IEEE 802.1AB **LLDP** for multi-vendor links.
- **Leaving CDP/LLDP enabled on ISP-facing WAN interfaces**: leaks router IOS versions and internal management IPs to untrusted external networks.
- **Thinking discovery sees across a router hop**: both protocols are Layer 2 link-local multicast and stop at the directly connected peer.
- **Confusing `Holdtme` counting down with a problem**: holdtime normally ticks down (e.g., 180 -> 121) and resets every 60 s when the next CDP frame arrives.
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.3 neighbor discovery checklist
- Compare CDP (Cisco proprietary, default ON, 60 s / 180 s, `01:00:0C:CC:CC:CC`) vs LLDP (IEEE 802.1AB, default OFF on IOS XE, 30 s / 120 s, `01:80:C2:00:00:0E`).
- Interpret `show cdp neighbors [detail]` and `show lldp neighbors [detail]` accurately (`Local Intrfce` vs remote `Port ID`, capabilities, management IP, native VLAN, duplex) to validate cabling diagrams.
- Apply security hardening by disabling discovery per-interface on untrusted/ISP ports (`no cdp enable`, `no lldp transmit` / `no lldp receive`) while preserving phone/infrastructure links.
:::
