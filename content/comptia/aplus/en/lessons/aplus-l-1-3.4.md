---
id: aplus-l-1-3.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-3.4]
lang: en
title: "Motherboards, CPUs and expansion cards: choosing and installing them"
summary: "How motherboard form factors, sockets, chipsets and expansion slots fit together, how to install a CPU with cooling, how to add expansion cards, and which firmware settings (UEFI, Secure Boot, TPM, virtualization) a technician configures."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-hardware/design/device-experiences/oem-uefi
    title: "UEFI firmware requirements (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["uefi"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/design/device-experiences/oem-secure-boot
    title: "Secure Boot (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["secure boot"]
  - url: https://learn.microsoft.com/en-us/windows/security/hardware-security/tpm/trusted-platform-module-overview
    title: "Trusted Platform Module overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["trusted platform module"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A design studio wants to rebuild two older desktops for a 3D rendering project. The plan is a new motherboard, CPU, cooler and a graphics card in each existing case, keeping the power supply and drives. On the first test boot, Windows 11 setup says the PC does not meet requirements, and the virtualization software reports that hardware virtualization is off. You need to check that the parts fit together, install them correctly and set the right firmware options.
:::

## What you need to know

### Motherboard form factors

| Form factor | Size | Typical use |
|---|---|---|
| ATX | 305 x 244 mm | Full desktops, most expansion slots |
| microATX (mATX) | Up to 244 x 244 mm | Smaller desktops, fewer slots |
| Mini-ITX | 170 x 170 mm | Small form factor PCs, one expansion slot |

The case must support the board's form factor (standoff positions and I/O shield). An ATX board will not fit a Mini-ITX case.

### Sockets, CPUs and chipsets

The **CPU socket** must match the processor. Intel uses **LGA** sockets (pins in the socket); AMD desktop CPUs now also use LGA (AM5), while older AMD CPUs used **PGA** (pins on the CPU). The **chipset** determines features such as the number of USB ports, PCIe lanes and overclocking support. Check the motherboard's CPU support list; a BIOS update may be needed for newer CPUs.

CPU features to know:
- **Cores and threads**: more cores help multitasking and rendering. **Simultaneous multithreading** (Hyper-Threading on Intel) runs two threads per core.
- **Clock speed** and **cache**.
- **Virtualization support**: Intel VT-x, AMD-V (SVM). Must be enabled in firmware for hypervisors.
- **Integrated graphics**: some CPUs include a GPU.
- **Architecture**: **x86-64** for most PCs; **ARM** in phones, tablets, many laptops and Apple silicon Macs.

### Expansion slots and cards

**PCI Express (PCIe)** slots come in x1, x4, x8 and x16 lengths; graphics cards use x16. PCIe generations (3.0, 4.0, 5.0) double bandwidth each time and are backward compatible. Common cards: graphics (GPU), network (10 GbE, Wi-Fi), storage controllers, capture cards, sound cards and NVMe adapters. High-end GPUs need supplementary **PCIe power** connectors from the PSU (6-pin, 8-pin or 12V-2x6).

### Cooling

CPUs need a **heat sink** and **fan**, or a **liquid cooler** (pump, radiator, fans). A thin layer of **thermal paste** fills gaps between the CPU and cooler; many coolers come with it pre-applied. Case fans move air front to back and bottom to top. Poor cooling causes **thermal throttling** and shutdowns.

### Firmware: BIOS and UEFI

**UEFI** has replaced legacy BIOS. Settings a technician changes:

- **Boot order** and **boot mode** (UEFI rather than legacy/CSM).
- **Secure Boot**: only trusted, signed boot loaders run.
- **TPM** (Trusted Platform Module): a security chip, often built into the CPU as firmware TPM (Intel PTT, AMD fTPM). Windows 11 requires TPM 2.0 and UEFI with Secure Boot capability.
- **Virtualization**: VT-x/AMD-V and IOMMU (VT-d/AMD-Vi).
- **Firmware passwords**, fan curves, XMP/EXPO memory profiles, and **USB permissions**.
- **Firmware updates**: flash only with stable power and the exact board's file.

### Other motherboard parts

- **Headers** for front-panel buttons and LEDs, USB, audio and fans.
- **CMOS battery** (CR2032) keeps the real-time clock and some settings. A dead battery causes wrong time and lost settings.
- **Power connectors**: 24-pin ATX main power and 4+4 or 8-pin CPU power.

## How it works in practice

Build steps for each studio PC:

