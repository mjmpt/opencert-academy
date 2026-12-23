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
| **Red Hat CDN / subscribed repo** | `sudo dnf install -y <pkg>` | Resolves deps & checks Red Hat GPG key automatically |
| **Standalone local RPM file** | `sudo dnf install -y ./patch.rpm` | Checks GPG signature (`rpm -K` first) and pulls missing deps from enabled repos |
| **Temporary remote repo URL** | `sudo dnf --repofrompath=tmp,https://repo.example/el10 install <pkg>` | Installs without permanently adding a `.repo` file |
| **Stage RPMs without installing** | `dnf download --resolve <pkg>` | Downloads package + dependencies for offline sneakernet transfer |

### Pre-verifying local media before installation

Never trust a standalone RPM file blindly. Check both cryptographic digest and GPG signature before installing:

```bash
sha256sum ./patch.rpm
rpm -K ./patch.rpm
# Import vendor key if not yet trusted in RPM DB:
# sudo rpm --import /etc/pki/rpm-gpg/RPM-GPG-KEY-vendor
sudo dnf install -y ./patch.rpm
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

# Add a persistent kernel command-line argument to ALL kernels (and future installs)
sudo grubby --update-kernel=ALL --args="net.ifnames=0"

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
