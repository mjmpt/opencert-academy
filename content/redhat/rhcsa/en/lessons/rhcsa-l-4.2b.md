---
id: rhcsa-l-4.2b
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-4.2]
lang: en
title: "LVM operations: resizing, renaming, and removing volumes"
summary: "Operate logical volumes day to day: extend and reduce allocations, rename volumes, and remove volumes and groups cleanly."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/lvm.8.html
    title: "lvm manual page (man7.org)"
    checked: 2026-12-11
    expect: ["logical volume", "volume group"]
  - url: https://man7.org/linux/man-pages/man8/pvcreate.8.html
    title: "pvcreate manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Physical Volume name", "Initialize physical volume(s) for use by LVM"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

After a year, the database logical volume fills at 92 percent while its volume group holds free extents from a retired application volume. The administrator must grow the database volume online, shrink an over-provisioned archive volume, and retire a test volume group entirely. LVM resizing is where layering pays off, provided filesystem resize order is respected: filesystems grow and shrink by different rules, and reversing them corrupts.

## What you need to know

### Extending an LV grows the device first

lvextend adds extents to a logical volume from free pool space, shown by vgs before the operation. The filesystem then grows to fill the larger device: resize2fs for ext filesystems as a separate step, xfs_growfs needing a mountpoint for XFS. Order is fixed: enlarge the logical volume, then grow the filesystem online where supported. Satisfying the request in reverse order fails because the filesystem cannot exceed its device. Percentage-based extension with -l +100%FREE consumes remaining pool extents deliberately, a common exam phrasing. Verification reads lvs size and df capacity on the mount together.

Device first, filesystem second. df proving new capacity is the completion evidence.

### Reducing demands filesystem shrink first

Shrinking reverses the safety order: unmount or check the filesystem, shrink the filesystem to the target size, then reduce the logical volume. XFS volumes cannot shrink at all, which forces migration planning instead. Freeing extents from a logical volume holding data loses that data, so backups precede reductions. Exam tasks respect these constraints, asking for ext filesystem reductions with offline handling. The archive volume reduction follows the unmount, fsck, resize, lvreduce sequence, verifying with df and lvs after remount.

Shrink the filesystem before the device. XFS refusal is physics, not a setting to override.

### Renaming keeps pool membership intact

lvrename changes a logical volume name within its volume group, and vgrename moves a whole group. Path-based references such as fstab device paths break after renames, which is why UUID based mounts are the professional standard developed in later lessons. Renaming during maintenance windows with mounts updated together avoids boot surprises. The old path may persist as a symlink briefly, but graded state checks the new canonical path under /dev/VG and /dev/mapper. Rename operations are cheap and safe when references are updated in the same change.

Rename plus reference updates belong in one change. Orphaned paths fail at next mount.

### Retiring groups removes layers in order

Full retirement unmounts and deletes logical volumes, removes the volume group, then removes physical volume labels for reuse or disposal. vgremove refuses while logical volumes remain, enforcing the order. Physical volumes returned to non-LVM use need pvremove to clear headers before repartiotioning. The retired test group cleanup frees pool devices for the next project build. Exam teardown tasks grade each layer's absence, so partial teardown scores partial credit at best. Order is the entire skill.

Retire bottom-up in reverse. Each refusal teaches the layer that still holds state.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the database growth and test group retirement and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Grow the database volume online and retire a test volume group.

1. Confirm pool free extents and current LV and filesystem sizes.
2. Extend the database logical volume into free space.
3. Grow the mounted filesystem to fill the device and verify df capacity.
4. Shrink the archive volume offline in safe order and verify after remount.
5. Unmount test volumes, delete them, remove the group, and pvremove its devices.

```bash
vgs vgdata
lvs /dev/vgdata/lvdb
df -h /dbdata
lvextend -L +20G /dev/vgdata/lvdb
xfs_growfs /dbdata
df -h /dbdata
umount /archive
e2fsck -f /dev/vgdata/lvarchive
resize2fs /dev/vgdata/lvarchive 10G
lvreduce -L 10G /dev/vgdata/lvarchive
```

Extension enlarges the device then grows the mounted XFS filesystem, with df proving capacity at both ends. Reduction follows the safe offline order for ext4: unmount, check, shrink filesystem, then reduce the device. The contrasting sequences are the lesson: grow device-first online, shrink filesystem-first offline.

| Operation | Order | Filesystem rule |
|---|---|---|
| Extend LV | lvextend then growfs or resize2fs | XFS grows mounted only |
| Reduce LV | unmount, shrink fs, lvreduce | XFS cannot shrink |
| Rename LV | lvrename plus reference updates | UUID mounts survive renames |
| Retire VG | lvremove, vgremove, pvremove | Refusals enforce order |

## Common pitfalls

- **Growing the filesystem before the device.** The device caps the filesystem. Enlarge LV first.
- **Shrinking XFS.** Unsupported outright. Plan migration instead of commands.
- **Reducing without backup.** Freed extents are lost data. Backups precede reductions.
- **Renaming without reference updates.** Path based mounts break. Update fstab in the same change.
- **Forcing group removal.** vgremove refusals name remaining LVs. Delete in order.

## Exam focus

- Extend logical volumes and grow filesystems in the correct order.
- Reduce ext filesystems and volumes offline in the safe sequence.
- Rename volumes with reference updates in one change.
- Retire volume groups layer by layer with refusals respected.

## Summary

- The database growth and test group retirement comes first: read the current state before changing anything.
- **Extending an LV grows the device first**: lvextend adds extents to a logical volume from free pool space, shown by vgs before the operation.
- **Reducing demands filesystem shrink first**: Shrinking reverses the safety order: unmount or check the filesystem, shrink the filesystem to the target size, then reduce the logical volume.
- **Renaming keeps pool membership intact**: lvrename changes a logical volume name within its volume group, and vgrename moves a whole group.
- **Retiring groups removes layers in order**: Full retirement unmounts and deletes logical volumes, removes the volume group, then removes physical volume labels for reuse or disposal.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
