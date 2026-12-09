---
id: linux-l-2.2
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-2.2]
lang: en
title: "Local account management: users, groups, passwords, and sudo"
summary: "Create and modify local users and groups, manage passwords and shells, and grant least privilege sudo access safely."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/useradd.8.html
    title: "useradd manual page (man7.org)"
    checked: 2026-12-09
    expect: ["user account", "shell"]
  - url: https://man7.org/linux/man-pages/man1/passwd.1.html
    title: "passwd manual page (man7.org)"
    checked: 2026-12-09
    expect: ["passwd", "password"]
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

A new contractor needs a login on the build server for a fixed engagement, with a home directory, a company shell, and sudo rights limited to restarting one service. The administrator must create the account with useradd, set an initial password, add the user to the correct groups, and write a narrow sudoers rule rather than granting full administration. At the end of the engagement the account must be disabled cleanly, so the ticket also asks how to lock the password, expire the account, and remove files only after ownership is confirmed. A second ticket on the same host reports a user who can sudo to a root shell with no password prompt, which needs investigation before the contractor account is created.

## What you need to know

### Core ideas for this ticket


**Account records**: Local accounts are described by /etc/passwd for identity and shell, /etc/shadow for password hashes and aging, and /etc/group plus /etc/gshadow for group membership. Useradd and usermod edit those files coherently, while hand editing risks inconsistent entries. Manage accounts with useradd and usermod, not by editing shadow manually.

**Creating users**: useradd options such as -m for a home directory, -s for a login shell, -G for supplementary groups, and -u for a chosen identifier shape the account at creation. A system account uses -r where appropriate and should not have an interactive login shell unless the service requires one. State home, shell, and groups explicitly at creation.

**Password management**: passwd sets or changes a password and enforces aging policy from the shadow entry, while passwd -l locks an account and -e forces a change at next login. Locked accounts keep their files and configuration, unlike deleted accounts, which suits temporary disablement. Lock with passwd -l when the person may return.

| Setting | Tool | Verified by |
|---|---|---|
| Home and shell | useradd -m -s | getent passwd username |
| Password lock | passwd -l | passwd -S output |
| Groups | usermod -aG | id username |
| Sudo rule | visudo | sudo -l -U username |

### How the pieces fit together

**Groups and membership**: Primary group membership is set at creation or with usermod -g, and supplementary groups use -aG so existing memberships are kept. The id and groups commands prove effective membership, including groups granted through sudo checks. Prove membership with id, not by reading one file.

**Sudo and sudoers**: sudo runs a command with higher privilege according to /etc/sudoers and its include directory, and visudo validates syntax before saving. Narrow rules name the user, host, runas user, and exact command, which is safer than granting ALL for every command. Edit sudo only through visudo with exact commands.

**Shells and account expiry**: The login shell in the account record controls interactive access, with /usr/sbin/nologin used for service accounts that must never log in interactively. chage manages password and account expiration dates separately from locking the password hash. Combine nologin shells with locked passwords for services.

Start from the management plane the exam expects you to name correctly. Kernel objects, user space tools, configuration files, and running services are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check the daemon state for a service symptom, check the mount table for a path symptom, and check the socket address for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated files directly when a command is provided to manage them.

### Reading output and choosing safely

When you verify, look for three agreements: the configuration file says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many Linux settings are read once at start time, so a correct file with a stale daemon looks broken until the service is reloaded, while a running setting that was never saved looks fixed until reboot. Naming which of those three agreements failed tells you whether to edit, reload, or restart, instead of repeating the same command and hoping the output changes.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Create the account with its home directory, shell, and supplementary group in one reviewed command, set the password interactively, then validate any sudoers drop in with visudo before relying on it.

```bash
sudo useradd -m -s /bin/bash -G builders contractor1
sudo passwd contractor1
sudo usermod -aG docker contractor1
id contractor1
sudo visudo -f /etc/sudoers.d/contractor1
```

useradd with -m creates the home directory, -s sets the Bash login shell, and -G adds the supplementary builders group without disturbing the primary group choice. Setting the password through passwd prompts without echoing the secret into shell history or ticket text, and usermod -aG appends the docker group while preserving existing memberships, unlike usermod -G alone which replaces the supplementary list. The id output proves primary and supplementary membership from the systems own view, which is the evidence to paste into the ticket. The sudoers drop in is edited with visudo -f for that specific file, so a syntax error is caught before sudo is used, and the rule should name only the service restart command rather than a shell. Verification continues with sudo -l -U contractor1 to list what the account may run, and a test login confirms the home directory and shell work. On departure, the clean sequence is passwd -l, chage -E 0 to expire the account, removal of sudo rights, and only then userdel with files after ownership of home contents is reviewed. Exam scenarios test exactly that ordering, because deleting the account first destroys the audit trail and any files owned by the identifier.

## Common pitfalls

- **Editing /etc/shadow by hand.** Use passwd and chage so aging fields and hashes stay consistent.
- **Granting sudo ALL.** Name the exact commands the role needs and validate with visudo.
- **Using usermod -G without -a.** That replaces supplementary groups and can silently remove needed membership.
- **Deleting users to disable them temporarily.** Locking and expiring preserve files and history for return visits.
- **Leaving a login shell on service accounts.** Service accounts should use nologin and a locked password.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For local account management: users, groups, passwords, and sudo, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Account records: Manage accounts with useradd and usermod, not by editing shadow manually.
- Creating users: State home, shell, and groups explicitly at creation.
- Password management: Lock with passwd -l when the person may return.
- Groups and membership: Prove membership with id, not by reading one file.
- Sudo and sudoers: Edit sudo only through visudo with exact commands.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
