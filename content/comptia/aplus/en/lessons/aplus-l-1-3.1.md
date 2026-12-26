---
id: aplus-l-1-3.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-3.1]
lang: en
title: "Cables and connectors: network, video, peripheral and storage"
summary: "How to identify twisted-pair, coaxial and fiber network cables, video cables such as HDMI and DisplayPort, USB and Thunderbolt peripheral cables, and internal SATA and power connectors, and how to choose adapters."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://www.usb.org/usb4
    title: "USB4 (USB-IF)"
    checked: 2026-11-24
    expect: ["usb4"]
  - url: https://www.comptia.org/en-us/certifications/a/core-1-v15/
    title: "CompTIA A+ Core 1 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1201"]
  - url: https://support.microsoft.com/en-us/windows/hardware/usb/fix-usb-c-problems-in-windows
    title: "Fix USB-C problems in Windows (Microsoft Support)"
    checked: 2026-12-26
    expect: ["DisplayPort Alternate Mode"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A law firm is replacing old desktops with small form factor PCs and new 4K monitors. The old monitors used VGA and DVI, the conference room projector has only HDMI, the receptionist's label printer has a USB-B port, and the server closet has a mix of copper and fiber uplinks. The project lead hands you a box of cables and adapters and asks you to work out what goes where before the move on Saturday.
:::

## What you need to know

### Network cables

**Twisted pair** copper is the standard for office Ethernet. Pairs of wires are twisted to cancel interference. Unshielded twisted pair (**UTP**) is common; shielded (**STP**) is used near electrical noise. Connectors are **RJ45** (8P8C). Categories set the supported speed: Cat 5e (1 Gbps), Cat 6 (1 Gbps, 10 Gbps for short runs), Cat 6A (10 Gbps to 100 m), and Cat 8 for short data center links. Wiring follows **T568A** or **T568B**. **Plenum** jackets are required in air-handling spaces; **direct burial** cable is rated for underground runs.

**Coaxial** cable has a central conductor and shield, used for cable internet and TV, with **F-type** connectors. **RG-6** is the usual type.

**Fiber optic** cable carries light:
- **Single-mode** fiber has a very thin core and is used over long distances (kilometers).
- **Multimode** fiber has a thicker core and is used inside buildings and data centers over shorter runs.
- Connectors include **LC** (small, common on switches and SFP modules), **SC** (square, push-pull) and **ST** (round, bayonet, older).

### Video cables

| Connector | Signal | Notes |
|---|---|---|
| HDMI | Digital video and audio | TVs, projectors, monitors |
| DisplayPort | Digital video and audio | Monitors; supports daisy chaining (MST) |
| USB-C (DP Alt Mode) | DisplayPort over USB-C | Laptops and docks |
| DVI | Digital (DVI-D) or analog and digital (DVI-I) | Older monitors |
| VGA | Analog | Legacy projectors and monitors; lower quality |

Adapters from digital to analog (for example HDMI to VGA) need active electronics; passive adapters work only when the source supports the target signal.

### Peripheral cables

- **USB**: Type-A (flat host port), Type-B (square, printers), Mini-B and Micro-B (older phones and devices), Type-C (reversible, current). Speeds range from USB 2.0 (480 Mbps) through USB 3.x (5, 10 and 20 Gbps) to USB4 (40 Gbps and higher).
- **Lightning**: Apple's older proprietary connector for iPhones and accessories.
- **Thunderbolt**: high-speed interface using USB-C connectors on current devices (older versions used Mini DisplayPort).
- **Serial (DB9)**: legacy RS-232 ports, still used for console access to network equipment, often with a USB-to-serial adapter.

### Internal storage and power connectors

- **SATA** data connector (7-pin) and **SATA power** connector (15-pin) for 2.5-inch and 3.5-inch drives.
- **eSATA**: external SATA, now rare.
- **M.2**: a slot on the motherboard; no cable.
- **Molex** 4-pin: legacy power for older drives and fans.
- **SAS**: Serial Attached SCSI, used in servers.

### Adapters and converters

Common adapters: USB-C to HDMI or DisplayPort, USB-C to Ethernet, USB-A to USB-C, DVI to HDMI (passive, digital), HDMI to VGA (active), and USB to serial. Check the supported resolution and refresh rate of video adapters before buying in bulk.

## How it works in practice

Map the law firm's equipment:

```text
New SFF PC outputs:      2 x DisplayPort, 1 x HDMI
New 4K monitors inputs:  DisplayPort, HDMI, USB-C
  -> Use DisplayPort cables (4K at 60 Hz) for dual monitors
Conference projector:    HDMI only
  -> HDMI cable + USB-C to HDMI adapter for visiting laptops
Label printer:           USB-B
  -> USB-A to USB-B cable (printer cable)
Closet uplinks:          switch SFP+ ports, multimode fiber to the floor switch
  -> LC-LC multimode patch cords; keep dust caps on until connection
Old VGA projector in training room:
  -> HDMI to VGA active adapter until it is replaced
```

Before the move, test one of each cable type with the actual devices, check that the monitors run at their native resolution and refresh rate, and label the adapter kit for the conference room.

### Telling cables apart quickly

When you sort a box of unlabeled cables, look at both ends and the printing on the jacket. Network cables show the category ("CAT6") and sometimes "PLENUM" or "CMP". Fiber patch cords are often orange or aqua for multimode and yellow for single-mode, with matching connectors. USB-C cables that support high data rates or 240 W charging usually carry logos or wattage marks; unmarked ones may be charge-only or USB 2.0. HDMI cables marked "Ultra High Speed" support the highest resolutions. A quick label and bag system (by type and length) avoids pulling the wrong cable during a busy move weekend.

### Cable management and safety

Good cable management is part of the job. Route cables away from walkways, use cable trays and ties (hook-and-loop rather than tight plastic ties on network cables), and keep power and data cables separated where possible to reduce interference. Leave a small service loop at the device so it can be moved without pulling the cable tight. Damaged insulation, crushed cables under desk legs and bent fiber are common causes of intermittent faults.

After the move, walk each desk with the user, confirm both monitors and the dock work, and note any cable or adapter you swapped in the ticket so the inventory stays correct.

### Qualify the visitor kit

Two visitors bring laptops with identical USB-C sockets. The projector works over HDMI from the conference PC. With the same cable and the same adapter, the first laptop displays its desktop. The second laptop charges from a USB-C power supply but never detects the projector. The adapter in the kit requires DisplayPort Alt Mode.

:::predict Should the receptionist replace the HDMI cable before the next meeting?
Leave the working cable in the kit. Check the second laptop's port specifications and match the port on the chassis to the manual. A charging test establishes only that the laptop can receive power there. If a different port supports video, move the adapter there and repeat the presentation test. If none does, offer the conference PC.
:::

Write the tested signal direction on the kit label. Include the required source capability and the HDMI destination. At handover, ask a colleague to connect a compatible laptop using only that label. Confirm that the projector displays the presentation while the speaker sees private notes on the laptop.

:::warning Common pitfalls
- **Using VGA on a 4K monitor.** Analog VGA cannot carry 4K and looks blurry; use DisplayPort or HDMI.
- **Assuming any USB-C cable carries video.** Charge-only and USB 2.0 cables do not.
- **Mixing single-mode and multimode fiber.** The link will not work or will be unreliable.
- **Exceeding 100 m on copper Ethernet.** Signal degrades; use fiber or add a switch.
- **Buying passive adapters for analog targets.** HDMI to VGA needs an active converter.
- **Bending fiber too tightly.** Exceeding the bend radius damages the fiber or increases loss.
:::

:::exam-lens Exam focus
- Identify network cables and connectors: Cat 5e/6/6A/8, RJ45, coax with F-type, fiber with LC, SC and ST.
- Know single-mode versus multimode fiber.
- Identify video connectors: HDMI, DisplayPort, DVI, VGA, USB-C.
- Identify USB types, Lightning, Thunderbolt, serial, SATA, eSATA, Molex and M.2.
- Choose the right adapter or converter for a scenario.
:::

## Summary

- Twisted pair uses RJ45; category sets speed; 100 m is the copper limit.
- Fiber is single-mode (long distance) or multimode (short distance), with LC, SC or ST connectors.
- HDMI and DisplayPort are the current video standards; VGA is analog and legacy.
- USB-C is a connector whose capabilities depend on the port and cable.
- SATA, M.2 and Molex connect storage and power inside the PC.
