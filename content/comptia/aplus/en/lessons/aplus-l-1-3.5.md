---
id: aplus-l-1-3.5
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-3.5]
lang: en
title: "Power supplies: choosing, installing and protecting PC power"
summary: "How to pick a power supply by wattage, connectors, form factor and efficiency, how to replace one safely, and how surge protectors and UPS units protect equipment."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/uninterruptible_power_supply
    title: "Uninterruptible power supply (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["uninterruptible power supply"]
  - url: https://www.usb.org/usb-charger-pd
    title: "USB Charger (USB Power Delivery), USB-IF"
    checked: 2026-11-24
    expect: ["power delivery"]
  - url: https://www.comptia.org/en-us/certifications/a/core-1-v15/
    title: "CompTIA A+ Core 1 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1201"]
  - url: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart
    title: "Troubleshooting Event ID 41 (Microsoft Learn)"
    checked: 2026-12-26
    expect: ["Event ID 41", "power supply"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A games studio's test PC shuts off without warning whenever a benchmark starts. It boots normally afterward, and event logs show "Kernel-Power 41: the system has rebooted without cleanly shutting down first". Last month the team installed a new, much faster graphics card in the same case, keeping the original 450 W power supply. Two desks away, a print server rebooted during a brief power flicker. You need to size and replace the power supply and recommend protection for the server.
:::

## What you need to know

### What the power supply does

A **power supply unit (PSU)** converts AC from the wall outlet into the DC voltages the components use: **+12 V** (CPU, GPU, drives' motors), **+5 V** and **+3.3 V** (logic, some drives and USB). Most modern components draw almost all their power from the +12 V rail. Desktop PSUs accept input voltages of roughly 100 to 240 V; older units had a manual 115/230 V switch that must match the local supply.

### Choosing a PSU

- **Wattage**: add the maximum draw of the CPU and GPU (from the vendor specifications), plus around 100 W for board, memory, drives and fans, then add 20 to 30 percent headroom. A GPU vendor's "recommended PSU" figure already includes the rest of the system.
- **Connectors**: 24-pin ATX main, 4+4 or 8-pin EPS CPU power, PCIe power (6-pin, 8-pin, or the newer 12V-2x6 high-power connector), SATA power and occasionally Molex.
- **Form factor**: ATX for most desktops, SFX for small form factor cases, and proprietary units in many business PCs from large vendors.
- **Efficiency**: 80 PLUS ratings (Bronze, Gold, Platinum, Titanium) indicate less energy wasted as heat.
- **Modular cables**: modular and semi-modular PSUs let you attach only the cables you need, which improves airflow.
- **Redundant PSUs**: servers often have two hot-swappable units, each able to run the system alone, connected to different power circuits.

### Signs of PSU trouble

| Symptom | Possible cause |
|---|---|
| Shutdown under load, normal at idle | PSU too small or failing |
| No power at all, no fans | Dead PSU, power switch off, bad cable |
| Burning smell, buzzing | Failing PSU: stop using it |
| Random reboots, USB devices dropping | Unstable voltages |
| Fans spin but no POST | Missing CPU power cable, board or PSU fault |

### Laptops and USB-C power

Laptops use external AC adapters rated in watts; many charge over **USB-C Power Delivery**, which negotiates voltage up to 20 V or more in newer revisions. A charger with too little wattage charges slowly or not at all under load.

### Protecting equipment

- **Surge protectors** absorb voltage spikes. They are rated in joules; replace them after a large surge or when the protection indicator goes out.
- **Line conditioners** smooth noise and minor voltage variations.
- **Uninterruptible power supplies (UPS)** provide battery power during outages and brownouts long enough to ride through short cuts or shut down cleanly. Types: **standby** (offline, switches to battery when power fails), **line-interactive** (regulates voltage without using the battery) and **online/double-conversion** (always runs from the inverter; best protection, used for servers).
- **Power distribution units (PDUs)** distribute power in racks, sometimes with monitoring.

Size a UPS in VA and watts above the load, and connect its USB or network port so the server shuts down automatically when the battery runs low.

### Electrical safety

Never open a PSU. Its capacitors can hold a dangerous charge after it is unplugged. Replace faulty units instead of repairing them. Unplug the PC and switch off the PSU before working inside the case.

### Brownouts, sags and power quality

Not every power problem is a full outage. A **sag** or **brownout** is a drop in voltage that can make PCs reboot or corrupt data being written to disk. A **spike** is a very short high-voltage event, often from lightning or switching equipment. Line-interactive and online UPS units correct sags without using the battery.

## How it works in practice

**Size the replacement for the studio PC:**

```text
CPU maximum power:            125 W
GPU board power:              320 W (vendor recommends a 750 W PSU)
Board, RAM, SSDs, fans:       ~100 W
Total estimate:               ~545 W
With 30 percent headroom:     ~710 W -> choose 750 to 850 W, 80 PLUS Gold,
                              with native 12V-2x6 or 2 x 8-pin PCIe cables
```

**Replace the PSU:**

```text
1. Shut down, switch PSU off, unplug the cord; press power button to drain
2. ESD strap on; photograph cable routing
3. Disconnect 24-pin, CPU 8-pin, PCIe, SATA power
4. Unscrew PSU from the case back, remove
5. Fit new PSU, fan facing the correct direction for the case's vent
6. Connect cables; use separate PCIe cables for each GPU input rather than one split cable
7. Power on, run the benchmark, watch temperatures and stability
```

Check the event log afterward: no new Kernel-Power 41 events during load means the fix worked.

**Protect the print server:** a line-interactive UPS sized for the server and its switch, with the shutdown agent installed and a test of the shutdown sequence. Record the UPS battery install date; batteries usually need replacing every few years.

### Diagnose the load-related shutdown

Kernel-Power 41 records that Windows did not shut down cleanly. It describes the restart outcome; by itself it does not identify a failed PSU. Here, the timing during a benchmark and the recent GPU change make power delivery a strong lead, but thermal shutdown, a loose connection or another fault can produce similar symptoms. Gather event time, workload, GPU model, PSU label, connectors and temperature evidence. Compare the GPU vendor recommendation with installed output and connectors; idle stability does not establish capacity under load.

Estimate the complete system load from component specifications. The example's 125 W CPU, 320 W GPU and approximately 100 W remainder total about 545 W. Thirty percent headroom brings the planning figure close to 710 W, and the GPU vendor's 750 W recommendation supports choosing a suitable 750 to 850 W unit. The vendor recommendation already accounts for the rest of the system. Verify the unit's form factor and native GPU connectors before ordering. Cable shape and wattage alone do not prove compatibility.

After replacement, use cables supplied or approved for that PSU model; modular cables are not universal at the PSU end. Confirm connectors are seated, boot normally, then repeat the failing workload while observing temperatures, stability and event records. One successful boot does not close a load-related fault.

For the print server, a surge protector limits spikes but provides no outage runtime. A configured and tested UPS can support orderly shutdown. Check load in VA and watts, include necessary network equipment, and test shutdown and recovery in a planned window. Keep the laser printer off computer UPS outlets because its fuser can impose a heavy load.

:::predict The PC stays on at idle and restarts as soon as the benchmark starts. Temperatures stay normal, the new GPU has two power sockets, and the PSU uses one split cable for both. The GPU vendor lists a higher PSU capacity than the installed unit. What should be checked first?
Compare the installed PSU's capacity and approved connector requirements with the GPU vendor's specification, then plan a correctly sized unit with the required native cabling. Normal temperatures make overheating less likely, while the power mismatch and shared split cable are direct evidence. Kernel-Power 41 remains a symptom record, not a component diagnosis.
:::

### Testing a PSU

A **PSU tester** plugs into the 24-pin and other connectors and shows whether each rail is within tolerance. A **multimeter** can check individual voltages. The simplest field test is substitution: try a known-good PSU. If the same workload now runs reliably, the original supply or its cabling becomes a likely cause. Keep the enclosure sealed. Follow the service procedure and leave electrical measurements to qualified staff.

:::warning Common pitfalls
- **Upgrading the GPU without checking the PSU.** Load-triggered shutdowns follow.
- **Using adapters to create missing PCIe connectors.** They can overload cables; get a PSU with the right connectors.
- **Opening a PSU to repair it.** Capacitors can hold a lethal charge.
- **Plugging a laser printer into a UPS.** The fuser's current draw can overload the UPS; use a surge protector instead.
- **Ignoring UPS battery age.** An old battery may fail during the first real outage.
:::

:::exam-lens Exam focus
- Choose a PSU by wattage, connectors, form factor, efficiency and input voltage.
- Recognize symptoms of an undersized or failing PSU.
- Replace a PSU safely and connect the right cables.
- Compare surge protectors, line conditioners and UPS types; know redundant PSUs.
:::

## Summary

- Size the PSU from CPU and GPU draw plus headroom.
- Match connectors: 24-pin, CPU 8-pin, PCIe and SATA power.
- Never open a PSU; replace it.
- Use surge protection for all equipment and a UPS for servers and network gear.
- Verify fixes with load tests and event logs.
