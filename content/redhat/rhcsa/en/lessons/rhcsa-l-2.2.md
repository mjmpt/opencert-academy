---
id: rhcsa-l-2.2
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-2.2]
lang: en
title: "Flatpak repositories and application packages"
summary: "Configure access to Flatpak repositories and install, remove, and update Flatpak applications and runtimes."
origin: ai-draft
sources:
  - url: https://www.redhat.com/en/services/training/ex200-red-hat-certified-system-administrator-rhcsa-exam
    title: "RHCSA exam EX200 (Red Hat)"
    checked: 2026-12-11
    expect: ["performance-based", "configurations must persist after reboot"]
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

A workstation team needs a current graphics tool that the RHEL repositories do not carry at a suitable version. The administrator evaluates Flatpak as the distribution channel, adds the remote, installs the application with its runtime, and later removes the whole stack cleanly when the pilot ends. Flatpak introduces a second package universe with its own remotes, runtimes, and user or system installations, and confusing the two universes is the standard mistake.

## What you need to know

### Remotes are the Flatpak repositories

Flatpak applications come from remotes, repository definitions such as Flathub or a corporate remote. Adding a remote with flatpak remote-add registers its URL and signing key. Listing remotes shows what the system and each user can install from. A missing application usually means a missing or disabled remote, mirroring the DNF repository lesson in different syntax. Corporate remotes can mirror approved applications with vetted runtimes. The administrator verifies remote names and URLs before installing, because a mistyped remote silently offers an empty catalogue.

List remotes before searching for applications. Catalogue absence is usually remote absence.

### Applications depend on runtimes

A Flatpak application bundles its libraries but still requires a compatible runtime platform package providing the base libraries. Installing an application pulls its runtime automatically. Listing installations shows applications and runtimes separately, and removing an application does not remove a shared runtime that other applications still need. Orphaned runtimes accumulate when pilots end carelessly. Exam tasks may require removing an application and its now-unused runtime, graded by the final flatpak list output. Understanding the application and runtime split prevents both broken installs and leftover clutter.

Track runtimes as shared dependencies. Removal completeness means checking what remains installed afterwards.

### System and user installations differ in scope

Flatpak supports system-wide installs in /var/lib/flatpak and per-user installs in the home directory. A package installed for one user is invisible to others, which surprises freshly provisioned workstations. Remote additions likewise scope per user or system. Administrators standardise on system installs for shared workstations and document that choice. Permissions granted to sandboxed applications, such as home directory access, are part of the install decision. Verifying with flatpak list --all and flatpak info shows scope, version, and permissions in one place.

State the intended scope before installing. Invisible-to-others installs are a scope error, not a Flatpak fault.

### Updates and removal follow the remote model

Updating with flatpak update refreshes applications and runtimes from their remotes and reports what changed. Removal with flatpak uninstall requires specifying the installation scope when ambiguity exists. Unused runtimes can be removed after checking no installed application depends on them. Because Flatpak content arrives from remotes rather than the OS vendor repositories, version currency differs from DNF packages. The administrator documents provenance per application: remote, runtime, scope, and permissions, so audits can explain every installed bundle.

Update and removal operations name scope explicitly. Verify the final list matches the intended catalogue.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the workstation Flatpak pilot cleanup and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Add a Flatpak remote and install then cleanly remove a workstation application.

1. List current remotes and installations to establish the baseline.
2. Add the application remote for the system installation.
3. Search the remote and inspect the application and runtime versions.
4. Install the application and confirm runtime installation.
5. Remove the application, check for orphaned runtimes, and remove unused ones.
6. Verify the final list shows neither application nor orphaned runtime.

```bash
flatpak remotes
flatpak remote-add --if-not-exists flathub https://dl.flathub.org/repo/flathub.flatpakrepo
flatpak search GIMP | head
flatpak install -y flathub org.gimp.GIMP
flatpak list --app
flatpak uninstall -y org.gimp.GIMP
flatpak uninstall --unused -y
flatpak list
```

The sequence mirrors DNF discipline inside the Flatpak universe: remotes first, inspect versions, install, then remove with orphan cleanup. The final list is the evidence. Application and runtime are verified separately because removing one does not imply removing the other.

| Object | Role | Removal note |
|---|---|---|
| Remote | Repository of applications and runtimes | Remove when the source is retired |
| Runtime | Shared base platform for applications | Remove only when no app uses it |
| Application | User-facing bundle | Removing it leaves runtimes behind |
| Installation scope | System or per user | Specify scope to avoid wrong-target errors |

## Common pitfalls

- **Searching before adding remotes.** Empty catalogues mean missing remotes. Configure visibility first.
- **Forgetting runtimes on removal.** Orphaned runtimes clutter the system. Check the unused list.
- **Mixing user and system scope.** Installs invisible to colleagues cause phantom bugs. State scope always.
- **Ignoring sandbox permissions.** Home access grants matter. Review info output before approving.
- **Assuming Flatpak replaces DNF.** They are parallel universes with different provenance. Document both.

## Exam focus

- Add and list Flatpak remotes correctly.
- Install applications with their runtimes and correct scope.
- Remove applications and orphaned runtimes completely.
- Verify final state with flatpak list output.

## Summary

- The workstation flatpak pilot cleanup comes first: read the current state before changing anything.
- **Remotes are the Flatpak repositories**: Flatpak applications come from remotes, repository definitions such as Flathub or a corporate remote.
- **Applications depend on runtimes**: A Flatpak application bundles its libraries but still requires a compatible runtime platform package providing the base libraries.
- **System and user installations differ in scope**: Flatpak supports system-wide installs in /var/lib/flatpak and per-user installs in the home directory.
- **Updates and removal follow the remote model**: Updating with flatpak update refreshes applications and runtimes from their remotes and reports what changed.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
