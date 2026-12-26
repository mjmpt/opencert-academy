---
id: aplus-l-1-1.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-1.3]
lang: en
title: "Mobile device ports and accessories: USB-C, docks, Bluetooth and NFC"
summary: "How to connect and configure the ports and accessories of phones, tablets and laptops: USB-C and Thunderbolt, docking stations, Bluetooth pairing, NFC, styluses and headsets."
origin: ai-draft
sources:
  - url: https://www.usb.org/usb4
    title: "USB4 (USB-IF)"
    checked: 2026-11-24
    expect: ["usb4"]
  - url: https://www.bluetooth.com/learn-about-bluetooth/tech-overview/
    title: "Bluetooth technology overview (Bluetooth SIG)"
    checked: 2026-11-24
    expect: ["bluetooth"]
  - url: https://www.usb.org/usb-charger-pd
    title: "USB Charger (USB Power Delivery), USB-IF"
    checked: 2026-11-24
    expect: ["power delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An office moves to hot desks. Each desk has a USB-C dock with two monitors, a keyboard, a mouse and wired Ethernet. On the first day, the help desk gets five tickets: one laptop charges but shows no picture on the monitors, one shows only one monitor, a Bluetooth headset keeps disconnecting, a user's phone will not pay at the canteen terminal, and a tablet stylus has stopped writing. All are accessory and port problems you should be able to solve at the desk.
:::

## What you need to know

### USB-C is a connector, not a capability

**USB Type-C** is a reversible connector. What a given USB-C port can do depends on what the device maker built behind it:

- **Data**: USB 2.0, USB 3.x, or USB4 capabilities, depending on the port and cable. Check the device specifications for the supported speed.
- **Power**: **USB Power Delivery (PD)** negotiates higher voltages and wattages for charging laptops.
- **Video**: **DisplayPort Alternate Mode** carries a DisplayPort signal over the USB-C cable.
- **Thunderbolt**: an Intel-developed interface that uses the USB-C connector and is aligned with USB4.

Look for the icons next to the port (a lightning bolt for Thunderbolt, a DisplayPort symbol, a battery icon for charging) and check the specifications. The laptop that charges but shows no picture probably has a USB-C port without DisplayPort Alt Mode, or a dock that needs a Thunderbolt or DisplayLink driver.

Cables matter as well. A charging cable may support data but no video. A multi-display dock may require a cable and host port with specific video and bandwidth capabilities. Check the laptop and dock specifications together.

### Docking stations and port replicators

A **docking station** gives a laptop more ports, power and display outputs through one connection. Types:

- **USB-C or Thunderbolt docks**: universal, work with many brands that support the needed modes.
- **DisplayLink docks**: compress video over USB and need a driver; useful when the laptop cannot output video over USB-C.
- **Proprietary docks**: vendor-specific connectors on older business laptops.

A **port replicator** is a simpler device that copies ports without extra features. Multi-monitor limits depend on the laptop's graphics and the dock. Some laptops support only one external display through **MST (Multi-Stream Transport)** daisy chaining, which explains the user seeing only one monitor.

### Bluetooth

Bluetooth connects keyboards, mice, headsets, speakers, and wearables over short distances in the 2.4 GHz band. Effective range depends on the device and surroundings. Pairing steps:

1. Put the accessory in pairing mode (often a long press until an LED flashes).
2. On the host, open Bluetooth settings and select the device.
3. Confirm a PIN or passkey if prompted.
4. Test the connection and set it as the default audio device if it is a headset.

**Bluetooth Low Energy (LE)** supports small battery-powered devices. Interference from USB 3.x ports and cables, Wi-Fi in the same band, distance and low battery cause drop-outs. Forgetting the device and pairing again often fixes stale pairings.

### NFC and other wireless accessories

**Near-field communication (NFC)** works at a few centimeters and supports contactless payments, badge readers and quick pairing. If a phone will not pay, check that NFC is turned on, that a payment app is set as default, and that a thick case is not blocking the antenna. Other mobile accessories include **hotspots**, **smart cards** and readers, **trackpads**, **headsets** and **speakers**. Touch pens (active styluses) need charging or a battery and pairing with the tablet.

### Comparison: connection types

| Connection | Range | Typical use | Common issue |
|---|---|---|---|
| USB-C / Thunderbolt | Cable | Docks, displays, storage, charging | Port or cable without the needed mode |
| Bluetooth | Short range; varies by device and surroundings | Headsets, mice, keyboards | Interference, stale pairing, battery |
| NFC | A few cm | Payments, badge access, pairing | Disabled setting, case blocking antenna |
| Wi-Fi Direct / casting | Room | Screen mirroring, printing | Same network or feature not enabled |

### Wired accessories and legacy ports

Not every accessory is USB-C. Many offices still have USB-A keyboards and mice, HDMI or DisplayPort monitors, 3.5 mm headset jacks and wired Ethernet. Adapters and multiport hubs bridge the gap: a USB-C to HDMI adapter, a USB-C to Ethernet adapter, or a hub that combines several. Each adapter has its own limits. A USB-C to HDMI adapter may have resolution and refresh-rate limits. Check its specifications against the monitor and laptop before using it for high-resolution work. Lightning connectors remain on older iPhones and accessories, while current iPhones and iPads use USB-C. When a user asks for a "charger", confirm the connector, the wattage needed and whether the accessory must also carry data. A labeled spare kit at the help desk (USB-C PD charger, USB-C to HDMI and DisplayPort adapters, USB-C to Ethernet, a full-featured USB-C cable) solves many tickets in minutes and avoids guessing at the user's desk.

### Diagnose the whole connection path

When a dock fails, test one layer at a time. Confirm the laptop port's documented capabilities, then check the cable, dock power adapter, dock firmware, display driver, and monitor input. The USB-C shape alone does not tell you whether the port supports data speed, charging, or video output. A dock can provide power while failing to receive a display signal. In that case, replacing the power adapter is unlikely to solve the screen symptom. If the laptop has another port with the required display capability, test that port with a known-good cable before changing drivers.

For multiple displays, check the laptop's display limit, the dock's output mode, the cable type, and the monitor settings. A dock may use a native video mode or a USB graphics driver such as DisplayLink; those paths have different setup requirements. MST can let a compatible DisplayPort path drive multiple displays, but support depends on the laptop, operating system, dock, and displays. Do not promise two displays just because the dock has two video sockets. Record the exact laptop and dock models, then check their specifications.

Power delivery is also a separate capability. The laptop and charger negotiate a supported power level, so a connected USB-C charger is not automatically strong enough for the workload. Check the device requirements and charger label. If the battery drains while the laptop is busy, test with the correct charger and a supported cable before diagnosing the battery. Some docks share their available power among attached devices, so check the dock's documentation as well.

For a Bluetooth headset, first confirm charge and pairing mode, then remove a stale pairing and pair again. Test audio output and input separately, and check that the correct device is selected for each. If drop-outs continue, test near the host, move the dongle away from USB 3 equipment, and compare with another headset or host. This helps distinguish a weak accessory battery, interference, driver trouble, and a failing port. Avoid resetting every wireless setting before collecting these simple observations.

For NFC payment or badge access, verify that the device and app support the required use, NFC is enabled, and the correct payment or access app is selected. Test without a thick or metal-backed case. A successful NFC check does not prove the account, payment token, or badge authorization is valid; those may require the app provider or access administrator. Keep credential and payment details out of the ticket, and record only the diagnostic result.

## How it works in practice

Working through the hot-desk tickets:

```text
Ticket 1 (charges, no picture):
  - Check port icon: no DisplayPort or Thunderbolt symbol on that port
  - Move cable to the other USB-C port marked with Thunderbolt -> both monitors work

Ticket 2 (one monitor only):
  - Laptop GPU supports two displays over the dock, but dock firmware is old
  - Update dock firmware and laptop graphics driver -> second monitor works

Ticket 3 (headset drops):
  - Windows: Settings > Bluetooth & devices > remove headset
  - Charge headset, re-pair, set as default in Sound settings
  - Move USB 3 hub away from the Bluetooth dongle

Ticket 4 (phone payment):
  - Android: Settings > Connected devices > Connection preferences > NFC on
  - Check default payment app, remove metal card holder from case

Ticket 5 (stylus):
  - Replace pen battery, re-pair in Bluetooth settings, test in a drawing app
```

:::warning Common pitfalls
- **Assuming every USB-C port supports video and charging.** Read the port markings and specifications.
- **Using the wrong cable.** A charging cable can lack the data lanes needed for video.
- **Skipping drivers and firmware.** DisplayLink docks need a driver, and many dock problems are fixed with firmware.
- **Ignoring 2.4 GHz interference.** USB 3 devices and busy Wi-Fi can disrupt Bluetooth.
- **Forgetting NFC is a setting.** Users often turn it off to save battery.
:::

:::predict A laptop charges from its USB-C dock, but both monitors stay blank. Its specifications say this port supports USB data and charging but not DisplayPort output. Is a new charging cable the best first fix?
No. Power and data working do not establish that the port carries video. Check for another laptop port documented to support DisplayPort or Thunderbolt, or use a compatible dock path such as a supported DisplayLink solution with its required driver. Confirm the laptop and dock models before promising monitor support; the connector shape alone is not evidence of video capability.
:::

:::exam-lens Exam focus
- Identify port types on mobile devices and what USB-C can carry (data, power, video).
- Configure docking stations and port replicators and solve display output problems.
- Pair Bluetooth accessories and troubleshoot drop-outs.
- Explain NFC uses, including payments and access, and the usual causes of failure.
- Choose accessories such as styluses, headsets, hotspots and smart card readers for a user's need.
:::

## Summary

- USB-C is a connector; capabilities depend on the port and cable.
- USB Power Delivery handles laptop charging; DisplayPort Alt Mode and Thunderbolt carry video.
- Docks need the right port, cable, drivers and firmware.
- Bluetooth pairing problems are usually stale pairings, interference or battery.
- NFC works at a few centimeters and must be enabled for payments.