```text
1. Confirm compatibility: case supports ATX; PSU wattage covers CPU + GPU; PSU has the GPU power cables
2. ESD strap, board on a grounded ESD mat
3. Install CPU: lift socket lever, align triangle marker, lower gently, close lever
4. Install memory and M.2 SSD on the board before mounting it
5. Mount cooler (check paste), connect CPU fan to CPU_FAN header
6. Fit I/O shield and standoffs, mount board, connect 24-pin and 8-pin CPU power
7. Connect front-panel headers per the manual
8. Install GPU in the top x16 slot, connect PCIe power cables
9. First boot into firmware setup
```

In UEFI setup, change:

```text
Boot mode:            UEFI (CSM disabled)
Secure Boot:          Enabled
TPM / PTT / fTPM:     Enabled
Intel VT-x / AMD SVM: Enabled
XMP/EXPO:             Profile 1 (after confirming stability)
```

In Windows, confirm with `tpm.msc` (TPM status) and **System Information** (`msinfo32`), which shows BIOS mode UEFI, Secure Boot state On and virtualization support. Task Manager's Performance tab shows "Virtualization: Enabled".

### Diagnose a failed first boot

Treat the two studio symptoms as separate checks. The Windows setup message concerns platform requirements. Record the exact message and inspect the firmware state for UEFI boot mode, Secure Boot capability and state, and TPM availability. In Windows, `msinfo32` provides the BIOS mode and Secure Boot state; `tpm.msc` reports TPM status. If the system was installed in legacy mode, changing firmware settings without checking the current boot configuration can make the installed operating system unbootable. Plan the transition, back up important data, and follow the supported Windows procedure instead of toggling settings at random.

For the virtualization symptom, check Task Manager's virtualization status and the firmware setting for Intel VT-x or AMD SVM. If enabled but still unavailable, record the application message and check the CPU model and board support list before changing hardware. A familiar CPU family name does not prove that the exact board firmware supports it.

When a PC does not POST after a swap, check documented board LEDs or beep codes, fan behavior, display output and access to firmware setup. Power down before reseating a suspected item. Check the 24-pin and CPU power connectors independently; a seated GPU may still lack auxiliary power. Before using motherboard video output, determine whether the CPU has integrated graphics.

Before assembly, match the CPU and support list, memory, case size, cooler mount, card clearance and PSU connectors. Support can depend on firmware revision. Install the CPU by its marker without force, follow cooler instructions and connect the fan to the documented header. Check temperatures under load after the system is stable.

:::predict Setup reports `TPM not detected`; `tpm.msc` says no compatible TPM is available. The board manual lists firmware TPM, and the firmware page shows it disabled. Which evidence points to the next check?
The disabled firmware TPM setting is the direct lead. Confirm the exact board and firmware instructions, enable the documented firmware TPM option, save, and recheck in Windows. The message does not by itself establish that a physical TPM module must be purchased.
:::

### Choosing a GPU and checking power

Rendering and AI workloads benefit from a discrete GPU with enough **video memory (VRAM)**. Before ordering, check the card's length against the case, its slot width (many take two or three slots), and its recommended PSU wattage. Add the CPU's power draw, the GPU's, and about 100 W for the rest of the system, then leave headroom of 20 to 30 percent. If the existing PSU falls short or lacks the right connectors, replace it rather than using adapters.

### After the build

Install the chipset, graphics and network drivers from the motherboard and GPU vendors, then run Windows Update. Check temperatures under load with the vendor utility or a monitoring tool: a CPU that reaches its thermal limit in a few minutes points to a cooler that is not seated well or a fan connected to the wrong header. Record the BIOS version, parts and serial numbers in the asset system, and save a photo of the cable layout for the next technician who opens the case.

:::warning Common pitfalls
- **CPU and socket mismatch**, or a board that needs a BIOS update before it supports the new CPU.
- **Bent socket pins.** Handle LGA sockets carefully and keep the protective cover until installing.
- **Forgetting the 8-pin CPU power.** The board will not POST.
- **Too much or no thermal paste.** Both cause overheating.
- **Leaving legacy/CSM mode on.** Secure Boot and Windows 11 checks fail.
- **Virtualization disabled in firmware.** Hypervisors report no hardware support.
:::

:::exam-lens Exam focus
- Identify motherboard form factors, sockets, chipsets, slots and connectors.
- Choose a CPU by socket, cores, architecture (x86-64 or ARM) and virtualization support.
- Install expansion cards and confirm power requirements.
- Configure firmware: boot options, UEFI, Secure Boot, TPM, virtualization, passwords and updates.
- Explain cooling options and the role of thermal paste.
:::

## Summary

- Board form factor must match the case; socket must match the CPU.
- PCIe slots are backward compatible; GPUs may need extra power.
- Cooling with correct thermal paste prevents throttling.
- UEFI settings control Secure Boot, TPM and virtualization, all needed for Windows 11 and hypervisors.
- Verify with `msinfo32`, `tpm.msc` and Task Manager.
