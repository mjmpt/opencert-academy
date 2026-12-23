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
  - url: https://man7.org/linux/man-pages/man1/chage.1.html
    title: "shadow-utils chage lifecycle fields"
    checked: 2026-12-23
    expect:
      - "Show account aging information"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Identity Lifecycle Ticket: Onboarding, Password Aging & Contractor Offboarding
Three account tickets arrive in one sprint on a RHEL 10 host: provision engineer `jsmith` with UID `2050`, login shell `/bin/bash`, supplementary groups `wheel,devops`, and a forced password change at first sign-in; enforce a 90-day max / 7-day min / 14-day warning password aging policy on `svcbackup`; and lock, expire, and cleanly offboard departing contractor `contractor1`. Every detail is graded directly from `/etc/passwd`, `/etc/shadow`, and home directory state.
:::

## Creating and modifying accounts cleanly

Local account definitions live in `/etc/passwd` (world-readable metadata: username, UID, GID, GECOS comment, home directory, shell), `/etc/shadow` (root-readable password hashes and aging fields), and `/etc/login.defs` + `/etc/default/useradd` (system-wide creation defaults, plus skeleton dotfiles copied from `/etc/skel/`).

| Task | Command pattern | Key flags to master |
|---|---|---|
| Create interactive user | `useradd -m -u 2050 -s /bin/bash -G wheel,devops -c "Jane Smith" jsmith` | `-m` home dir, `-u` custom UID, `-s` shell, `-G` supplementary groups |
| Create non-login service account | `useradd -r -s /sbin/nologin appdaemon` | `-r` system UID (<1000), `/sbin/nologin` blocks interactive shell |
| Set initial password & force rotation | `passwd jsmith` (or `echo "jsmith:TempPass" \| chpasswd`) then `passwd -e jsmith` | `-e` expires password immediately so user must change it on first login |
| Modify existing user safely | `usermod -aG audit jsmith` / `usermod -s /sbin/nologin contractor1` | **Always pair `-a` (`--append`) with `-G`** to avoid wiping existing groups |
| Lock / re-enable password auth | `passwd -l contractor1` / `passwd -u contractor1` (or `usermod -L/-U`) | Prepends `!` in `/etc/shadow` (note: SSH keys still work unless account expired or shell set to `/sbin/nologin`) |
| Delete account | `userdel contractor1` vs `userdel -r contractor1` | `-r` removes home directory and mail spool too |

## Enforcing password aging and account expiry with `chage`

`chage` manages both **password rotation policy** and **hard account expiration** directly in `/etc/shadow`:

| `chage` flag | Meaning | Example |
|---|---|---|
| `-l <user>` | Display all current aging & expiry fields | `chage -l svcbackup` |
| `-M <days>` | Maximum days before password expires | `chage -M 90 svcbackup` |
| `-m <days>` | Minimum days before user can change password again | `chage -m 7 svcbackup` |
| `-W <days>` | Warning days before password expires | `chage -W 14 svcbackup` |
| `-I <days>` | Inactive grace days after expiry before account locks | `chage -I 10 svcbackup` |
| `-d 0` | Force password change at next login (same effect as `passwd -e`) | `chage -d 0 jsmith` |
| `-E <YYYY-MM-DD>` | Hard **account expiration date** (blocks both password **and** SSH key logins!) | `chage -E 2027-01-31 contractor1` |

To change default password aging for **all newly created accounts going forward**, edit `PASS_MAX_DAYS`, `PASS_MIN_DAYS`, and `PASS_WARN_AGE` in **`/etc/login.defs`** (remember: editing `/etc/login.defs` never modifies existing accounts; use `chage` for existing users).

## Hands-on RHEL 10 SSH lab: user provisioning & `chage` aging

Practice creating `jsmith`, applying `chage` aging to `svcbackup`, and locking `contractor1` directly in the RHEL 10 shell below:

