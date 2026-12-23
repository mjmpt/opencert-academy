---
id: lfcs-l-017
exam: lfcs
objective_ids:
- lfcs-storage-1
lang: en
title: Build and extend an LVM data volume safely
summary: Trace a disk through PV, VG, and LV layers, then extend a mounted filesystem after confirming capacity
  and device identity.
origin: ai-draft
sources:
- url: https://man7.org/linux/man-pages/man8/pvcreate.8.html
  title: pvcreate(8), Linux manual page
  checked: '2026-12-13'
  expect:
  - initializes a Physical Volume (PV) on a device
  - A PV can be placed on a whole device or partition
- url: https://www.man7.org/linux/man-pages/man8/lvcreate.8.html
  title: lvcreate(8), Linux manual page
  checked: '2026-12-13'
  expect:
  - lvcreate creates a new LV in a VG
  - requires allocating logical extents from the VG's free physical extents
- url: https://man7.org/linux/man-pages/man8/lvs.8.html
  title: "LVM lvs manual"
  checked: '2026-12-23'
  expect:
  - "Use default columns that emphasize segment information"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief Expand the archive volume
A small hosting company receives an alert that `/srv/archive` is 92 percent full. It is an LVM logical volume on a virtual disk, and the storage team has attached a second disk to the VM. The change ticket asks you to add capacity without disturbing the existing filesystem or selecting the wrong disk.
:::

## LVM devices, extents and filesystems

### The LVM layers

LVM places a flexible allocation layer between block devices and filesystems. A physical volume (PV) is a disk or partition initialized for LVM. A volume group (VG) combines one or more PVs into a pool of physical extents. A logical volume (LV) reserves extents from that pool and presents a block device to the operating system. A filesystem is created on the LV, then mounted at a directory. The path from a directory back to hardware therefore crosses several independently inspectable layers.

This separation helps an administrator allocate capacity without requiring each filesystem to occupy one whole disk. It does not make the data automatically redundant. A VG spanning two disks may place extents on either disk; failure of a member can make affected LVs unavailable unless an appropriate resilience design exists. Treat redundancy, backup, and capacity as separate requirements.

The `pvcreate` command writes LVM identifying information and metadata to its target. That operation changes the device. Before using it, establish the exact device by checking stable identifiers, size, mount status, and existing signatures. Never infer that `/dev/sdb` is the new disk simply because it appeared last. Device names can change across boots or attachment events. A production runbook should record a stable path under `/dev/disk/by-id/` when the platform provides one.

### Extents and capacity

LVM allocates storage in physical extents. The VG reports total and free capacity, while each LV reports its allocated size. An LV cannot be extended beyond the free extents available to its VG. Adding a PV to a VG increases the pool, but it does not automatically enlarge any LV or filesystem. These are separate changes and should be checked separately.

An LV can be extended by a specified size or by a percentage of the free space. Explicit sizes are easier to audit in a ticket because the request states a concrete amount. Leaving free extents in the VG can be useful for later growth or snapshots. Allocating all remaining space may satisfy an urgent request while removing that flexibility. Select the amount based on the change record, not on the fact that space is available.

Filesystem growth is distinct from LV growth. Some filesystems can grow while mounted; filesystem-specific tools and constraints apply. Extending the block device alone does not guarantee that the filesystem will use the additional capacity. Identify the filesystem with `findmnt` or `lsblk -f`, consult its tool documentation, and verify both layers after the change. Do not run a filesystem creation command when the goal is expansion. Formatting an existing LV can destroy its contents.

### Inspection before mutation

Use `pvs`, `vgs`, and `lvs` to inspect the LVM layers. Their report formats can be selected to show names, sizes, and free capacity. `lsblk` provides a device tree, while `findmnt` relates a mounted path to its source. Correlate outputs rather than relying on one command. A device may have a filesystem or be in use even when a quick listing looks unfamiliar.

LVM metadata backups are not data backups. Keep the system's normal backup and recovery process for filesystem contents. Before a risky storage change, ensure that the target device, current mount, application ownership, and recovery window are understood. A successful command exit is not proof that the application can use the space or that the right volume was changed.

| Layer | Example inspection | Change that affects it |
|---|---|---|
| Block device | `lsblk`, stable device links | Attach or partition a disk |
| PV | `pvs`, `pvdisplay` | `pvcreate`, `pvresize` |
| VG | `vgs`, `vgdisplay` | `vgcreate`, `vgextend` |
| LV | `lvs`, `lvdisplay` | `lvcreate`, `lvextend` |
| Filesystem and mount | `findmnt`, `df -hT` | Filesystem-specific grow operation |

## Grow the mounted archive in stages

Assume the storage team confirms that `/dev/disk/by-id/virtio-data-02` is a new, empty 80 GiB disk. The current `/srv/archive` filesystem is XFS on `/dev/vg_archive/lv_archive`. The following outline deliberately pauses before each destructive boundary. Commands that initialize or alter a disk require root privileges and must be run only after confirming the device identity.

