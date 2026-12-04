---
id: aplus-l-2-1.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.2]
lang: en
title: "Windows command-line tools a technician uses every day"
summary: "How to navigate the file system, manage files, check disks, repair system files, manage group policy, query networks and shut down machines from Command Prompt and PowerShell, with the right switches and safety checks."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/windows-commands
    title: "Windows commands (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["commands"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/robocopy
    title: "robocopy (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["robocopy"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/sfc
    title: "sfc (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["sfc"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/gpupdate
    title: "gpupdate (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["gpupdate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A remote user's PC shows odd errors after a failed update: some settings windows will not open, a new mapped-drive policy has not arrived, and the user needs a folder of project files copied to a USB drive with all subfolders and timestamps preserved. You are connected through a remote support session with only a command prompt available because the Settings app keeps crashing. The command line is often the fastest and most reliable way to fix this kind of ticket.

## What you need to know

### Running commands with the right rights

Many commands need an administrator prompt. Right-click **Terminal**, **Command Prompt** or **PowerShell** and choose **Run as administrator**. The title bar shows "Administrator". Use elevation only when needed, and close the window afterward.

Get help for any command with `command /?` (Command Prompt) or `Get-Help command` (PowerShell).

### Navigation and files

| Command | What it does | Example |
|---|---|---|
| `cd` | Change directory | `cd C:\Users\ana\Documents` |
| `dir` | List files and folders | `dir /a` (include hidden) |
| `md` / `mkdir` | Make a directory | `md C:\Temp\Logs` |
| `rmdir` / `rd` | Remove a directory | `rd /s C:\Temp\Old` (with contents) |
| `copy` | Copy files | `copy report.docx D:\` |
| `xcopy` | Copy files and folders | `xcopy C:\Proj D:\Proj /e /h` |
| `robocopy` | Robust copy with retry, mirror and logging | see below |
| `del` | Delete files | `del *.tmp` |

Use drive letters to change drives (`D:`), and `..` to move up one folder. Paths with spaces need quotes.

**robocopy** is the preferred tool for large or important copies. Useful switches: `/e` (all subfolders including empty ones), `/copy:DAT` (data, attributes, timestamps), `/r:2 /w:5` (retry twice, wait 5 seconds), `/log:` (write a log) and `/mir` (mirror, which **deletes** files at the destination that are not in the source; use carefully).

### Disk commands

- `chkdsk C: /f` checks and fixes file system errors; `/r` also locates bad sectors.
- `format E: /fs:NTFS /q` formats a volume (destroys data).
- `diskpart` manages disks, partitions and volumes interactively (powerful and destructive; always `list disk` and confirm the right disk).

### System repair

- `sfc /scannow` checks protected system files and replaces damaged ones from a cached copy.
- `DISM /Online /Cleanup-Image /RestoreHealth` repairs the Windows component store that sfc uses. Run DISM first if sfc cannot fix files, then run sfc again.

### Group policy

- `gpupdate /force` reapplies all policies now instead of waiting for the next refresh.
- `gpresult /r` shows which policies applied to the computer and user; `gpresult /h report.html` creates a full report.

### Network commands

`ipconfig`, `ping`, `tracert`, `pathping`, `nslookup`, `netstat`, `hostname` and `net use` (map drives, for example `net use Z: \\fs01\projects`). `net user` manages local accounts.

### Information and session commands

- `winver` shows the Windows version.
- `whoami` shows the current user; `whoami /groups` shows group memberships.
- `hostname` shows the computer name.
- `shutdown /r /t 0` restarts now; `shutdown /s /t 60` shuts down in 60 seconds; `shutdown /a` aborts a pending shutdown.

### PowerShell equivalents

PowerShell runs these commands too and adds cmdlets such as `Get-ChildItem` (like dir), `Copy-Item`, `Get-Service`, `Restart-Service`, `Get-Process` and `Test-NetConnection`. Its output is objects, which can be filtered and sorted.

### Command Prompt, PowerShell and Terminal

**Windows Terminal** is the default console host in Windows 11 and opens tabs for Command Prompt, PowerShell and WSL distributions. Command Prompt (`cmd.exe`) runs classic commands and batch files. **PowerShell** runs the same external commands plus cmdlets with a Verb-Noun naming pattern, and its pipeline passes objects rather than text, so you can filter with `Where-Object` and choose fields with `Select-Object`. Some classic commands behave differently in PowerShell because of aliases: `dir` maps to `Get-ChildItem`, and `del` to `Remove-Item`, so the old switches such as `/s` do not work there. When a guide gives a command, check which shell it was written for. For repeatable fixes, save commands in a script, test it on one PC, and keep it in the team's script library with comments, rather than retyping long commands from memory during each ticket.

## How it works in practice

Fix the remote user's PC from an administrator prompt:

```text
C:\> whoami
contoso\it.support
C:\> DISM /Online /Cleanup-Image /RestoreHealth
The restore operation completed successfully.
C:\> sfc /scannow
Windows Resource Protection found corrupt files and successfully repaired them.
C:\> gpupdate /force
Computer Policy update has completed successfully.
User Policy update has completed successfully.
C:\> gpresult /r
    Applied Group Policy Objects
        Drive Mappings - Projects
C:\> robocopy "C:\Users\ana\Projects\Harbor" "E:\Harbor" /e /copy:DAT /r:2 /w:5 /log:C:\Temp\harbor-copy.log
    Total    Copied   Skipped  Mismatch    FAILED    Extras
 Dirs :  42       42         0         0         0         0
Files : 618      618         0         0         0         0
C:\> shutdown /r /t 60 /c "Restart to finish repairs"
```

After the restart, the Settings app opens and the mapped drive appears. The robocopy log is attached to the ticket as evidence that all files copied.

### Safety habits on the command line

Commands do exactly what you type, with no recycle bin. Before running anything destructive (`del`, `rd /s`, `format`, `diskpart clean`, `robocopy /mir`), check the current path with `cd`, list what will be affected with `dir`, and double-check drive letters, which can differ between Windows and recovery environments. Test copies with a small folder first, and keep logs. In PowerShell, many cmdlets accept `-WhatIf` to show what would happen without doing it, which is a good habit before bulk changes.

## Common pitfalls

- **Running repair commands without elevation.** They fail with "access denied" or "must be an administrator".
- **Using `robocopy /mir` the wrong way round.** It deletes files from the destination; swap source and destination and you lose data.
- **Formatting or cleaning the wrong disk** in diskpart. Always confirm with `list disk` and `detail disk`.
- **Running sfc only.** If the component store is damaged, run DISM first.
- **Forgetting quotes** around paths with spaces.

## Exam focus

- Choose the right command for a task: navigation, copying, disk checks, repair, policy, network and shutdown.
- Know key switches: `chkdsk /f /r`, `sfc /scannow`, `gpupdate /force`, `gpresult /r`, `shutdown /r /s /t /a`, `robocopy /e /mir`, `xcopy /e`.
- Know which commands need an administrator prompt.
- Use help (`/?`) to find syntax.

## Summary

- Run as administrator only when needed; check the title bar.
- robocopy is the robust choice for large copies; `/mir` deletes extras.
- DISM repairs the component store; sfc repairs system files.
- gpupdate applies policy; gpresult shows what applied.
- Double-check paths and disks before destructive commands.
