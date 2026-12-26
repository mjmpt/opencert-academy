---
id: aplus-l-1-5.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-5.4]
lang: en
title: "Troubleshooting video, projector and display issues"
summary: "How to fix no image, wrong resolution, flicker, dead pixels, burn-in, color problems, projector shutdowns and multi-monitor issues, from cables and inputs to drivers and hardware."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/stop-error-or-blue-screen-error-troubleshooting
    title: "Advanced troubleshooting for stop or blue screen errors (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["stop error"]
  - url: https://www.usb.org/usb4
    title: "USB4 (USB-IF)"
    checked: 2026-11-24
    expect: ["usb4"]
  - url: https://www.comptia.org/en-us/certifications/a/core-1-v15/
    title: "CompTIA A+ Core 1 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1201"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A conference center has a bad Monday. The main room's projector turns itself off after twenty minutes. In the boardroom, a visiting presenter's laptop shows "No signal" on the wall display. A receptionist's monitor has a flickering bottom edge and a bright dot that never changes. And a designer's second monitor is stuck at a blurry resolution. Display problems are visible and urgent, and most have simple causes if you check them in order.
:::

## What you need to know

### Check the simple things first

Many display tickets are solved by checking:

- Power to the display and its power indicator.
- The selected **input source** (HDMI 1, HDMI 2, DisplayPort, USB-C).
- Cable seating at both ends, and trying a known-good cable.
- Brightness turned to zero, or the laptop's display key (Win + P on Windows) set to "PC screen only".

### No image

| Situation | Things to check |
|---|---|
| Monitor has no power light | Power cable, outlet, monitor power button |
| Power light on, "No signal" | Input source, cable, adapter, laptop display mode (Win + P) |
| Image only on laptop screen | Projection mode, dock or adapter support, GPU driver |
| Black screen after Windows logo | Graphics driver; boot to Safe Mode and roll back |
| Faint image visible with a flashlight | Backlight or inverter failure (LCD) |

### Image quality problems

- **Wrong or blurry resolution**: set the display's **native resolution** in Settings; update the graphics driver; check the adapter supports the resolution.
- **Flicker**: loose cable, wrong refresh rate, failing backlight, or a damaged laptop display cable that flickers when the lid moves.
- **Dead pixels** (always black) and **stuck pixels** (always one color): hardware defects; check the vendor's pixel policy for warranty replacement.
- **Burn-in** (OLED) and **image persistence**: static content leaves a ghost image; use screen savers, auto-hide taskbars and pixel refresh features.
- **Incorrect color** or a color tint: cable or connector damage, color profile, night light or a failing panel.
- **Distorted geometry** or **fuzzy image** on projectors: keystone correction and focus settings.
- **Audio missing over HDMI**: choose the right playback device in Sound settings.

### Projectors

Projectors use a lamp or a laser/LED light source. Lamp-based projectors **shut down when they overheat**, usually because of clogged air filters, blocked vents or a failing fan. Lamps also have a rated life; a dim image or a "replace lamp" warning means it is time to change it. Let the projector cool before touching the lamp, and reset the lamp timer after replacement.

### Multi-monitor problems

If a second monitor is missing or wrong, check **Settings > System > Display**: click **Detect**, set the arrangement to match the physical layout, and choose "Extend these displays". The GPU and dock must support the number of displays and the resolution. Older adapters and DisplayLink docks need drivers.

### Drivers

Graphics driver problems cause black screens, artifacts, low resolution and crashes. Update from the GPU or PC vendor. If a new driver causes trouble, use **Device Manager > Display adapters > Properties > Driver > Roll Back Driver**, or boot into **Safe Mode**, which uses a basic display driver.

### Laptop display specifics

On laptops, test with an external monitor first. If the external monitor works and the built-in screen does not, the fault is in the lid: panel, display cable or backlight. A flicker that changes when you move the lid usually means the display cable is worn where it passes through the hinge. If both screens fail, look at the GPU, the graphics driver or the board.

## How it works in practice

**Projector shutting down.**

