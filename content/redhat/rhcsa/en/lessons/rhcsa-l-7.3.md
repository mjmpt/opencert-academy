---
id: rhcsa-l-7.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-7.3]
lang: en
title: "Privileged access with sudo"
summary: "Configure privileged access through sudo and the wheel group with safe sudoers editing."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/sudo.8.html
    title: "sudo manual page (man7.org)"
    checked: 2026-12-11
    expect: ["sudo", "user"]
  - url: https://man7.org/linux/man-pages/man8/useradd.8.html
    title: "useradd manual page (man7.org)"
    checked: 2026-12-11
    expect: ["user account", "shell"]
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/security_hardening/managing-sudo-access
    title: "RHEL 10 scoped sudo policy"
    checked: 2026-12-23
    expect:
      - "specific options and arguments"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Least-Privilege Ticket: Scoped Web-Admin Sudo Rules & Wheel Audit
Web engineers in group `webadmins` need to restart and inspect `httpd.service` without receiving full root shells, while senior sysadmin `bob` needs full administrative access via `wheel`. Meanwhile, an audit requires confirming exact effective privileges per user and verifying that every privileged invocation is logged in `/var/log/secure` and `journald`.
:::

## How `/etc/sudoers` and `/etc/sudoers.d/` rules work

`sudo` delegates specific root (or alternate-user) commands under policy defined in `/etc/sudoers` and drop-in files under **`/etc/sudoers.d/`** (always prefer drop-ins over editing `/etc/sudoers` directly so OS updates never conflict).

Every sudoers rule follows one strict syntax:

```text
WHO       WHERE=(RUNAS_USER:RUNAS_GROUP)   [TAG:]   COMMANDS
%webadmins ALL=(root)                      /usr/bin/systemctl restart httpd.service, /usr/bin/systemctl --no-pager status httpd.service
```

- **`%groupname`** matches every member of a Linux group (leading `%` is mandatory for groups; omit `%` for individual usernames).
- **`ALL=(root)`**: applies on all hosts and permits running as `root` (use `ALL=(ALL)` to allow `-u <anyuser>`).
- **`NOPASSWD:`**: skips the caller's password prompt (omit for standard password-authenticated sudo).
- **`COMMANDS`**: always specify **full absolute binary paths** (`/usr/bin/systemctl`, discovered with `which systemctl`) and exact allowed arguments.
- **Last match wins**: when multiple rules match a user (for example a group rule and a later drop-in rule), **the last matching rule in file/lexicographical order wins**.

### The `wheel` group on RHEL 10

RHEL ships `/etc/sudoers` with `%wheel ALL=(ALL) ALL` enabled by default. Adding a user to `wheel` (`sudo usermod -aG wheel bob`) therefore grants **full password-authenticated root privilege**. Reserve wheel membership for roles that require full administrator access. Review the effective policy before granting a scoped operator group any additional rights.

### Safe editing and permissions on drop-in files

Never edit sudoers files with plain `vim` or `echo >>` without validation: a single syntax typo breaks `sudo` for **everyone** on the system. Always edit with **`visudo`** or **`visudo -f /etc/sudoers.d/webadmins`** (which validates syntax before saving) or verify existing files with **`visudo -c`**. Drop-in files under `/etc/sudoers.d/` must be owned by `root:root`, have mode **`0440`**, and must **not** contain periods (`.`) or end in `~` (sudo silently ignores filenames containing `.` or `~`).

## Exact argument matching, `secure_path`, and auditing

1. **Exact arguments**: permitting `/usr/bin/systemctl restart httpd.service` allows **only** that exact invocation; `sudo /usr/bin/systemctl stop httpd` or `sudo /usr/bin/systemctl restart sshd` is denied cleanly. Prefer exact arguments, and select commands whose built-in behavior cannot exceed the role being delegated.
2. **`Defaults secure_path`**: `/etc/sudoers` enforces a clean `PATH` (`/sbin:/bin:/usr/sbin:/usr/bin`), explaining why custom scripts in `/usr/local/bin` may require full paths under `sudo`.
3. **Audit trail**: inspect the configured sudo logging destination to verify recorded identity, timestamp, target user and command.

## Implementing, verifying, and revoking sudo rules

```bash
# 1. Create a scoped drop-in safely with visudo (syntax-checked on save)
sudo visudo -f /etc/sudoers.d/webadmins
# Content:
# %webadmins ALL=(root) /usr/bin/systemctl restart httpd.service, /usr/bin/systemctl --no-pager status httpd.service

# 2. Validate ALL sudoers files and confirm drop-in permissions (0440)
sudo chmod 0440 /etc/sudoers.d/webadmins
sudo visudo -c

# 3. Inspect effective privileges granted to alice (member of webadmins) and bob (wheel)
sudo usermod -aG webadmins alice
sudo usermod -aG wheel bob
sudo -l -U alice
sudo -l -U bob

# 4. Test BOTH positive (allowed) and negative (denied) edges as alice
sudo -l -U alice -- /usr/bin/systemctl --no-pager status httpd.service
sudo -l -U alice -- /usr/bin/systemctl stop httpd.service

# 5. Inspect sudo audit logs
sudo journalctl _COMM=sudo -n 10 --no-pager
sudo grep 'sudo:' /var/log/secure | tail -n 5
```

