---
id: rhcsa-l-5.4
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-5.4]
lang: en
title: "Package sources at install time and bootloader maintenance"
summary: "Install and update packages from the CDN, a remote repository, or local files, and modify the system bootloader correctly."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/dnf.8.html
    title: "dnf manual page (man7.org)"
    checked: 2026-12-11
    expect: ["DNF", "package"]
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-11
    expect: ["systemctl", "unit"]
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/managing_monitoring_and_updating_the_kernel/configuring-kernel-command-line-parameters
    title: "RHEL 10 kernel command-line management"
    checked: 2026-12-23
    expect:
      - "grubby"
  - url: https://www.freedesktop.org/software/systemd/man/257/kernel-command-line.html
    title: "systemd 257 kernel startup options"
    checked: 2026-12-23
    expect:
      - "systemd.show_status"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Change Ticket: Air-Gapped RPM Patch & Persistent GRUB2 Kernel Tuning
You have two maintenance tasks across RHEL 10 hosts: install a vendor patch delivered as a local `.rpm` file on an air-gapped server while verifying its GPG signature and resolving dependencies cleanly, and modify the system bootloader on a second server to change the GRUB timeout, select a persistent default kernel, and add a persistent kernel boot parameter (`systemd.log_level=info` or `net.ifnames=0`) that survives kernel updates and reboots.
:::

## Installing and verifying packages across all three RPM sources

DNF unifies installations across Red Hat CDN subscriptions, remote corporate HTTP/HTTPS repositories, and standalone local `.rpm` files:

| Package source | Command pattern | Dependency & trust handling |
|---|---|---|
| **Red Hat CDN / subscribed repo** | `sudo dnf install <pkg>` | Resolves deps & checks Red Hat GPG key automatically |
| **Standalone local RPM file** | `sudo dnf install ./patch.rpm` | Verify the approved signature with RPM before installation. DNF uses available sources for dependencies. |
| **Temporary remote repo URL** | `sudo dnf --repofrompath=tmp,https://repo.example/el10 install <pkg>` | Installs without permanently adding a `.repo` file |
| **Stage RPMs without installing** | `dnf download --resolve <pkg>` | Downloads package + dependencies for offline sneakernet transfer |

### Pre-verifying local media before installation

Never trust a standalone RPM file blindly. Check both cryptographic digest and GPG signature before installing:

```bash
sha256sum ./patch.rpm
rpm -K ./patch.rpm
# Import vendor key if not yet trusted in RPM DB:
# sudo rpm --import /etc/pki/rpm-gpg/RPM-GPG-KEY-vendor
sudo dnf install ./patch.rpm
rpm -q patchpkg
```

Prefer `dnf install ./patch.rpm` over raw `rpm -ivh ./patch.rpm` because DNF records the transaction in `dnf history` and resolves dependencies automatically.

## Maintaining GRUB 2 and BLS boot entries persistently on RHEL 10

RHEL 10 uses **Boot Loader Specification (BLS)** entries stored under `/boot/loader/entries/*.conf` alongside `/etc/default/grub` and `/boot/grub2/grub.cfg` (on both BIOS and UEFI systems, modern RHEL uses a unified `/boot/grub2/grub.cfg` pointed to by `/boot/efi/EFI/redhat/grub.cfg` stub).

**Never hand-edit `/boot/grub2/grub.cfg`**: the next kernel install or `grub2-mkconfig` run overwrites manual edits silently. Instead, use the two official RHEL tools:

### 1. Managing default kernels and kernel arguments with `grubby` (preferred on RHEL)

`grubby` modifies BLS entries and `grubenv` directly, cleanly, and persistently across BIOS and UEFI:

```bash
# List every installed kernel with its index, path, title, and args
sudo grubby --info=ALL

# Show the current default kernel
sudo grubby --default-kernel
sudo grubby --default-index

# Set a specific kernel permanently as the default
sudo grubby --set-default=/boot/vmlinuz-6.12.0-55.el10.x86_64

# Add a persistent kernel argument to all currently installed entries when approved
sudo grubby --update-kernel=ALL --args="systemd.show_status=yes"

# Remove an unwanted kernel argument
sudo grubby --update-kernel=ALL --remove-args="quiet"
```

### 2. Editing `/etc/default/grub` and regenerating `grub.cfg`

When modifying GRUB menu settings such as `GRUB_TIMEOUT=5`, `GRUB_DEFAULT=saved`, or `GRUB_CMDLINE_LINUX`, edit `/etc/default/grub` and regenerate `/boot/grub2/grub.cfg`:

```bash
grep -E '^(GRUB_TIMEOUT|GRUB_DEFAULT|GRUB_CMDLINE_LINUX)' /etc/default/grub
# After editing /etc/default/grub:
sudo grub2-mkconfig -o /boot/grub2/grub.cfg

# Inspect saved default environment variables
sudo grub2-editenv list

# After reboot, prove what the running kernel actually received
cat /proc/cmdline
uname -r
```

