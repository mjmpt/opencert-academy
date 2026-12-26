---
id: aplus-l-2-4.8
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.8]
lang: en
title: "Scripting basics for support technicians"
summary: "What scripts are used for in IT support, how the common script types (batch, PowerShell, Bash, Python, JavaScript, VBScript) differ, basic scripting concepts such as variables, loops and conditions, and the risks of running scripts."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/powershell/scripting/overview
    title: "What is PowerShell (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["powershell"]
  - url: https://www.man7.org/linux/man-pages/man1/bash.1.html
    title: "bash(1) Linux manual page"
    checked: 2026-11-24
    expect: ["bash"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/robocopy
    title: "robocopy (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["robocopy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Every Monday, a help desk technician spends an hour checking free disk space on 40 PCs, restarting a stuck print service on two print servers and copying a log folder to the file server. A senior colleague suggests "just script it". The technician has never written a script and worries about breaking something. This lesson covers what scripts can do, the main script types and how to use them safely.
:::

## What you need to know

### Why script

Scripts automate repeated tasks so they run the same way every time, faster and with fewer mistakes. Common uses:

- **Basic automation**: routine maintenance and cleanup.
- **Restarting machines or services** on a schedule or after a check.
- **Remapping network drives** and installing printers at sign-in.
- **Installing applications** silently.
- **Automated backups** and file copies.
- **Gathering information and data**: inventory, disk space, installed software.
- **Initiating updates**.

### Script file types

| Extension | Language | Runs on | Typical use |
|---|---|---|---|
| `.bat` / `.cmd` | Windows batch | Windows Command Prompt | Simple sequences of commands |
| `.ps1` | PowerShell | Windows (and PowerShell 7 on macOS, Linux) | Windows administration, objects, remoting |
| `.sh` | Bash or other shells | Linux, macOS | Linux and macOS administration |
| `.py` | Python | Any OS with Python installed | Cross-platform automation, data processing |
| `.js` | JavaScript | Browsers, Node.js, Windows Script Host | Web pages, automation |
| `.vbs` | VBScript | Windows (legacy) | Older login scripts; being phased out |

### Basic concepts

- **Variables** store values: `$freeGB = 12` (PowerShell), `FREE=12` (Bash).
- **Data types**: strings (text), integers, floating-point numbers, booleans (true/false), arrays or lists.
- **Conditions** make decisions: `if ($freeGB -lt 10) { ... }`.
- **Loops** repeat actions: `foreach ($pc in $computers) { ... }`, `for i in 1 2 3; do ...; done`.
- **Comments** explain the code: `#` in PowerShell, Bash and Python; `REM` or `::` in batch; `//` in JavaScript; `'` in VBScript.
- **Environment variables** hold system values: `%USERNAME%` (batch), `$env:USERNAME` (PowerShell), `$HOME` (Bash).

### Risks and safe practice

- **Unintended changes**: a script can delete or change many files or settings in seconds.
- **Browser or system crashes** from scripts that use too many resources.
- **Malware**: scripts from unknown sources can contain malicious code. Do not run scripts you do not understand.
- **Mishandled credentials**: never store passwords in plain text inside scripts; use secure credential stores or managed identities.
- **Execution policy**: PowerShell's execution policy controls which scripts can run; organizations often allow only signed scripts.

Safe practice: test in a lab or on one device first, use `-WhatIf` where available, add logging, keep scripts in version control or a shared library with comments, and have scripts reviewed before wide use.

### Scripts and security tools

Security tools watch scripts closely because attackers use them too. Endpoint protection may block a legitimate script that downloads files, changes many registry keys or runs encoded commands. If a script you wrote is blocked, do not disable protection: sign the script, ask the security team to review it, and use an approved exception if they agree. PowerShell logging (script block and transcription logs) records what scripts ran, which helps both troubleshooting and investigations. Keep scripts readable: avoid encoded or compressed commands in your own work, because they look exactly like malware to reviewers and tools.

### Where scripts live

Store team scripts in a shared repository with version history, a short description at the top of each file (purpose, author, date, required rights), and a change note for every update. Version control shows who changed what and lets you roll back a broken change quickly.

## How it works in practice

A PowerShell script for the Monday checks:

```text
# Monday-Checks.ps1  - checks disk space, restarts print spooler, copies logs
$computers = Get-Content "C:\Scripts\pcs.txt"
foreach ($pc in $computers) {
    $disk = Get-CimInstance Win32_LogicalDisk -ComputerName $pc -Filter "DeviceID='C:'"
    $freeGB = [math]::Round($disk.FreeSpace / 1GB, 1)
    if ($freeGB -lt 10) {
        Write-Output "$pc low disk: $freeGB GB free"
    }
}
foreach ($srv in "PRINT01", "PRINT02") {
    Invoke-Command -ComputerName $srv -ScriptBlock { Restart-Service Spooler }
}
robocopy "D:\AppLogs" "\\fs01\logs\$(Get-Date -Format yyyy-MM-dd)" /e /r:2 /w:5
```

Test it against two PCs first, then schedule it with **Task Scheduler** under a service account with only the rights it needs. Review the output each Monday instead of doing the checks by hand.

The same disk check on Linux in Bash:

```text
#!/bin/bash
# warn when root file system use is above 90 percent
use=$(df / --output=pcent | tail -1 | tr -dc '0-9')
if [ "$use" -gt 90 ]; then
  echo "$(hostname): root file system ${use}% full"
fi
```

### Review scope and failure behavior before scheduling

Before a script runs unattended, trace its input and its effects. Confirm which computers, accounts, files, services, and destinations it can reach. A list read from a file may include a retired or production system that the author did not expect. Check that the script reports errors and leaves a useful log; a scheduled task that exits quietly can make a failed copy look successful. Confirm the output path is approved and has enough access protection for the logs it contains.

Run a reviewed copy on a small test group and compare its output with the manual process. For PowerShell commands that support it, use `-WhatIf` to preview changes before applying them. Check both the expected result and the failure case, such as a PC that is offline or a share that is unavailable. Use a service account with only the rights needed for the task, and make sure its owner and purpose are documented. Do not put its password in the script.

A safe script rollout has a clear stop condition. If the test changes an unexpected service, writes to the wrong destination, or produces incomplete logs, stop and correct the script before expanding the target group. Keep the approved version in the shared repository and include a change note so the team can identify what changed. A small review prevents a routine Monday task from becoming a multi-device incident.

### Reading scripts you find

You will often meet scripts written by others: login scripts, scheduled maintenance jobs, vendor install scripts. Before running or changing one, read it top to bottom, identify what it changes (files, registry, services, accounts), check where it gets input from, and look for hard-coded passwords or paths. Ask the owner if anything is unclear. This habit also helps during incidents, because attackers often use scripts, and recognizing suspicious commands is part of a technician's job.

Start small: automate one repeated task, run it alongside the manual process for a few weeks, and compare the results. When the script proves reliable, retire the manual step and record in the team's documentation that the task is now automated and where its logs are.

Share the script with the team and explain it in a short demo, so others can run, review and maintain it with confidence.

```oca-lab
{
  "id": "aplus-l-2-4-8-script-review-branch",
  "type": "branch",
  "title": "Review the Monday maintenance script",
  "prompt": "Check scope, permissions, and observable results before scheduling the script across devices.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "A colleague's script checks disk space on 40 PCs, restarts the print spooler on two servers, and copies logs. It has not been tested. What is the safest next step?",
      "choices": [
        {
          "label": "Read the script and confirm its target list, commands, output path, and required rights; then test on two PCs and compare its log with the manual check.",
          "next": "schedule",
          "verdict": "best",
          "outcome": "The scope and result are reviewed before wider use",
          "explain": "The script can affect many devices and services. A small test and useful log reveal targeting or permission problems before the task is scheduled broadly."
        },
        {
          "label": "Run it on all 40 PCs as a domain administrator and check whether users report problems the next morning.",
          "verdict": "avoid",
          "outcome": "Production is used as the first test with excessive privilege",
          "explain": "A broad run can multiply a mistake, and an administrator account has more access than a routine check needs. Review and test with limited rights first."
        }
      ]
    },
    "schedule": {
      "prompt": "The two-PC test works and the log shows disk results, service status, and copy errors. What should happen before scheduling the weekly run?",
      "choices": [
        {
          "label": "Have the owner approve the reviewed version, document its purpose and service account, set a limited-rights schedule, and check its logged results after the first run.",
          "verdict": "best",
          "outcome": "The automation has an owner and an observable result",
          "explain": "Approval, ownership, limited rights, and log review make routine automation maintainable and easier to investigate if a later run fails."
        },
        {
          "label": "Remove the logs to save space and store the service account password in the script so no one needs to renew it.",
          "verdict": "avoid",
          "outcome": "Troubleshooting evidence and credential safety are lost",
          "explain": "Logs show whether the task succeeded, and passwords must not be stored in plain text in scripts. Use the approved credential and service-account process."
        }
      ]
    }
  },
  "trademark": "Illustrative scripting safety exercise. PowerShell is a trademark of Microsoft Corporation. OpenCert Academy is not affiliated with or endorsed by Microsoft or CompTIA."
}
```

:::warning Common pitfalls
- **Running scripts from the internet** without reading them.
- **Testing on production first.**
- **Hard-coding passwords** in scripts.
- **No logging**, so failures go unnoticed.
- **Using broad admin accounts** to run scheduled scripts.
- **Disabling execution policy entirely** instead of signing scripts.
:::

:::predict A script attached to an email contains an encoded PowerShell command and asks you to disable endpoint protection before running. The sender says it will fix disk alerts on every PC. Should you disable protection and test it on one production device?
No. Do not run the script or disable protection. Preserve the message and script according to policy, report it to the security team, and verify any legitimate maintenance need with the known script owner through a separate trusted channel. If the task is valid, use a reviewed and approved script, test it in a controlled environment, and deploy it with limited rights and logging.
:::

:::exam-lens Exam focus
- Identify script file types: .bat, .ps1, .vbs, .sh, .js, .py.
- Explain use cases: automation, restarts, drive mapping, installs, backups, data gathering, updates.
- Know basic concepts: variables, data types, conditions, loops, comments, environment variables.
- Recognize risks: unintended changes, crashes, malware, credential handling, execution policy.
:::

## Summary

- Scripts make repeated tasks fast and consistent.
- Choose the language for the platform: batch or PowerShell on Windows, Bash on Linux and macOS, Python across platforms.
- Variables, conditions and loops are the core building blocks.
- Test on one device, log results, and never store passwords in scripts.
- Read and understand scripts before running them.
