---
id: rhcsa-l-4.5
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-4.5]
lang: en
title: "NFS mounts and autofs"
summary: "Mount and unmount network file systems using NFS and configure autofs for on-demand access."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/mount.8.html
    title: "mount manual page (man7.org)"
    checked: 2026-12-11
    expect: ["mount point", "file system"]
  - url: https://www.redhat.com/en/services/training/ex200-red-hat-certified-system-administrator-rhcsa-exam
    title: "RHCSA exam EX200 (Red Hat)"
    checked: 2026-12-11
    expect: ["performance-based", "configurations must persist after reboot"]
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/managing_file_systems/mounting-file-systems-on-demand
    title: "RHEL 10 automount maps and NFS"
    checked: 2026-12-23
    expect:
      - "Mount point, host name, exported directory"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Infrastructure Ticket: On-Demand NFS Home & Project Mounts with Autofs
Your engineering fleet shares `/export/projects` and roaming user home directories (`/export/home/<user>`) from central RHEL file server `fileserver.example.com`. Permanent `/etc/fstab` NFS mounts have caused slow boots during file-server maintenance and stale NFS handles across workstations. You must verify server exports, test manual NFS mounting, and replace static mounts with **`autofs`** indirect and wildcard maps so directories mount automatically on first access and unmount when idle.
:::

## NFS server exports and client mounting essentials

On RHEL 10, `nfs-utils` provides both NFS client and server utilities (defaulting to **NFSv4.2** over TCP port **2049**):

- **Server side (`/etc/exports`)**: defines exported paths, allowed client CIDRs/hostnames, and options such as `rw`, `sync`, and `root_squash` (maps remote `root` to unprivileged `nobody` so client roots cannot overwrite arbitrary server files). Apply changes with `sudo exportfs -ra` and open firewall services (`firewall-cmd --permanent --add-service=nfs` plus `mountd` and `rpc-bind` if NFSv3 / `showmount` clients connect).
- **Client verification and manual test mount**:

```bash
# 1. Query server exports (requires rpc-bind/mountd open if using showmount)
showmount -e fileserver.example.com

# 2. Test a direct NFSv4 mount before automating
sudo mkdir -p /mnt/projects
sudo mount -t nfs fileserver.example.com:/export/projects /mnt/projects
findmnt /mnt/projects
sudo umount /mnt/projects
```

### Permanent `/etc/fstab` NFS options: `_netdev`, `hard`, vs `soft`

When a permanent boot mount is required in `/etc/fstab`, include **`_netdev`** so systemd waits until networking is online before mounting:

| NFS mount option | Behavior if the NFS server goes offline | Best workload fit |
|---|---|---|
| **`hard`** (default) | Retries I/O requests indefinitely until server recovers (prevents silent data corruption) | Read-write home directories, databases, critical shared assets |
| **`soft`** | Returns an I/O error to the calling app after timeout/retries expire | Read-only or non-critical scratch shares where responsiveness beats write durability |
| **`_netdev`** | Delays mount until network interfaces are up | Mandatory on persistent `/etc/fstab` NFS entries |

## Automating on-demand mounts with `autofs`

**`autofs`** (`dnf install -y autofs`) eliminates boot-time NFS hangs by mounting shares dynamically the instant a user or process enters the directory and unmounting them automatically after an inactivity timeout (default 300 seconds, tunable with `--timeout=60`).

Autofs reads `/etc/auto.master` and drop-in files under **`/etc/auto.master.d/*.autofs`** (preferred on RHEL 10 so package updates never clobber `/etc/auto.master`):

### 1. Indirect map (manages subdirectories under a parent)

In `/etc/auto.master.d/data.autofs`:

```text
/data   /etc/auto.data   --timeout=120
```

In `/etc/auto.data`:

```text
projects   -fstype=nfs4,rw,sync   fileserver.example.com:/export/projects
```

- Autofs creates and manages `/data` automatically (do **not** place unrelated local files inside `/data`, as autofs controls that parent directory!).
- Accessing `ls /data/projects` triggers an immediate on-demand mount.

### 2. Wildcard indirect map (classic EX200 roaming `/home` pattern)

To mount `/export/home/alice`, `/export/home/bob`, and every future user automatically without listing each user one by one, use **`*`** as the key and **`&`** as the matched-key substitution:

In `/etc/auto.master.d/home.autofs`:

```text
/rhome   /etc/auto.rhome
```

In `/etc/auto.rhome`:

```text
*   -fstype=nfs4,rw,sync   fileserver.example.com:/export/home/&
```

When user `alice` logs in with home directory `/rhome/alice` (or runs `ls /rhome/alice`), autofs substitutes `alice` for `&` and mounts `fileserver.example.com:/export/home/alice` at `/rhome/alice`.

### 3. Direct map (mounts exact arbitrary paths anywhere)

In `/etc/auto.master.d/direct.autofs`:

