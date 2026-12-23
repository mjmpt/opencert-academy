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
  - url: https://www.freedesktop.org/software/systemd/man/257/udevadm.html
    title: "udevadm manual, systemd 257"
    checked: 2026-12-23
    expect:
      - "Query the udev database for device information"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A USB disk has an unexpected device name
A storage ticket reports that a newly attached USB disk does not appear where the old runbook expects it. The application team insists the disk is faulty, but the kernel log shows a new block device was recognised during the maintenance window. An administrator must find the device path, confirm its size and partitions, check whether udev created the expected node and symlink, and decide whether a missing driver or a simple naming misunderstanding explains the empty mount point. The ticket also asks why the name may change after a reboot and how to refer to the disk reliably.
:::

## Kernel detection and udev identity

### Block and character device views

**Block and character devices**: Block devices transfer data in fixed blocks and include disks and partitions, while character devices transfer streams and include terminals and many hardware interfaces. The first letter of the mode shown by ls encodes the type, and the major and minor numbers identify the driver and instance to the kernel. Use lsblk for storage and ls -l /dev for the device node type.

**The /dev directory and devtmpfs**: Device nodes under /dev are small directory entries that map a name to a major and minor number, usually created automatically by devtmpfs and udev. Deleting or recreating these nodes by hand is rarely correct because the kernel and udev own that view of hardware. Treat /dev as a managed view, not as the storage itself.

**udev**: udev is the device manager that reacts to kernel uevents, applies rules, sets permissions and names, and creates stable symlinks under paths such as /dev/disk/by-id. Persistent paths based on serial numbers or UUIDs survive reboots better than names assigned by enumeration order. Prefer /dev/disk/by-id or by-uuid references in scripts and fstab.

| Tool | Question it answers | Key fields |
|---|---|---|
| lsblk | What disks and partitions exist? | NAME, SIZE, TYPE, MOUNTPOINTS |
| blkid | What filesystem is on a device? | UUID, TYPE, PARTUUID |
| ls -l /dev | What node type was created? | b or c, major, minor, owner |
| dmesg | What did the kernel just detect? | driver messages and errors |

### Drivers, modules and persistent aliases

**Kernel modules**: Loadable kernel modules add driver or filesystem support after boot and can be listed, loaded, and removed while the system runs. A kernel message alone does not establish that the driver registered a block device. Check lsmod and dmesg before replacing hardware.

**Enumeration names**: Names such as sda, sdb, and nvme0n1 are assigned in detection order and can change when hardware is added, removed, or reordered. The bus prefix tells you the family, such as sd for SCSI and USB storage or nvme for NVMe, but the trailing letter is not a permanent identity. Never hard code sdb in a script for a removable disk.

**Device inspection tools**: lsblk shows the tree of disks and partitions with sizes and mount points, blkid reports filesystem and UUID information, and ls -l /dev shows type, ownership, and major and minor numbers. Together they separate physical discovery from filesystem identity and from mount state. Answer discovery questions with lsblk, identity with blkid, and node type with ls -l.

## Trace the USB disk into the device database

Start with discovery rather than mounting. The four commands below move from the hardware tree to filesystem identity to the stable udev names, and they are all safe to run on a production host.

```bash
lsblk -o NAME,SIZE,TYPE,MOUNTPOINTS,MODEL
blkid
ls -l /dev/disk/by-id/
dmesg | tail -n 30
```

In this ticket lsblk revealed a new 20G disk with no mount point, which showed that the kernel had registered the device. The blkid output would then show whether the partitions carry filesystems and their UUIDs, while the by-id directory gives a stable path to use in fstab or a script instead of the enumeration name sdb. The tail of the kernel log confirms which driver bound to the device and whether any error such as a timeout appeared at attach time. Had lsblk shown no new disk, the next step would be checking the attachment path, logs and hardware inventory. Had lsblk shown the disk but blkid shown no filesystem, the conversation would move to partitioning and formatting. Each command closes one branch of the ticket, so the conclusion written back does not overclaim what was actually checked.

