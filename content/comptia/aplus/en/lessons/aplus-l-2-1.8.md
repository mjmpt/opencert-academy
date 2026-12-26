---
id: aplus-l-2-1.8
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.8]
lang: en
title: "Common operating system types and their purposes"
summary: "How Windows, macOS, Linux, ChromeOS, iOS, iPadOS and Android differ, what file systems each uses, what vendor life cycles mean for support, and how to deal with compatibility between them."
origin: ai-draft
sources:
  - url: https://support.apple.com/guide/security/welcome/web
    title: "Apple Platform Security (Apple Support)"
    checked: 2026-11-24
    expect: ["security"]
  - url: https://source.android.com/docs/security/features/encryption
    title: "Android encryption (Android Open Source Project)"
    checked: 2026-11-24
    expect: ["encryption"]
  - url: https://documentation.ubuntu.com/server/how-to/software/package-management/
    title: "Package management (Ubuntu Server documentation)"
    checked: 2026-11-24
    expect: ["apt"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A charity's IT volunteer inherits a mixed estate: Windows desktops in the office, two MacBooks used by the design volunteer, Chromebooks in the community classroom, a Linux server running the website, and a mix of iPhones and Android phones. A new staff member asks why her USB stick formatted on the Mac cannot store a 6 GB video, and the board asks whether the old Windows 10 PCs and an Android tablet that "stopped getting updates" are a problem. You need a clear picture of each OS, its file systems and its support life cycle.
:::

## What you need to know

### Desktop and laptop operating systems

- **Windows**: the most common business desktop OS. Wide hardware and software support, domain and cloud management, NTFS file system.
- **macOS**: Apple's desktop OS, running only on Apple hardware. Strong in design and media work. Uses **APFS**. Managed with MDM.
- **Linux**: open-source kernel with many **distributions** (Ubuntu, Debian, Fedora, Red Hat Enterprise Linux). Common on servers, developer workstations and embedded devices. Uses ext4, XFS or Btrfs. Software comes from package repositories.
- **ChromeOS**: Google's lightweight, cloud-centric OS for Chromebooks. Simple to manage, automatic updates, runs web and Android apps, and Linux apps on many models.

### Mobile operating systems

- **iOS** (iPhone) and **iPadOS** (iPad): Apple's mobile OSs, closed app ecosystem through the App Store, strong encryption by default, managed with MDM.
- **Android**: Google's open-source mobile OS used by many phone makers. Update timing depends on the device maker. File-based encryption on modern devices. Work profiles separate company and personal apps.

### File systems

| File system | Used by | Notes |
|---|---|---|
| NTFS | Windows | Permissions, encryption (EFS), compression, large files |
| ReFS | Windows Server, Pro for Workstations | Resilient file system for large storage |
| FAT32 | Removable media, older devices | Maximum 4 GB file size; widely compatible |
| exFAT | Removable media | Large files; works on Windows and macOS |
| APFS | macOS, iOS | Snapshots, encryption, SSD-optimized |
| ext4 | Linux | Default on many distributions |
| XFS | Linux | High-performance; common on servers |

The staff member's USB stick was formatted as FAT32, which cannot hold files of 4 GB or more. Reformatting as **exFAT** solves it and keeps it readable on Windows and macOS (back up the contents first).

### Vendor life cycles

Every OS version has a support period. After **end of life (EOL)**, the vendor stops security updates. Using EOL systems increases risk and may break compliance rules. Check vendor life cycle pages and plan upgrades or replacements before EOL. Android devices often stop getting updates when the manufacturer's support period ends, even if newer Android versions exist.

### Compatibility concerns

- Applications are built for a specific OS; cross-platform apps and web apps reduce the problem.
- File system differences affect removable media and shared drives.
- Different OSs need different management tools, although modern MDM/UEM tools can manage most of them.
- Users moving between platforms need help with keyboard shortcuts, file locations and settings.

### Open source and licensing

Linux and many tools that run on it are **open source**: the source code is public and the license allows use, study and modification under conditions. Common licenses include the GPL, which requires sharing changes when distributing the software, and permissive licenses such as MIT and Apache, which allow broader reuse. Open source does not mean unsupported: companies sell support subscriptions for enterprise distributions. Closed-source (proprietary) operating systems such as Windows and macOS are licensed by their vendors under end-user license agreements. When you choose an OS for a client, the license affects cost, support options and what you are allowed to change.

### Supporting a mixed estate

In mixed environments, standardize where it helps: one MDM/UEM tool that covers Windows, macOS, iOS and Android, one password manager, one cloud storage service available on every platform, and one documentation format. Keep a short "how to" sheet per platform for common tasks such as mapping storage, connecting to Wi-Fi and finding settings.

### Diagnose file and platform compatibility

When a file works on one device but not another, identify whether the problem is the file system, the application, the account, or the device policy. A 6 GB file on FAT32 reaches a file-size limit; that is different from a permissions error on a shared folder or an application that cannot open the file format. Check the drive format and the exact message before reformatting or changing access. Back up removable media first, because changing its file system erases its contents. Choose exFAT when the same removable drive needs to carry large files between Windows and macOS and the devices support it.

For an application mismatch, confirm that a compatible version exists for the target OS before moving a user or device. A web app may reduce desktop differences, but it does not remove identity, browser, network, or data-handling requirements. Test the user's real workflow, including opening and saving a shared file, rather than only confirming that the app launches. If there is no supported version, record the business need and evaluate an approved replacement or a managed remote option.

Treat end-of-life status as a support and security issue, not just an update inconvenience. Record the OS version, device model, vendor support status, business owner, and planned action. An Android tablet that no longer receives updates may need replacement or a restricted role according to organizational policy. Do not promise that a newer OS can be installed unless the device maker supports it. Keep the replacement date visible so an unsupported device does not remain in service by default.

## How it works in practice

Build an OS inventory for the charity:

```text
Device              OS / version          Support status       Action
Office PCs (6)      Windows 10            End of support       Upgrade to 11 or replace (check TPM/CPU)
Design MacBooks (2) macOS (current)       Supported            Enroll in MDM, enable FileVault
Classroom (10)      ChromeOS              Check auto-update    Replace units past their update date
Web server          Ubuntu LTS            Supported            Keep apt updates; plan next LTS upgrade
Phones (mixed)      iOS / Android         Varies               Replace Android tablet without updates
```

On the Linux server, apply updates:

```text
$ sudo apt update
$ sudo apt upgrade
```

Format the USB stick as exFAT on Windows (after backing up):

```text
C:\> format E: /fs:exFAT /q /v:SHARED
```

### Choosing an OS for a use case

| Need | Common fit | Why |
|---|---|---|
| Office PCs in a domain | Windows Pro or Enterprise | Management, application support |
| Design and media work | macOS | Creative software, hardware integration |
| Shared classroom or kiosk | ChromeOS | Simple, low-maintenance, cloud sign-in |
| Web and file servers | Linux | Stable, open source, low resource use |
| Field staff phones | iOS or Android with MDM | Managed apps, remote wipe |

When recommending, consider the apps the users need, the management tools available, the skills of the support team, and the total cost over the device's life, including support and replacement when updates end.

:::warning Common pitfalls
- **Using FAT32 for large files.** The 4 GB limit stops large videos and disk images.
- **Running EOL operating systems** without a plan. No security fixes means growing risk.
- **Assuming Android updates come from Google** for all devices. The maker decides.
- **Ignoring app compatibility** when switching a user to a different OS.
- **Formatting a drive without backing it up.**
:::

:::predict A staff member's 6 GB video will not copy to a USB stick. The drive is formatted as FAT32, and its contents have not been backed up. Should you reformat it to exFAT immediately?
Not yet. FAT32 cannot store a single file of 4 GB or more, so exFAT is a suitable cross-platform option for large files when the devices support it. But formatting erases the drive. Back up and verify the existing contents first, then reformat and test the video on the intended Windows and macOS devices.
:::

:::exam-lens Exam focus
- Identify Windows, macOS, Linux, ChromeOS, iOS, iPadOS and Android and their typical uses.
- Know file systems: NTFS, ReFS, FAT32, exFAT, APFS, ext4, XFS and their limits.
- Explain vendor life cycles, EOL and update limitations.
- Recognize compatibility concerns between operating systems.
:::

## Summary

- Each OS has a typical role: Windows for business desktops, Linux for servers, ChromeOS for simple shared devices, iOS and Android for mobile.
- exFAT is the cross-platform choice for large files on removable media.
- EOL means no more security updates; plan ahead.
- Android update timing depends on the device maker.
- Check application and management compatibility before mixing platforms.