```text
/-   /etc/auto.direct
```

In `/etc/auto.direct`:

```text
/opt/shared/docs   -fstype=nfs4,ro   fileserver.example.com:/export/docs
```

## Activating and verifying `autofs` cleanly

```bash
sudo dnf install -y nfs-utils autofs
sudo systemctl enable --now autofs

# Reload or restart autofs after editing any map file
sudo systemctl restart autofs

# Trigger the indirect and wildcard mounts by accessing them directly
ls /data/projects
ls /rhome/alice

# Confirm kernel-mounted autofs and nfs4 entries
findmnt -t nfs4
systemctl is-enabled autofs
```

Note that running `ls /rhome` alone appears empty before anyone accesses `/rhome/alice` unless `--ghost` (`browse_mode = yes`) is configured; accessing `/rhome/alice` directly materializes the mount. When testing an EX200 roaming home directory objective, always switch into the target user account (`su -l alice`) and run `pwd`, `touch ~/testfile`, and `findmnt /rhome/alice` to prove three facts at once: autofs mounted the export on demand, UID/GID permissions allow writes inside the user's home directory, and SELinux permits home-directory access over NFS.

### Four-layer NFS troubleshooting sequence

1. **Server exports**: confirm `/etc/exports` and `exportfs -v` on the server plus firewall TCP 2049.
2. **Network reachability**: test `ping` / `nc -zv fileserver.example.com 2049`.
3. **Client map & service**: check `journalctl -u autofs -b` and `automount -m` (dumps parsed maps cleanly!).
4. **Identity & SELinux**: UID/GID mismatches or `root_squash` look like `Permission denied` even when modes look fine; on SELinux-enforcing clients serving NFS home directories, confirm boolean `use_nfs_home_dirs` is `on`.

## Trigger only the intended automount key

Red Hat's RHEL 10 autofs guide distinguishes a master map entry from the NFS location configured by its subordinate map. With an indirect map at `/projects`, accessing the named key path triggers that mount. Listing the parent directory without the desired key may not create the NFS mount when map browsing is disabled. Read the actual map files, invoke the exact intended path under the service identity, and compare the mount and requested NFS version afterward.

```console
$ findmnt -t autofs
$ ls -ld /projects/build
$ findmnt --mountpoint /projects/build --output TARGET,SOURCE,FSTYPE,OPTIONS
```

The example key is illustrative. If access to the key fails, distinguish the reachability and server export from authorization to read the exported files. The NFS server ultimately decides which requests and identities to accept. Do not interpret a successful mount alone as proof that the project user has access. Verify an approved file operation under that identity and review the autofs unit log for the same time range. If the triggered mount is timed out and unmounted later, that behavior can be expected and does not mean service enablement was lost.

Where a persistent manual mount and autofs would use the same path, resolve ownership of that pathname before enabling the automount.

:::predict Predict before checking: you configure `/etc/auto.master.d/home.autofs` pointing `/rhome` to `/etc/auto.rhome` with the `* ... :/export/home/&` wildcard map, restart `autofs`, and run `ls /rhome`. Nothing appears inside `/rhome`. Is autofs broken?
No. Indirect autofs maps mount keys **only when a specific subdirectory path is accessed**. Running `ls /rhome/alice` (or `su -l alice` when Alice's home is `/rhome/alice`) triggers autofs to mount `fileserver.example.com:/export/home/alice` immediately, which you can then verify with `findmnt /rhome/alice`.
:::

:::warning Common NFS and autofs pitfalls
- **Forgetting to end drop-in files with `.autofs` under `/etc/auto.master.d/`**: autofs ignores files without the `.autofs` suffix.
- **Putting local files inside an indirect autofs parent directory (`/data`)**: autofs takes over the entire `/data` mountpoint, hiding pre-existing local files; use a direct map (`/-`) if sibling local folders must coexist.
- **Omitting the leading hyphen on options in map files**: map syntax requires `-fstype=nfs4,rw,sync` (with a leading `-` directly attached to options).
- **Forgetting `systemctl enable --now autofs` or restarting after map edits**: changes stay inactive until `autofs` reloads/restarts and do not survive reboot unless enabled.
- **Testing NFS permissions as `root` with `root_squash` active**: the NFS server maps client `root` to `nobody`, producing `Permission denied`; test as the actual UID-matched user.
:::

:::exam-lens EX200 objective rhc-4.5 NFS & autofs checklist
- Verify NFS exports (`showmount -e`, `exportfs -ra`), mount manually (`mount -t nfs`), and choose `_netdev`, `hard`, vs `soft` options appropriately.
- Configure **indirect**, **wildcard (`*` / `&`)**, and **direct (`/-`)** `autofs` maps via `/etc/auto.master.d/*.autofs` + `/etc/auto.*` and enable/restart `autofs.service`.
- Prove on-demand mounting by triggering the target path and confirming active `nfs4` mounts with `findmnt`.
:::
