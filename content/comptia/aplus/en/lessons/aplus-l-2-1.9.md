---
id: aplus-l-2-1.9
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.9]
lang: en
title: "Installing and upgrading operating systems"
summary: "How to plan and perform OS installations and upgrades: boot methods, clean install versus in-place upgrade, image deployment, partitioning, file system choice, drivers, and the checks before and after."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/deployment/windows-deployment-scenarios-and-tools
    title: "Windows deployment scenarios and tools (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["deployment"]
  - url: https://learn.microsoft.com/en-us/windows/whats-new/windows-11-requirements
    title: "Windows 11 requirements (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows 11"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/what-is-dism
    title: "What is DISM (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["dism"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A school needs 40 lab PCs moved from Windows 10 to Windows 11 over the half-term break. Twelve PCs fail the hardware check, eight have teacher data on them that must be kept, and the rest can be wiped. The IT technician also has a new Linux PC for the robotics club. You need to decide, PC by PC, whether to upgrade in place, clean install, or reimage, how to boot each installer, and what to check afterward.
:::

## What you need to know

### Before you install

- **Hardware compatibility**: check the OS requirements (for Windows 11: 64-bit compatible CPU on the supported list, 4 GB RAM, 64 GB storage, UEFI with Secure Boot capability, TPM 2.0, compatible graphics). The **PC Health Check** app or management tool reports reasons for failure.
- **Application and driver compatibility**: confirm that required apps and drivers work on the new OS.
- **Backups**: back up user data and, for upgrades, take an image if possible.
- **Licensing** and **activation**.
- **Power**: plug laptops in; upgrades can fail if the battery dies.

### Installation types

| Type | What happens | When to use |
|---|---|---|
| In-place upgrade | Installs the new version over the old, keeping apps, settings and files | Supported hardware, data to keep, same architecture |
| Clean install | Wipes the partition and installs fresh | Fresh start, malware cleanup, architecture change |
| Image deployment | Applies a prepared, standard image | Many identical PCs |
| Remote network installation | Boots from the network (PXE) and installs from a server | Labs and large rollouts |
| Recovery partition / reset | Reinstalls from the device's recovery image or "Reset this PC" | Return to a known good state |
| Repair installation | In-place reinstall of the same version | Fix damaged system files while keeping data |
| Zero-touch / provisioning | Device configures itself at first sign-in using cloud services | New corporate devices |

### Boot methods

Installers can boot from **USB flash drives**, **network (PXE)**, **internal recovery partitions**, **external drives**, **optical media** or mounted ISO files (for upgrades from within Windows). Change the boot order or use the one-time boot menu (often F12, F11 or Esc). Use UEFI boot mode with GPT disks.

### Partitioning and file systems

- **GPT** is the modern partition style, required for UEFI boot; **MBR** is legacy.
- Windows Setup creates the EFI system partition, the Microsoft reserved partition, the Windows partition and a recovery partition.
- Choose **NTFS** for Windows, **ext4** or **XFS** for Linux, **APFS** for macOS.
- Leave space for recovery partitions and do not delete them unless you have another recovery method.

### Drivers and updates

After installation, install chipset, storage, network and graphics drivers (Windows Update provides many), then all OS updates. For deployment, inject drivers into the image or use the vendor's driver packs. **DISM** services Windows images: adding drivers and updates offline.

### Upgrade considerations

- In-place upgrades keep apps, but carry over existing problems.
- Architecture changes (32-bit to 64-bit) need a clean install.
- Check disk space: feature upgrades need tens of gigabytes free.
- Rollback: Windows keeps the previous version for a limited time after an upgrade.

### Image preparation

A standard image is built on a reference PC or VM: install the OS, updates, common apps and settings, then **generalize** it with **Sysprep** (`sysprep /generalize /oobe /shutdown`), which removes machine-specific data such as the computer's security identifier, and capture it to a WIM file. Each deployed PC then gets a unique identity on first boot. Keep images small and generic, and apply department-specific apps through the management tool afterward, so a single image serves everyone and does not need rebuilding for every app change. Rebuild or service the image regularly with DISM so new PCs do not start months behind on updates.

### Separate compatibility, data and rollout risks

Treat the hardware check as a gate, not a suggestion. For a PC that fails Windows 11 requirements, record the reported reason and defer the upgrade until a supported replacement or approved plan is available. Do not rely on an undocumented bypass that could leave the device without expected support. For a supported PC with user data, verify the backup before starting an in-place upgrade. Confirm the user can sign in and open the required applications after the upgrade, then restore or reconnect shared resources. A successful setup screen alone does not prove that the user's work is ready.

For PCs with no user data, a standard image can reduce setup differences across the lab. Confirm that the image contains the needed drivers and updates, then check activation, management enrollment, policies, network access, and required apps on a sample device before applying it to the rest. Keep each deployment route tied to the device inventory so a technician does not accidentally wipe a machine assigned to retain teacher data.

When a rollout spans different hardware, group devices by the decision they need: supported in-place upgrade, data-preserving upgrade, image deployment, or defer and replace. Record device identity, selected method, result, and any remaining action. This gives the school a clear record for the next break and prevents repeated attempts on a device already known to be unsupported.

## How it works in practice

Plan for the school lab:

