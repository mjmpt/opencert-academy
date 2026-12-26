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

:::brief Scenario
After a weekend of updates, the help desk queue fills up: one PC shows a blue screen loop, another takes 15 minutes to sign in, a third reports "The User Profile Service failed the sign-in", an accounting app crashes on launch, and several users see the wrong time, which breaks their access to the intranet. Each problem has a typical cause and a standard set of tools to fix it.
:::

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

:::warning Common pitfalls
- **Jumping to Reset this PC** before trying driver rollback, update uninstall or System Restore.
- **Deleting profile folders without a backup.**
- **Ignoring the stop code.** It narrows the search immediately.
- **Leaving Safe Mode boot set in msconfig.**
- **Fixing time on each PC manually** instead of correcting the time source.
:::

:::exam-lens Exam focus
- Diagnose blue screens, slowness, boot problems, shutdowns, service failures, app crashes, low memory, USB problems, profile failures, time drift and update failures.
- Choose fixes in a sensible order: restart, Safe Mode, rollback, System Restore, repair tools, Startup Repair, reset, reimage.
- Use WinRE, Event Viewer, Reliability Monitor, sfc, DISM and w32tm.
:::

## Summary

- Record the symptom and stop code before changing anything.
- Use the least disruptive fix first; back up before resets.
- Safe Mode isolates drivers and startup items.
- Profiles, time sync and stale mappings cause many sign-in problems.
- WinRE provides repair options when Windows will not start.

## Diagnose the sign-in delay from evidence

Use a ticket that reports a long sign-in after the user enters a password. First record whether the delay happens before or after the desktop appears. Ask whether it affects one account or every account on the same PC. Those two observations separate a profile or user-policy issue from a device-wide startup issue. Do not remove a profile or disable security software just to see whether sign-in improves.

In this case, the user reports a blank desktop for several minutes, then a desktop with a disconnected project drive. A policy result identifies a drive mapping to a retired file server, while the System log has no repeated boot failure and the same PC starts promptly with a test account. The evidence points to user policy processing and the stale mapping. Capture the policy result and the mapping name in the ticket. Ask the policy owner to remove or correct that mapping, then sign in again and compare the elapsed time. If the delay remains, keep the old evidence and investigate another cause rather than claiming success from the policy change alone.

This is a diagnostic sequence, not a command to alter every slow PC. Compare affected and unaffected users and record when the symptom began. If it started after a driver or Windows update, check whether other machines with the same change show it too. A pattern across devices supports a shared cause.

For a blue-screen ticket, collect the stop code, named driver if present, crash time, and whether Safe Mode starts. A repeatable stop code after a driver update gives a rollback candidate, but a driver filename alone does not prove fault. Preserve dump and event details for escalation.

:::predict Which finding most strongly supports a user policy delay in this case?
Evidence: one account waits several minutes at sign-in, a test account signs in promptly on the same PC, and the affected account's policy report lists a drive mapping to a retired server. The explanation is that the mapping can delay user policy processing; compare sign-in again after the policy owner removes or corrects it, and retain the result in the ticket.
:::

```oca-lab
{
  "id": "aplus-c2-3-1-signin-triage",
  "type": "branch",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "A user reports a long sign-in. What do you compare first?",
      "choices": [
        {
          "label": "Try a test account on this PC and the user's account on another PC",
          "next": "compare",
          "outcome": "You have evidence about whether the symptom follows the account or the device.",
          "verdict": "best",
          "explain": "A controlled comparison narrows scope before a disruptive repair."
        },
        {
          "label": "Reset the user's profile immediately",
          "outcome": "Potential profile data and the original evidence may be lost.",
          "verdict": "avoid",
          "explain": "Record scope and protect the existing profile before considering profile repair."
        }
      ]
    },
    "compare": {
      "prompt": "The delay follows one user, and the policy report names a retired mapped-drive server. What next?",
      "choices": [
        {
          "label": "Reimage the PC",
          "outcome": "A device-wide repair does not fit an account-specific symptom.",
          "verdict": "avoid",
          "explain": "Choose a fix that matches the observed scope."
        },
        {
          "label": "Document the mapping and ask its policy owner to correct it, then retest",
          "outcome": "The cause is tested with a before-and-after sign-in observation.",
          "verdict": "best",
          "explain": "Use the evidence to make a scoped correction and verify the result."
        }
      ]
    }
  },
  "title": "Isolate a sign-in delay"
}
```
