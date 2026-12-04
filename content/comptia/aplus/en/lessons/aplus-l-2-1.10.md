---
id: aplus-l-2-1.10
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.10]
lang: en
title: "macOS features and tools for support technicians"
summary: "How to install and remove apps, manage settings, back up with Time Machine, encrypt with FileVault, use Spotlight, Finder, Terminal, Disk Utility, Keychain, Mission Control and iCloud, and handle common macOS support tasks."
origin: ai-draft
sources:
  - url: https://support.apple.com/guide/mac-help/back-up-your-mac-with-time-machine-mh35860/mac
    title: "Back up your Mac with Time Machine (Apple Support)"
    checked: 2026-11-24
    expect: ["time machine"]
  - url: https://support.apple.com/guide/mac-help/protect-data-on-your-mac-with-filevault-mh11785/mac
    title: "Protect data on your Mac with FileVault (Apple Support)"
    checked: 2026-11-24
    expect: ["filevault"]
  - url: https://support.apple.com/guide/terminal/welcome/mac
    title: "Terminal User Guide (Apple Support)"
    checked: 2026-11-24
    expect: ["terminal"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An architecture firm that ran only Windows hires two designers who will use MacBooks. The help desk, used to Windows, gets the first macOS tickets: set up backups, turn on disk encryption, install the design apps, find a missing file, and fix a Mac that keeps asking for the Wi-Fi password. Most Windows concepts have a macOS counterpart; the trick is knowing where Apple puts them.

## What you need to know

### Navigating macOS

- **Finder**: the file manager, like File Explorer. The sidebar shows favorites, iCloud Drive, locations and network shares.
- **Dock**: app launcher and running apps at the bottom of the screen.
- **Menu bar**: the active app's menus at the top, plus status icons (Wi-Fi, battery, Control Center).
- **Spotlight** (Command + Space): searches apps, files, settings and more.
- **Mission Control**: shows all open windows and **Spaces** (multiple desktops).
- **System Settings** (formerly System Preferences): the equivalent of Windows Settings and Control Panel.
- **Gestures**: multi-finger swipes on the trackpad switch Spaces, show Mission Control and more.

### Installing and removing applications

- **App Store**: the managed source, apps update automatically.
- **DMG** (disk image) files: open, then drag the app into the **Applications** folder.
- **PKG** files: installer packages that run a setup wizard, often for apps that install drivers or services.
- **Uninstall**: drag the app from Applications to the Trash, or use the vendor's uninstaller if one is provided (for apps with drivers or background services).
- **Gatekeeper** checks that downloaded apps are signed and notarized by Apple; unsigned apps are blocked by default.

### Backup and encryption

- **Time Machine** backs up the whole Mac to an external drive or supported network storage, keeping hourly backups for the past day, daily for the past month and weekly for previous months, until the disk is full. Restore single files or the whole Mac.
- **FileVault** encrypts the startup disk. Store the recovery key safely; in organizations, MDM escrows it.

### Disk and system tools

- **Disk Utility**: check (First Aid), erase, format (APFS, Mac OS Extended, exFAT) and partition disks.
- **Activity Monitor**: like Task Manager; CPU, memory, energy, disk and network per process; force quit.
- **Console**: system logs.
- **Terminal**: command line (zsh shell by default). Many Linux-style commands work: `ls`, `cd`, `ps`, `top`.
- **Force Quit** (Command + Option + Esc): close frozen apps.
- **Boot Camp**: let older Intel Macs run Windows natively; Apple silicon Macs use virtualization instead.

### Accounts, passwords and iCloud

- **Keychain Access** stores passwords, certificates and keys. Wi-Fi password prompts that repeat are often fixed by deleting the old Wi-Fi entry in Keychain and rejoining.
- **iCloud** syncs files (iCloud Drive), photos, passwords and settings and offers Find My for lost devices.
- **Apple Account** (formerly Apple ID) signs in to iCloud and the App Store. Company Macs should be enrolled in MDM so they can be managed without relying on personal Apple Accounts.

### Settings to know

| Task | Where in System Settings |
|---|---|
| Displays and arrangement | Displays |
| Network and Wi-Fi | Network, Wi-Fi |
| Printers | Printers & Scanners |
| Privacy and app permissions | Privacy & Security |
| Users and groups | Users & Groups |
| Updates | General > Software Update |
| Accessibility | Accessibility |
| Time Machine | General > Time Machine |

### Moving users from Windows to macOS

Users switching platforms ask the same questions. The Command key does most of what Ctrl does on Windows (Command + C, V, Z, S). Right-click is a two-finger click on the trackpad or Control + click. Screenshots use Command + Shift + 3, 4 or 5. The green button makes a window full screen, and the window's options include tiling. Network drives are mounted through Finder's **Connect to Server** and can be added to **Login Items** so they reconnect at sign-in. Printers usually work with AirPrint without vendor drivers. A one-page cheat sheet with these points, given on the first day, prevents many tickets.

### Updates and support status

Apple supports each macOS version with security updates for a limited period, typically the current version and the two before it. Older Macs eventually cannot install the newest macOS. Track the macOS version and model year in the asset list, and plan replacement for Macs that no longer receive security updates.

## How it works in practice

Setting up a designer's MacBook:

```text
1. Enroll in the company MDM (automated enrollment or profile install)
2. System Settings > General > Software Update: install updates
3. Privacy & Security > FileVault: turn on; recovery key escrowed to MDM
4. Install design apps from the vendor PKG pushed by MDM; check Gatekeeper accepts them
5. Connect the external SSD; Time Machine: Add Backup Disk, encrypt backups
6. Add printers in Printers & Scanners; map the file server: Finder > Go > Connect to Server
   smb://fs01.firm.local/projects
7. Test Spotlight: Command + Space, type a project name
```

Fixing the repeating Wi-Fi prompt:

```text
- Keychain Access > search the SSID > delete the old entry
- System Settings > Wi-Fi > forget the network > rejoin with the current password
```

In Terminal, check disk space and running processes:

```text
$ df -h
$ top -o cpu
```

### Recovering a Mac

**macOS Recovery** (hold the power button on Apple silicon; Command + R on Intel) offers Disk Utility, restoring from Time Machine, reinstalling macOS and Terminal. Use it when a Mac will not start normally or must be erased before reassignment. On company Macs, MDM can also lock or erase the device remotely.

## Common pitfalls

- **Leaving FileVault keys only with the user.** Escrow them in MDM.
- **Dragging apps to Trash** that installed background services or drivers; use the vendor's uninstaller.
- **Bypassing Gatekeeper** for unknown apps.
- **Relying on iCloud as a backup.** Sync is not backup; use Time Machine or a managed backup.
- **Personal Apple Accounts on company devices** without MDM, which complicates reassignment.

## Exam focus

- Install and remove apps with the App Store, DMG and PKG files.
- Use Time Machine for backups and FileVault for encryption.
- Use Finder, Spotlight, Mission Control, Dock, Terminal, Disk Utility, Activity Monitor, Keychain and Force Quit.
- Configure System Settings for displays, network, printers, privacy, users and updates.

## Summary

- System Settings is the macOS control center.
- Apps come from the App Store, DMG or PKG; Gatekeeper checks signatures.
- Time Machine backs up; FileVault encrypts; MDM escrows keys.
- Keychain fixes many repeated password prompts.
- macOS Recovery repairs, restores or reinstalls.
