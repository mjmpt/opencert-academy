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
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/configuring_and_managing_logical_volumes/basic-logical-volume-management
    title: "RHEL 10 logical volume growth and maintenance"
    checked: 2026-12-23
    expect:
      - "lvextend"
  - url: https://man7.org/linux/man-pages/man8/resize2fs.8.html
    title: "e2fsprogs filesystem growth and shrink tooling"
    checked: 2026-12-23
    expect:
      - "resize2fs"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Capacity Change Ticket: Online DB Growth & Offline Archive Shrink
A year after go-live, `/dbdata` (XFS on `/dev/vgdata/lvdb`) has climbed to 92% full while `vgdata` holds unallocated free extents. Meanwhile, an over-provisioned ext4 archive volume (`/dev/vgdata/lvarchive`) must be shrunk to reclaim space, and a decommissioned test volume group `vgtest` needs complete teardown. LVM makes resizing straightforward only if you respect one strict rule: **grow device-first online, shrink filesystem-first offline (and never attempt to shrink XFS)**.
:::

## Verify every layer during online XFS growth

For the online capacity change, record the starting VG space, grow the LV, extend the mounted XFS filesystem and then verify the application's view of the same volume. The separate offline ext4 reduction procedure follows after the growth example.

```oca-walkthrough
{
  "id": "rhcsa-l-4-2b-lvm-resize-flow",
  "mode": "flow",
  "title": "Grow the mounted XFS database volume",
  "subtitle": "Identify the volume, extend each layer and validate the result",
  "trademark": "Illustrative Red Hat Enterprise Linux LVM resize workflow. Red Hat and Red Hat Enterprise Linux are proprietary products and trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "nodes": [
    { "id": "check", "label": "Verify source and capacity", "sub": "vgs, lvs and findmnt" },
    { "id": "grow_lv", "label": "Extend the logical volume", "sub": "lvextend -L +20G /dev/vgdata/lvdb" },
    { "id": "grow_fs", "label": "Grow the mounted XFS filesystem", "sub": "xfs_growfs /dbdata" },
    { "id": "shrink_fs", "label": "Verify both sizes", "sub": "lvs and df -Th /dbdata" },
    { "id": "shrink_lv", "label": "Verify application access", "sub": "Run the approved application health check" }
  ],
  "edges": [
    { "from": "check", "to": "grow_lv", "label": "Capacity and device confirmed" },
    { "from": "grow_lv", "to": "grow_fs", "label": "Logical volume is larger" },
    { "from": "grow_fs", "to": "shrink_fs", "label": "Filesystem growth completed" },
    { "from": "shrink_fs", "to": "shrink_lv", "label": "Mounted capacity confirmed" }
  ],
  "steps": [
    {
      "label": "Verify free extents and the mounted XFS source",
      "note": "Run vgs vgdata, lvs /dev/vgdata/lvdb and findmnt --mountpoint /dbdata. Record the free extents, LV size and current mount source.",
      "activeNodes": ["check"]
    },
    {
      "label": "Extend the logical volume",
      "note": "Allocate the approved 20 GiB with lvextend. In this explicit two-command workflow, the filesystem still reports its original size.",
      "activeNodes": ["check", "grow_lv"],
      "activeEdge": "check->grow_lv"
    },
    {
      "label": "Grow the mounted XFS filesystem",
      "note": "Run xfs_growfs /dbdata. The mount point identifies the filesystem to grow into the newly available logical volume space.",
      "activeNodes": ["grow_lv", "grow_fs"],
      "activeEdge": "grow_lv->grow_fs"
    },
    {
      "label": "Verify logical volume and filesystem sizes",
      "note": "Compare lvs and df -Th /dbdata to the baseline. Verify the mount source if the filesystem reports the earlier capacity.",
      "activeNodes": ["grow_fs", "shrink_fs"],
      "activeEdge": "grow_fs->shrink_fs"
    },
    {
      "label": "Verify application access",
      "note": "Run the approved application health check and preserve its result alongside the new mounted capacity.",
      "activeNodes": ["shrink_fs", "shrink_lv"],
      "activeEdge": "shrink_fs->shrink_lv"
    }
  ]
}
```

## Extending a supported filesystem while mounted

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
sudo lvremove /dev/vgtest/lvtest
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

## Check the filesystem separately after a combined operation

Red Hat's RHEL 10 LVM guide includes `lvextend --resizefs` for extending a logical volume and its filesystem. This sequence is appropriate only where the filesystem and mount state support the operation. Choose either the combined operation or the explicit two-command alternative in the example. Running both alternatives would extend the LV twice. Before the operation, record the available VG extents and the mounted filesystem's source and type.

```console
$ sudo lvs -o lv_name,lv_size,devices /dev/vgdata/lvdb
$ findmnt --mountpoint /dbdata --output TARGET,SOURCE,FSTYPE
$ df -hT /dbdata
```

If the LV grows but `df` still reports the old filesystem size, first check whether the filesystem step failed or whether the measured path is on a different mount. Another `lvextend` is not a valid general retry. Check the existing LV and review the filesystem tool's error before asking it to grow the mounted filesystem. Record the exact result for both layers. An XFS grow workflow expects the mounted filesystem argument, while ext4 resize normally expects the corresponding block device. The device and mountpoint are not interchangeable paths.

Shrink operations need a different order and an approved backup. XFS cannot be shrunk in the supported workflow, so use a separately prepared smaller filesystem, copy data with ownership and security attributes as required, then verify the restored data and application before switching mounts. For an ext4 shrink, first demonstrate that the filesystem can fit within the requested target. Do not treat free space in `df` as proof that all filesystem structures can be reduced to the desired size. Compare the documented filesystem size with the rounded extent size that LVM will allocate. The planned logical volume must still contain the reduced filesystem fully.

Volume renaming changes device paths that include the LV name. A mount keyed to an unchanged filesystem UUID can be unaffected, while service configuration referring directly to an old mapper pathname may fail at startup. Inspect the persistent references and update the change record before restarting. Avoid removing a VG simply because one LV was retired. Check every remaining object and caller first, and verify the current mount table separately from static configuration. For the archive service, keep both the original and new paths visible until a tested recovery path and new disk identity are documented.

A backup is especially important when the report offered as proof is merely a size. Size verification shows capacity, not data integrity. Include an authorized application read and write test, confirm that required permissions and labels survived, and record a representative data check before reclaiming storage used for rollback.

When extending a volume in an outage, also record the growth request as an increment or an absolute target. A leading plus in the command adds capacity, while an absolute size describes the intended final volume. Use `lvs` to confirm which interpretation your change used. A retry should consult the observed size before assuming the extension still needs to run.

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