```oca-lab
{
  "id": "rhcsa-l-7-1-user-chage-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Provision Users, Enforce Aging & Lock Accounts",
  "prompt": "Run the three local account lifecycle commands at the RHEL 10 prompt (try 'cat /etc/login.defs' or 'id svcbackup' first).",
  "trademark": "Simulated Red Hat Enterprise Linux terminal. Red Hat and Red Hat Enterprise Linux are trademarks of Red Hat, Inc. OpenCert Academy is independent.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 simulation",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "welcome": "RHEL 10 simulation. Run the three local account lifecycle commands at the RHEL 10 prompt (try 'cat /etc/login.defs' or 'id svcbackup' first).",
  "files": {
    "/etc/login.defs": "PASS_MAX_DAYS   99999\nPASS_MIN_DAYS   0\nPASS_WARN_AGE   7\nUID_MIN         1000\n"
  },
  "commands": {
    "id": "uid=1002(svcbackup) gid=1002(svcbackup) groups=1002(svcbackup)",
    "useradd": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "chage -l": "Last password change\t\t\t\t\t: Dec 23, 2026\nPassword expires\t\t\t\t\t: Mar 23, 2027\nMinimum number of days between password change\t\t: 7\nMaximum number of days between password change\t\t: 90\nNumber of days of warning before password expires\t: 14",
    "chage": "Updated /etc/shadow password aging fields for svcbackup.",
    "passwd -l": "Locking password for user contractor1.\npasswd: Success",
    "passwd -S": "contractor1 LK 2026-10-01 0 99999 7 -1 (Password locked.)",
    "usermod": "Updated account attributes cleanly.",
    "useradd -m -s /bin/bash -G wheel,devops jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "useradd -m -G wheel,devops -s /bin/bash jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "useradd -s /bin/bash -m -G wheel,devops jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "useradd -s /bin/bash -G wheel,devops -m jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "useradd -G wheel,devops -m -s /bin/bash jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "useradd -G wheel,devops -s /bin/bash -m jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "useradd -m -s /bin/bash -G devops,wheel jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "useradd -m -G devops,wheel -s /bin/bash jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "useradd -s /bin/bash -m -G devops,wheel jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "useradd -s /bin/bash -G devops,wheel -m jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "useradd -G devops,wheel -m -s /bin/bash jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "useradd -G devops,wheel -s /bin/bash -m jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "chage -M 90 -m 7 -W 14 svcbackup": "Updated /etc/shadow password aging fields for svcbackup.",
    "chage -M 90 -W 14 -m 7 svcbackup": "Updated /etc/shadow password aging fields for svcbackup.",
    "chage -m 7 -M 90 -W 14 svcbackup": "Updated /etc/shadow password aging fields for svcbackup.",
    "chage -m 7 -W 14 -M 90 svcbackup": "Updated /etc/shadow password aging fields for svcbackup.",
    "chage -W 14 -M 90 -m 7 svcbackup": "Updated /etc/shadow password aging fields for svcbackup.",
    "chage -W 14 -m 7 -M 90 svcbackup": "Updated /etc/shadow password aging fields for svcbackup.",
    "passwd -l contractor1": "Locking password for user contractor1.\npasswd: Success",
    "usermod -L contractor1": "Locking password for user contractor1.\npasswd: Success",
    "sudo id": "uid=1002(svcbackup) gid=1002(svcbackup) groups=1002(svcbackup)",
    "sudo useradd": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo chage -l": "Last password change\t\t\t\t\t: Dec 23, 2026\nPassword expires\t\t\t\t\t: Mar 23, 2027\nMinimum number of days between password change\t\t: 7\nMaximum number of days between password change\t\t: 90\nNumber of days of warning before password expires\t: 14",
    "sudo chage": "Updated /etc/shadow password aging fields for svcbackup.",
    "sudo passwd -l": "Locking password for user contractor1.\npasswd: Success",
    "sudo passwd -S": "contractor1 LK 2026-10-01 0 99999 7 -1 (Password locked.)",
    "sudo usermod": "Updated account attributes cleanly.",
    "sudo useradd -m -s /bin/bash -G wheel,devops jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo useradd -m -G wheel,devops -s /bin/bash jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo useradd -s /bin/bash -m -G wheel,devops jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo useradd -s /bin/bash -G wheel,devops -m jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo useradd -G wheel,devops -m -s /bin/bash jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo useradd -G wheel,devops -s /bin/bash -m jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo useradd -m -s /bin/bash -G devops,wheel jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo useradd -m -G devops,wheel -s /bin/bash jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo useradd -s /bin/bash -m -G devops,wheel jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo useradd -s /bin/bash -G devops,wheel -m jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo useradd -G devops,wheel -m -s /bin/bash jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo useradd -G devops,wheel -s /bin/bash -m jsmith": "Created user jsmith (home /home/jsmith, shell /bin/bash, supplementary groups wheel,devops).",
    "sudo chage -M 90 -m 7 -W 14 svcbackup": "Updated /etc/shadow password aging fields for svcbackup.",
    "sudo chage -M 90 -W 14 -m 7 svcbackup": "Updated /etc/shadow password aging fields for svcbackup.",
    "sudo chage -m 7 -M 90 -W 14 svcbackup": "Updated /etc/shadow password aging fields for svcbackup.",
    "sudo chage -m 7 -W 14 -M 90 svcbackup": "Updated /etc/shadow password aging fields for svcbackup.",
    "sudo chage -W 14 -M 90 -m 7 svcbackup": "Updated /etc/shadow password aging fields for svcbackup.",
    "sudo chage -W 14 -m 7 -M 90 svcbackup": "Updated /etc/shadow password aging fields for svcbackup.",
    "sudo passwd -l contractor1": "Locking password for user contractor1.\npasswd: Success",
    "sudo usermod -L contractor1": "Locking password for user contractor1.\npasswd: Success"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Create user jsmith with home directory (-m), shell /bin/bash, and supplementary groups wheel,devops.",
      "hint": "Try: sudo useradd -m -s /bin/bash -G wheel,devops jsmith",
      "accept": [
        "^(?:sudo\\s+)?useradd\\s+\\-m\\s+\\-s\\s+/bin/bash\\s+\\-G\\s+wheel,devops\\s+jsmith$",
        "^(?:sudo\\s+)?useradd\\s+\\-m\\s+\\-G\\s+wheel,devops\\s+\\-s\\s+/bin/bash\\s+jsmith$",
        "^(?:sudo\\s+)?useradd\\s+\\-s\\s+/bin/bash\\s+\\-m\\s+\\-G\\s+wheel,devops\\s+jsmith$",
        "^(?:sudo\\s+)?useradd\\s+\\-s\\s+/bin/bash\\s+\\-G\\s+wheel,devops\\s+\\-m\\s+jsmith$",
        "^(?:sudo\\s+)?useradd\\s+\\-G\\s+wheel,devops\\s+\\-m\\s+\\-s\\s+/bin/bash\\s+jsmith$",
        "^(?:sudo\\s+)?useradd\\s+\\-G\\s+wheel,devops\\s+\\-s\\s+/bin/bash\\s+\\-m\\s+jsmith$",
        "^(?:sudo\\s+)?useradd\\s+\\-m\\s+\\-s\\s+/bin/bash\\s+\\-G\\s+devops,wheel\\s+jsmith$",
        "^(?:sudo\\s+)?useradd\\s+\\-m\\s+\\-G\\s+devops,wheel\\s+\\-s\\s+/bin/bash\\s+jsmith$",
        "^(?:sudo\\s+)?useradd\\s+\\-s\\s+/bin/bash\\s+\\-m\\s+\\-G\\s+devops,wheel\\s+jsmith$",
        "^(?:sudo\\s+)?useradd\\s+\\-s\\s+/bin/bash\\s+\\-G\\s+devops,wheel\\s+\\-m\\s+jsmith$",
        "^(?:sudo\\s+)?useradd\\s+\\-G\\s+devops,wheel\\s+\\-m\\s+\\-s\\s+/bin/bash\\s+jsmith$",
        "^(?:sudo\\s+)?useradd\\s+\\-G\\s+devops,wheel\\s+\\-s\\s+/bin/bash\\s+\\-m\\s+jsmith$"
      ],
      "success": "Created jsmith with /home/jsmith, /bin/bash, and supplementary memberships in wheel and devops.",
      "diagnostics": [
        {
          "match": "useradd\\s+.*-g\\s+wheel",
          "why": "Lowercase -g changes the primary group. Use uppercase -G wheel,devops for supplementary groups."
        }
      ]
    },
    {
      "id": "t2",
      "prompt": "Set password aging on svcbackup to max 90 days (-M 90), min 7 days (-m 7), and warning 14 days (-W 14).",
      "hint": "Try: sudo chage -M 90 -m 7 -W 14 svcbackup",
      "accept": [
        "^(?:sudo\\s+)?chage\\s+\\-M\\s+90\\s+\\-m\\s+7\\s+\\-W\\s+14\\s+svcbackup$",
        "^(?:sudo\\s+)?chage\\s+\\-M\\s+90\\s+\\-W\\s+14\\s+\\-m\\s+7\\s+svcbackup$",
        "^(?:sudo\\s+)?chage\\s+\\-m\\s+7\\s+\\-M\\s+90\\s+\\-W\\s+14\\s+svcbackup$",
        "^(?:sudo\\s+)?chage\\s+\\-m\\s+7\\s+\\-W\\s+14\\s+\\-M\\s+90\\s+svcbackup$",
        "^(?:sudo\\s+)?chage\\s+\\-W\\s+14\\s+\\-M\\s+90\\s+\\-m\\s+7\\s+svcbackup$",
        "^(?:sudo\\s+)?chage\\s+\\-W\\s+14\\s+\\-m\\s+7\\s+\\-M\\s+90\\s+svcbackup$"
      ],
      "success": "Applied 90/7/14 password aging policy to svcbackup in /etc/shadow.",
      "diagnostics": [
        {
          "match": "^(sudo\\s+)?chage\\s+-l",
          "why": "chage -l only reads settings. Apply the policy with: sudo chage -M 90 -m 7 -W 14 svcbackup"
        }
      ]
    },
    {
      "id": "t3",
      "prompt": "Lock password authentication for contractor1 using passwd -l (or usermod -L).",
      "hint": "Try: sudo passwd -l contractor1",
      "accept": [
        "^(?:sudo\\s+)?passwd\\s+\\-l\\s+contractor1$",
        "^(?:sudo\\s+)?usermod\\s+\\-L\\s+contractor1$"
      ],
      "success": "The local password is locked. Review other sign-in methods and existing sessions separately.",
      "diagnostics": [
        {
          "match": "userdel",
          "why": "Lock the account first without deleting forensic records: sudo passwd -l contractor1."
        }
      ]
    }
  ]
}
```

