---
id: lfcs-l-008
exam: lfcs
objective_ids:
- lfcs-operations-deployment-8
lang: en
title: Enforce SELinux policy during service changes
summary: Diagnose access denials and apply durable SELinux labels and policy changes without disabling
  enforcement.
origin: ai-draft
sources:
- url: https://www.kernel.org/doc/html/latest/admin-guide/LSM/index.html
  title: Linux Security Module Usage, Linux kernel documentation
  checked: '2026-12-13'
  expect:
  - The Linux Security Module (LSM) framework provides a mechanism for various security checks
  - Examples include SELinux, Smack, Tomoyo, and AppArmor
- url: https://github.com/SELinuxProject/selinux-notebook/blob/main/src/policy_config_files.md
  title: SELinux Notebook, policy configuration files
  checked: '2026-12-13'
  expect:
  - The file is used by a number of SELinux-aware commands
  - file_contexts.local
- url: https://man7.org/linux/man-pages/man8/restorecon.8.html
  title: "SELinux userspace restorecon manual"
  checked: '2026-12-23'
  expect:
  - "passive check"
  - "files whose labels would be changed"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief Web content fails after a directory change
A records office moves a web application’s documents from the distribution web root to `/srv/records-site`. Unix ownership and mode bits look correct, but the web service returns permission errors after the move. The change request asks for the new path to remain usable after relabeling and reboot, while SELinux stays enforcing.
:::

## SELinux contexts, persistent rules and audit records

### Mandatory access control and contexts

SELinux adds mandatory access control decisions to ordinary discretionary permissions. Linux owner, group, and mode bits still apply. SELinux can deny access even when those checks allow it. A process runs in a security domain, and files and other objects carry security contexts. A context commonly includes a SELinux user, role, type, and level. The type is central to many targeted policy decisions. For example, an HTTP service domain may be allowed to read content with an appropriate web content type but denied access to a general-purpose type.

The policy defines which interactions are allowed. A denial is not evidence that the policy is broken; it may indicate that a process is attempting an unapproved action or that an object has an unexpected label. Administrators should identify the source process, target object, requested operation, and policy context before changing configuration. Disabling SELinux or setting a broad domain permissive can hide the actual fault and remove protection from unrelated resources.

SELinux has operating modes. Enforcing mode applies policy decisions and records denials. Permissive mode records would-be denials but does not block them. Permissive mode can help narrow a diagnosis when an authorized maintenance procedure calls for it, but should not become an undocumented permanent workaround. A domain can also have a policy-specific permissive setting on systems whose tools support it. Confirm the installed distribution and policy before relying on distribution-specific commands.

### File labels and durable rules

A file's current context can be viewed with `ls -Z`. A path's expected label comes from the active policy file-context rules. `restorecon` reapplies the expected label for the path. This makes it the normal repair when a label was changed accidentally or does not match policy. A manual `chcon` changes the current label but does not establish a durable path rule. A later relabel or `restorecon` can replace that temporary change.

When a service uses a nonstandard path, add a persistent file-context mapping with `semanage fcontext`, then run `restorecon` to apply the rule to existing files. Exact type names are policy and distribution specific. Inspect the distribution documentation or existing policy mappings before selecting one. Use the narrowest path expression that covers the service data. A broad expression over `/srv` can relabel unrelated content and create new access problems.

| Administrative action | Effect | Durable across relabel |
|---|---|---|
| `ls -Z` | Displays current labels | No change |
| `restorecon` | Applies policy's expected label for a path | Uses existing policy rules |
| `chcon` | Changes a current label directly | Usually no, policy relabel can reset it |
| `semanage fcontext` then `restorecon` | Adds a path rule and applies it | Yes, while the local policy rule remains |

### Diagnosing policy denials

Start with the exact service failure time and examine audit records. On many systems, SELinux denials are written to the audit log; tools and log locations differ. Look for an AVC record with source context, target context, class, and permission. Confirm that the denial matches the failing request. A nearby denial from a different process may be unrelated. Check ordinary access permissions and the service's own configuration too. SELinux is one layer in a diagnosis, not a substitute for checking ownership, path traversal, mount options, or application logs.

