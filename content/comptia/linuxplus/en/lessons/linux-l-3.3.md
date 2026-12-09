---
id: linux-l-3.3
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-3.3]
lang: en
title: "Operating system hardening techniques"
summary: "Reduce attack surface by disabling unneeded services, securing SSH, restricting files, and applying kernel and update controls."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man5/sshd_config.5.html
    title: "sshd_config manual page (man7.org)"
    checked: 2026-12-09
    expect: ["sshd_config", "configuration file"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "ss manual page (man7.org)"
    checked: 2026-12-09
    expect: ["socket", "statistics"]
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["systemctl", "unit"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A security baseline review flags a newly built server: Telnet era services are still installed, SSH allows root login with passwords, world writable temporary files appear in application uploads, and security updates are months behind. The hardening ticket must disable unneeded services, tighten sshd_config with key only authentication for administrators, set sensible permissions on sensitive files, enable automatic security updates where appropriate, and document each change with its verification command. The team wants a repeatable baseline rather than a collection of one off tweaks, so each hardening item needs a before and after check.

## What you need to know

### Core ideas for this ticket


**Attack surface reduction**: Every listening service is reachable code, so disabling and removing unneeded daemons directly shrinks exposure. systemctl list-unit-files with state enabled shows what starts at boot, and ss shows what is actually listening now. List enabled services before disabling any of them.

**SSH hardening**: sshd_config options such as PermitRootLogin no, PasswordAuthentication no where keys are mandated, and AllowGroups restricting administrators reduce remote attack paths. Changes require sshd -t validation and a reload, with an existing session kept open until a new login is proven. Validate with sshd -t and keep a rescue session open.

**File permission hygiene**: Sensitive configuration should not be world readable, and uploads and temporary directories should not be world writable without the sticky bit. find with -perm can locate world writable files, and modes such as 600 for private keys are baseline expectations. Find world writable files with find -perm -0002.

| Control | Example | Verification |
|---|---|---|
| Disable service | systemctl disable --now telnet | ss no longer shows port |
| SSH keys only | PasswordAuthentication no | New key login succeeds |
| File modes | chmod 600 private key | stat shows 600 |
| Updates | unattended-upgrades | Pending upgrades listed |

### How the pieces fit together

**Security updates**: Debian unattended-upgrades and dnf-automatic apply security patches with policy choices about reboots and notifications. Patching cadence is a hardening control because known vulnerabilities persist on unpatched hosts regardless of firewall rules. State the update mechanism and reboot policy.

**Kernel and sysctl settings**: /etc/sysctl.d files tune runtime kernel parameters such as IP forwarding and protections against spoofed packets, applied with sysctl --system. Changes should be file based for persistence and verified with sysctl rather than only in the running session. Persist sysctl values in files, then verify live values.

**Account and service hygiene**: Hardening also covers removing unused accounts, setting password aging, and running services as dedicated users. A service account with a login shell and password is a removable standing credential that auditors flag. Audit local accounts during hardening reviews.

Start from the management plane the exam expects you to name correctly. Kernel objects, user space tools, configuration files, and running services are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check the daemon state for a service symptom, check the mount table for a path symptom, and check the socket address for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated files directly when a command is provided to manage them.

### Reading output and choosing safely

When you verify, look for three agreements: the configuration file says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many Linux settings are read once at start time, so a correct file with a stale daemon looks broken until the service is reloaded, while a running setting that was never saved looks fixed until reboot. Naming which of those three agreements failed tells you whether to edit, reload, or restart, instead of repeating the same command and hoping the output changes.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Validate the SSH configuration before reloading, prove listening services with ss, hunt for world writable files on the application filesystem, and read one kernel network protection value.

```bash
sudo sshd -t
sudo systemctl reload sshd || sudo systemctl reload ssh
sudo ss -tlnp
sudo find /srv -xdev -perm -0002 -print
sysctl net.ipv4.conf.all.rp_filter
```

sshd -t parses the configuration and reports syntax errors without dropping the running daemon, which is the safe gate before any reload. Reloading sshd applies the new authentication policy to new connections while existing sessions continue, and keeping one existing session open during the change protects against a lockout from a typo or a wrong key. ss -tlnp then proves which services still listen after disabled daemons are stopped, turning a service list into network evidence. The find command searches only the application filesystem with -xdev and prints world writable candidates for review rather than deleting blindly, since some shared directories legitimately use group write with the sticky bit. sysctl reads the reverse path filter value that the hardening file sets, so the file content and the live kernel value can be compared. The ticket should record each control with its before and after evidence: root login refused, password authentication refused for the test account, the unused service absent from ss output, and pending security updates applied or scheduled. Exam questions pair each control with its verification command, and distractors often swap them, such as using systemctl status to prove a file mode or editing sshd_config without testing syntax. The steady rule is validate, apply narrowly, verify from a fresh login or socket check, and keep a rescue path until verification passes.

## Common pitfalls

- **Editing sshd_config without sshd -t.** A syntax error can lock out every administrator at reload.
- **Closing your last session during SSH changes.** Keep a session open until a new login is proven.
- **Disabling services by name from memory.** List enabled units and listening sockets first.
- **chmod 777 on shared directories.** Use group ownership and the sticky bit deliberately.
- **Hardening without patching.** Known vulnerabilities remain the larger risk on stale hosts.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For operating system hardening techniques, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Attack surface reduction: List enabled services before disabling any of them.
- SSH hardening: Validate with sshd -t and keep a rescue session open.
- File permission hygiene: Find world writable files with find -perm -0002.
- Security updates: State the update mechanism and reboot policy.
- Kernel and sysctl settings: Persist sysctl values in files, then verify live values.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
