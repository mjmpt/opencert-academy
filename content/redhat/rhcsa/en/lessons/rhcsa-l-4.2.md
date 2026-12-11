---
id: rhcsa-l-4.2
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-4.2]
lang: en
title: "LVM physical volumes, volume groups, and logical volumes"
summary: "Create and remove physical volumes, assign physical volumes to volume groups, and create and delete logical volumes."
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

A database volume needs 50 GB today and the ability to grow without downtime next quarter. The administrator builds the storage stack in layers: prepare a physical volume on a spare disk, pool it into a volume group, carve a logical volume for the database, and later delete an obsolete logical volume so its space returns to the pool. LVM layering is the point: each layer is managed independently and graded independently.

## What you need to know

### Physical volumes label devices for LVM use

pvcreate initializes a disk or partition as an LVM physical volume with a metadata header. pvs lists physical volumes with their volume group, size, and free space. The PV layer abstracts the raw device so the volume group can span disks of any size. Removing a PV with pvremove requires it to be detached from its volume group or the group emptied first. Exam tasks check pvcreate results with pvs output, so verifying the PV appears with correct size precedes pooling. Writing the LVM header to a device with data destroys that data, which is why enumeration discipline from partitioning applies here with equal force.

Confirm the device identity by size before pvcreate. The header write is immediate and final.

### Volume groups pool physical volumes

vgcreate pools one or more physical volumes into a named volume group with a shared extent size, traditionally 4 MiB extents. vgs shows total and free space in extents and gigabytes. Adding media later uses vgextend, which makes growth a pool operation rather than a partition operation. The volume group is the allocation domain: logical volumes draw extents from free pool space regardless of which physical device holds them. Removing a volume group with vgremove requires its logical volumes deleted first. Pool arithmetic, free extents versus total, decides how much new logical volume space can be promised.

Read free space in the pool before promising logical volumes. Extent arithmetic is allocation arithmetic.

### Logical volumes are the usable devices

lvcreate carves a named logical volume from a volume group, sized directly or as a percentage of free space. lvs lists logical volumes with group, attributes, size, and path under /dev/VG/LV plus /dev/mapper aliases. Filesystems are created on logical volumes exactly as on partitions. Deleting with lvremove returns extents to the pool after filesystem teardown. Activation state matters: an inactive logical volume exists but is unavailable until activated. Exam sequences create, format, mount, and verify, so the LVM path must be traced from pool allocation to filesystem appearance without gaps.

Trace LV path from lvs output into mkfs and mount steps. Names must match pool membership.

### Removal order protects the stack

Teardown runs reverse to construction: unmount and remove the filesystem use, delete the logical volume, then optionally remove the volume group, then pvremove the physical volume. Reversing the order with live mounts fails loudly, which is preferable to silent corruption. Removing a physical volume still holding extents is refused until its data migrates or is deleted. These refusals are safety rails, and exam tasks test whether candidates respect the layering rather than forcing removes. The obsolete volume cleanup in the scenario frees pool space precisely because the order was respected.

Teardown in reverse layer order. Refusals are the stack protecting itself, not obstacles to defeat.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the database storage stack build and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Build the database storage stack from a spare disk to a formatted logical volume.

1. Verify the spare disk identity and size with lsblk.
2. Create the physical volume and confirm with pvs.
3. Create the volume group from the PV and confirm free extents with vgs.
4. Create the database logical volume at the requested size and confirm with lvs.
5. Create the filesystem on the LV path and verify with blkid.

```bash
lsblk -o NAME,SIZE,TYPE
pvcreate /dev/sdb1
pvs
vgcreate vgdata /dev/sdb1
vgs
lvcreate -n lvdb -L 50G vgdata
lvs
mkfs.xfs /dev/vgdata/lvdb
blkid /dev/vgdata/lvdb
```

Each layer is verified before the next builds on it: pvs proves the PV, vgs proves pool capacity, lvs proves allocation, and blkid proves the filesystem landed on the logical volume path. The order is the lesson: LVM grading checks every layer state, so skipping verification between layers hides the first failure until the last step.

| Layer | Create command | Verify command |
|---|---|---|
| Physical volume | pvcreate DEVICE | pvs |
| Volume group | vgcreate NAME PV... | vgs |
| Logical volume | lvcreate -n NAME -L SIZE VG | lvs |
| Filesystem | mkfs.xfs LVPATH | blkid LVPATH |

## Common pitfalls

- **Creating PVs on unidentified devices.** Header writes destroy data. Enumerate by size first.
- **Promising LVs beyond free extents.** Pool arithmetic governs allocation. Read vgs free space.
- **Removing layers in the wrong order.** Live mounts and allocated extents refuse, correctly. Teardown reverse.
- **Forgetting activation state.** Inactive LVs exist but are unavailable. Check attributes in lvs.
- **Confusing VG and LV names.** Pools and volumes are different objects. State group, then volume, always.

## Exam focus

- Create and verify physical volumes with pvcreate and pvs.
- Pool physical volumes into volume groups and read free extents.
- Create and delete logical volumes from the pool.
- Verify each LVM layer independently before building upward.

## Summary

- The database storage stack build comes first: read the current state before changing anything.
- **Physical volumes label devices for LVM use**: pvcreate initializes a disk or partition as an LVM physical volume with a metadata header.
- **Volume groups pool physical volumes**: vgcreate pools one or more physical volumes into a named volume group with a shared extent size, traditionally 4 MiB extents.
- **Logical volumes are the usable devices**: lvcreate carves a named logical volume from a volume group, sized directly or as a percentage of free space.
- **Removal order protects the stack**: Teardown runs reverse to construction: unmount and remove the filesystem use, delete the logical volume, then optionally remove the volume group, then pvremove the physical volume.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
