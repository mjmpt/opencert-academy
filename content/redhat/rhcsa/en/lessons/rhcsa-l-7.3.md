---
id: rhcsa-l-7.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-7.3]
lang: en
title: "Privileged access with sudo"
summary: "Configure privileged access through sudo and the wheel group with safe sudoers editing."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/sudo.8.html
    title: "sudo manual page (man7.org)"
    checked: 2026-12-11
    expect: ["sudo", "user"]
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

Engineers need to restart one service and read protected logs without full root. The administrator grants a scoped sudo rule for the service command, verifies the exact command and argument matching, and audits the resulting sudo log entries. Blanket ALL grants would pass the functional test and fail the security review. Privilege grant precision is the lesson.

## What you need to know

### Sudoers grants commands, not general root

The /etc/sudoers file and sudoers.d drop-ins define user or group, host, runas user, and permitted commands with options such as NOPASSWD or PASSWD. The wheel group convention on RHEL carries an active rule permitting all commands for its members, commented examples notwithstanding. Groupadd or usermod membership in wheel is therefore a root-equivalent grant and must be audited as such. Scoped rules name exact command paths, favouring least privilege for application operations. Editing sudoers requires visudo, which syntax-checks before saving and prevents lockout from malformed files. Exam graders read the effective rule through sudo -l -U user output.

Grant commands, not identities. sudo -l -U proves what a user actually received.

### Command matching includes arguments

Sudo command matching considers the full command line when arguments are specified in the rule. A rule allowing systemctl restart httpd does not permit systemctl restart otherunit or systemctl stop httpd unless listed. Wildcards broaden matching dangerously and demand care. Absolute command paths prevent PATH tricks. The scoped service grant in the scenario names /usr/bin/systemctl with the restart and status arguments for one unit from the webadmins group. Testing as the user with sudo -n true negatives and the allowed command verifies both edges of the policy.

Arguments are part of the grant. Test allowed and denied cases as the user.

### Defaults shape logging and environment behaviour

sudoers Defaults control logging, password behaviour, secure_path, and lecture prompts. Authentication logs sudo successes and failures to the secure log and journal, providing the audit trail root shells lack. Environment preservation options such as SETENV widen or narrow what callers can pass through. Timestamp timeouts govern credential caching windows. Exam tasks rarely require exotic Defaults, but secure_path surprises rank highly: commands found by root PATH differ from user PATH lookups, explaining works for me failures. Reading Default entries is part of granting access responsibly.

Audit logging is inherent. PATH surprises after sudo are Defaults at work.

### Revocation is membership and rule removal together

Withdrawing privilege removes the user from wheel or deletes the scoped rule, then verifies with sudo -l -U again. Running sessions keep cached sudo timestamps briefly, a verification nuance when testing revocation immediately. Emergency revocation also considers active sudo shells. The audit finding in the scenario closes when the scoped rule replaces any earlier ALL grant and sudo logs show only permitted commands used since. Privilege lifecycle, grant, test, log, revoke, verify, mirrors account lifecycle discipline from the neighbouring lesson.

Revoke both membership and rules where both exist. Verify effective privileges afterwards.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the scoped webadmins sudo grant and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Grant scoped service-restart sudo to the webadmins group and audit it.

1. Create the scoped sudoers drop-in with visudo syntax checking.
2. Grant the exact systemctl commands for the single service to the group.
3. Verify effective privileges with sudo -l -U for a group member.
4. Test the allowed command succeeds and a neighbouring command is refused.
5. Review sudo log entries confirming authenticated, authorised execution.

```bash
visudo -f /etc/sudoers.d/webadmins
sudo -l -U alice
sudo -u alice sudo -n /usr/bin/systemctl restart httpd
sudo -u alice sudo -n /usr/bin/systemctl stop httpd; echo denied=$?
grep sudo /var/log/secure | tail -5
usermod -aG wheel bob
sudo -l -U bob | head
```

visudo validation protects the sudoers file from syntax lockout. Effective privileges are read back with sudo -l -U, then both edges are tested: allowed restart succeeds, neighbouring stop is refused. Secure log entries prove auditability. Wheel membership contrast shows the blanket grant the scoped rule deliberately avoids.

| Grant shape | Scope | Audit note |
|---|---|---|
| Specific command rule | One unit, named verbs | Logged per invocation |
| wheel membership | All commands as root | Root-equivalent, review carefully |
| NOPASSWD tag | No password prompt | Justify per automation need |
| Drop-in file | Scoped rule in sudoers.d | visudo -f for safe edits |

## Common pitfalls

- **Granting ALL for convenience.** Functional pass, security fail. Scope to named commands.
- **Editing sudoers without visudo.** Syntax errors lock privilege paths. Always validate.
- **Wildcard command grants.** Broad patterns permit unintended verbs. Name exact arguments.
- **Forgetting revocation tests.** Membership changes linger in sessions. Verify sudo -l -U after removal.
- **Ignoring PATH differences.** sudo secure_path surprises command lookup. Use absolute paths in rules.

## Exam focus

- Grant scoped sudo privileges with visudo safely.
- Verify effective privileges with sudo -l -U output.
- Test both permitted and refused commands as the user.
- Audit sudo logging and revoke cleanly.

## Summary

- The scoped webadmins sudo grant comes first: read the current state before changing anything.
- **Sudoers grants commands, not general root**: The /etc/sudoers file and sudoers.
- **Command matching includes arguments**: Sudo command matching considers the full command line when arguments are specified in the rule.
- **Defaults shape logging and environment behaviour**: sudoers Defaults control logging, password behaviour, secure_path, and lecture prompts.
- **Revocation is membership and rule removal together**: Withdrawing privilege removes the user from wheel or deletes the scoped rule, then verifies with sudo -l -U again.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
