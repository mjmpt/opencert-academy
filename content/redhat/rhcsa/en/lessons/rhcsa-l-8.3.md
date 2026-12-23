---
id: rhcsa-l-8.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-8.3]
lang: en
title: "Key-based SSH authentication"
summary: "Configure key-based SSH authentication with correct client keys, server authorised_keys, permissions, and daemon settings."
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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Security Hardening Ticket: Key-Only SSH Rollout Without Self-Lockout
Security policy requires retiring interactive SSH passwords across RHEL 10 servers in favor of **Ed25519 key-based authentication**. During a previous trial, two administrators locked themselves out because `~/.ssh` permissions were too permissive and passwords were disabled before key authentication was tested in a separate session. You will generate and install keys cleanly, enforce strict ownership and modes, configure `/etc/ssh/sshd_config.d/`, validate syntax with `sshd -t` and `sshd -T`, and prove key-only login safely.
:::

## Public-key cryptography and strict OpenSSH file permissions

Key-based authentication splits trust cleanly: the **private key** (`~/.ssh/id_ed25519`) stays strictly on the client workstation (ideally protected by a passphrase and cached in `ssh-agent`), while the **public key** (`~/.ssh/id_ed25519.pub`) is appended to the remote user's `~/.ssh/authorized_keys`.

Because `sshd` enforces `StrictModes yes` by default, **loose permissions or wrong ownership silently disable public-key login** (visible immediately in `ssh -vvv` or `/var/log/secure` / `journalctl -u sshd`):

| Path | Location | Required owner | Maximum permitted mode |
|---|---|---|---|
| `~` (user home dir) | Server | `<user>` | `0755` or `0700` (**never** group/world writable `g+w`/`o+w`) |
| `~/.ssh` | Client & server | `<user>` | **`0700`** (`drwx------`) |
| `~/.ssh/authorized_keys` | Server | `<user>` | **`0600`** (`-rw-------`) |
| `~/.ssh/id_ed25519` (private key) | Client only | `<user>` | **`0600`** (`-rw-------`) |
| `~/.ssh/id_ed25519.pub` (public key) | Client | `<user>` | `0644` (`-rw-r--r--`) |

If you copy a public key onto a server manually as `root`, always fix ownership (`chown -R admin:admin /home/admin/.ssh`), modes (`chmod 700` / `chmod 600`), and SELinux context (`restorecon -Rv /home/admin/.ssh` -> `ssh_home_t`). Using `ssh-copy-id` handles directory creation, permissions, and SELinux contexts automatically. When diagnosing a refused public key during an incident, inspect the client side with `ssh -vvv admin@server1` and the server side with `sudo journalctl -u sshd -n 20` simultaneously so you immediately distinguish wrong local key paths from server-side `StrictModes` or SELinux rejections.

## Hardening `sshd` cleanly with drop-in files on RHEL 10

RHEL 10 includes `/etc/ssh/sshd_config.d/*.conf` **at the top** of `/etc/ssh/sshd_config`. Because OpenSSH uses **first-match-wins** semantics (the exact opposite of `sudoers`!), a lower-numbered drop-in file such as `/etc/ssh/sshd_config.d/10-hardening.conf` cleanly overrides defaults later in `/etc/ssh/sshd_config` and `50-redhat.conf`:

```text
# /etc/ssh/sshd_config.d/10-hardening.conf
PubkeyAuthentication yes
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin prohibit-password
```

Always check the **effective merged configuration** that `sshd` will actually enforce using **`sudo sshd -T`** (and validate syntax with **`sudo sshd -t`** before reloading!).

### Using `ssh-agent` for passphrase-protected keys

Protect workstation private keys with a strong passphrase so a stolen laptop never exposes servers, then load the decrypted key into memory once per session with `ssh-agent`:

```bash
eval "$(ssh-agent -s)"
ssh-add ~/.ssh/id_ed25519
ssh-add -l
```

For unattended automation scripts that require a passphrase-less key, restrict blast radius inside the server's `~/.ssh/authorized_keys` entry using prefix options such as `from="10.20.0.10",command="/usr/local/bin/backup-pull.sh",no-port-forwarding,no-pty ssh-ed25519 AAAA...`. Document which automation keys are permitted in `/etc/ssh/sshd_config.d/` and rotate them on a fixed schedule just like service passwords.

