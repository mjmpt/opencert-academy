---
id: aplus-l-1-5.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-5.2]
lang: en
title: "Troubleshooting motherboards, RAM, CPU and power"
summary: "How to diagnose PCs that will not power on, fail POST, overheat, reboot or show blue screens, using beep and LED codes, POST cards, temperature checks, memory tests and substitution."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/stop-error-or-blue-screen-error-troubleshooting
    title: "Advanced troubleshooting for stop or blue screen errors (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["stop error"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/drivers/debugger/bug-check-code-reference2
    title: "Bug check code reference (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["bug check"]
  - url: https://csrc.nist.gov/glossary/term/uninterruptible_power_supply
    title: "Uninterruptible power supply (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["uninterruptible power supply"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Three PCs come to the bench in one morning. The first shows no lights and no fans. The second powers on, its fans spin at full speed, but the screen stays black and the board emits three long beeps. The third boots into Windows but restarts several times a day with a blue screen, and it feels hot near the exhaust. Each needs a different diagnostic path through power, memory, CPU and motherboard faults.
:::

## What you need to know

### Power-on and POST

When you press the power button, the PSU starts and signals "power good" to the motherboard. The firmware runs the **power-on self-test (POST)**, which checks the CPU, memory, graphics and key devices before loading the boot loader. If POST fails, the firmware reports it through:

- **Beep codes**: patterns of short and long beeps from a speaker.
- **Diagnostic LEDs**: on many boards, small LEDs labeled CPU, DRAM, VGA and BOOT light up at the failing stage.
- **POST code displays**: a two-digit hexadecimal code on the board.
- **POST cards**: plug-in or USB cards that show codes on boards without a display.

Codes differ by firmware vendor, so always look them up in the board's manual.

### Common symptoms and likely causes

| Symptom | Likely causes |
|---|---|
| No power, no fans, no lights | Outlet or power strip, PSU switch, power cable, PSU, front-panel button connection |
| Fans spin, no display, no beeps | Missing CPU power cable, CPU or board fault, memory not seated |
| Beep or LED code for memory | RAM not seated, wrong slot, faulty module |
| Shuts down after a few minutes | Overheating: cooler not seated, dead CPU fan, dried thermal paste, blocked vents |
| Random reboots or blue screens | Overheating, faulty RAM, failing PSU, driver problems |
| Wrong time and date, settings reset | Dead CMOS battery |
| Burning smell, swollen capacitors | Failed component: power off and replace |
| Grinding or loud fan noise | Failing fan bearing |

### Overheating

CPUs throttle when hot and shut down at their thermal limit. Check temperatures in firmware or with monitoring software. Causes are dust-clogged heat sinks and filters, failed fans, a cooler not seated properly, and old or missing thermal paste. Laptops are especially prone because of small fans and vents. Clean with compressed air (hold fans so they do not overspin), replace failed fans and reapply thermal paste.

### Memory faults

Faulty RAM causes POST failure, blue screens with memory-related stop codes, application crashes and corrupted files. Test with **Windows Memory Diagnostic** (`mdsched.exe`) or the vendor's tool, or remove modules and test one at a time. Disable memory overclocking profiles (XMP/EXPO) when diagnosing instability.

### Blue screens

A **stop error** (blue screen) shows a stop code such as `MEMORY_MANAGEMENT`, `IRQL_NOT_LESS_OR_EQUAL` or `WHEA_UNCORRECTABLE_ERROR`. Microsoft's bug check code reference explains each code. Memory dump files in `C:\Windows\Minidump` help identify the driver or component involved. Hardware-related codes (WHEA) often point to CPU, memory or power problems.

### Substitution

The fastest bench test is often **substitution with known-good parts**: a known-good PSU, a single known-good memory module, a different outlet. Strip the system to the minimum (board, CPU with cooler, one RAM module, PSU) and add parts back until the fault returns.

### Laptop-specific checks

