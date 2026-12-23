---
id: lfcs-l-018
exam: lfcs
objective_ids:
- lfcs-storage-2
lang: en
title: Inspect and manage Linux virtual filesystems and mounts
summary: Use the VFS view of files and mounts to diagnose overmounts, inspect pseudo-filesystems, and make an approved
  mount persistent.
origin: ai-draft
sources:
- url: https://docs.kernel.org/filesystems/vfs.html
  title: Overview of the Linux Virtual File System (Linux kernel documentation)
  checked: '2026-12-13'
  expect:
  - Registering and Mounting a Filesystem
  - The Superblock Object
- url: https://www.man7.org/linux/man-pages/man8/findmnt.8.html
  title: findmnt(8), util-linux manual page
  checked: '2026-12-13'
  expect:
  - findmnt will list all mounted filesystems or search for a filesystem
  - /proc/self/mountinfo
- url: https://man7.org/linux/man-pages/man8/findmnt.8.html#OPTIONS
  title: "util-linux findmnt target and mountpoint options"
  checked: '2026-12-23'
  expect:
  - "when checks of path elements are unwanted"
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

:::brief Files seem to vanish beneath a mount
A software team reports that files vanished from `/srv/releases` after a maintenance window. The directory exists and permissions look correct, but the expected data is not visible. The system administrator suspects that a filesystem was mounted over the directory or that the intended mount did not survive reboot.
:::

## VFS, mount namespaces and mount tables

### The virtual filesystem view

Linux presents files through a common pathname interface. The Virtual Filesystem (VFS) connects system calls such as opening, reading, and changing attributes to the filesystem that implements the object. A path such as `/srv/releases/build-42.tar` is resolved through directory entries and mounted filesystems. The visible object depends on the active mount tree, not only on files stored in the root filesystem.

A mount attaches a filesystem to a directory called a mount point. After mounting, path traversal below that directory reaches the mounted filesystem. Files that existed in the underlying directory are hidden while the mount is active, but are not removed by the mount operation. This explains a common incident: the expected directory appears empty because another filesystem is mounted over it. Unmounting reveals the underlying contents, so confirm the source and mount state before unmounting anything in production.

Linux also exposes virtual or pseudo-filesystems that provide kernel or process views rather than ordinary persistent files. `/proc` provides process and kernel information through procfs. `/sys` exposes device and kernel object information through sysfs. `/dev` contains device nodes and related runtime-managed entries. `tmpfs` stores files in virtual memory and may use swap under system memory pressure; it is not a disk-backed permanent archive. These paths are operational interfaces, and writes to some entries can change running system behavior.

### Mount tables and namespaces

`/etc/fstab` describes filesystems and mount settings intended for system startup or administration. It is configuration, not proof that a filesystem is mounted now. The kernel's current mount table records active mounts. `findmnt` can inspect configured entries or the current mount tree, including information exposed through `/proc/self/mountinfo`. Use `findmnt --target PATH` to identify the filesystem covering a path and `findmnt --fstab` to inspect configuration separately.

Mount namespaces can give processes different mount trees. A container or service may therefore see a different mount arrangement from an administrator's shell. When a host view does not explain an application's report, inspect the process context or namespace rather than assuming a single global view. The VFS resolves each process's paths in its mount namespace.

Bind mounts attach an existing directory tree at another location. They do not create a second copy of the data. A bind mount can make the same content visible in two places, and its mount options and visibility should be reviewed in the context of the service. Recursive bind operations can include submounts, so be precise about whether child mounts should also appear.

| Mechanism | What it exposes | Persistence and common use |
|---|---|---|
| Disk filesystem mount | Files stored on a block device or remote source | Persistent when configured and available |
| procfs at `/proc` | Process and selected kernel interfaces | Runtime kernel view, normally mounted during boot |
| sysfs at `/sys` | Kernel device and object model | Runtime kernel view, normally mounted during boot |
| tmpfs | Files held in virtual memory, with possible swap use | Temporary runtime data, not a backup target |
| Bind mount | Existing directory tree at another path | Reuses the same underlying files |

### Safe persistence

A persistent mount normally requires a valid source, filesystem type, target directory, and options in `/etc/fstab` or an equivalent system configuration mechanism. Prefer a filesystem UUID or label when stable device naming matters. Confirm the identifier with tools such as `blkid` and `lsblk -f`; do not assume `/dev/sdX` ordering will remain fixed. Options affect availability and security. For example, a mount may be read-only or may restrict execution, device files, or set-user-ID behavior. Select options according to the workload and filesystem support.

A bad boot-time mount entry can delay or disrupt startup depending on system configuration. Validate edits before reboot. `findmnt --verify --verbose` checks fstab syntax and sources, while a controlled mount attempt can reveal operational failures. Keep a recovery path for remote systems, and coordinate changes that could affect critical service directories.

## Compare the effective filesystem with fstab

