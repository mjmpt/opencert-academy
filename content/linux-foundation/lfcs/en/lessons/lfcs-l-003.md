---
id: lfcs-l-003
exam: lfcs
objective_ids:
- lfcs-operations-deployment-4
lang: en
title: Maintain packages and repositories through controlled changes
summary: Refresh package metadata, inspect candidates, and apply reviewed package changes without bypassing dependency
  or repository controls.
origin: ai-draft
sources:
- url: "https://ubuntu.com/server/docs/how-to/software/package-management/"
  title: Install and manage packages (Ubuntu Server documentation)
  checked: '2026-12-13'
  expect:
  - "Update the package index"
  - "sudo apt update"
- url: "https://manpages.debian.org/bookworm/apt/apt-mark.8.en.html"
  title: "Debian Manpages, apt-mark(8)"
  checked: '2026-12-13'
  expect:
  - "hold is used to mark a package as held back"
  - "unhold is used to cancel a previously set hold on a package"
- url: https://dnf5.readthedocs.io/en/stable/dnf5.8.html
  title: DNF5 Package Management Utility
  checked: '2026-12-13'
  expect:
  - dnf upgrade
  - repoquery
- url: https://manpages.debian.org/bookworm/apt/apt-get.8.en.html
  title: "Debian bookworm apt-get manual"
  checked: '2026-12-23'
  expect:
  - "No action"
  - "upgrades for already installed packages only"
- url: https://packages.ubuntu.com/jammy/libssl3
  title: "Ubuntu Jammy libssl3 package"
  checked: '2026-12-23'
  expect:
  - "Package: libssl3"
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

:::brief Patch two distribution families
A regional logistics company has Ubuntu web nodes and Fedora build servers. A security ticket requests a patched library, while an application owner asks that a database client remain at its tested version until a weekend change window. The administrator must identify the right package source, inspect the proposed transaction, and leave an auditable record of what changed.
:::

## Package selection, repositories and holds

### Package database, indexes, and repositories

A package manager is the interface used to select and install packages from configured software sources. A repository publishes package metadata and package files. The local package database records installed package state. On Debian and Ubuntu systems, APT uses repository metadata to identify candidates and dependencies, while `dpkg` operates on Debian package archives and the installed package database. On Fedora and other RPM distributions, DNF resolves packages and dependencies using enabled repositories. The package format and command names differ, but the operational questions are the same: what is installed, what candidate is available, where will it come from, and what else will the transaction change?

`apt update` downloads repository index information. It does not install available upgrades. `apt upgrade` acts on the refreshed index and upgrades installed packages where the transaction can proceed without removing packages. `apt full-upgrade` can make broader dependency changes, including removals when required. DNF commonly refreshes metadata as part of its operation when needed, and `dnf upgrade` calculates and applies package upgrades. Always read the transaction summary before confirming an interactive operation. A command returning a candidate version does not prove that the package is approved for the host's role.

### Choosing package tools

Use the distribution's repository-aware tool for ordinary installs and upgrades. APT and DNF obtain repository packages and resolve dependencies. `dpkg -i file.deb` is useful when installing a supplied local archive, but it does not fetch missing dependencies. If it leaves packages unconfigured, use APT to resolve the package state after confirming the archive's origin. Avoid removing or replacing packages by hand to silence a dependency error. The package manager's transaction view is part of the safety check, not an obstacle to bypass.

Package names and versions are distribution-specific. A package available in one release may be absent, renamed, or built with different dependencies in another. Check the operating system release and architecture before copying commands between hosts. `apt-cache policy package` or `apt show package` can help inspect Debian-family candidates and metadata. DNF's `repoquery` can inspect available package information. The installed version can also differ from the latest candidate because of repository priorities, version pinning, holds, or release policy.

### Repository trust and configuration

Repository configuration determines where software and metadata come from. Ubuntu stores repository definitions under `/etc/apt/sources.list.d`; recent releases use deb822 files such as `ubuntu.sources`, while older releases may use `/etc/apt/sources.list`. RPM repositories are described through repository configuration files and enabled repository identifiers. The exact locations and helper commands vary by distribution and DNF generation, so use the documentation for the installed release.

A repository is a software supply-chain boundary. Before enabling a vendor or community source, verify its owner, supported distribution release, signing configuration, and update process. Adding a source can change which package version is selected and can introduce packages that replace distribution packages. Keep a record of the repository ID or URI, key or signature trust configuration, owner, purpose, and removal plan. Do not fetch a random signing key and treat it as trusted simply because a setup command prints success. Do not disable signature checking to get past a repository error.

### Holds, exclusions, and lifecycle

A package hold is a deliberate exception to normal upgrade selection. On Debian and Ubuntu, `apt-mark hold name` prevents that package from being automatically installed, upgraded, or removed through APT until it is unheld. Record the reason, owner, and review date because a hold can block security fixes. It does not make an old version safe. Remove the hold when the application test or compatibility issue is resolved.

On RPM systems, administrators may use version locks or repository policies depending on the distribution and installed plugins. Do not assume `apt-mark` behavior exists there. If a package must stay fixed, identify the supported mechanism for that system, record the exception, and verify how it interacts with dependent package updates. A broad exclusion can keep a group of related security fixes from arriving, so scope exceptions narrowly.

### Install, upgrade, remove, and purge

