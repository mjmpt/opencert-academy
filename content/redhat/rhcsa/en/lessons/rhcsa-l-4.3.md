---
id: rhcsa-l-4.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-4.3]
lang: en
title: "Mounting at boot by UUID or label, and swap"
summary: "Configure systems to mount file systems at boot by universally unique ID or label, and add partitions and logical volumes as swap."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man5/fstab.5.html
    title: "fstab manual page (man7.org)"
    checked: 2026-12-11
    expect: ["mount"]
  - url: https://man7.org/linux/man-pages/man8/mount.8.html
    title: "mount manual page (man7.org)"
    checked: 2026-12-11
    expect: ["mount point", "file system"]
  - url: https://man7.org/linux/man-pages/man8/findmnt.8.html
    title: "util-linux fstab and exact mount validation"
    checked: 2026-12-23
    expect:
      - "parsability and usability"
  - url: https://man7.org/linux/man-pages/man8/swapon.8.html
    title: "util-linux swap activation and report fields"
    checked: 2026-12-23
    expect:
      - "--show"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Boot Persistence Ticket: UUID Mounts & Persistent Swap LV
After a storage controller swap, a RHEL 10 server failed to mount `/dbdata` because `/etc/fstab` referenced `/dev/sdb1`, which shifted to `/dev/sdc1`. Meanwhile, a memory sizing audit requires adding a 2 GiB swap logical volume (`/dev/vgdata/lvswap`) that stays active across reboots. You must migrate persistent mounts to **`UUID=`** or **`LABEL=`**, validate `/etc/fstab` before rebooting, and initialize, activate, and persist swap cleanly.
:::

## Anatomy of `/etc/fstab` and stable filesystem identifiers

Each non-comment line in `/etc/fstab` contains six whitespace-separated fields:

```text
UUID=7c41f908-8c2e-4f10-91a3-2041f87a9012  /dbdata  xfs   defaults        0 0
LABEL=BACKUP01                             /backup  ext4  defaults,nofail 0 2
UUID=4e20b112-1c8a-4d55-a771-9012ab45ef01  none     swap  defaults        0 0
```

| Field | Meaning | Best practice on RHEL 10 |
|---|---|---|
| 1. Device | `UUID=<id>`, `LABEL=<name>`, or `/dev/mapper/vg-lv` | Prefer **`UUID=`** (from `blkid` or `lsblk -f`); never rely on `/dev/sdXN` |
| 2. Mount point | Existing directory path (or `none` for swap) | Create directory (`mkdir -p`) **before** mounting |
| 3. FS type | `xfs`, `ext4`, `vfat`, `nfs`, `swap` | Match exact formatted type |
| 4. Options | Comma-separated mount flags (`defaults`, `nofail`, `ro`, `noexec`, `_netdev`) | Add `nofail` only for optional/removable mounts; use `_netdev` for network mounts |
| 5. Dump | Legacy backup utility flag (`0`) | Keep `0` |
| 6. Pass (fsck) | Boot `fsck` order (`0` disabled/XFS/swap, `1` root ext4, `2` other ext4) | `0` for XFS and swap; `2` for secondary ext4 |

### Updating systemd after editing `/etc/fstab`

On RHEL 10, `systemd-fstab-generator` translates `/etc/fstab` into dynamic `.mount` units at boot. Whenever you edit `/etc/fstab`, always run **`sudo systemctl daemon-reload`**, validate syntax with **`sudo findmnt --verify`**, and test the specific mount required by the change before rebooting. A broad mount operation can affect unrelated entries.

## Creating, activating, and persisting swap space

Swap can be backed by a GPT partition (type code `swap` / `8200`), a logical volume (`/dev/vgdata/lvswap`), or a swap file. Completing swap on EX200 always takes three explicit steps:

1. **Format**: `sudo mkswap /dev/vgdata/lvswap` (writes swap signature and prints its `UUID=`).
2. **Persist in `/etc/fstab`**: add `UUID=<swap-uuid> none swap defaults 0 0` (or `sw` / `pri=10` options), then `sudo systemctl daemon-reload`.
3. **Activate & verify**: `sudo swapon -a` (tests the exact `/etc/fstab` entry!) followed by `swapon --show` and `free -h`.

