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
  - url: https://man7.org/linux/man-pages/man1/ln.1.html
    title: "GNU coreutils link semantics"
    checked: 2026-12-23
    expect:
      - "interpreted in relation to its parent"
  - url: https://man7.org/linux/man-pages/man1/diff.1.html
    title: "GNU diff result status"
    checked: 2026-12-23
    expect:
      - "Exit status is 0 if inputs are the same"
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

## Verify paths before copying or moving files

- **`cp -a src dst`** (archive mode, equivalent to `-dR --preserve=all`): copies directory trees recursively while preserving permissions, timestamps, ownership (when root), and symbolic links instead of dereferencing them.
- **`mv src dst`**: performs an atomic inode rename when source and destination lie on the same filesystem, or falls back to copy-plus-delete across different filesystems.
- **`rm -rf`**: deletes irreversibly with zero recycle bin. Always preview targets with `ls -ld` before running a recursive delete, and avoid unquoted variables (`rm -rf "$DIR"/`).

## Choosing hard links vs symbolic (soft) links

- **Hard link.** `ln target link` gives the same inode another directory entry on the same filesystem. The new name still opens the original data after the first name is deleted or moved. Use `ls -li` to compare both inode numbers and `ls -l` to inspect the link count. Linux disallows ordinary hard links to directories. When the last name disappears, an open file descriptor can still keep the data available until it closes.
- **Symbolic link.** `ln -s target link` stores a path. That path can refer to a directory, cross filesystem boundaries, or become dangling when the target moves. The original inode's hard-link count stays the same. A relative path begins at the link's directory. Resolve the link from the installed location when testing a staged configuration layout.

Verify inode equality on hard links using `ls -li` (matching first-column inode numbers), and inspect symlink targets using `ls -l` or `readlink -f <link>`. When creating symbolic links, prefer **absolute target paths** (`ln -s /etc/myapp/shared.conf /etc/myapp2/shared.conf`) so moving the link or invoking it from another working directory never breaks resolution.

## Hands-on RHEL 10 SSH lab: archives and links

Practice the staging and linking sequence in the simulated RHEL 10 console. The commands operate on teaching fixtures.

