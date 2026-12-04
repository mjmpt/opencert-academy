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

## Scenario

A warehouse has four printer types: a large office laser printer, an inkjet in the marketing room, thermal label printers at the packing stations, and an old dot-matrix printer that prints multipart delivery forms. This week the laser shows "Replace maintenance kit", the inkjet prints streaky photos, a label printer prints blank labels, and the dot-matrix forms are faint. You need to know how each technology works to pick the right consumable and fix each one.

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
  - Power off, unplug, wait 30 minutes for the fuser to cool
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

## Common pitfalls

- **Touching the fuser right after printing.** It can cause burns.
- **Using a normal vacuum on toner.** Use a toner-rated vacuum.
- **Forgetting to reset the maintenance counter.** The warning stays on.
- **Loading direct thermal paper the wrong way.** Labels print blank.
- **Throwing cartridges in general waste.** Recycle them.
- **Replacing a cartridge when the head is clogged.** Clean and check nozzles first.

## Exam focus

- Describe the laser imaging process steps and the parts each step uses.
- Replace consumables: toner, drum, fuser, maintenance kits, ink, ribbons and thermal paper.
- Calibrate and clean inkjet and thermal printers.
- Identify when an impact printer is the right choice.
- Dispose of consumables properly.

## Summary

- Laser: charge, expose, develop, transfer, fuse, clean.
- Inkjet problems are often clogged nozzles; clean and align.
- Direct thermal needs heat-sensitive paper the right way up.
- Impact printers print multipart forms with a ribbon.
- Let fusers cool and recycle all consumables.
