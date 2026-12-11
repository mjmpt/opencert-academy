---
id: rhcsa-l-7.1
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-7.1]
lang: en
title: "Local user accounts and password aging"
summary: "Create, delete, and modify local user accounts, and manage passwords and password aging for local users."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/useradd.8.html
    title: "useradd manual page (man7.org)"
    checked: 2026-12-11
    expect: ["user account", "shell"]
  - url: https://man7.org/linux/man-pages/man1/passwd.1.html
    title: "passwd manual page (man7.org)"
    checked: 2026-12-11
    expect: ["passwd", "password"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A new engineer needs an account today, a contractor needs removal at contract end, and an auditor finds three service accounts with passwords that never expire. The administrator creates accounts with correct shells and home directories, sets initial passwords, applies aging policy through chage, and later disables access cleanly by locking rather than deleting evidence. Account lifecycle operations are graded by /etc/passwd, /etc/shadow, and home directory state together.

## What you need to know

### useradd creates the account structure

useradd creates the /etc/passwd entry with a chosen shell, home directory, and primary group. Options such as -m create the home, -s sets the login shell, -u and -G assign IDs and supplementary groups, and -c adds the GECOS comment. Defaults come from /etc/login.defs and useradd configuration. Creating an account without a home or with a wrong shell produces logins that fail mysteriously. Setting the initial password separately with passwd or chpasswd establishes credentials, with forcing change at first login via passwd -e for new human accounts. Exam verification reads id username output plus passwd and shadow entries.

Account creation is structure plus credentials. Verify both with id and passwd entries.

### usermod modifies without recreating

usermod alters shells, groups, home locations, and comments on existing accounts. Group changes use -G for supplementary sets and -g for the primary group, with combinations that surprise the careless. Appending supplementary groups correctly uses --append -G membership additions without dropping existing memberships. Comment and shell changes audit well. Locking and reactivating with passwd -l and -u preserves the account record while denying password login. Expiry of the account itself uses chage -E or usermod --expiredate, distinct from password aging.

Append deliberately. Replacing supplementary groups by accident revokes access silently.

### Password aging lives in chage and shadow fields

chage displays and sets maximum days, minimum days, warning periods, and expiry dates per account, readable in /etc/shadow aging fields. passwd -S summarises account password status for audits. Policy defaults in login.defs shape new accounts. Service accounts that must not expire interact with audit findings that demand expiration: the resolution is documented exceptions or key-only authentication, not permanent passwords by habit. Exam tasks set specific aging values and verify with chage -l output, field precision being the grade.

Verify aging with chage -l, not memory. Shadow fields are the graded state.

### Deletion choices preserve or erase history

userdel removes the passwd and shadow entries, by default leaving the home directory. userdel -r removes the home and mail spool as well. Deleting a user who owns running processes or files owned across the system creates UID orphan risk, where files owned by the deleted UID linger. Disabling by locking password and expiring the account preserves forensic continuity during investigations. The contractor ending follows lock, verify no sessions, then delete with home removal per retention policy. Graded end state checks account absence or lock status exactly as tasked, so the verb chosen matters.

Delete, lock, or expire deliberately per retention need. userdel -r is irreversible home removal.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the new engineer and contractor accounts and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Provision, age, and retire local accounts correctly.

1. Create the engineer account with home, shell, group, and forced password change.
2. Set password aging policy for the service accounts per audit requirements.
3. Lock the contractor account at contract end and confirm sessions are gone.
4. Delete the contractor account with home removal per policy.
5. Verify passwd, shadow aging fields, and id output for every account state.

```bash
useradd -m -s /bin/bash -G wheel,devops jsmith
passwd jsmith
passwd -e jsmith
chage -M 90 -m 7 -W 14 svcbackup
chage -l svcbackup
passwd -S svcbackup
passwd -l contractor1
usermod --expiredate 1 contractor1
userdel -r contractor1
```

Creation bundles structure options before credentials, forced change protects first login, and chage sets aging fields verified through chage -l and passwd -S. Retirement proceeds lock, expire, delete in that order, preserving options until each step verifies. The graded artefacts are passwd entries, shadow aging fields, and home directory presence.

| Operation | Command | Verify |
|---|---|---|
| Create account | useradd -m -s shell -G groups name | id name, passwd entry |
| Set initial password | passwd name | passwd -S status |
| Password aging | chage -M -m -W name | chage -l fields |
| Lock account | passwd -l name | Shadow locked marker prefix |
| Delete with home | userdel -r name | id fails, home absent |

## Common pitfalls

- **Accounts without homes or wrong shells.** Logins fail weirdly. Set -m and -s deliberately.
- **usermod -G without append.** Existing supplementary groups vanish. Use --append for additions.
- **Aging left at defaults unexamined.** Audits grade shadow fields. Set and verify with chage -l.
- **Deleting investigation accounts.** Locks preserve evidence. Delete only per retention decision.
- **Initial passwords never forced to change.** Shared starters persist. passwd -e on creation.

## Exam focus

- Create accounts with correct structure and credentials.
- Modify accounts and groups without accidental revocation.
- Manage password aging and verify shadow state.
- Lock, expire, and delete accounts by retention intent.

## Summary

- The new engineer and contractor accounts comes first: read the current state before changing anything.
- **useradd creates the account structure**: useradd creates the /etc/passwd entry with a chosen shell, home directory, and primary group.
- **usermod modifies without recreating**: usermod alters shells, groups, home locations, and comments on existing accounts.
- **Password aging lives in chage and shadow fields**: chage displays and sets maximum days, minimum days, warning periods, and expiry dates per account, readable in /etc/shadow aging fields.
- **Deletion choices preserve or erase history**: userdel removes the passwd and shadow entries, by default leaving the home directory.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
