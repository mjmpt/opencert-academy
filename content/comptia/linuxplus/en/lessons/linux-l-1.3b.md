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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A database server needs more space this week without a reboot or a new partition layout. The team proposes extending the data logical volume because LVM was chosen at install time for exactly this situation. The ticket requires the administrator to confirm free space in the volume group, extend the logical volume, grow the filesystem online, and verify the result, while also explaining what RAID would and would not have protected against. A second volume must remain encrypted at rest, so the LUKS decrypt path and its entry in crypttab also need a documented check before the maintenance window closes.

## What you need to know

### Core ideas for this ticket


**LVM layering**: LVM stacks physical volumes on disks, a volume group pools those volumes, and logical volumes carve space that filesystems are created on. That indirection is what allows online growth, shrinking with care, and snapshots that plain partitions do not offer. State PV, VG, and LV as three separate layers in answers.

**Extending a logical volume**: Growth starts by checking free extents in the volume group with vgs, then lvextend adds space to the logical volume, and resize2fs or xfs_growfs grows the filesystem to match. Skipping the filesystem step leaves a larger LV holding a smaller filesystem. Extend the LV and then grow the filesystem.

**Snapshots and limitations**: LVM snapshots reserve space for changes to a frozen view, which suits short rollback windows and backup staging, but a snapshot that fills stops accepting changes and can affect production performance. Shrinking filesystems is riskier than growing them and is not supported the same way for every filesystem type. Treat snapshots as temporary and monitor their space.

| Object | Command | Purpose |
|---|---|---|
| Physical volume | pvs | Disks or partitions in LVM |
| Volume group | vgs | Pool with free extents |
| Logical volume | lvs | Freely resizable LV space |
| Encrypted mapper | cryptsetup status | LUKS decrypt state |

### How the pieces fit together

**RAID awareness**: Software RAID with mdadm combines disks for redundancy or striping, and the level decides which failures are survivable, such as a single disk loss in RAID 1 or RAID 5 style layouts. RAID is not a backup because deletions and corruption replicate instantly to every member. Distinguish redundancy from backup in every answer.

**LUKS encryption**: LUKS encrypts a block device with a passphrase or key, and the decrypted mapper device is what gets partitioned or made into an LVM physical volume. cryptsetup open creates the mapper, and crypttab records the boot time decrypt configuration. Open the mapper device, not the raw encrypted device.

**Storage health checks**: SMART data, kernel logs, and LVM reports such as pvs, vgs, and lvs show device health and layout before changes are made. A volume group reporting missing physical volumes, or a disk with growing reallocated sectors, should stop a resize plan until the risk is understood. Run pvs, vgs, and lvs before any LVM change.

Exam questions on this topic reward sequencing. First identify what is actually broken, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they restart a service to fix a permission error, edit a file that is regenerated at boot, or check a listening socket to prove a client connection works. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.

### Reading output and choosing safely

Read output literally. Fields such as SIZE, USE%, STATE, enabled, active, and LISTEN each answer a narrow question, and none of them answers the others. A healthy looking percentage can hide an inode problem, an active service can still return application errors, and a bound socket proves only that one address and port were claimed. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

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

## Common pitfalls

- **Extending the LV but not the filesystem.** Applications still see the old capacity until resize2fs or xfs_growfs runs.
- **Resizing without checking free extents.** vgs tells you whether the volume group can satisfy the request.
- **Calling RAID a backup.** Redundancy survives disk loss, not deletion, corruption, or ransomware style damage.
- **Mounting the raw LUKS device.** Only the opened mapper device contains a readable filesystem.
- **Letting LVM snapshots fill.** A full snapshot stops working and can stall writes on the origin volume.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For advanced storage: lvm, raid awareness, and encrypted volumes, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- LVM layering: State PV, VG, and LV as three separate layers in answers.
- Extending a logical volume: Extend the LV and then grow the filesystem.
- Snapshots and limitations: Treat snapshots as temporary and monitor their space.
- RAID awareness: Distinguish redundancy from backup in every answer.
- LUKS encryption: Open the mapper device, not the raw encrypted device.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
