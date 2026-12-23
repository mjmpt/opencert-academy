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

:::brief Capacity Change Ticket: Online DB Growth & Offline Archive Shrink
A year after go-live, `/dbdata` (XFS on `/dev/vgdata/lvdb`) has climbed to 92% full while `vgdata` holds unallocated free extents. Meanwhile, an over-provisioned ext4 archive volume (`/dev/vgdata/lvarchive`) must be shrunk to reclaim space, and a decommissioned test volume group `vgtest` needs complete teardown. LVM makes resizing straightforward only if you respect one strict rule: **grow device-first online, shrink filesystem-first offline (and never attempt to shrink XFS)**.
:::

## Comparing safe LVM growth vs reduction order

The animated workflow below puts the two opposite resize sequences side by side so you never reverse the order and corrupt a filesystem:

```oca-walkthrough
{
  "id": "rhcsa-l-4-2b-lvm-resize-flow",
  "mode": "flow",
  "title": "LVM Resize Ordering: Grow Online (Device First) vs Shrink Offline (Filesystem First)",
  "subtitle": "Why growing and shrinking run in strict opposite order on RHEL 10",
  "trademark": "Illustrative Red Hat Enterprise Linux LVM resize workflow. Red Hat and Red Hat Enterprise Linux are proprietary products and trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "nodes": [
    { "id": "check", "label": "1. Check VFree", "sub": "vgs & df -h" },
    { "id": "grow_lv", "label": "Grow LV First", "sub": "lvextend -L +20G (or -r)" },
    { "id": "grow_fs", "label": "Grow FS Online", "sub": "xfs_growfs /dbdata or resize2fs" },
    { "id": "shrink_fs", "label": "Shrink ext4 First", "sub": "umount -> e2fsck -f -> resize2fs" },
    { "id": "shrink_lv", "label": "Reduce LV Second", "sub": "lvreduce -L 10G -> mount" }
  ],
  "edges": [
    { "from": "check", "to": "grow_lv", "label": "Extend path (XFS / ext4)" },
    { "from": "grow_lv", "to": "grow_fs", "label": "Device larger" },
    { "from": "check", "to": "shrink_fs", "label": "Shrink path (ext4 ONLY)" },
    { "from": "shrink_fs", "to": "shrink_lv", "label": "FS safely smaller" }
  ],
  "steps": [
    {
      "label": "1. Verify free pool extents and filesystem type first",
      "note": "Run vgs, lvs, and df -Th. Confirm free VG space for growth, or confirm the target is ext4 (XFS cannot shrink at all).",
      "activeNodes": ["check"],
      "activeEdges": []
    },
    {
      "label": "2. Extending: grow the logical volume first",
      "note": "Run lvextend -L +20G /dev/vgdata/lvdb (or -l +100%FREE). Adding -r automates the filesystem resize step safely for both XFS and ext4.",
      "activeNodes": ["check", "grow_lv"],
      "activeEdges": [0]
    },
    {
      "label": "3. Extending: grow the mounted filesystem online",
      "note": "If -r was not passed, run xfs_growfs /dbdata (takes the mountpoint) or resize2fs /dev/vgdata/lvdb (takes the device), then prove the larger size with df -h.",
      "activeNodes": ["grow_lv", "grow_fs"],
      "activeEdges": [1]
    },
    {
      "label": "4. Reducing (ext4 only): unmount, fsck, and shrink filesystem FIRST",
      "note": "Shrinking requires unmounting /archive, running e2fsck -f, and shrinking the ext4 filesystem with resize2fs BEFORE reducing the LV (or run lvreduce -r).",
      "activeNodes": ["check", "shrink_fs"],
      "activeEdges": [2]
    },
    {
      "label": "5. Reducing: shrink LV to match and remount",
      "note": "Run lvreduce -L 10G /dev/vgdata/lvarchive only after the filesystem fits inside 10G, then remount and confirm with df -h and lvs.",
      "activeNodes": ["shrink_fs", "shrink_lv"],
      "activeEdges": [3]
    }
  ]
}
```

## Extending logical volumes online without downtime

Check free extents in `vgdata` first. If `VFree` is smaller than requested, attach a new disk (`pvcreate /dev/sdc1 && vgextend vgdata /dev/sdc1`) before extending the LV.

```bash
# Inspect current VG free space, LV size, and mounted filesystem usage
sudo vgs vgdata
sudo lvs /dev/vgdata/lvdb
df -Th /dbdata

# Option A: single-command resize (lvextend -r invokes xfs_growfs or resize2fs automatically)
sudo lvextend -r -L +20G /dev/vgdata/lvdb

# Option B: explicit two-step XFS growth (note xfs_growfs takes the MOUNTPOINT)
sudo lvextend -L +20G /dev/vgdata/lvdb
sudo xfs_growfs /dbdata

# Prove both device layer and filesystem layer grew
sudo lvs /dev/vgdata/lvdb && df -h /dbdata
```