Note that `grub2-mkconfig` regenerates `/boot/grub2/grub.cfg` (add `--update-bls-cmdline` if you changed `GRUB_CMDLINE_LINUX` in `/etc/default/grub` and want existing BLS entries under `/boot/loader/entries/` refreshed as well). On hosts with multiple installed kernels after `dnf update`, keep `installonly_limit=3` in `/etc/dnf/dnf.conf` so older known-good kernels remain selectable at the GRUB menu if a newly installed kernel regresses on hardware drivers. When staging patches for disconnected datacenters, you can build a local directory repository with `createrepo_c /var/localrepo` and point a `.repo` file to `baseurl=file:///var/localrepo`, letting `dnf install` resolve local dependencies cleanly while retaining full `rpm -K` GPG signature checks and complete `dnf history` transaction auditability across every offline maintenance window.

## Complete bootloader verification checklist

| Bootloader question | Authoritative proof command |
|---|---|
| Which kernels and args are configured in BLS? | `sudo grubby --info=ALL` |
| Which kernel boots by default? | `sudo grubby --default-kernel` / `grub2-editenv list` |
| What GRUB timeout and template defaults are saved? | `cat /etc/default/grub` |
| What arguments did the **running** kernel actually boot with? | `cat /proc/cmdline` |

## Change one approved kernel entry and retain the known-good option

The RHEL 10 kernel documentation demonstrates `grubby` updates for all entries or for an individual kernel path. For a change intended to affect only the next test boot, first record the unchanged entries and the intended kernel using `grubby --info=ALL`. The chosen argument and expected running behavior must come from the applicable product guide. The example uses a status display argument, which can be safely verified on a training VM without renaming interfaces or altering storage identity.

```bash
candidate=$(sudo grubby --default-kernel)
sudo grubby --info="$candidate"
sudo grubby --update-kernel="$candidate" --args="systemd.show_status=yes"
sudo grubby --info="$candidate"
```

If the test does not meet the approved outcome, use the unchanged console entry when appropriate and revert the same known argument on the same targeted entry. Record its previous value because blindly removing a parameter can revert a different preexisting policy. Confirm that the kernel or entry selected for verification is actually running before drawing conclusions from `/proc/cmdline`. Where the site relies on future kernel installs inheriting settings, confirm inheritance through the documented update path instead of assuming that an observed entry's state will apply to every generated entry.

For the disconnected RPM installation, validate the entire dependency plan using the staged repository metadata. A trusted signature and matching digest tell you about the package file. They do not prove that the package targets your RHEL variant or that the required related builds are present on the disconnected host. Use the documented DNF transaction preview or confirmation summary and verify the actual installed versions before starting application tests. Keep the prior kernel available until the new running system demonstrates the required boot and workload behavior.

Close the patch ticket with a record of the package version, selected kernel, saved args and live args. The bootloader source configuration can be correct while the machine used a different menu entry. The installed package can also be correct while older code remains active until reboot. These two observations are separate parts of the same maintenance result.

:::predict Predict before checking: on RHEL 10, you edit `GRUB_CMDLINE_LINUX` in `/etc/default/grub` to append `audit=1`, run `grub2-mkconfig -o /boot/grub2/grub.cfg` (without `--update-bls-cmdline`), and reboot. Why might `cat /proc/cmdline` still lack `audit=1`?
RHEL uses BLS drop-in files under `/boot/loader/entries/*.conf` whose `options` lines are NOT overwritten by a plain `grub2-mkconfig` unless you pass **`--update-bls-cmdline`** (or apply kernel args directly via **`grubby --update-kernel=ALL --args="audit=1"`**). Always prove kernel parameters with `cat /proc/cmdline` after reboot.
:::

:::warning Common local install and bootloader pitfalls
- **Editing `/boot/grub2/grub.cfg` directly**: overwritten on the next `grub2-mkconfig` or kernel update; edit `/etc/default/grub` or use `grubby`.
- **Running `rpm -ivh` instead of `dnf install ./file.rpm`**: skips dependency resolution and omits the install from `dnf history`.
- **Confusing one-time GRUB menu edits (`e` at boot) with persistent config**: GRUB screen edits vanish after one boot; persist changes via `grubby` or `/etc/default/grub`.
- **Forgetting to verify `/proc/cmdline` after reboot**: config files express intent; `/proc/cmdline` and `uname -r` prove running kernel reality.
:::

:::exam-lens EX200 objective rhc-5.4 package sources & bootloader checklist
- Install and verify packages from CDN, remote repositories, and local `.rpm` files (`rpm -K`, `sha256sum`, `dnf install ./file.rpm`, `rpm -q`).
- Inspect and modify persistent bootloader defaults, timeouts, and kernel arguments using `grubby` (`--info=ALL`, `--set-default`, `--update-kernel=ALL --args=...`) and `/etc/default/grub` + `grub2-mkconfig -o /boot/grub2/grub.cfg --update-bls-cmdline`.
- Prove running kernel version (`uname -r`) and parameters (`cat /proc/cmdline`) after reboot.
:::
