---
id: rhcsa-l-4.4
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-4.4]
lang: en
title: "Creating and mounting VFAT, ext4, and XFS file systems"
summary: "Create, mount, and unmount VFAT, ext4, and XFS file systems with the correct tools for each type."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/mount.8.html
    title: "mount manual page (man7.org)"
    checked: 2026-12-11
    expect: ["mount point", "file system"]
  - url: https://man7.org/linux/man-pages/man8/lsblk.8.html
    title: "lsblk manual page (man7.org)"
    checked: 2026-12-11
    expect: ["list block devices", "tree"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Three volumes arrive together: a FAT32 USB stick for vendor firmware transfer, a new ext4 data partition, and an XFS volume for the application database. Each filesystem type has its own creation tool, feature set, and administrative verbs. Treating them as interchangeable produces unmountable media and filesystems that cannot grow. Type fluency is the lesson.

## What you need to know

### VFAT serves interchange, with sharp edges

VFAT, in its FAT32 form, is the lingua franca for firmware sticks and EFI system partitions. mkfs.vfat creates it, commonly with a volume label and FAT-size selections for large media. VFAT has no Unix ownership, permissions, links, or journaling, so everything looks owned by the mounting user with mask determined options. Filenames historically limited by case handling. Mounting needs explicit type or filesystem detection, and unmounting before removing media protects buffered writes. The firmware stick workflow is build, verify contents, sync, unmount, remove: order matters because VFAT has no journal to replay.

VFAT is for interchange. Never expect Unix semantics from it.

### ext4 brings journaling and shrinkability

mkfs.ext4 creates the ext4 filesystem with journaling, delayed allocation, and extents. tune2fs reads and adjusts parameters such as the volume label and reserved block percentage on mounted or unmounted filesystems. resize2fs grows and, offline, shrinks ext4, the flexibility the LVM lesson exploited. Features such as orphan file protection and metadata checksums distinguish ext4 administration. The data partition in the scenario uses ext4 precisely because later operations need shrink and e2fsck style repair paths. Verification uses blkid for type and UUID plus dumpe2fs for feature inspection when tasks demand it.

Choose ext4 when shrink and classic tooling matter. Verify features with dumpe2fs.

### XFS scales by design and grows only

mkfs.xfs creates XFS filesystems optimised for large files and parallel IO, the default choice for many RHEL data volumes including the database case. xfs_admin reads and sets the label and UUID without reformatting. XFS grows online with xfs_growfs against the mountpoint and cannot shrink, ever. Online repair tooling differs from ext4 conventions. Exam scenarios pair XFS with databases and media workloads where growth-only is acceptable. Knowing the grow-only rule before promising a resize is the difference between a plan and an incident.

XFS grows, never shrinks. Check type before promising capacity operations.

### Mount and unmount discipline completes the type lesson

mount attaches a filesystem at a mountpoint directory, which must exist first. Options such as ro protect media like install images. umount detaches cleanly after open files close, with lsof or fuser identifying blockers when busy errors appear. Lazy unmount detaches the namespace while processes finish, a tool of last resort that confuses later verification. findmnt shows the mounted tree with sources and options, the proof command after every mount operation. Type, tool, mount, verify, unmount: the full cycle per filesystem is what exam tasks sequence.

Prove mounts with findmnt. Busy unmounts name their blockers with lsof.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the three-filesystem provisioning and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Create and mount one filesystem of each type and prove the cycle cleanly.

1. Identify the three target devices and their intended types.
2. Format the USB stick VFAT with a label, the data partition ext4, and the database volume XFS.
3. Create mountpoints and mount each filesystem with findmnt verification.
4. Write test files, sync, and unmount each filesystem in order.
5. Remount by UUID from fstab style references and confirm contents survived.

```bash
mkfs.vfat -n FIRMWARE /dev/sdc1
mkfs.ext4 -L data01 /dev/sdb1
mkfs.xfs -L db01 /dev/vgdata/lvdb
mkdir -p /mnt/firmware /dbdata
mount /dev/sdc1 /mnt/firmware
mount /dev/sdb1 /dbdata
findmnt /dbdata
sync && umount /mnt/firmware /dbdata
```

Each type gets its native creation tool with a label suited to its conventions. Mountpoints are created before mounting, findmnt proves attachment with source and type, and sync before unmount flushes VFAT buffers that no journal protects. Remounting by UUID afterwards proves the persistent reference style from the previous lesson.

| Type | Strength | Limitation to respect |
|---|---|---|
| VFAT (FAT32) | Universal interchange, EFI compatible | No permissions, journal, or links |
| ext4 | Shrinkable, mature tooling | Slower on very large files than XFS |
| XFS | Large file and parallel IO performance | Grow only, never shrink |

## Common pitfalls

- **Expecting Unix permissions on VFAT.** Mask options approximate them. Nothing more exists.
- **Promising XFS shrink.** Physically unsupported. Grow or migrate instead.
- **Unmounting busy filesystems by force.** lsof names blockers. Close or migrate holders first.
- **Removing USB media without unmount.** Buffered VFAT writes vanish. Sync and unmount always.
- **Forgetting mountpoints.** mount needs an existing directory. Create paths before attaching.

## Exam focus

- Create VFAT, ext4, and XFS filesystems with their native tools.
- Mount and unmount each type with verification by findmnt.
- Respect type constraints such as XFS grow-only behaviour.
- Label filesystems for stable references.

## Summary

- The three-filesystem provisioning comes first: read the current state before changing anything.
- **VFAT serves interchange, with sharp edges**: VFAT, in its FAT32 form, is the lingua franca for firmware sticks and EFI system partitions.
- **ext4 brings journaling and shrinkability**: mkfs.
- **XFS scales by design and grows only**: mkfs.
- **Mount and unmount discipline completes the type lesson**: mount attaches a filesystem at a mountpoint directory, which must exist first.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