## Hands-on RHEL 10 SSH lab: UUID lookup, `fstab` check, and swap

Retrieve the UUID, practice formatting the designated swap LV, and verify the illustrative fstab in this simulated console. The real activation check is shown separately.

```oca-lab
{
  "id": "rhcsa-l-4-3-fstab-swap-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Inspect UUIDs, Format Swap & Verify fstab",
  "prompt": "Complete the three boot-mount and swap tasks below (try 'cat /etc/fstab' first to inspect current entries).",
  "trademark": "Simulated Red Hat Enterprise Linux terminal. Red Hat and Red Hat Enterprise Linux are trademarks of Red Hat, Inc. OpenCert Academy is independent.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 simulation",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "welcome": "RHEL 10 simulation. Complete the three boot-mount and swap tasks below (try 'cat /etc/fstab' first to inspect current entries).",
  "files": {
    "/etc/fstab": "UUID=11a2b3c4-0001-4000-8000-000000000001 /       xfs  defaults 0 0\nUUID=7c41f908-8c2e-4f10-91a3-2041f87a9012 /dbdata xfs  defaults 0 0\n"
  },
  "commands": {
    "blkid": "/dev/mapper/vgdata-lvdb: UUID=\"7c41f908-8c2e-4f10-91a3-2041f87a9012\" TYPE=\"xfs\"\n/dev/mapper/vgdata-lvswap: UUID=\"4e20b112-1c8a-4d55-a771-9012ab45ef01\" TYPE=\"swap\"",
    "lsblk": "NAME            FSTYPE UUID\nvgdata-lvdb     xfs    7c41f908-8c2e-4f10-91a3-2041f87a9012\nvgdata-lvswap   swap   4e20b112-1c8a-4d55-a771-9012ab45ef01",
    "mkswap": "Setting up swapspace version 1, size = 2 GiB (2147479552 bytes)\nno label, UUID=4e20b112-1c8a-4d55-a771-9012ab45ef01",
    "swapon": "NAME      TYPE      SIZE USED PRIO\n/dev/dm-2 partition   2G   0B   -2",
    "findmnt": "Success, no errors or warnings detected",
    "mount": "All /etc/fstab filesystems mounted cleanly.",
    "blkid /dev/vgdata/lvdb": "/dev/mapper/vgdata-lvdb: UUID=\"7c41f908-8c2e-4f10-91a3-2041f87a9012\" TYPE=\"xfs\"",
    "blkid /dev/mapper/vgdata-lvdb": "/dev/mapper/vgdata-lvdb: UUID=\"7c41f908-8c2e-4f10-91a3-2041f87a9012\" TYPE=\"xfs\"",
    "mkswap /dev/vgdata/lvswap": "Setting up swapspace version 1, size = 2 GiB (2147479552 bytes)\nno label, UUID=4e20b112-1c8a-4d55-a771-9012ab45ef01",
    "findmnt --verify": "Success, no errors or warnings detected",
    "findmnt --verify --verbose": "Success, no errors or warnings detected",
    "findmnt --verbose --verify": "Success, no errors or warnings detected",
    "sudo blkid": "/dev/mapper/vgdata-lvdb: UUID=\"7c41f908-8c2e-4f10-91a3-2041f87a9012\" TYPE=\"xfs\"\n/dev/mapper/vgdata-lvswap: UUID=\"4e20b112-1c8a-4d55-a771-9012ab45ef01\" TYPE=\"swap\"",
    "sudo lsblk": "NAME            FSTYPE UUID\nvgdata-lvdb     xfs    7c41f908-8c2e-4f10-91a3-2041f87a9012\nvgdata-lvswap   swap   4e20b112-1c8a-4d55-a771-9012ab45ef01",
    "sudo mkswap": "Setting up swapspace version 1, size = 2 GiB (2147479552 bytes)\nno label, UUID=4e20b112-1c8a-4d55-a771-9012ab45ef01",
    "sudo swapon": "NAME      TYPE      SIZE USED PRIO\n/dev/dm-2 partition   2G   0B   -2",
    "sudo findmnt": "Success, no errors or warnings detected",
    "sudo mount": "All /etc/fstab filesystems mounted cleanly.",
    "sudo blkid /dev/vgdata/lvdb": "/dev/mapper/vgdata-lvdb: UUID=\"7c41f908-8c2e-4f10-91a3-2041f87a9012\" TYPE=\"xfs\"",
    "sudo blkid /dev/mapper/vgdata-lvdb": "/dev/mapper/vgdata-lvdb: UUID=\"7c41f908-8c2e-4f10-91a3-2041f87a9012\" TYPE=\"xfs\"",
    "sudo mkswap /dev/vgdata/lvswap": "Setting up swapspace version 1, size = 2 GiB (2147479552 bytes)\nno label, UUID=4e20b112-1c8a-4d55-a771-9012ab45ef01",
    "sudo findmnt --verify": "Success, no errors or warnings detected",
    "sudo findmnt --verify --verbose": "Success, no errors or warnings detected",
    "sudo findmnt --verbose --verify": "Success, no errors or warnings detected"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Display block device UUIDs and filesystem types for /dev/vgdata/lvdb using blkid.",
      "hint": "Try: sudo blkid /dev/vgdata/lvdb",
      "accept": [
        "^(?:sudo\\s+)?blkid\\s+/dev/vgdata/lvdb$",
        "^(?:sudo\\s+)?blkid$",
        "^(?:sudo\\s+)?blkid\\s+/dev/mapper/vgdata\\-lvdb$"
      ],
      "success": "Retrieved persistent UUID 7c41f908-8c2e-4f10-91a3-2041f87a9012 for /dev/vgdata/lvdb.",
      "diagnostics": [
        {
          "match": "^(sudo\\s+)?df",
          "why": "df does not display filesystem UUIDs. Use blkid (or lsblk -f)."
        }
      ]
    },
    {
      "id": "t2",
      "prompt": "Format /dev/vgdata/lvswap as Linux swap space.",
      "hint": "Try: sudo mkswap /dev/vgdata/lvswap",
      "accept": [
        "^(?:sudo\\s+)?mkswap\\s+/dev/vgdata/lvswap$",
        "^(?:sudo\\s+)?mkswap\\s+-L\\s+[A-Za-z0-9_-]+\\s+/dev/vgdata/lvswap$"
      ],
      "success": "Formatted /dev/vgdata/lvswap as swap space and generated UUID=4e20b112-1c8a-4d55-a771-9012ab45ef01.",
      "diagnostics": [
        {
          "match": "mkfs\\.swap",
          "why": "Swap uses the dedicated mkswap command, not mkfs.swap."
        }
      ]
    },
    {
      "id": "t3",
      "prompt": "Validate /etc/fstab syntax and targets without rebooting using findmnt --verify.",
      "hint": "Try: sudo findmnt --verify",
      "accept": [
        "^(?:sudo\\s+)?findmnt\\s+\\-\\-verify$",
        "^(?:sudo\\s+)?findmnt\\s+\\-\\-verify\\s+\\-\\-verbose$",
        "^(?:sudo\\s+)?findmnt\\s+\\-\\-verbose\\s+\\-\\-verify$"
      ],
      "success": "findmnt --verify confirmed /etc/fstab is free of syntax or target errors.",
      "diagnostics": [
        {
          "match": "^(sudo\\s+)?mount\\s+-a$",
          "why": "mount -a tests mounting, but run 'sudo findmnt --verify' first to catch subtle fstab warnings and syntax issues."
        }
      ]
    }
  ]
}
```

