---
id: rhcsa-l-1.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-1.3]
lang: en
title: "Archives, file operations, and links"
summary: "Create, delete, copy, and move files and directories, handle archives with tar and compression tools, and create hard and soft links correctly."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/tar.1.html
    title: "tar manual page (man7.org)"
    checked: 2026-12-11
    expect: ["archive"]
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Bash", "shell"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Change Ticket: Safe Hotfix Unpacking & Shared Config Links
A software vendor ships a hotfix bundle as `/var/tmp/hotfix.tar.gz`. Before touching production `/etc/myapp`, you must inspect the archive members, extract the archive safely into a staging directory `/var/tmp/stage`, create a compressed backup archive of `/etc/myapp`, and expose `/etc/myapp/shared.conf` at `/etc/myapp2/shared.conf` using the right link type so both services read one source of truth.
:::

## Creating, inspecting, and extracting `tar` archives

`tar` bundles directory trees into a single archive file while preserving filenames, permissions, and directory hierarchy. Pair one **mode flag** with optional **compression** and **target** flags:

| `tar` flag | Meaning | Common exam usage |
|---|---|---|
| `-c` / `-x` / `-t` | **Create**, **extract**, or **list** archive contents | Always inspect third-party bundles with `-t` before `-x` |
| `-f <file>` | Archive filename (must immediately precede the filename) | `tar -czf /root/backup.tar.gz /etc/myapp` |
| `-z` / `-j` / `-J` | Filter through **gzip** (`.tar.gz`), **bzip2** (`.tar.bz2`), or **xz** (`.tar.xz`) | Match the exact format required by the exam prompt |
| `-C <dir>` | Change to `<dir>` before extracting or archiving | `tar -xzf hotfix.tar.gz -C /var/tmp/stage` |
| `-p` / `--selinux` / `--xattrs` | Preserve permissions, SELinux contexts, and extended attributes | Important when archiving/restoring system files |

Always inspect an unknown file's true format with `file hotfix.tar.gz` rather than trusting its extension alone. Standalone single-file compressors (`gzip`/`gunzip`, `bzip2`/`bunzip2`, `xz`/`unxz`) replace a single file in place unless `-k` (`--keep`) is passed.

## File operations (`cp`, `mv`, `rm`) with path discipline

- **`cp -a src dst`** (archive mode, equivalent to `-dR --preserve=all`): copies directory trees recursively while preserving permissions, timestamps, ownership (when root), and symbolic links instead of dereferencing them.
- **`mv src dst`**: performs an atomic inode rename when source and destination lie on the same filesystem, or falls back to copy-plus-delete across different filesystems.
- **`rm -rf`**: deletes irreversibly with zero recycle bin. Always preview targets with `ls -ld` before running a recursive delete, and avoid unquoted variables (`rm -rf "$DIR"/`).

## Choosing hard links vs symbolic (soft) links

| Property | Hard link (`ln target link`) | Symbolic / soft link (`ln -s target link`) |
|---|---|---|
| Underlying mechanism | Second directory entry pointing to the **exact same inode** | Small special file storing a **path string** to the target |
| Link count (`ls -l` col 2) | Increments by 1; data survives until link count reaches `0` | Target link count unchanged |
| Crosses filesystems? | **No** (inodes are unique per filesystem) | **Yes** (points across mounts and partitions) |
| Links to directories? | **No** (disallowed for regular users) | **Yes** |
| If original path is moved or deleted | Hard link **still reads intact data** | Soft link becomes a **dangling (broken) link** |

Verify inode equality on hard links using `ls -li` (matching first-column inode numbers), and inspect symlink targets using `ls -l` or `readlink -f <link>`. When creating symbolic links, prefer **absolute target paths** (`ln -s /etc/myapp/shared.conf /etc/myapp2/shared.conf`) so moving the link or invoking it from another working directory never breaks resolution.

## Hands-on RHEL 10 SSH lab: archives and links

Practice the exact staging and linking workflow directly in the RHEL 10 shell below:

