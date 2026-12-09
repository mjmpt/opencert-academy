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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A production web server raises a full disk alert at 03:00, yet the dashboard shows the data volume at only 61 percent. The on call engineer finds the root filesystem at 100 percent while application uploads have been filling a directory on the root disk for a week. In the same ticket the team must add a new data disk for the application, format it, mount it at the correct path, and make the mount survive a reboot. The change window is short, so the engineer needs the exact sequence for partitioning, filesystem creation, mounting, fstab entry, and verification without guessing device names.

## What you need to know

### Core ideas for this ticket


**Partitions and partition tables**: A partition table divides a disk into addressable slices, with GPT preferred for large disks and UEFI systems and MBR kept for legacy compatibility. Tools such as fdisk -l and lsblk reveal the layout, and partprobe or a reboot may be needed before the kernel sees new entries. Read lsblk first and state disk, partition, and filesystem as three separate objects.

**Filesystem creation with mkfs**: mkfs creates a filesystem inside a partition or on a whole device, choosing a type such as ext4 or xfs that matches the distribution and workload. Creating a filesystem destroys existing data on that target, which is why the device path must be confirmed twice before running it. Confirm the target with lsblk immediately before any mkfs command.

**Mounting**: Mounting attaches a filesystem to a directory called the mount point, after which paths under that directory reach the new filesystem. The mount command without arguments lists current mounts, and df confirms the same view from the capacity side. Prove a mount with mount output, df, and a test file, not by directory existence.

| Step | Tool | Danger if skipped |
|---|---|---|
| Identify disk | lsblk | Formatting the wrong disk |
| Partition | parted or fdisk | Filesystem created on whole disk |
| Format | mkfs.ext4 | No filesystem to mount |
| Persist | fstab plus mount -a | Mount lost at reboot |

### How the pieces fit together

**The /etc/fstab file**: fstab lists filesystems to mount at boot with device, mount point, type, options, and dump and pass values. The UUID form is preferred because enumeration names can change, and mount -a validates the file by applying it without a reboot. Edit fstab with a UUID from blkid, then test with mount -a.

**Capacity versus inodes**: A filesystem can report free blocks while still rejecting new files because it has run out of inodes, the metadata records that name each file. df -i shows inode use, and the symptom is usually an error about no space left on the device despite free capacity. Check both df -h and df -i before deleting application data.

**Finding what consumes space**: df reports use per filesystem, while du estimates directory usage bottom up and commonly needs -x to stay on one filesystem. Comparing both distinguishes a genuinely large directory from a mount point hiding files underneath a later mount. Run df -h first, then du -x -h on the affected filesystem only.

Good practice is to treat every change as a small experiment with a rollback thought through in advance. Note the current value before you touch it, prefer a dry run or a validation mode where the tool offers one, and keep a second terminal or session open when the change could affect remote access. After the change, verify from a fresh shell rather than the shell that made the change, because cached environment, loaded modules, and already open sessions can hide a mistake. Finish by confirming permissions, ownership, and persistence across the expected restart path.

### Reading output and choosing safely

Document the verification in plain terms that another administrator can audit. State the command, the relevant line of output, and the expected condition. Avoid copying a full screen of output into a ticket when a status field, a counter, or a single log line proves the point. If verification fails, the next step is to narrow the layer again rather than widening the change. Repeated broad changes destroy the evidence you need and are a favourite trap in scenario questions.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

The worked example adds the replacement data disk. Device names here must be matched to the lsblk output on the target host, and the mkfs line is the destructive step that destroys any previous content on that partition.

```bash
lsblk -o NAME,SIZE,TYPE,MOUNTPOINTS
sudo parted /dev/sdb mklabel gpt mkpart primary ext4 0% 100%
sudo mkfs.ext4 -L data /dev/sdb1
sudo mkdir -p /srv/data
sudo mount /dev/sdb1 /srv/data
blkid /dev/sdb1
```

After creating the GPT label and a single partition, mkfs.ext4 writes a filesystem with the label data onto sdb1, and the mkdir creates the mount point before the mount command attaches the filesystem there. The final blkid call prints the UUID that belongs in fstab, because a device name such as sdb1 is not a durable identity. A complete change would then append a UUID based fstab line, run mount -a to prove the file parses, write a test file under /srv/data, and confirm with df -h that /srv/data reports the new filesystem. For the original full disk alert, df -h plus du -x on the root filesystem would have shown which directory consumed the space, and df -i would rule out inode exhaustion. Note the order recorded in the ticket: identify, partition, format, mount, persist, verify. Reordering persist before mount testing is a common cause of a server that fails to boot into the expected state, because a bad fstab entry can drop the system into emergency mode.

## Common pitfalls

- **Formatting by guessed device name.** Always match the lsblk output in the same session before mkfs.
- **Creating the mount point after mounting.** The directory must exist first, and an empty missing directory makes mount fail.
- **Using a device name in fstab.** Use the UUID from blkid so the entry survives device reordering.
- **Editing fstab without testing.** mount -a applies the file safely and exposes syntax errors before reboot.
- **Deleting files to fix an inode full filesystem based on df -h alone.** Check df -i and identify the consuming directory with du -x.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For managing storage: partitions, filesystems, mounting, and fstab, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Partitions and partition tables: Read lsblk first and state disk, partition, and filesystem as three separate objects.
- Filesystem creation with mkfs: Confirm the target with lsblk immediately before any mkfs command.
- Mounting: Prove a mount with mount output, df, and a test file, not by directory existence.
- The /etc/fstab file: Edit fstab with a UUID from blkid, then test with mount -a.
- Capacity versus inodes: Check both df -h and df -i before deleting application data.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
