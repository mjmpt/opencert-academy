---
id: aplus-l-1-4.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-4.2]
lang: en
title: "Client-side virtualization: hypervisors, VM requirements and sandboxes"
summary: "Why technicians run virtual machines on desktops, how type 1 and type 2 hypervisors differ, what hardware and firmware a VM host needs, how containers and sandboxes compare, and how to keep VMs secure."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/virtualization/hyper-v-on-windows/about/
    title: "Introduction to Hyper-V on Windows (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["hyper-v"]
  - url: https://learn.microsoft.com/en-us/windows/security/application-security/application-isolation/windows-sandbox/windows-sandbox-overview
    title: "Windows Sandbox (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows sandbox"]
  - url: https://csrc.nist.gov/pubs/sp/800/125/final
    title: "NIST SP 800-125 Guide to Security for Full Virtualization Technologies"
    checked: 2026-11-24
    expect: ["virtualization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A help desk team wants to test a new application on Windows 10, Windows 11 and Ubuntu before rolling it out, without needing three physical PCs. A developer needs an old version of a database tool that only runs on an outdated OS. And the security team asks for a safe way to open suspicious email attachments. All three needs can be met with client-side virtualization, if the host hardware and settings are right.
:::

## What you need to know

### What virtualization does

Virtualization runs several **virtual machines (VMs)**, each with its own operating system, on one physical computer. The **hypervisor** shares the CPU, memory, storage and network between them. Uses on the client side:

- **Testing and development**: try software and updates on different OSs.
- **Legacy software**: run applications that need an old OS, isolated from the network where possible.
- **Training labs**: build and reset lab environments quickly with snapshots.
- **Sandboxing**: open untrusted files or sites in an isolated environment.
- **Cross-platform needs**: run Linux tools on Windows or Windows on another OS.

### Hypervisor types

| Type | Runs on | Examples of use | Notes |
|---|---|---|---|
| Type 1 (bare metal) | Directly on hardware | Servers, data centers; Hyper-V's architecture | Better performance and isolation |
| Type 2 (hosted) | On top of a host OS | Desktop VM apps | Easy to install; host OS overhead |

Microsoft Hyper-V on Windows Pro and Enterprise uses a type 1 architecture even though you enable it as a Windows feature.

### Host requirements

- **CPU with hardware virtualization**: Intel VT-x or AMD-V, enabled in UEFI. Second-level address translation (SLAT) is needed by Hyper-V.
- **Enough RAM**: the host's needs plus each running VM's allocation. 16 GB is a practical minimum for one or two VMs; more for several.
- **Storage**: SSD space for virtual disks; each VM may need 20 to 60 GB or more.
- **Network**: virtual switches connect VMs. Common modes are **external/bridged** (VM appears on the physical network), **NAT** (VM shares the host's address) and **internal or host-only** (VMs talk only to the host or each other).
- **OS edition**: Hyper-V requires Windows Pro, Enterprise or Education.

### Containers and sandboxes

- **Containers** package an application with its dependencies and share the host's kernel. They start fast and use less memory than VMs, but provide weaker isolation than a full VM.
- **Windows Sandbox** is a lightweight, temporary desktop that starts clean every time and discards everything when closed. Good for opening suspicious files.

### Security for VMs

A VM is a full computer. It needs **patches**, **antivirus** and **backups** like a physical one. Additional points:

- **Snapshots** (checkpoints) capture a VM's state for quick rollback. They are not backups and grow over time.
- **VM escape** is an attack where code breaks out of a VM into the hypervisor; keep hypervisors updated.
- **VM sprawl**: forgotten VMs miss patches. Keep an inventory.
- Isolate legacy VMs from the network or use internal/host-only switches.
- Licensing: each guest OS needs a valid license.

### Virtual hardware settings

Each VM has virtual hardware you configure. **Generation 2** Hyper-V VMs use UEFI firmware and support Secure Boot, while generation 1 VMs emulate a legacy BIOS for older guest OSs. A **virtual TPM** can be added so a Windows 11 guest meets its requirements and can use BitLocker. **Dynamic memory** lets the hypervisor give a VM more RAM when it needs it and take it back when idle. **Virtual disks** can be fixed size (all space allocated at creation, slightly faster) or dynamically expanding (grows as data is written, saves space). Integration services provide time sync, shutdown from the host and better drivers. When you no longer need a VM, delete its checkpoints and disks, not just its entry in the manager, so disk space is actually freed.

## How it works in practice

Enable Hyper-V on a Windows 11 Pro test PC:

```text
1. Firmware setup: enable Intel VT-x (or AMD SVM); save and reboot
2. Check: Task Manager > Performance > CPU shows "Virtualization: Enabled"
3. PowerShell (admin):
   PS> Enable-WindowsOptionalFeature -Online -FeatureName Microsoft-Hyper-V -All
4. Reboot, open Hyper-V Manager
5. Create a virtual switch: External, bound to the Ethernet adapter
6. New VM: Generation 2, 4 GB RAM (dynamic), 60 GB virtual disk, attach ISO
7. Install the guest OS; take a checkpoint named "clean install"
```

For suspicious attachments, enable Windows Sandbox:

```text
PS> Enable-WindowsOptionalFeature -Online -FeatureName "Containers-DisposableClientVM"
```

Then start **Windows Sandbox** from the Start menu, copy the file in, open it, and close the sandbox to discard everything.

For the developer's legacy tool, create a VM on an **internal** virtual switch with no internet access, restore it from a checkpoint after each use, and record the reason and owner in the asset list.

### Performance tips

If VMs run slowly, check host RAM (VMs paging to disk is very slow), host disk type (SSD strongly preferred), and the number of virtual CPUs (giving a VM more vCPUs than it needs can slow scheduling). Install the guest integration services or tools so the VM gets proper drivers for display, network and time sync.

Keep a short record for each VM: its purpose, owner, guest OS and version, network mode, last patch date and whether it holds any sensitive data. Review the list every quarter, and shut down or delete VMs that nobody claims. This simple habit prevents most VM sprawl problems on technician and developer PCs.

Store ISO files and VM templates in one known folder so the team builds new VMs from the same approved sources.

### Diagnose the host before changing the VM

When a VM will not start, separate a host problem from a guest operating system problem. If Task Manager reports that virtualization is disabled, check the device's firmware settings for Intel VT-x or AMD-V before reinstalling the guest. If Hyper-V is unavailable, confirm the Windows edition and the required firmware support. A guest operating system cannot correct a host setting that prevents the hypervisor from starting.

For a VM that starts but responds slowly, inspect host memory use, disk activity, storage type, and assigned virtual CPUs. The host and all running VMs share physical resources. More virtual CPUs do not guarantee better performance; an oversized allocation can make scheduling harder. If the host is paging to disk, reduce concurrent workload or review the VM allocation rather than assuming the guest application is defective. Check whether integration services or guest tools are installed when display, network, or time behavior is poor.

Choose the network mode from the task. An external or bridged switch puts the VM on the physical network, which can be appropriate for a required network test but exposes the guest to that network. An internal or host-only switch limits communication to the host and other VMs. Use that isolation for legacy software when external access is not required. A checkpoint helps return a VM to an earlier state, but it remains dependent on the VM's disks and is not an independent recovery copy. Keep a separate backup when the data must be recoverable.

:::warning Common pitfalls
- **Virtualization disabled in firmware.** The hypervisor will not start or VMs fail with an error.
- **Too little RAM on the host.** Host and VMs page to disk and become slow.
- **Treating snapshots as backups.** They depend on the original disk and are not a copy.
- **Bridging a legacy, unpatched VM onto the network.** Use an internal switch.
- **Forgetting guest licensing and patching.**
:::

:::predict A Windows 11 Pro test PC has a Hyper-V VM that used to work, but the VM now fails to start. Task Manager reports “Virtualization: Disabled” after a firmware reset. Should you reinstall the guest OS first?
No. The evidence points to the host firmware setting. Confirm the system's supported virtualization option, enable Intel VT-x or AMD-V in UEFI, save the change, and restart. Then verify that Task Manager reports virtualization as enabled and try the VM again. Reinstalling the guest would not repair a host setting that prevents the hypervisor from running.
:::

:::exam-lens Exam focus
- Explain the purpose of client-side virtualization: testing, legacy software, labs, sandboxing, cross-platform use.
- Compare type 1 and type 2 hypervisors.
- List host requirements: CPU virtualization support, RAM, storage, network and OS edition.
- Compare VMs, containers and sandboxes, and the security needs of each.
:::

## Summary

- Hypervisors run several VMs on one computer.
- Type 1 runs on hardware; type 2 runs on a host OS.
- Enable VT-x or AMD-V in firmware and plan RAM and storage.
- Containers share the host kernel; sandboxes are disposable.
- Patch, protect and inventory VMs like physical machines.