```oca-lab
{
  "id": "rhcsa-l-1-3-tar-ln-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Inspect tar, Extract to Staging & Link Config",
  "prompt": "Run the three tasks at the RHEL 10 prompt (try 'ls /var/tmp' or 'cat /etc/myapp/shared.conf' to explore first).",
  "trademark": "Browser-based RHEL 10 bash practice console. Red Hat and Red Hat Enterprise Linux are proprietary products and trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 bash",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "files": {
    "/var/tmp/hotfix.tar.gz": "[gzip compressed tar archive: etc/myapp/shared.conf, etc/myapp/patch.notes]",
    "/etc/myapp/shared.conf": "listen_port=8443\ntls_min=1.3\n",
    "/etc/myapp2/README": "Service 2 reads /etc/myapp2/shared.conf"
  },
  "commands": {
    "file": "/var/tmp/hotfix.tar.gz: gzip compressed data, from Unix",
    "tar -tzf": "etc/myapp/\netc/myapp/shared.conf\netc/myapp/patch.notes",
    "tar -tvzf": "drwxr-xr-x root/root 0 2026-12-10 09:00 etc/myapp/\n-rw-r--r-- root/root 142 2026-12-10 09:00 etc/myapp/shared.conf\n-rw-r--r-- root/root 88 2026-12-10 09:00 etc/myapp/patch.notes",
    "tar -xzf": "Extracted etc/myapp/shared.conf and etc/myapp/patch.notes into /var/tmp/stage",
    "tar -xvzf": "etc/myapp/\netc/myapp/shared.conf\netc/myapp/patch.notes",
    "tar -czf": "Created gzip archive /var/tmp/myapp-backup.tar.gz",
    "tar -cvzf": "etc/myapp/shared.conf\nCreated gzip archive /var/tmp/myapp-backup.tar.gz",
    "ln -s": "Created symbolic link /etc/myapp2/shared.conf -> /etc/myapp/shared.conf",
    "readlink": "/etc/myapp/shared.conf"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "List the contents of /var/tmp/hotfix.tar.gz without extracting it.",
      "hint": "Try: tar -tzf /var/tmp/hotfix.tar.gz",
      "accept": [
        "^tar\\s+-?[tvz]*t[tvz]*f\\s+/var/tmp/hotfix\\.tar\\.gz$",
        "^tar\\s+-t\\s+-z\\s+-f\\s+/var/tmp/hotfix\\.tar\\.gz$"
      ],
      "success": "Inspected all archive members safely before touching the live filesystem.",
      "diagnostics": [
        { "match": "^tar\\s+-?[xvz]*x", "why": "Do not extract (-x) yet! List contents first with -t (tar -tzf /var/tmp/hotfix.tar.gz)." },
        { "match": "^tar\\s+-?[cz]*c", "why": "-c creates an archive; use -t to list members of an existing archive." }
      ]
    },
    {
      "id": "t2",
      "prompt": "Extract /var/tmp/hotfix.tar.gz into the staging directory /var/tmp/stage using -C.",
      "hint": "Try: tar -xzf /var/tmp/hotfix.tar.gz -C /var/tmp/stage",
      "accept": [
        "^tar\\s+-?[xvz]*x[xvz]*f\\s+/var/tmp/hotfix\\.tar\\.gz\\s+-C\\s+/var/tmp/stage/?$",
        "^tar\\s+-C\\s+/var/tmp/stage/?\\s+-?[xvz]*x[xvz]*f\\s+/var/tmp/hotfix\\.tar\\.gz$"
      ],
      "success": "Extracted the hotfix cleanly into /var/tmp/stage without overwriting /etc/myapp.",
      "diagnostics": [
        { "match": "^tar\\s+-?[xvz]*x[xvz]*f\\s+/var/tmp/hotfix\\.tar\\.gz\\s*$", "why": "Specify -C /var/tmp/stage so files unpack into staging instead of your current directory." }
      ]
    },
    {
      "id": "t3",
      "prompt": "Create a symbolic link at /etc/myapp2/shared.conf pointing to /etc/myapp/shared.conf.",
      "hint": "Try: ln -s /etc/myapp/shared.conf /etc/myapp2/shared.conf",
      "accept": [
        "^(sudo\\s+)?ln\\s+-s\\s+/etc/myapp/shared\\.conf\\s+/etc/myapp2/shared\\.conf$"
      ],
      "success": "Created symbolic link /etc/myapp2/shared.conf -> /etc/myapp/shared.conf.",
      "diagnostics": [
        { "match": "^(sudo\\s+)?ln\\s+/etc/myapp/shared\\.conf", "why": "Add -s to create a symbolic (soft) link rather than a hard link." },
        { "match": "^(sudo\\s+)?ln\\s+-s\\s+/etc/myapp2/shared\\.conf\\s+/etc/myapp/shared\\.conf", "why": "Argument order is reversed: ln -s <existing-target> <new-link-path>." }
      ]
    }
  ]
}
```

## Verifying staging diffs and link resolution

After extracting into `/var/tmp/stage` and creating the link, confirm differences and link health before promoting changes:

```bash
diff -ru /etc/myapp /var/tmp/stage/etc/myapp
ls -li /etc/myapp/shared.conf /etc/myapp2/shared.conf
readlink -f /etc/myapp2/shared.conf
```

:::predict Predict before checking: `/etc/myapp/shared.conf` lives on `/dev/sda2` (`/`) and `/var/app2` is mounted on a separate XFS volume `/dev/sdb1`. You run `ln /etc/myapp/shared.conf /var/app2/shared.conf`. Why does `ln` fail with `Invalid cross-device link`?
Without `-s`, `ln` attempts to create a **hard link**, which requires both paths to share an inode on the **same filesystem**. Use a symbolic link (`ln -s`) whenever linking across separate filesystems or mount points.
:::

:::warning Common archive and link mistakes
- **Reversing `ln -s` arguments**: syntax is always `ln -s <target> <link_name>`, matching `cp <source> <dest>`.
- **Creating relative symlinks from the wrong working directory**: relative symlinks resolve relative to the **link's own parent directory**, not your `pwd` when running `ln`; use absolute paths to avoid dangling links.
- **Placing `-f` before another option letter (`tar -fcz ...`)**: the argument immediately following `-f` is interpreted as the archive filename, accidentally creating a file named `cz`. Always put `f` last (`-czf`, `-xjf`, `-tJf`).
- **Extracting vendor tarballs directly inside `/`**: always inspect with `-t` and unpack into a staging directory with `-C` first.
:::

:::exam-lens EX200 objective rhc-1.3 archives & links checklist
- Create, list, and extract `tar` archives with `gzip` (`-z`), `bzip2` (`-j`), and `xz` (`-J`) compression and `-C` target directories.
- Copy (`cp -a`), move (`mv`), and remove (`rm`) trees cleanly with verified paths.
- Choose **hard links** (same inode, same filesystem, survives target rename) vs **symbolic links** (`ln -s`, spans filesystems, links directories) and verify via `ls -li` and `readlink`.
:::