Policy booleans enable or disable defined policy behavior. Query a relevant boolean before changing it, and read its description. A persistent boolean change affects behavior beyond the current process lifetime. Avoid toggling unrelated booleans as a trial-and-error method. Likewise, do not generate and install a local allow rule just because an audit utility offers one. Such a rule can authorize more behavior than intended. First confirm that the attempted operation is legitimate and that labels or documented policy settings are not the real issue.

## Restore the expected web content context

The administrator reproduces the failure with a test request and checks the service log and audit log for the same timestamp. The service runs in its expected domain, but the new content path has a generic label. The team checks the distribution policy's documented web content type and confirms that the path is intended to contain read-only site files.

On an RHEL-family system with the required policy administration tools installed, the persistent mapping can be added narrowly. The example uses a standard web content type; verify that type against the target system's policy and service role before applying it.

```sh
sudo semanage fcontext -a -t httpd_sys_content_t '/srv/records-site(/.*)?'
sudo restorecon -Rv /srv/records-site
ls -Zd /srv/records-site
ls -Z /srv/records-site/index.html
```

The regular expression covers the directory and descendants. `semanage fcontext` records the intended mapping in the local file-context configuration. `restorecon` then changes existing labels according to the policy database. The administrator checks the resulting label and retries the request. If the application must write uploaded data, that writable directory should be assessed separately and assigned only a policy type intended for that purpose. Do not label all site content as writable merely to make one upload path work.

If `semanage` reports that a rule already exists, query the existing mapping before modifying it. Use the appropriate modify or delete operation only after confirming ownership of that rule. A local rule can override distribution defaults, so record why it exists and include it in configuration management. After a policy package update or filesystem relabel, verify the service path again.

For a denial that persists despite the expected label, compare the AVC fields with the process and target. Confirm the requested operation is part of the service's documented function. Check whether a relevant boolean is designed for this feature. If no documented setting fits, escalate the case for policy review and construct the smallest policy change with the service owner. Test it on a nonproduction host. Review generated rules line by line and remove any permission that the application does not need.

A safe closeout includes confirming that SELinux remains enforcing, the application health check succeeds, the labels match the intended rule, and the change is recorded. Useful checks include `getenforce`, `ausearch` on systems with audit tools, and the service's own status and request logs. The exact log command depends on the distribution. Keep the evidence tied to the maintenance window so that an old denial is not mistaken for a new one.

The upstream SELinux userspace manual documents passive checks in `restorecon`. After reviewing the planned file-context rule, add the mapping on the test host and preview what a recursive relabel would change. In this example `-n` leaves labels intact, and `-v` reports paths considered for change. Compare the preview against the approved tree before applying it. If it includes an unexpected upload or log directory, inspect and adjust the specific local rule before proceeding. After applying labels, verify a permitted request and inspect audit records for that time window.

```console
$ sudo restorecon -nRv /srv/records-site
```

## Labeling and policy shortcuts

- **Using `chcon` as the permanent fix for a custom path.** A relabel may reset it. Define a persistent file-context mapping and apply it with `restorecon`.
- **Disabling SELinux when a service fails.** First correlate the failure with an AVC and inspect the source and target contexts. Keep enforcement active unless an approved diagnostic procedure says otherwise.
- **Applying a broad label to an entire parent tree.** Scope the rule to the service's actual content path to avoid changing unrelated files.
- **Treating every AVC as a policy defect.** Verify the process, target, operation, and timestamp. The denied access may be unsafe or unrelated.
- **Installing an automatically suggested allow rule without review.** Confirm the intended behavior and reduce the rule to the exact required access.
- **Ignoring Unix permissions because SELinux is enabled.** Both discretionary permissions and SELinux policy must permit the access.

:::exam-lens Expected labels and denial evidence
- Explain how SELinux policy adds access decisions beyond file mode bits.
- Read a context and relate a process domain to an object type.
- Choose `restorecon` for restoring labels defined by policy and a persistent file-context rule for a custom path.
- Use audit evidence to connect a denial to a specific service operation.
- Preserve enforcing mode and select narrowly scoped changes over broad permissive workarounds.
:::

## Verify the label and the request

- SELinux enforces policy in addition to ordinary ownership and mode checks.
- A file's expected label depends on the active policy and its path rules.
- Use `semanage fcontext` for a durable custom path mapping, then `restorecon` to apply it.
- Diagnose AVC records before changing labels, booleans, or policy.
- Keep changes narrow, documented, and compatible with enforcing mode.
