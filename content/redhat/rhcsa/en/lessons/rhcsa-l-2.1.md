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

:::brief Provisioning Ticket: Corporate Repo Setup & Agent Deployment
A freshly provisioned RHEL 10 server must pull `corp-agent` from an internal HTTP RPM repository (`https://repos.example.com/internal/BaseOS`), remove an unauthorized `trial-tool` package cleanly, and confirm which RPM owns `/usr/sbin/semanage`. Right now `dnf install corp-agent` returns `No match for argument`, because the internal repository has not been configured yet.
:::

## Configuring RPM repositories under `/etc/yum.repos.d/`

DNF resolves every package and dependency exclusively from enabled repositories defined in `/etc/dnf/dnf.conf` and `/etc/yum.repos.d/*.repo`. On EX200, configuring the two exam repositories (`BaseOS` and `AppStream`, or a custom internal repo) is normally your very first task because every subsequent software install depends on it.

Anatomy of a clean `.repo` stanza (`/etc/yum.repos.d/internal.repo`):

```ini
[corp-internal]
name=Corporate Internal Packages
baseurl=https://repos.example.com/internal/
enabled=1
gpgcheck=1
gpgkey=https://repos.example.com/internal/RPM-GPG-KEY-corp
```

You can also add or toggle repositories via `dnf config-manager` (from `dnf-plugins-core`):

```bash
sudo dnf config-manager --add-repo https://repos.example.com/internal/agent.repo
sudo dnf config-manager --set-enabled corp-internal
sudo dnf config-manager --set-disabled corp-testing
dnf repolist --all
```

Keep `gpgcheck=1` enabled with the vendor or corporate `gpgkey` URL whenever signing keys are provided; disable `gpgcheck=0` only if an explicit lab/exam instruction states the internal mirror is unsigned.

## Installing, removing, querying, and rolling back transactions

DNF handles dependency-resolved transactions across repositories, while `rpm` queries the local RPM database directly and instantaneously:

| Goal | Command | Notes |
|---|---|---|
| List active repositories | `dnf repolist` | Add `--all` to see disabled repos too |
| Search package names/descriptions | `dnf search <term>` | Fast keyword search across enabled metadata |
| Inspect package version & repo | `dnf info <pkg>` | Works for installed and available packages |
| Find which package provides a file/binary | `dnf provides '*/semanage'` | Works **even if the package is not installed yet** |
| Find which installed package owns a file | `rpm -qf /etc/hosts` | Instant local RPM DB lookup |
| List all files installed by an RPM | `rpm -ql <pkg>` (or `-qc` for config files) | Great for locating configs and systemd units |
| Install / remove packages | `dnf install -y <pkg>` / `dnf remove -y <pkg>` | Review dependency removals before confirming |
| Audit or undo a past transaction | `dnf history list` / `dnf history undo <ID>` | Reverts mistakes cleanly |
| Inspect/install package groups | `dnf group list` / `dnf group install "Development Tools"` | Installs curated sets of RPMs |

Note on kernel updates (`dnf update`): DNF installs a new kernel **alongside** the existing kernel and sets it as the default boot entry without replacing the running kernel in memory until the next reboot.

## Hands-on RHEL 10 SSH lab: DNF repository & package operations

Work through the repository check, file-provider lookup, package installation, and independent `rpm -q` verification right at the RHEL 10 prompt:

