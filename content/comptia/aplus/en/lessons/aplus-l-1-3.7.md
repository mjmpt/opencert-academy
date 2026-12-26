---
id: aplus-l-1-3.7
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-3.7]
lang: en
title: "Printer consumables: laser, inkjet, thermal and impact printers"
summary: "How laser, inkjet, thermal and impact printers work, which parts wear out, and how to replace toner, drums, fusers, ink, ribbons and paper safely."
origin: ai-draft
sources:
  - url: https://environment.ec.europa.eu/topics/waste-and-recycling/waste-electrical-and-electronic-equipment-weee_en
    title: "Waste from electrical and electronic equipment (European Commission)"
    checked: 2026-11-24
    expect: ["weee"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/drivers/print/
    title: "Printing (Windows drivers, Microsoft Learn)"
    checked: 2026-11-24
    expect: ["print"]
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
A warehouse has four printer types: a large office laser printer, an inkjet in the marketing room, thermal label printers at the packing stations, and an old dot-matrix printer that prints multipart delivery forms. This week the laser shows "Replace maintenance kit", the inkjet prints streaky photos, a label printer prints blank labels, and the dot-matrix forms are faint. You need to know how each technology works to pick the right consumable and fix each one.
:::

## What you need to know

### Laser printers

A laser printer uses static electricity, toner powder and heat. The **imaging process** has these steps:

1. **Processing**: the printer builds the page image in memory.
2. **Charging**: a primary charge roller (or corona wire) gives the drum a uniform negative charge.
3. **Exposing**: a laser writes the image by discharging areas of the drum.
4. **Developing**: toner sticks to the discharged areas.
5. **Transferring**: the toner moves to paper, helped by a transfer roller or belt.
6. **Fusing**: the **fuser** melts and presses the toner into the paper with heat and pressure.
7. **Cleaning**: a blade removes leftover toner, and the drum's charge is reset.

Consumables and wear parts: **toner cartridge** (often includes the drum), separate **imaging drum** on some models, **fuser assembly**, **transfer belt or roller**, **pickup rollers** and **separation pads**. Vendors sell **maintenance kits** that bundle the fuser and rollers, replaced after a page count. Reset the page counter after installing the kit.

The fuser runs very hot. Let the printer cool before reaching inside.

### Inkjet printers

Inkjets spray tiny drops of ink from a **print head** onto paper. Some designs build the head into the cartridge; others have a fixed head with separate ink tanks. Consumables: **ink cartridges** or tanks, the print head (on some models), and a **duplexing assembly**. Streaks and missing colors usually mean clogged nozzles: run the **cleaning** and **alignment** utilities, and print a nozzle check pattern. Calibrate after replacing cartridges. Ink dries out if the printer sits unused for weeks.

### Thermal printers

**Direct thermal** printers heat special heat-sensitive paper; there is no ink or toner. Labels and receipts fade over time and in heat or sun. **Thermal transfer** printers use a heated **ribbon** to transfer ink onto labels, which lasts longer. Blank labels from a direct thermal printer often mean the paper is loaded upside down (coated side facing away from the head) or is not thermal paper. Clean the **heating element** with isopropyl alcohol as the vendor recommends.

### Impact printers

**Impact** (dot-matrix) printers strike an inked **ribbon** with pins in the **print head** to mark the paper. They are loud and slow, but they print through **multipart (carbon copy) forms**, which is why warehouses and logistics firms still use them. Paper may feed with **tractor feed** (sprocket holes). Faint print means a worn ribbon; missing horizontal lines mean a failed pin in the head.

### Comparison

| Type | How it marks paper | Main consumables | Typical use |
|---|---|---|---|
| Laser | Toner fused with heat | Toner, drum, fuser, rollers | Office volume printing |
| Inkjet | Sprayed ink | Ink cartridges or tanks, print head | Color, photos, low volume |
| Thermal | Heat on special paper or ribbon | Thermal paper, ribbon | Labels, receipts |
| Impact | Pins strike a ribbon | Ribbon, print head, tractor paper | Multipart forms |

### Disposal

Toner, ink and printer parts must not go into general waste. Use the vendor's take-back program or a certified recycler, and follow local rules for electrical waste. Store toner away from heat and handle spills with a toner vacuum, not a normal vacuum, because fine toner powder can damage vacuums and become airborne.

### Paper handling problems

Many printer tickets are paper problems rather than consumable problems. **Jams** come from damp or curled paper, overfilled trays, the wrong paper weight for the tray, or worn pickup rollers that slip. **Multiple sheets feeding at once** points to a worn separation pad or paper that was not fanned before loading. **Creased output** on a laser printer can come from the fuser or the paper path. Store paper flat in its wrapper in a dry place, set the tray's paper type and size in the printer menu to match what is loaded, and replace rollers on schedule. When clearing a jam, follow the arrows and doors the printer indicates, pull paper in the direction of travel, and check for small torn pieces, which cause the next jam.

### Choosing the right consumables

Original manufacturer supplies are designed for the device and usually carry the warranty. Compatible or remanufactured cartridges can cost less but vary in quality, and some printers show warnings when they detect them. For leased devices, the lease often includes supplies, so check the contract before ordering.

## How it works in practice

Work through the warehouse tickets:

```text
Laser "Replace maintenance kit":
  - Order the kit for the exact model (fuser + rollers)
  - Power off, unplug, follow the model guide and let the fuser cool (at least 30 minutes in this example)
  - Replace fuser, pickup and separation rollers per the guide
  - Reset maintenance counter in the device menu; print a test page

Inkjet streaky photos:
  - Run nozzle check; run head cleaning twice; re-check
  - Replace the cyan cartridge that shows gaps; run alignment

Label printer blank labels:
  - Labels loaded upside down; reload with coated side toward the print head
  - Run the printer's media calibration so it detects label gaps

Dot-matrix faint forms:
  - Replace ribbon; set head gap for multipart forms
```

Keep a small stock of consumables for each model, record replacements and page counts, and set up supply alerts in the printer's management page or monitoring tool.

### Read the evidence before ordering parts

The four reports point to different parts of the process. A maintenance-kit prompt is not proof toner is empty. Confirm the model and kit, follow service instructions, reset the counter as documented and print a test page. If the warning remains, verify the reset before ordering another kit.

For the inkjet, print a nozzle check before replacing supplies. Missing segments in one color support a nozzle or ink path issue; a low indicator supports a supply issue. Run the supported cleaning cycle and compare a second pattern. Cleaning consumes ink, so do not repeat it indefinitely. Check cartridge seating and maintenance guidance if gaps remain. Alignment corrects placement, not a blocked nozzle.

On the label printer, identify direct thermal versus thermal transfer: the latter uses ribbon, while direct thermal needs coated paper. Check media type, orientation, sensor alignment and print mode before replacing the head. Test known compatible media. A blank roll suggests media or orientation; a fixed missing stripe may indicate a damaged heating element. Follow model cleaning instructions.

For the dot-matrix printer, distinguish an evenly pale image from fixed missing lines. A worn ribbon reduces darkness; a repeatable blank line can indicate a pin issue. Check ribbon routing and head gap, then inspect each copy of one form. Faint lower copies may point to form thickness or gap adjustment.

After a change, print a test page and record model, part identifier, page count and result. Store supplies as directed. For leased equipment, check contract terms for approved supplies and returns. Recycling options vary, so follow the applicable vendor or local route.

:::predict The laser's maintenance warning remains after a kit replacement. A test page is clean, the kit part number matches the model, and the service record has no counter-reset step. Which follow-up best matches this evidence?
Check the model's documented maintenance-counter reset procedure and verify the new counter state.  The warning can persist when the service counter was not reset.
:::

:::warning Common pitfalls
- **Touching the fuser right after printing.** It can cause burns.
- **Using a normal vacuum on toner.** Use a toner-rated vacuum.
- **Forgetting to reset the maintenance counter.** The warning stays on.
- **Loading direct thermal paper the wrong way.** Labels print blank.
- **Throwing cartridges in general waste.** Recycle them.
- **Replacing a cartridge when the head is clogged.** Clean and check nozzles first.
:::

:::exam-lens Exam focus
- Describe the laser imaging process steps and the parts each step uses.
- Replace consumables: toner, drum, fuser, maintenance kits, ink, ribbons and thermal paper.
- Calibrate and clean inkjet and thermal printers.
- Identify when an impact printer is the right choice.
- Dispose of consumables properly.
:::

## Summary

- Laser: charge, expose, develop, transfer, fuse, clean.
- Inkjet problems are often clogged nozzles; clean and align.
- Direct thermal needs heat-sensitive paper the right way up.
- Impact printers print multipart forms with a ribbon.
- Let fusers cool and recycle all consumables.
