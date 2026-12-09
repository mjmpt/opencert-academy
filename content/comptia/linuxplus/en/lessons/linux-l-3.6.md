---
id: linux-l-3.6
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-3.6]
lang: en
title: "Compliance, audit, and logging procedures"
summary: "Apply compliance baselines, enable auditd and centralized logging, protect logs, and prepare evidence for reviews."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/journalctl.1.html
    title: "journalctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["journal", "messages"]
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["systemctl", "unit"]
  - url: https://man7.org/linux/man-pages/man5/shadow.5.html
    title: "shadow manual page (man7.org)"
    checked: 2026-12-09
    expect: ["shadow", "password"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An external auditor asks for evidence that administrative actions are logged, sensitive files are not world readable, and security updates happen on schedule. The administrator must show auditd rules for privileged commands, journald persistence and forwarding settings, file permission scans, and patch records for the quarter. The ticket also asks how logs are protected from tampering on the host and how long evidence is retained. The goal is a compliance pack a reviewer can check without interviewing every administrator, covering the Linux systems in scope rather than one showcase server.

## What you need to know

### Core ideas for this ticket


**Baselines and standards**: Compliance frameworks such as CIS benchmarks translate security goals into checkable settings for accounts, services, permissions, and logging. A baseline is useful when each control maps to a command that reports pass or fail state on the host. Map every control to a verifiable command.

**auditd**: Linux auditd records system calls and file access events according to rules in /etc/audit/rules.d, queryable with ausearch and aureport. Rules commonly watch privileged binaries, identity files, and configuration paths that changes must be attributed. Load rules with augenrules and test with ausearch.

**Journal persistence**: journald can store logs persistently under /var/log/journal when configured, forwarding to files, rsyslog, or a remote collector. Volatile journals lose evidence at reboot, which breaks investigations that span a restart. Set Storage=persistent for audit relevant hosts.

| Evidence | Source | Reviewer check |
|---|---|---|
| Privileged actions | auditd rules and ausearch | Who ran sudo and when |
| System logs | journald persistent files | Survives reboot |
| File permissions | find permission scans | No world writable secrets |
| Patch state | apt or dnf history | Security updates applied |

### How the pieces fit together

**Log protection and retention**: Log files under /var/log are owned by root or the syslog user with restricted modes, rotated by logrotate, and ideally forwarded off host before a compromise can edit them. Retention periods must satisfy the policy while the disk stays sized for the volume. Rotate, restrict, and forward important logs.

**Evidence collection**: Auditors accept command output, configuration files, and timestamps that show state at a point in time, such as systemctl status, sshd -t, audit reports, and package histories. Evidence should be collected after changes and dated, not reconstructed from memory months later. Collect dated evidence at change time.

**Patch and configuration records**: Patch compliance is proven with package manager history and upgrade reports, while configuration compliance is proven with the files and validation commands from the hardening tickets. The same records support incident timelines when a vulnerability disclosure arrives. Keep package history queryable per host.

Work in a fixed order: confirm the ticket symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because Linux tools often report different layers at once. A service can be enabled yet inactive, a filesystem can be mounted yet full, and a route can exist while the neighbour is down. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.

### Reading output and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a mount that is not in the boot configuration, a service that is enabled but not started, or a rule added to the wrong runtime set will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the parent directory of a new mount, the other users in a group you modified, or the other zones on the same firewall host.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Confirm auditd is enabled, search todays privileged events by key, check journal disk usage and persistence directory, and sample package history for patch evidence.

```bash
sudo auditctl -s
sudo ausearch -k privilege -ts today
journalctl --disk-usage
ls -l /var/log/journal/
sudo dnf history list | head -n 15
```

auditctl -s reports whether auditing is enabled and its queue state, which is the first gate because rules on a disabled daemon record nothing. ausearch filtered by the privilege key and todays date retrieves the privileged command events the rules were written to capture, giving attributed evidence rather than a raw log dump. journalctl --disk-usage and the listing of /var/log/journal show whether persistent storage exists and how much space logs consume, tying retention to disk planning. Package history completes the compliance pack by showing which updates were applied and when, on RHEL family hosts through dnf history and on Debian family hosts through apt logs and dpkg records. Gaps found during collection, such as a volatile journal or a missing audit rule for sudoers edits, become tickets with owners rather than audit surprises. Exam scenarios test the vocabulary of evidence: enabled versus installed, persistent versus volatile storage, and rules loaded versus rules written. They also test retention reasoning, where keeping logs only on a host an attacker controls weakens every other control. Forwarding logs off host and protecting local copies with restrictive permissions close that loop.

## Common pitfalls

- **Writing audit rules without loading them.** augenrules must load the rule files into the kernel.
- **Volatile journal storage for audit hosts.** Evidence disappears at reboot without persistent configuration.
- **Keeping the only logs on the compromised host.** Forward important logs to a collector.
- **Reconstructing evidence during the audit.** Collect dated output during changes.
- **Ignoring log disk usage.** Unbounded journals fill the root filesystem.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For compliance, audit, and logging procedures, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Baselines and standards: Map every control to a verifiable command.
- auditd: Load rules with augenrules and test with ausearch.
- Journal persistence: Set Storage=persistent for audit relevant hosts.
- Log protection and retention: Rotate, restrict, and forward important logs.
- Evidence collection: Collect dated evidence at change time.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
