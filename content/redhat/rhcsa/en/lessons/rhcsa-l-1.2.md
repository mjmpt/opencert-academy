---
id: rhcsa-l-1.2
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-1.2]
lang: en
title: "Remote access with SSH and switching users and targets"
summary: "Access remote systems with SSH, switch users safely, and work with multi-user boot targets."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/ssh.1.html
    title: "ssh manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Secure Shell", "remote"]
  - url: https://man7.org/linux/man-pages/man8/sudo.8.html
    title: "sudo manual page (man7.org)"
    checked: 2026-12-11
    expect: ["sudo", "user"]
  - url: https://man.openbsd.org/ssh.1#G
    title: "OpenSSH effective client configuration"
    checked: 2026-12-23
    expect:
      - "print its configuration after evaluating"
  - url: https://man7.org/linux/man-pages/man1/su.1.html
    title: "util-linux su login environment"
    checked: 2026-12-23
    expect:
      - "login shell"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident Ticket: Hardened Server Access & Boot Target Repair
After a security hardening pass, `server1.example.com` stopped accepting password logins from admin workstations. You need to authenticate from the jump host using an Ed25519 SSH key pair, verify the remote host key fingerprint, pull `/var/tmp/diag.tar.gz` securely back to the jump host, run a health check under the `appuser` service account, and repair a broken boot target on the console so the host boots cleanly into `multi-user.target`.
:::

## Authenticating with OpenSSH and verifying host keys

The `ssh` client opens an encrypted session to `sshd`, authenticates the **server** first against `~/.ssh/known_hosts`, and then authenticates the **user** (via public-key cryptography or password, governed by `/etc/ssh/sshd_config` and `/etc/ssh/sshd_config.d/*.conf` directives such as `PermitRootLogin`, `PasswordAuthentication`, and `PubkeyAuthentication`).

### Diagnosing common SSH client failures

- **`REMOTE HOST IDENTIFICATION HAS CHANGED`**: the server's host key no longer matches `~/.ssh/known_hosts`. Confirm out-of-band whether the server was legitimately rebuilt before clearing the old entry with `ssh-keygen -R server1.example.com`.
- **Key ignored / password prompt loop**: `sshd` enforces strict permissions on key files (a conventional safe setup uses `0700` for `~/.ssh` and `0600` for private and authorized key files. Check the effective ownership and write permissions against the server policy). Run `ssh -vvv user@host` to see the exact authentication rejection reason.
- **Generating and installing keys cleanly**:

```bash
ssh-keygen -t ed25519 -C "admin@jump01"
ssh-copy-id -i ~/.ssh/id_ed25519.pub admin@server1.example.com
ssh -i ~/.ssh/id_ed25519 admin@server1.example.com 'hostname; id'
```

## Transferring files securely with `scp` and `sftp`

Both `scp` and `sftp` use the configured SSH listener, normally TCP 22, and the authentication methods allowed by the server:

- **`scp`** copies files or whole trees (`-r`) and preserves timestamps/modes (`-p`) in one command: `scp -i ~/.ssh/id_ed25519 admin@server1.example.com:/var/tmp/diag.tar.gz ~/diag.tar.gz`.
- **`sftp`** opens an interactive or batch (`-b`) file-transfer session supporting `ls`, `cd`, `get`, `put`, and `mkdir` on remote hosts where interactive shell access may be restricted.
- Always verify placement and integrity at the destination (`ls -lh` and `sha256sum`): an exit code of `0` only proves data arrived at whatever path you typed, not that you typed the graded destination directory.

## Crossing privilege boundaries with `su` and `sudo`

| Command | Password required | Environment & `$HOME` | Audit trail |
|---|---|---|---|
| `su -l appuser` | Target user's password (none if run as root) | Loads full **login shell** (`$HOME`, `$PATH`, `/etc/profile`) | Minimal (`su` PAM log) |
| `su appuser` | Target user's password | Keeps caller's current directory and many env vars | Minimal |
| `sudo <cmd>` | Caller's own password (or `NOPASSWD` rule) | Controlled by `/etc/sudoers` & `/etc/sudoers.d/*` | Full command logged in `journald` / `/var/log/secure` |
| `sudo -i` / `sudo -s` | Caller's password | Root login shell (`-i`) vs non-login shell (`-s`) | Logged session start |
| `sudo -u appuser <cmd>` | Caller's password (if permitted) | Executes single command as `appuser` | Full command logged |

Always run `id` and `whoami` after crossing a privilege boundary. Creating files inside `/home/appuser` while operating as `root` leaves `root:root` ownership behind, causing mysterious `Permission denied` errors when `appuser` later runs its service. Never edit `/etc/sudoers` directly with a raw editor: use `visudo` or `visudo -f /etc/sudoers.d/ops` so syntax validation runs before saving.

## Switching runtime vs default systemd targets