## Proving persistent mounts and swap cleanly

```bash
# Append swap entry using its UUID from mkswap/blkid, reload systemd, and test everything
sudo systemctl daemon-reload
sudo findmnt --verify
sudo mount -a
sudo swapon -a
findmnt /dbdata
swapon --show
free -h
```

Note on filesystem **labels**: you can assign or rename human-friendly labels (`mkfs.xfs -L DATA01`, `xfs_admin -L DATA01 /dev/dev` while unmounted, `e2label /dev/dev DATA01`, or `mkswap -L SWAP01 /dev/dev`) and mount via `LABEL=DATA01` in `/etc/fstab` whenever an EX200 prompt specifically requests mounting by label.

## Validate the saved entry separately from the active state

The util-linux findmnt manual documents verifying a specific mount table with `--verify` and `--tab-file`. Before committing a persistent change, prepare a protected candidate table and inspect it against the real devices on the intended RHEL host. Compare the whole file for unexpected changes as well as verifying the new entry. A label can exist on more than one filesystem after copying a volume. Discover all matches for the chosen identifier before accepting it as unique for the database mount.

```console
$ sudo findmnt --verify --verbose --tab-file /path/to/fstab.candidate
$ findmnt --mountpoint /dbdata --output TARGET,SOURCE,FSTYPE,OPTIONS
$ swapon --show=NAME,TYPE,SIZE,USED,PRIO
```

