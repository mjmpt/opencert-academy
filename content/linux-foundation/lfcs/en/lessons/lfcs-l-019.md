---
id: lfcs-l-019
exam: lfcs
objective_ids:
- lfcs-storage-3
lang: en
title: Build and verify filesystems during a storage change
summary: Identify a target device, create an appropriate filesystem, mount it safely, and investigate filesystem
  errors without risking unrelated data.
origin: ai-draft
sources:
- url: https://man7.org/linux/man-pages/man8/mkfs.8.html
  title: mkfs(8), Linux manual page
  checked: '2026-12-13'
  expect:
  - "build a Linux filesystem"
  - "filesystem specific mkfs.<type> utils"
- url: https://docs.kernel.org/admin-guide/ext4.html
  title: ext4 General Information, Linux kernel documentation
  checked: '2026-12-13'
  expect:
  - When mounting an ext4 filesystem
  - journal
- url: https://man7.org/linux/man-pages/man8/fsck.8.html
  title: fsck(8), Linux manual page
  checked: '2026-12-13'
  expect:
  - During boot
  - filesystem
- url: https://man7.org/linux/man-pages/man8/mount.8.html
  title: mount(8), Linux manual page
  checked: '2026-12-13'
  expect:
  - mount and umount
  - /etc/fstab
- url: https://man7.org/linux/man-pages/man8/e2fsck.8.html
  title: "e2fsprogs e2fsck manual"
  checked: '2026-12-23'
  expect:
  - "results printed by e2fsck are not valid"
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

:::brief A new disk for shipping manifests
A regional food distributor adds a dedicated volume for scanned delivery manifests. The change ticket names a new virtual disk, but the host also has a database disk with similar capacity. You must identify the correct device, create a filesystem, mount it at the application path, and leave evidence that it will return after reboot.
:::

## Device identity, filesystem format and mount settings

### A filesystem is a structure on a device

A block device supplies addressable storage. A filesystem organizes that space into directories, file metadata, allocation structures, and data. Creating a filesystem writes these structures to the selected target. It is not a harmless label change. Running a filesystem builder on the wrong partition can make existing data inaccessible. Confirm the device identity and any current signatures before writing.

Use `lsblk` to inspect device relationships, sizes, filesystem types, labels, and mount points. `blkid` can report recognized signatures and UUID values. Compare those observations with the change request and the storage controller or virtualization inventory. Device names such as `/dev/vdb` can vary across boots or attachment order. A stable identifier such as a filesystem UUID is usually a better mount reference after creation.

The generic `mkfs` command is a front end for filesystem-specific builders. The Linux manual recommends the specific `mkfs.<type>` utility. Common choices include `mkfs.ext4` and `mkfs.xfs`, but the right format depends on the system standard, recovery tooling, and application requirements. Do not select a format only because it is familiar. Check that the kernel and userspace tools on the host support the choice.

### Mounting exposes the filesystem in the directory tree

Linux makes a filesystem available by attaching it to a directory, the mount point. The directory must exist. Mounting over a directory that already contains files hides those files until the filesystem is unmounted, so inspect the target path before attaching storage. A successful mount does not prove that the application has the required ownership, permissions, capacity, or write access.

`mount` can infer a filesystem type from a recognized signature, or an administrator can state the type with `-t`. A command-line mount lasts until unmounted or rebooted. Persistent configuration is commonly stored in `/etc/fstab`. A record identifies the source, target, type, options, and dump and check fields. Use a UUID or label where suitable, then validate the record with `mount -a` during a safe window. That command attempts applicable entries, so inspect the output and avoid testing while unrelated mounts are in a fragile state.

Mount options control behavior such as read-only access. A read-only mount can preserve evidence during initial investigation, but it does not repair corruption. Options vary by filesystem and environment. Do not copy a mount line from another server without checking its source and intended security properties.

### Checks and repairs depend on filesystem type and state

`fsck` is a front end that invokes a filesystem-specific checker. Its behavior and repair options therefore depend on the filesystem implementation. A check can identify inconsistent metadata, and a repair can change it. Before repair, confirm the filesystem type and device, preserve available backups or snapshots, and arrange a maintenance window when required.

Do not run a repair checker on a mounted read-write filesystem unless that filesystem's documentation explicitly supports the operation. For ext filesystems, the checker is `e2fsck`; checking a live mounted filesystem can produce unreliable findings or damage. XFS follows a different maintenance model: its normal recovery occurs at mount time, while `xfs_repair` is used for offline repair. The generic `fsck` command does not make all filesystem types behave alike.

A mount failure can come from several layers. The device may be absent, the filesystem type may be wrong, the superblock may be damaged, the mount point may be missing, or a persistent configuration line may contain an error. Read `dmesg` or the system journal for kernel and mount diagnostics. Compare `lsblk -f`, `blkid`, and `findmnt` output before attempting repair. If a device is unexpectedly blank, stop before formatting it. Verify attachment and identity first.

### Capacity and integrity are separate checks

