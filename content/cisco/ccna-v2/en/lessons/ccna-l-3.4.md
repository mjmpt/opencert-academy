---
id: ccna-l-3.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-3.4]
lang: en
title: "First hop redundancy: reading HSRP and VRRP status"
summary: "How a virtual gateway keeps hosts connected when a router fails, how HSRP and VRRP elect a forwarding router, and how to interpret active, standby, master and backup states in show output."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-24
  - url: https://www.rfc-editor.org/rfc/rfc2281
    title: "RFC 2281, Cisco Hot Standby Router Protocol (IETF, informational)"
    checked: 2026-11-24
    expect: ["Hot Standby Router Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc9568
    title: "RFC 9568, Virtual Router Redundancy Protocol Version 3 (IETF)"
    checked: 2026-11-24
    expect: ["Virtual Router Redundancy Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Hospital Failover Audit: Clean HSRP Cutover in Building A vs Dual-Master Split-Brain in Building B
During an overnight IOS XE upgrade on `DS1` in Hospital Building A, clinical workstations using default gateway `10.10.10.1` stayed online uninterrupted as `DS2` assumed forwarding automatically. Meanwhile, Building B runs multi-vendor VRRP and alerts show **both** routers claiming Master for `10.20.0.1` simultaneously. Comparing HSRP and VRRP mechanics and reading `show standby` / `show vrrp` pinpoints the exact fault instantly.
:::

## How First Hop Redundancy Protocols (FHRPs) protect the default gateway

Every endpoint holds a single default gateway IP (`10.10.10.1`). Without an FHRP, if that gateway router reboots or fails, every host on the VLAN loses all off-subnet connectivity even when a second multilayer switch sits right beside it. An **FHRP** pairs two or more Layer 3 gateways behind one shared **Virtual IP (VIP)** and **Virtual MAC (vMAC)**:
- Hosts ARP once for the VIP and learn the shared vMAC.
- One router actively forwards traffic addressed to that vMAC; if it fails, the backup assumes the exact same VIP and vMAC smoothly so hosts never need to change gateways or flush ARP caches.

## HSRP vs VRRP side-by-side (high-frequency CCNA comparison)

| Attribute | HSRP (Cisco, RFC 2281) | VRRP (IETF open standard, RFC 9568) |
|---|---|---|
| **Forwarding / Waiting Roles** | **Active** / **Standby** (others **Listen**) | **Master** / **Backup** |
| **Default Priority** | **`100`** (highest wins; tie = highest interface IP) | **`100`** (highest wins; VIP owner auto-uses **`255`**) |
| **Preemption Default** | **OFF** (must add `standby <grp> preempt`) | **ON by default** |
| **Default Timers** | Hello **3 s** / Hold **10 s** | Advertisement **1 s** / Master down ~3 s |
| **Virtual IP == Real Interface IP?** | **No** (VIP must be separate from physical IPs) | **Yes** (allowed; that router becomes IP Owner with pri 255) |
| **Virtual MAC Format** | v1: `0000.0c07.acXX` / v2: `0000.0c9f.fXXX` | IPv4: `0000.5e00.01XX` (`XX` = group in hex) |
| **Versions & IPv6** | HSRPv1 (groups 0..255, IPv4) / **HSRPv2** (groups 0..4095, IPv4+IPv6) | VRRPv2 (IPv4) / **VRRPv3** (IPv4+IPv6) |

### Load sharing and uplink tracking

One FHRP group forwards through only one router at a time. To utilize both `DS1` and `DS2` simultaneously, configure **per-VLAN active placement**: make `DS1` Active (priority `110`) for VLAN 10 and `DS2` Active (priority `110`) for VLAN 20, each backing up the other. Whenever you configure **interface/object tracking** (decrementing priority if a router's WAN uplink drops), remember to enable **`preempt`** on the standby peer so it actually takes over once the active router's priority falls below its own.

## Reading real `show standby` and `show vrrp` output

### Healthy Building A HSRP configuration and verification

```text
! DS1 (Active, pri 110, preempt ON; DS2 has 10.10.10.3, default pri 100)
interface Vlan10
 ip address 10.10.10.2 255.255.255.0
 standby version 2
 standby 1 ip 10.10.10.1
 standby 1 priority 110
 standby 1 preempt

DS1# show standby brief
                     P indicates configured to preempt.
Interface   Grp  Pri P State   Active          Standby         Virtual IP
Vl10        1    110 P Active  local           10.10.10.3      10.10.10.1

DS1# show standby Vlan10
Vlan10 - Group 1 (version 2)
  State is Active
  Virtual IP address is 10.10.10.1
  Active virtual MAC address is 0000.0c9f.f001
  Hello time 3 sec, hold time 10 sec
  Preemption enabled
  Active router is local
  Standby router is 10.10.10.3, priority 100
```

Notice the **`P`** column in `show standby brief` confirms preemption is enabled, `Active = local` confirms `DS1` owns forwarding, and `0000.0c9f.f001` confirms **HSRPv2** Group `1`. When `DS1` rebooted at 22:01, `DS2` missed 10 s of hellos and assumed Active; when `DS1` booted back at 22:09 with priority `110` and `preempt`, `DS1` cleanly reclaimed Active.

### Diagnosing Building B's dual-Master VRRP split-brain

```text
R1# show vrrp brief
Interface  Grp  Pri  Time  Own Pre State   Master addr  Group addr
Gi0/0/1    10   120  3531       Y  Master  10.20.0.2    10.20.0.1

R2# show vrrp brief
Interface  Grp  Pri  Time  Own Pre State   Master addr  Group addr
Gi0/0/1    11   100  3609       Y  Master  10.20.0.3    10.20.0.1
```

Look at the **`Grp`** column: `R1` is in **Group `10`** while `R2` is in **Group `11`**, both claiming Virtual IP `10.20.0.1`. Because they listen on different group IDs, neither router recognizes the other's advertisements, creating a split-brain dual-Master condition. Moving `R2` into Group `10` fixes the issue immediately (other dual-Active/dual-Master causes include mismatched HSRP versions v1 vs v2, missing trunk VLANs between `DS1`/`DS2`, or an ACL blocking FHRP multicast).

### HSRP tracking, gratuitous ARP, and STP root alignment

Three operational practices prevent FHRP failovers from creating blackholes or suboptimal campus traffic paths:
- **Align HSRP Active with STP Root Bridge per VLAN**: if `DS1` is HSRP Active for VLAN 10 while `DS2` is STP Root Bridge for VLAN 10, every host frame on access switch `SW-F2` travels up to `DS2` first and then crosses the `DS1`-to-`DS2` inter-switch link just to reach its gateway on `DS1`. Always configure the **same distribution switch** as both STP Root (`priority 4096`) and HSRP Active (`priority 110`, `preempt`) for each VLAN.
- **Uplink tracking math (`standby 1 track 10 decrement 20`)**: if `DS1` (`priority 110`) loses its WAN uplink (`track 10` goes Down), decrementing by **`20`** drops `DS1` to **`90`**, cleanly below `DS2` (`priority 100`). Because **`standby 1 preempt`** is configured on `DS2`, `DS2` immediately takes Active and emits a **Gratuitous ARP (GARP)** for the virtual MAC `0000.0c9f.f001` so access switches update their CAM tables instantly toward `DS2`. Notice the default HSRP decrement without a value is only `10`: subtracting `10` from `110` leaves `100`, which ties `DS2` (`100`) and fails to trigger failover if `DS1` has the higher interface IP.
- **HSRP multicast addresses and timers**: HSRPv1 sends hellos to `224.0.0.2` (UDP 1985), HSRPv2 uses `224.0.0.102` (UDP 1985, and `FF02::66` for IPv6), and VRRP uses IP protocol **112** to `224.0.0.18` (`FF02::12` for VRRPv3). Blocking those control-plane destinations with a VLAN ACL triggers immediate dual-Active/dual-Master split-brain.

### Change-window verification and exam-option differentiation

After correcting Building B's VRRP group mismatch and validating Building A's HSRP cutover, verify four outputs: `show standby brief` shows exactly one **`Active`** (`local`) and one **`Standby`** (`10.10.10.3`) with the **`P`** preempt flag set on both, `show standby Vlan10` confirms `Active virtual MAC address` (`0000.0c9f.f001`) and matching `Hello 3 sec / Hold 10 sec` timers, `show vrrp brief` in Building B shows one `Master` and one `Backup` in matching `Grp 10`, and `show mac address-table address 0000.0c9f.f001` on `SW-F2` points cleanly toward the Active gateway port. On CCNA exam questions, immediately reject options claiming HSRP enables preemption by default, claiming HSRP uses Master/Backup terminology, or allowing an HSRP Virtual IP to equal a router's physical interface IP (only VRRP IP Owner allows VIP == physical IP with priority `255`).

`DS1` runs HSRPv2 Group 1 (`priority 110`, **no `standby 1 preempt`**). `DS2` runs HSRPv2 Group 1 (`priority 100`, no preempt). `DS1` is currently Active, reboots for 4 minutes, and comes back online cleanly. Which switch is Active now?

:::predict Predict the Active router after recovery before checking:
**`DS2` remains Active** and `DS1` stays **`Standby`**. Because HSRP has **preemption disabled by default**, a recovering higher-priority router will **never** reclaim the Active role unless `standby 1 preempt` is explicitly configured.
:::

:::warning Common FHRP (HSRP & VRRP) pitfalls on CCNA 200-301 v2.0
- **Mixing up HSRP and VRRP preemption defaults**: HSRP preempt is **OFF** by default; VRRP preempt is **ON** by default.
- **Mixing up role names**: HSRP = **Active / Standby**; VRRP = **Master / Backup**.
- **Deploying uplink tracking without enabling `preempt` on the standby HSRP router**: `DS1`'s priority drops from `110` to `90`, yet `DS2` (`100`) never takes over without `preempt`.
- **Mismatched HSRP versions (`version 1` vs `version 2`) or mismatched group numbers**: causes **both** routers to become Active/Master simultaneously for the same VIP.
- **Confusing HSRPv1 and HSRPv2 virtual MAC addresses**: v1 = `0000.0c07.acXX`; v2 = `0000.0c9f.fXXX`; VRRP = `0000.5e00.01XX`.
:::

:::exam-lens CCNA 200-301 v2.0 objective 3.4 FHRP checklist
- Explain how FHRPs present a shared Virtual IP and Virtual MAC so default gateway failover requires zero host reconfiguration.
- Compare HSRP (Cisco, Active/Standby, preempt OFF, 3 s / 10 s, `0000.0c07.acXX` / `0000.0c9f.fXXX`) vs VRRP (IETF, Master/Backup, preempt ON, 1 s, `0000.5e00.01XX`).
- Read `show standby [brief]` and `show vrrp [brief]` to predict Active/Master transitions, preemption behavior, per-VLAN load sharing, and dual-Active/dual-Master faults.
:::
