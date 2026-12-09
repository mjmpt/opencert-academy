---
id: linux-l-3.4
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-3.4]
lang: en
title: "Account hardening and password best practices"
summary: "Harden local and remote accounts with strong authentication, aging policies, lockout awareness, and SSH key management."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man5/shadow.5.html
    title: "shadow manual page (man7.org)"
    checked: 2026-12-09
    expect: ["shadow", "password"]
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

An audit finds shared administrator passwords, a service account with a password that never expires, and SSH private keys copied between laptops without passphrases. The account hardening ticket must set password aging for human accounts, lock unused accounts, require new passwords at next login for shared credentials after rotation, and document SSH key handling for administrators. The team also needs guidance on sudo password prompts and on removing a departed administrators access completely, including keys, sudo rules, and group memberships, without breaking service accounts that share names in scripts.

## What you need to know

### Core ideas for this ticket


**Password strength and storage**: Strong passwords are long unique passphrases hashed in /etc/shadow with modern one way functions, never stored in scripts or tickets. chage -l shows aging fields per account, and passwd -e forces a change at next login after a suspected compromise. Rotate shared passwords and force change with passwd -e.

**Aging policy**: chage sets maximum days between changes, minimum days, warning periods, and account expiry dates in the shadow entry. Aging applies human accountability, while service accounts often use locked passwords plus key or token authentication instead. Separate human aging from service account handling.

**Locking and disabling**: passwd -l prefixes the hash to lock password login, chage -E 0 expires the account, and usermod -L does the same locking through account tools. Key based SSH access must also be removed or disabled when departure is permanent, because locking the password does not remove authorized_keys entries. Remove keys and sudo rights on departure.

| Control | Command | Effect |
|---|---|---|
| Force password change | passwd -e user | Change at next login |
| Set aging | chage -M 90 user | Expires in 90 days |
| Lock account | passwd -l user | Password login refused |
| Key permissions | chmod 700 and 600 | SSH accepts keys |

### How the pieces fit together

**SSH key management**: Private keys stay on the administrator device protected by a passphrase managed by an agent, public keys are installed in ~/.ssh/authorized_keys with mode 600 and directory mode 700. Copying a private key between machines destroys accountability because actions cannot be attributed to one person. Share public keys, never private keys.

**Sudo accountability**: Sudo prompts for the invoking users password by default and logs commands through the journal and audit subsystem. NOPASSWD entries remove that checkpoint and should be reserved for tightly scoped automation commands with absolute paths. Avoid broad NOPASSWD grants.

**Session and login controls**: PAM modules can enforce password quality, history, and limits such as concurrent sessions, configured in /etc/pam.d and /etc/security/limits.conf. Fail2ban style tools may throttle repeated SSH failures, complementing rather than replacing strong authentication. Pair PAM policy with network throttling where needed.

Good practice is to treat every change as a small experiment with a rollback thought through in advance. Note the current value before you touch it, prefer a dry run or a validation mode where the tool offers one, and keep a second terminal or session open when the change could affect remote access. After the change, verify from a fresh shell rather than the shell that made the change, because cached environment, loaded modules, and already open sessions can hide a mistake. Finish by confirming permissions, ownership, and persistence across the expected restart path.

### Reading output and choosing safely

Document the verification in plain terms that another administrator can audit. State the command, the relevant line of output, and the expected condition. Avoid copying a full screen of output into a ticket when a status field, a counter, or a single log line proves the point. If verification fails, the next step is to narrow the layer again rather than widening the change. Repeated broad changes destroy the evidence you need and are a favourite trap in scenario questions.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Inspect aging, force a password change at next login, set a 90 day maximum with a seven day warning, and prepare a restrictive .ssh directory for key based access.

```bash
sudo chage -l contractor1
sudo passwd -e contractor1
sudo chage -M 90 -W 7 contractor1
install -d -m 700 -o contractor1 -g contractor1 /home/contractor1/.ssh
sudo -u contractor1 ssh-keygen -t ed25519 -f /home/contractor1/.ssh/id_ed25519
```

chage -l prints the password and account aging fields so policy decisions rest on current values rather than guesses. passwd -e marks the shared credential for forced change, and chage -M 90 with -W 7 then bounds future passwords to ninety days with a week of warnings, which matches the audit finding. Creating the .ssh directory with mode 700 owned by the account prevents the permission failures that make SSH reject keys, and generating an ed25519 key pair as that user keeps private key ownership correct. In a real deployment the private key would remain on the administrators device and only the public key would be installed, an accountability point the ticket must state explicitly. Departure handling reverses the hardening in order: remove sudo rules, remove authorized keys, lock the password, expire the account, and rotate any shared secrets the person knew. Exam scenarios test the difference between locking a password and removing keys, between aging a human password and locking a service account, and between passphrase protected keys and copied private keys with no protection. They also test sudo prompt behaviour, where NOPASSWD is acceptable only for narrow automation and never as a convenience default for administrators.

## Common pitfalls

- **Sharing private SSH keys.** Accountability requires one private key per person and device.
- **Locking the password but leaving keys.** Authorized keys still permit key login until removed.
- **Storing passwords in scripts.** Use locked service accounts and protected credential stores.
- **Setting aging on service accounts blindly.** Locked passwords plus keys suit services better.
- **Forgetting sudo removal on departure.** Group membership and sudoers entries persist after passwd -l.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For account hardening and password best practices, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Password strength and storage: Rotate shared passwords and force change with passwd -e.
- Aging policy: Separate human aging from service account handling.
- Locking and disabling: Remove keys and sudo rights on departure.
- SSH key management: Share public keys, never private keys.
- Sudo accountability: Avoid broad NOPASSWD grants.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
