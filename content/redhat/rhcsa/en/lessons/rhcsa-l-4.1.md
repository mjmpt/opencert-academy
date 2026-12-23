---
id: rhcsa-l-4.1
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-4.1]
lang: en
title: "GPT partition management"
summary: "List, create, and delete partitions on GPT disks with parted and related tools."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/lsblk.8.html
    title: "lsblk manual page (man7.org)"
    checked: 2026-12-11
    expect: ["list block devices", "tree"]
  - url: https://www.redhat.com/en/services/training/ex200-red-hat-certified-system-administrator-rhcsa-exam
    title: "RHCSA exam EX200 (Red Hat)"
    checked: 2026-12-11
    expect: ["performance-based", "configurations must persist after reboot"]
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/managing_file_systems/partition-operations-with-parted
    title: "RHEL 10 GNU Parted partition operations"
    checked: 2026-12-23
    expect:
      - "mkpart"
  - url: https://manpages.ubuntu.com/manpages/noble/man8/parted.8.html
    title: "GNU Parted alignment subcommand"
    checked: 2026-12-23
    expect:
      - "align-check"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Storage Provisioning Ticket: New 200 GiB GPT Data Disk
A fresh 200 GiB virtual disk has been attached to a RHEL 10 application server. You must verify the exact empty block device without touching the OS disk, initialize a **GPT** partition table, carve a 100 GiB named data partition while reserving the remaining 100 GiB for future expansion, ensure the kernel registers the new partition node, and know how to delete a mis-sized partition safely if specs change.
:::

## Enumerating block devices before writing a single byte

Destroying the wrong disk has no undo. Always inspect the full block device tree with **`lsblk`** and confirm both disk size and absence of existing mountpoints before touching `parted` or `gdisk`:

```bash
lsblk -o NAME,SIZE,TYPE,FSTYPE,MOUNTPOINTS
```

- SATA/SCSI/VirtIO disks appear as `/dev/sda`, `/dev/sdb`, `/dev/vdb` (partitions `/dev/sdb1`, `/dev/sdb2`).
- NVMe disks appear as `/dev/nvme0n1` (partitions `/dev/nvme0n1p1`, `/dev/nvme0n1p2`).

### Why RHEL 10 standardizes on GPT over MBR

| Property | Legacy MBR (`msdos`) | Modern GPT (`gpt`) |
|---|---|---|
| Maximum disk size | 2 TiB | Up to 8 ZiB (64-bit LBA) |
| Partition limit | 4 primary (requires extended/logical workaround) | **128 partitions** standard (no extended/logical needed) |
| Redundancy & integrity | Single partition table at sector 0 | **Primary + backup GPT header** with CRC32 checksums + protective MBR |
| Identifiers | Disk signature + partition number | Unique **Partition GUID (`PARTUUID`)** per partition plus filesystem **`UUID`** after `mkfs` |

## Creating, inspecting, and deleting GPT partitions with `parted`

`parted` supports both interactive mode (`sudo parted /dev/sdb`) and repeatable script mode (`-s`). Unlike `fdisk`, **`parted` writes changes immediately to disk** without waiting for a final `w` confirmation command, so verify every device path and partition number before pressing Enter.

```bash
# 1. Inspect the disk first (errors cleanly with "unrecognised disk label" if blank)
sudo parted -s /dev/sdb print

# 2. Initialize a GPT partition table on the verified empty disk
sudo parted -s /dev/sdb mklabel gpt

# 3. Create a 100 GiB named partition starting at 1MiB (optimal 1 MiB sector alignment)
sudo parted -s /dev/sdb mkpart appdata xfs 1MiB 100GiB

# 4. Optional: set a partition flag such as lvm or swap when needed
# sudo parted -s /dev/sdb set 1 lvm on

# 5. Notify the kernel of the updated partition table and verify the device node
sudo partprobe /dev/sdb
sudo udevadm settle
sudo parted -s /dev/sdb print free
lsblk /dev/sdb
```

Note that the filesystem-type argument in `parted mkpart appdata xfs ...` sets only the GPT partition type hint; it does **not** format the filesystem (`mkfs.xfs` / `mkfs.ext4` happens in the next step!).

### Deleting a mis-sized partition safely

If partition 2 was created with the wrong size, confirm it is **unmounted** (`findmnt /dev/sdb2`), print the table to confirm the exact number, remove it, and refresh kernel state:

```bash
sudo parted -s /dev/sdb print
sudo parted -s /dev/sdb rm 2
sudo partprobe /dev/sdb
lsblk /dev/sdb
```

## Tracking three distinct storage identities

| Layer | Example handle | Stability across reboots / hardware changes |
|---|---|---|
| **Kernel device path** | `/dev/sdb1`, `/dev/nvme0n1p1` | **Volatile**: can shift if another disk is added or controller order changes |
| **GPT Partition GUID** | `PARTUUID="a1b2c3..."` | Stable for the partition even before formatting |
| **Filesystem UUID** | `UUID="8f41..."` (from `blkid`) | **Standard persistent handle for `/etc/fstab`** |