The first command checks the proposed table. The other two inspect what is live. A runtime mount can be correct even when a persistent entry is absent, and a valid table can exist without any active mount. The database directory might already hold files on its parent filesystem because an application previously started without the intended volume. Inspect existing files under a controlled outage before covering them with the new mount. Restart dependent services only after confirming the exact filesystem is attached.

For swap, `mkswap` writes a swap signature and produces a UUID. The device and filesystem arrangement must be understood before running it because writing that signature to an in-use or wrong volume can destroy data. In the simulated lab the path is a prepared 2 GiB LV. On the host, identify and check the new LV before initialization and use the exact UUID or stable path in fstab. Verify activation by matching the report to the expected size and backing device. An active swap area is a capacity reserve, so a zero used field is still a valid activated configuration.

The swap report also shows priority. With multiple areas, a higher numeric priority is used first; choose a priority only when required by the workload design. Record existing areas and avoid turning them off in order to test the new one. Deactivating swap can require memory to absorb pages currently stored there. A controlled reboot is the acceptance test for the requested persistence once the candidate has passed verification and the live values are recorded. After reboot, use the same commands and compare the UUID or source, type and effective options with the ticket.

Check the operating requirement for every mount option you add. An optional removable backup path can use a policy such as `nofail`, while a required database filesystem needs a correctly wired mount prerequisite. If the mount fails but its directory is accessible, an application could still write to the root filesystem. Test required dependencies separately from whether the system reaches its startup target.

:::predict Predict before checking: you format `/dev/vgdata/lvswap` with `mkswap`, activate it with `swapon /dev/vgdata/lvswap`, and confirm `swapon --show` displays 2 GiB of swap. After rebooting, `swapon --show` is empty. Why?
`swapon /dev/vgdata/lvswap` activates swap for the **current boot only**. Swap survives reboot only when an entry (`UUID=<uuid> none swap defaults 0 0`) is written to `/etc/fstab` (and tested with `swapon -a` after `swapoff`).
:::

:::warning Common `/etc/fstab` and swap pitfalls
- **Rebooting without running `findmnt --verify` and `mount -a`**: a single typo in `/etc/fstab` halts boot in `emergency.target`.
- **Forgetting `systemctl daemon-reload` after editing `/etc/fstab`**: systemd keeps using the previous generated `.mount` units until reloaded.
- **Using `/dev/sdb1` instead of `UUID=` or `LABEL=`**: disk enumeration can change across reboots or hypervisor changes.
- **Forgetting to create the mountpoint directory first**: `mount -a` fails if `/dbdata` does not exist on disk.
- **Formatting a swap partition with `mkfs.xfs` instead of `mkswap`**: swap has its own header created strictly by `mkswap`.
:::

:::exam-lens EX200 objective rhc-4.3 boot mounts & swap checklist
- Configure persistent `/etc/fstab` entries by **`UUID=`** or **`LABEL=`** (retrieved with `blkid` / `lsblk -f`), run `systemctl daemon-reload`, and validate with `findmnt --verify` + `mount -a` + reboot.
- Format (`mkswap`), persist (`/etc/fstab` type `swap`), activate (`swapon -a`), and verify (`swapon --show`, `free -h`) swap partitions and logical volumes.
- Choose mount options deliberately (`defaults`, `nofail`, `_netdev`, `ro`).
:::
