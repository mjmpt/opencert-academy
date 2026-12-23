---
id: linux-l-1.3
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-1.3]
lang: en
title: "Managing storage: partitions, filesystems, mounting, and fstab"
summary: "Partition and format disks, mount filesystems, persist mounts in fstab, and diagnose full or missing mounts with df and du."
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
  - url: https://man7.org/linux/man-pages/man1/df.1.html
    title: "df manual page (man7.org)"
    checked: 2026-12-09
    expect: ["file systems"]
  - url: https://man7.org/linux/man-pages/man8/findmnt.8.html
    title: "util-linux findmnt manual"
    checked: 2026-12-23
    expect:
      - "parsability and usability"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Restore space for the file ingest service
A production web server raises a full disk alert at 03:00, yet the dashboard shows the data volume at only 61 percent. The on call engineer finds the root filesystem at 100 percent while application uploads have been filling a directory on the root disk for a week. In the same ticket the team must add a new data disk for the application, format it, mount it at the correct path, and make the mount survive a reboot. The change window is short, so the engineer needs the exact sequence for partitioning, filesystem creation, mounting, fstab entry, and verification without guessing device names.
:::

## Partition, filesystem and persistent mount layers

### Mount targets, identifiers and filesystems

**Partitions and partition tables**: A partition table divides a disk into addressable slices, with GPT preferred for large disks and UEFI systems and MBR kept for legacy compatibility. Tools such as fdisk -l and lsblk reveal the layout, and partprobe or a reboot may be needed before the kernel sees new entries. Read lsblk first and state disk, partition, and filesystem as three separate objects.

**Filesystem creation with mkfs**: mkfs creates a filesystem inside a partition or on a whole device, choosing a type such as ext4 or xfs that matches the distribution and workload. Creating a filesystem destroys existing data on that target, which is why the device path must be confirmed twice before running it. Confirm the target with lsblk immediately before any mkfs command.

**Mounting**: Mounting attaches a filesystem to a directory called the mount point, after which paths under that directory reach the new filesystem. The mount command without arguments lists current mounts, and df confirms the same view from the capacity side. Prove a mount with mount output, df, and a test file, not by directory existence.

| Step | Tool | Danger if skipped |
|---|---|---|
| Identify disk | lsblk | Formatting the wrong disk |
| Partition | parted or fdisk | Filesystem created on whole disk |
| Format | mkfs.ext4 | No filesystem to mount |
| Persist | fstab plus mount -a | Mount lost at reboot |

### Capacity and mount options

**The /etc/fstab file**: fstab lists filesystems to mount at boot with device, mount point, type, options, and dump and pass values. The UUID form is preferred because enumeration names can change, and mount -a validates the file by applying it without a reboot. Edit fstab with a UUID from blkid, then test with mount -a.

**Capacity versus inodes**: A filesystem can report free blocks while still rejecting new files because it has run out of inodes, the metadata records that name each file. df -i shows inode use, and the symptom is usually an error about no space left on the device despite free capacity. Check both df -h and df -i before deleting application data.

**Finding what consumes space**: df reports use per filesystem, while du estimates directory usage bottom up and commonly needs -x to stay on one filesystem. Comparing both distinguishes a genuinely large directory from a mount point hiding files underneath a later mount. Run df -h first, then du -x -h on the affected filesystem only.

## Prepare and validate the replacement data partition

The worked example adds the replacement data disk. Device names here must be matched to the lsblk output on the target host, and the mkfs line is the destructive step that destroys any previous content on that partition.

```bash
lsblk -o NAME,SIZE,TYPE,MOUNTPOINTS
sudo parted /dev/sdb mklabel gpt mkpart primary ext4 0% 100%
sudo mkfs.ext4 -L data /dev/sdb1
sudo mkdir -p /srv/data
sudo mount /dev/sdb1 /srv/data
blkid /dev/sdb1
```

After creating the GPT label and a single partition, mkfs.ext4 writes a filesystem with the label data onto sdb1, and the mkdir creates the mount point before the mount command attaches the filesystem there. The final blkid call prints the UUID that belongs in fstab, because a device name such as sdb1 is not a durable identity. A complete change would then append a UUID based fstab line, check a staged mount table and test the single target, write a test file under /srv/data, and confirm with df -h that /srv/data reports the new filesystem. For the original full disk alert, df -h plus du -x on the root filesystem would have shown which directory consumed the space, and df -i would rule out inode exhaustion. Note the order recorded in the ticket: identify, partition, format, mount, persist, verify. Reordering persist before mount testing is a common cause of a server that fails to boot into the expected state, because a bad fstab entry can drop the system into emergency mode.

### Verify a staged mount table

The util-linux `findmnt` manual provides a way to check a candidate table file before saving it in `/etc/fstab`. Copy the existing table to a protected working file and edit the one intended entry. Replace the illustrative UUID with the value reported for the new ext4 partition. The two trailing fields set the dump and fsck pass values. A non-root ext4 filesystem that should be checked at boot conventionally uses pass 2.

```fstab
UUID=83cb99f5-b45c-47b6-a337-88c926231189 /srv/data ext4 defaults 0 2
```

```console
$ sudo findmnt --verify --verbose --tab-file /path/to/fstab.candidate
$ findmnt --target /srv/data --output TARGET,SOURCE,FSTYPE,OPTIONS
```

Verify candidate paths on the host for which the file was prepared. An unresolved UUID on a different host may mean that the proposed disk was never attached there. After installing the validated change, reload systemd's unit definitions where required and test the single target during the approved window. A broad `mount -a` can attempt unrelated mounts and does not isolate a syntax or device error for this one volume.

Before mounting over `/srv/data`, check whether the directory contains work written while the expected volume was absent. The mount overlays those contents and can make them appear lost until the volume is unmounted. Plan any data move and prove the running service's working path with a fresh `findmnt` lookup after the change. To verify space and identity together, record the mounted source and the expected filesystem type, then test a small write as the ingest account on that exact mount. Cleanup should remove only the temporary test file.

## Formatting and persistent mount mistakes

- **Formatting by guessed device name.** Always match the lsblk output in the same session before mkfs.
- **Creating the mount point after mounting.** The directory must exist first, and an empty missing directory makes mount fail.
- **Using a device name in fstab.** Use the UUID from blkid so the entry survives device reordering.
- **Editing fstab without testing.** mount -a applies the file safely and exposes syntax errors before reboot.
- **Deleting files to fix an inode full filesystem based on df -h alone.** Check df -i and identify the consuming directory with du -x.

:::exam-lens Separate partitioning from mounting
Identify the destructive partition and format steps. Verify a staged mount table, then confirm the live target and its source after mounting.
:::

## Verify data is on the new filesystem

- Partitions and partition tables: Read lsblk first and state disk, partition, and filesystem as three separate objects.
- Filesystem creation with mkfs: Confirm the target with lsblk immediately before any mkfs command.
- Mounting: Prove a mount with mount output, df, and a test file, not by directory existence.
- The /etc/fstab file: Edit fstab with a UUID from blkid, then test with mount -a.
- Capacity versus inodes: Check both df -h and df -i before deleting application data.
