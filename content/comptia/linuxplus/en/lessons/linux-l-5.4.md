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
  - url: https://man.openbsd.org/ssh-keygen.1#l
    title: "OpenSSH public key fingerprint reference"
    checked: 2026-12-23
    expect:
      - "Show fingerprint of specified public key file"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Investigate unexpected access without losing evidence
A security ticket reports successful SSH logins at unusual hours for an administrator who is on leave, plus a new sudoers entry nobody recalls approving. The investigation must gather authentication evidence from journald and auth logs, inspect authorized_keys and account records for the named user, review sudo rights with sudo -l, scan for world writable or newly modified sensitive files, and preserve logs before any cleanup. The team also needs containment steps that do not destroy evidence: lock the suspect account, keep logs off the host copy intact, and record every investigative command with timestamps for the incident timeline.
:::

## Authentication records, account rights and containment

### SSH and PAM incident evidence

**Authentication logs**: SSH and login events appear in journald filtered by the unit and in /var/log/auth.log or secure on respective families, including accepted and failed attempts. Timestamps, source addresses, and authentication methods separate credential guessing from valid key use. Filter journald by sshd for login events.

**Account inspection**: getent passwd, passwd -S aging output, and authorized_keys contents show shells, expiry, locked state, and accepted keys for an account. An unexpected key or a shell changed from nologin is direct evidence, unlike neighbour symptoms. Inspect account records and keys together.

**Sudo review**: sudo -l -U user lists effective sudo rights, sudoers drop ins show textual grants, and audit logs record exercised sudo commands. A broad ALL entry or a new NOPASSWD rule is a finding even before misuse is proven. List sudo rights per user, not by memory.

| Evidence | Source | Question answered |
|---|---|---|
| Logins | journald sshd filter | Who authenticated and from where |
| Keys | authorized_keys | Which keys are accepted |
| Sudo rights | sudo -l -U | What may the account run |
| Recent changes | find -newer reference | What changed recently |

### Sudo policy and account controls

**File integrity clues**: find by modification time locates recently changed sensitive files, stat records ownership and mode changes, and package verification can flag altered system binaries on Debian and RHEL families. New world writable files in sensitive paths deserve immediate review. Find recent changes under sensitive paths.

**Preservation before cleanup**: Forensic value lives in logs, process listings, socket tables, and file timestamps, all of which change when an administrator starts deleting evidence to feel productive. Copy logs outward, snapshot listings, and timestamp notes come before remediation. Preserve evidence before remediation.

**Containment without destruction**: Locking a suspect account and disabling its keys stops further access while preserving files for analysis, as opposed to deleting the account and its history. Network containment decisions belong with the incident lead because they affect evidence generation too. Lock first, delete later if warranted.

## Correlate the SSH session with approved identity records

Pull todays SSH authentication outcomes, list the suspect sudo rights and SSH directory, find etc files changed since a stable reference file, and review the login history summary.

```bash
sudo journalctl -u sshd --since today --no-pager | grep -E 'Accepted|Failed' | tail -n 40
sudo -l -U contractor1
sudo ls -la /home/contractor1/.ssh/
sudo find /etc -type f -newermt '2026-12-23 01:00:00 UTC' -print | head -n 40
last -n 20 contractor1
```

The journal filter isolates Accepted and Failed authentication lines for the SSH unit today, giving source addresses and methods for the unusual hours pattern. sudo -l -U states the accounts effective privileges, so an unapproved sudoers entry becomes visible as granted rights rather than rumour. Listing the .ssh directory displays file names and metadata. Compare actual authorized key fingerprints through the approved key inventory. the find check lists files with modification times later than the selected time, a fast triage for the unapproved entry and any companions. last summarises login sessions from accounting records, corroborating or contradicting the journal view. Containment then locks the password with passwd -l, removes or disables the suspect keys through the incident process, and copies logs to protective storage before remediation edits. Every investigative command is recorded with its time so the timeline survives staff changes. Exam security scenarios test this evidence discipline: preserve first, attribute by log and account records, review sudo and keys together, and avoid rebooting or deleting accounts before evidence is captured. Options that reinstall services or delete the suspect account immediately are distractors even when they sound decisive, because they destroy the proof the incident review requires.

### Correlate a bounded time range and a public key fingerprint

Select the SSH service unit name used by the target distribution, then use a fixed timestamp with an explicit time zone. Collect the original log records under the incident policy before extracting lines for a report. A simple filter can omit earlier PAM or service messages that clarify the context. Keep that broader protected record available for the incident responder. Limit exports to service messages relevant to the authorized incident.

```console
$ sudo journalctl -u ssh.service --since '2026-12-23 01:00:00 UTC' --until '2026-12-23 03:00:00 UTC' --no-pager
$ sudo ssh-keygen -lf /home/contractor1/.ssh/authorized_keys
```

The OpenSSH manual documents the public key fingerprint command. The sample path applies only if the effective SSH configuration uses that authorization file. Some systems use a managed key command or certificates instead. Determine the configuration and protect the record before editing any authorization files. Compare public fingerprints with the approved inventory and the journal details available for the observed login. File modification time and file names are supporting clues and do not alone attribute a session.

If there is evidence of active unauthorized access, follow the incident containment procedures while preserving sufficient evidence. A password lock does not remove key-based credentials or end existing sessions. Use the approved account, key and session actions appropriate to that identity and preserve the named system's timeline. Document each action with its time so later reviewers can distinguish unexpected changes from the responder's own work.

For a service denial after hardening, inspect policy messages and file or unit metadata before adding permissions. Verify a known allowed and disallowed case after a narrowly reviewed fix. Keep the service security control active during verification so the result measures the proposed policy rather than an inadvertently relaxed environment. The original issue and any newly exposed implementation problem require separate evidence and closure decisions.

## Unreliable timelines and overwritten evidence

- **Deleting the suspect account first.** History, files, and key evidence are destroyed before attribution.
- **Checking only failed logins.** Accepted key logins at unusual hours are the key symptom.
- **Trusting remembered sudo rights.** sudo -l -U states effective grants per user.
- **Rebooting before capturing process and socket state.** Volatile evidence vanishes.
- **Keeping the only logs on the suspect host.** Copy logs to protective storage early.

:::exam-lens Choose evidence for access, privileges and attribution
Correlate service logs, authorized key enrollment and effective privileges. Preserve the original evidence and record which changes came from the responder.
:::

## Preserve the event and track containment

- Authentication logs: Filter journald by sshd for login events.
- Account inspection: Inspect account records and keys together.
- Sudo review: List sudo rights per user, not by memory.
- File integrity clues: Find recent changes under sensitive paths.
- Preservation before cleanup: Preserve evidence before remediation.