Pay close attention to the `+` sign on `-L`: `-L +20G` **adds** 20 GiB to the current size, whereas `-L 20G` sets the **final total size** to 20 GiB.

## Reducing ext4 logical volumes offline (and handling XFS)

**XFS cannot be shrunk.** To reclaim space from an oversized XFS volume, back up the files, unmount and recreate a smaller LV + `mkfs.xfs`, and restore the data.

For **ext4**, follow the exact offline sequence (always back up critical data first):

```bash
sudo umount /archive
sudo e2fsck -f /dev/vgdata/lvarchive
sudo resize2fs /dev/vgdata/lvarchive 10G
sudo lvreduce -L 10G /dev/vgdata/lvarchive
sudo mount /archive
df -h /archive && sudo lvs /dev/vgdata/lvarchive
```

Alternatively, `sudo lvreduce -r -L 10G /dev/vgdata/lvarchive` (after unmounting) coordinates `fsck`, `resize2fs`, and `lvreduce` automatically, dramatically reducing human calculation error.

## Renaming volumes and retiring obsolete volume groups

- **Renaming (`lvrename` / `vgrename`)**: `sudo lvrename vgdata lvarchive lvold` or `sudo vgrename vgdata vgprod` updates LVM metadata cleanly without touching data. If `/etc/fstab` mounts by **`UUID=`**, renames survive reboots automatically; if `/etc/fstab` references `/dev/mapper/vgdata-lvarchive`, update `/etc/fstab` in the same change and test with `findmnt --verify`.
- **Full volume group retirement (`vgtest`)**: tear down strictly bottom-up after removing any `/etc/fstab` entries:

```bash
sudo umount /mnt/testvol
sudo lvremove -y /dev/vgtest/lvtest
sudo vgremove vgtest
sudo pvremove /dev/sdd1
sudo pvs && sudo vgs && sudo lvs
```

| LVM maintenance task | Safe command pattern | Critical constraint |
|---|---|---|
| Add 20 GiB online (XFS/ext4) | `lvextend -r -L +20G /dev/vg/lv` | Needs >= 20 GiB `VFree` in VG |
| Consume all remaining free space | `lvextend -r -l +100%FREE /dev/vg/lv` | Verify with `df -h` afterward |
| Shrink ext4 to 10 GiB offline | `umount` -> `e2fsck -f` -> `resize2fs 10G` -> `lvreduce -L 10G` | **Never** supported on XFS |
| Rename LV / VG | `lvrename vg old new` / `vgrename old new` | Update path-based `/etc/fstab` references |
| Retire VG completely | `umount` -> `lvremove` -> `vgremove` -> `pvremove` | Respect layer refusals |

:::predict Predict before checking: you run `sudo lvextend -L +10G /dev/vgdata/lvdb` (without `-r`) on a mounted XFS volume `/dbdata`, confirm `lvs` shows 60 GiB, and run `df -h /dbdata`. Why does `df -h` still show 50 GiB?
`lvextend` without `-r` enlarged only the underlying LVM block device. Until you grow the XFS filesystem (`sudo xfs_growfs /dbdata`), the mounted filesystem does not claim the new 10 GiB of extents.
:::

:::warning Common LVM resize and teardown mistakes
- **Running `lvreduce` before `resize2fs`**: truncates live ext4 metadata blocks and destroys the filesystem; always shrink the filesystem first or use `lvreduce -r`.
- **Passing a device path to `xfs_growfs` instead of the mountpoint**: on RHEL, `xfs_growfs` expects the mounted directory (`/dbdata`), not `/dev/vgdata/lvdb`.
- **Omitting `+` in `lvextend -L +20G`**: `lvextend -L 20G` on a 50 GiB volume refuses (or shrinks if using `lvresize`), rather than adding 20 GiB.
- **Renaming a VG/LV while `/etc/fstab` uses `/dev/mapper/...` paths**: breaks the next boot unless `/etc/fstab` uses `UUID=` or is updated immediately.
:::

:::exam-lens EX200 objective rhc-4.2 LVM operations checklist
- Extend LVs and filesystems online (`lvextend -r -L +size` / `-l +100%FREE`, `xfs_growfs <mount>`, `resize2fs <dev>`) and verify both `lvs` and `df -h`.
- Reduce ext4 LVs offline in exact safe order (`umount`, `e2fsck -f`, `resize2fs`, `lvreduce`, or `lvreduce -r`) and remember XFS cannot shrink.
- Rename volumes (`lvrename`, `vgrename`) and retire groups cleanly (`umount`, `lvremove`, `vgremove`, `pvremove`).
:::