## Safe five-step key-only rollout (zero self-lockout)

**Keep an existing root/sudo SSH session open** throughout the entire change until step 5 succeeds in a brand-new terminal:

```bash
# 1. Generate Ed25519 key pair on the client workstation
ssh-keygen -t ed25519 -f ~/.ssh/id_ed25519 -C "admin@workstation"

# 2. Install the public key onto server1 cleanly
ssh-copy-id -i ~/.ssh/id_ed25519.pub admin@server1.example.com

# 3. Prove key-only login works BEFORE disabling passwords (BatchMode disables prompts)
ssh -o BatchMode=yes -i ~/.ssh/id_ed25519 admin@server1.example.com 'hostname && whoami'

# 4. On server1: write drop-in, validate syntax + effective config, then reload (preserves active sessions)
sudo tee /etc/ssh/sshd_config.d/10-hardening.conf >/dev/null <<'EOF'
PubkeyAuthentication yes
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin no
EOF
sudo sshd -t
sudo sshd -T | grep -iE '^(pubkeyauthentication|passwordauthentication|permitrootlogin)'
sudo systemctl reload sshd

# 5. From a NEW client terminal: confirm key login succeeds AND password-only login is refused
ssh -o BatchMode=yes -i ~/.ssh/id_ed25519 admin@server1.example.com 'echo key-ok'
ssh -o PubkeyAuthentication=no -o PreferredAuthentications=password admin@server1.example.com
```

| Verification command | What it proves |
|---|---|
| `sudo sshd -t` | Zero syntax errors across `sshd_config` and all drop-ins |
| `sudo sshd -T \| grep -i passwordauth` | Effective winning value after first-match drop-in resolution |
| `ssh -o BatchMode=yes user@host whoami` | Non-interactive key authentication works without password fallback |
| `ls -ldZ ~/.ssh ~/.ssh/authorized_keys` | Modes (`700`/`600`), owner, and `ssh_home_t` SELinux label are intact |

:::predict Predict before checking: you add `PasswordAuthentication no` at the **bottom** of `/etc/ssh/sshd_config`, reload `sshd`, and still get prompted for a password when connecting from a host without keys. Checking `/etc/ssh/sshd_config.d/` reveals `50-cloud-init.conf` containing `PasswordAuthentication yes`. Why did your edit fail?
OpenSSH applies **first-match-wins** order, and `/etc/ssh/sshd_config` loads `Include /etc/ssh/sshd_config.d/*.conf` at the top of the file. `50-cloud-init.conf` matched `PasswordAuthentication yes` first and ignored your later line. Place overrides in an early drop-in like `/etc/ssh/sshd_config.d/10-hardening.conf` and verify with **`sudo sshd -T`**.
:::

:::warning Common key-based SSH rollout pitfalls
- **Disabling `PasswordAuthentication` before testing `BatchMode=yes` in a fresh session**: locks out administrators immediately if key modes or SELinux labels are wrong.
- **Forgetting `restorecon -Rv ~/.ssh` when copying `authorized_keys` manually**: a mislabeled `authorized_keys` file (`default_t` instead of `ssh_home_t`) is blocked silently by SELinux in Enforcing mode.
- **Putting an override in `99-custom.conf` when `50-cloud-init.conf` already sets the directive**: remember OpenSSH is **first-match-wins**; verify the actual active directive with `sudo sshd -T`.
- **Copying private keys (`id_ed25519`) onto target servers**: only the `.pub` public key ever belongs on remote servers.
:::

:::exam-lens EX200 objective rhc-8.3 SSH key auth checklist
- Generate Ed25519/RSA keys (`ssh-keygen`), distribute public keys (`ssh-copy-id`), and enforce strict permissions (`~/.ssh` `0700`, `authorized_keys` `0600`, private key `0600`, `ssh_home_t` SELinux label).
- Harden `sshd` via early `/etc/ssh/sshd_config.d/*.conf` drop-ins (`PubkeyAuthentication`, `PasswordAuthentication`, `PermitRootLogin`), verify with `sshd -t` and `sshd -T`, and reload safely (`systemctl reload sshd`).
- Prove passwordless key access (`ssh -o BatchMode=yes`) and password rejection in fresh sessions.
:::
