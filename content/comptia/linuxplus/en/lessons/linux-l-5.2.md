---
id: linux-l-5.2
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-5.2]
lang: en
title: "Troubleshooting hardware, storage, and OS boot issues"
summary: "Diagnose failed boots and storage faults by localising firmware, kernel, mount, filesystem, and service layers in order."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/journalctl.1.html
    title: "journalctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["journal", "messages"]
  - url: https://man7.org/linux/man-pages/man8/lsblk.8.html
    title: "lsblk manual page (man7.org)"
    checked: 2026-12-09
    expect: ["list block devices", "tree"]
  - url: https://man7.org/linux/man-pages/man5/fstab.5.html
    title: "fstab manual page (man7.org)"
    checked: 2026-12-09
    expect: ["mount"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A server fails to boot after the weekend, stopping at a text prompt that offers emergency mode. The last change before the holiday was adding a data disk and editing fstab, so the boot ticket must work through stages in order: firmware found the disk, bootloader loaded the kernel, the kernel mounted the root filesystem, and then a bad mount entry stopped the boot. The administrator must gather evidence with lsblk, blkid, journalctl for the failed boot listing, and mount output, then correct the fstab entry without rebuilding the system. The same method applies to the later full disk alert on another host, where df and du separate capacity from mount mistakes.

## What you need to know

### Core ideas for this ticket


**Boot stage localisation**: Each stage leaves different evidence: firmware menus for disk selection, bootloader menus for kernel choice, kernel messages for device detection, and systemd messages for service and mount failures. Naming the stage reached narrows the tools and media needed for recovery. Ask which stage stopped before choosing a tool.

**Failed boot journalctl**: journalctl --list-boots numbers boots, and journalctl -b -1 or -b <id> reads the previous boot that failed. Filtering by priority err shows mount and service failures without wading through routine messages. Read the failed boot with list-boots and -b.

**fstab failures**: A wrong UUID, device name, or option in fstab can fail a non root mount at boot and drop systemd into emergency mode, while a root filesystem failure can stop earlier. mount -a tests the file after correction without rebooting. Test fstab corrections with mount -a.

| Stage | Evidence | First tool |
|---|---|---|
| Firmware | Wrong disk selected | Boot menu |
| Bootloader | Kernel entry missing | GRUB menu |
| Kernel | Device errors | dmesg, journal -b |
| Mounts and services | Emergency mode | journalctl failed boot |

### How the pieces fit together

**Filesystem checks**: fsck checks ext filesystems offline after an unclean shutdown, while XFS has its own repair tooling and guidance. Running fsck on a mounted filesystem is dangerous, so boot media or emergency mode provides the offline context. Never fsck a mounted root filesystem live.

**Storage errors in logs**: Kernel logs reporting I/O errors, ATA resets, or medium errors point at failing disks or cables rather than application bugs. SMART attributes and vendor tools add reallocated sector counts for hardware decisions. Treat repeated I/O errors as hardware evidence.

**Rescue access**: Single user and emergency targets start a minimal root shell for repair, while installation media can chroot into the installed system for deeper fixes. Verify the root filesystem state before editing boot configuration from rescue media. Boot rescue media when normal boot cannot start.

Work in a fixed order: confirm the ticket symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because Linux tools often report different layers at once. A service can be enabled yet inactive, a filesystem can be mounted yet full, and a route can exist while the neighbour is down. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.

### Reading output and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a mount that is not in the boot configuration, a service that is enabled but not started, or a rule added to the wrong runtime set will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the parent directory of a new mount, the other users in a group you modified, or the other zones on the same firewall host.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

List boots to identify the failed boot index, read its errors, compare filesystem UUIDs with the fstab entries, test corrected mounts with mount -a, and reload systemd definitions.

```bash
journalctl --list-boots --no-pager
sudo journalctl -b -1 -p err --no-pager | tail -n 40
lsblk -f
blkid
sudo mount -a
sudo systemctl daemon-reload
```

journalctl --list-boots gives each boot an index, and reading boot -1 at error priority retrieves the failure that dropped the previous boot into emergency mode, which is faster than guessing from the current boot. lsblk -f shows filesystem labels and UUIDs per partition, and blkid confirms the authoritative identifier for the data disk added before the holiday. The correction replaces the wrong entry in fstab with the UUID based line, and mount -a applies the whole file safely so a remaining typo surfaces immediately rather than at the next reboot. daemon-reload refreshes systemd mount unit handling after the file change. If the filesystem itself were damaged, fsck on the unmounted data filesystem from rescue mode would be the next step, never on a mounted root. Hardware errors change the plan: repeated I/O errors in the kernel log mean replacing the disk and restoring from backup, not editing configuration. The ticket conclusion then states the stage precisely: firmware and bootloader succeeded, the kernel mounted root, and the boot stopped at local filesystem mount due to the incorrect fstab entry. Exam scenarios reward that localisation, with options that test fstab before reboot, read the previous boot journal, and reserve fsck for offline filesystems.

## Common pitfalls

- **Reinstalling after a mount failure.** A bad fstab entry is corrected in emergency mode or rescue media.
- **Running fsck on a mounted filesystem.** Offline checking requires the filesystem to be unmounted.
- **Reading only the current boot journal.** The failed boot is index -1 in journalctl.
- **Treating I/O errors as configuration faults.** Repeated kernel I/O errors point at hardware.
- **Editing fstab and rebooting untested.** mount -a validates the file safely first.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For troubleshooting hardware, storage, and os boot issues, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Boot stage localisation: Ask which stage stopped before choosing a tool.
- Failed boot journalctl: Read the failed boot with list-boots and -b.
- fstab failures: Test fstab corrections with mount -a.
- Filesystem checks: Never fsck a mounted root filesystem live.
- Storage errors in logs: Treat repeated I/O errors as hardware evidence.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
