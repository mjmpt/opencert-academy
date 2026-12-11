---
id: rhcsa-l-8.4
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-8.4]
lang: en
title: "SELinux modes, contexts, and file labelling"
summary: "Set SELinux enforcing and permissive modes, list and identify contexts, and restore default file contexts."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/restorecon.8.html
    title: "restorecon manual page (man7.org)"
    checked: 2026-12-11
    expect: ["restore file(s) default SELinux security contexts", "correct inconsistent labels"]
  - url: https://man7.org/linux/man-pages/man8/semanage.8.html
    title: "semanage manual page (man7.org)"
    checked: 2026-12-11
    expect: ["SELinux Policy Management", "semanage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A web server move puts content under /srv/www. Apache starts but returns forbidden errors, and the administrator is tempted to disable SELinux entirely. The real cause is file context: moved files keep labels from their origin or get default_t type that httpd cannot read. Correct restoration applies the policy labelling for the path, making the service work with enforcement intact. SELinux fluency is mostly context fluency.

## What you need to know

### Enforcing, permissive, and disabled are different answers

Enforcing mode denies violations and logs them. Permissive mode logs without denying, useful for diagnosis while learning policy needs. Disabled mode removes protection and requires relabelling after re-enable. getenforce reports the current mode, setenforce switches enforcing and permissive at runtime, and /etc/selinux/config sets the boot mode. Exam tasks distinguish temporary permissive diagnosis from solving the underlying labelling. Disabling SELinux to make an application work scores the symptom fix and fails the security intent. The application case belongs in permissive briefly while contexts are read, then back to enforcing once labelled correctly.

Permissive is a diagnostic posture. Enforcing with correct labels is the destination.

### Contexts have user, role, type, and level

Every file and process carries a context security label: user:role:type:level, where type does most daily work. httpd_t processes read httpd_sys_content_t files by policy. ls -Z and ps -Z make contexts visible. id -Z shows the shell context. Reading contexts names the mismatch immediately: content labelled user_home_t or default_t is invisible to httpd by policy design. The type field is where administrators act, through restorecon for defaults or semanage fcontext for custom mappings. Level and MLS concerns matter in specialised deployments beyond this exam scope.

Read contexts with ls -Z first. The type field explains most application denials.

### restorecon returns paths to policy defaults

restorecon resets file contexts to policy defaults from file_contexts definitions. Recursive application with -R -v handles trees and reports each relabel. It is safe because it moves labels toward policy rather than inventing new mappings. The web content fix is restorecon -Rv /srv/www after ensuring the path itself matches a policy pattern such as httpd_sys_content_t for /srv/www(/.*)? entries. When the path has no policy pattern, restorecon assigns default_t and the denial persists, signalling that a persistent mapping is needed instead. restorecon is the first remediation to try because it cannot create drift from policy.

Restorecon moves toward policy. If defaults do not cover the path, persistence needs semanage.

### Denial logs complete the context story

AVC denials in /var/log/audit/audit.log and journal messages name source context, target context, operation, and capability denied. Reading one denial precisely beats disabling enforcement broadly. ausearch and sealert tooling summarises denials for administrators. The web case denial shows httpd_t reading user_home_t files, confirming the label diagnosis with kernel evidence. Exam tasks may seed denials and grade the context correction rather than the mode change. Logs tell policy truth; workarounds guess at it.

One AVC denial read carefully replaces an hour of mode toggling.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the forbidden web content and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Fix forbidden web content by correcting labels with enforcement intact.

1. Confirm enforcing mode and reproduce the forbidden error.
2. Inspect contexts on the content tree with ls -Z and read the AVC denial.
3. Apply restorecon recursively and re-read labels.
4. Retest the web request with enforcement still on.
5. Confirm no new denials appear for the repaired path.

```bash
getenforce
ls -Z /srv/www | head
curl -I http://localhost/
restorecon -Rv /srv/www
ls -Z /srv/www | head
curl -I http://localhost/
grep -i avc /var/log/audit/audit.log | tail -5
```

Mode verification comes first so enforcement stays the goal throughout. Context listing and the denial log name the type mismatch with evidence. restorecon returns the tree to policy labels, retesting under enforcement proves the fix rather than the workaround, and the audit tail confirms silence afterwards.

| Tool | Shows or sets | Exam caution |
|---|---|---|
| getenforce | Current mode | Permissive is diagnostic, not the fix |
| ls -Z / ps -Z | File and process contexts | Type field decides policy access |
| restorecon -Rv | Reset labels to policy | Needs a policy pattern for the path |
| audit.log AVC | Denial evidence | Read source and target types |

## Common pitfalls

- **Disabling SELinux to fix access.** Symptom relief, security failure. Label correctly and enforce.
- **restorecon without a policy pattern.** Labels fall to default_t and denials persist. Map persistently next lesson.
- **Leaving permissive mode on.** Diagnosis mode becomes production posture. Return to enforcing.
- **Reading only file modes.** Contexts decide policy access independently of mode bits. Check ls -Z.
- **Ignoring denial logs.** AVC messages name exact types. Evidence beats toggling modes.

## Exam focus

- Report and set SELinux enforcing and permissive modes.
- List and identify file and process contexts with Z options.
- Restore default file contexts with restorecon.
- Read AVC denials to confirm label diagnoses.

## Summary

- The forbidden web content comes first: read the current state before changing anything.
- **Enforcing, permissive, and disabled are different answers**: Enforcing mode denies violations and logs them.
- **Contexts have user, role, type, and level**: Every file and process carries a context security label: user:role:type:level, where type does most daily work.
- **restorecon returns paths to policy defaults**: restorecon resets file contexts to policy defaults from file_contexts definitions.
- **Denial logs complete the context story**: AVC denials in /var/log/audit/audit.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
