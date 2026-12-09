---
id: linux-l-2.4
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-2.4]
lang: en
title: "Software management with apt and dnf"
summary: "Install, update, search, and remove packages with apt and dnf, manage repositories, and verify package ownership of files."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/dnf.8.html
    title: "dnf manual page (man7.org)"
    checked: 2026-12-09
    expect: ["DNF", "package"]
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-09
    expect: ["Bash", "shell"]
  - url: https://www.comptia.org/en-us/certifications/linux/
    title: "CompTIA Linux+ Certification (CompTIA)"
    checked: 2026-12-09
    expect: ["Linux+", "XK0-006"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A server needs a monitoring agent installed during the change window, and the ticket must work on both the Ubuntu hosts and the RHEL family hosts in the fleet. The administrator has to refresh package metadata, search for the correct package name, install it, and later prove which package owns a configuration file that was edited by hand. A failed install on one host stopped at a repository signature warning, so the ticket also asks how repositories are configured and why bypassing signature checks is not an acceptable shortcut. The final note must state how to update, how to remove the package, and how to list installed software for audit.

## What you need to know

### Core ideas for this ticket


**Package managers and formats**: Debian family systems use .deb packages through apt and dpkg, while RHEL family systems use .rpm packages through dnf and rpm. The manager resolves dependencies, verifies signatures where configured, and records installed files in a local database that dpkg -S or rpm -qf can query. Name apt for Debian family and dnf for RPM family.

**Metadata refresh**: apt update refreshes repository metadata without upgrading installed packages, while dnf automatically refreshes through its metadata cache during operations. Installing immediately after adding a repository needs that refresh first, or the new package name may not be found. Update metadata before install after repo changes.

**Search and information**: apt search and dnf search find candidate packages by name and description, and apt show or dnf info prints version, dependencies, and file lists for a chosen package. Installing the first search hit without that inspection is how similarly named wrong packages arrive. Inspect with show or info before installing.

| Action | Debian family | RHEL family |
|---|---|---|
| Refresh metadata | apt update | dnf makecache |
| Install | apt install pkg | dnf install pkg |
| Show package | apt show pkg | dnf info pkg |
| Owning package | dpkg -S path | rpm -qf path |

### How the pieces fit together

**Install, upgrade, and remove**: apt install and dnf install add a package with dependencies, apt upgrade and dnf upgrade move installed packages, and remove operations differ in whether configuration files remain. A purge on Debian removes configuration as well, while dnf remove behaviour should be checked with dnf repoquery or history output. State whether configuration should survive removal.

**File ownership queries**: dpkg -S /path and rpm -qf /path answer which package owns an installed file, and dpkg -L or rpm -ql lists every file a package installed. Those queries turn a mystery configuration file into a managed package decision. Answer ownership questions with dpkg -S or rpm -qf.

**Repository trust**: Repositories are configured in apt sources or dnf .repo files and packages are checked against repository signing keys. A signature failure is a stop sign for the change, because accepting an unverified package defeats the supply chain protection the manager provides. Never bypass signature verification to force an install.

Exam questions on this topic reward sequencing. First identify what is actually broken, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they restart a service to fix a permission error, edit a file that is regenerated at boot, or check a listening socket to prove a client connection works. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.

### Reading output and choosing safely

Read output literally. Fields such as SIZE, USE%, STATE, enabled, active, and LISTEN each answer a narrow question, and none of them answers the others. A healthy looking percentage can hide an inode problem, an active service can still return application errors, and a bound socket proves only that one address and port were claimed. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

The Debian sequence refreshes metadata, confirms the exact package name, inspects its metadata, installs it, and proves ownership of its configuration file. The RHEL sequence mirrors it with dnf commands.

```bash
sudo apt update
apt search '^telegraf$'
apt show telegraf | head -n 20
sudo apt install -y telegraf
dpkg -S /etc/telegraf/telegraf.conf
dpkg -l | grep telegraf
```

apt update refreshes the metadata cache so the search results reflect the configured repositories, and the anchored search pattern confirms that telegraf is the intended package name rather than a similarly named plugin. apt show reveals the candidate version, source repository, and dependencies before anything is installed, which is the checkpoint that prevents surprise downloads. The install then resolves dependencies and records the package in the dpkg database, after which dpkg -S proves that the configuration path belongs to that package and dpkg -l confirms the installed version for the audit note. If a signature warning had appeared, the correct action would be to stop and fix the repository key or source, not to add an option that skips verification. On RHEL family hosts the equivalent ticket lines use dnf install, dnf info, and rpm -qf, with the same inspection order. Removal planning also belongs in the ticket: apt remove keeps configuration by default while apt purge deletes it, and the monitoring team must decide which behaviour they want before uninstalling. That distinction, plus metadata refresh before install, is a frequent exam pattern disguised as a simple package question.

## Common pitfalls

- **Installing without refreshing metadata after adding a repo.** The new package may be invisible until apt update runs.
- **Skipping signature verification.** A warning means the trust chain failed and the change should stop.
- **Guessing package names from memory.** Search and show first, especially for similarly named plugins.
- **Forgetting removal semantics.** Debian remove and purge differ on configuration files.
- **Editing package owned files without noting ownership.** dpkg -S tells you a package upgrade may overwrite the edit.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For software management with apt and dnf, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Package managers and formats: Name apt for Debian family and dnf for RPM family.
- Metadata refresh: Update metadata before install after repo changes.
- Search and information: Inspect with show or info before installing.
- Install, upgrade, and remove: State whether configuration should survive removal.
- File ownership queries: Answer ownership questions with dpkg -S or rpm -qf.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
