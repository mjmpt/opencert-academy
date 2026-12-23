---
id: linux-l-1.3b
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-1.3]
lang: en
title: "Advanced storage: LVM, RAID awareness, and encrypted volumes"
summary: "Use LVM physical volumes, volume groups, and logical volumes, recognise RAID limits, and open encrypted volumes safely."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/lvm.8.html
    title: "lvm manual page (man7.org)"
    checked: 2026-12-09
    expect: ["logical volume", "volume group"]
  - url: https://man7.org/linux/man-pages/man5/crypttab.5.html
    title: "crypttab manual page (man7.org)"
    checked: 2026-12-09
    expect: ["crypttab", "encryption"]
  - url: https://man7.org/linux/man-pages/man8/lsblk.8.html
    title: "lsblk manual page (man7.org)"
    checked: 2026-12-09
    expect: ["list block devices", "tree"]
  - url: https://man7.org/linux/man-pages/man8/cryptsetup-status.8.html
    title: "cryptsetup mapping status manual"
    checked: 2026-12-23
    expect:
      - "status"
  - url: https://man7.org/linux/man-pages/man7/lvmthin.7.html
    title: "LVM thin provisioning manual"
    checked: 2026-12-23
    expect:
      - "metadata"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief An LVM database needs capacity while a second volume stays encrypted
A database server needs more space this week without a reboot or a new partition layout. The team proposes extending the data logical volume because LVM was chosen at install time for exactly this situation. The ticket requires the administrator to confirm free space in the volume group, extend the logical volume, grow the filesystem online, and verify the result, while also explaining what RAID would and would not have protected against. A second volume must remain encrypted at rest, so the LUKS decrypt path and its entry in crypttab also need a documented check before the maintenance window closes.
:::

## Physical volumes, logical volumes and encryption layers

### LVM capacity and allocation

**LVM layering**: LVM stacks physical volumes on disks, a volume group pools those volumes, and logical volumes carve space that filesystems are created on. That indirection is what allows online growth, shrinking with care, and snapshots that plain partitions do not offer. State PV, VG, and LV as three separate layers in answers.

**Extending a logical volume**: Growth starts by checking free extents in the volume group with vgs, then lvextend adds space to the logical volume, and resize2fs or xfs_growfs grows the filesystem to match. Skipping the filesystem step leaves a larger LV holding a smaller filesystem. Extend the LV and then grow the filesystem.

**Snapshots and limitations**: LVM snapshots reserve space for changes to a frozen view, which suits short rollback windows and backup staging, but a classic copy-on-write snapshot that fills can become invalid. Shrinking filesystems is riskier than growing them and is not supported the same way for every filesystem type. Treat snapshots as temporary and monitor their space.

| Object | Command | Purpose |
|---|---|---|
| Physical volume | pvs | Disks or partitions in LVM |
| Volume group | vgs | Pool with free extents |
| Logical volume | lvs | Freely resizable LV space |
| Encrypted mapper | cryptsetup status | LUKS decrypt state |

### RAID and encrypted device roles

**RAID awareness**: Software RAID with mdadm combines disks for redundancy or striping, and the level decides which failures are survivable, such as a single disk loss in RAID 1 or RAID 5 style layouts. RAID is not a backup because deletions and corruption replicate instantly to every member. Distinguish redundancy from backup in every answer.

**LUKS encryption**: LUKS encrypts a block device with a passphrase or key, and the decrypted mapper device is what gets partitioned or made into an LVM physical volume. cryptsetup open creates the mapper, and crypttab records the boot time decrypt configuration. Open the LUKS device with cryptsetup and use the resulting mapper path.

**Storage health checks**: SMART data, kernel logs, and LVM reports such as pvs, vgs, and lvs show device health and layout before changes are made. A volume group reporting missing physical volumes, or a disk with growing reallocated sectors, should stop a resize plan until the risk is understood. Run pvs, vgs, and lvs before any LVM change.

## Verify the growth path and separate LUKS mapping