Laptops add their own power path: the AC adapter, the DC jack or USB-C port, the charging circuit and the battery. If a laptop will not power on, try it with the adapter only and the battery disconnected (where removable), then with the battery only. A charging light that does not come on points to the adapter or port. Many laptops have a pinhole or key combination to perform an **embedded controller reset** that clears a stuck power state.

## How it works in practice

**PC 1: no power.**

```text
- Test the outlet with another device; bypass the power strip
- Check PSU switch is on (I), cable firmly seated
- Check front-panel power switch header; short the two power pins briefly with a screwdriver
- Try a known-good PSU -> PC powers on: original PSU failed
```

**PC 2: three long beeps, no display.** The manual lists three long beeps as a memory error.

```text
- Power off, reseat both modules in the recommended slots (A2, B2)
- Still beeps -> test one module at a time
- Module 2 fails; module 1 boots -> replace module 2, run mdsched.exe overnight
```

**PC 3: blue screens and heat.**

```text
- Reliability Monitor (perfmon /rel) shows repeated "Windows stopped working" with
  stop code WHEA_UNCORRECTABLE_ERROR
- Firmware shows CPU at 98 C under load
- Inside: heat sink clogged with dust, CPU fan at low RPM
- Clean, replace fan, reapply thermal paste -> 70 C under load, no more crashes
```

Record temperatures before and after in the ticket.

### Checking event logs for power events

When a PC restarts without warning, Windows logs **Kernel-Power event 41** in the System log after the next boot. It says only that the shutdown was not clean, so look at what happened just before: was the system under load, was there a thermal warning, did a UPS log a power event? Combining the event log, temperature readings and the user's description usually narrows the cause to power, heat or a driver.

Whatever the cause, close the ticket with the evidence: the code you saw, the part you replaced, and the result of a load test or overnight memory test after the repair.

### Separate a symptom from a component

Treat the first visible clue as a direction for the next test, not as a verdict. A DRAM light that remains lit after a memory change makes memory or its seating worth checking. It does not prove that the module itself is defective. Reseat it with power disconnected, use the board manual for the supported slot, and compare modules one at a time. If the same module fails in more than one supported slot while another module starts the machine, the evidence is stronger for a bad module. If every module fails in one slot but works elsewhere, investigate the slot or board.

:::predict Given the evidence above, which observation most strongly supports replacing the second RAM module: the three-beep pattern alone, or the repeatable result that module two fails while module one boots in the same supported slot?
The repeatable comparison supports the replacement. The beep pattern identifies a memory-related POST failure, but it does not name a particular module. Testing each module under the same slot and configuration narrows the cause. Record the board's documented beep meaning and the individual test results before replacing parts.
:::

After the repair, repeat the condition that exposed the fault. A machine that boots once after reseating memory has not yet demonstrated stable operation. Run the planned diagnostic or workload and compare before and after evidence.

:::warning Common pitfalls
- **Ignoring the codes.** Beeps and LEDs point straight at the failing area.
- **Replacing the motherboard first.** It is the most expensive and slowest part to swap; test PSU and memory first.
- **Blowing compressed air without holding the fan.** An overspinning fan can generate current or break.
- **Forgetting the CMOS battery** when the clock resets and settings are lost.
- **Running a PC with swollen capacitors or a burning smell.** Stop and replace the part.
:::

:::exam-lens Exam focus
- Diagnose no power, no POST, beeps, LED codes and POST card codes.
- Identify overheating, failing fans, bad RAM, failing PSU and dead CMOS battery from symptoms.
- Use memory diagnostics and stop codes to find causes of blue screens.
- Apply substitution with known-good parts.
:::

## Summary

- POST failures are reported by beeps, LEDs and codes; look them up in the manual.
- Overheating causes throttling, shutdowns and crashes; clean and reseat coolers.
- Test RAM one module at a time and with diagnostic tools.
- Stop codes and minidumps point to failing hardware or drivers.
- Substitute known-good parts before replacing the board.