```oca-lab
{
  "id": "rhcsa-l-1-3-tar-ln-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Inspect tar, Extract to Staging & Link Config",
  "prompt": "Run the three tasks at the RHEL 10 prompt (try 'ls /var/tmp' or 'cat /etc/myapp/shared.conf' to explore first).",
  "trademark": "Simulated Red Hat Enterprise Linux terminal. Red Hat and Red Hat Enterprise Linux are trademarks of Red Hat, Inc. OpenCert Academy is independent.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 simulation",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "welcome": "RHEL 10 simulation. Run the three tasks at the RHEL 10 prompt (try 'ls /var/tmp' or 'cat /etc/myapp/shared.conf' to explore first).",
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
    "readlink": "/etc/myapp/shared.conf",
    "tar -tzf /var/tmp/hotfix.tar.gz": "etc/myapp/\netc/myapp/shared.conf\netc/myapp/patch.notes",
    "tar -tvzf /var/tmp/hotfix.tar.gz": "etc/myapp/\netc/myapp/shared.conf\netc/myapp/patch.notes",
    "tar -t -z -f /var/tmp/hotfix.tar.gz": "etc/myapp/\netc/myapp/shared.conf\netc/myapp/patch.notes",
    "tar -tf /var/tmp/hotfix.tar.gz": "etc/myapp/\netc/myapp/shared.conf\netc/myapp/patch.notes",
    "tar tzf /var/tmp/hotfix.tar.gz": "etc/myapp/\netc/myapp/shared.conf\netc/myapp/patch.notes",
    "tar -xzf /var/tmp/hotfix.tar.gz -C /var/tmp/stage": "Extracted etc/myapp/shared.conf and etc/myapp/patch.notes into /var/tmp/stage",
    "tar -C /var/tmp/stage -xzf /var/tmp/hotfix.tar.gz": "Extracted etc/myapp/shared.conf and etc/myapp/patch.notes into /var/tmp/stage",
    "tar -xf /var/tmp/hotfix.tar.gz -C /var/tmp/stage": "Extracted etc/myapp/shared.conf and etc/myapp/patch.notes into /var/tmp/stage",
    "tar -xzf /var/tmp/hotfix.tar.gz -C /var/tmp/stage/": "Extracted etc/myapp/shared.conf and etc/myapp/patch.notes into /var/tmp/stage",
    "ln -s /etc/myapp/shared.conf /etc/myapp2/shared.conf": "Created symbolic link /etc/myapp2/shared.conf -> /etc/myapp/shared.conf"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "List the contents of /var/tmp/hotfix.tar.gz without extracting it.",
      "hint": "Try: tar -tzf /var/tmp/hotfix.tar.gz",
      "accept": [
        "^tar\\s+\\-tzf\\s+/var/tmp/hotfix\\.tar\\.gz$",
        "^tar\\s+\\-tvzf\\s+/var/tmp/hotfix\\.tar\\.gz$",
        "^tar\\s+\\-t\\s+\\-z\\s+\\-f\\s+/var/tmp/hotfix\\.tar\\.gz$",
        "^tar\\s+\\-tf\\s+/var/tmp/hotfix\\.tar\\.gz$",
        "^tar\\s+tzf\\s+/var/tmp/hotfix\\.tar\\.gz$"
      ],
      "success": "Inspected all archive members safely before touching the live filesystem.",
      "diagnostics": [
        {
          "match": "^tar\\s+-?[xvz]*x",
          "why": "Do not extract (-x) yet! List contents first with -t (tar -tzf /var/tmp/hotfix.tar.gz)."
        },
        {
          "match": "^tar\\s+-?[cz]*c",
          "why": "-c creates an archive; use -t to list members of an existing archive."
        }
      ]
    },
    {
      "id": "t2",
      "prompt": "Extract /var/tmp/hotfix.tar.gz into the staging directory /var/tmp/stage using -C.",
      "hint": "Try: tar -xzf /var/tmp/hotfix.tar.gz -C /var/tmp/stage",
      "accept": [
        "^tar\\s+\\-xzf\\s+/var/tmp/hotfix\\.tar\\.gz\\s+\\-C\\s+/var/tmp/stage$",
        "^tar\\s+\\-C\\s+/var/tmp/stage\\s+\\-xzf\\s+/var/tmp/hotfix\\.tar\\.gz$",
        "^tar\\s+\\-xf\\s+/var/tmp/hotfix\\.tar\\.gz\\s+\\-C\\s+/var/tmp/stage$",
        "^tar\\s+\\-xzf\\s+/var/tmp/hotfix\\.tar\\.gz\\s+\\-C\\s+/var/tmp/stage/$"
      ],
      "success": "Extracted the hotfix cleanly into /var/tmp/stage without overwriting /etc/myapp.",
      "diagnostics": [
        {
          "match": "^tar\\s+-?[xvz]*x[xvz]*f\\s+/var/tmp/hotfix\\.tar\\.gz\\s*$",
          "why": "Specify -C /var/tmp/stage so files unpack into staging instead of your current directory."
        }
      ]
    },
    {
      "id": "t3",
      "prompt": "Create a symbolic link at /etc/myapp2/shared.conf pointing to /etc/myapp/shared.conf.",
      "hint": "Try: ln -s /etc/myapp/shared.conf /etc/myapp2/shared.conf",
      "accept": [
        "^ln\\s+\\-s\\s+/etc/myapp/shared\\.conf\\s+/etc/myapp2/shared\\.conf$"
      ],
      "success": "Created symbolic link /etc/myapp2/shared.conf -> /etc/myapp/shared.conf.",
      "diagnostics": [
        {
          "match": "^(sudo\\s+)?ln\\s+/etc/myapp/shared\\.conf",
          "why": "Add -s to create a symbolic (soft) link rather than a hard link."
        },
        {
          "match": "^(sudo\\s+)?ln\\s+-s\\s+/etc/myapp2/shared\\.conf\\s+/etc/myapp/shared\\.conf",
          "why": "Argument order is reversed: ln -s <existing-target> <new-link-path>."
        }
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

## Test link behavior in a disposable tree

GNU coreutils documents that a relative symbolic link resolves starting from its own parent directory. This is different from treating the target as relative to the shell's working directory. A relative target can be useful when the link and its destination are moved together as one directory tree. An absolute target is suitable when the link should always point to the same installed path. Inspect the literal stored target with `readlink` and use `readlink -f` when you need the resolved pathname for an existing tree.

```bash
fixture=$(mktemp -d)
mkdir -p "$fixture/live" "$fixture/consumer"
printf '%s
' 'listen_port=8443' >"$fixture/live/shared.conf"
ln "$fixture/live/shared.conf" "$fixture/live/shared.hard"
ln -s ../live/shared.conf "$fixture/consumer/shared.conf"
stat -c '%d %i %h %n' "$fixture/live/shared.conf" "$fixture/live/shared.hard"
readlink "$fixture/consumer/shared.conf"
```

The two hard link paths have the same device number, inode and link count. The symbolic link holds the literal text `../live/shared.conf`. Compare the parent of the link before moving it. If the consumer directory moves to a different level, the same relative text can resolve somewhere else. This teaches the cross-filesystem choice without needing to touch live configuration on the learner's machine.

Also check how updates are deployed. If a program replaces `live/shared.conf` with an atomic rename, another hard link can still point to the old inode. A symbolic link to the original pathname will resolve the replacement when a reader opens it again. Which is right depends on whether the consumer is meant to follow a path or share one file identity. Confirm the application is opening the expected path after a promotion instead of assuming it reloads every changed file.

For the archive step, make the staging directory unique and list all members before extracting a trusted bundle. In an authorized lab choose relative member names by creating from the intended root with `-C`. Review destinations, links and ownership in the extracted tree before comparing configuration. GNU diff uses status 1 for an ordinary difference and a higher status for a comparison error. See the change's acceptance criteria before using the difference output to decide which file to promote.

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
