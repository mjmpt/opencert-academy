---
id: rhcsa-l-2.1
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-2.1]
lang: en
title: "RPM repositories and package management with DNF"
summary: "Configure access to RPM repositories and install, remove, and inspect packages with DNF on RHEL."
origin: ai-draft
sources:
  - url: https://www.redhat.com/en/services/training/ex200-red-hat-certified-system-administrator-rhcsa-exam
    title: "RHCSA exam EX200 (Red Hat)"
    checked: 2026-12-11
    expect: ["Configure access to RPM repositories", "Install and remove RPM software packages"]
  - url: https://man7.org/linux/man-pages/man8/dnf.8.html
    title: "dnf manual page (man7.org)"
    checked: 2026-12-11
    expect: ["DNF", "package"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A freshly installed RHEL server needs a monitoring agent from the corporate repository, a patch set from the Red Hat CDN, and removal of a trial package that should never have shipped. The administrator discovers the needed repository is disabled, the agent package exists under a slightly different name, and a naive install would pull a conflicting dependency. Repository configuration before package operations is the difference between a controlled change and a dependency surprise at midnight.

## What you need to know

### Repositories define what DNF can see

DNF resolves packages from configured repositories. Red Hat subscription systems register the CDN repositories automatically. Corporate environments add local or proxied repositories, often with GPG signing enforced so unsigned packages are rejected. Repository definitions live in /etc/dnf/dnf.conf and in .repo files under /etc/yum.repos.d, each section with a unique repository ID, base URL or metalink, enabled state, and GPG key settings. Viewing enabled repositories with dnf repolist separates what is configured from what is actually available. A package that DNF cannot find is usually a repository problem, not a package problem.

When DNF reports no match, inspect repositories before questioning package names. Visibility precedes installation.

### Install, remove, and inspect with transaction awareness

Installing with dnf install resolves dependencies and presents the transaction for confirmation. Removing with dnf remove cleans orphaned dependencies when told to. Inspecting with dnf info, dnf list, dnf repoquery, and rpm -qi or -ql answers what a package provides and which files it owns. File ownership questions reverse the direction: dnf provides or rpm -qf identifies the package owning a path. Transactions are recorded in the DNF history, which lets administrators revisit what changed and undo mistaken transactions with dnf history undo. Exam tasks grade final package state, so confirming with rpm -q after the operation is mandatory evidence.

Verify every package operation with an independent query. The command output is a claim, the query is proof.

### Custom repositories need signing discipline

Adding a corporate repository with dnf config-manager --add-repo or a hand written .repo file must include the repository GPG key and gpgcheck enabled. Unsigned or unverified repositories undermine the package trust chain that subscription content provides. Test repositories should stay disabled until needed. Repository priorities and module streams add further RHEL specifics: a package may exist in several streams with different versions, and stream selection decides which version DNF sees. The administrator who adds a repository without signing or stream awareness can install the wrong build confidently.

Signing on, test repositories off by default, streams understood. Repository hygiene is package security.

### Updates are transactions, not file copies

Updating with dnf update applies security and bugfix errata through the same dependency resolution as installs. Partial updates and excluded packages create mixed states that complicate later transactions. Checking available updates with dnf check-update and reviewing the transaction summary before confirming prevents surprise removals. On RHEL systems, kernel updates stage the new kernel for next boot while the running kernel persists, a pattern the confirm step makes explicit. Exam tasks that ask to install or update specific packages grade the resulting rpm state and repository configuration together.

Read the transaction summary before confirming. Removals and replacements hide in long dependency lists.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the monitoring agent installation and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Enable the corporate repository and install the monitoring agent correctly.

1. List enabled repositories and confirm the corporate repository state.
2. Add the repository definition with its GPG key if absent, keeping gpgcheck enabled.
3. Search for the agent package and inspect candidate versions with dnf info.
4. Install the package and review the transaction summary before confirming.
5. Remove the trial package and clean orphaned dependencies.
6. Verify final state with rpm -q queries for both packages.

```bash
dnf repolist
dnf config-manager --add-repo https://repos.example.com/internal/agent.repo
dnf info corp-agent | head -20
dnf install -y corp-agent
rpm -q corp-agent
dnf remove -y trial-tool
rpm -q trial-tool; echo exit=$?
```

The repository step comes first because package visibility depends on it. dnf info exposes version and repository before any change. The install summary is reviewed before confirmation, and rpm queries afterwards prove the end state independently of the installer output. The removed trial package query returns a nonzero status, which the echo makes visible instead of silent.

| Question | Command | Answers |
|---|---|---|
| What repos can DNF see? | dnf repolist | Enabled repository IDs and names |
| What provides this file? | dnf provides */path | Owning package name |
| What changed earlier? | dnf history list | Past transactions for undo |
| Is this installed? | rpm -q package | Installed version or absence |

## Common pitfalls

- **Installing before enabling repositories.** DNF cannot find what it cannot see. Configure visibility first.
- **Disabling GPG checks for convenience.** Unsigned packages break the trust chain. Import the correct key instead.
- **Confirming transactions unread.** Dependency removals hide in summaries. Read before yes.
- **Trusting installer output as proof.** Query rpm state afterwards. End state is graded.
- **Leaving test repositories enabled.** Stale test content pollutes resolution. Keep them disabled by default.

## Exam focus

- Configure repository access with signing enforced.
- Install and remove packages with transaction awareness.
- Inspect packages, files, and history to verify state.
- Enable stream and repository choices deliberately.

## Summary

- The monitoring agent installation comes first: read the current state before changing anything.
- **Repositories define what DNF can see**: DNF resolves packages from configured repositories.
- **Install, remove, and inspect with transaction awareness**: Installing with dnf install resolves dependencies and presents the transaction for confirmation.
- **Custom repositories need signing discipline**: Adding a corporate repository with dnf config-manager --add-repo or a hand written.
- **Updates are transactions, not file copies**: Updating with dnf update applies security and bugfix errata through the same dependency resolution as installs.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
