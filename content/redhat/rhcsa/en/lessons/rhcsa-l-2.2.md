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
  - url: https://manpages.ubuntu.com/manpages/noble/man1/flatpak-remote-info.1.html
    title: "Ubuntu 24.04 LTS Flatpak remote-info reference"
    checked: 2026-12-23
    expect:
      - "Show information about an application or runtime in a remote"
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/pdf/administering_rhel_by_using_the_gnome_desktop_environment/restricting-the-desktop-session
    title: "Red Hat Enterprise Linux 10 Flatpak administration"
    checked: 2026-12-23
    expect:
      - "redhat-flatpak-repo"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Workstation Pilot Ticket: Flatpak Remote & Clean Teardown
A workstation engineering group needs a current graphical editor (`org.gimp.GIMP`) newer than the versions shipped in standard RHEL RPM repositories. On RHEL 10, EX200 explicitly includes **Flatpak** repository and package administration. You must register a system-wide Flatpak remote, install the application along with its required runtime, inspect its sandbox permissions, and cleanly remove both the application and orphaned runtimes when the pilot finishes.
:::

## How Flatpak differs from RPM/DNF

Flatpak is a parallel application distribution and sandboxing system targeting desktop and graphical applications on RHEL without disturbing core OS libraries managed by DNF:

| Concept | Flatpak term | Role in RHEL 10 |
|---|---|---|
| Repository | **Remote** | URL + GPG metadata source (such as `flathub` or an internal corporate Flatpak repo) |
| Base libraries | **Runtime** | Shared platform libraries (e.g., `org.gnome.Platform`) pulled automatically by apps |
| Software bundle | **Application** | Reverse-DNS ID (e.g., `org.gimp.GIMP`) running inside an isolated bubblewrap sandbox |
| Scope | **`--system` vs `--user`** | System-wide under `/var/lib/flatpak` (all users) vs per-user under `~/.local/share/flatpak` |

### Why installation scope trips up admins

Both remotes and installed applications carry a scope (`--system` is the default when installing as root/with sudo; `--user` scopes to the invoking account only). If you add a remote or install an application with `--user` as `admin`, other workstation users logging into the same RHEL host will not see the remote or application at all. For shared workstations and graded EX200 tasks, specify **`--system`** explicitly unless a prompt explicitly requests a per-user install.

## Managing Flatpak remotes, apps, and runtimes

Before searching for an application, always list configured remotes (`flatpak remotes --show-details`). An empty search result can reflect the remote scope, a disabled source, unavailable metadata, the search term, or platform availability.

```bash
# 1. Inspect existing remotes and installed bundles across system and user scopes
flatpak remotes --show-details
flatpak list --all

# 2. Add a system-wide Flatpak remote safely (idempotent with --if-not-exists)
sudo flatpak remote-add --system --if-not-exists flathub \
  https://dl.flathub.org/repo/flathub.flatpakrepo

# 3. Search the remote and inspect application metadata before installing
flatpak search GIMP
flatpak remote-info flathub org.gimp.GIMP

# 4. Install the application system-wide (pulls required runtime automatically)
sudo flatpak install --system -y flathub org.gimp.GIMP

# 5. Verify installed apps, runtimes, and sandbox permissions
flatpak list --app
flatpak list --runtime
flatpak info --show-permissions org.gimp.GIMP
```

### Updating, launching, and cleaning up orphaned runtimes

Keep Flatpak applications and shared runtimes current with `sudo flatpak update --system -y`. Launch an installed Flatpak from the CLI with `flatpak run org.gimp.GIMP`.

Because multiple applications can share a single runtime, uninstalling an application **leaves its runtime installed**. When tearing down a pilot or satisfying an exam removal task, consider `--unused` after reviewing which runtimes are no longer needed in that scope:

```bash
sudo flatpak uninstall --system -y org.gimp.GIMP
sudo flatpak uninstall --system --unused -y
flatpak list --all
```

If an entire temporary remote is being retired after a pilot, remove the remote definition as well (`sudo flatpak remote-delete --system flathub`) and verify `flatpak remotes` no longer lists it.

### Auditing sandbox overrides and corporate Flatpak mirrors

