---
id: aplus-l-2-1.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.3]
lang: en
title: "Windows tools: Task Manager, MMC snap-ins and system utilities"
summary: "How to use Task Manager, Event Viewer, Device Manager, Disk Management, Task Scheduler, Services, Performance Monitor, Computer Management, System Information, Resource Monitor and the Registry Editor to diagnose and fix Windows problems."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/win32/eventlog/event-logging
    title: "Event Logging (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["event logging"]
  - url: https://learn.microsoft.com/en-us/sysinternals/
    title: "Sysinternals (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["sysinternals"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/windows-recovery-environment--windows-re--technical-reference
    title: "Windows Recovery Environment technical reference (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows re"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A finance analyst says her PC "gets slower every afternoon" and that a scanner stopped working after a Windows update. The PC also beeps at 3 p.m. with a pop-up from an old backup tool nobody uses. You have 30 minutes on site. Windows includes built-in tools that show what is running, what failed, which device has a driver problem and what is scheduled to run, so you can find the cause without installing anything.

## What you need to know

### Task Manager (Ctrl + Shift + Esc)

- **Processes**: CPU, memory, disk and network use per app; end unresponsive tasks.
- **Performance**: graphs for CPU, memory, disk, network and GPU; uptime; memory slots and speed; virtualization status.
- **App history**: resource use over time for apps.
- **Startup apps**: enable or disable programs that start at sign-in and see their startup impact.
- **Users**: signed-in users and their resource use.
- **Details**: process IDs, priority and more.
- **Services**: start and stop services quickly.

### Microsoft Management Console (MMC) snap-ins

| Tool | Command | Use |
|---|---|---|
| Event Viewer | `eventvwr.msc` | System, Application and Security logs; errors and warnings |
| Disk Management | `diskmgmt.msc` | Initialize, partition, format, assign letters, extend volumes |
| Task Scheduler | `taskschd.msc` | View, create and disable scheduled tasks |
| Device Manager | `devmgmt.msc` | Hardware devices, drivers, update, roll back, disable |
| Certificate Manager | `certmgr.msc` | User certificates |
| Local Users and Groups | `lusrmgr.msc` | Local accounts and groups (not on Home) |
| Performance Monitor | `perfmon.msc` | Counters, data collector sets, reports |
| Group Policy Editor | `gpedit.msc` | Local policy (Pro and above) |
| Services | `services.msc` | Start type, status, recovery, log-on account |
| Computer Management | `compmgmt.msc` | Combines many of the above in one window |

### Other utilities

- **System Information** (`msinfo32`): hardware, firmware mode, Secure Boot state, drivers, software environment.
- **Resource Monitor** (`resmon`): detailed CPU, memory, disk and network use per process, including which files a process is reading.
- **System Configuration** (`msconfig`): boot options such as Safe Mode, and selective startup for diagnosis.
- **Disk Cleanup** (`cleanmgr`): removes temporary files, old update files and the recycle bin contents.
- **Disk Defragment / Optimize Drives** (`dfrgui`): defragments HDDs and sends TRIM to SSDs.
- **Registry Editor** (`regedit`): the settings database. Edit only with clear instructions and a backup (export the key first).

### Event Viewer basics

Logs are grouped into **Windows Logs** (Application, Security, Setup, System) and **Applications and Services Logs**. Each event has a level (Information, Warning, Error, Critical), a source and an Event ID. Filter by level and time to find what happened around the time of the problem. **Reliability Monitor** (`perfmon /rel`) shows a timeline of crashes, failed updates and installs, which is often the fastest overview.

### Remote access to the same tools

Most MMC snap-ins can connect to another computer: in Computer Management, right-click the top node and choose **Connect to another computer**. Event Viewer and Services can do the same, which lets you inspect a user's PC without interrupting their session, as long as you have rights and the firewall allows remote management. PowerShell offers the same through `Get-WinEvent -ComputerName` or remoting with `Invoke-Command`. The free **Sysinternals** tools from Microsoft, such as Process Explorer and Autoruns, give even more detail on processes and everything configured to start automatically.

## How it works in practice

```text
1. Task Manager > Performance: memory 92% at 15:00; Processes: "SyncAgentOld.exe" at 2.1 GB
2. Task Manager > Startup apps: SyncAgentOld enabled, impact High -> Disable
3. Task Scheduler (taskschd.msc): task "OldBackup-Daily 15:00" -> Disable,
   confirm with the manager, then delete it and uninstall the old tool
4. Device Manager: "Imaging devices" shows the scanner with a yellow warning
   - Properties > Driver: date changed today (update installed a generic driver)
   - Roll Back Driver -> scanner works
5. Event Viewer > System: filter Errors for today -> confirms driver install event
6. Reliability Monitor: shows the update and the scanner failure on the same day
7. Document: disabled startup app and task, rolled back driver; ask vendor for an updated driver
```

### Using Services and Performance Monitor

Some problems come from services that crash or start in the wrong order. In `services.msc`, check the **startup type** (Automatic, Automatic (Delayed Start), Manual, Disabled), the current status and the **Recovery** tab, which can restart a service automatically after a failure. Do not disable services you do not understand; look them up first.

**Performance Monitor** collects counters over time, such as `% Processor Time`, `Available MBytes` and `Avg. Disk Queue Length`. A **data collector set** can log them for a day, which is useful when a problem occurs only at certain times, like the analyst's afternoon slowdown. The built-in **System Performance** report summarizes the busiest processes and resources.

### Where to look first

| Symptom | First tool |
|---|---|
| Slow PC right now | Task Manager, Resource Monitor |
| Slow at certain times | Task Scheduler, Performance Monitor |
| Device not working | Device Manager |
| Crash or error message | Event Viewer, Reliability Monitor |
| Disk full or new disk | Disk Cleanup, Disk Management |
| Firmware or Secure Boot question | System Information |

Before you leave, confirm with the user that the PC feels normal during the time of day the problem usually appears, and set a follow-up reminder to check the ticket the next afternoon.

## Common pitfalls

- **Ending system processes in Task Manager.** It can crash Windows; end only user apps you recognize.
- **Editing the registry without a backup.** Export the key first.
- **Disabling all startup apps blindly.** Security and driver tools may be needed.
- **Ignoring Reliability Monitor.** It gives a quick timeline of what changed.
- **Leaving msconfig in diagnostic or Safe Mode boot.** Set it back to Normal startup.

## Exam focus

- Use Task Manager tabs to find and stop resource-heavy apps and manage startup items.
- Choose the right MMC snap-in for a task: Event Viewer, Disk Management, Task Scheduler, Device Manager, Certificate Manager, Local Users and Groups, Performance Monitor, Group Policy Editor.
- Use System Information, Resource Monitor, System Configuration, Disk Cleanup, Optimize Drives and Registry Editor appropriately.

## Summary

- Task Manager shows what is using resources now and what starts at sign-in.
- Event Viewer and Reliability Monitor explain what happened.
- Device Manager fixes driver problems, including roll back.
- Task Scheduler and Services control what runs automatically.
- Back up before editing the registry.
