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

## Scenario

A server in a datacentre without internet needs a patch package delivered on media, while a second server needs the bootloader default changed so a newer kernel boots first. The administrator installs from a local file with full signature verification, updates from the remote repository, then adjusts GRUB defaults through the persistent configuration rather than editing generated files that the next grub2-mkconfig will overwrite. Source selection and generated file discipline are the paired skills.

## What you need to know

### DNF installs from streams, remotes, and local files

The dnf install command accepts package names resolved through repositories, explicit RPM file paths, or groups and module streams. Local file installs with dnf install ./package.rpm still resolve dependencies from repositories and verify signatures when configured. Downloading without installing uses dnf download for staging media. Updates select from enabled repositories with the same transaction review as installs. Source provenance matters for audit: CDN subscription content, corporate mirrors, and vendor local files carry different trust and support implications. Exam tasks specify the source precisely because the command shape differs by source type.

Match command shape to source: names for repositories, paths for local files, verification always.

### Local media installs need pre-verification

RPM files delivered on media should be checked with rpm -K or dnf check signature behaviour before installation, confirming the signature matches a trusted key. File names lie and media corrupts, so checksum comparison against publisher values precedes trust. Installing unsigned local packages requires deliberate override flags that policy may forbid. The offline server workflow is verify media, install locally with dependency resolution from a local repository directory if needed, then query rpm state as proof. Skipping verification converts a supply chain control point into a hole.

Verify signatures and checksums before local installs. Media is untrusted until checked.

### GRUB defaults live in /etc/default/grub

The generated /boot/grub2/grub.cfg is rebuilt from /etc/default/grub plus scripts in /etc/grub.d. Editing grub.cfg directly works until the next grub2-mkconfig overwrites it, the classic persistence trap. Setting GRUB_TIMEOUT, GRUB_DEFAULT (index or title), and kernel parameters such as crashkernel in /etc/default/grub, then regenerating with grub2-mkconfig -o /boot/grub2/grub.cfg, is the durable path. menuentry titles in the generated file show what indexes mean. Default kernel selection for one boot differs from persistent default changes through grub2-set-default, another distinction exam tasks probe.

Edit the source, regenerate the output. Direct grub.cfg edits are temporary by design.

### Kernel command line changes need regeneration too

Parameters such as net.ifnames=0 for predictable naming exceptions or resume= for hibernation live on linux entries in grub.cfg, sourced from GRUB_CMDLINE_LINUX in /etc/default/grub. Adding parameters there and regenerating propagates them to all entries. Runtime inspection reads /proc/cmdline to prove what the running kernel received. Bootloader modification tasks grade both the persistent source file and the regenerated output, because either alone is half the job. The administrator verifies with grub2-mkconfig output inspection and a reboot when the task allows, proving the new default or parameter actually took effect.

Prove with /proc/cmdline after reboot. Intentions in config files are not running parameters.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the offline patch and bootloader default and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Install a patch from local media and change the persistent bootloader default.

1. Verify the local RPM signature and checksum before installation.
2. Install the local package with dependency resolution and confirm with rpm -q.
3. Set the persistent GRUB default and timeout in /etc/default/grub.
4. Regenerate grub.cfg and inspect the resulting default entry.
5. Reboot and prove the intended kernel or parameter took effect.

```bash
sha256sum patch.rpm
rpm -K patch.rpm
dnf install -y ./patch.rpm
rpm -q patchpkg
grep -E "GRUB_DEFAULT|GRUB_TIMEOUT" /etc/default/grub
grub2-mkconfig -o /boot/grub2/grub.cfg
grub2-editenv list
cat /proc/cmdline
```

Signature and checksum checks precede the local install, dependency resolution still comes from repositories, and rpm queries prove state. Bootloader changes edit the persistent /etc/default/grub source, regenerate the output, and verify through the environment list. The running kernel line finally proves effect after reboot rather than intent before it.

| Source | Command shape | Trust check |
|---|---|---|
| CDN repository | dnf install name | Subscription trust, signed content |
| Remote repo file | dnf install ./file.rpm | Signature plus checksum first |
| Local directory repo | dnf --repofrompath install | Media verification, key import |
| Bootloader default | /etc/default/grub plus mkconfig | grub2-editenv list |

## Common pitfalls

- **Editing grub.cfg directly.** Regeneration overwrites it. Edit /etc/default/grub instead.
- **Installing unverified local media.** Signatures and checksums exist for this decision. Verify first.
- **One-boot changes confused with persistent defaults.** grub2-set-default persists, menu edits do not. Name which you need.
- **Skipping the runtime proof.** /proc/cmdline shows reality. Config files show intent.
- **Ignoring dependency resolution for local files.** A lone RPM without deps fails mid-transaction. Let DNF resolve.

## Exam focus

- Install packages from CDN, remote, and local sources correctly.
- Verify signatures and checksums for local media installs.
- Modify bootloader defaults through /etc/default/grub and regeneration.
- Prove bootloader changes in the running kernel line.

## Summary

- The offline patch and bootloader default comes first: read the current state before changing anything.
- **DNF installs from streams, remotes, and local files**: The dnf install command accepts package names resolved through repositories, explicit RPM file paths, or groups and module streams.
- **Local media installs need pre-verification**: RPM files delivered on media should be checked with rpm -K or dnf check signature behaviour before installation, confirming the signature matches a trusted key.
- **GRUB defaults live in /etc/default/grub**: The generated /boot/grub2/grub.
- **Kernel command line changes need regeneration too**: Parameters such as net.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