In enterprise RHEL 10 deployments, workstation teams rarely allow direct internet access to public Flathub. Instead, administrators configure an internal corporate Flatpak remote mirrored from the Red Hat Flatpak remote (`flatpaks.redhat.io`) or a curated internal HTTP mirror, keeping GPG verification active. When an application requires narrower or broader sandbox access (for example restricting home-directory reads or granting read-only access to `/srv/assets`), inspect defaults with `flatpak info --show-permissions <app-id>` and adjust them cleanly via `flatpak override --system --nofilesystem=home <app-id>` rather than disabling sandboxing globally. Always check `flatpak history` or `flatpak list --columns=application,version,origin,installation` after changes to document exact provenance (remote, version, runtime, and installation scope) in your change ticket so compliance audits can trace every desktop bundle alongside RPM packages. Before finishing an exam task, verify that `flatpak remotes` lists every required remote with the exact requested scope and name, and run `flatpak list --app --runtime` to confirm neither missing runtimes nor leftover uninstalled bundles remain.

## Quick reference: essential Flatpak commands

| Operational task | Command |
|---|---|
| List remotes with URLs and scope | `flatpak remotes --show-details` |
| Add a remote idempotently | `flatpak remote-add --if-not-exists <name> <url-or-.flatpakrepo>` |
| Disable / remove a remote | `flatpak remote-modify --disable <name>` / `flatpak remote-delete <name>` |
| Search & install an app | `flatpak search <term>` / `flatpak install -y <remote> <app-id>` |
| List apps vs runtimes | `flatpak list --app` / `flatpak list --runtime` |
| Inspect sandbox permissions | `flatpak info --show-permissions <app-id>` |
| Update everything | `flatpak update -y` |
| Remove app + orphaned runtimes | `flatpak uninstall -y <app-id> && flatpak uninstall --unused -y` |

## Compare a remote ref with the installed application

The Flatpak command reference demonstrates `remote-info` to read metadata for a specific app or runtime on a remote. Use the same explicit installation scope for the remote lookup and the installed app inspection. The Red Hat documentation for administering RHEL 10 with GNOME describes a separately configured Red Hat Flatpak remote. The public Flathub sample in this lesson is appropriate only where the workstation owner permits that upstream source.

```console
$ flatpak remote-info --system flathub org.gimp.GIMP
$ flatpak info --system org.gimp.GIMP
```

Compare the displayed ref, branch, version, runtime and origin as appropriate to the question. A remote ref tells you what is available; it does not establish that the workstation has the same revision installed. If two remotes offer an application with the same ID, specify the authorized remote during installation and record the actual origin afterward. A per-user application can remain available while a system-wide copy is removed, so verify both scopes if the retirement ticket mentions all users.

Check the app's runtime before deleting a repository. Other installed apps can still rely on a runtime from that origin. If removal of unused runtimes is part of the task, review the proposed removals first and keep the operation in the right scope. A workstation can also have locally changed Flatpak overrides, so record the application permissions separately from the installed version. For a known client issue, confirm the user can launch the intended app from a fresh session after the change rather than assuming a successful install proves the graphical application works.

:::predict Predict before checking: you install `org.gimp.GIMP` on a shared RHEL 10 workstation using `flatpak install --user flathub org.gimp.GIMP`. When colleague `bob` logs in and runs `flatpak list --app`, why is GIMP missing?
The `--user` flag installed the application and its runtime strictly under your personal `~/.local/share/flatpak` directory. Shared workstations require `--system` (storing bundles under `/var/lib/flatpak`) so every local account can launch the application.
:::

:::warning Common Flatpak administration mistakes
- **Searching before registering the remote**: `flatpak search` queries only configured remotes; verify `flatpak remotes` first.
- **Forgetting `flatpak uninstall --unused`**: removing the application leaves gigabytes of orphaned runtimes behind.
- **Mixing `--user` and `--system` scopes**: a remote added with `--user` is invisible to `sudo flatpak install --system`. Keep remote and install scopes aligned.
- **Ignoring sandbox permissions**: review `flatpak info --show-permissions` (filesystem, network, device access) before approving third-party apps on corporate workstations.
- **Expecting `rpm -q` or `dnf list` to show Flatpak apps**: Flatpak operates independently of the RPM database; verify Flatpak state strictly with `flatpak list` and `flatpak info`.
:::

:::exam-lens EX200 objective rhc-2.2 Flatpak checklist
- Add, list, modify, and delete Flatpak **remotes** (`flatpak remote-add`, `remotes`, `remote-delete`) with explicit `--system` vs `--user` scope.
- Install, update, inspect, and uninstall Flatpak **applications** and prune orphaned **runtimes** (`flatpak uninstall --unused`).
- Prove final state with `flatpak remotes`, `flatpak list --app`, and `flatpak list --runtime`.
:::