First inspect device topology, signatures, current mounts, and free VG capacity:

```sh
lsblk -o NAME,SIZE,TYPE,FSTYPE,MOUNTPOINTS,UUID
findmnt --target /srv/archive
pvs -o pv_name,vg_name,pv_size,pv_free
vgs -o vg_name,vg_size,vg_free
lvs -o lv_name,vg_name,lv_size,devices
```

Compare the stable ID, reported size, and absence of an existing filesystem or mount with the approved ticket. If any result differs, stop. Do not force `pvcreate` over an existing label just to make the command continue. Once the device is confirmed empty and approved, initialize it and add it to the intended group:

```sh
pvcreate /dev/disk/by-id/virtio-data-02
vgextend vg_archive /dev/disk/by-id/virtio-data-02
vgs vg_archive
```

The final report should show the additional free capacity. It is not yet part of the archive LV. Suppose the ticket authorizes a 60 GiB increase and intends to keep the remainder available. Extend the LV by that fixed amount, then grow the filesystem using the filesystem's supported online method. For XFS, the grow operation targets the mounted directory:

```sh
lvextend -L +60G /dev/vg_archive/lv_archive
xfs_growfs /srv/archive
```

This example assumes the XFS tools are installed and the mounted filesystem is healthy. It is not a universal filesystem recipe. For another filesystem, use its documented grow procedure and its required target, which may be a device rather than a mount point. Do not copy the XFS command without checking the actual filesystem type.

Verify the end state at both levels:

```sh
lvs -o lv_name,vg_name,lv_size,devices vg_archive
findmnt --target /srv/archive
 df -hT /srv/archive
```

Check that the LV grew by the approved amount, the mount still points to the intended LV, and the filesystem reports the expected usable capacity. The reported filesystem size will be less than the raw disk size because of allocation units and filesystem metadata. Record command output and any warnings in the ticket. Ask the application owner to confirm normal writes and service health.

If the LV extension succeeds but filesystem growth fails, avoid repeating earlier steps blindly. The extra LV capacity remains allocated and can be investigated. Check filesystem type, mount state, tool availability, and kernel messages. If the PV operation fails, inspect the device and LVM reports before trying force options. For a wrong-disk concern, stop all mutations and reconcile stable IDs with the virtualization inventory.

The LVM `lvs` manual documents report fields and the `devices` column. In the simulated inventory, one logical volume spans `/dev/vdb` and `/dev/vdc`. Separate rows for that LV can represent different segments. Request `seg_size` with `--segments` to see the segment sizes. Record the full LV size only once when comparing the block allocation with the mounted filesystem.

```oca-lab
{
  "id": "lfcs-017-archive",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Read the physical mapping of the archive LV",
  "prompt": "Read-only terminal simulation. Parenthesized numbers are physical extent offsets.",
  "promptText": "[learner@archive ~]$",
  "hostTitle": "learner@archive:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation. Parenthesized numbers are physical extent offsets.",
  "tasks": [
    {
      "id": "segments",
      "prompt": "List the segment sizes and devices for vg_archive/lv_archive.",
      "hint": "Use lvs --segments with -o lv_name,seg_size,devices.",
      "accept": [
        "^lvs\\s+\\-\\-segments\\s+\\-o\\s+lv_name,seg_size,devices\\s+vg_archive/lv_archive$"
      ]
    }
  ],
  "commands": {
    "lvs --segments -o lv_name,seg_size,devices vg_archive/lv_archive": "  LV         SSize   Devices\n  lv_archive 100.00g /dev/vdb(0)\n  lv_archive  60.00g /dev/vdc(0)"
  }
}
```

## Incorrect devices and incomplete growth

- **Initializing the first unfamiliar disk.** Correlate stable ID, capacity, signatures, and mounts before `pvcreate`.
- **Assuming the VG grows the LV.** `vgextend` adds pool capacity. `lvextend` allocates it to a logical volume.
- **Assuming the filesystem grows automatically.** Confirm filesystem type and run its supported growth procedure.
- **Consuming every free extent by habit.** Match the authorized increase and preserve headroom when requested.
- **Treating a VG as a redundancy mechanism.** Pooling disks does not by itself protect data from member failure.
- **Using force flags to silence an unexpected warning.** Determine why the device appears initialized or busy before continuing.

:::exam-lens Space at the PV, VG, LV and filesystem layers
- Trace a mounted directory through filesystem, LV, VG, PV, and block device.
- Determine whether capacity is free in the VG or must first be added through another PV.
- Distinguish extending an LV from growing the filesystem on it.
- Inspect the target device before commands that write LVM metadata.
:::

## Verify new capacity and the mount

- PVs supply extents to VGs, and LVs allocate extents for filesystems or other block consumers.
- Adding a PV increases VG capacity but does not expand an existing LV.
- LV growth and filesystem growth are separate operations with filesystem-specific procedures.
- Confirm identity and existing use before initializing any device.
- Verify capacity and mount source after a storage change, then record the result.
