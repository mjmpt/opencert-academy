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
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/configuring_and_managing_logical_volumes/basic-logical-volume-management
    title: "RHEL 10 basic logical volume management"
    checked: 2026-12-23
    expect:
      - "lvs"
  - url: https://man7.org/linux/man-pages/man8/lvs.8.html
    title: "LVM report field and segment reference"
    checked: 2026-12-23
    expect:
      - "Logical Volume name"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Storage Build Ticket: Layered LVM Stack for Database Growth
A PostgreSQL database needs a 50 GiB volume today and clean online expansion next quarter without migrating data across raw partitions. You must build the full **Logical Volume Manager (LVM)** stack on RHEL 10: initialize `/dev/sdb1` as a physical volume, pool it into volume group `vgdata` with the requested physical extent size, carve logical volume `lvdb`, format it with XFS, and verify each layer independently.
:::

## Understanding the three LVM storage layers

LVM decouples logical filesystems from fixed disk partition boundaries by stacking three manageable layers:

| LVM layer | Build command | Inspect commands | Teardown command |
|---|---|---|---|
| **1. Physical Volume (PV)** | `pvcreate /dev/sdb1` | `pvs`, `pvdisplay` | `pvremove /dev/sdb1` |
| **2. Volume Group (VG)** | `vgcreate [-s 16M] vgdata /dev/sdb1` | `vgs`, `vgdisplay` | `vgremove vgdata` |
| **3. Logical Volume (LV)** | `lvcreate -n lvdb -L 50G vgdata` | `lvs`, `lvdisplay` | `lvremove /dev/vgdata/lvdb` |

### Key extent arithmetic and path rules

- **Physical Extents (PE)**: every VG divides its storage into fixed chunks (default **4 MiB**; EX200 frequently specifies a custom extent size such as `vgcreate -s 16M vgdata /dev/sdb1`, which can only be chosen easily at `vgcreate` time).
- **Sizing with `-L` vs `-l`**:
  - `-L 50G` allocates by capacity (rounded up to whole extents).
  - `-l 100` allocates an exact count of **100 extents** (for example `100 x 16 MiB = 1600 MiB`).
  - `-l 100%FREE` consumes every remaining free extent in the VG.
- **Canonical LV device paths**: LVM exposes every active LV via both `/dev/<vg>/<lv>` (e.g., `/dev/vgdata/lvdb`) and `/dev/mapper/<vg>-<lv>` (`/dev/mapper/vgdata-lvdb`). Both are symlinks to the same `/dev/dm-*` device-mapper node.
- **Pool expansion**: add a second disk later with `pvcreate /dev/sdc1 && vgextend vgdata /dev/sdc1`.

## Hands-on RHEL 10 SSH lab: build an LVM stack end to end

Initialize the PV, create `vgdata`, carve `lvdb`, and format it with XFS directly at the RHEL 10 console below:

