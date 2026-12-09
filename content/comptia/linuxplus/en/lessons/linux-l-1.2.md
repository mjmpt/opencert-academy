---
id: linux-l-1.2
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-1.2]
lang: en
title: "Device management: lsblk, /dev, udev, and driver basics"
summary: "Locate block and character devices, inspect them with lsblk and /dev, and explain the role of udev and kernel modules."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/lsblk.8.html
    title: "lsblk manual page (man7.org)"
    checked: 2026-12-09
    expect: ["list block devices", "tree"]
  - url: https://man7.org/linux/man-pages/man8/mount.8.html
    title: "mount manual page (man7.org)"
    checked: 2026-12-09
    expect: ["mount point", "file system"]
  - url: https://man7.org/linux/man-pages/man5/fstab.5.html
    title: "fstab manual page (man7.org)"
    checked: 2026-12-09
    expect: ["mount"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A storage ticket reports that a newly attached USB disk does not appear where the old runbook expects it. The application team insists the disk is faulty, but the kernel log shows a new block device was recognised during the maintenance window. An administrator must find the device path, confirm its size and partitions, check whether udev created the expected node and symlink, and decide whether a missing driver or a simple naming misunderstanding explains the empty mount point. The ticket also asks why the name may change after a reboot and how to refer to the disk reliably.

## What you need to know

### Core ideas for this ticket


**Block and character devices**: Block devices transfer data in fixed blocks and include disks and partitions, while character devices transfer streams and include terminals and many hardware interfaces. The first letter of the mode shown by ls encodes the type, and the major and minor numbers identify the driver and instance to the kernel. Use lsblk for storage and ls -l /dev for the device node type.

**The /dev directory and devtmpfs**: Device nodes under /dev are small directory entries that map a name to a major and minor number, usually created automatically by devtmpfs and udev. Deleting or recreating these nodes by hand is rarely correct because the kernel and udev own that view of hardware. Treat /dev as a managed view, not as the storage itself.

**udev**: udev is the device manager that reacts to kernel uevents, applies rules, sets permissions and names, and creates stable symlinks under paths such as /dev/disk/by-id. Persistent paths based on serial numbers or UUIDs survive reboots better than names assigned by enumeration order. Prefer /dev/disk/by-id or by-uuid references in scripts and fstab.

| Tool | Question it answers | Key fields |
|---|---|---|
| lsblk | What disks and partitions exist? | NAME, SIZE, TYPE, MOUNTPOINTS |
| blkid | What filesystem is on a device? | UUID, TYPE, PARTUUID |
| ls -l /dev | What node type was created? | b or c, major, minor, owner |
| dmesg | What did the kernel just detect? | driver messages and errors |

### How the pieces fit together

**Kernel modules**: Loadable kernel modules add driver or filesystem support after boot and can be listed, loaded, and removed while the system runs. A device that appears in dmesg but has no node usually points to a missing module or a udev rule problem rather than dead hardware. Check lsmod and dmesg before replacing hardware.

**Enumeration names**: Names such as sda, sdb, and nvme0n1 are assigned in detection order and can change when hardware is added, removed, or reordered. The bus prefix tells you the family, such as sd for SCSI and USB storage or nvme for NVMe, but the trailing letter is not a permanent identity. Never hard code sdb in a script for a removable disk.

**Device inspection tools**: lsblk shows the tree of disks and partitions with sizes and mount points, blkid reports filesystem and UUID information, and ls -l /dev shows type, ownership, and major and minor numbers. Together they separate physical discovery from filesystem identity and from mount state. Answer discovery questions with lsblk, identity with blkid, and node type with ls -l.

Start from the management plane the exam expects you to name correctly. Kernel objects, user space tools, configuration files, and running services are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check the daemon state for a service symptom, check the mount table for a path symptom, and check the socket address for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated files directly when a command is provided to manage them.

### Reading output and choosing safely

When you verify, look for three agreements: the configuration file says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many Linux settings are read once at start time, so a correct file with a stale daemon looks broken until the service is reloaded, while a running setting that was never saved looks fixed until reboot. Naming which of those three agreements failed tells you whether to edit, reload, or restart, instead of repeating the same command and hoping the output changes.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Start with discovery rather than mounting. The four commands below move from the hardware tree to filesystem identity to the stable udev names, and they are all safe to run on a production host.

```bash
lsblk -o NAME,SIZE,TYPE,MOUNTPOINTS,MODEL
blkid
ls -l /dev/disk/by-id/
dmesg | tail -n 30
```

In this ticket lsblk revealed a new 20G disk with no mount point, which proved the kernel had found the hardware and ruled out a dead disk. The blkid output would then show whether the partitions carry filesystems and their UUIDs, while the by-id directory gives a stable path to use in fstab or a script instead of the enumeration name sdb. The tail of the kernel log confirms which driver bound to the device and whether any error such as a timeout appeared at attach time. Had lsblk shown no new disk, the next step would be physical connection and a different host, not filesystem tools. Had lsblk shown the disk but blkid shown no filesystem, the conversation would move to partitioning and formatting. Each command closes one branch of the ticket, so the conclusion written back does not overclaim what was actually checked.

## Common pitfalls

- **Mounting by enumeration name.** sdb can become sdc after the next disk is added, so scripts should use by-id paths or UUIDs.
- **Editing /dev nodes by hand.** udev and devtmpfs manage these entries, and manual changes vanish or mislead.
- **Calling a partition a disk.** lsblk TYPE distinguishes disk from part, and mounting the whole disk hides the partition table.
- **Replacing hardware before checking modules.** A missing driver produces the same empty result as a disconnected cable.
- **Using df to find a new device.** df only reports mounted filesystems, so an unmounted new disk is invisible to it.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For device management: lsblk, /dev, udev, and driver basics, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Block and character devices: Use lsblk for storage and ls -l /dev for the device node type.
- The /dev directory and devtmpfs: Treat /dev as a managed view, not as the storage itself.
- udev: Prefer /dev/disk/by-id or by-uuid references in scripts and fstab.
- Kernel modules: Check lsmod and dmesg before replacing hardware.
- Enumeration names: Never hard code sdb in a script for a removable disk.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