`df -h` reports space available through mounted filesystems. `df -i` reports inode use. A filesystem can have free data blocks but no free inodes for new files. `du` estimates directory consumption, but its results can differ from `df` because of sparse files, deleted files still held open, permissions, and filesystem accounting. Match the diagnostic to the symptom before changing storage.

A journal helps a filesystem recover structural consistency after an unclean shutdown by recording metadata updates. It is not a backup and does not guarantee that recent application data is intact. Application-level consistency still depends on the application and its write behavior. A filesystem that mounts after recovery may still need database or application checks.

## Prepare and verify the manifests filesystem

The administrator first checks the request against the live block inventory. Assume the approved device is `/dev/vdb`, with no partitions and a capacity matching the ticket. These commands are read-only inspection steps:

```text
lsblk -o NAME,SIZE,TYPE,FSTYPE,LABEL,UUID,MOUNTPOINTS
sudo blkid /dev/vdb
```

If the device has an unexpected filesystem signature or mount point, stop and resolve the discrepancy with the storage owner. If it is the approved blank device, create the mount point, then create the selected filesystem. This example uses ext4 because the service standard specifies it:

```text
sudo install -d -o root -g root -m 0755 /srv/manifests
sudo mkfs.ext4 -L manifests /dev/vdb
sudo blkid /dev/vdb
sudo mount -t ext4 /dev/vdb /srv/manifests
findmnt /srv/manifests
df -hT /srv/manifests
```

The label and UUID returned by `blkid` identify the new filesystem. Before editing `/etc/fstab`, record the actual UUID rather than guessing it. A persistent entry might have this shape:

```text
UUID=the-observed-uuid  /srv/manifests  ext4  defaults  0  2
```

Replace the placeholder with the observed value. After saving the entry, unmount the filesystem and test the configuration during the change window:

```text
sudo umount /srv/manifests
sudo mount -a
findmnt /srv/manifests
```

If `mount -a` reports an error, correct the entry before reboot. Do not proceed on the assumption that a typo will be harmless. Then verify the application service account can create a test file in the intended directory, remove that test file, and confirm the application is configured to write there. Filesystem creation alone does not set application ownership policy.

If a later boot reports a filesystem problem, capture the device name, UUID, kernel messages, and service impact. Check whether the filesystem is mounted and whether the system has made it read-only. For a suspected ext4 issue, schedule an offline check and use the filesystem-specific documentation to choose repair options. Keep the device unmounted while performing a conventional repair. Afterward, review the checker result, mount the filesystem, and validate both capacity and application data.

### Comparison

| Task | Appropriate tool or evidence | Operational concern |
|---|---|---|
| Identify device and signatures | `lsblk`, `blkid` | Names and signatures can differ from the ticket |
| Create a filesystem | `mkfs.<type>` | Destructive to prior filesystem contents |
| Attach it now | `mount`, then `findmnt` | Target directory contents become hidden while mounted |
| Configure boot-time mount | `/etc/fstab`, validated with `mount -a` | Bad entries can disrupt boot or leave storage absent |
| Check space | `df -h`, `df -i` | Blocks and inodes are different resources |
| Check filesystem consistency | Filesystem-specific checker | Mount state and filesystem type govern safe procedure |

The e2fsprogs manual documents a read-only check for ext filesystems using `e2fsck -n`. Run the check on an unmounted ext4 volume or an offline copy. Results collected while the filesystem is mounted can be invalid even if the command opens the device read-only. Substitute the verified volume path and record the tool's exit status and reported conditions before deciding whether a repair is warranted.

```console
$ sudo e2fsck -n /dev/vdb
```

## Format and repair hazards

- **Formatting by capacity alone.** Similar-sized disks can serve unrelated applications. Match serial, attachment, UUID, and ticket data before writing.
- **Using a changing device path in persistent configuration.** Prefer a verified UUID or label and confirm it identifies the intended filesystem.
- **Mounting over a populated directory.** Inspect the directory first because its existing contents will be hidden until unmount.
- **Repairing while the filesystem is in use.** Arrange offline access where the filesystem's checker requires it and preserve a recovery point when possible.
- **Treating a journal as an application backup.** Validate application data and use a separate backup strategy.
- **Checking only free blocks.** Also inspect inode use when file creation fails despite apparently available capacity.

:::exam-lens Create, mount and check
- Select and verify a block device before creating a filesystem.
- Distinguish filesystem creation, mounting, persistent configuration, and consistency checking.
- Diagnose failed mounts using device, signature, mount point, and kernel evidence.
- Choose block or inode checks based on the reported capacity symptom.
:::

## Record filesystem identity

- `mkfs.<type>` creates filesystem structures and can overwrite data on the chosen target.
- Verify device identity and signatures before formatting.
- Use a mount point to expose a filesystem, and validate persistent `/etc/fstab` entries before reboot.
- Use the checker and repair process appropriate to the filesystem and its mount state.
- Journaling supports filesystem recovery but does not replace application checks or backups.
