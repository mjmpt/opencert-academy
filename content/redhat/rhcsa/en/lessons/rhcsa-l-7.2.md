---
id: rhcsa-l-7.2
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-7.2]
lang: en
title: "Local groups and memberships"
summary: "Create, delete, and modify local groups and group memberships, distinguishing primary from supplementary groups."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/groupadd.8.html
    title: "groupadd manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Groupnames may only be up to 32 characters long", "groupadd"]
  - url: https://man7.org/linux/man-pages/man8/useradd.8.html
    title: "useradd manual page (man7.org)"
    checked: 2026-12-11
    expect: ["user account", "shell"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Developers need shared access to a project directory tree. The administrator creates a project group, adds three engineers as supplementary members, and keeps primary groups untouched. A week later a new starter is added with the wrong usermod form and loses the operations group membership everyone assumed she kept. Group semantics, primary versus supplementary, decide who can reach shared files and must be handled precisely.

## What you need to know

### Primary and supplementary groups do different jobs

Every user has exactly one primary group, shown first by id and groups output, controlling the group ownership of newly created files by default. Supplementary groups add memberships without changing that default. File access checks membership in any group, primary included. usermod -g changes the primary group, with home directory ownership following for files inside home. usermod -G sets the full supplementary list. Confusing the two forms is the scenario fault: setting supplementary groups replaced the list and removed operations access. Precision about which membership type the task needs precedes the command.

One primary, many supplementary. Name which kind the task changes before typing usermod.

### groupadd and groupmod manage the group objects

groupadd creates a group with optional GID selection. groupmod alters names and GIDs, with care for running processes using the old GID. groupdel removes groups lacking primary members, refusing while any user has it as primary. Listing groups with getent group or /etc/group inspection shows memberships in both passwd primary fields and group member lists. Exam verification reads id output per user plus group entries. Creating the project group before adding members is the sequence, because usermod to a nonexistent group fails.

Create groups before assigning them. Verify membership from both passwd and group records.

### Supplementary changes need append awareness

Adding one supplementary membership must preserve existing ones. usermod --append -G newgroup user extends the list safely. Plain -G replaces the entire supplementary set, which is correct only when the full intended list is specified. Revocation uses -G with the remaining list spelled out. Membership changes take effect at next login for permission purposes, a timing fact that explains why testing in the current session misleads. The scenario repair re-added operations with append semantics and verified with id after fresh login simulation through newgrp or su.

Append for additions, spell the full list for replacements. Sessions pick changes up at login.

### Shared directory workflows rely on group rights

Project trees combine group ownership with group write permission and setgid directories so new files inherit the project group. Membership grants access, setgid preserves it across creators, and modes enforce the rest. The engineers scenario works because directory group ownership plus setgid makes every new file group-owned regardless of creator primary group. Verifying with ls -ld on the directory and test file creation as each member proves the workflow. Group administration is thus inseparable from filesystem design, not an account trivia topic.

Setgid plus group ownership makes sharing self-maintaining. Verify with test files per member.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the project group enrolment and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Create a project group and enrol engineers without breaking existing memberships.

1. Create the project group and confirm with getent group.
2. Add the three engineers as supplementary members with append semantics.
3. Confirm directory group ownership and setgid bit for shared inheritance.
4. Test file creation as two members and check group ownership of results.
5. Verify id output per engineer shows project group retained alongside prior memberships.

```bash
groupadd projectdev
getent group projectdev
usermod --append -G projectdev alice
usermod --append -G projectdev bob
id alice
groups bob
chgrp projectdev /srv/project
chmod 2775 /srv/project
ls -ld /srv/project
```

Group creation precedes membership edits, append semantics preserve prior supplementary groups, and setgid on the shared directory maintains group ownership for new files. id and groups outputs verify membership from the user side, while the directory listing proves the workflow design. Each artefact is checked rather than assumed.

| Concept | Meaning | Command shape |
|---|---|---|
| Primary group | Exactly one per user, default file group | usermod -g group user |
| Supplementary groups | Additional memberships | usermod --append -G group user |
| Setgid directory | New files inherit directory group | chmod g+s directory |
| Group deletion rule | Cannot delete while primary for a user | Reassign primaries first |

## Common pitfalls

- **usermod -G as addition.** It replaces the supplementary list. Use --append for additions.
- **Primary group confusion.** One primary max, new files follow it. Name the kind being changed.
- **Deleting groups with primary members.** Refusal protects accounts. Reassign primaries first.
- **Testing membership mid-session.** Changes apply at login. Verify with fresh su or newgrp.
- **Shared dirs without setgid.** Files scatter across creator groups. Set the bit and verify test files.

## Exam focus

- Create and modify groups, respecting primary membership rules.
- Add and remove supplementary memberships with append awareness.
- Verify memberships through id and fresh-session tests.
- Combine group ownership and setgid for shared workflows.

## Summary

- The project group enrolment comes first: read the current state before changing anything.
- **Primary and supplementary groups do different jobs**: Every user has exactly one primary group, shown first by id and groups output, controlling the group ownership of newly created files by default.
- **groupadd and groupmod manage the group objects**: groupadd creates a group with optional GID selection.
- **Supplementary changes need append awareness**: Adding one supplementary membership must preserve existing ones.
- **Shared directory workflows rely on group rights**: Project trees combine group ownership with group write permission and setgid directories so new files inherit the project group.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
