---
id: rhcsa-l-1.4
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-1.4]
lang: en
title: "Standard permissions and system documentation"
summary: "List, set, and change standard ugo/rwx permissions and locate documentation in man pages, info pages, and /usr/share/doc."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/chmod.1.html
    title: "chmod manual page (man7.org)"
    checked: 2026-12-11
    expect: ["permissions"]
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Bash", "shell"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A shared scripts directory stops working for the operations group after a deploy. The files are readable by everyone, yet only the owner can execute them, and a configuration file is world readable with secrets inside. The administrator must read permission strings fluently, fix modes without opening everything to everyone, and check the local manual pages because the exact option spelling for the tool version matters more than memory.

## What you need to know

### Permission strings encode owner, group, and other rights

ls -l shows type plus nine permission positions: read, write, and execute for owner, then group, then others. Directories use the same letters with different meaning: execute on a directory grants traversal, without which files inside are unreachable regardless of their own permissions. Files need read to view and write to modify, while scripts additionally need execute to run directly. Numeric modes compress the nine bits into three octal digits: 4 for read, 2 for write, 1 for execute. A mode such as 750 grants the owner everything, the group read and execute, and others nothing. Reading strings fluently lets the administrator predict access before attempting commands.

Decode mode strings into the three classes before changing anything. Access failures usually name the missing class.

### chmod changes apply to the named classes only

chmod accepts numeric modes or symbolic clauses such as u+x, g-w, or o-rwx. Symbolic edits adjust selected bits without disturbing the rest, which suits targeted fixes. Recursive application with -R walks directory trees, powerful and dangerous in equal measure: one mistyped path re-modes a subtree. Ownership interacts with permission: only the owner or root changes modes, and group class rights apply only to group members. The deploy failure needed group execute added, not a blanket 777 that would also expose secrets to every local account.

Prefer surgical symbolic changes over blanket numeric resets. Verify with ls -l afterwards.

### Documentation lives in three local places

Manual pages provide the canonical reference for commands and files, browsed with man and searched with man -k or apropos by keyword. Info pages provide hypertext manuals for larger GNU tools, navigated from the info prompt. The /usr/share/doc tree holds package documentation, changelogs, and examples shipped on disk. Exam conditions traditionally allow local documentation while forbidding internet access, so fluency in finding the right page quickly is a graded skill. Knowing whether a fact lives in a man page section, an info node, or a package README is faster than reading all three.

Search for the page by keyword first, then read the specific section. Random man browsing burns exam time.

### Ownership and permissions decide most access tickets

Access depends on the conjunction of ownership class, group membership, and mode bits, plus directory traversal along the path. A file with mode 640 owned by root and group ops is readable by ops members and nobody else, whatever the directory above allows. Changing groups with chgrp or ownership with chown alters which class applies. Most permission incidents resolve by identifying the effective class for the complaining user, then adjusting that class deliberately rather than opening access to others. The secrets file fix was removing other-read and adding group-read, preserving confidentiality while restoring the workflow.

Compute effective access for the affected user first. Fix the specific class that blocks them.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the shared scripts directory repair and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Repair a shared scripts directory and protect a secrets file without over-opening access.

1. Inspect modes and ownership of the scripts directory and the secrets file with ls -l.
2. Identify the effective class for the operations group and the missing execute right.
3. Apply a surgical chmod for group execute on scripts only.
4. Remove other-read from the secrets file and confirm group read works for the app account.
5. Verify by listing modes and testing access as the group user.

```bash
ls -ld /opt/scripts /opt/scripts/run.sh /etc/myapp/secrets.conf
id appops
chmod g+x /opt/scripts/run.sh
chmod o-rw /etc/myapp/secrets.conf
sudo -u appops test -x /opt/scripts/run.sh && echo execute-ok
man chown | col -b | head -20
```

The fix targets the exact class that failed: group execute for scripts, no other access for secrets. Testing as the affected user proves effective access rather than assumed access. The man command demonstrates the documentation habit under time pressure: find, read the relevant option, apply, verify.

| Class | Applies to | Typical exam trap |
|---|---|---|
| Owner (u) | File owner | Fixing group rights when owner is the blocker |
| Group (g) | Group members | Mode 640 still blocks non-members |
| Others (o) | Everyone else | Blanket o+r exposure of secrets |
| Directory x | Traversal to reach files inside | Readable files unreachable without path x |

## Common pitfalls

- **Blanket chmod 777 fixes.** It works and fails the security intent. Adjust the specific class.
- **Forgetting directory traversal.** Correct file modes still fail without x on every path directory.
- **Recursive chmod by muscle memory.** -R with the wrong path re-modes trees. List first.
- **Guessing option spellings.** Local man pages settle syntax. Search before improvising.
- **Testing as root only.** Root bypasses most permission checks. Verify as the affected user.

## Exam focus

- Read and set ugo/rwx permissions in symbolic and numeric forms.
- Account for directory traversal in access diagnosis.
- Locate documentation via man, info, and /usr/share/doc quickly.
- Verify effective access as the affected user.

## Summary

- The shared scripts directory repair comes first: read the current state before changing anything.
- **Permission strings encode owner, group, and other rights**: ls -l shows type plus nine permission positions: read, write, and execute for owner, then group, then others.
- **chmod changes apply to the named classes only**: chmod accepts numeric modes or symbolic clauses such as u+x, g-w, or o-rwx.
- **Documentation lives in three local places**: Manual pages provide the canonical reference for commands and files, browsed with man and searched with man -k or apropos by keyword.
- **Ownership and permissions decide most access tickets**: Access depends on the conjunction of ownership class, group membership, and mode bits, plus directory traversal along the path.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