To **revoke** privileges cleanly, remove the user from `wheel` (`sudo gpasswd -d bob wheel`) or delete `/etc/sudoers.d/webadmins`, clear cached credentials if needed (`sudo -k`), and re-verify via `sudo -l -U <user>`. When auditing an inherited server, always run `sudo grep -rnvE '^\s*(#|$)' /etc/sudoers /etc/sudoers.d/` so every active privilege grant across the main policy and all drop-in files appears in one concise report. Confirm that no overly broad `NOPASSWD: ALL` rules remain outside approved automation or exam specifications.

| Sudo administration task | Command | Proof |
|---|---|---|
| Edit drop-in safely | `sudo visudo -f /etc/sudoers.d/ops` | `visudo -c` reports `parsed OK` |
| List a user's exact sudo grants | `sudo -l -U alice` | Lists matching rules & commands |
| Grant full admin via wheel | `sudo usermod -aG wheel bob` | `id bob` + `sudo -l -U bob` |
| Audit sudo usage | `journalctl _COMM=sudo` / `/var/log/secure` | User, target, command logged |
| Revoke wheel membership | `sudo gpasswd -d bob wheel` | `sudo -l -U bob` shows not allowed |

## Validate the authorization without executing the denied action

Red Hat's RHEL 10 sudo guidance recommends restricting permitted commands by both executable path and arguments. Query the effective policy from an approved administrator context. Sudo's list mode can check whether a specific command invocation is permitted without running it. That is safer than testing a denial with a command that would stop a production service if another rule unexpectedly allowed it.

```console
$ sudo -l -U alice -- /usr/bin/systemctl --no-pager status httpd.service
$ sudo -l -U alice -- /usr/bin/systemctl stop httpd.service
```

A listed restart rule is still a privilege boundary. Verify that the delegated group cannot edit the service unit, the selected executable, or other privileged inputs that the service loads during startup. Review every source of matching privileges, including group membership and policy from another authorized provider when used. A scoped rule can coexist with a broader grant. Test a harmless permitted command in the user's intended environment only after checking the effective rule.

Run `visudo -c` to validate the installed syntax and include structure. Check file mode and ownership against the system's sudo policy. A clean parser result establishes that the rules can be read, while `sudo -l` is the authorization evidence for this user. Record both before and after revocation, with the time and group membership observed from a fresh session. Journal attribution may depend on the organization's sudo logging policy, so trace one approved action through the configured destination instead of assuming every command was retained.

When checking group membership after a revocation, release or review any active privileged sessions under the site's access procedure. A policy edit does not retrospectively undo commands already performed.

:::predict Predict before checking: you create `/etc/sudoers.d/webadmins.conf` using `visudo -f /etc/sudoers.d/webadmins.conf`, run `visudo -c` (which reports OK), yet `sudo -l -U alice` shows zero privileges for `alice`. Why did `sudo` ignore your rule file?
By design (`#includedir /etc/sudoers.d`), `sudo` **silently skips any filename containing a dot (`.`) or ending in `~`** so backup and RPM `.rpmnew` files never load accidentally. Rename the file to `/etc/sudoers.d/webadmins` (no `.conf` extension) and re-verify with `sudo -l -U alice`.
:::

:::warning Common sudo configuration pitfalls
- **Putting a `.conf` extension on `/etc/sudoers.d/` files**: files containing a period are silently ignored by `#includedir`.
- **Omitting `%` in front of a group name**: `webadmins ALL=...` matches a user literally named `webadmins`, not members of group `webadmins`.
- **Editing `/etc/sudoers` directly with `vim`**: a syntax typo breaks `sudo` across the host; always use `visudo` and verify with `visudo -c`.
- **Forgetting that last match wins**: if a later drop-in grants `PASSWD: ALL` after an earlier `NOPASSWD:` line, the later rule overrides it.
:::

:::exam-lens EX200 objective rhc-7.3 sudo & wheel checklist
- Configure `wheel` membership (`usermod -aG wheel`) and scoped `/etc/sudoers.d/<name>` drop-ins (no dots, mode `0440`) using `visudo -f` and `visudo -c`.
- Master rule syntax (`user` vs `%group`, `ALL=(ALL)`, `NOPASSWD:`, absolute command paths + exact arguments) and last-match precedence.
- Verify effective grants (`sudo -l -U <user>`), test positive and negative command boundaries, audit logs (`/var/log/secure`, `journalctl _COMM=sudo`), and revoke cleanly.
:::
