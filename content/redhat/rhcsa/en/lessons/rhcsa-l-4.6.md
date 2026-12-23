---
id: rhcsa-l-4.6
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-4.6]
lang: en
title: "Extending logical volumes and diagnosing permission problems"
summary: "Extend existing logical volumes non-destructively and diagnose and correct file permission problems."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/lvm.8.html
    title: "lvm manual page (man7.org)"
    checked: 2026-12-11
    expect: ["logical volume", "volume group"]
  - url: https://man7.org/linux/man-pages/man1/chmod.1.html
    title: "chmod manual page (man7.org)"
    checked: 2026-12-11
    expect: ["permissions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Dual Production Incident: Full Data LV & Broken Service Account Path
Two urgent tickets land during the morning batch run on a RHEL 10 application host. First, `/data` (mounted on `/dev/vgdata/lvdata`) hit 98% utilization while `vgdata` still has unallocated free extents. Second, after weekend maintenance, `appuser` cannot list or read `/srv/app/conf/settings.ini` even though the file itself is mode `0640` owned by `root:appgroup`. You must expand the LV non-destructively online and trace every ancestor directory and effective permission layer to repair access cleanly.
:::

## Non-destructive online LV and filesystem extension

Before touching any live volume, capture before-state across three commands (`vgs`, `lvs`, `df -Th`):

```bash
sudo vgs vgdata
sudo lvs /dev/vgdata/lvdata
df -Th /data
```

Choose the right extension syntax based on the ticket or EX200 prompt:

| Prompt phrasing | Exact `lvextend` command (with automatic FS growth `-r`) |
|---|---|
| "Add 5 GiB to `lvdata`" | `sudo lvextend -r -L +5G /dev/vgdata/lvdata` |
| "Extend `lvdata` to a total size of 30 GiB" | `sudo lvextend -r -L 30G /dev/vgdata/lvdata` |
| "Extend `lvdata` using all remaining free space in `vgdata`" | `sudo lvextend -r -l +100%FREE /dev/vgdata/lvdata` |
| "Extend `lvdata` by 50% of remaining free space" | `sudo lvextend -r -l +50%FREE /dev/vgdata/lvdata` |

Using `-r` (`--resizefs`) invokes `xfs_growfs` (for XFS) or `resize2fs` (for ext4) immediately after growing the LV, ensuring the block device and mounted filesystem stay synchronized without unmounting or restarting the batch job. If `vgs` shows insufficient `VFree`, add another PV to `vgdata` first (`pvcreate /dev/sdc1 && vgextend vgdata /dev/sdc1`). Confirm completion with **both** `lvs /dev/vgdata/lvdata` and `df -h /data`.

## Systematic Linux permission diagnosis across a full path

When a user reports `Permission denied` on `/srv/app/conf/settings.ini`, never guess and never run `chmod 777`. Walk the **entire path from `/` downward** using `namei -l` and compute effective access for the affected user at every single hop:

```bash
# 1. Inspect every ancestor directory and target file in one command
namei -l /srv/app/conf/settings.ini

# 2. Check the affected user's UID and all supplementary groups
id appuser

# 3. Check for POSIX ACLs (+ suffix in ls -l) or SELinux context denials
getfacl /srv/app/conf /srv/app/conf/settings.ini
ls -Zd /srv/app/conf /srv/app/conf/settings.ini
```

### Five-layer effective access decision table

| Access layer | How it blocks `appuser` | Diagnostic clue & surgical fix |
|---|---|---|
| **1. Ancestor traversal (`x`)** | Missing `x` bit on `/srv`, `/srv/app`, or `/srv/app/conf` prevents reaching files inside | `namei -l` shows `drwxr-----` on `/srv/app/conf` -> `chmod g+x /srv/app/conf` |
| **2. First-match DAC class (`u -> g -> o`)** | If `appuser` owns the file with mode `040`, owner bits (`---`) match first and deny access even if `appuser` is in the group | `ls -l` shows owner matches `appuser` -> `chmod u+r` or fix owner via `chown` |
| **3. Wrong owner or group** | Root-created config left `root:root` instead of `root:appgroup`, or `appuser` is not in `appgroup` | Compare `ls -l` against `id appuser` -> `chown root:appgroup` or `usermod -aG appgroup appuser` |
| **4. POSIX ACL mask** | An ACL `mask::r--` caps effective permissions for named users and groups even when `group::rwx` is set | `ls -l` ends with `+`; `getfacl` prints `#effective:r--` -> `setfacl -m m::rx` |
| **5. SELinux / immutable attribute** | `lsattr` shows `i` (immutable) or `ausearch -m avc` shows SELinux denial | `chattr -i` or `restorecon -Rv` |

## Resolving both incidents and proving end state

```bash
# Incident 1: Extend /dev/vgdata/lvdata online using all remaining VG free extents
sudo lvextend -r -l +100%FREE /dev/vgdata/lvdata
sudo lvs /dev/vgdata/lvdata && df -h /data

# Incident 2: Inspect full path, repair missing group traversal bit on /srv/app/conf, and verify as appuser
namei -l /srv/app/conf/settings.ini
# Found: drwxr----- root appgroup conf (missing g+x traversal!)
sudo chmod g+x /srv/app/conf

# Prove effective access strictly as appuser (never as root)
sudo -u appuser ls -l /srv/app/conf/settings.ini
sudo -u appuser head -n 3 /srv/app/conf/settings.ini
```

Notice how `namei -l` exposed the exact weekend mistake in one second: someone ran `chmod 640` or `g-x` on the `/srv/app/conf` directory, stripping the group execute (`x`) traversal bit while leaving `settings.ini` intact. Adding back `g+x` restored access immediately without loosening permissions for `others`. Always record the before-and-after outputs of `lvs`, `df -h`, `namei -l`, and the non-root `sudo -u appuser` verification test so an audit reviewer or exam grader can see that both the live storage expansion and the surgical permission fix hold cleanly without side effects on neighboring files.

:::predict Predict before checking: `/srv/app/conf` has mode `drwxrw----` (`root:appgroup`), `settings.ini` inside it has mode `-rw-r-----` (`root:appgroup`), and `appuser` belongs to `appgroup`. What happens when `appuser` runs `cat /srv/app/conf/settings.ini`?
It fails with **`Permission denied`**. Because `/srv/app/conf` lacks the **execute (`x`)** bit for the group class (`rw-`), `appuser` cannot traverse into `/srv/app/conf` to resolve or open `settings.ini`, regardless of the file's own readable mode. Fixing it requires `chmod g+x /srv/app/conf`.
:::

:::warning Common live extension and permission-triage mistakes
- **Growing the LV without growing the filesystem**: always pass `-r` to `lvextend` or run `xfs_growfs` / `resize2fs` immediately afterward, then prove the larger size with `df -h`.
- **Inspecting only `ls -l /srv/app/conf/settings.ini`**: misses missing `x` bits on parent directories; always walk the full path with `namei -l`.
- **Using `chmod -R 640 /srv/app/conf`**: strips the `x` bit from every subdirectory recursively, locking everyone out. Use `chmod -R g+rX` (capital `X`) or target directories (`find /srv/app/conf -type d -exec chmod 750 {} +`) and files separately.
- **Confirming a fix as `root`**: `root` bypasses normal DAC bits; always prove effective access with `sudo -u <affected_user>`.
:::

:::exam-lens EX200 objective rhc-4.6 LV growth & permission triage checklist
- Extend existing LVs non-destructively online (`lvextend -r -L +size` / `-l +100%FREE`), extending the VG first with `pvcreate` + `vgextend` if `VFree` is insufficient, and confirm via `lvs` + `df -h`.
- Diagnose permission failures across the entire path (`namei -l`, `id`, `getfacl`, `ls -Zd`) covering ancestor `x` traversal, `u -> g -> o` first-match order, ownership, and ACL masks.
- Verify repairs strictly as the complaining user via `sudo -u <user>`.
:::
