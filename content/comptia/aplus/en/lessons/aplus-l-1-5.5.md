---
id: aplus-l-1-5.5
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-5.5]
lang: en
title: "Troubleshooting mobile device hardware: batteries, charging, screens and ports"
summary: "How to diagnose poor battery life, swollen batteries, charging failures, overheating, broken screens, unresponsive touch, liquid damage and port problems on phones, tablets and laptops."
origin: ai-draft
sources:
  - url: https://www.usb.org/usb-charger-pd
    title: "USB Charger (USB Power Delivery), USB-IF"
    checked: 2026-11-24
    expect: ["power delivery"]
  - url: https://support.apple.com/guide/iphone/welcome/ios
    title: "iPhone User Guide (Apple Support)"
    checked: 2026-11-24
    expect: ["iphone"]
  - url: https://csrc.nist.gov/pubs/sp/800/124/r2/final
    title: "NIST SP 800-124 Rev. 2 Guidelines for Managing the Security of Mobile Devices"
    checked: 2026-11-24
    expect: ["mobile devices"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A field service company issues tablets and rugged phones to 60 technicians. This week the help desk logs: a tablet whose case no longer closes because the back is bulging, two phones that charge only when the cable is held at an angle, a laptop that runs very hot and shuts down on the user's lap, a phone with a cracked screen that registers phantom touches, and a phone dropped in a puddle. Mobile hardware faults combine safety risks, data risks and warranty rules, so the order of actions matters.

## What you need to know

### Batteries

Lithium-ion batteries wear with charge cycles and heat. Symptoms:

- **Poor battery life**: check battery health in settings (iPhone: Settings > Battery > Battery Health; Windows laptops: `powercfg /batteryreport`). Also check for apps draining power, high screen brightness and weak signal, which makes the radio work harder.
- **Swollen battery**: a bulging case, lifted screen or touchpad. This is a fire risk. Power the device off, do not charge it, do not press or puncture the battery, and store it in a fire-safe container until a trained technician replaces it or the vendor takes it back.
- **Sudden shutdowns at a remaining charge** of 20 to 30 percent: worn battery.

### Charging problems

| Symptom | Likely cause |
|---|---|
| Charges only at an angle | Lint in the port, worn cable or damaged port |
| Charges very slowly | Low-wattage adapter, USB-C PD not negotiated, damaged cable |
| "Accessory not supported" | Non-certified or damaged cable |
| Laptop "plugged in, not charging" | Adapter wattage too low, battery charge threshold set, battery fault |
| No charge at all | Adapter, cable, port, battery or board |

Inspect the port with a flashlight. Lint from pockets is a very common cause; remove it gently with a non-metallic tool, with the device off. Test with a known-good certified cable and adapter. USB-C laptops need a USB PD adapter with enough wattage.

### Overheating

Causes include blocked vents (laptops used on beds and laps), dust in fans, heavy apps, charging while gaming, direct sunlight and failing batteries. Phones show temperature warnings and may disable charging or the camera flash until they cool down. For laptops, clean vents and fans and use them on hard surfaces.

### Screens and touch

- **Cracked screens** with phantom touches or no touch response need digitizer or full display replacement.
- **Unresponsive touch** without damage: restart, remove the screen protector, clean the screen, update the OS, and on Windows run touch calibration.
- **Dim display**: brightness and auto-brightness settings, power-saving mode, or a backlight failure.

### Liquid and physical damage

For liquid exposure: power off immediately, do not charge, remove the case, SIM tray and any removable battery, and let the device dry. Many devices have **liquid contact indicators** that change color, which affects warranty decisions. Water resistance ratings (IP ratings such as IP67/IP68) are for limited exposure and degrade over time and after drops.

### Other hardware symptoms

- **Broken buttons** or a stuck volume key: often fixed by cleaning; otherwise replacement under warranty.
- **No sound** from speakers: check that the device is not connected to a Bluetooth headset, and that the speaker grille is clean.
- **Camera not working**: check permissions, then hardware.
- **GPS not accurate**: location services settings, poor sky view, or hardware.
- **Physically damaged ports** after drops: replacement or repair service.

### Software causes that look like hardware

Several "hardware" complaints have software causes. A phone that drains its battery overnight may have an app stuck syncing, a weak cellular signal or location services running constantly. A device that runs hot after an update may be re-indexing files for a day. Check battery use per app, restart the device and install pending updates before ordering parts.

## How it works in practice

Handle the week's tickets in order of risk:

```text
1. Swollen tablet battery (safety first)
   - Power off, do not charge, place in fire-safe bin, label it
   - Create warranty case; issue a spare tablet; wipe the old one remotely via MDM
     once it is replaced
2. Phone in a puddle
   - Power off, remove case and SIM, dry with port facing down; no rice, no heat gun
   - Check liquid contact indicator; record in ticket; test after 24 to 48 hours
3. Hot laptop shutting down
   - Vents full of dust; clean fan and vents; battery report shows 45 percent capacity
   - Replace battery; advise use on a hard surface
4. Phones charging at an angle
   - Lint in USB-C ports; clean with a plastic pick; test with a certified cable -> fixed
5. Cracked phone screen with phantom touches
   - Back up via the MDM-managed cloud backup; send for screen replacement
```

Before any device leaves for repair, confirm a backup, remove it from any accounts that block reactivation if the vendor requires it, and record the serial number and IMEI in the ticket.

### Building a mobile spares and repair process

A company with many mobile devices benefits from a simple process: a pool of spare devices already enrolled in MDM, a standard shipping box for repairs, and a checklist for swaps (back up, sign out of personal accounts on BYOD, wipe, ship, record). Track repair counts by model. If one model has many port or battery failures, that data supports a different choice at the next refresh, or a different case design for field staff.

Note the outcome of each repair against the device's asset record, including the battery health percentage or the part replaced, so trends across the fleet become visible.

## Common pitfalls

- **Charging or pressing a swollen battery.** Stop using it and isolate it.
- **Using metal tools in charging ports.** They can short contacts.
- **Drying wet devices with heat.** It can damage components and seals.
- **Replacing a battery when an app is the drain.** Check battery usage by app first.
- **Sending devices for repair without a backup** or without removing activation locks where required.

## Exam focus

- Troubleshoot poor battery health, swollen batteries, charging failures and overheating.
- Diagnose broken screens, unresponsive touch and digitizer issues.
- Handle liquid and physical damage safely.
- Recognize port, button, speaker, camera and GPS faults.

## Summary

- Swollen batteries are a fire risk: power off, isolate, replace.
- Charging problems are often lint, cables or low-wattage adapters.
- Overheating comes from blocked vents, dust, heavy use and old batteries.
- Liquid damage: power off, dry, do not charge, check indicators.
- Back up and record identifiers before sending devices for repair.
