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
  - url: https://www.freedesktop.org/software/systemd/man/257/systemd.special.html
    title: "systemd emergency and rescue targets, version 257"
    checked: 2026-12-23
    expect:
      - "does not pull in other services or mounts"
  - url: https://man7.org/linux/man-pages/man8/findmnt.8.html
    title: "util-linux mountpoint inspection"
    checked: 2026-12-23
    expect:
      - "when checks of path elements are unwanted"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A newly added disk leads to an emergency shell
A server fails to boot after the weekend, stopping at a text prompt that offers emergency mode. The last change before the holiday was adding a data disk and editing fstab, so the boot ticket must work through stages in order: firmware found the disk, bootloader loaded the kernel, the kernel mounted the root filesystem, and then a bad mount entry stopped the boot. The administrator must gather evidence with lsblk, blkid, journalctl for the failed boot listing, and mount output, then correct the fstab entry without rebuilding the system. The same method applies to the later full disk alert on another host, where df and du separate capacity from mount mistakes.
:::

## Boot stages, device discovery and filesystem state

### Firmware, bootloader and kernel stages

**Boot stage localisation**: Each stage leaves different evidence: firmware menus for disk selection, bootloader menus for kernel choice, kernel messages for device detection, and systemd messages for service and mount failures. Naming the stage reached narrows the tools and media needed for recovery. Ask which stage stopped before choosing a tool.

**Failed boot journalctl**: journalctl --list-boots numbers boots, and journalctl -b -1 or -b <id> reads the previous boot that failed. Filtering by priority err shows mount and service failures without wading through routine messages. Read the failed boot with list-boots and -b.

**fstab failures**: A wrong UUID, device name, or option in fstab can fail a non root mount at boot and drop systemd into emergency mode, while a root filesystem failure can stop earlier. mount -a tests the file after correction without rebooting. Test fstab corrections with mount -a.

| Stage | Evidence | First tool |
|---|---|---|
| Firmware | Wrong disk selected | Boot menu |
| Bootloader | Kernel entry missing | GRUB menu |
| Kernel | Device errors | dmesg, journal -b |
| Mounts and services | Emergency mode | journalctl failed boot |

### Mounted volumes and failed dependencies

**Filesystem checks**: fsck checks ext filesystems offline after an unclean shutdown, while XFS has its own repair tooling and guidance. Running fsck on a mounted filesystem is dangerous, so boot media or emergency mode provides the offline context. Never fsck a mounted root filesystem live.

**Storage errors in logs**: Kernel logs reporting I/O errors, ATA resets, or medium errors point at failing disks or cables rather than application bugs. SMART attributes and vendor tools add reallocated sector counts for hardware decisions. Treat repeated I/O errors as hardware evidence.

**Rescue access**: Single user and emergency targets start a minimal root shell for repair, while installation media can chroot into the installed system for deeper fixes. Verify the root filesystem state before editing boot configuration from rescue media. Boot rescue media when normal boot cannot start.

## Identify the failed boot and inspect the expected mount

List boots to identify the failed boot index, read its errors, compare filesystem UUIDs with the fstab entries, test corrected mounts with mount -a, and reload systemd definitions.

```bash
journalctl --list-boots --no-pager
sudo journalctl -b -p err --no-pager | tail -n 40
lsblk -f
blkid
sudo findmnt --verify --verbose
sudo systemctl daemon-reload
sudo mount /srv/data
```

journalctl --list-boots gives each boot an index, and reading the current boot at error priority can reveal what caused it to enter emergency mode, which is faster than guessing from the current boot. lsblk -f shows filesystem labels and UUIDs per partition, and blkid confirms the authoritative identifier for the data disk added before the holiday. The correction replaces the wrong entry in fstab with the UUID based line, and findmnt validates the table and a targeted mount tests the entry without mounting all other configured filesystems. daemon-reload refreshes systemd mount unit handling after the file change. If the filesystem itself were damaged, fsck on the unmounted data filesystem from rescue mode would be the next step, never on a mounted root. Hardware errors change the plan: repeated I/O errors warrant storage diagnosis, preservation of recoverable data, and a verified recovery plan. The ticket conclusion then states the stage precisely: firmware and bootloader succeeded, the kernel mounted root, and the boot stopped at local filesystem mount due to the incorrect fstab entry. Exam scenarios reward that localisation, with options that test fstab before reboot, read the previous boot journal, and reserve fsck for offline filesystems.

### Determine whether the shell belongs to the failed boot

Systemd 257 documents that `emergency.target` starts a minimal console and does not pull in other mounts. It does not guarantee the root filesystem is mounted read-only. Rescue mode starts a broader minimal system and pulls in system mounts. If a data mount is what failed, start by inspecting the available state rather than trying to bring up every service immediately.

```console
$ journalctl --list-boots --no-pager
$ findmnt --mountpoint / --output TARGET,SOURCE,FSTYPE,OPTIONS
$ systemctl --failed
```

When the failed start is the current boot, `journalctl -b` is the appropriate current-system view. In a separate rescue boot, select the failed boot by its recorded ID when available. `-b -1` is one offset relative to the journal under inspection and is only correct if that offset identifies the relevant start. If storage failed before persistent log writing, capture the console message and work with the storage owner. A blank persistent journal does not prove that the earlier boot reached a clean shutdown.

When the logs indicate an absent UUID, compare what is actually connected with the volume inventory from the change. A stale UUID in fstab with a healthy replacement device supports a configuration correction. Repeated read errors support a different plan, which can include preserving a copy, examining storage health, arranging replacement and verifying backup. On any suspect filesystem, choose the correct filesystem utility and a documented offline repair procedure after protecting the data.

Only edit the installed root configuration once its identity and edit mode are confirmed. If working from separately booted media, choose the actual root mount rather than the rescue environment's own fstab. Verify the corrected entry on the intended system and test the single data mount before starting the dependent service. In the issue record, separate the initial failed dependency from any storage warning that still needs a follow-up.

## Wrong boot identifiers and indiscriminate repairs

- **Reinstalling after a mount failure.** A bad fstab entry is corrected in emergency mode or rescue media.
- **Running fsck on a mounted filesystem.** Offline checking requires the filesystem to be unmounted.
- **Reading only the current boot journal.** The failed boot is index -1 in journalctl.
- **Treating I/O errors as configuration faults.** Repeated kernel I/O errors point at hardware.
- **Editing fstab and rebooting untested.** mount -a validates the file safely first.

:::exam-lens Distinguish unavailable storage from a bad mount entry
Choose the relevant boot ID and match the observed mount failure to device inventory. Use filesystem repair only with the verified target and documented offline safeguards.
:::

## Prove the failed stage has recovered

- Boot stage localisation: Ask which stage stopped before choosing a tool.
- Failed boot journalctl: Read the failed boot with list-boots and -b.
- fstab failures: Test fstab corrections with mount -a.
- Filesystem checks: Never fsck a mounted root filesystem live.
- Storage errors in logs: Treat repeated I/O errors as hardware evidence.
