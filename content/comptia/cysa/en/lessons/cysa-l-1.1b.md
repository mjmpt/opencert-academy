---
id: cysa-l-1.1b
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-1.1]
lang: en
title: "Operating system concepts for analysts: Windows, Linux, processes and persistence"
summary: "The operating system internals an analyst reads during triage: processes, services, the registry, logs, scheduled jobs, file permissions and where malware hides."
origin: ai-draft
sources:
  - url: https://attack.mitre.org/techniques/T1059/001/
    title: "Command and Scripting Interpreter: PowerShell, T1059.001 (MITRE ATT&CK)"
    checked: 2026-11-23
    expect: ["powershell"]
  - url: https://attack.mitre.org/tactics/TA0003/
    title: "Persistence, tactic TA0003 (MITRE ATT&CK)"
    checked: 2026-11-23
    expect: ["persistence"]
  - url: https://csrc.nist.gov/pubs/sp/800/92/r1/ipd
    title: "SP 800-92 Rev. 1 (initial public draft), Cybersecurity Log Management Planning Guide (NIST)"
    checked: 2026-11-23
    expect: ["log management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An EDR alert says `winword.exe` spawned `powershell.exe` with an encoded command on a sales workstation. The user is already offline for the day. You have remote read access to the host. Before you decide whether this is a macro-based dropper or an admin script, you need to read the operating system the way an attacker sees it: which process started which, what it left behind to survive a reboot, and which logs record it. Analysts who know only the alert text stall here. Analysts who know the operating system can move.
:::

## What you need to know

### Processes and the parent-child tree

Every running program is a process with a process ID (PID), a parent process ID (PPID), a user context and a path on disk. Legitimate software follows predictable chains. `explorer.exe` launches user applications. `services.exe` launches services. `winword.exe` launching `cmd.exe` or `powershell.exe` is rare in normal work and common in malicious documents.

Useful questions for any process:

- Who is the parent, and is that parent normal for this child?
- Is the image path where it should be? `C:\Windows\System32\svchost.exe` is expected. `C:\Users\Public\svchost.exe` is a masquerade.
- Is the binary signed, and by whom?
- What command line was used? Long Base64 strings after `-enc` or `-EncodedCommand` hide the real command.
- What network connections and child processes did it create?

On Linux the same data lives in `/proc/<pid>/`: `exe` (link to the binary), `cmdline`, `cwd`, `environ`, and `fd/` for open files and sockets. A process whose `exe` shows `(deleted)` ran from a file that was removed after launch, a classic fileless trick.

### Windows internals worth knowing

- **Registry.** A hierarchical configuration database. Run keys such as `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` and `HKLM\...\Run` start programs at logon. Services live under `HKLM\SYSTEM\CurrentControlSet\Services`.
- **Services.** Background processes managed by the Service Control Manager. A new service installed from a user-writable path is suspicious (event 7045 in the System log).
- **Scheduled tasks.** Persistence and execution through `schtasks` or the Task Scheduler library (event 4698 when a task is created, if auditing is on).
- **WMI event subscriptions.** Fileless persistence that triggers code on an event.
- **Windows Event Log.** `Security` (4624 logon, 4625 failed logon, 4688 process creation, 4720 account created, 4732 member added to a local group), `System` (service installs), `Microsoft-Windows-PowerShell/Operational` (script block logging, event 4104) and, with Sysmon installed, `Microsoft-Windows-Sysmon/Operational`.
- **Access tokens and privileges.** A process runs with the token of its user. Tools such as `whoami /priv` list privileges like `SeDebugPrivilege`, which attackers use to read other processes' memory.

### Linux internals worth knowing

- **Accounts and auth.** `/etc/passwd`, `/etc/shadow` (hashes, root-only), `/etc/sudoers` and `/etc/sudoers.d/`. Authentication events go to `/var/log/auth.log` (Debian family) or `/var/log/secure` (Red Hat family), or to the journal (`journalctl -u ssh`).
- **Persistence locations.** `cron` (`/etc/crontab`, `/etc/cron.*`, `crontab -l`), systemd unit files (`/etc/systemd/system/`), `~/.ssh/authorized_keys`, shell profile files (`~/.bashrc`, `/etc/profile.d/`), and `LD_PRELOAD` entries.
- **Permissions.** `rwx` bits for owner, group and others. SUID binaries run with the owner's privileges, so an unexpected SUID file is a privilege escalation lead: `find / -perm -4000 -type f 2>/dev/null`.
- **Logs.** `/var/log/syslog` or `messages`, `/var/log/audit/audit.log` when auditd runs, web server logs under `/var/log/nginx` or `/var/log/apache2`.

### Common persistence mechanisms at a glance

| Mechanism | Windows | Linux |
| --- | --- | --- |
| Start at logon | Run and RunOnce keys, Startup folder | `~/.bashrc`, desktop autostart files |
| Start at boot | Services, drivers | systemd units, init scripts |
| Timed execution | Scheduled tasks | cron, systemd timers |
| Remote access | New local admin, RDP enabled | New SSH key in `authorized_keys` |
| Stealth | WMI subscriptions, DLL search-order hijack | `LD_PRELOAD`, modified binaries |

MITRE ATT&CK groups these under the Persistence tactic (TA0003), which is a useful index when you need the name of a technique for a report.

## How it works in practice

Return to the alert. You work from the process outward.

**1. Capture the chain.** The EDR shows `winword.exe` (PID 4120) started `powershell.exe` (PID 7788) with:

```text
powershell.exe -NoP -W Hidden -Enc SQBFAFgAIAAoAE4AZQB3AC0ATwBiAGoAZQBjAHQAIABOAGUAdAAuAFcAZQBiAEMAbABpAGUAbgB0ACkA...
```

**2. Decode the command.** Base64 in PowerShell is UTF-16LE. On the analysis host (never on the infected machine):

```text
$ echo 'SQBFAFgAIAAoAE4AZQB3AC0ATwBiAGoAZQBjAHQA' | base64 -d | iconv -f UTF-16LE -t UTF-8
IEX (New-Object
```

A full decode reveals `IEX (New-Object Net.WebClient).DownloadString('http://...')`: download and execute. That is download-cradle behavior, a strong malicious indicator. The ATT&CK technique is T1059.001, PowerShell.

**3. Check script block logging.** If enabled, event 4104 in the PowerShell Operational log holds the deobfuscated script even when the command line was encoded.

```text
Get-WinEvent -FilterHashtable @{LogName='Microsoft-Windows-PowerShell/Operational'; Id=4104} -MaxEvents 20 |
  Select-Object TimeCreated, @{n='Script';e={$_.Message.Substring(0,[Math]::Min(300,$_.Message.Length))}}
```

**4. Look for persistence.** Query the usual places for entries created near the alert time.

```text
reg query HKCU\Software\Microsoft\Windows\CurrentVersion\Run
schtasks /query /fo LIST /v | findstr /i "TaskName Task To Run Author"
Get-WinEvent -FilterHashtable @{LogName='System'; Id=7045} -MaxEvents 10
```

**5. Scope.** Search the SIEM for the same download URL, the same file hash, or `winword.exe` spawning a shell on any other host in the last 30 days.

**Linux variant.** An alert shows an unfamiliar `curl | sh` from a web server account. You check:

```text
$ ps -eo pid,ppid,user,etime,cmd --sort=start_time | tail -n 15
$ ls -l /proc/2291/exe /proc/2291/cwd
lrwxrwxrwx 1 www-data www-data 0 Nov 23 02:14 /proc/2291/exe -> /tmp/.x/kworker (deleted)
$ crontab -u www-data -l
*/5 * * * * /tmp/.x/kworker >/dev/null 2>&1
```

A binary named like a kernel thread, running from `/tmp`, deleted after launch and restarted by cron: persistence plus defense evasion in four lines.

## Comparing the two platforms for triage

| Question | Windows | Linux |
| --- | --- | --- |
| Who logged in? | Security 4624, 4625 | `auth.log`, `secure`, `last`, `lastb` |
| What started? | Security 4688, Sysmon 1 | auditd `execve`, `ps`, `/proc` |
| What starts at boot? | Services, Run keys, tasks | systemd, cron, rc scripts |
| Who has admin? | Local Administrators group | `sudo` group, `sudoers`, UID 0 |
| What is listening? | `netstat -ano`, `Get-NetTCPConnection` | `ss -tulpn` |

:::predict Evidence: an office document starts PowerShell, the decoded command retrieves remote content, and a process with a misleading name runs from a temporary directory on Linux. What should the analyst establish before cleanup?
Preserve the process tree, command line, paths, hashes, relevant logs, and current connections, then search for the same indicators on other hosts. These facts support suspicious execution and persistence. Document missing telemetry and avoid treating the tool name alone as proof.
:::
```oca-lab
{
  "id": "cysa-11b-process-triage",
  "type": "branch",
  "title": "Triage an unexpected process",
  "start": "parent",
  "nodes": {
    "parent": {
      "prompt": "EDR records winword.exe starting PowerShell on a user laptop. What is the best first triage step?",
      "choices": [
        {
          "label": "Preserve the process record and collect its command line, parent, path, signature, and time.",
          "verdict": "best",
          "outcome": "The analyst has evidence to assess execution and can continue into scoped host review.",
          "explain": "A document spawning a shell is suspicious, but context and preserved details are needed to judge it.",
          "next": "scope"
        },
        {
          "label": "Delete the document and restart the laptop immediately.",
          "verdict": "avoid",
          "outcome": "Volatile context may be lost before the event is understood.",
          "explain": "Preserve relevant evidence and follow the incident process before cleanup."
        }
      ]
    },
    "scope": {
      "prompt": "The command line and file hash are preserved. What should you check next to determine whether the event is limited to this laptop?",
      "choices": [
        {
          "label": "Assume one alert means one affected host and close the case.",
          "verdict": "avoid",
          "outcome": "Related activity may remain undetected.",
          "explain": "Scope requires checking available records across other hosts."
        },
        {
          "label": "Search authorized SIEM and EDR records for the same hash, parent-child pattern, and destination across the fleet.",
          "verdict": "best",
          "outcome": "The team can identify related hosts and record the coverage limits.",
          "explain": "Fleet searches test scope using indicators from the preserved event."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Judging by name alone.** Malware copies legitimate names. Check path, signature, parent and hash.
- **Running tools on the suspect host that change evidence.** Prefer read-only collection and capture volatile data first (processes, connections) before rebooting or cleaning.
- **Stopping at the first persistence entry.** Attackers plant several. Remove one and the host returns next reboot.
- **Forgetting that logging is opt-in.** If 4688 command lines or script block logging are off, say so in the report and recommend enabling them.
- **Treating admin tools as proof of attack.** PowerShell, `psexec` and `wmic` are used by administrators too. Context and sequence decide.
:::

:::exam-lens Exam focus
- Identify abnormal parent-child process relationships and unexpected image paths.
- Name where persistence is stored on Windows and Linux and which logs show its creation.
- Choose the right log or command to answer a triage question on a given operating system.
- Explain why command-line and script logging matter for investigations.
- Understand file permissions, SUID and account files as privilege escalation clues.
:::

## Summary

- Triage starts with the process tree: parent, child, path, signature, command line.
- Persistence lives in registry run keys, services, scheduled tasks and WMI on Windows, and in cron, systemd, SSH keys and shell profiles on Linux.
- Encoded PowerShell and download cradles are common execution patterns (T1059.001).
- Read logs that exist, and note the ones that were never enabled.
- Look for several persistence mechanisms and scope the same indicator across the fleet.
