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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A storage server stops accepting interactive logins after a hardening change. The administrator must reach it from a jump host, authenticate without a password prompt loop, copy a diagnostic bundle back, and later work at the console across runlevels while a service misbehaves. SSH client configuration, key handling, and user switching are daily tools, and each has a failure mode that looks like a server outage until the client side is examined.

## What you need to know

### SSH authenticates the client and identifies the server

The ssh client connects to the Secure Shell server, verifies the server host key against known_hosts, and authenticates the user, commonly by key pair or password. Host key warnings mean the server identity presented differs from the stored expectation: a rebuilt host, a changed address, or an impostor. Blindly accepting new keys defeats the protection. Key authentication uses a private key on the client and permission restricted files on the server. Password authentication remains for first access and break-glass paths, governed by server configuration such as PermitRootLogin and PasswordAuthentication.

Treat host key changes as identity questions, not prompts to click through.

### Copying files uses the same secure channel

scp copies files over SSH, and sftp provides an interactive or batch file transfer session over the same encrypted connection. Recursive options, preserved attributes, and explicit remote paths avoid surprises. Transferring diagnostics from many servers uses the same discipline: verify the host, authenticate correctly, confirm destination paths, then verify sizes or checksums after transfer. Exam tasks check file presence and content on the target system, so a transfer that silently wrote to the wrong directory scores zero regardless of a clean exit code.

Verify transferred files at the destination by name, size, and content. Exit codes alone prove transmission, not placement.

### Switching users is an audited privilege boundary

su changes identity to another account, with root usually required to switch without a password. sudo executes one command or a shell with root privileges under policy in sudoers, leaving an audit trail. Prefer sudo for single operations and su for deliberate administrative shells, each time-boxed. Switching users changes environment, home directory resolution, and file ownership of anything created afterwards. Files created while root in a user directory cause later permission failures that look mysterious until ownership is inspected.

Know which user you are before creating files. Check id and whoami at privilege boundaries.

### Boot targets group services by purpose

Systemd targets replace runlevels: graphical and multi-user are the persistent login targets, rescue and emergency are recovery states, and poweroff, reboot, and halt end operation. Isolating a target at runtime starts its unit set and stops conflicting units, a powerful diagnostic act that can log out sessions. Setting the default target changes what boots next time. Multi-user means console and network services without the graphical display manager. Administrators isolate to rescue to repair a system that cannot reach normal login, then reset the default before rebooting into production.

Isolating targets acts now. Setting the default acts at next boot. Confusing them strands systems.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the hardened server recovery access and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Reach a hardened server by SSH, transfer diagnostics, and operate across targets.

1. Confirm host key fingerprints through a trusted channel before first connection.
2. Connect with key authentication and verify the remote identity with hostname and id.
3. Copy the diagnostic bundle back with scp and verify its checksum on the jump host.
4. Switch to a service account with su for the repair task, then return to your own user.
5. Isolate the rescue target to repair the login fault, then set the default target back to multi-user.

```bash
ssh -i ~/.ssh/id_ed25519 admin@server1.example.com 'hostname; id'
scp server1.example.com:/var/tmp/diag.tar.gz ~/diag.tar.gz
sha256sum ~/diag.tar.gz
su - appuser -c '/opt/app/healthcheck.sh'
systemctl get-default
systemctl isolate rescue.target
```

Each step verifies identity rather than assuming it: host key, remote hostname, checksum, current user, and current default target. The isolate command demonstrates the power and the risk: it transitions the running system immediately, which is exactly the recovery tool needed and exactly why it is deliberate.

| Tool | Purpose | Watch out for |
|---|---|---|
| ssh | Remote shell with host verification | Host key changes mean identity questions |
| scp / sftp | File transfer over SSH | Wrong destination paths |
| su | Switch user shell | Environment and ownership changes |
| sudo | Single privileged command under policy | Policy decides what is permitted |
| systemctl isolate | Enter target state now | Sessions and services change immediately |

## Common pitfalls

- **Accepting changed host keys blindly.** The warning is the protection working. Verify out of band.
- **Creating files as the wrong user.** Root-owned files in user directories break later logins. Check id first.
- **Confusing isolate with set-default.** One acts now, the other at boot. Both mistakes strand systems.
- **Password prompts looping.** Key permissions or agent issues mimic server failure. Fix client side and test verbosely.
- **Transferring without verifying placement.** Exit zero with files in the wrong directory scores nothing. Confirm destination state.

## Exam focus

- Connect with SSH and verify server identity before trusting it.
- Transfer files with scp or sftp and verify destination content.
- Switch users with su or sudo deliberately and track identity.
- Distinguish isolating targets from setting the default target.

## Summary

- The hardened server recovery access comes first: read the current state before changing anything.
- **SSH authenticates the client and identifies the server**: The ssh client connects to the Secure Shell server, verifies the server host key against known_hosts, and authenticates the user, commonly by key pair or password.
- **Copying files uses the same secure channel**: scp copies files over SSH, and sftp provides an interactive or batch file transfer session over the same encrypted connection.
- **Switching users is an audited privilege boundary**: su changes identity to another account, with root usually required to switch without a password.
- **Boot targets group services by purpose**: Systemd targets replace runlevels: graphical and multi-user are the persistent login targets, rescue and emergency are recovery states, and poweroff, reboot, and halt end operation.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
