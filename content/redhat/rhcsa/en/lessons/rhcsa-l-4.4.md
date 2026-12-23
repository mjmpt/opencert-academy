---
id: rhcsa-l-4.4
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-4.4]
lang: en
title: "Creating and mounting VFAT, ext4, and XFS file systems"
summary: "Create, mount, and unmount VFAT, ext4, and XFS file systems with the correct tools for each type."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/mount.8.html
    title: "mount manual page (man7.org)"
    checked: 2026-12-11
    expect: ["mount point", "file system"]
  - url: https://man7.org/linux/man-pages/man8/lsblk.8.html
    title: "lsblk manual page (man7.org)"
    checked: 2026-12-11
    expect: ["list block devices", "tree"]
  - url: https://man7.org/linux/man-pages/man8/mount.8.html#FILESYSTEM-SPECIFIC_MOUNT_OPTIONS
    title: "Linux mount filesystem-specific options"
    checked: 2026-12-23
    expect:
      - "fmask"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Storage Provisioning Ticket: Multi-Filesystem Formatting & Mounting
Three storage volumes arrive in one maintenance window on a RHEL 10 host: a removable FAT32 firmware transfer drive (`/dev/sdc1`), an application volume requiring future offline shrinkability (`/dev/sdb1`), and a high-throughput database logical volume (`/dev/vgdata/lvdb`). Selecting the wrong filesystem or applying the wrong labeling, inspection, or resize tool causes unmountable media or failed maintenance tasks.
:::

## Comparing VFAT, ext4, and XFS on RHEL 10

RHEL 10 defaults to **XFS** for standard OS and data volumes while fully supporting **ext4** and **VFAT (FAT32)** where workloads require them:

| Feature / Tool | **VFAT (FAT32)** | **ext4** | **XFS** (RHEL default) |
|---|---|---|---|
| **Create (`mkfs`)** | `mkfs.vfat -n FIRMWARE /dev/sdc1` | `mkfs.ext4 -L data01 /dev/sdb1` | `mkfs.xfs -L db01 /dev/vgdata/lvdb` |
| **Change label later** | `fatlabel /dev/sdc1 NEWLBL` | `tune2fs -L newlbl /dev/sdb1` (or `e2label`) | `xfs_admin -L newlbl /dev/vgdata/lvdb` (unmounted) |
| **Inspect metadata** | `blkid` | `dumpe2fs -h /dev/sdb1` | `xfs_info /dbdata` |
| **Grow capacity** | Rarely resized (recreate) | `resize2fs /dev/sdb1` (online/offline) | `xfs_growfs /dbdata` (**online mountpoint only**) |
| **Shrink capacity?** | Limited | **Yes (offline after `e2fsck -f`)** | **Never supported** |
| **Check / repair** | `fsck.vfat` | `e2fsck -f /dev/sdb1` (unmounted) | `xfs_repair /dev/vgdata/lvdb` (unmounted) |
| **POSIX owner/modes & journal** | **None** (simulated via mount `uid`/`gid`/`umask`) | Full POSIX + journal + ACLs + SELinux | Full POSIX + journal + ACLs + SELinux |

### Matching each filesystem to its workload

- **VFAT (`vfat` / FAT32)**: universal cross-OS interchange format used for UEFI System Partitions (`/boot/efi`) and firmware USB sticks. Because VFAT stores no Unix ownership, permissions, symlinks, or journal, always run `sync` and `umount` before unplugging media, and set ownership/masks at mount time (`mount -o uid=1000,gid=1000,umask=027 /dev/sdc1 /mnt/firmware`). Note VFAT volume labels are limited to 11 uppercase ASCII characters (`-n FIRMWARE`).
- **ext4**: mature journaling Linux filesystem supporting online growth **and** offline shrinking via `resize2fs`, plus `tune2fs` controls (reserved blocks `-m`, label `-L`, UUID `-U`). Choose ext4 whenever an EX200 or operations spec requires shrinking later.
- **XFS**: 64-bit high-performance journaling filesystem built for large files, massive inode counts, and parallel multi-core IO. XFS grows rapidly online with `xfs_growfs <mountpoint>`, and **cannot shrink**.

## Formatting, mounting, verifying, and handling busy unmounts

Follow the full lifecycle across all three volumes:

```bash
# 1. Create each filesystem with explicit volume labels
sudo mkfs.vfat -n FIRMWARE /dev/sdc1
sudo mkfs.ext4 -L data01 /dev/sdb1
sudo mkfs.xfs -L db01 /dev/vgdata/lvdb

# 2. Verify filesystem types and UUIDs before mounting
sudo blkid /dev/sdc1 /dev/sdb1 /dev/vgdata/lvdb

# 3. Create mountpoint directories and attach each filesystem
sudo mkdir -p /mnt/firmware /srv/data /dbdata
sudo mount /dev/sdc1 /mnt/firmware
sudo mount /dev/sdb1 /srv/data
sudo mount /dev/vgdata/lvdb /dbdata

# 4. Prove kernel-visible mount source, type, and options
findmnt /mnt/firmware /srv/data /dbdata
df -Th /mnt/firmware /srv/data /dbdata
```

### Resolving `target is busy` cleanly on `umount`

If `umount /srv/data` fails with `umount: /srv/data: target is busy`, a shell's current working directory (`pwd`) or an open process file descriptor sits inside `/srv/data`. Identify the exact blocker instead of forcing a lazy unmount (`umount -l`):

