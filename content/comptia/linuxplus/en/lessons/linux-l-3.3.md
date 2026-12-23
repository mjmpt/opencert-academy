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
  - url: https://www.freedesktop.org/software/systemd/man/257/systemd-analyze.html
    title: "systemd security analyzer, version 257"
    checked: 2026-12-23
    expect:
      - "offline security review of the specified unit files"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Turn a server baseline into repeatable checks
A security baseline review flags a newly built server: Telnet era services are still installed, SSH allows root login with passwords, world writable temporary files appear in application uploads, and security updates are months behind. The hardening ticket must disable unneeded services, tighten sshd_config with key only authentication for administrators, set sensible permissions on sensitive files, enable automatic security updates where appropriate, and document each change with its verification command. The team wants a repeatable baseline rather than a collection of one off tweaks, so each hardening item needs a before and after check.
:::

## Patch scope, service exposure and SSH defaults

### Services, users and shared directories

**Attack surface reduction**: Every listening service is reachable code, so disabling and removing unneeded daemons directly shrinks exposure. systemctl list-unit-files with state enabled shows what starts at boot, and ss shows what is actually listening now. List enabled services before disabling any of them.

**SSH hardening**: sshd_config options such as PermitRootLogin no, PasswordAuthentication no where keys are mandated, and AllowGroups restricting administrators reduce remote attack paths. Changes require sshd -t validation and a reload, with an existing session kept open until a new login is proven. Validate with sshd -t and keep a rescue session open.

**File permission hygiene**: Sensitive configuration should not be world readable, and uploads and temporary directories should not be world writable without the sticky bit. find with -perm can locate world writable files, and modes such as 600 for private keys are baseline expectations. Find world writable files with find -perm -0002.

| Control | Example | Verification |
|---|---|---|
| Disable service | systemctl disable --now telnet | ss no longer shows port |
| SSH keys only | PasswordAuthentication no | New key login succeeds |
| File modes | chmod 600 private key | stat shows 600 |
| Updates | unattended-upgrades | Pending upgrades listed |

### SSH configuration and updates

**Security updates**: Debian unattended-upgrades and dnf-automatic apply security patches with policy choices about reboots and notifications. Patching cadence is a hardening control because known vulnerabilities persist on unpatched hosts regardless of firewall rules. State the update mechanism and reboot policy.

**Kernel and sysctl settings**: /etc/sysctl.d files tune runtime kernel parameters such as IP forwarding and protections against spoofed packets, applied with sysctl --system. Changes should be file based for persistence and verified with sysctl rather than only in the running session. Persist sysctl values in files, then verify live values.

**Account and service hygiene**: Hardening also covers removing unused accounts, setting password aging, and running services as dedicated users. A service account with a login shell and password is a removable standing credential that auditors flag. Audit local accounts during hardening reviews.

## Audit the configuration and run a controlled login test

Validate the SSH configuration before reloading, prove listening services with ss, hunt for world writable files on the application filesystem, and read one kernel network protection value.

```bash
sudo sshd -t
systemctl list-unit-files ssh.service sshd.service
# Reload the unit verified for this distribution once syntax passes.
sudo ss -tlnp
sudo find /srv -xdev -perm -0002 -print
sysctl net.ipv4.conf.all.rp_filter
```

sshd -t parses the configuration and reports syntax errors without dropping the running daemon, which is the safe gate before any reload. Reloading sshd applies the new authentication policy to new connections while existing sessions continue, and keeping one existing session open during the change protects against a lockout from a typo or a wrong key. ss -tlnp then proves which services still listen after disabled daemons are stopped, turning a service list into network evidence. The find command searches only the application filesystem with -xdev and prints world writable candidates for review rather than deleting blindly, since some shared directories intentionally allow wider writes and use the sticky bit to restrict deletion. sysctl reads the reverse path filter value that the hardening file sets, so the file content and the live kernel value can be compared. The ticket should record each control with its before and after evidence: root login refused, password authentication refused for the test account, the unused service absent from ss output, and pending security updates applied or scheduled. Exam questions pair each control with its verification command, and distractors often swap them, such as using systemctl status to prove a file mode or editing sshd_config without testing syntax. The steady rule is validate, apply narrowly, verify from a fresh login or socket check, and keep a rescue path until verification passes.

### Check an application unit's sandboxing without starting it

On systemd 257, the security analyzer can read an offline service file using `--offline=yes`. Use a representative staging copy of the proposed unit so the target can be assessed before installation. The analyzer lists exposure-related settings and a calculated score. That score focuses on systemd-scoped controls. It does not independently establish that a daemon validates user input, uses a constrained database account, or accepts requests only through the intended endpoint.

```console
$ systemd-analyze security --offline=yes ./staging-report.service
```

Use the reported controls as a review aid rather than applying every suggestion mechanically. For example, a write restriction on the filesystem can be appropriate for a read-only service but still needs a writable location for an approved output job. Compare the documented directories and permissions with the real executable's role. Verify that every required file can still be accessed under the service identity and that temporary or output files are still created correctly.

For SSH, locate the actual distro unit before issuing a reload. Chaining a second service action when the first fails may hide a real configuration or policy error. Confirm the daemon's syntax and loaded settings on the target, keep an established administrative session, then test a new connection through the approved path. Record the user, source segment, point in time and method. Confirm that a permitted key succeeds and an explicitly disallowed login is refused in a controlled check.

Pair service exposure and patch evidence. A package version from the supported archive confirms what code is installed, while the running process and socket show whether the changed service was restarted or removed from its old address. A controlled reboot is warranted only where a kernel or launch-time change requires it. Record the specific requirement and the follow-up check in the operational ticket.

## Partial reloads and overstated hardening scores

- **Editing sshd_config without sshd -t.** A syntax error can lock out every administrator at reload.
- **Closing your last session during SSH changes.** Keep a session open until a new login is proven.
- **Disabling services by name from memory.** List enabled units and listening sockets first.
- **chmod 777 on shared directories.** Use group ownership and the sticky bit deliberately.
- **Hardening without patching.** Known vulnerabilities remain the larger risk on stale hosts.

:::exam-lens Confirm effective daemon exposure
Use per-control verification for service exposure, patch state and SSH settings. Confirm both effective settings and an actual permitted client operation.
:::

## Record controls against tested operating needs

- Attack surface reduction: List enabled services before disabling any of them.
- SSH hardening: Validate with sshd -t and keep a rescue session open.
- File permission hygiene: Find world writable files with find -perm -0002.
- Security updates: State the update mechanism and reboot policy.
- Kernel and sysctl settings: Persist sysctl values in files, then verify live values.