For the missing release files, begin with a read-only investigation. Check the active mount covering the path, the configured entry, and the directory's parent chain:

```sh
findmnt --target /srv/releases
findmnt --fstab --target /srv/releases
findmnt --target /srv
lsblk -f
```

If `findmnt --target /srv/releases` names an unexpected source, record it and compare it with the change ticket. Do not immediately unmount: the unexpected mount may contain current production files. If the command reports the root filesystem instead, then the intended filesystem may not be mounted. Inspect the fstab entry, source UUID, filesystem type, kernel log, and service dependencies.

Suppose the intended filesystem is an ext4 volume with UUID `7c91...` and should mount at `/srv/releases`. Verify that the UUID resolves to the expected device and that the mount point exists. A representative fstab line might be:

```fstab
UUID=7c91...  /srv/releases  ext4  defaults  0  2
```

Use the actual full UUID from the system. The example's pass fields and options must be reviewed for the distribution and the filesystem's recovery policy. Do not paste the abbreviated sample as a literal configuration value. After an approved edit, validate the table and try mounting the target during an appropriate change window:

```sh
findmnt --verify --verbose
mount /srv/releases
findmnt --target /srv/releases
```

If the mount reports that the target is busy or already mounted, inspect the current mount tree instead of forcing an operation. If it reports a missing source, resolve the UUID and compare device inventory. After mounting, check that expected files are visible and that service ownership and permissions remain correct. Run a service health check and retain a way to restore the prior fstab file if validation fails.

For an intentional temporary filesystem, state the purpose and lifecycle clearly. A tmpfs mount can hold transient cache or runtime data, but its contents are not a durable copy after unmount or reboot. Capacity planning should account for memory pressure and the service's write pattern. Likewise, a bind mount can provide a service-specific path to shared content, but changes through either path affect the same underlying files. These choices must not be mistaken for independent backups or copies.

A clean diagnosis separates three questions: what is configured, what is mounted now, and what the process can see. `findmnt --fstab` addresses configuration. Current mount output describes the active tree for the caller. A service running in another mount namespace may require process-context inspection. Recording these three observations makes the incident reproducible and helps prevent an emergency workaround from becoming unexplained startup behavior.

The util-linux manual explains the difference between `findmnt --target` and `findmnt --mountpoint`. The first can walk up the path to report the containing filesystem. The second matches the exact mountpoint. If `/srv/releases` currently belongs to the root filesystem and has no separate mount, the exact match is empty. This distinction prevents a healthy parent filesystem from masking an absent release mount.

```console
$ findmnt --mountpoint /srv/releases --output TARGET,SOURCE,FSTYPE,OPTIONS
```

```oca-lab
{
  "id": "lfcs-018-release-mount",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Check the exact release mountpoint",
  "prompt": "Read-only terminal simulation after the intended data filesystem is mounted.",
  "promptText": "[learner@release-mount ~]$",
  "hostTitle": "learner@release-mount:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation after the intended data filesystem is mounted.",
  "tasks": [
    {
      "id": "mountpoint",
      "prompt": "Show the exact release mountpoint with target, source, type and options.",
      "hint": "Use the findmnt example above.",
      "accept": [
        "^findmnt\\s+\\-\\-mountpoint\\s+/srv/releases\\s+\\-\\-output\\s+TARGET,SOURCE,FSTYPE,OPTIONS$"
      ]
    }
  ],
  "commands": {
    "findmnt --mountpoint /srv/releases --output TARGET,SOURCE,FSTYPE,OPTIONS": "TARGET        SOURCE    FSTYPE OPTIONS\n/srv/releases /dev/vdb1 ext4   rw,relatime"
  }
}
```

## Hidden files and namespace assumptions

- **Assuming an empty mount point means data was deleted.** A mounted filesystem can hide underlying directory contents.
- **Treating `/etc/fstab` as the active mount list.** Compare configured entries with current mount state.
- **Using unstable device names in persistent configuration.** Resolve and validate UUIDs or labels where appropriate.
- **Assuming every process sees the host mount tree.** Consider mount namespaces for containers and isolated services.
- **Storing recovery data in tmpfs.** It is temporary runtime storage, not durable archival storage.
- **Unmounting an unfamiliar source during an incident.** Identify its owner and workload before changing the mount tree.

:::exam-lens Target lookup versus exact mountpoint
- Distinguish persistent filesystems from procfs, sysfs, tmpfs, and bind mounts.
- Compare configured mounts with active mounts using appropriate inspection commands.
- Explain why mounting over a directory hides existing underlying files.
- Diagnose path visibility with mount namespaces in mind.
:::

## Record the active source and target

- The VFS gives applications a common path interface over different filesystem implementations.
- A mount changes which filesystem a process sees below a mount point.
- procfs and sysfs provide runtime kernel views; tmpfs is temporary storage.
- `findmnt` can inspect active mounts and fstab configuration independently.
- Validate persistent mount changes and verify the resulting path view before returning a service.
