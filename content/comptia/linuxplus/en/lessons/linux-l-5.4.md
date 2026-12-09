---
id: linux-l-5.4
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-5.4]
lang: en
title: "Troubleshooting security issues on Linux"
summary: "Investigate suspected compromise and access faults with auth logs, file permissions, sudo review, and audit evidence."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/journalctl.1.html
    title: "journalctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["journal", "messages"]
  - url: https://man7.org/linux/man-pages/man1/ssh.1.html
    title: "ssh manual page (man7.org)"
    checked: 2026-12-09
    expect: ["Secure Shell", "remote"]
  - url: https://man7.org/linux/man-pages/man8/sudo.8.html
    title: "sudo manual page (man7.org)"
    checked: 2026-12-09
    expect: ["sudo", "user"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A security ticket reports successful SSH logins at unusual hours for an administrator who is on leave, plus a new sudoers entry nobody recalls approving. The investigation must gather authentication evidence from journald and auth logs, inspect authorized_keys and account records for the named user, review sudo rights with sudo -l, scan for world writable or newly modified sensitive files, and preserve logs before any cleanup. The team also needs containment steps that do not destroy evidence: lock the suspect account, keep logs off the host copy intact, and record every investigative command with timestamps for the incident timeline.

## What you need to know

### Core ideas for this ticket


**Authentication logs**: SSH and login events appear in journald filtered by the unit and in /var/log/auth.log or secure on respective families, including accepted and failed attempts. Timestamps, source addresses, and authentication methods separate credential guessing from valid key use. Filter journald by sshd for login events.

**Account inspection**: getent passwd, passwd -S aging output, and authorized_keys contents show shells, expiry, locked state, and accepted keys for an account. An unexpected key or a shell changed from nologin is direct evidence, unlike neighbour symptoms. Inspect account records and keys together.

**Sudo review**: sudo -l -U user lists effective sudo rights, sudoers drop ins show textual grants, and audit logs record exercised sudo commands. A broad ALL entry or a new NOPASSWD rule is a finding even before misuse is proven. List sudo rights per user, not by memory.

| Evidence | Source | Question answered |
|---|---|---|
| Logins | journald sshd filter | Who authenticated and from where |
| Keys | authorized_keys | Which keys are accepted |
| Sudo rights | sudo -l -U | What may the account run |
| Recent changes | find -newer reference | What changed recently |

### How the pieces fit together

**File integrity clues**: find by modification time locates recently changed sensitive files, stat records ownership and mode changes, and package verification can flag altered system binaries on Debian and RHEL families. New world writable files in sensitive paths deserve immediate review. Find recent changes under sensitive paths.

**Preservation before cleanup**: Forensic value lives in logs, process listings, socket tables, and file timestamps, all of which change when an administrator starts deleting evidence to feel productive. Copy logs outward, snapshot listings, and timestamp notes come before remediation. Preserve evidence before remediation.

**Containment without destruction**: Locking a suspect account and disabling its keys stops further access while preserving files for analysis, as opposed to deleting the account and its history. Network containment decisions belong with the incident lead because they affect evidence generation too. Lock first, delete later if warranted.

Good practice is to treat every change as a small experiment with a rollback thought through in advance. Note the current value before you touch it, prefer a dry run or a validation mode where the tool offers one, and keep a second terminal or session open when the change could affect remote access. After the change, verify from a fresh shell rather than the shell that made the change, because cached environment, loaded modules, and already open sessions can hide a mistake. Finish by confirming permissions, ownership, and persistence across the expected restart path.

### Reading output and choosing safely

Document the verification in plain terms that another administrator can audit. State the command, the relevant line of output, and the expected condition. Avoid copying a full screen of output into a ticket when a status field, a counter, or a single log line proves the point. If verification fails, the next step is to narrow the layer again rather than widening the change. Repeated broad changes destroy the evidence you need and are a favourite trap in scenario questions.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Pull todays SSH authentication outcomes, list the suspect sudo rights and SSH directory, find etc files changed since a stable reference file, and review the login history summary.

```bash
sudo journalctl -u sshd --since today --no-pager | grep -E 'Accepted|Failed' | tail -n 40
sudo -l -U contractor1
sudo ls -la /home/contractor1/.ssh/
sudo find /etc -newer /etc/hostname -type f -print | head -n 40
last -n 20 contractor1
```

The journal filter isolates Accepted and Failed authentication lines for the SSH unit today, giving source addresses and methods for the unusual hours pattern. sudo -l -U states the accounts effective privileges, so an unapproved sudoers entry becomes visible as granted rights rather than rumour. Listing the .ssh directory with ownership and modes proves which keys exist and whether permissions invite tampering. find under /etc using a newer reference surfaces configuration files changed after the reference timestamp, a fast triage for the unapproved entry and any companions. last summarises login sessions from accounting records, corroborating or contradicting the journal view. Containment then locks the password with passwd -l, removes or disables the suspect keys through the incident process, and copies logs to protective storage before remediation edits. Every investigative command is recorded with its time so the timeline survives staff changes. Exam security scenarios test this evidence discipline: preserve first, attribute by log and account records, review sudo and keys together, and avoid rebooting or deleting accounts before evidence is captured. Options that reinstall services or delete the suspect account immediately are distractors even when they sound decisive, because they destroy the proof the incident review requires.

## Common pitfalls

- **Deleting the suspect account first.** History, files, and key evidence are destroyed before attribution.
- **Checking only failed logins.** Accepted key logins at unusual hours are the key symptom.
- **Trusting remembered sudo rights.** sudo -l -U states effective grants per user.
- **Rebooting before capturing process and socket state.** Volatile evidence vanishes.
- **Keeping the only logs on the suspect host.** Copy logs to protective storage early.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For troubleshooting security issues on linux, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Authentication logs: Filter journald by sshd for login events.
- Account inspection: Inspect account records and keys together.
- Sudo review: List sudo rights per user, not by memory.
- File integrity clues: Find recent changes under sensitive paths.
- Preservation before cleanup: Preserve evidence before remediation.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
