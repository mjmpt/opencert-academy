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
  - url: https://man7.org/linux/man-pages/man1/chage.1.html
    title: "shadow-utils chage manual"
    checked: 2026-12-23
    expect:
      - "Show account aging information"
  - url: https://docs.docker.com/engine/install/linux-postinstall/
    title: "Docker Engine Linux post-installation security notes"
    checked: 2026-12-23
    expect:
      - "root-level privileges"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A contractor needs time-limited build access
A new contractor needs a login on the build server for a fixed engagement, with a home directory, a company shell, and sudo rights limited to restarting one service. The administrator must create the account with useradd, set an initial password, add the user to the correct groups, and write a narrow sudoers rule rather than granting full administration. At the end of the engagement the account must be disabled cleanly, so the ticket also asks how to lock the password, expire the account, and remove files only after ownership is confirmed. A second ticket on the same host reports a user who can sudo to a root shell with no password prompt, which needs investigation before the contractor account is created.
:::

## Local identity, expiry and sudo boundaries

### Account tools and group membership

**Account records**: Local accounts are described by /etc/passwd for identity and shell, /etc/shadow for password hashes and aging, and /etc/group plus /etc/gshadow for group membership. Useradd and usermod edit those files coherently, while hand editing risks inconsistent entries. Manage accounts with useradd and usermod, not by editing shadow manually.

**Creating users**: useradd options such as -m for a home directory, -s for a login shell, -G for supplementary groups, and -u for a chosen identifier shape the account at creation. A system account uses -r where appropriate and should not have an interactive login shell unless the service requires one. State home, shell, and groups explicitly at creation.

**Password management**: passwd sets or changes a password and enforces aging policy from the shadow entry, while passwd -l locks an account and -e forces a change at next login. Locked accounts keep their files and configuration, unlike deleted accounts, which suits temporary disablement. Lock with passwd -l when the person may return.

| Setting | Tool | Verified by |
|---|---|---|
| Home and shell | useradd -m -s | getent passwd username |
| Password lock | passwd -l | passwd -S output |
| Groups | usermod -aG | id username |
| Sudo rule | visudo | sudo -l -U username |

### Password lifecycle and sudo

**Groups and membership**: Primary group membership is set at creation or with usermod -g, and supplementary groups use -aG so existing memberships are kept. The id and groups commands prove effective membership, including groups granted through sudo checks. Prove membership with id, not by reading one file.

**Sudo and sudoers**: sudo runs a command with higher privilege according to /etc/sudoers and its include directory, and visudo validates syntax before saving. Narrow rules name the user, host, runas user, and exact command, which is safer than granting ALL for every command. Edit sudo only through visudo with exact commands.

**Shells and account expiry**: The login shell in the account record controls interactive access, with /usr/sbin/nologin used for service accounts that must never log in interactively. chage manages password and account expiration dates separately from locking the password hash. Combine nologin shells with locked passwords for services.

## Provision the account and review exact rights

Create the account with its home directory, shell, and supplementary group in one reviewed command, set the password interactively, then validate any sudoers drop in with visudo before relying on it.

```bash
sudo useradd -m -s /bin/bash -G builders contractor1
sudo passwd contractor1
sudo usermod -aG report-readers contractor1
id contractor1
sudo visudo -f /etc/sudoers.d/contractor1
```

useradd with -m creates the home directory, -s sets the Bash login shell, and -G adds the supplementary builders group without disturbing the primary group choice. Setting the password through passwd prompts without echoing the secret into shell history or ticket text, and usermod -aG appends the already approved report-readers group while preserving existing memberships, unlike usermod -G alone which replaces the supplementary list. The id output proves primary and supplementary membership from the systems own view, which is the evidence to paste into the ticket. The sudoers drop in is edited with visudo -f for that specific file, so a syntax error is caught before sudo is used, and the rule should name only the service restart command rather than a shell. Verification continues with sudo -l -U contractor1 to list what the account may run, and a test login confirms the home directory and shell work. On departure, the clean sequence is passwd -l, chage -E 0 to expire the account, removal of sudo rights, and review of any other authentication or running sessions before account deletion under the retention policy. Exam scenarios test exactly that ordering, because deleting the account record can make later ownership review harder, and removing the home directory is a separate choice.

### Keep the service exception narrow

Set the end date from the approved engagement and inspect it with `chage --list`. This is a local account policy view. Confirm whether other authentication services or credentials can still grant access, and follow the site's offboarding process for those sources too. Use individual credentials and preserve numeric ownership in the ticket before retiring the account.

```console
$ sudo chage --expiredate 2027-01-31 contractor1
$ sudo chage --list contractor1
$ sudo -l -U contractor1
```

In this example an approved suffix date is set explicitly. Check the recorded account expiry separately from password expiry, which can require a password change without necessarily ending all authorized access. Docker documents that membership in the group that controls a rootful Docker daemon grants root-level privileges. The reporting group in this ticket has file access only and is unrelated to Docker administration. Keep the contractor out of groups that carry privileges beyond the approved service operation.

For the sudoers entry, use the system's actual absolute executable path and the exact fixed arguments for the permitted service. A user allowed to restart a service must not be able to rewrite its unit, executable, dependencies or privileged configuration. Review ownership along those paths. Run `visudo` with syntax checking for the combined policy, and inspect `sudo -l -U contractor1` in case a group grants an additional command through a different entry. A narrow line can coexist with a broad rule elsewhere.

When removing access, distinguish the account record from existing sessions and files. Disable access through all applicable authentication mechanisms, revoke related permissions and close active sessions according to policy. Document who should receive the working files and check ownership before deleting the account. Audit logs and account data have separate retention rules, so retain approved records independently of the account itself.

## Overprivileged groups and incomplete offboarding

- **Editing /etc/shadow by hand.** Use passwd and chage so aging fields and hashes stay consistent.
- **Granting sudo ALL.** Name the exact commands the role needs and validate with visudo.
- **Using usermod -G without -a.** That replaces supplementary groups and can silently remove needed membership.
- **Deleting users to disable them temporarily.** Locking and expiring preserve files and history for return visits.
- **Leaving a login shell on service accounts.** Service accounts should use nologin and a locked password.

:::exam-lens Account expiry and command authorization
Separate supplementary group replacement from appending a group. Verify locally authorized sudo commands and the account expiry date before starting a new login.
:::

## Verify the contractor can do the approved task

- Account records: Manage accounts with useradd and usermod, not by editing shadow manually.
- Creating users: State home, shell, and groups explicitly at creation.
- Password management: Lock with passwd -l when the person may return.
- Groups and membership: Prove membership with id, not by reading one file.
- Sudo and sudoers: Edit sudo only through visudo with exact commands.