Installation adds the selected package and required dependencies. Upgrade replaces installed package versions with eligible candidates. Removal usually removes package-managed program files but may retain configuration. Purge on Debian-family systems additionally requests removal of package configuration files. These operations can trigger service restarts or maintainer scripts. Inspect the proposed package list and understand service impact before confirming changes on a production host.

A patch window should include a recovery path. Confirm backups or snapshots where appropriate, console access, application health checks, and any required reboot. Keep package logs and the ticket reference. A successful package transaction only confirms package-manager work completed; it does not prove the application is healthy or that a reboot is unnecessary.

| Need | Debian or Ubuntu approach | Fedora or RPM approach | Check before acting |
|---|---|---|---|
| Refresh repository information | `apt update` | DNF refreshes metadata as required; inspect configured repos | Repository errors and release match |
| Install a repository package | `apt install name` | `dnf install name` | Candidate source and dependencies |
| Install a local archive | Prefer APT for dependencies; `dpkg -i` alone does not resolve them | Use the distribution's local RPM workflow with DNF | Verify provenance and transaction |
| Hold a package temporarily | `apt-mark hold name` | Use the distribution-supported version lock or policy | Exception owner and review date |
| Remove software | `apt remove name` or `apt purge name` | `dnf remove name` | Dependents, configuration, and service impact |

## Review Ubuntu and Fedora transactions

For the Ubuntu web node, the ticket names `libssl3` as the package to update. First confirm the host release and package state, then refresh metadata and inspect available updates. A read-only query helps explain the selected version before the change:

```console
$ . /etc/os-release
$ printf '%s %s\n' "$ID" "$VERSION_ID"
$ dpkg-query -W -f='${Package} ${Version}\n' libssl3
$ sudo apt update
$ apt-cache policy libssl3
$ apt list --upgradable
```

If the candidate comes from an expected Ubuntu archive and the change window approves the transaction, simulate or review the package operation before accepting it. `apt` shows a summary of packages to install, upgrade, and remove. Stop if unexpected removals appear or if repository refresh reports signature or release errors. Do not respond by adding an unreviewed mirror. After approval, install the package or apply the planned upgrades, then check service health and package logs.

The database client exception is separate. If the team has confirmed that a specific package must not change before testing, create a narrow hold and document it:

```console
$ sudo apt-mark hold postgresql-client
$ apt-mark showhold
$ sudo apt-mark unhold postgresql-client
```

The final command belongs after the compatibility test and change approval, not in the same initial patch step. Review holds during routine patch reporting. The hold should not silently become permanent. If the package is held, the patch report should distinguish it from packages with no available update.

On a Fedora build server, inspect enabled repositories and package candidates using DNF rather than APT commands:

```console
$ cat /etc/fedora-release
$ sudo dnf repolist
$ dnf repoquery --available --info openssl
$ sudo dnf upgrade --refresh openssl
```

Review the proposed transaction, especially package replacements, removals, and repository origin. If the host's DNF generation does not support a particular option, consult its installed manual instead of assuming syntax from a different release. After the transaction, verify the package version and run the build or service check that motivated the patch. Record the command, repositories, transaction result, and any restart or reboot requirement in the change ticket.

For a vendor-supplied `.deb`, do not treat `dpkg -i` as equivalent to `apt install`. Confirm the vendor signature or checksum through the vendor's official distribution channel, install only when the package is approved for the OS release, then use APT to resolve any dependency state. If dependencies cannot be satisfied from trusted repositories, stop and resolve repository compatibility rather than mixing arbitrary releases.

The Ubuntu example targets Ubuntu 22.04 LTS (Jammy), where the Ubuntu archive lists `libssl3`. On an Ubuntu release that uses a different binary package name, read the installed package name and candidate from that release first. The APT manual defines `--only-upgrade` for `install`; it limits the request to upgrades of installed packages. Use `--simulate` before the actual transaction. Read the resulting solver plan with the same configuration and privileges intended for the real change. The simulation disables locking, so a later execution can see a different system state.

```console
$ sudo apt-get --simulate install --only-upgrade libssl3
```

## Where package changes go wrong

- **Confusing index refresh with upgrade.** `apt update` refreshes metadata. It does not install the available versions. Follow it with the reviewed upgrade operation.
- **Using `dpkg` as a full dependency resolver.** It handles package archives but does not download and install missing dependencies. Use APT for repository resolution.
- **Accepting a repository because a package is missing.** Confirm the source owner, release compatibility, and signing configuration before enabling it.
- **Leaving holds without review.** A hold can delay security fixes. Record an owner and review date, then remove the hold after its reason ends.
- **Running broad upgrades during a narrow patch window.** Check the proposed package set and removals. Limit the transaction to the approved scope where possible.
- **Treating a successful install as service validation.** Check application health, service restarts, logs, and reboot needs after package changes.

:::exam-lens Package manager behavior
- Distinguish package index refresh from package installation and upgrade.
- Choose APT or DNF based on the distribution and understand `dpkg`'s narrower role.
- Inspect repository configuration and candidate origin before trusting a package source.
- Explain the operational effect of a package hold and why it needs review.
- Review dependency changes, removals, and service impact before confirming a transaction.
:::

## Package change evidence

- Repository metadata informs package candidates, while installed-package databases record current state.
- APT and DNF resolve repository packages and dependencies; `dpkg` does not fetch missing dependencies.
- Repository configuration is a trust decision that affects which software can be selected.
- Holds are temporary controls that need an owner, reason, and review date.
- Read transaction summaries, validate services, and record results after package changes.