```bash
# Inspect open files and processes inside the mountpoint
sudo lsof +f -- /srv/data
# Or using fuser:
sudo fuser -vm /srv/data

# Flush buffers and cleanly unmount once blockers exit or cd out
sync
sudo umount /mnt/firmware /srv/data /dbdata
findmnt /srv/data || echo "Unmounted cleanly"
```

Remember that mounting a filesystem over a **non-empty** directory temporarily **hides (shadows)** any existing files inside that directory until the filesystem is unmounted; always verify mountpoints are empty before mounting production volumes. Once a temporary mount works as expected, capture its UUID with `blkid`, add the matching entry to `/etc/fstab`, run `systemctl daemon-reload` and `findmnt --verify`, and verify the mount survives a reboot when persistence is required. Inspecting `df -Th` alongside `findmnt` confirms both capacity and exact mount flags (`rw`, `relatime`, `seclabel`) match the ticket specification across every volume.

## Quick reference: filesystem lifecycle commands

| Action | Command | Verification output |
|---|---|---|
| Format VFAT / ext4 / XFS | `mkfs.vfat -n` / `mkfs.ext4 -L` / `mkfs.xfs -L` | `blkid` prints `TYPE=` & `LABEL=` |
| Mount read-only | `mount -o ro /dev/sdb1 /srv/data` | `findmnt /srv/data` shows `ro` |
| Remount read-write | `mount -o remount,rw /srv/data` | `findmnt /srv/data` shows `rw` |
| Find busy unmount holders | `lsof +f -- /srv/data` or `fuser -vm /srv/data` | Lists PID, user, command |
| Verify active mount tree | `findmnt -t xfs,ext4,vfat` | Kernel ground truth |

## Distinguish ownership on VFAT from Linux filesystem permissions

RHEL 10 documents mounting removable VFAT volumes alongside ext4 and XFS. The same application check can produce different ownership behavior across these types. VFAT does not store ordinary Unix user and group permissions. The Linux client synthesizes them from mount options such as `uid`, `gid`, `fmask` and `dmask`. Choosing the right per-mount defaults is more appropriate for shared firmware media than repeatedly applying chmod after it is mounted.

```console
$ findmnt --mountpoint /mnt/firmware --output TARGET,SOURCE,FSTYPE,OPTIONS
$ stat -c '%a %u %g %n' /mnt/firmware
```

Review the device identity, filesystem type and effective mount options in the same report. A successful mount on a test host does not guarantee that another host uses the intended masks. Where the firmware workflow is read-only, document both the mount option and the permitted operation before inserting the removable media. An application may only need to read directory entries and should not receive write access simply because it can mount the filesystem elsewhere.

For ext4 and XFS, ordinary ownership and mode are evaluated with the user's active credentials and path permissions. A separate service can also be denied by mandatory access policy on RHEL even when the ordinary mode looks adequate. First isolate which filesystem and application identity were involved, then choose the appropriate test. If the mounted volume overlays data in the host directory, do not remove the apparent duplicate while it is still unclear which device holds the expected files.

When unmounting, review active users of the mount and schedule the application's release of file references. Lazy unmount separates the mount from the namespace but does not guarantee that every pending reference is closed. For media that will be physically removed or reformatted, resolve the busy condition and verify the unmount completed normally before proceeding.

:::predict Predict before checking: you format `/dev/sdc1` with `mkfs.vfat -n FIRMWARE /dev/sdc1`, mount it at `/mnt/firmware`, and run `chmod 600 /mnt/firmware/bios.bin` followed by `chown appuser /mnt/firmware/bios.bin`. Why does `chown` fail with `Operation not permitted`?
VFAT (FAT32) has **no on-disk Unix ownership or permission metadata**. Ownership and permissions on a VFAT mount are virtual defaults controlled solely by mount options (`uid=`, `gid=`, `umask=`, `fmask=`, `dmask=`) passed to `mount` or `/etc/fstab`.
:::

:::warning Common filesystem formatting and mounting pitfalls
- **Re-formatting an already-populated device without `-f` check**: `mkfs` overwrites superblocks immediately; verify the empty target with `lsblk -f` before formatting.
- **Using `-L` instead of `-n` on `mkfs.vfat`**: `mkfs.vfat` uses `-n <LABEL>` (max 11 chars), whereas `mkfs.ext4` and `mkfs.xfs` use `-L <LABEL>`.
- **Running `xfs_admin -L` on a mounted XFS filesystem**: XFS offline metadata edits require unmounting first.
- **Pulling USB VFAT media without `sync && umount`**: VFAT lacks a journal; unwritten dirty buffers vanish and corrupt the FAT table.
- **Mounting over an existing non-empty directory**: silently hides existing data underneath the mountpoint.
:::

:::exam-lens EX200 objective rhc-4.4 filesystems checklist
- Create, label, and inspect **VFAT** (`mkfs.vfat -n`), **ext4** (`mkfs.ext4 -L`, `tune2fs`, `dumpe2fs`), and **XFS** (`mkfs.xfs -L`, `xfs_admin`, `xfs_info`) filesystems.
- Mount and unmount filesystems cleanly (`mount`, `umount`, `findmnt`, `df -Th`), diagnose busy targets (`lsof`, `fuser`), and apply VFAT mount-time `uid`/`gid`/`umask` options.
- Match workload needs (interchange vs shrinkable vs RHEL default grow-only high-throughput) to the right filesystem type.
:::
