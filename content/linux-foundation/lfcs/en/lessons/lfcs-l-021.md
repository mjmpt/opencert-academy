---
id: lfcs-l-021
exam: lfcs
objective_ids:
- lfcs-storage-5
lang: en
title: Build and activate swap safely
summary: Prepare a swap file, activate it, and make the configuration persistent.
origin: ai-draft
sources:
- url: https://man7.org/linux/man-pages/man8/mkswap.8.html
  title: mkswap(8) (Linux man-pages)
  checked: '2026-12-13'
  expect:
  - sets up a Linux swap area
  - After creating the swap area
- url: https://man7.org/linux/man-pages/man8/swapon.8.html
  title: swapon(8) (Linux man-pages)
  checked: '2026-12-13'
  expect:
  - "swapon is used to specify devices"
  - "All devices marked as \"swap\" in /etc/fstab"
- url: https://man7.org/linux/man-pages/man5/fstab.5.html
  title: fstab(5) (Linux man-pages)
  checked: '2026-12-13'
  expect:
  - The file fstab contains descriptive information
  - An entry swap denotes a file or partition
- url: https://man7.org/linux/man-pages/man8/swapon.8.html#NOTES
  title: "util-linux swapfile restrictions"
  checked: '2026-12-23'
  expect:
  - "files will be rejected by swapon"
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

:::brief Add limited swap capacity to an accounting host
A small accounting server reports memory pressure during its month-end export. The team has approved a dedicated 2 GiB swap file on the root filesystem as temporary capacity while it schedules a RAM upgrade. You must initialize the file, activate it without rebooting, and ensure the next boot uses the same file.
:::

## Swap areas, activation and priorities

### Swap purpose and boundaries

Linux swap provides disk-backed space for memory pages that the kernel can move out of physical memory. It can help a system tolerate transient pressure, but disk is much slower than RAM. It does not repair a memory leak or make an undersized host perform like a larger one. Monitor memory and swap activity after enabling it, then address the workload causing sustained pressure.

Capacity planning should include the expected workload and the consequences of exhausting memory. Swap can provide a buffer for short peaks, but it does not guarantee that the kernel can preserve every process under severe pressure. Review kernel and service logs alongside memory graphs. A rising swap-in and swap-out rate can indicate that the host is thrashing, where storage traffic competes with application I/O. Arrange additional memory or reduce the workload instead of treating a larger swap allocation as a permanent remedy.

Swap can be provided by a block device or a file. A partition is managed as a dedicated device; a file can be easier to provision when the filesystem and kernel support it. The exact support and operational constraints can vary with filesystem and distribution. The procedure here uses a file on a conventional local filesystem and verifies the result before changing boot configuration.

### Initialization and activation are separate

`mkswap` writes swap-area metadata. It does not turn the area on. `swapon` activates a prepared file or device for paging. `swapon --show` reports active areas, while `/proc/swaps` provides another view. `swapoff` disables an area, but disabling an area with pages in use may require memory to absorb those pages. Check available memory before attempting removal on a busy server.

Before provisioning, check filesystem free space and the system change record. Use a uniquely named file so it cannot be confused with application data. A file created with a broad umask may briefly be readable by other users, so create it with restrictive ownership and mode from the start. If a command fails halfway through, inspect the file size and metadata before retrying. The intended size, actual allocated space, and available filesystem capacity should agree.

The initialization step is destructive to the target file's contents. Confirm the path, size, owner and permissions before running it. Do not point `mkswap` at a filesystem containing data that must be preserved. On a partition, independently verify its identity with tools such as `lsblk` and `blkid`; a mistaken device path can destroy important metadata.

### Persistence and identity

An `/etc/fstab` entry tells system startup tools which swap areas should be enabled. Use a stable identifier when available. Device names such as `/dev/sdb2` can change with hardware discovery order. A swap file can instead be named by its absolute path. In the fstab fields, the mount target is `none` and the type is `swap`; the remaining fields follow the standard format.

Keep one authoritative fstab record for each swap area. Duplicate records can obscure the expected behavior during troubleshooting even when already active devices are silently skipped. A controlled test can compare the configured source with the device shown in `swapon --show`; labels and UUIDs can also be inspected with `blkid`. After the change, retain the command output in the maintenance record so the next operator knows which area was enabled.

