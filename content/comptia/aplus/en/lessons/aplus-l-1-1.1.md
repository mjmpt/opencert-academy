---
id: aplus-l-1-1.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-1.1]
lang: en
title: "Laptop hardware: replacing and upgrading components safely"
summary: "How to swap batteries, memory, storage, keyboards and wireless cards in laptops, how to plan the work, and which parts are field-replaceable on modern thin designs."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/a/core-1-v15/
    title: "CompTIA A+ Core 1 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1201"]
  - url: https://learn.microsoft.com/en-us/windows/whats-new/windows-11-requirements
    title: "Windows 11 requirements (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows 11"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/design/device-experiences/powercfg-command-line-options
    title: "Powercfg command-line options (Microsoft Learn)"
    checked: 2026-12-26
    expect: ["batteryreport"]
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
A ticket arrives from the sales team: "Laptop is slow and the battery lasts 40 minutes." The device is a three-year-old 14-inch business laptop with 8 GB of RAM and a 256 GB NVMe drive that is 95 percent full. The manager wants it fixed before a trade show on Friday, and asks whether you can "just upgrade it" instead of ordering a new one. You need to decide which parts can be replaced, in what order to work, and what to check before you open the case.
:::

## What you need to know

### Plan before you open the case

Laptops are dense and easy to damage. Before any repair, confirm the exact model and look up the vendor service manual. It lists which parts are customer-replaceable units (CRUs), which are field-replaceable units (FRUs) that need a technician, and which are soldered to the board. Many thin laptops have soldered memory and a battery glued to the palm rest, so the right answer may be "replace the storage only". Record the serial number and warranty status: opening a device can void some warranties, and the vendor may replace a worn battery for free.

Back up the user's data first, even for a memory upgrade. A slip of the screwdriver can damage the drive or the board.

### Electrostatic discharge and power

Static from your body can destroy components without any visible spark. Use an antistatic wrist strap connected to a ground point, work on an antistatic mat, and keep parts in their antistatic bags until you fit them. Shut the laptop down fully (not sleep), unplug the charger and, where the manual says so, disconnect the internal battery connector before touching the board. Some models have a "battery disconnect" option in firmware setup for this purpose.

### Batteries

Laptop batteries are lithium-ion packs that lose capacity over charge cycles. Signs of wear are short runtime, sudden shutdowns at 20 to 30 percent, and a swollen pack that lifts the touchpad or the bottom cover. A swollen battery is a safety issue: stop using the device and do not puncture, bend, or charge the pack. Follow the manufacturer's and local hazardous-battery handling instructions for isolation and disposal. Always use the vendor's replacement part, because pack voltage, connector and firmware communication differ between models.

Many current laptops charge through USB-C using **USB Power Delivery (USB PD)**. The charger and laptop negotiate voltage and current. A low-wattage phone charger may keep the laptop alive but not charge it under load, which users report as "battery not charging".

### Memory

Laptop memory uses the small **SODIMM** form factor, or in newer thin designs **LPDDR** memory soldered to the board or a compact **CAMM** module. Before buying, check the memory type (DDR4 or DDR5), the number of slots, the maximum supported capacity and whether a slot is already in use. Installing a matched pair gives dual-channel performance. Windows 11 lists 4 GB as a minimum requirement, but the right capacity for a business device depends on its applications and workload. Check current memory pressure before recommending an upgrade.

### Storage

Modern laptops use **M.2** solid state drives. M.2 is a form factor; the drive may use the NVMe protocol over PCIe or the older SATA protocol, and some slots support only one of them. Check the key notch (M key or B+M key) and length code, such as 2280 (22 mm wide, 80 mm long). Older laptops have 2.5-inch SATA bays. When you replace the system drive, either clone the old drive or reinstall the OS and restore data.

### Other components

- **Keyboard and touchpad**: often part of the top case on thin models, so a "keyboard replacement" may mean replacing the whole palm rest assembly.
- **Wireless card**: an M.2 2230 card with antenna leads. Mark which lead goes to which terminal (often main and aux) before removing it.
- **Biometrics**: fingerprint readers and IR cameras for Windows Hello connect with small ribbon cables that tear easily.
- **Near-field communication (NFC)** and smart card readers appear on business models and need drivers after replacement.