The resize sequence checks free volume group space first, extends the logical volume by 10G, grows the ext filesystem online, and confirms the new capacity and the encrypted mapper state.

```bash
sudo vgs
sudo lvs
sudo lvextend -L +10G /dev/vgdata/datalv
sudo resize2fs /dev/vgdata/datalv
df -h /srv/data
sudo cryptsetup status cryptdata
```

vgs is the gate keeper command: if free space is zero, lvextend will fail and the correct ticket action is to add a physical volume or free space rather than forcing the resize. lvs shows the current logical volume size so the before value is recorded. lvextend adds the requested space to the LV, and resize2fs grows the ext4 filesystem in place so applications see the new capacity without a reboot or unmount; an XFS filesystem would use xfs_growfs mounted at its path instead. df -h on the mount point proves the filesystem itself grew, closing the common gap where the LV grew but the filesystem did not. cryptsetup status confirms whether the LUKS mapper named cryptdata is active and which underlying device it maps, which matters when the encrypted volume also needs a boot entry. In the ticket summary, separate the three claims: the volume group had free extents, the logical volume and filesystem now match, and the encrypted mapper was already open before and after the change. Exam options frequently collapse those layers, so naming each one protects the answer.

### Compare the database and encrypted storage paths

The database volume and the encrypted volume in this ticket are separate. Before resizing anything, record both paths from mountpoint to physical device. `lsblk` can display device-mapper parents and filesystem types. `findmnt` identifies where each filesystem is mounted. On the separate LUKS data volume, `cryptsetup status cryptdata` reads the named mapping. The manual describes this as a status report for an active mapping. Record its backing device without including keys or passphrases in the ticket.

```console
$ lsblk -o NAME,TYPE,SIZE,FSTYPE,MOUNTPOINTS
$ findmnt --mountpoint /srv/data -o TARGET,SOURCE,FSTYPE
$ sudo cryptsetup status cryptdata
```

If `findmnt` reports the opened mapper as the database filesystem's source, pause the example. There is another layer to resize and the documented procedure for that actual stack takes precedence. If the LV is the filesystem source as expected, the volume change can proceed using the documented ext4 sequence. Compare the mount's source before and after the operation to ensure that you measured the intended filesystem instead of an unrelated parent mount.

Capacity planning also depends on the type of LVM volume. A normal thick volume consumes allocations from its volume group on extension. A thin volume also relies on available physical space and metadata in its thin pool. A large virtual size provides no assurance the pool can absorb continued writes. Where an existing volume is thin provisioned, identify its pool and monitor data and metadata use before approving more virtual capacity.

Keep a backup independent of the LVM snapshot or RAID set. A classic copy-on-write snapshot can become unusable when its reserved space runs out. The database team should set a time limit and monitor it while a verified backup remains available from different storage. Once the recorded capacity and mapper checks pass, confirm that both services can read their expected files.

## Snapshot, RAID and wrong-device risks

- **Extending the LV but not the filesystem.** Applications still see the old capacity until resize2fs or xfs_growfs runs.
- **Resizing without checking free extents.** vgs tells you whether the volume group can satisfy the request.
- **Calling RAID a backup.** Redundancy survives disk loss, not deletion, corruption, or ransomware style damage.
- **Mounting the raw LUKS device.** Only the opened mapper device contains a readable filesystem.
- **Letting LVM snapshots fill.** A full classic copy-on-write snapshot can become invalid. Monitor the snapshot space and keep an independent backup.

:::exam-lens Identify which storage layer must grow
Choose the volume or filesystem tool for the layer that needs growth. A completed LVM allocation does not enlarge the filesystem before the documented filesystem resize.
:::

## Prove capacity and encryption status independently

- LVM layering: State PV, VG, and LV as three separate layers in answers.
- Extending a logical volume: Extend the LV and then grow the filesystem.
- Snapshots and limitations: Treat snapshots as temporary and monitor their space.
- RAID awareness: Distinguish redundancy from backup in every answer.
- LUKS encryption: Open the LUKS device with cryptsetup and use the resulting mapper path.
