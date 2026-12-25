---
id: ccna-l-2.5c
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.5]
lang: en
title: "Spanning tree protection: PortFast, BPDU guard, root guard and loop guard"
summary: "What each protection feature stops, where to enable it, and how to recognize and recover from the inconsistent and err-disabled states."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-12/configuration_guide/lyr2/b_1712_lyr2_9300_cg/configuring_optional_spanning_tree_features.html
    title: "Layer 2 Configuration Guide, Cisco IOS XE Dublin 17.12.x (Catalyst 9300 Switches), Configuring Optional Spanning-Tree Features"
    checked: 2026-12-25
    expect: ["BPDU guard", "Root Guard", "Loop Guard"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Quarterly Outage Review: Three Different STP Incidents, Three Exact Guard Features
Within one quarter, three separate Layer 2 incidents struck the campus: (1) an unauthorized desktop switch looped a wall jack, (2) a lab switch with `priority 0` hijacked Root Bridge across a distribution downlink, and (3) a one-way broken fiber stopped receiving BPDUs, causing a blocked alternate port to transition to Forwarding and melt a VLAN. Cisco's STP toolkit assigns one exact guard feature to each failure mode, and placing the wrong guard on the wrong port breaks legitimate uplinks.
:::

## Comparing the four core STP protection features

| Feature | Threat prevented | Where to place it | Trigger state | Recovery behavior |
|---|---|---|---|---|
| **PortFast** | 30 s DHCP boot delay & TCN MAC flushes when PCs reboot | **Host/access ports** (`portfast`) and **hypervisor/AP trunks** (`portfast trunk`) | Immediate `FWD` (`P2p Edge`) | Automatic; loses Edge status if BPDU arrives (unless BPDU Guard active) |
| **BPDU Guard** | Rogue switch plugged into a host PortFast port | **Every PortFast access port** | **`err-disabled`** (port shuts completely) | Manual `shutdown`/`no shutdown` OR `errdisable recovery cause bpduguard` |
| **Root Guard** | Downstream/partner switch claiming Root Bridge with superior BPDUs | **Designated ports** on distribution/core downlinks toward access or partner switches | **`root-inconsistent`** (blocked per VLAN) | **Automatic** as soon as superior BPDUs stop |
| **Loop Guard** | Blocked Alternate/Root port transitioning to FWD when BPDUs stop arriving (unidirectional fiber) | **Non-designated ports** (Root & Alternate uplinks) | **`loop-inconsistent`** (stays blocked) | **Automatic** as soon as BPDUs resume |

### Three critical placement rules for CCNA

1. **Never combine Root Guard and Loop Guard on the same port**: Root Guard protects **Designated** ports (never let this port become Root); Loop Guard protects **non-designated** Root/Alternate ports (never let this port become Designated if BPDUs vanish).
2. **Never enable Root Guard on uplinks pointing toward your real Root Bridge**: the instant your real root sends normal superior BPDUs, Root Guard puts your legitimate uplink into `root-inconsistent` and isolates the switch.
3. **Avoid interface-level BPDU Filter (`spanning-tree bpdufilter enable`)**: it suppresses sending AND ignores incoming BPDUs, **defeating BPDU Guard** and allowing undetected Layer 2 loops. (Note: global `spanning-tree portfast bpdufilter default` behaves more safely by dropping out of PortFast if a BPDU arrives, yet BPDU Guard remains the preferred defense.)

For fiber links prone to one-way breaks, pair Loop Guard with Cisco **UDLD (`udld aggressive`)**, which actively probes bidirectional fiber health and err-disables unidirectional links.

## Hardening campus switches: IOS XE configuration templates

```text
! Access Switch SW-F3: PortFast + BPDU Guard on edge ports, Loop Guard on uplinks
SW-F3(config)# spanning-tree mode rapid-pvst
SW-F3(config)# spanning-tree portfast default
SW-F3(config)# spanning-tree portfast bpduguard default
SW-F3(config)# errdisable recovery cause bpduguard
SW-F3(config)# errdisable recovery interval 300
SW-F3(config)# interface range GigabitEthernet1/0/49 - 50
SW-F3(config-if-range)# spanning-tree guard loop

! Distribution Switch DS1: Root Guard on downlinks toward access/lab switches
DS1(config)# interface TenGigabitEthernet1/1/1
DS1(config-if)# spanning-tree guard root
```

## Recognizing guard states in CLI output and syslog

Check inconsistent ports across every VLAN with **`show spanning-tree inconsistentports`** and err-disabled ports with **`show interfaces status err-disabled`**:

```text
DS1# show spanning-tree inconsistentports
Name                 Interface                 Inconsistency
-------------------- ------------------------- ------------------
VLAN0010             TenGigabitEthernet1/1/1   Root Inconsistent
Number of inconsistent ports (segments) in the system : 1
```

Memorize these three exact syslog mnemonics:
- **BPDU Guard**: `%SPANTREE-2-BLOCK_BPDUGUARD` followed by `%PM-4-ERR_DISABLE: bpduguard error detected` -> unplug rogue switch, then `shutdown` / `no shutdown` (or wait for `errdisable recovery` timer).
- **Root Guard**: `%SPANTREE-2-ROOTGUARD_BLOCK` -> fix the offending downstream switch's priority; recovers automatically (`%SPANTREE-2-ROOTGUARD_UNBLOCK`).
- **Loop Guard**: `%SPANTREE-2-LOOPGUARD_BLOCK` -> repair/replace the unidirectional fiber or optic; recovers automatically once BPDUs return.

Verify enabled global defaults quickly with **`show spanning-tree summary`** (`Portfast Default is enabled`, `PortFast BPDU Guard Default is enabled`, `Loopguard Default is disabled`).

### Global defaults vs per-interface overrides and UDLD pairing

Knowing how Catalyst global defaults interact with trunk and uplink ports prevents accidental self-inflicted outages during switch builds:
- **Scope of `spanning-tree portfast default`**: enabling PortFast globally affects **only non-trunking access ports** (`switchport mode access`). Trunks toward switches, hypervisors, or FlexConnect APs remain unaffected unless you explicitly add `spanning-tree portfast trunk` on the interface (for a server/AP trunk) or `spanning-tree portfast disable` on a specific access jack feeding a known legacy managed bridge.
- **Scope of `spanning-tree portfast bpduguard default`**: automatically arms BPDU Guard on every operationally PortFast-enabled port (`P2p Edge`). If you convert a former desk port into a switch-to-switch trunk (`switchport mode trunk`), it stops operating as an access PortFast port; however, always verify `show spanning-tree interface <id> detail` so no stray `spanning-tree bpduguard enable` interface command lingers and shuts down the new trunk on the first BPDU.
- **Pairing `spanning-tree guard loop` with `udld aggressive` on fiber uplinks**: Loop Guard reacts only after `Max Age` / 3 missed BPDUs (6 seconds in Rapid PVST+), and if a unidirectional fiber optic breaks on a physical port that loses carrier completely or drops frames asymmetrically in hardware, `udld aggressive` detects the missing neighbor echo within seconds and places the broken port cleanly into `err-disabled` before STP even risks unblocking an alternate path incorrectly.
- **Automated `errdisable recovery` trade-offs**: configuring `errdisable recovery cause bpduguard` with `errdisable recovery interval 300` automatically re-tests the jack after 5 minutes. If the user already unplugged the rogue desk switch, connectivity self-heals without a helpdesk ticket; if the loop remains plugged in, BPDU Guard trips again within milliseconds. In high-security labs or financial closets, teams intentionally omit `errdisable recovery` so an engineer must physically inspect the wall jack before running `shutdown` / `no shutdown`.

### Change-window verification and exam-option differentiation

After deploying the campus STP hardening baseline on `SW-F3` and `DS1`, verify four outputs cleanly: `show spanning-tree summary` confirms global PortFast and BPDU Guard defaults are active, `show spanning-tree inconsistentports` prints zero `Root Inconsistent` or `Loop Inconsistent` ports under steady state, `show interfaces status err-disabled` confirms no valid uplinks tripped, and `show spanning-tree interface Gi1/0/49 detail` confirms `Loop guard is enabled` on both uplinks while `Root guard` appears only on `DS1` downlinks. On CCNA exam questions, immediately reject options placing `spanning-tree guard root` on an access switch uplink pointing toward the Root Bridge, pairing Root Guard and Loop Guard on the exact same port, enabling `spanning-tree bpdufilter enable` on user jacks, or expecting BPDU Guard (`err-disabled`) to auto-recover without `errdisable recovery` or `shutdown`/`no shutdown`.

:::predict Diagnose before checking: why does `SW-F2` lose connectivity right after an engineer configures `spanning-tree guard root` on `SW-F2`'s uplink `Gi1/0/49`?
`Gi1/0/49` is `SW-F2`'s **Root Port** facing the legitimate Root Bridge `DS1`. Applying **Root Guard** on a port that receives superior BPDUs from the real root immediately forces `Gi1/0/49` into **`Root Inconsistent`** blocking state. Root Guard belongs on **`DS1`'s downlink** facing `SW-F2`, whereas **`SW-F2`'s uplinks** take **Loop Guard**.
:::

:::warning Common STP protection pitfalls on CCNA 200-301 v2.0
- **Putting `spanning-tree guard root` on access uplinks instead of distribution downlinks**: blocks the real Root Bridge and isolates the switch.
- **Enabling both Root Guard and Loop Guard on the exact same interface**: mutually contradictory roles (Designated vs non-designated).
- **Using interface `spanning-tree bpdufilter enable` to silence BPDUs**: completely disables STP loop detection and overrides BPDU Guard.
- **Confusing recovery behavior**: **BPDU Guard** enters **`err-disabled`** (requires manual bounce or `errdisable recovery`), whereas **Root Guard** (`root-inconsistent`) and **Loop Guard** (`loop-inconsistent`) **auto-recover** once the fault clears.
- **Enabling PortFast without BPDU Guard on user wall jacks**: lets a looped desktop switch forward immediately with zero protection.
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.5 STP protection checklist
- Match PortFast, BPDU Guard, Root Guard, Loop Guard, and UDLD to the exact threat each prevents and the exact port role where each belongs.
- Configure global defaults (`spanning-tree portfast default`, `spanning-tree portfast bpduguard default`, `spanning-tree loopguard default`, `errdisable recovery cause bpduguard`) and per-interface guards.
- Distinguish `err-disabled` vs `root-inconsistent` vs `loop-inconsistent` in `show spanning-tree inconsistentports`, `show interfaces status err-disabled`, and syslog.
:::