`swapon -a` activates eligible swap entries from fstab. Entries marked `noauto` are excluded from that bulk activation. On a systemd host, reload the manager after editing fstab so generated units reflect the change. A successful edit alone does not prove that the configured swap is active. Validate both the running state and the persistent record.

### Priorities and multiple areas

Linux can use more than one swap area. The `pri=` option in fstab or a priority argument to `swapon` sets relative preference. Higher numeric priorities are preferred over lower ones. If no priority is configured, the kernel assigns negative priorities. Do not add a priority policy without a reason: first establish that multiple areas are needed and understand their backing devices and failure domains.

| Choice | Operational use | Main consideration |
|---|---|---|
| Swap file | Add capacity without repartitioning | Confirm filesystem support and protect the file |
| Swap partition | Dedicated block area | Verify device identity before initialization |
| Temporary activation | Immediate test or incident response | Lost after reboot unless configured persistently |
| fstab entry | Repeat activation at boot | Validate syntax and test with `swapon -a` |

## Check the backing file and running swap

The administrator first checks that the proposed filesystem has room and that the path is not already in use. Commands below use a dedicated path and a 2 GiB size. They require root privileges. The `fallocate` method is commonly supported on suitable filesystems, but confirm local filesystem requirements before using it.

```sh
install -o root -g root -m 0600 /dev/null /var/swap-accounting
fallocate -l 2G /var/swap-accounting
chmod 0600 /var/swap-accounting
mkswap /var/swap-accounting
swapon /var/swap-accounting
swapon --show
```

The restrictive mode prevents ordinary users from reading or modifying the backing file. The output should identify the intended path and a swap type. Check `free -h` or the system's monitoring agent as a second operational view. If the file was already active or the initialization fails, stop and investigate rather than repeating commands against an uncertain target.

To persist it, add one record to `/etc/fstab` after checking for an existing entry:

```fstab
/var/swap-accounting none swap defaults 0 0
```

On systemd systems, reload generated configuration and test the entry:

```sh
systemctl daemon-reload
swapon -a
swapon --show
```

If activation reports an error, inspect the exact path and fstab fields, then consult the system journal. Do not reboot merely to test an unverified entry. A controlled maintenance window can validate boot behavior after the entry works at runtime.

To remove the temporary capacity later, first determine whether the swap area is in use. Disable it, remove the fstab record, reload systemd configuration, and delete the backing file only after confirming the record is gone. The ordering avoids a later startup failure caused by a stale reference.

The util-linux `swapon` manual notes that swap files containing holes are rejected. Some filesystems may interpret preallocated files as containing holes. On copy-on-write storage, use the filesystem-specific swapfile procedure or an approved swap device. Check the target filesystem type before choosing the method; a restrictive mode on the file solves a separate permissions problem. Specify the report columns when collecting evidence for the change.

```console
$ swapon --show=NAME,TYPE,SIZE,USED,PRIO
```

## Backing file layout and memory pressure

- **Treating `mkswap` as activation.** It only prepares metadata; run `swapon` and verify active state.
- **Writing over the wrong target.** Confirm the exact file or block device before initialization.
- **Using permissive file access.** Set root ownership and restrictive permissions before activation.
- **Relying only on runtime activation.** Add and test the persistent fstab entry when reboot persistence is required.
- **Assuming more swap fixes sustained pressure.** Check workload memory use and storage latency as well.
- **Removing active swap blindly.** Check current use and available RAM before `swapoff`.

:::exam-lens Initialize, activate and persist swap
- Distinguish swap-area initialization from runtime activation.
- Configure a persistent swap entry using the correct fstab fields.
- Verify active swap with system tools after changing configuration.
- Assess risk before disabling an area that may contain active pages.
:::

## Verify the active swap entry

- Swap can be backed by a file or block device.
- `mkswap` prepares an area, and `swapon` activates it.
- `/etc/fstab` can make swap available at boot.
- Stable paths, permissions and verification reduce operational mistakes.
- Sustained swap use calls for workload diagnosis, not only added capacity.
