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

## Scenario

A branch office moves to a new floor. The patch panel work is done by a contractor, and two uplinks come up at 100 Mbps instead of 1 Gbps. A third link between buildings stays down although the fiber test shows glass is fine. You must decide which faults are copper pin out and category issues, and which are optics or mode mismatches, and you must do it from the switch CLI before anyone climbs a ladder.

## What you need to know

### Copper cable types

Twisted-pair copper is the common edge medium. Twisting the pairs cancels most electromagnetic interference. The category of the cable sets the maximum speed.

| Category | Typical use | Notes |
|---|---|---|
| Cat 5e | 1000BASE-T up to 100 m | Minimum today for new gigabit work |
| Cat 6 | 1000BASE-T, 10GBASE-T to about 55 m | Better crosstalk performance |
| Cat 6A | 10GBASE-T up to 100 m | Thicker, shielded options exist |

The limit for a copper Ethernet segment is **100 m** in total: up to 90 m of permanent link plus patch cords at the ends. Beyond that, CRC errors rise and the link may negotiate down or drop.

### Pin out: straight-through and crossover

An RJ-45 connector has eight pins. 10BASE-T and 100BASE-TX use two pairs: one transmits, one receives. 1000BASE-T uses all four pairs in both directions.

- **Straight-through**: pin 1 to pin 1 and so on. Used between unlike devices: PC to switch, router to switch, switch to access point.
- **Crossover**: transmit pins on one end go to receive pins on the other (1 and 2 to 3 and 6). Used between like devices: switch to switch, PC to PC, router to router.
- **Auto-MDIX**: most current switch ports detect the cable type and swap the pairs internally, so either cable works. The feature is on by default on many platforms and can be set with `mdix auto`. It works only when speed and duplex are on auto on the Cisco IOS XE platforms that document this behavior, so check the interface when you hard-set values.

A pin out fault shows up in a specific way. A cable with a split pair (pins mixed between pairs) may still link at 10 or 100 Mbps and then show CRC errors, or negotiate only 100 Mbps. 1000BASE-T needs all four pairs correct. Two uplinks that come up at 100 Mbps often have a broken or mis-crimped second pair set.

### Fiber

Fiber carries light, so it is immune to electrical interference and reaches farther.

| Type | Core | Light source | Typical reach | Use |
|---|---|---|---|---|
| **Multimode (MMF)** | 50 or 62.5 micron | LED or VCSEL, 850 nm | Hundreds of meters, depends on speed and grade | Inside a building or campus |
| **Single-mode (SMF)** | 9 micron | Laser, 1310 or 1550 nm | Kilometers to tens of kilometers | Between buildings, metro and WAN |

Rules for fiber:

- Both ends must use the **same fiber type** and the **same wavelength**. A multimode optic on single-mode fiber (or the reverse) may link poorly or not at all.
- A link uses two strands: transmit on one end is receive on the other. A swapped pair (transmit to transmit) gives **down/down**. Swap the two connectors on one end.
- Dirty connectors are a leading cause of fiber errors. Clean before you replace anything.

### Transceivers and signal levels

Switches use pluggable transceivers (SFP, SFP+ and others). Many support **digital optical monitoring (DOM)**, which reports transmit power, receive power, temperature and voltage in dBm. A receive level that is too low means loss in the path (dirty connector, bend, long run). Too high means the receiver is overloaded (a short run with a long-range optic, fixed with an attenuator).

### Power over Ethernet and copper cable

PoE standards in IEEE 802.3 (af, at, bt) send power over the same copper pairs. Poor cable or very long runs lose power as well as data, which is one more reason the 100 m limit exists.

## How it works in practice

The two uplinks at 100 Mbps. Start with the status table:

```
SW2# show interfaces status
Port      Name        Status       Vlan   Duplex  Speed  Type
Gi1/0/47  to-IDF2     connected    trunk  a-full  a-100  10/100/1000BaseTX
Gi1/0/48  to-IDF3     connected    trunk  a-full  a-100  10/100/1000BaseTX
Te1/1/1   to-bldgB    notconnect   1      auto    auto   SFP-10GBase-LR
```

The two copper uplinks negotiated 100. Both are on the new patch panel, so the contractor's crimps are the suspect. A cable tester on the two links confirms pins 4,5,7,8 are open. Re-terminate those cables and the ports renegotiate at 1000 Mbps.

The fiber port shows `notconnect` with an LR optic. Check the optic and light levels:

```
SW2# show interfaces transceiver detail
                 Optical      Optical
Port    Temp(C)  Tx Power(dBm)  Rx Power(dBm)
Te1/1/1  36.2     -2.1          -40.0
```

A receive power of -40 dBm means no light arrives. Transmit is normal, so the local optic works. A technician finds the two fibers swapped at the building B patch panel. After swapping, the receive power reads about -4 dBm and the link goes up.

## Common pitfalls

- **Assuming a cable that links is a good cable.** A link at 100 Mbps on a gigabit-capable port is a symptom. Test all four pairs.
- **Mixing multimode and single-mode.** The optic type and the fiber must match, including the wavelength.
- **Stretching copper past 100 m.** Use fiber or add a switch in the middle.
- **Forgetting auto-MDIX limits.** If you hard-set speed or duplex on an older platform, a wrong cable type may not link.
- **Replacing optics before cleaning.** A lint-free wipe or a cleaning pen fixes most low receive levels.
- **Ignoring the transceiver type in `show inventory` or the status table.** An LR optic against an SR optic at the other end will not work.

## Exam focus

- Choose straight-through or crossover for a pair of devices, and know that auto-MDIX removes the need on current ports.
- Tell multimode from single-mode by use, light source and reach.
- Read `show interfaces status` and optical power output and decide whether the fault is copper, fiber, optic or configuration.
- Recognize the 100 m copper limit and the effect of exceeding it.
- Match a symptom (down/down on fiber, 100 Mbps on gigabit copper, CRC on a long run) to a likely physical cause.

## Summary

- Cat 5e and above carry gigabit. Copper segments stop at 100 m.
- Straight-through links unlike devices and crossover links like devices, unless auto-MDIX handles it.
- Gigabit copper uses all four pairs, so one bad pair drops the link to 100 Mbps.
- Multimode is for short reach and single-mode for long reach. Both ends must match.
- Transmit and receive strands must cross. Clean connectors first.
- DOM values in dBm show whether light arrives and how strong it is.