Systemd **targets** group service units into operational states (replacing legacy SysV runlevels):

| Systemd target | Operational state | Typical administrative use |
|---|---|---|
| `multi-user.target` | Full networking + multi-user console login, no GUI | Standard RHEL server default |
| `graphical.target` | `multi-user.target` + display manager (Wayland/GNOME) | Desktop or workstation default |
| `rescue.target` | Single-user root shell with basic local mounts | Repairing services, fstab, or authentication locally |
| `emergency.target` | Minimal root shell, root mount state depends on entry path | Severe boot failure where even basic init fails |

Two commands look similar and behave completely differently:

- **`systemctl isolate <target>`** transitions the **currently running** system immediately (stopping units not wanted by the new target, which can disconnect SSH sessions!).
- **`systemctl set-default <target>`** updates `/etc/systemd/system/default.target` symlink so the change takes effect on **next boot** and persists across reboots without altering the live session.

## End-to-end recovery workflow

```bash
# 1. Verify remote identity and pull diagnostic archive over SSH
ssh -i ~/.ssh/id_ed25519 admin@server1.example.com 'hostname && id'
scp -i ~/.ssh/id_ed25519 admin@server1.example.com:/var/tmp/diag.tar.gz ~/diag.tar.gz
sha256sum ~/diag.tar.gz

# 2. Run the app health check as appuser, with a login shell only if needed
sudo -u appuser /opt/app/healthcheck.sh
# Or as root:
su -l appuser -c '/opt/app/healthcheck.sh'

# 3. Inspect and set persistent default boot target on RHEL 10 server
systemctl get-default
sudo systemctl set-default multi-user.target
ls -l /etc/systemd/system/default.target

# 4. Only at local console during outage repair: switch running host to rescue
sudo systemctl isolate rescue.target
```

| Tool | Primary job | Common exam trap |
|---|---|---|
| `ssh -vvv` | Diagnose key/auth/host-key failures | Overly open `~/.ssh` permissions (`755` instead of `700`) |
| `scp` / `sftp` | Encrypted file transfer | Omitting destination path or forgetting `-r` for directories |
| `su -l` vs `su` | Switch identity | Dropping `-l` does not start a login environment |
| `sudo` / `visudo` | Delegated root execution | Editing `/etc/sudoers` without `visudo` syntax checks |
| `isolate` vs `set-default` | Runtime vs persistent boot target | Isolating `multi-user.target` without setting default fails after reboot |

## Confirm the local SSH configuration before attempting login

The OpenSSH client documents `ssh -G` to print the effective configuration for a host after matching local rules, without opening the remote session. Check the effective hostname, port, user, and identity files for the alias before troubleshooting authentication on the server. An SSH profile can send a short alias to a different username or a bastion path even when the learner expected a default connection.

```console
$ ssh -G admin@server1.example.com | grep -E '^(user|hostname|port|identityfile) '
```

The hostname above is a documentation example. Match it to the authorized host in the ticket before connecting. For transfers, confirm the verified remote host key separately from the account key used to log in. Test the service as the assigned user after switching identity and report the effective `id` and working directory. When the ticket is a boot-target repair, verify that your console belongs to the intended host before issuing a transition. A successful `get-default` establishes the configured target, while `is-active` checks a live target state within the current boot.

:::predict Predict before checking: the task calls for `multi-user.target` at each boot. You run `systemctl isolate multi-user.target` and confirm the GUI disappears. What target will the VM use at the next boot?
`systemctl isolate` changes the active target for this boot. The next boot still uses the configured default, `graphical.target` in this VM, unless a boot-time override is supplied. Run `systemctl set-default multi-user.target` to change the persistent default and verify it with `systemctl get-default`.
:::

:::warning Common SSH, privilege-switching, and target pitfalls
- **Clicking yes on a changed host key without checking**: defeats MITM protection; verify host rebuilds out of band before running `ssh-keygen -R`.
- **Creating files in a user's home directory while `root`**: breaks application writes and SSH keys until ownership is fixed with `chown`.
- **Running `systemctl isolate rescue.target` over SSH**: stops networking (`sshd`), locking you out of a remote VM without console access.
- **Forgetting `-l` (`--login`) in `su -l username`**: can preserve the current working directory and skips login environment initialization.
:::

:::exam-lens EX200 objective rhc-1.2 remote access & targets checklist
- Authenticate with OpenSSH keys (`ssh-keygen`, `ssh-copy-id`, strict `700`/`600` permissions, `known_hosts` verification) and transfer/verify files with `scp` and `sftp`.
- Switch users cleanly (`su -l`, `sudo`, `sudo -u`, `visudo`) and confirm identity with `id`.
- Distinguish `systemctl isolate` (immediate runtime switch) from `systemctl set-default` + `systemctl get-default` (persistent across reboot).
:::