### Comparison: what is usually replaceable

| Component | Typical thin laptop | Typical business or gaming laptop |
|---|---|---|
| Battery | Internal, screwed or glued | Internal, screwed, sometimes external |
| Memory | Soldered LPDDR | One or two SODIMM slots |
| Storage | One M.2 slot | One or two M.2 slots, sometimes a 2.5-inch bay |
| Wireless card | Often soldered | M.2 2230 card |
| Keyboard | Part of top case | Separate part on some models |

### Read the evidence before choosing a part

The sales ticket contains at least two symptoms, and they may have separate causes. A 40-minute runtime is consistent with a worn battery, but the report and the physical condition should guide the next step. A nearly full SSD can contribute to update failures or leave little room for working files, but it does not prove that the drive is failing. Ask when the slowdown occurs, check free space, and inspect Task Manager for sustained CPU, memory, or disk activity before proposing a second upgrade. Keep those observations in the ticket so the user can see which change addressed each complaint.

Battery capacity is not the same as an exact remaining-runtime forecast. Full-charge capacity varies with temperature, recent charging, age, firmware reporting, and workload. Use the report as one piece of evidence. Compare its readings with the vendor's diagnostics or warranty criteria when available. If the device is under warranty, pause before opening it and follow the vendor's service process. A repair that looks simple can affect coverage or require an approved part.

For memory, identify the installed and maximum supported configuration in the service manual or system information before ordering. Mixed module sizes may work on some systems, but that does not make every combination supported or optimal. Do not promise a performance gain from a memory upgrade until the user's workload and current memory pressure support it. For storage, check the exact M.2 length, protocol, slot support, and boot configuration. A drive that physically fits can still be incompatible with a model's supported interface.

### Return the laptop to service safely

Keep the original drive until the replacement system boots, the user confirms required files are present, and the agreed checks pass. If the disk is encrypted, confirm the recovery key is available before changing firmware settings or replacing a board. Do not copy recovery keys into ordinary ticket notes. Record where the approved recovery process stores them, and limit access to staff who need it.

After reassembly, inspect the case seam, keyboard, touchpad, wireless connection, and charging behavior. Check the battery report again after the operating system has collected new readings, but do not claim a new battery is faulty from an immediate report alone. Update the asset record with the exact installed part numbers and warranty information. Dispose of batteries and electronic parts through the organization's approved recycling stream. If a pack is swollen or damaged, stop routine repair, avoid bending or puncturing it, and follow the manufacturer's and local hazardous-battery handling instructions.

## How it works in practice

For the sales laptop, the plan looks like this:

```text
1. Check warranty and service manual for model XYZ 14 Gen 3
   -> battery: CRU, memory: 1 SODIMM slot + 8 GB soldered, SSD: M.2 2280 NVMe
2. In Command Prompt, run a battery report and review the capacity readings:
   powercfg /batteryreport /output "%USERPROFILE%\battery.html"
   -> design capacity 57,000 mWh, full charge capacity 21,400 mWh (about 37.5 percent)
3. Back up user data to the file share
4. Shut down, unplug, disable internal battery in firmware setup
5. Wrist strap on; remove bottom cover screws (note two different lengths)
6. Replace battery, add 8 GB SODIMM (same DDR type and speed), replace SSD with 1 TB NVMe
7. Reassemble, boot, confirm 16 GB in Task Manager > Performance > Memory
8. Restore image or reinstall OS, then restore data
9. Re-run battery report and note the new full charge capacity in the ticket
```

The battery report is a built-in Windows tool that shows design capacity, current full charge capacity and recent usage. It gives you evidence for the ticket and for a warranty claim.

Document what you replaced, the part numbers and the old parts' disposal. Lithium batteries go to a battery recycling stream, not general waste.

