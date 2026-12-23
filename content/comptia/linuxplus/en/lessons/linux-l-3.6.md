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
  - url: https://www.man7.org/linux/man-pages/man8/ausearch.8.html
    title: "Linux audit event searching and interpretation"
    checked: 2026-12-23
    expect:
      - "Search for an event based on the given key string"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief An auditor asks to trace an administrative change
An external auditor asks for evidence that administrative actions are logged, sensitive files are not world readable, and security updates happen on schedule. The administrator must show auditd rules for privileged commands, journald persistence and forwarding settings, file permission scans, and patch records for the quarter. The ticket also asks how logs are protected from tampering on the host and how long evidence is retained. The goal is a compliance pack a reviewer can check without interviewing every administrator, covering the Linux systems in scope rather than one showcase server.
:::

## Kernel audit, journal persistence and patch evidence

### Audit rules and log ownership

**Baselines and standards**: Compliance frameworks such as CIS benchmarks translate security goals into checkable settings for accounts, services, permissions, and logging. A baseline is useful when each control maps to a command that reports pass or fail state on the host. Map every control to a verifiable command.

**auditd**: Linux auditd records system calls and file access events according to rules in /etc/audit/rules.d, queryable with ausearch and aureport. Rules commonly watch privileged binaries, identity files, and configuration paths that changes must be attributed. Load rules with augenrules and test with ausearch.

**Journal persistence**: journald can store logs persistently under /var/log/journal when configured, forwarding to files, rsyslog, or a remote collector. Volatile journals lose evidence at reboot, which breaks investigations that span a restart. Set Storage=persistent for audit relevant hosts.

| Evidence | Source | Reviewer check |
|---|---|---|
| Privileged actions | auditd rules and ausearch | Who ran sudo and when |
| System logs | journald persistent files | Survives reboot |
| File permissions | find permission scans | No world writable secrets |
| Patch state | apt or dnf history | Security updates applied |

### Retention, forwarding and patch state

**Log protection and retention**: Log files under /var/log are owned by root or the syslog user with restricted modes, rotated by logrotate, and ideally forwarded off host before a compromise can edit them. Retention periods must satisfy the policy while the disk stays sized for the volume. Rotate, restrict, and forward important logs.

**Evidence collection**: Auditors accept command output, configuration files, and timestamps that show state at a point in time, such as systemctl status, sshd -t, audit reports, and package histories. Evidence should be collected after changes and dated, not reconstructed from memory months later. Collect dated evidence at change time.

**Patch and configuration records**: Patch compliance is proven with package manager history and upgrade reports, while configuration compliance is proven with the files and validation commands from the hardening tickets. The same records support incident timelines when a vulnerability disclosure arrives. Keep package history queryable per host.

## Recover one complete event and prove retention

Confirm auditd is enabled, search todays privileged events by key, check journal disk usage and persistence directory, and sample package history for patch evidence.

```bash
sudo auditctl -s
sudo ausearch -k privilege -ts today
journalctl --disk-usage
ls -l /var/log/journal/
sudo dnf history list | head -n 15
```

auditctl -s reports whether auditing is enabled and its queue state, which is the first gate because the audit status can expose whether kernel auditing is enabled and whether backlog or lost records affect coverage. ausearch filtered by the privilege key and todays date retrieves the privileged command events the rules were written to capture, giving attributed evidence rather than a raw log dump. journalctl --disk-usage reports journal disk use and listing /var/log/journal checks for a persistent storage directory, tying retention to disk planning. Package history completes the compliance pack by showing which updates were applied and when, on RHEL family hosts through dnf history and on Debian family hosts through apt logs and dpkg records. Gaps found during collection, such as a volatile journal or a missing audit rule for sudoers edits, become tickets with owners rather than audit surprises. Exam scenarios test the vocabulary of evidence: enabled versus installed, persistent versus volatile storage, and rules loaded versus rules written. They also test retention reasoning, where keeping logs only on a host an attacker controls weakens every other control. Forwarding logs off host and protecting local copies with restrictive permissions close that loop.

### Read the records belonging to one event

The Linux audit tools group related kernel audit records under a common event ID. The `ausearch` manual describes looking up records by the rule key and by event number. When you need to show who made a change, select the event for a single authorized test action, then collect its related records. Keep the audit user identity and process's effective account distinct so the evidence can show both the initiating account and any approved privilege transition.

```console
$ sudo ausearch --key privilege --start today --interpret
```

The key `privilege` must match a rule loaded by the organization, and the time range should represent the scheduled test. If the current rule set uses another key, query that key. The interpreting option can resolve numeric identities using the host's available account database, so preserve the original numeric identifiers for historical evidence when users or groups may have changed. Share only the records required to demonstrate the policy and keep the raw archive in the organization's protected evidence store.

A readable journal directory does not prove that the configured retention period is met. Verify the oldest retained time, whether records persisted across a known reboot, and the receiving system's record for one timestamped test event. Review rotation and storage pressure separately. Forwarding configured on the sending side does not establish that the receiver indexed or retained the event. Use approved read-only queries on both sides to check the same identifier.

Package history supports a separate patching claim. Record the target version from the approved release notice, the installed package version, and any required reboot evidence if the package does not affect a currently running process until restart. A report that counts successful transactions alone can miss a patch exclusion or a pending reload. Give the auditor the link needed to trace each control to its supporting record and assign an owner to any remaining coverage gap.

## Missing events and misleading service logs

- **Writing audit rules without loading them.** augenrules must load the rule files into the kernel.
- **Volatile journal storage for audit hosts.** Evidence disappears at reboot without persistent configuration.
- **Keeping the only logs on the compromised host.** Forward important logs to a collector.
- **Reconstructing evidence during the audit.** Collect dated output during changes.
- **Ignoring log disk usage.** Unbounded journals fill the root filesystem.

:::exam-lens Rules loaded versus meaningful coverage
Confirm that the relevant audit rule generated an attributable event. Verify log rotation, forwarding receipt and applied package state as separate controls.
:::

## Document evidence and open compliance gaps

- Baselines and standards: Map every control to a verifiable command.
- auditd: Load rules with augenrules and test with ausearch.
- Journal persistence: Set Storage=persistent for audit relevant hosts.
- Log protection and retention: Rotate, restrict, and forward important logs.
- Evidence collection: Collect dated evidence at change time.