```oca-lab
{
  "id": "rhcsa-l-4-2-lvm-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Build LVM PV, VG, and LV Layers",
  "prompt": "Build the LVM stack on /dev/sdb1 -> vgdata -> lvdb (50G) at the prompt (try 'lsblk' first to inspect attached disks).",
  "trademark": "Simulated Red Hat Enterprise Linux terminal. Red Hat and Red Hat Enterprise Linux are trademarks of Red Hat, Inc. OpenCert Academy is independent.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 simulation",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "welcome": "RHEL 10 simulation. Build the LVM stack on /dev/sdb1 -> vgdata -> lvdb (50G) at the prompt (try 'lsblk' first to inspect attached disks).",
  "files": {
    "/etc/lvm/lvm.conf": "# RHEL 10 default LVM configuration\n"
  },
  "commands": {
    "lsblk": "NAME          MAJ:MIN RM  SIZE RO TYPE MOUNTPOINTS\nsda             8:0    0   40G  0 disk\n|-sda1          8:1    0    1G  0 part /boot\n`-sda2          8:2    0   39G  0 part\n  `-rhel-root 253:0    0   39G  0 lvm  /\nsdb             8:16   0  100G  0 disk\n`-sdb1          8:17   0  100G  0 part",
    "pvcreate": "  Physical volume \"/dev/sdb1\" successfully created.",
    "pvs": "  PV         VG     Fmt  Attr PSize    PFree\n  /dev/sdb1  vgdata lvm2 a--  <100.00g <50.00g",
    "vgcreate": "  Volume group \"vgdata\" successfully created",
    "vgs": "  VG     #PV #LV #SN Attr   VSize    VFree\n  vgdata   1   1   0 wz--n- <100.00g <50.00g",
    "lvcreate": "  Logical volume \"lvdb\" created.",
    "lvs": "  LV   VG     Attr       LSize  Pool Origin\n  lvdb vgdata -wi-a----- 50.00g",
    "mkfs.xfs": "meta-data=/dev/vgdata/lvdb isize=512 agcount=4, agsize=3276800 blks\ndata     =                 bsize=4096 blocks=13107200, imaxpct=25",
    "blkid": "/dev/mapper/vgdata-lvdb: UUID=\"7c41f908-8c2e-4f10-91a3-2041f87a9012\" BLOCK_SIZE=\"512\" TYPE=\"xfs\"",
    "pvcreate /dev/sdb1": "  Physical volume \"/dev/sdb1\" successfully created.",
    "vgcreate vgdata /dev/sdb1": "  Volume group \"vgdata\" successfully created",
    "vgcreate -s 4M vgdata /dev/sdb1": "  Volume group \"vgdata\" successfully created",
    "vgcreate -s 4m vgdata /dev/sdb1": "  Volume group \"vgdata\" successfully created",
    "lvcreate -n lvdb -L 50G vgdata": "  Logical volume \"lvdb\" created.",
    "lvcreate -L 50G -n lvdb vgdata": "  Logical volume \"lvdb\" created.",
    "lvcreate -L 50g -n lvdb vgdata": "  Logical volume \"lvdb\" created.",
    "lvcreate -n lvdb -L 50g vgdata": "  Logical volume \"lvdb\" created.",
    "sudo lsblk": "NAME          MAJ:MIN RM  SIZE RO TYPE MOUNTPOINTS\nsda             8:0    0   40G  0 disk\n|-sda1          8:1    0    1G  0 part /boot\n`-sda2          8:2    0   39G  0 part\n  `-rhel-root 253:0    0   39G  0 lvm  /\nsdb             8:16   0  100G  0 disk\n`-sdb1          8:17   0  100G  0 part",
    "sudo pvcreate": "  Physical volume \"/dev/sdb1\" successfully created.",
    "sudo pvs": "  PV         VG     Fmt  Attr PSize    PFree\n  /dev/sdb1  vgdata lvm2 a--  <100.00g <50.00g",
    "sudo vgcreate": "  Volume group \"vgdata\" successfully created",
    "sudo vgs": "  VG     #PV #LV #SN Attr   VSize    VFree\n  vgdata   1   1   0 wz--n- <100.00g <50.00g",
    "sudo lvcreate": "  Logical volume \"lvdb\" created.",
    "sudo lvs": "  LV   VG     Attr       LSize  Pool Origin\n  lvdb vgdata -wi-a----- 50.00g",
    "sudo mkfs.xfs": "meta-data=/dev/vgdata/lvdb isize=512 agcount=4, agsize=3276800 blks\ndata     =                 bsize=4096 blocks=13107200, imaxpct=25",
    "sudo blkid": "/dev/mapper/vgdata-lvdb: UUID=\"7c41f908-8c2e-4f10-91a3-2041f87a9012\" BLOCK_SIZE=\"512\" TYPE=\"xfs\"",
    "sudo pvcreate /dev/sdb1": "  Physical volume \"/dev/sdb1\" successfully created.",
    "sudo vgcreate vgdata /dev/sdb1": "  Volume group \"vgdata\" successfully created",
    "sudo vgcreate -s 4M vgdata /dev/sdb1": "  Volume group \"vgdata\" successfully created",
    "sudo vgcreate -s 4m vgdata /dev/sdb1": "  Volume group \"vgdata\" successfully created",
    "sudo lvcreate -n lvdb -L 50G vgdata": "  Logical volume \"lvdb\" created.",
    "sudo lvcreate -L 50G -n lvdb vgdata": "  Logical volume \"lvdb\" created.",
    "sudo lvcreate -L 50g -n lvdb vgdata": "  Logical volume \"lvdb\" created.",
    "sudo lvcreate -n lvdb -L 50g vgdata": "  Logical volume \"lvdb\" created."
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Initialize /dev/sdb1 as an LVM physical volume.",
      "hint": "Try: sudo pvcreate /dev/sdb1",
      "accept": [
        "^(?:sudo\\s+)?pvcreate\\s+/dev/sdb1$"
      ],
      "success": "Initialized /dev/sdb1 with LVM physical volume metadata.",
      "diagnostics": [
        {
          "match": "pvcreate\\s+/dev/sda",
          "why": "Careful: /dev/sda holds the RHEL OS root filesystem. Target the spare partition /dev/sdb1."
        }
      ]
    },
    {
      "id": "t2",
      "prompt": "Create volume group vgdata containing /dev/sdb1.",
      "hint": "Try: sudo vgcreate vgdata /dev/sdb1",
      "accept": [
        "^(?:sudo\\s+)?vgcreate\\s+vgdata\\s+/dev/sdb1$",
        "^(?:sudo\\s+)?vgcreate\\s+\\-s\\s+4M\\s+vgdata\\s+/dev/sdb1$",
        "^(?:sudo\\s+)?vgcreate\\s+\\-s\\s+4m\\s+vgdata\\s+/dev/sdb1$"
      ],
      "success": "Created volume group vgdata backed by /dev/sdb1.",
      "diagnostics": [
        {
          "match": "vgcreate\\s+/dev/sdb1\\s+vgdata",
          "why": "Argument order is: vgcreate <vg_name> <pv_device> (vgcreate vgdata /dev/sdb1)."
        }
      ]
    },
    {
      "id": "t3",
      "prompt": "Create a 50G logical volume named lvdb inside vgdata.",
      "hint": "Try: sudo lvcreate -n lvdb -L 50G vgdata",
      "accept": [
        "^(?:sudo\\s+)?lvcreate\\s+\\-n\\s+lvdb\\s+\\-L\\s+50G\\s+vgdata$",
        "^(?:sudo\\s+)?lvcreate\\s+\\-L\\s+50G\\s+\\-n\\s+lvdb\\s+vgdata$",
        "^(?:sudo\\s+)?lvcreate\\s+\\-L\\s+50g\\s+\\-n\\s+lvdb\\s+vgdata$",
        "^(?:sudo\\s+)?lvcreate\\s+\\-n\\s+lvdb\\s+\\-L\\s+50g\\s+vgdata$"
      ],
      "success": "Allocated 50 GiB logical volume /dev/vgdata/lvdb ready for mkfs.xfs.",
      "diagnostics": [
        {
          "match": "lvcreate\\s+.*-l\\s+50[gG]",
          "why": "Lowercase -l counts physical extents (or percentages like 100%FREE). Use uppercase -L 50G for GiB sizes."
        }
      ]
    }
  ]
}
```

## Verifying every layer and tearing down in reverse order

Always prove each LVM layer independently before moving on:

```bash
sudo pvs && sudo vgs && sudo lvs
sudo mkfs.xfs /dev/vgdata/lvdb
sudo blkid /dev/vgdata/lvdb
```

When retiring an obsolete logical volume or decommissioning a volume group, always tear down **strictly in reverse order** (`umount` -> `lvremove` -> `vgremove` -> `pvremove`), updating `/etc/fstab` before unmounting:

```bash
# Safe retirement sequence (remove matching /etc/fstab line first)
sudo umount /dbdata
sudo lvremove /dev/vgdata/lvdb
sudo vgremove vgdata
sudo pvremove /dev/sdb1
```

If you need to remove one physical volume from a multi-PV volume group without deleting LVs, first relocate its allocated extents to other PVs in the group with `pvmove /dev/sdb1`, then detach it cleanly with `vgreduce vgdata /dev/sdb1` and `pvremove /dev/sdb1`.

## Record how the logical volume maps to physical storage

The Red Hat Enterprise Linux 10 LVM guide distinguishes physical volume creation, volume group allocation and logical volume creation. The terminal exercise uses a disposable data layout, with `/dev/sdb1` added to a new volume group called `vgdata`. In a real system, verify whether the partition is already a physical volume, filesystem or other consumer before running `pvcreate`. A disk visible in a device inventory is not proof it is available for reuse. Check the inventory, active mounts and dependency map. Use the complete device identity from the approved change, because an enumerated path can change after another disk is attached.

```console
$ sudo pvs -o pv_name,pv_size,pv_free,vg_name
$ sudo vgs -o vg_name,vg_size,vg_free
$ sudo lvs -o lv_name,vg_name,lv_size,devices vgdata
```

The first query provides the physical extent source, the second checks capacity at the pool level, and the third records the resulting virtual device allocation. A volume group can contain more than one device, so the last report can reveal that a logical volume depends on a device you had planned to retire. This is a separate concern from seeing the expected path in `/dev/vgdata`. Document each layer independently, including whether the application should mount on startup and which filesystem UUID belongs in the persistence configuration.

Use the size selected by the ticket rather than allocating all the group's free extents by default. Space held back can be useful for other application volumes, later growth or a safe migration. Thick and thin allocations have different capacity constraints. The volume in this exercise is a normal linear LV, so the example does not validate over-provisioned thin pool capacity. If a real inventory indicates a thin pool, check both data and metadata space before promising room for future writes.

The lifecycle also includes taking storage out of service. Before retirement, stop application writes and confirm the volume is unmounted and no longer configured as swap or referenced by fstab, service units or backup jobs. Verify the backup from a separate location. Start deleting only once the intended LV is identified and the change is explicitly approved. To remove an individual physical volume from a group with other live allocations, evacuate assigned extents to approved remaining devices and verify the empty result before reducing the group. The sequence for removing an entire empty lab volume group is simpler because it has no other consumers. Check the three inventory commands again afterward to confirm removal of only the intended objects.

One useful check, before creating the first filesystem, is to compare the requested mount name with the LV device described in the ticket. A device path can exist even before formatting, so a successful LVM creation command does not mean data storage is ready. Test the final mount with a representative permission check and verify that the application's path resolves to the new filesystem.

:::predict Predict before checking: an EX200 prompt asks you to create a volume group `vg_app` with a **16 MiB** physical extent size and a logical volume `lv_app` containing **50 extents**. Which exact `vgcreate` and `lvcreate` flags satisfy both requirements?
Run `vgcreate -s 16M vg_app /dev/sdb1` (`-s` sets the physical extent size to 16 MiB) followed by `lvcreate -n lv_app -l 50 vg_app` (lowercase `-l` specifies an exact count of 50 extents, giving 800 MiB). Verify `PE Size` and `Current LE` via `vgdisplay vg_app` and `lvdisplay /dev/vg_app/lv_app`.
:::

:::warning Common LVM build and teardown pitfalls
- **Confusing `-L` (size in M/G) with `-l` (extent count or percentage)**: passing `-l 50` creates 50 extents (200 MiB at default 4 MiB PE), not 50 GiB.
- **Forgetting `-s` on `vgcreate` when an extent size is requested**: confirm `PE Size` with `vgdisplay` immediately after creating the VG.
- **Running `pvremove` or `vgremove` while LVs are still mounted or allocated**: LVM blocks unsafe teardown; unmount filesystems and delete LVs in reverse layer order first.
- **Writing `/dev/sdb1` directly over the OS disk**: verify target partitions with `lsblk` before `pvcreate` wipes signatures.
:::

:::exam-lens EX200 objective rhc-4.2 LVM construction checklist
- Initialize, inspect, and remove PVs (`pvcreate`, `pvs`, `pvdisplay`, `pvremove`), VGs (`vgcreate -s`, `vgextend`, `vgreduce`, `vgs`, `vgdisplay`, `vgremove`), and LVs (`lvcreate -L / -l`, `lvs`, `lvdisplay`, `lvremove`).
- Relocate extents safely across PVs (`pvmove`) before shrinking a volume group.
- Format and verify the resulting LV path (`/dev/vg/lv`) with `mkfs` and `blkid`.
:::