## Proving account state and clean offboarding

```bash
id jsmith && getent passwd jsmith
sudo passwd -e jsmith
sudo chage -l svcbackup
sudo passwd -S contractor1

# Full lock blocking both password and SSH key logins before eventual removal
sudo passwd -l contractor1
sudo chage -E 1 contractor1
sudo usermod -s /sbin/nologin contractor1

# Once forensic retention ends, remove account + home directory
# After verifying retention and obtaining approval for home removal:
sudo userdel -r contractor1
```

## Read lifecycle fields before and after applying the policy

The shadow-utils manual documents two useful views of a local account. `chage -l` displays the dates and limits for password changes and account expiration. `passwd -S` summarizes local password status. A password lock prevents use of the locked local password but does not revoke all other authentication, including an independently enrolled SSH public key. An expiration policy and a noninteractive shell also have distinct roles. Confirm which logins and services the identity is supposed to support before changing more than the ticket requests.

```console
$ getent passwd svcbackup
$ sudo chage -l svcbackup
$ sudo passwd -S contractor1
```

The sample names are fictitious. A getent result establishes name-service visibility on that host. Commands that edit local shadow data are not an appropriate way to change an identity maintained by a separate server or domain. Before modifying a service identity, check which programs it owns, whether it has scheduled work and whether a shared path relies on its numeric UID. Changes to numeric ownership elsewhere may survive edits to the account record itself. Review `id`, application configuration and authorized service owners before deciding whether deletion is necessary.

