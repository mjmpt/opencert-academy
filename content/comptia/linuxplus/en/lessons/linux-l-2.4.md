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
  - url: https://manpages.ubuntu.com/manpages/noble/man8/apt-cache.8.html
    title: "Ubuntu 24.04 LTS apt-cache priority and candidate reference"
    checked: 2026-12-23
    expect:
      - "priority selection of the named package"
  - url: https://dnf5.readthedocs.io/en/stable/commands/repoquery.8.html
    title: "DNF5 repoquery reference"
    checked: 2026-12-23
    expect:
      - "Query installed packages"
  - url: https://packages.ubuntu.com/noble/collectd-core
    title: "Ubuntu 24.04 LTS collectd-core package"
    checked: 2026-12-23
    expect: ["collectd-core", "statistics collection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Select a metrics collector from approved repositories
A server needs a monitoring agent installed during the change window, and the ticket must work on both the Ubuntu hosts and the RHEL family hosts in the fleet. The administrator has to refresh package metadata, search for the correct package name, install it, and later prove which package owns a configuration file that was edited by hand. A failed install on one host stopped at a repository signature warning, so the ticket also asks how repositories are configured and why bypassing signature checks is not an acceptable shortcut. The final note must state how to update, how to remove the package, and how to list installed software for audit.
:::

## Package metadata, dependency planning and file ownership

### Debian and RPM package tools

**Package managers and formats**: Debian family systems use .deb packages through apt and dpkg, while RHEL family systems use .rpm packages through dnf and rpm. The manager resolves dependencies, verifies signatures where configured, and records installed files in a local database that dpkg -S or rpm -qf can query. Name apt for Debian family and dnf for RPM family.

**Metadata refresh**: apt update refreshes repository metadata without upgrading installed packages, while dnf automatically refreshes through its metadata cache during operations. Installing immediately after adding a repository needs that refresh first, or the new package name may not be found. Update metadata before install after repo changes.

**Search and information**: apt search and dnf search find candidate packages by name and description, and apt show or dnf info prints version, dependencies, and file lists for a chosen package. Installing the first search hit without that inspection is how similarly named wrong packages arrive. Inspect with show or info before installing.

| Action | Debian family | RHEL family |
|---|---|---|
| Refresh metadata | apt update | dnf makecache |
| Install | apt install pkg | dnf install pkg |
| Show package | apt show pkg | dnf info pkg |
| Owning package | dpkg -S path | rpm -qf path |

### Upgrades, removals and package trust

**Install, upgrade, and remove**: apt install and dnf install add a package with dependencies, apt upgrade and dnf upgrade move installed packages, and remove operations differ in whether configuration files remain. A purge on Debian removes configuration as well, while dnf remove behaviour should be checked with dnf repoquery or history output. State whether configuration should survive removal.

**File ownership queries**: dpkg -S /path and rpm -qf /path answer which package owns an installed file, and dpkg -L or rpm -ql lists every file a package installed. Those queries turn a mystery configuration file into a managed package decision. Answer ownership questions with dpkg -S or rpm -qf.

**Repository trust**: Repositories are configured in apt sources or dnf .repo files and packages are checked against repository signing keys. A signature failure is a stop sign for the change, because accepting an unverified package defeats the supply chain protection the manager provides. Never bypass signature verification to force an install.

## Check the candidate and installed binary

The Debian sequence refreshes metadata, confirms the exact package name, inspects its metadata, installs it, and proves ownership of its configuration file. The RHEL sequence mirrors it with dnf commands.

```bash
sudo apt update
apt search '^collectd-core$'
apt show collectd-core | head -n 20
sudo apt install collectd-core
dpkg-query -S /usr/sbin/collectd
dpkg-query -W collectd-core
```

apt update refreshes the metadata cache so the search results reflect the configured repositories, and the anchored search pattern confirms that collectd-core is the intended Ubuntu binary package rather than a similarly named plugin. apt show reveals the candidate version, source repository, and dependencies before anything is installed, which is the checkpoint that prevents surprise downloads. The install then resolves dependencies and records the package in the dpkg database, after which dpkg -S proves that the executable path belongs to that package and dpkg-query -W confirms the installed version for the audit note. If a signature warning had appeared, the correct action would be to stop and fix the repository key or source, not to add an option that skips verification. On RHEL family hosts the equivalent ticket lines use dnf install, dnf info, and rpm -qf, with the same inspection order. Removal planning also belongs in the ticket: apt remove keeps configuration by default while apt purge deletes it, and the monitoring team must decide which behaviour they want before uninstalling. That distinction, plus metadata refresh before install, is a frequent exam pattern disguised as a simple package question.

### Separate the repository candidate from the installed record

The APT `policy` query reports installed and candidate versions plus the priorities used during selection. This is especially helpful if the same name is present in multiple enabled archives. The example uses Ubuntu's `collectd-core` binary package through its normal repository workflow. If the site has a different approved monitoring agent, use the registry entry for that agent and its distribution's supported installation source. Confirm that the archive supports the installed release and architecture.

```console
$ apt-cache policy collectd-core
$ dpkg-query -S /usr/sbin/collectd
```

The second command queries the local database rather than deciding what the repository would install. If the executable was copied manually into a path, the package database can correctly report no owner even though the file exists. Conversely, an owner query proves what package records a path, while a separate file integrity or package verification operation is needed to learn whether the recorded executable was changed. Do not remove a working binary simply because one inventory source disagrees with another.

For an RPM fleet host, check the installed `collectd` build only where that package is actually available from the approved configuration, and use `rpm -qf` for ownership of an installed path. On a host using DNF5, `dnf5 repoquery --installed` filters to installed packages. An available package query can return a newer candidate without revealing what the running service uses. Keep both versions on the change record and check whether the package triggered a service restart automatically.

Close the ticket with the collector configuration path, unit status, actual submission and the first accepted metric at the destination. The installed package can be correct while the remote destination remains unreachable or rejects the connection. If the verification fails, first inspect the service and its configured destination rather than changing the package source again.

## Unexpected repositories and orphaned dependencies

- **Installing without refreshing metadata after adding a repo.** The new package may be invisible until apt update runs.
- **Skipping signature verification.** A warning means the trust chain failed and the change should stop.
- **Guessing package names from memory.** Search and show first, especially for similarly named plugins.
- **Forgetting removal semantics.** Debian remove and purge differ on configuration files.
- **Editing package owned files without noting ownership.** dpkg -S tells you a package upgrade may overwrite the edit.

:::exam-lens Installed package records and available builds
Use repository queries for candidates and the local package database for installed ownership. Review dependency changes before accepting an install or removal.
:::

## Record the package, origin and service check

- Package managers and formats: Name apt for Debian family and dnf for RPM family.
- Metadata refresh: Update metadata before install after repo changes.
- Search and information: Inspect with show or info before installing.
- Install, upgrade, and remove: State whether configuration should survive removal.
- File ownership queries: Answer ownership questions with dpkg -S or rpm -qf.