### Confirm a persistent alias with udev

After finding a block device with the expected size, use the systemd 257 `udevadm info` command to query the per-device database. Query the disk rather than a partition when you need the serial number. Add `--query=symlink` when you need the aliases that udev assigned.

```console
$ udevadm info --query=property --property=ID_BUS,ID_MODEL,ID_SERIAL --name=/dev/sdb
$ udevadm info --query=symlink --name=/dev/sdb
```

A missing serial does not establish a hardware fault. Some USB bridges provide limited identification or repeat the same serial for several units of the same model. Match the device to the authorized slot or cable and compare the reported serial with the physical inventory. If the observed alias changes after moving the cable, check whether you relied on a port-dependent `by-path` name instead of a device identifier. Record the identity you intentionally depend on and what replacement would require updating.

Once the disk and partition are confirmed, use the partition's filesystem UUID for a filesystem mount when that fits the replacement workflow. A clone can carry a duplicate filesystem UUID. In that case, the duplicate value is not proof the two devices are interchangeable. Disconnect or isolate the unsafe clone before mounting and decide in the lab whether to assign a fresh UUID. This verification is separate from udev database creation.

A new disk during a remote session also gives you a chance to separate kernel events from udev's processing. Running `udevadm monitor --kernel --udev --subsystem-match=block` during an approved reattachment in a lab shows each event stream. Capture remove and add events with timestamps and repeat the alias check after the add. This evidence can distinguish a flaky cable from a missing persistent symlink when the device becomes available to the kernel only briefly.

```oca-lab
{
  "id": "linuxplus-1-2-usb-inventory",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Read the udev identity of a newly attached disk",
  "prompt": "Read-only terminal simulation. The USB disk identifiers are illustrative.",
  "promptText": "[learner@usb-inventory ~]$",
  "hostTitle": "learner@usb-inventory:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation. The USB disk identifiers are illustrative.",
  "commands": {
    "udevadm info --query=property --property=ID_BUS,ID_MODEL,ID_SERIAL --name=/dev/sdb": "ID_BUS=usb\nID_MODEL=LabDisk20\nID_SERIAL=LabDisk20_OC20001-0:0"
  },
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Read the bus, model and serial properties for /dev/sdb.",
      "hint": "Use the first udevadm command above.",
      "accept": [
        "^udevadm\\s+info\\s+\\-\\-query=property\\s+\\-\\-property=ID_BUS,ID_MODEL,ID_SERIAL\\s+\\-\\-name=/dev/sdb$"
      ]
    }
  ]
}
```

## Enumeration and device-node mistakes

- **Mounting by enumeration name.** sdb can become sdc after the next disk is added, so scripts should use by-id paths or UUIDs.
- **Editing /dev nodes by hand.** udev and devtmpfs manage these entries, and manual changes vanish or mislead.
- **Calling a partition a disk.** lsblk TYPE distinguishes disk from part, and the disk and partition paths have different roles.
- **Replacing hardware before checking modules.** A missing driver produces the same empty result as a disconnected cable.
- **Using df to find a new device.** df only reports mounted filesystems, so an unmounted new disk is invisible to it.

:::exam-lens Hardware discovery and stable identifiers
Use `lsblk` for device topology, `blkid` for a filesystem identifier, and `udevadm info` for the recorded device properties. An enumeration path is a temporary lookup result.
:::

## Record the observed USB identity

- Block and character devices: Use lsblk for storage and ls -l /dev for the device node type.
- The /dev directory and devtmpfs: Treat /dev as a managed view, not as the storage itself.
- udev: Prefer /dev/disk/by-id or by-uuid references in scripts and fstab.
- Kernel modules: Check lsmod and dmesg before replacing hardware.
- Enumeration names: Never hard code sdb in a script for a removable disk.