For a departing contractor, remove authorized keys, relevant sudo grants and other assigned credentials using the organization's procedure, then verify access in a designated environment. Existing sessions may outlive local record changes and require separate managed termination. Record which files are retained or reassigned, and consider mail spools and files outside the home directory before using recursive account removal. Keep log and ticket retention independent from the home deletion decision.

The browser exercise's `wheel` group membership is part of the stated role for the simulated new administrator. It would be excessive for an account that only requires project files. Use the group and username assigned by the real ticket and inspect the resulting effective sudo policy. Verify the aging rule with the actual numerical days and warning period rather than assuming a copied default applies to existing users. Password expiration changes affect the timing of password use, while account expiration can block access under a separately evaluated account policy.

For a new local account, record how its primary group was created or selected and who will own the home directory. Files created later by root maintenance should not accidentally be left inaccessible to the intended user. Confirm a fresh login under the supported authentication path and preserve only the outcome, never the temporary password or stored hash.

:::predict Predict before checking: you run `sudo passwd -l contractor1` to revoke a departing contractor's access immediately, yet ten minutes later audit logs show `contractor1` signed in over SSH again. How did they get in?
`passwd -l` locks the local password in `/etc/shadow`. Independently enrolled SSH credentials and existing sessions require their own review. For a departed contractor, follow the approved revocation process for all identity providers and credentials. Check local account expiration where the login stack enforces it, and verify any login-shell restriction with the intended service. Review active sessions and owned processes with their service owners before stopping them.
:::

:::warning Common local user and aging pitfalls
- **Running `usermod -G devops jsmith` without `-a`**: silently removes `jsmith` from `wheel` and every other prior supplementary group; always pass `usermod -aG`.
- **Editing `/etc/login.defs` expecting existing users' aging to update**: `/etc/login.defs` affects **future `useradd` accounts only**; existing users must be updated with `chage`.
- **Deleting an active user who still owns files across `/srv`**: creates orphaned numeric UIDs; inspect with `find / -nouser` before or after `userdel -r`.
- **Leaving a service account with `/bin/bash`**: set `-s /sbin/nologin` for non-interactive accounts.
:::

:::exam-lens EX200 objective rhc-7.1 local users & aging checklist
- Create and modify users cleanly (`useradd -m -u -s -G -c`, `usermod -aG`, `passwd`, `passwd -e`, `userdel -r`, `/etc/skel`, `/etc/login.defs`).
- Enforce and verify password aging and account expiry (`chage -M -m -W -I -d 0 -E`, `chage -l`, `passwd -S`).
- Apply the requested password lock, account expiration or login-shell restriction. Verify the local record with `getent passwd`, `passwd -S` and `chage -l`, and test the applicable login path.
:::
