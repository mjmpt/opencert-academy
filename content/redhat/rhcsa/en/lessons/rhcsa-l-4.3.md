---
id: rhcsa-l-4.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-4.3]
lang: en
title: "Mounting at boot by UUID or label, and swap"
summary: "Configure systems to mount file systems at boot by universally unique ID or label, and add partitions and logical volumes as swap."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man5/fstab.5.html
    title: "fstab manual page (man7.org)"
    checked: 2026-12-11
    expect: ["mount"]
  - url: https://man7.org/linux/man-pages/man8/mount.8.html
    title: "mount manual page (man7.org)"
    checked: 2026-12-11
    expect: ["mount point", "file system"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A server reboots after maintenance and the application fails because its data volume mounted late or not at all. Investigation shows the fstab entry used a device name that now resolves to a different disk after a controller change. The administrator rewrites persistent mounts by filesystem UUID, adds a swap logical volume the memory sizing review demanded, and proves both survive reboot. Boot persistence is where mount knowledge becomes exam grade.

## What you need to know

### fstab references filesystems, not device guesses

The /etc/fstab file lists one filesystem per line: device specification, mountpoint, type, options, dump flag, and pass number. Device names such as /dev/sdb1 are enumeration artefacts that shift with hardware changes. UUID= specifications reference the filesystem universally unique identifier printed by blkid, stable across device renames. LABEL= uses the filesystem label assigned at formatting. Boot processing reads fstab through local-fs-prepare and mount units, so an error here delays or fails boot depending on options such as nofail. Verifying entries with findmnt --verify or a test mount before reboot prevents self-inflicted unbootable systems.

Reference UUID in fstab. Device names are hypotheses, UUIDs are identities.

### Mount options control boot behaviour and runtime semantics

Options such as defaults bundle rw, suid, dev, exec, auto, nouser, and async. nofail lets boot continue when the device is absent, essential for removable or network adjacent mounts. noauto skips boot mounting for manual use. relatime balances atime updates against performance. The x-systemd family extends fstab with systemd behaviour such as required-by ordering. A data mount that must exist for the application should not carry nofail casually, while a scratch mount that must never block boot should. Options are policy written in abbreviated form, and exam tasks grade them literally.

Choose nofail deliberately per mount purpose. Boot resilience and data necessity pull in opposite directions.

### Swap is a filesystem type in the same table

Swap areas are created by formatting a partition or logical volume with mkswap, then referenced in fstab with type swap and options sw. Free memory and vm.swappiness govern how eagerly the kernel uses swap. Sizing is a workload decision: hibernation needs swap at least RAM sized, while general servers size for burst absorption. Adding swap online uses swapon by device path or UUID after formatting. The fstab entry then persists it. Exam tasks check both active swap from swapon --show and the persistent fstab line, because one without the other is half a configuration.

Format, activate, persist. Three steps, three verifications, one complete swap configuration.

### Labels aid humans, UUIDs aid machines

Filesystem labels assigned with mkfs -n or tune2fs (ext) and xfs_admin (XFS) are short human names such as DATA01. LABEL= references suit console readability and small fleets. UUIDs suit automation and hardware churn. Both survive device reordering because they describe the filesystem, not its slot. Renaming labels with tune2fs or xfs_admin -L updates the identity fstab should reference. The administrator migrates the scenario fstab from /dev names to UUIDs, then reboots to prove the data mount lands correctly regardless of enumeration order, which is the entire point of the exercise.

Labels for humans at the console, UUIDs for configuration that must survive hardware moves.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the post-maintenance mount failure and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Rewrite boot mounts by UUID and add swap that survives reboot.

1. Record current filesystem UUIDs and labels with blkid.
2. Rewrite fstab data entries from device paths to UUID specifications with deliberate options.
3. Verify fstab syntax and test mount points without rebooting yet.
4. Format the swap logical volume, activate it, and add the persistent fstab line.
5. Reboot and prove the data mount and swap both appear correctly.

```bash
blkid /dev/vgdata/lvdb
vim /etc/fstab  # UUID=... /dbdata xfs defaults,nofail 0 2
findmnt --verify
mount -a
mkswap /dev/vgdata/lvswap
swapon /dev/vgdata/lvswap
swapon --show
# fstab line: UUID=<uuid> none swap sw 0 0
```

blkid supplies the stable identities fstab needs. findmnt --verify catches syntax and target errors before reboot trusts the file. Mounting all entries proves runtime correctness, while swapon plus the fstab line completes the three step swap pattern. The reboot that follows is the actual grade: persistence, not session state.

| Reference | Survives device renames | Best for |
|---|---|---|
| UUID= | Yes | fstab and automation |
| LABEL= | Yes | Human readable small fleets |
| /dev/sdX name | No | Temporary interactive mounts |
| Swap type line | With UUID spec yes | Persistent swap activation |

## Common pitfalls

- **Device names in fstab.** Enumeration shifts break mounts. Use UUID specifications.
- **nofail on critical data mounts.** Boot succeeds, application fails later confusingly. Match options to purpose.
- **Swap formatted but not persisted.** swapon alone vanishes at reboot. Complete the fstab line.
- **Editing fstab without verification.** findmnt --verify before reboot. Syntax errors delay boot.
- **Assuming mount -a proves boot.** Runtime success differs from boot ordering. Reboot to prove persistence.

## Exam focus

- Reference filesystems by UUID or label in fstab.
- Choose mount options matching boot resilience needs.
- Create, activate, and persist swap correctly.
- Verify mounts and swap after a real reboot.

## Summary

- The post-maintenance mount failure comes first: read the current state before changing anything.
- **fstab references filesystems, not device guesses**: The /etc/fstab file lists one filesystem per line: device specification, mountpoint, type, options, dump flag, and pass number.
- **Mount options control boot behaviour and runtime semantics**: Options such as defaults bundle rw, suid, dev, exec, auto, nouser, and async.
- **Swap is a filesystem type in the same table**: Swap areas are created by formatting a partition or logical volume with mkswap, then referenced in fstab with type swap and options sw.
- **Labels aid humans, UUIDs aid machines**: Filesystem labels assigned with mkfs -n or tune2fs (ext) and xfs_admin (XFS) are short human names such as DATA01.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
