---
id: netp-l-1.5
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.5]
lang: en
title: "Transmission media: copper, fiber and wireless"
summary: "Twisted pair categories, coaxial, single-mode and multimode fiber, speeds, distances and when to choose each medium."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group (IEEE)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3 Standard for Ethernet (IEEE)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, Ethernet Address Resolution Protocol (IETF)"
    checked: 2026-11-23
    expect: ["ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Warehouse Wi-Fi dropouts traced to EMI near motor drives
A company is wiring a new floor. The facilities contractor has quoted category 5e cable because it is cheap. The network technician knows the building will host Wi-Fi 6 access points, 10 Gbps uplinks to the server room and cameras that need power over the cable. A second ticket from the data center reports that a 10 Gbps link between two buildings works on a short jumper but fails over the long run. Both cases come down to choosing the right medium for the distance, speed and environment.
:::

## Compare twisted-pair copper, single-mode fiber, and multimode fiber

### Twisted pair copper

Twisted pair is the standard cable for desktops, phones and access points. Pairs of copper wires are twisted together so that interference from one wire cancels in its partner. Tighter twists give better performance. Ethernet over twisted pair uses 8P8C (commonly called RJ45) connectors and a maximum channel length of **100 metres** (328 ft), made up of up to 90 m of permanent horizontal cable plus patch cords.

| Category | Typical Ethernet use | Bandwidth rating | Notes |
|---|---|---|---|
| Cat 5 | 100 Mbps | 100 MHz | Obsolete |
| Cat 5e | 1 Gbps (1000BASE-T) | 100 MHz | Minimum for new gigabit work |
| Cat 6 | 1 Gbps, 10 Gbps up to about 55 m | 250 MHz | Common for new installs |
| Cat 6a | 10 Gbps (10GBASE-T) to 100 m | 500 MHz | Thicker, usually shielded |
| Cat 7 and 8 | 25/40 Gbps over short runs (Cat 8, up to 30 m) | 600 MHz to 2 GHz | Data center top-of-rack |

- **UTP** (unshielded) is cheapest and most flexible. **STP/FTP/S/FTP** (shielded) cables add foil or braid to resist electromagnetic interference (EMI) and crosstalk, and need proper grounding.
- **Solid core** cable is for permanent runs behind walls. **Stranded** cable is flexible and used for patch cords.
- **Plenum-rated** (CMP) jackets give off less toxic smoke and are required in air-handling spaces. **PVC** (CMR, riser) is used elsewhere.

### Coaxial cable

Coax has a center conductor, insulation, a braided shield and a jacket. It carries cable television and cable modem service to the home, usually with **F-type** connectors. RG-6 is the common residential type, and RG-59 is used for short, low-frequency runs. Coax resists interference well but is not used for new LAN wiring.

### Fiber optic cable

Fiber carries light pulses through a glass core, so it is immune to EMI, does not leak signal, and supports long distances and very high speeds.

| Type | Core size | Light source | Typical reach | Use |
|---|---|---|---|---|
| Multimode (MMF) OM3 / OM4 | 50 microns | VCSEL laser (850 nm) | 10 Gbps up to about 300 to 400 m | Inside a building or campus |
| Single-mode (SMF) OS2 | 9 microns | Laser (1310 or 1550 nm) | 10 km to 80 km and beyond | Between buildings, metro, WAN |

Multimode has a wider core, so light takes several paths and spreads (modal dispersion), which limits distance. Single-mode allows one path, so signals travel much farther at lower loss. The cable jacket colour often hints at type: orange or aqua for multimode, yellow for single-mode, though the exam expects you to read labels, not rely on colour alone.

### Wireless as a medium

Wi-Fi, cellular and point-to-point radio links share a medium that is open to interference. They suit mobility and hard-to-wire spots. They offer lower and variable throughput and need more security than wired links.

### Direct attach and other cabling

- **Direct attach copper (DAC)** is a short twinax cable with transceivers built into each end. It is used between a switch and a server in the same rack, at up to 7 m or so for passive types.
- **Active optical cables (AOC)** have optics attached to a fixed fiber cable for runs of tens of metres.
- **Serial and console** cables use RJ45 to DB9 or USB for out-of-band management.

### Bidirectional and duplex fiber

Standard fiber links use two strands, one to transmit and one to receive (duplex). **Bidirectional (BiDi)** transceivers send and receive on different wavelengths over a single strand, halving the fiber count.

## Select media for distance, bandwidth, and interference limits

For the new floor the technician chooses:

1. **Horizontal cabling:** Cat 6a to every desk, wall plate and access point location. It supports 10GBASE-T and multi-gigabit Wi-Fi 6 uplinks (2.5 and 5 Gbps) and delivers PoE reliably within 100 m.
2. **Riser to the server room:** OM4 multimode fiber for 40 m. A 10 Gbps SFP+ short-reach module is inexpensive.
3. **Between buildings:** OS2 single-mode, because the 600 m run exceeds multimode limits for 10 Gbps.

For the failing building link the technician reads the transceiver details from the switch:

```
Switch# show interfaces transceiver detail
Gi1/0/49   Temperature: 38.1 C
           Tx Power: -2.1 dBm   Rx Power: -14.8 dBm
           Type: 10GBASE-SR  (850 nm, multimode)
```

The transceiver is an SR module for multimode at 850 nm, but the cable between buildings is single-mode and 600 m long. The received light is very weak (-14.8 dBm), well below the module's sensitivity. Using matched 10GBASE-LR optics (1310 nm, single-mode) on the single-mode cable fixes it. A short jumper worked only because the loss over a few metres is tiny.

The rules of thumb for the exam:

| Requirement | Medium |
|---|---|
| Desktop, phone, AP, up to 100 m, PoE | Twisted pair, Cat 5e or higher (Cat 6a for 10G) |
| Noisy environment (motors, lights) | Shielded twisted pair or fiber |
| Between buildings, long distance | Single-mode fiber |
| In-rack, short, cheap 10/25/40G | DAC |
| Inside a building at 10G+ over 100 to 400 m | Multimode fiber |
| Cable TV or ISP coax handoff | Coax |

You can confirm what a link negotiated from a host:

```
PS C:\> Get-NetAdapter | Format-Table Name, LinkSpeed, FullDuplex
Name        LinkSpeed  FullDuplex
Ethernet    1 Gbps     True
```

A 1 Gbps link on a Cat 6a run that should deliver 10 Gbps suggests a damaged cable, a bad termination, or a switch port limited to 1 Gbps.

Check plenum fire-rating requirements (CMP) before pulling copper or fiber through air-handling ceiling spaces, and record tested cable certifications in the rack binder for warranty compliance.

:::predict Which fiber optic type supports multi-kilometer campus backbones using laser optics?
Single-mode fiber (SMF) uses a narrow core and laser light to carry signals far longer distances with less dispersion than multimode fiber.
:::

:::warning Avoid running standard copper cabling next to high-voltage ballasts
- **Exceeding 100 m on twisted pair.** Attenuation and delay make links drop or negotiate down.
- **Mixing fiber types.** Single-mode and multimode do not interoperate, and neither do mismatched wavelengths.
- **Mismatched transceivers.** SR needs multimode, LR needs single-mode, and both ends of a link must be the same type.
- **Running cable beside power lines.** Interference causes CRC errors. Cross power cables at right angles or use shielding.
- **Using non-plenum cable in plenum space.** It breaks fire code.
- **Bending fiber too tightly.** Exceeding the minimum bend radius causes loss. Handle with care.
:::

:::exam-lens Match cabling grades, distance limits, and wireless bands to sites
- Match a requirement (distance, speed, EMI, building type) to a copper or fiber medium.
- Know the 100 m limit and the category speeds.
- Distinguish single-mode from multimode by core, source and distance.
- Know when plenum, shielded or direct attach is appropriate.
- Recognize a matching pair of transceiver and fiber.

Key takeaways:

- Twisted pair covers the last 100 m, with Cat 6a for 10 Gbps and PoE.
- Coax carries cable-provider service and is rare in new LAN design.
- Multimode fiber suits short building runs, single-mode suits long ones.
- Shielding, fiber and plenum jackets answer interference and fire-code needs.
- Both ends of a fiber link need matching optics and fiber type.
:::
