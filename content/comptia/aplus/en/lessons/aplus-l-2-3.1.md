---
id: aplus-l-2-3.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-3.1]
lang: en
title: "Troubleshooting common Windows OS problems"
summary: "How to diagnose and fix blue screens, slow performance, boot failures, frequent shutdowns, services that do not start, applications that crash, low memory warnings, USB and profile problems, time drift and update failures in Windows."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/stop-error-or-blue-screen-error-troubleshooting
    title: "Advanced troubleshooting for stop or blue screen errors (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["stop error"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/windows-recovery-environment--windows-re--technical-reference
    title: "Windows Recovery Environment technical reference (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows re"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/sfc
    title: "sfc (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["sfc"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

After a weekend of updates, the help desk queue fills up: one PC shows a blue screen loop, another takes 15 minutes to sign in, a third reports "The User Profile Service failed the sign-in", an accounting app crashes on launch, and several users see the wrong time, which breaks their access to the intranet. Each problem has a typical cause and a standard set of tools to fix it.

## What you need to know

### Common symptoms and first steps

| Symptom | Likely causes | First steps |
|---|---|---|
| Blue screen (stop error) | Faulty driver, hardware failure, corrupted system files | Note the stop code; Safe Mode; roll back driver or update; check memory and disk |
| Slow performance | Too many startup apps, low RAM, full disk, malware, failing drive | Task Manager, Startup apps, Storage Sense, scan, check drive health |
| Boot failure / no OS found | Boot order, corrupted boot files, failed drive | WinRE Startup Repair, check firmware, `bootrec`, `bcdboot` |
| Frequent shutdowns | Overheating, power, Fast Startup or driver issues | Temperatures, event log Kernel-Power, power settings |
| Services not starting | Dependency failed, wrong account, corrupted files | `services.msc`, Event Viewer, dependencies tab |
| Application crashes | Incompatible update, corrupted install, missing runtime | Event Viewer Application log, repair or reinstall, compatibility mode |
| Low memory warnings | Too many apps, memory leak, small page file | Task Manager, close or update leaking app, check page file |
| USB device not recognized | Driver, power, port, cable | Another port, Device Manager, USB selective suspend |
| Profile fails to load / temporary profile | Corrupted profile, registry key, disk errors | Sign in as admin, check ProfileList key, rebuild profile |
| Time drift | Time service, CMOS battery, wrong time zone | `w32tm /resync`, time zone, firmware clock |
| Updates fail | Corrupted component store, low space, pending restart | Troubleshooter, DISM, sfc, free space |
| Sluggish sign-in | Network drive mappings, GPO processing, large profiles | `gpresult`, event logs, remove stale mappings |

### Repair tools in order of impact

1. **Restart** (clears temporary states).
2. **Safe Mode** (basic drivers only) to test whether a driver or startup item causes the problem.
3. **Roll back** a driver in Device Manager, or **uninstall** a recent update in Settings > Windows Update > Update history.
4. **System Restore** to an earlier restore point (keeps personal files, reverts system changes and apps installed after the point).
5. **sfc /scannow** and **DISM /RestoreHealth** to repair system files.
6. **Startup Repair** in WinRE for boot problems.
7. **Reset this PC** (keep files or remove everything).
8. **Reimage** from the standard image.

Work from the least disruptive option to the most disruptive, and back up data before resets.

### Windows Recovery Environment (WinRE)

Reach WinRE by holding Shift while choosing Restart, after repeated failed boots, or from installation media. Options: Startup Repair, System Restore, Uninstall Updates, Command Prompt, UEFI Firmware Settings, Startup Settings (Safe Mode) and Reset this PC.

### Profiles

A user profile holds the user's settings and files. If Windows cannot load it, it may create a **temporary profile**, and the user sees an empty desktop. The registry key `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList` lists profiles; a profile entry ending in `.bak` often indicates the problem. Fixing it or creating a new profile and copying data across are standard fixes. Always back up the old profile folder first.

### Update problems in more detail

When Windows Update fails repeatedly, note the error code from the update history. Free up disk space first, since feature updates need tens of gigabytes. Run the Windows Update troubleshooter, then `DISM /Online /Cleanup-Image /RestoreHealth` and `sfc /scannow`. Pending restarts can block new installs, so restart and try again.

## How it works in practice

**Blue screen loop after updates.**

```text
- Stop code: DRIVER_IRQL_NOT_LESS_OR_EQUAL, file "netdrv64.sys"
- WinRE > Troubleshoot > Advanced > Startup Settings > Safe Mode -> boots
- Device Manager > Network adapters > driver dated yesterday > Roll Back Driver
- Restart normally -> stable; pause driver updates for that device; report to vendor
```

**Time drift.**

```text
C:\> w32tm /query /status
Source: Local CMOS Clock
C:\> w32tm /config /syncfromflags:domhier /update
C:\> w32tm /resync
```

The PCs were syncing from their own clock instead of the domain. After the fix, intranet sign-in works again because Kerberos tolerates only a small clock difference.

**Accounting app crashes.** The Application log shows a .NET runtime error after the update. Repair the app from Settings > Apps > Installed apps > Modify > Repair, which reinstalls the missing runtime component.

**Slow sign-in.** `gpresult /h` shows drive mapping to a server that was retired, waiting for timeouts. Remove the mapping from the GPO; sign-in drops to 30 seconds.

### Reading crash information

Windows records crashes in several places: the System log in Event Viewer (BugCheck event 1001 after a blue screen), memory dump files in `C:\Windows\Minidump`, and Reliability Monitor's timeline. The stop code and the driver file named in the dump usually point to the cause. Search the stop code in Microsoft's bug check reference, and the driver file name to find its vendor. Recurring crashes with different stop codes suggest hardware, especially memory or power.

After a wave of update-related tickets, write a short note in the knowledge base with the update number, the symptom and the fix, and tell the team. The next technician who sees the same stop code then fixes it in minutes instead of starting from scratch.

Link it from the ticket.

## Common pitfalls

- **Jumping to Reset this PC** before trying driver rollback, update uninstall or System Restore.
- **Deleting profile folders without a backup.**
- **Ignoring the stop code.** It narrows the search immediately.
- **Leaving Safe Mode boot set in msconfig.**
- **Fixing time on each PC manually** instead of correcting the time source.

## Exam focus

- Diagnose blue screens, slowness, boot problems, shutdowns, service failures, app crashes, low memory, USB problems, profile failures, time drift and update failures.
- Choose fixes in a sensible order: restart, Safe Mode, rollback, System Restore, repair tools, Startup Repair, reset, reimage.
- Use WinRE, Event Viewer, Reliability Monitor, sfc, DISM and w32tm.

## Summary

- Record the symptom and stop code before changing anything.
- Use the least disruptive fix first; back up before resets.
- Safe Mode isolates drivers and startup items.
- Profiles, time sync and stale mappings cause many sign-in problems.
- WinRE provides repair options when Windows will not start.
