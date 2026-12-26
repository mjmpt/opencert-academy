---
id: aplus-l-1-1.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-1.2]
lang: en
title: "Mobile device displays: panel types, touch, and the parts behind the screen"
summary: "How LCD and OLED panels differ, what sits inside a laptop lid besides the panel, how touch and digitizers work, and how to choose a replacement screen."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/a/core-1-v15/
    title: "CompTIA A+ Core 1 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1201"]
  - url: https://learn.microsoft.com/en-us/windows/security/identity-protection/hello-for-business/
    title: "Windows Hello for Business (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows hello"]
  - url: https://www.ieee802.org/11/
    title: "IEEE 802.11 Wireless LAN Working Group"
    checked: 2026-11-24
    expect: ["802.11"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Two tickets land on the same morning. A designer's laptop screen shows washed-out colors when viewed from the side, and she asks for "a better screen like my phone". A field technician's tablet registers touches a centimeter away from where he taps, and his laptop's Wi-Fi signal dropped after a screen replacement last week. All three issues trace back to the display assembly and what is built into it.
:::

## What you need to know

### LCD panel types

Most laptop screens are **liquid crystal displays (LCDs)**. The crystals do not emit light; a **backlight** shines through them. Modern backlights are LEDs; very old laptops used cold cathode fluorescent lamps (CCFL) powered by an **inverter** board. Three panel technologies matter:

- **TN (twisted nematic)**: fast and cheap, but colors shift when viewed at an angle. Common on budget and older gaming models.
- **IPS (in-plane switching)**: wide viewing angles and accurate color, the usual choice for business and design work.
- **VA (vertical alignment)**: high contrast and deep blacks, viewing angles between TN and IPS.

Mini-LED is still an LCD, but it uses many small backlight zones that can dim locally for better contrast.

### OLED

**Organic LED (OLED)** panels have pixels that emit their own light, so they need no backlight. Black pixels are fully off, giving very high contrast and thin, light panels. Trade-offs: higher cost, and a risk of **burn-in** when static elements such as a taskbar stay on screen for long periods. OLED is common on phones and premium laptops. The designer's "phone-like" screen is probably OLED; an IPS panel would also fix her viewing-angle problem at lower cost.

### What else is in the lid

A laptop lid holds more than the panel:

- **Wi-Fi antennas**: usually run up the sides or top of the lid because it is the highest point and away from the metal base. Leads route through the hinge to the wireless card.
- **Webcam and microphone**: at the top bezel, often with a privacy shutter. Business models add an **IR camera** for Windows Hello face sign-in.
- **Digitizer**: the touch layer on top of the panel.
- **Display cable**: an eDP (embedded DisplayPort) ribbon cable through the hinge.
- **Ambient light sensor**: adjusts brightness automatically.

The technician's weak Wi-Fi after the screen swap is a classic symptom: an antenna lead was pinched in the hinge or not reconnected.

### Touch and digitizers

- **Capacitive touch** detects the conductivity of a finger. It supports multi-touch and is used on nearly all phones, tablets and touch laptops.
- **Resistive touch** uses pressure on two layers. It works with gloves or any stylus and appears on rugged and industrial devices.
- **Active pens** communicate with the digitizer for pressure and palm rejection.

When touch points are offset, run the OS **calibration** tool first. If calibration fails, the digitizer may be damaged or the wrong part was installed.

### Resolution, refresh rate and other specifications

| Specification | What it means | Why it matters for replacements |
|---|---|---|
| Resolution | Pixels, for example 1920 x 1080 | Must match what the board and cable support |
| Refresh rate | Times per second the image updates (60 Hz, 120 Hz, 144 Hz) | Higher rates need a matching cable and panel |
| Connector | eDP pin count, often 30 or 40 pins | Wrong pin count will not fit |
| Touch or non-touch | Integrated digitizer or not | A non-touch panel removes touch support |
| Brightness | Measured in nits | Low nits make outdoor use difficult |

### Display settings the user controls

Before replacing hardware, check the software side. In Windows, **Settings > System > Display** sets resolution, scaling, refresh rate and orientation. A panel run below its native resolution looks blurry, because the image is stretched across physical pixels that do not match. Scaling (for example 150 percent on a small high-resolution screen) changes the size of text without changing resolution. **Night light** shifts colors warmer in the evening, which some users report as a "yellow screen". Adaptive brightness uses the ambient light sensor and can make the screen dim in a dark room. HDR settings appear when the panel supports high dynamic range. Many "screen problems" in tickets are one of these settings, so check them first and record what you changed. Laptop lids also include hinge sensors that tell the system the lid is closed; a faulty sensor can make the screen turn off when the lid is open.

### Isolate display, cable, and setting faults

Start with the exact symptom and the point where it appears. A picture that is present but has poor viewing angles is different from a panel that is dark, flickering, cracked, or showing lines. Ask whether the problem appears at startup, in firmware setup, and on an external display. If the external display is clean while the built-in panel is not, the fault is more likely in the internal display path, but that still leaves several parts to inspect: panel, eDP cable, connector, backlight, and hinge routing. Record the test and avoid promising a panel replacement before checking the service manual.

A dark screen can be a brightness or output-selection issue. Increase brightness, check display mode, and use the supported external display shortcut before opening the lid. If a faint image is visible under a flashlight, that points toward a backlight-path issue; it does not identify which component failed. Older designs may have an inverter, while newer LED-backlit panels use other circuitry. Use the model's service documentation to identify the actual assembly before ordering anything.

Panel matching requires more than diagonal size. Compare the part number, resolution, connector and pin count, mounting points, touch support, refresh rate, and any camera or sensor cut-outs. Confirm the laptop's graphics and cable support the proposed panel. A high-resolution or high-refresh panel may not work correctly with a cable or board intended for a different configuration. Keep the original label and take a photo for the asset record before disconnecting anything.

When replacing a panel, shut down, disconnect external power, and follow the model-specific battery isolation procedure. Use ESD protection and do not pull on the eDP cable itself. Latches vary: inspect the connector and service instructions before lifting or sliding anything. Route antenna and camera leads through their original channels, away from screw posts and hinge pinch points. After reassembly, test display, touch, camera, microphone, and Wi-Fi before returning the device. A repair is not complete just because the panel lights up.

If touch is offset, first determine whether it is consistent across the screen or limited to one region. Check for a case or protector pressing on the display, confirm the correct driver and supported calibration path, and repeat the test in more than one app. Calibration can correct an alignment setting, but it cannot repair a damaged digitizer, loose cable, or mismatched replacement part. Record the before-and-after result so the next technician does not repeat a setting change that did not help.

## How it works in practice

To replace the designer's panel with an IPS model:

```text
1. Read the label on the back of the current panel: model, resolution, pin count
2. Check the service manual for compatible panel part numbers
3. Order an IPS panel with the same resolution, connector and mounting brackets
4. Power off, unplug, disconnect battery, ESD strap on
5. Remove bezel (clips or screws), unscrew panel, tilt forward
6. Lift the eDP connector latch, unplug, fit new panel
7. Before closing: check camera cable and antenna leads are seated and routed in their channels
8. Power on, check for dead pixels, backlight bleed and color
9. Test Wi-Fi signal and webcam before returning the device
```

For the tablet's offset touch on Windows, open **Control Panel > Tablet PC Settings > Calibrate**, follow the prompts and test again. If the offset persists only in one area, the digitizer is faulty.

:::warning Common pitfalls
- **Ordering by screen size only.** Two 14-inch panels can have different connectors, resolutions and brackets.
- **Forgetting the antennas and camera.** Pinched leads cause weak Wi-Fi or a missing camera after an otherwise good repair.
- **Confusing backlight failure with panel failure.** If you can see a faint image with a flashlight, the panel works and the backlight (or inverter on older units) failed.
- **Promising OLED for every user.** Burn-in risk and cost make IPS a better fit for static office work.
- **Skipping calibration.** Many touch complaints are fixed by calibration and a driver update.
:::

:::predict A laptop screen looks yellow only in the evening. The same desktop appears normal on an external monitor, and Windows Night light is enabled. Should you order an OLED panel first?
No. Check the display settings before replacing hardware. Night light intentionally shifts the display toward warmer colors, and the symptom is time-specific while the external display is normal. Turn the setting off with the user, confirm the color returns to normal, and record the result. If discoloration remains across settings, continue with panel and cable diagnostics rather than assuming the panel type is the cause.
:::

:::exam-lens Exam focus
- Compare LCD types (TN, IPS, VA), mini-LED and OLED, and pick the right one for a user need.
- Know what else lives in the display assembly: Wi-Fi antennas, webcam, microphone, digitizer, inverter on older models.
- Explain capacitive versus resistive touch and when calibration fixes a problem.
- Match resolution, refresh rate and connector when choosing a replacement panel.
:::

## Summary

- LCDs need a backlight; OLED pixels emit their own light.
- IPS gives wide viewing angles; TN is fast but shifts color; VA has high contrast.
- Laptop lids hold Wi-Fi antennas, cameras and microphones, so lid repairs affect wireless and video.
- Capacitive touch is standard; resistive suits gloves and rugged use.
- Check panel model, connector and resolution before ordering a replacement.