```text
12 PCs fail hardware check (no TPM 2.0, old CPU) -> stay on supported OS until replacement
                                                    budget approved; isolate if past support
 8 PCs with teacher data -> back up profiles to file server, in-place upgrade from
                            mounted ISO (setup.exe), verify apps afterward
20 lab PCs, no data     -> PXE boot, apply standard Windows 11 image with apps and drivers
Robotics Linux PC       -> USB installer, UEFI mode, ext4, enable updates
```

Enable TPM and Secure Boot in firmware first where supported hardware has them turned off; many "failures" are just disabled settings.

After each install, run a checklist:

```text
- Activation status: Settings > System > Activation
- Device Manager: no unknown devices
- Windows Update: fully patched
- Join domain / enroll in MDM; policies applied (gpresult /r)
- BitLocker on; recovery key escrowed
- Required apps open; printers and network drives available
- Restore user data and test with the user
```

### Handling upgrade failures

If an upgrade rolls back, Windows records the reason in setup logs (`C:\$WINDOWS.~BT\Sources\Panther`) and the update history shows an error code. Common causes are incompatible drivers, security software that blocks setup, too little disk space and external devices connected during setup. Disconnect unnecessary peripherals, uninstall or update problem drivers, free space and try again. If repeated attempts fail, back up data and perform a clean install.

Keep a record of which PCs were upgraded, imaged or deferred, and the reason for each, so the replacement budget and the remaining work are clear to the school's management after half-term.

Share that list with the head teacher together with the dates each remaining PC will be replaced.

```oca-lab
{
  "id": "aplus-l-2-1-9-school-os-deployment-branch",
  "type": "branch",
  "title": "Choose the school PC deployment path",
  "prompt": "Route each group according to hardware support and data-retention requirements.",
  "start": "hardware",
  "nodes": {
    "hardware": {
      "prompt": "Twelve PCs fail the Windows 11 hardware check because they lack TPM 2.0 or have an unsupported CPU. What should the technician do?",
      "choices": [
        {
          "label": "Record the failure reason, defer those PCs on a supported OS, and plan replacement; isolate any device that is already past support according to policy.",
          "next": "data",
          "verdict": "best",
          "outcome": "Unsupported hardware is tracked instead of forced through setup",
          "explain": "The check identifies a support gap. Keep the decision visible and do not assume an installation workaround will provide a supported system or future updates."
        },
        {
          "label": "Use an undocumented bypass to upgrade all twelve and mark the deployment complete if the desktop appears.",
          "verdict": "avoid",
          "outcome": "The support and readiness risks remain hidden",
          "explain": "A desktop appearing does not establish supported hardware, update eligibility, or a ready user environment. Record the failure and follow an approved replacement plan."
        }
      ]
    },
    "data": {
      "prompt": "Eight supported PCs contain teacher data; the remaining supported lab PCs have no user data. Which deployment plan protects the data and keeps the lab consistent?",
      "choices": [
        {
          "label": "Verify backups, use an in-place upgrade for the teacher PCs, and apply a tested standard image to the no-data lab PCs; verify drivers, activation, policy, apps, and user access.",
          "verdict": "best",
          "outcome": "Retention needs determine the installation method",
          "explain": "A verified backup protects retained data, while an image is efficient for equivalent no-data devices. Post-install checks confirm the system is usable, not just installed."
        },
        {
          "label": "Apply the clean image to every supported PC and restore teacher data later if someone reports that it is missing.",
          "verdict": "avoid",
          "outcome": "Known data-retention needs are ignored",
          "explain": "The inventory already identifies PCs whose teacher data must be kept. Confirm backups and select the method for each device before any operation that can erase data."
        }
      ]
    }
  },
  "trademark": "Illustrative operating system deployment exercise. Windows is a trademark of Microsoft Corporation. OpenCert Academy is not affiliated with or endorsed by Microsoft or CompTIA."
}
```

:::warning Common pitfalls
- **Skipping backups before an upgrade.** Most upgrades work, but not all.
- **Installing in legacy BIOS mode** on UEFI hardware; Secure Boot and modern features fail.
- **Deleting the recovery partition** to save space.
- **Forgetting drivers in the image.** Network drivers especially, or the PC cannot reach updates.
- **Upgrading PCs that fail requirements** through workarounds. They may not get updates and are unsupported.
:::

:::predict A supported lab PC rolls back an in-place upgrade. Setup logs under `C:\$WINDOWS.~BT\Sources\Panther` identify an incompatible storage driver. The user's backup is verified. Should you immediately wipe the PC and apply the standard image?
Not as the first response. Preserve the supported data path, review the driver result, and update or remove the incompatible driver according to the device and vendor guidance. Disconnect unnecessary peripherals, retry the upgrade, and verify the OS, applications, and user data afterward. If the upgrade continues to fail, use the documented clean-install route only after confirming the backup and the device's assigned deployment path.
:::

:::exam-lens Exam focus
- Choose between clean install, in-place upgrade, image deployment, network install, recovery partition, repair install and zero-touch provisioning.
- Select boot methods and partition styles (GPT/MBR) and file systems.
- Check hardware, application and driver compatibility, backups and licensing before installing.
- Perform post-installation checks.
:::

## Summary

- Check requirements and back up first.
- In-place upgrades keep data; clean installs start fresh; images scale.
- Boot in UEFI mode with GPT for modern Windows.
- Install drivers and updates, then verify activation, policies and apps.
- Read setup logs when an upgrade rolls back.
