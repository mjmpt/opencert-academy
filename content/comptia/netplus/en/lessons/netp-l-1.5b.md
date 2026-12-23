---
id: netp-l-1.5b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.5]
lang: en
title: "Connectors, transceivers and termination standards"
summary: "Copper and fiber connectors, SFP-family transceivers, wiring standards T568A and T568B, and Ethernet standards by name."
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
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["internet protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief New 10G uplink fails to link because of mismatched SFP optics
A technician is asked to terminate 24 cables in a wiring closet and to order optics for a new switch. The patch panel is labelled T568B, the existing wall jacks are wired T568A, and the purchase list says "SFP, SFP+, QSFP, LC, SC, MPO". The technician must know which standard to follow, how a straight-through cable differs from a crossover, and which connector and transceiver belong to which link. A wrong choice does not cause a fire, but it can cost a day of troubleshooting.
:::

## Identify copper connectors, fiber ferrules, and SFP transceivers

### Copper connectors

| Connector | Used for | Notes |
|---|---|---|
| 8P8C ("RJ45") | Ethernet | Eight conductors, four pairs |
| RJ11 | Analog phone, DSL | Six-position, usually two pins used for the line |
| F-type | Coaxial cable TV and cable modem | Screw-on |
| BNC | Older coax Ethernet, video, test gear | Bayonet twist lock |
| DB-9 (RS-232) | Serial console | Often used through USB adapter |
| USB-C, Micro-USB | Console on newer devices | |

### Fiber connectors

| Connector | Description | Typical use |
|---|---|---|
| LC (Lucent) | Small form factor, push-pull latch, duplex clip | Modern switches and SFPs |
| SC (Subscriber) | Square, push-pull | Patch panels, older gear, PON |
| ST (Straight Tip) | Round with bayonet twist | Older multimode |
| MPO/MTP | 12 or 24 fibers in one rectangular ferrule | 40G and 100G parallel optics, high density trunks |
| FC | Threaded round | Test equipment, telecom |

Connectors come with different polish types. **UPC** (ultra physical contact) is usually blue and **APC** (angled physical contact, 8 degree angle) is green. APC reduces back reflection and is used in cable television and passive optical networks. Never mate APC to UPC.

### Transceivers

A transceiver is a hot-swappable module that converts electrical signals to the medium. Switch ports provide the cage and you choose the module.

| Form factor | Speed | Notes |
|---|---|---|
| SFP | 1 Gbps (up to 4 Gbps) | Small form-factor pluggable, LC duplex |
| SFP+ | 10 Gbps | Same size as SFP, different electronics |
| SFP28 | 25 Gbps | |
| QSFP+ | 40 Gbps | Four lanes of 10 Gbps, MPO or LC |
| QSFP28 | 100 Gbps | Four lanes of 25 Gbps |
| QSFP-DD / OSFP | 400 Gbps | Eight lanes |
| GBIC | 1 Gbps | Older and larger than SFP |

Module names follow IEEE 802.3 naming: `1000BASE-T` (copper), `1000BASE-SX` (short-wave multimode), `1000BASE-LX` (long-wave), `10GBASE-SR` (short range multimode), `10GBASE-LR` (long range single-mode, 10 km) and `10GBASE-T` (twisted pair). The first number is the speed, BASE means baseband signalling, and the suffix describes the medium or reach.

### Wiring standards

The **TIA/EIA-568** standards define the order of the eight wires in an 8P8C plug. T568A and T568B only differ in that pairs 2 and 3 swap places.

| Pin | T568A | T568B |
|---|---|---|
| 1 | White/green | White/orange |
| 2 | Green | Orange |
| 3 | White/orange | White/green |
| 4 | Blue | Blue |
| 5 | White/blue | White/blue |
| 6 | Orange | Green |
| 7 | White/brown | White/brown |
| 8 | Brown | Brown |

- A **straight-through** cable has the same standard on both ends. It connects unlike devices, such as a PC to a switch.
- A **crossover** cable has T568A on one end and T568B on the other. It was needed for like devices (switch to switch) before auto MDI-X. Modern ports detect and fix the pairing automatically, so crossover cables are rarely needed.
- A **rollover** (console) cable reverses all pins and connects a PC serial port to a device console.
- 10/100 Mbps Ethernet uses pins 1, 2, 3 and 6. Gigabit and above use all four pairs.

### Termination hardware

- **Patch panel**: fixed termination for horizontal cable, with short patch cords to the switch.
- **110 block** and **66 block**: punch-down blocks. A **punch-down tool** seats and trims each conductor. 110 is used for data, 66 for older voice.
- **Keystone jack** and **wall plate**: the user-end termination.
- **Demarcation point (demarc)**: where the provider's responsibility ends and the customer's begins.
- **MDF** (main distribution frame) and **IDF** (intermediate distribution frame): the main and secondary wiring rooms.

## Follow T568A and T568B termination standards consistently

**Terminating one run.** Follow the single standard used throughout the building (T568B here), because mixing standards on one run gives a split pair with high crosstalk.

1. Strip about 25 mm of jacket, untwist only as much as needed (less than 13 mm for Cat 6).
2. Arrange pairs in T568B order, punch each conductor onto the patch panel block with the 110 tool.
3. Terminate the wall jack the same way and label both ends.
4. Test with a cable certifier or at least a wire-map tester. A good result lists each pin pair:

```
Wire map: 1-1 2-2 3-3 4-4 5-5 6-6 7-7 8-8   PASS
Length: 47 m    NEXT margin: 6.2 dB   PASS
```

A reversed pair would show `3-6, 6-3` and a split pair passes continuity but fails crosstalk (NEXT).

**Ordering optics.** For the new switch:

| Link | Distance | Fiber | Module |
|---|---|---|---|
| Switch to server rack | 3 m | none (DAC) | SFP+ DAC cable |
| Switch to distribution | 60 m | OM4 | 10GBASE-SR SFP+, LC |
| Building to building | 600 m | OS2 | 10GBASE-LR SFP+, LC |
| Core to core | 40 km | OS2 | 10GBASE-ER or ZR |

You can check the installed module from the switch:

```
Switch# show inventory
NAME: "TenGigabitEthernet1/1/1", DESCR: "10GBASE-SR SFP+"
Switch# show interfaces status
Port      Name     Status      Vlan  Duplex  Speed  Type
Te1/1/1   uplink   connected   trunk full    10G    10GBase-SR
```

### Comparing connectors at a glance

| Need | Choose |
|---|---|
| Duplex fiber, high density | LC |
| Simple push-pull panel use | SC |
| 40G or 100G parallel fiber | MPO/MTP |
| Remove back reflection in PON or CATV | APC (green) |

Keep spare matched SFP/SFP+ optics labeled by wavelength, reach, and fiber type (LC/UPC vs SC/APC) inside every MDF and IDF so nighttime hardware swaps do not stall on optical mismatches.

:::predict Why must you match identical wavelengths and fiber types on both ends of an SFP link?
A single-mode 1310 nm optic cannot interoperate reliably with a multimode 850 nm optic or mismatched core diameter, causing link down or excessive bit errors.
:::

:::warning Avoid mixing T568A on one jack and T568B on the patch panel unintentionally
- **Mixing T568A and T568B on one cable.** The result is a crossover and, if inside a wall, a mismatch to the panel.
- **Untwisting too much.** It increases crosstalk. Keep twists up to the connector.
- **Using unsupported third-party modules.** Some switches reject unknown optics. Check vendor compatibility.
- **Mating APC to UPC connectors.** Damage and heavy loss.
- **Not cleaning fiber ends.** A speck of dust causes loss. Inspect and clean before every mate.
- **Assuming SFP+ fits SFP cages in both directions.** An SFP+ module in a 1 Gbps-only SFP cage will not link at 10G.
:::

:::exam-lens Recognize connectors, optical transceivers, and wiring pinouts
- Identify connectors by picture or description (LC, SC, ST, MPO, RJ11, 8P8C, F-type, BNC).
- Match transceiver form factors to speeds.
- Apply T568A and T568B, straight-through and crossover correctly.
- Read an Ethernet standard name (for example 10GBASE-LR) and infer speed and medium.
- Name termination hardware and tools (punch-down, patch panel, demarc).

Key takeaways:

- 8P8C Ethernet plugs follow T568A or T568B, with matching ends giving a straight-through cable.
- LC and SC are the common duplex fiber connectors, and MPO carries many fibers for 40G and 100G.
- SFP is 1G, SFP+ is 10G, SFP28 is 25G, QSFP+ is 40G and QSFP28 is 100G.
- Ethernet names such as 10GBASE-SR encode speed, signalling and medium.
- Terminate with one standard, label both ends and test with a cable tester.
:::