Always inspect stable identifiers with `lsblk -f` or `sudo blkid /dev/sdb1` before writing `/etc/fstab` entries.

### Interactive `gdisk` / `fdisk` alternatives and verifying free space

Although `parted -s` excels in repeatable scripts, RHEL 10 also ships `gdisk` and modern GPT-aware `fdisk` (`g` creates a GPT label, `n` adds a partition with `+100G` sizing, `t` sets partition type codes such as Linux LVM `8e00` or Linux swap `8200`, `p` previews changes in memory, and `w` writes the table). Unlike `parted`, `fdisk` and `gdisk` buffer edits until `w` is pressed, allowing you to quit safely with `q` if you spot a mistake. Regardless of tool choice, finish every partitioning task by running `parted -s /dev/sdb print free` alongside `lsblk -o NAME,SIZE,TYPE,PARTUUID /dev/sdb` to confirm alignment, exact partition size, and kernel device visibility.

## Quick reference: essential GPT partition commands

| Task | Command | Proof to check |
|---|---|---|
| Enumerate disks & mounts | `lsblk -o NAME,SIZE,TYPE,FSTYPE,MOUNTPOINTS` | Confirm target disk has zero mounts |
| Print GPT table + free gaps | `parted -s /dev/sdb print free` | Partition numbers, start/end, free space |
| Create GPT label | `parted -s /dev/sdb mklabel gpt` | `Partition Table: gpt` |
| Add aligned partition | `parted -s /dev/sdb mkpart name xfs 1MiB 100GiB` | New partition listed & `/dev/sdb1` present |
| Refresh kernel table | `partprobe /dev/sdb` + `udevadm settle` | `lsblk /dev/sdb` shows new node |
| Delete partition N | `parted -s /dev/sdb rm N` | Partition N removed from `print` |

## Check the alignment and partition table before formatting

Red Hat's RHEL 10 partition guide uses GNU Parted to create the table and explicitly distinguishes writing a new table from creating a filesystem. Use `print free` after creation to compare the partition boundaries with the requested geometry. A start at 1 MiB and an end at 100 GiB are boundary positions. Their difference, rather than the absolute end value, is the partition size. Specify exact IEC units when the task depends on geometry, and verify the resulting size in `lsblk` after the kernel finishes reading the partition table.

```console
$ sudo parted -s /dev/sdb unit MiB print free
$ sudo parted -s /dev/sdb align-check optimal 1
```

The two inspection commands assume the reviewed lab device and partition number. If the alignment check does not succeed, read the device's reported topology and the desired boundary plan. A partition outside best alignment may remain usable, but extending or migrating actual data starts with backing up the current state and reviewing the filesystem geometry. Do not write a second partition table just to correct an unexpected output field.

After `partprobe`, check whether the expected child node and its parent appear in `lsblk`. `udevadm settle` waits for queued udev processing and is appropriate after the kernel has been asked to re-read the table. On a device in use, the kernel may defer or refuse a partition table reread. In that case, stop and check where it is mounted or whether an LVM or device-mapper layer references it. The disk and partition identifiers in the change record provide an independent check before any formatting step. If a volume still needs rollback coverage, preserve its original partition information and verify the backup before deleting any old partition.

:::predict Predict before checking: you run `parted -s /dev/sdb mkpart logs xfs 100GiB 120GiB`, see exit code `0`, and immediately run `mount /dev/sdb2 /mnt/logs`. Why does `mount` fail with `wrong fs type` or `bad superblock`?
`parted mkpart` creates the GPT partition boundary and sets the partition type metadata hint only; it **never writes an XFS filesystem**. You must run `mkfs.xfs /dev/sdb2` before mounting `/dev/sdb2`.
:::

:::warning Common GPT partitioning mistakes
- **Running `parted mklabel gpt` on a disk that already holds data**: `parted` applies writes immediately with no undo prompt; always prove the disk is blank via `lsblk` first.
- **Starting partition 1 at `0` instead of `1MiB`**: triggers alignment warnings and degraded SSD/SAN IO; start at `1MiB` (or `2048s`).
- **Forgetting `partprobe` / `udevadm settle`**: `/dev/sdb1` may not appear immediately for `mkfs` or `pvcreate` until the kernel reloads the partition table.
- **Assuming `parted` numbers stay static after deleting partition 1**: always re-run `parted -s /dev/sdb print` before issuing a second `rm` or `mkfs`.
:::

:::exam-lens EX200 objective rhc-4.1 GPT partitioning checklist
- Enumerate block devices safely (`lsblk`, `blkid`) before making table edits.
- Initialize GPT tables (`parted mklabel gpt`), create aligned partitions (`mkpart`), set flags (`lvm`, `swap`), delete partitions (`rm`), and refresh kernel nodes (`partprobe`, `udevadm settle`).
- Distinguish volatile `/dev/sdXN` device paths from persistent `PARTUUID` and filesystem `UUID` identifiers.
:::