```oca-lab
{
  "id": "aplus-l-1-1-1-battery-triage",
  "type": "branch",
  "title": "Triage the laptop upgrade request",
  "prompt": "Use the ticket evidence to choose a safe, evidence-based repair plan.",
  "start": "battery",
  "nodes": {
    "battery": {
      "prompt": "The laptop lasts about 40 minutes. The report shows 57,000 mWh design capacity and 21,400 mWh full-charge capacity. The case is flat. What should the technician do next?",
      "choices": [
        {
          "label": "Record the readings, check the exact model's service and warranty guidance, then plan a supported battery replacement if the vendor criteria and user approval support it.",
          "next": "storage",
          "verdict": "best",
          "outcome": "Battery evidence is handled with model-specific checks",
          "explain": "The report shows a large capacity reduction, but it does not replace the model's service instructions or warranty criteria. Checking those before opening the case avoids an unsupported or unnecessary repair."
        },
        {
          "label": "Treat the report as proof that any same-size battery is compatible and replace it immediately without checking the manual.",
          "verdict": "avoid",
          "outcome": "Compatibility and service requirements are skipped",
          "explain": "Battery voltage, connector, fit, firmware communication, and approved part numbers can vary by model. The report is useful evidence, not a substitute for checking the exact device."
        }
      ]
    },
    "storage": {
      "prompt": "The user also reports slow performance, and the 256 GB SSD is 95% full. Which follow-up separates the storage symptom from the battery fault?",
      "choices": [
        {
          "label": "Back up the user's files, check available space and the workload's disk activity, then decide whether cleanup or a supported larger drive is justified.",
          "verdict": "best",
          "outcome": "The second symptom gets its own evidence",
          "explain": "Low free space can constrain updates and working files, but the percentage alone does not establish a failing drive or prove that replacement is required. Protect the data and inspect the actual workload first."
        },
        {
          "label": "Replace the SSD and memory together because a short battery runtime proves both components are failing.",
          "verdict": "avoid",
          "outcome": "Unrelated symptoms are treated as one diagnosis",
          "explain": "Battery capacity does not diagnose memory or drive health. Separate the runtime complaint from the slowdown and upgrade only parts supported by the model information and observed evidence."
        }
      ]
    }
  },
  "trademark": "Illustrative troubleshooting exercise. Windows is a trademark of Microsoft Corporation. OpenCert Academy is not affiliated with or endorsed by Microsoft."
}
```


:::warning Common pitfalls
- **Buying memory before checking the board.** A DDR5 module will not fit a DDR4 slot, and some laptops have no slot at all. Check the service manual first.
- **Using a magnetic screwdriver near the drive or loose screws in the case.** A loose screw can short the board. Use a parts tray and a screw map.
- **Pulling ribbon cables straight out.** Most use a small locking flap (ZIF connector) that must be lifted first.
- **Mixing up antenna leads.** Swapped or loose leads give weak Wi-Fi that looks like a router problem.
- **Ignoring a swollen battery.** Stop routine use and follow the manufacturer and local hazardous-battery handling process before disposal.
- **Forgetting BitLocker.** Replacing the board or changing firmware settings can trigger a BitLocker recovery prompt. Have the recovery key ready before you start.
:::

:::predict The report gives 57,000 mWh design capacity and 21,400 mWh full-charge capacity. The case is flat, and the SSD is 95% full. What does the battery evidence support, and what should you verify before ordering parts?
The report supports substantial battery capacity loss, about 37.5% of design capacity remaining, but it is not by itself a vendor warranty decision. Check the service manual, warranty or vendor diagnostics, and confirm the exact supported replacement battery. Treat the nearly full SSD as a separate performance and capacity concern: back up data and investigate free space and workload before deciding whether storage replacement is needed.
:::

:::exam-lens Exam focus
- Pick the right replacement part for a laptop: battery, SODIMM memory, M.2 or 2.5-inch storage, wireless card, keyboard.
- Know the safety steps: power off, unplug, disconnect the battery, use ESD protection.
- Recognize physical privacy and security parts such as biometric readers and NFC.
- Decide when a component is soldered and the right fix is a different part or a new device.
- Explain how USB-C Power Delivery charging works at a basic level and why a low-power charger causes problems.
:::

## Summary

- Check the model's service manual, warranty and BitLocker status before opening a laptop.
- Use ESD protection and remove power, including the internal battery, before working.
- Laptop memory is SODIMM or soldered LPDDR; storage is mostly M.2 (NVMe or SATA).
- Swollen batteries are a fire risk and must be removed and recycled.
- Use `powercfg /batteryreport` to document battery-capacity evidence.
- Record part numbers, changes and disposal in the ticket.