```text
- Projector menu shows lamp hours 2,900 of 3,000 and a "temperature" warning
- Air filter clogged with dust; ceiling mount blocks the exhaust vent
- Clean filter, move the mount slightly to clear the vent; order a lamp
- After replacement: reset the lamp timer; test for 60 minutes
```

**"No signal" from the presenter's laptop.**

```text
- Wall display on HDMI 2; boardroom cable connected to HDMI 1 -> switch input
- Still nothing: press Win + P -> "Duplicate"
- Laptop has only USB-C; the room adapter is charge-only -> use the room's USB-C to HDMI adapter
```

**Receptionist's monitor.** The bright dot is a stuck pixel and the bottom-edge flicker remains after changing the cable. The monitor is in warranty: log the serial number and request a replacement.

**Designer's blurry second monitor.**

```text
- Settings > Display shows 1920 x 1080 on a 3840 x 2160 monitor
- Adapter is HDMI 1.4 (max 4K at 30 Hz, or 1080p at 60 Hz)
- Replace with a DisplayPort cable; set 3840 x 2160 at 60 Hz, scaling 150 percent
```

### Reading the symptom pattern

Ask whether the problem appears in firmware setup screens before Windows loads. If the firmware screen is also wrong (no image, artifacts, wrong colors), the fault is hardware: cable, display, GPU or board. If the firmware screen looks fine and problems start only in Windows, suspect drivers or display settings. This one check splits most display tickets in half and tells you whether to reach for a cable or for Device Manager.

Keep a small display kit in meeting rooms (HDMI and USB-C adapters, a spare HDMI cable and a short printed guide for Win + P and input selection). It prevents many urgent calls just before a presentation starts, and it lets visitors fix the most common problems themselves.

Check the kit weekly and replace anything missing.

### Trace the signal from source to screen

Follow the image path in order: computer output, adapter or dock, cable, selected display input, then panel. A screen that reports “No signal” is telling you that it is not receiving a usable signal on the selected input; it does not identify which link failed. Confirm the laptop is awake and set to duplicate or extend, then verify the display input and reseat both cable ends. Substitute one known-good cable or adapter at a time. If the external display works through a direct connection but fails through the dock, focus on the dock path and its supported outputs.

Resolution and refresh settings must be considered together with the connection path. A display can appear blurry because the operating system selected a lower resolution, or because an adapter cannot carry the intended mode. The monitor's native resolution is the useful target for sharpness, while a supported refresh rate must also be selected. If the desired mode is absent, check the adapter and dock capability before assuming the panel is defective. Scaling can make text readable without lowering the panel's resolution.

:::predict The presenter’s laptop works when connected directly to the wall display, but fails through the room dock. The wall display input and cable are unchanged. What should the technician isolate next?
Test the dock path, including its connection and supported video output, using a known-good compatible adapter or direct connection. The working direct test makes a panel failure less likely. It does not by itself prove the dock is faulty, so change one element and repeat the same display mode before replacing it.
:::

For projectors, collect evidence before ordering a lamp. A temperature warning and clogged filter point toward airflow; a lamp-life warning and dim image point toward the lamp. After cleaning or replacing a part, test through the same duration that previously triggered shutdown.

:::warning Common pitfalls
- **Replacing hardware before checking the input source and Win + P mode.**
- **Running displays below native resolution.** Text looks blurry.
- **Touching a hot projector lamp.** Let it cool; lamps can also shatter.
- **Ignoring projector filters.** Dust causes overheating and short lamp life.
- **Updating a driver without a rollback plan.** Know how to roll back or use Safe Mode.
:::

:::exam-lens Exam focus
- Troubleshoot no image, dim image, flicker, wrong resolution, dead and stuck pixels, burn-in and color issues.
- Fix projector overheating, lamp and focus/keystone problems.
- Configure multiple displays and choose the right input source.
- Update or roll back graphics drivers and use Safe Mode.
:::

## Summary

- Check power, input source, cable and Win + P first.
- Use native resolution and supported refresh rates.
- Dead pixels, persistent flicker and failed backlights usually mean hardware replacement.
- Projectors overheat with dirty filters; reset lamp timers after replacement.
- Firmware-screen test: hardware if wrong there, software if wrong only in Windows.
