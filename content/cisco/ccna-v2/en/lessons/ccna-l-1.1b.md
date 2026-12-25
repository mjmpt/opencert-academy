---
id: ccna-l-1.1b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.1]
lang: en
title: "Copper and fiber cabling: cable types, pin out, distance limits, optics and signal levels"
summary: "Which cable to use between two devices, how straight-through and crossover pin outs work, the distance limits for copper and fiber, and how to read optical power on a transceiver."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3, Standard for Ethernet"
    checked: 2026-11-23
    expect: ["Ethernet"]
  - url: https://standards.ieee.org/ieee/802.3bt/6749/
    title: "IEEE 802.3bt, Power over Ethernet"
    checked: 2026-11-23
    expect: ["Power"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Branch Cutover Ticket: Two Uplinks Stuck at 100 Mbps and a Dark Fiber Link
After a contractor terminates patch panels on a new branch floor, two gigabit copper uplinks negotiate at only `a-100` instead of `a-1000`, and a brand-new 10G fiber link to Building B stays `notconnect` even though continuity testing passed. Before dispatching technicians with ladders, you must separate copper pair/pin-out faults from fiber polarity, mode, and transceiver power issues directly from the Cisco IOS XE CLI.
:::

## Twisted-pair copper categories, 100 m limit, and PoE

Twisting copper wire pairs cancels electromagnetic interference (EMI) and near-end crosstalk. Cable category governs maximum supported speed and distance:

| Cable category | Standard Ethernet speed & max distance | Notes |
|---|---|---|
| **Cat 5e** | 1000BASE-T up to **100 m** | Baseline minimum for Gigabit Ethernet |
| **Cat 6** | 1000BASE-T to 100 m; 10GBASE-T to ~37 to 55 m | Tighter twist & spline reduce crosstalk |
| **Cat 6A** | **10GBASE-T up to 100 m** | Augmented 500 MHz bandwidth; thicker jacket |

Every twisted-pair copper Ethernet channel has a strict **100 m total limit** (up to 90 m permanent structured horizontal cabling plus up to 10 m combined patch cords). Stretching past 100 m causes rising CRC errors, speed down-shifts, and voltage drop for **Power over Ethernet (IEEE 802.3af/at/bt)** devices like APs and IP phones. Note also the PoE power tiers tested on operational tickets: **802.3af (PoE)** delivers up to `15.4 W` at the switch port, **802.3at (PoE+)** delivers up to `30 W`, and **802.3bt (UPOE / PoE++)** delivers `60 W` to `90 W` for multi-radio Wi-Fi 6/6E/7 APs and pan-tilt cameras. Under-sized Cat 5 cables or runs exceeding 100 m dissipate extra heat and cause high-draw APs to reset under load.

## RJ-45 pin-out: straight-through, crossover, and Auto-MDIX

- **10BASE-T and 100BASE-TX** use only **2 pairs** (pins `1, 2` and `3, 6`).
- **1000BASE-T** uses **all 4 pairs** (`1,2`, `3,6`, `4,5`, `7,8`) simultaneously in both directions.
  - **Classic diagnostic clue**: when a gigabit-capable port negotiates **`a-100`** on a fresh patch cable, one of the remaining two pairs (`4,5` or `7,8`) is usually open, broken, or mis-crimped.
- **Straight-through** (`1->1, 2->2, 3->3, 6->6`): connects **unlike** device groups (PC/router/AP to switch/hub).
- **Crossover** (`1->3, 2->6, 3->1, 6->2`): connects **like** device groups (switch to switch, router to router, PC to PC, or router directly to PC since both transmit on pins 1 and 2).
- **Auto-MDIX (`mdix auto`)**: modern Cisco switches detect cable wiring and internally cross transmit/receive pairs automatically, so either cable works. Remember the exam caveat: on IOS XE switches, Auto-MDIX requires **auto-negotiation** (`speed auto` and `duplex auto`) to be enabled; forcing speed/duplex disables Auto-MDIX on many platforms.

## Multimode vs single-mode fiber and optical polarity

Fiber carries light pulses, eliminating EMI and extending reach far beyond 100 m:

| Property | Multimode Fiber (MMF) | Single-Mode Fiber (SMF) |
|---|---|---|
| Core diameter | **50 or 62.5 micron** (wider core, multiple light paths) | **9 micron** (narrow core, single straight path) |
| Light source & wavelength | LED or VCSEL, typically **850 nm** (SR optics) | Laser, typically **1310 nm or 1550 nm** (LR/ER optics) |
| Typical distance | Up to ~300 to 550 m (depends on OM3/OM4 grade & speed) | **Kilometers to tens of kilometers** (10 km+ for 10GBASE-LR) |
| Typical deployment | Intra-building racks, IDF-to-MDF campus risers | Inter-building campus backbones, metro, WAN |

Three operational rules prevent 90% of fiber outages:
1. **Match mode and transceiver type on both ends**: never pair a `10GBASE-SR` (850 nm MMF) optic with a `10GBASE-LR` (1310 nm SMF) optic or run MMF optics over SMF glass.
2. **Transmit must meet Receive (Tx -> Rx)**: duplex fiber uses two strands. If Tx feeds Tx and Rx feeds Rx, both ends show **`down/down` (`notconnect`)** with healthy Tx power and `-40 dBm` Rx power. Swap the two fiber connectors at **one** end.
3. **Clean connectors before replacing optics**: microscopic dust on an LC ferrule is the top cause of degraded optical receive power and CRC errors.

## Reading Digital Optical Monitoring (DOM) from the switch CLI

```text
SW2# show interfaces status
Port      Name        Status       Vlan   Duplex  Speed  Type
Gi1/0/47  to-IDF2     connected    trunk  a-full  a-100  10/100/1000BaseTX
Gi1/0/48  to-IDF3     connected    trunk  a-full  a-100  10/100/1000BaseTX
Te1/1/1   to-bldgB    notconnect   1      auto    auto   SFP-10GBase-LR

SW2# show interfaces transceiver detail
                 Optical         Optical
Port    Temp(C)  Tx Power(dBm)   Rx Power(dBm)
Te1/1/1  36.2     -2.1            -40.0
```

Interpreting those two outputs solves both branch tickets immediately:
- `Gi1/0/47` and `Gi1/0/48` linked at **`a-100`** on `10/100/1000BaseTX` ports -> inspect pins `4,5,7,8` on the contractor's terminations; re-terminating restores `a-1000`.
- `Te1/1/1` shows healthy **`Tx Power -2.1 dBm`** (local SFP+ laser is firing) but **`Rx Power -40.0 dBm`** (floor value meaning **zero incoming light**). Swapping the reversed Tx/Rx strands at Building B raises Rx power to ~`-4.0 dBm` and brings `Te1/1/1` `up/up`.
- Conversely, if **Rx Power is too high** (above the receiver overload threshold, for instance connecting two long-range ER/ZR lasers over a 2 m lab patch cord), insert an **optical attenuator** so you do not saturate or damage the receiver photodiode.

### Change-window verification and exam-option differentiation

Before dispatching a field technician for a physical link outage, follow a consistent CLI verification sequence:
1. Check `show interfaces status` and `show interfaces <id> capabilities` to verify the installed optic matches the port speed (`1000BASE-SX` vs `10GBASE-SR` vs `10GBASE-LR`).
2. Check `show interfaces transceiver detail` (DOM) to separate dead local Tx (`Tx Power -40 dBm`), reversed/broken remote light (`Tx normal, Rx -40 dBm`), dirty connectors (degraded Rx such as `-19 dBm` with climbing CRC errors), and receiver saturation.
3. For copper links stuck at `a-100` or failing to link without Auto-MDIX, remember why **router-to-PC** and **switch-to-switch** links require a **crossover** pin-out when `mdix auto` is inactive or disabled by hard-coded `speed`/`duplex`: both devices transmit on pins `1,2` and receive on pins `3,6`. Restoring `speed auto` and `duplex auto` re-enables Auto-MDIX on Catalyst ports automatically.

A newly installed link between Switch A (`SFP-10G-SR`) and Switch B (`SFP-10G-LR`) over yellow single-mode fiber stays `down/down`.

:::predict Diagnose before checking: what should you inspect first?
Both **transceiver wavelength/mode mismatch** (`SR` 850 nm multimode vs `LR` 1310 nm single-mode) and fiber type mismatch prevent link establishment. Replace the `SFP-10G-SR` optic on Switch A with a matching `SFP-10G-LR` optic (and verify Tx/Rx polarity with `show interfaces transceiver detail`).
:::

:::warning Common cabling and optics troubleshooting traps
- **Ignoring a gigabit uplink running at `a-100`**: a link that stays "up" at 100 Mbps is still a wiring fault (usually broken or split pairs on pins 4,5,7,8).
- **Exceeding the 100 m copper limit**: causes rising CRC errors, dropped speeds, and unstable PoE power delivery.
- **Connecting a router directly to a PC with a straight-through cable when Auto-MDIX is off**: routers and PCs both transmit on pins 1 & 2, so they are **like** devices requiring a **crossover** cable.
- **Forgetting Auto-MDIX stops working when speed/duplex are hard-set**: verify `mdix auto` behavior before forcing interface speed.
- **Replacing an SFP module before checking `show interfaces transceiver detail` and cleaning the fiber**: `-40 dBm` Rx usually means swapped strands, unplugged patch, or broken glass, not a dead local optic.
:::

:::exam-lens CCNA 200-301 v2.0 objective 1.1 cabling & optics checklist
- Distinguish Cat 5e, Cat 6, and Cat 6A speeds, the 100 m copper limit, 2-pair (100M) vs 4-pair (1000M) wiring, and PoE (802.3af/at/bt) sensitivity.
- Select straight-through vs crossover cables between device pairs and explain Auto-MDIX (`mdix auto`) dependency on auto-negotiation.
- Compare MMF (50/62.5 um, 850 nm LED/VCSEL, short reach) vs SMF (9 um, 1310/1550 nm laser, long reach) and diagnose Tx/Rx polarity, dirty connectors, and high/low dBm power via `show interfaces transceiver detail`.
:::
