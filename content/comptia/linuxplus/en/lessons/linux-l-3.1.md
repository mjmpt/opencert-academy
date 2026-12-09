---
id: linux-l-3.1
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-3.1]
lang: en
title: "Authentication, authorization, and accounting"
summary: "Distinguish authentication, authorization, and accounting, and use PAM, sudo, groups, ACLs, and audit logs to enforce access."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man5/shadow.5.html
    title: "shadow manual page (man7.org)"
    checked: 2026-12-09
    expect: ["shadow", "password"]
  - url: https://man7.org/linux/man-pages/man8/sudo.8.html
    title: "sudo manual page (man7.org)"
    checked: 2026-12-09
    expect: ["sudo", "user"]
  - url: https://man7.org/linux/man-pages/man1/passwd.1.html
    title: "passwd manual page (man7.org)"
    checked: 2026-12-09
    expect: ["passwd", "password"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A security review finds three separate problems merged into one ticket: users authenticate successfully but can read files outside their role, sudo rights were granted by group membership nobody can explain, and there is no reliable record of which administrator changed a firewall rule last month. The administrator must untangle the three terms the exam expects to be kept apart, inspect the effective permissions for a test user, review sudo rules with sudo -l, and confirm that command logging is captured. The fix must tighten authorization without breaking legitimate authentication, and must add accounting before broad access changes are approved.

## What you need to know

### Core ideas for this ticket


**Authentication**: Authentication proves identity, commonly with a password checked against /etc/shadow, a key for SSH, or a second factor through PAM modules. Successful authentication answers who you are, and nothing about what you may do next. Test authentication by logging in, not by reading a file.

**Authorization**: Authorization decides what an authenticated identity may access, through file modes, group membership, ACLs, and sudo rules that name permitted commands. A user can authenticate perfectly and still be correctly denied a file outside their role. State the permission mechanism for each denial.

**Accounting and audit**: Accounting records actions and their context, through the journal, auditd events, shell history where enabled, and application logs, so changes can be attributed after the fact. Records are useful only when they capture identity, time, source, and the change itself. Log who, what, when, and from where.

| Idea | Questions answered | Typical tool |
|---|---|---|
| Authentication | Who are you? | passwd, PAM, SSH keys |
| Authorization | What may you touch? | modes, groups, ACLs, sudo |
| Accounting | What happened earlier? | journal, auditd, logs |

### How the pieces fit together

**Pluggable Authentication Modules**: PAM stacks modules for authentication, account checks, password changes, and session handling, configured in /etc/pam.d for each service. A PAM failure can deny a valid password, while a missing session module can skip logging or home directory setup. Read the service PAM file when login behaviour is odd.

**Effective access checks**: id shows group membership, sudo -l -U user lists permitted sudo commands, getfacl shows ACL entries, and namei -l traces directory permissions along a path. Together they reveal effective access rather than intended access. Prove effective rights with id, sudo -l, and getfacl.

**Least privilege**: Granting the minimum rights for the role limits damage from a compromised account and makes reviews tractable. The contractor sudo rule in the account lesson is the pattern: named user, named command, no general root shell. Prefer named commands over ALL in sudoers.

Exam questions on this topic reward sequencing. First identify what is actually broken, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they restart a service to fix a permission error, edit a file that is regenerated at boot, or check a listening socket to prove a client connection works. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.

### Reading output and choosing safely

Read output literally. Fields such as SIZE, USE%, STATE, enabled, active, and LISTEN each answer a narrow question, and none of them answers the others. A healthy looking percentage can hide an inode problem, an active service can still return application errors, and a bound socket proves only that one address and port were claimed. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Check effective identity, sudo rights, ACL entries, and the directory path permissions for one user, then confirm audit logging is producing records today.

```bash
id contractor1
sudo -l -U contractor1
getfacl /srv/app/config/app.conf
namei -l /srv/app/logs/app.log
sudo journalctl -u auditd --since today --no-pager | tail
```

id proves group membership as the system computes it, which often differs from what a ticket author remembered granting. sudo -l -U lists the exact commands the user may run and whether a password is required, exposing both over broad ALL grants and surprising NOPASSWD entries. getfacl reveals ACL entries that the simple mode triplets in ls -l do not show, and namei -l walks each directory component of the log path so a missing execute bit on a parent is visible instead of guessed. The journal query confirms the audit service is recording events in this boot period rather than merely being installed. In the ticket conclusion, keep the three terms visibly separate: authentication succeeded for the test user, authorization denied the config file because the owning group differed, and accounting now records the sudo sessions once the service was verified. Exam questions exploit blurred vocabulary, for example describing a group permission change as authentication, when the precise term is authorization. They also test ordering: tightening authorization first and adding accounting in parallel is safer than expanding access while blind. PAM sits underneath all three ideas, because its account and session modules can enforce expiry and logging even when the password check itself succeeds.

## Common pitfalls

- **Calling every access control authentication.** Permission decisions are authorization, and records of actions are accounting.
- **Reading mode bits without ACLs.** getfacl can grant access the triplets do not show.
- **Granting sudo by unexplained group membership.** List rights with sudo -l -U for the individual user.
- **Assuming logs exist because a package is installed.** Query the journal or audit log for current records.
- **Testing permissions as root.** Root bypasses most checks, so test as the affected user.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For authentication, authorization, and accounting, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Authentication: Test authentication by logging in, not by reading a file.
- Authorization: State the permission mechanism for each denial.
- Accounting and audit: Log who, what, when, and from where.
- Pluggable Authentication Modules: Read the service PAM file when login behaviour is odd.
- Effective access checks: Prove effective rights with id, sudo -l, and getfacl.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
