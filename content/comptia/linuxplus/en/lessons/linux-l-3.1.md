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
  - url: https://man7.org/linux/man-pages/man8/pam_access.8.html
    title: "Linux-PAM access module reference"
    checked: 2026-12-23
    expect:
      - "override the default"
  - url: https://www.man7.org/linux/man-pages/man8/ausearch.8.html
    title: "Linux audit event search manual"
    checked: 2026-12-23
    expect:
      - "Search for an event based on the given key string"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A reviewer needs distinct evidence for access and logging
A security review finds three separate problems merged into one ticket: users authenticate successfully but can read files outside their role, sudo rights were granted by group membership nobody can explain, and there is no reliable record of which administrator changed a firewall rule last month. The administrator must untangle the three terms the exam expects to be kept apart, inspect the effective permissions for a test user, review sudo rules with sudo -l, and confirm that command logging is captured. The fix must tighten authorization without breaking legitimate authentication, and must add accounting before broad access changes are approved.
:::

## Identity checks, access policy and audit records

### Authentication and PAM

**Authentication**: Authentication proves identity, commonly with a password checked against /etc/shadow, a key for SSH, or a second factor through PAM modules. Successful authentication answers who you are, and nothing about what you may do next. Test authentication by logging in, not by reading a file.

**Authorization**: Authorization decides what an authenticated identity may access, through file modes, group membership, ACLs, and sudo rules that name permitted commands. A user can authenticate perfectly and still be correctly denied a file outside their role. State the permission mechanism for each denial.

**Accounting and audit**: Accounting records actions and their context, through the journal, auditd events, shell history where enabled, and application logs, so changes can be attributed after the fact. Records are useful only when they capture identity, time, source, and the change itself. Log who, what, when, and from where.

| Idea | Questions answered | Typical tool |
|---|---|---|
| Authentication | Who are you? | passwd, PAM, SSH keys |
| Authorization | What may you touch? | modes, groups, ACLs, sudo |
| Accounting | What happened earlier? | journal, auditd, logs |

### Authorization and accounting

**Pluggable Authentication Modules**: PAM stacks modules for authentication, account checks, password changes, and session handling, configured in /etc/pam.d for each service. A PAM failure can deny a valid password, while a missing session module can skip logging or home directory setup. Read the service PAM file when login behaviour is odd.

**Effective access checks**: id shows group membership, sudo -l -U user lists permitted sudo commands, getfacl shows ACL entries, and namei -l traces directory permissions along a path. Together they reveal effective access rather than intended access. Prove effective rights with id, sudo -l, and getfacl.

**Least privilege**: Granting the minimum rights for the role limits damage from a compromised account and makes reviews tractable. The contractor sudo rule in the account lesson is the pattern: named user, named command, no general root shell. Prefer named commands over ALL in sudoers.

## Verify one allowed and one denied action

Check effective identity, sudo rights, ACL entries, and the directory path permissions for one user, then confirm audit logging is producing records today.

```bash
id contractor1
sudo -l -U contractor1
getfacl /srv/app/config/app.conf
namei -l /srv/app/logs/app.log
sudo journalctl -u auditd --since today --no-pager | tail
```

id proves group membership as the system computes it, which often differs from what a ticket author remembered granting. sudo -l -U lists the exact commands the user may run and whether a password is required, exposing both over broad ALL grants and surprising NOPASSWD entries. getfacl reveals ACL entries that the simple mode triplets in ls -l do not show, and namei -l walks each directory component of the log path so a missing execute bit on a parent is visible instead of guessed. The journal query shows auditd service messages for the time window. Query the audit records themselves to verify action coverage. In the ticket conclusion, keep the three terms visibly separate: authentication succeeded for the test user, authorization denied the config file because the owning group differed, and accounting is verified by finding a matching test event in the configured log. Exam questions exploit blurred vocabulary, for example describing a group permission change as authentication, when the precise term is authorization. They also test ordering: tightening authorization first and adding accounting in parallel is safer than expanding access while blind. PAM sits underneath all three ideas, because its account and session modules can enforce expiry and logging even when the password check itself succeeds.

### Verify the policy of the specific login service

A successful credential check can be followed by a denial in the PAM account phase. For example, the Linux-PAM `pam_access` module reads access rules and may be configured with a service-specific access file. Check whether the target application actually calls the expected PAM service and whether the rule applies to the account and origin being tested. The presence of an access configuration file does not enforce it in applications that do not use that stack.

Separate the login result from a file test. Run the file test under the identity and group set used by the target service. If login succeeded but the user read an unauthorized file, inspect ACL and group ownership rather than changing the password policy. If the file test denied access as intended, a subsequent service or login success provides independent evidence from the other layer. Keep these records paired with the current configuration version so an older lab output cannot be mistaken for a check of the new policy.

For accounting, select an approved low-impact test action through the same path that needs attribution. Record the tester's user ID, command, target and time. Review the system's configured sudo logs or audit records for that action. The service journal for auditd can help identify collection errors or service startup times. It does not by itself prove a particular command was logged. Capture the matching event from the configured audit destination.

The ticket's look-back question requires evidence from the actual time of the historical change. If the relevant event was never captured or retained, record that gap. Creating an effective rule now makes future tests possible and cannot reconstruct old events. Document the source of the audit records, retention period and the approved recipient before exporting them. Retain the fields needed for attribution while avoiding unrelated authentication or personal details.

## Authentication and authorization evidence gaps

- **Calling every access control authentication.** Permission decisions are authorization, and records of actions are accounting.
- **Reading mode bits without ACLs.** getfacl can grant access the triplets do not show.
- **Granting sudo by unexplained group membership.** List rights with sudo -l -U for the individual user.
- **Assuming logs exist because a package is installed.** Query the journal or audit log for current records.
- **Testing permissions as root.** Root bypasses most checks, so test as the affected user.

:::exam-lens Separate login, permission and attribution
Match proof of identity, the access decision and an attributable event to distinct checks. A successful login is not authorization for every file or command.
:::

## Record a test action and its event

- Authentication: Test authentication by logging in, not by reading a file.
- Authorization: State the permission mechanism for each denial.
- Accounting and audit: Log who, what, when, and from where.
- Pluggable Authentication Modules: Read the service PAM file when login behaviour is odd.
- Effective access checks: Prove effective rights with id, sudo -l, and getfacl.