```oca-lab
{
  "id": "rhcsa-l-2-1-dnf-term",
  "type": "terminal",
  "title": "RHEL 10 Console: DNF Repositories, Provides & Package Verification",
  "prompt": "Complete the three DNF/RPM package tasks below (try 'cat /etc/yum.repos.d/internal.repo' to inspect the repo file).",
  "trademark": "Browser-based RHEL 10 bash practice console. Red Hat and Red Hat Enterprise Linux are proprietary products and trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 bash",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "files": {
    "/etc/yum.repos.d/internal.repo": "[corp-internal]\nname=Corporate Internal Packages\nbaseurl=https://repos.example.com/internal/\nenabled=1\ngpgcheck=1\n"
  },
  "commands": {
    "dnf repolist": "repo id                 repo name\nrhel-10-baseos          Red Hat Enterprise Linux 10 - BaseOS\nrhel-10-appstream       Red Hat Enterprise Linux 10 - AppStream\ncorp-internal           Corporate Internal Packages",
    "dnf provides": "policycoreutils-python-utils-3.7-2.el10.noarch : SELinux policy core python utilities\nRepo        : rhel-10-appstream\nFilename    : /usr/sbin/semanage",
    "dnf install": "Installing:\n corp-agent   x86_64   2.4.1-1.el10   corp-internal   4.2 M\nComplete!",
    "dnf remove": "Removing:\n trial-tool   x86_64   0.9.0-1.el10   @corp-internal  1.1 M\nComplete!",
    "rpm -q": "corp-agent-2.4.1-1.el10.x86_64"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "List enabled DNF repositories to confirm corp-internal is active.",
      "hint": "Try: dnf repolist",
      "accept": [
        "^(sudo\\s+)?dnf\\s+repolist(\\s+--all)?$"
      ],
      "success": "Confirmed rhel-10-baseos, rhel-10-appstream, and corp-internal are enabled.",
      "diagnostics": [
        { "match": "^(sudo\\s+)?dnf\\s+list", "why": "dnf list shows packages; use dnf repolist to verify configured repositories." }
      ]
    },
    {
      "id": "t2",
      "prompt": "Find which RPM package provides the semanage binary (use dnf provides).",
      "hint": "Try: dnf provides '*/semanage' (or dnf provides /usr/sbin/semanage)",
      "accept": [
        "^(sudo\\s+)?dnf\\s+provides\\s+['\"]?(\\*?/)?(usr/sbin/)?semanage['\"]?$"
      ],
      "success": "Identified policycoreutils-python-utils as the package providing /usr/sbin/semanage.",
      "diagnostics": [
        { "match": "^rpm\\s+-qf", "why": "rpm -qf only checks already-installed files; use dnf provides '*/semanage' to search repositories before installing." }
      ]
    },
    {
      "id": "t3",
      "prompt": "Install corp-agent with DNF and verify installation using rpm -q corp-agent (you can chain with && or run rpm -q after install).",
      "hint": "Try: sudo dnf install -y corp-agent && rpm -q corp-agent",
      "accept": [
        "^(sudo\\s+)?dnf\\s+install\\s+(-y\\s+)?corp-agent(\\s+-y)?\\s*&&\\s*rpm\\s+-q\\s+corp-agent$",
        "^rpm\\s+-q\\s+corp-agent$"
      ],
      "success": "Installed corp-agent and confirmed corp-agent-2.4.1-1.el10.x86_64 in the local RPM database.",
      "diagnostics": [
        { "match": "^(sudo\\s+)?dnf\\s+install\\s+(-y\\s+)?corp-agent(\\s+-y)?$", "why": "Good install! Now verify the local RPM database directly with: rpm -q corp-agent" }
      ]
    }
  ]
}
```

## Confirming clean removal and checking DNF history

After installing `corp-agent`, remove the unauthorized `trial-tool` package and confirm the RPM database no longer lists it:

```bash
sudo dnf remove -y trial-tool
rpm -q trial-tool; echo "exit=$?"
# Expected: package trial-tool is not installed / exit=1

dnf history list | head -n 10
```

:::predict Predict before checking: you run `dnf install corp-agent` and DNF prints `Error: Unable to find a match: corp-agent`, even though the file `/etc/yum.repos.d/internal.repo` exists on disk. What are the first two fields to inspect inside `internal.repo`?
Check `enabled=1` (a disabled repo returns zero packages) and `baseurl=` (a typo or missing trailing path prevents DNF from loading `repodata/repomd.xml`), then confirm visibility with `dnf repolist` and `dnf clean all && dnf makecache`.
:::

:::warning Common DNF and RPM repository mistakes
- **Skipping `dnf repolist` after writing a `.repo` file**: typos in `[repo-id]`, `baseurl=`, or `enabled=0` silently hide packages until tested.
- **Disabling `gpgcheck` unnecessarily**: undermines package integrity; import or point `gpgkey=` to the official GPG key instead.
- **Running `dnf remove -y` without checking dependencies**: removing a shared library package can unexpectedly remove dozens of core packages; inspect the transaction summary first.
- **Confusing `rpm -qf` with `dnf provides`**: `rpm -qf` queries only installed files; `dnf provides '*/command'` searches all enabled repositories for packages you have not installed yet.
:::

:::exam-lens EX200 objective rhc-2.1 DNF & RPM checklist
- Write valid `/etc/yum.repos.d/*.repo` files (`[id]`, `name`, `baseurl`, `enabled`, `gpgcheck`, `gpgkey`) or configure them via `dnf config-manager` and confirm with `dnf repolist`.
- Install, update, and remove packages and groups (`dnf install`, `dnf remove`, `dnf update`, `dnf group install`) and undo mistakes with `dnf history undo`.
- Query repositories and installed packages accurately (`dnf provides`, `dnf info`, `rpm -q`, `rpm -ql`, `rpm -qc`, `rpm -qf`).
:::
