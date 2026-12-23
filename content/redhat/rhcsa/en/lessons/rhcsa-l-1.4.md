---
id: rhcsa-l-1.4
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-1.4]
lang: en
title: "Standard permissions and system documentation"
summary: "List, set, and change standard ugo/rwx permissions and locate documentation in man pages, info pages, and /usr/share/doc."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/chmod.1.html
    title: "chmod manual page (man7.org)"
    checked: 2026-12-11
    expect: ["permissions"]
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Bash", "shell"]
  - url: https://man7.org/linux/man-pages/man1/namei.1.html
    title: "util-linux namei reference"
    checked: 2026-12-23
    expect:
      - "Use the long listing format"
  - url: https://man7.org/linux/man-pages/man1/man.1.html
    title: "man-db manual page reference"
    checked: 2026-12-23
    expect:
      - "equivalent to apropos"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident Ticket: Broken Ops Scripts & Exposed Secrets File
After an overnight release on a RHEL 10 server, members of the `appops` group can no longer run `/opt/scripts/run.sh` (`Permission denied`), while a routine audit discovered `/etc/myapp/secrets.conf` is world-readable (`-rw-r--r--`). You must restore least-privilege group execution without resorting to `777`, lock down the secrets file, and use RHEL's local offline documentation (`man`, `info`, `/usr/share/doc`) to confirm exact option syntax.
:::

## Decoding `ugo/rwx` permissions on files vs directories

`ls -l` prints a 10-character mode string: one file-type character (`-` regular file, `d` directory, `l` symlink) followed by three triplets for **user/owner (`u`)**, **group (`g`)**, and **others (`o`)**. The kernel checks the **first matching class** in order (`u` -> `g` -> `o`) and stops.

| Bit | Octal | Meaning on a regular file | Meaning on a directory |
|---|---|---|---|
| `r` | `4` | Read file contents | List filenames inside the directory (`ls`) |
| `w` | `2` | Modify or truncate file contents | Create, rename, or **delete** files inside the directory (even files owned by others unless sticky bit is set) |
| `x` | `1` | Execute binary or script directly | **Traverse (`cd`)** into the directory and access known paths inside it |

Notice two classic exam surprises:
1. A user with `r--` (`4`) on `/opt/scripts/run.sh` still gets `Permission denied` if any parent directory along the path lacks `x` (traversal) for that user's effective class.
2. If you own a file whose mode is `070` (`---rwx---`), **you are denied access** even if you belong to the file's group, because the kernel matched the owner (`u`) triplet first (`---`).

## Changing modes and ownership surgically

- **Symbolic `chmod`**: adds (`+`), removes (`-`), or sets (`=`) specific bits without disturbing unrelated bits (`chmod g+x /opt/scripts/run.sh`, `chmod o-rwx /etc/myapp/secrets.conf`). Use **`X`** (capital X) with `-R` (`chmod -R g+rX /opt/scripts`) to add execute only to directories and files that already have an execute bit, avoiding turning plain text configs executable.
- **Octal `chmod`**: sets all nine bits explicitly (`750` = `rwxr-x---`, `640` = `rw-r-----`).
- **Ownership (`chown` / `chgrp`)**: `chown root:appops /opt/scripts/run.sh` updates both owner and group together; `chown :appops file` or `chgrp appops file` updates group only.
- **Default creation mask (`umask`)**: subtracts bits from base defaults (`666` for files, `777` for directories). A standard umask of `0022` produces `644` files and `755` directories; a tighter `0027` produces `640` files and `750` directories.

## Hands-on RHEL 10 SSH lab: fix permissions and search man pages

Repair the broken script and exposed secrets file directly in the RHEL 10 console below, then test local man-page keyword lookup:

```oca-lab
{
  "id": "rhcsa-l-1-4-chmod-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Least-Privilege chmod & Local Man Lookup",
  "prompt": "Fix /opt/scripts/run.sh and /etc/myapp/secrets.conf at the RHEL 10 prompt, then search local man pages by keyword.",
  "trademark": "Simulated Red Hat Enterprise Linux terminal. Red Hat and Red Hat Enterprise Linux are trademarks of Red Hat, Inc. OpenCert Academy is independent.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 simulation",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "welcome": "RHEL 10 simulation. Fix /opt/scripts/run.sh and /etc/myapp/secrets.conf at the RHEL 10 prompt, then search local man pages by keyword.",
  "files": {
    "/opt/scripts/run.sh": "#!/bin/bash\necho 'Health check complete'\n",
    "/etc/myapp/secrets.conf": "DB_PASS=redacted-prod-token\n"
  },
  "commands": {
    "ls -l": "-rwxr-----. 1 root appops 44 Dec 22 04:00 /opt/scripts/run.sh\n-rw-r--r--. 1 root appops 29 Dec 22 04:00 /etc/myapp/secrets.conf",
    "ls -ld": "drwxr-x---. 2 root appops 20 Dec 22 04:00 /opt/scripts",
    "chmod": "Updated mode bits successfully.",
    "chown": "Updated ownership successfully.",
    "id": "uid=1001(appops) gid=1001(appops) groups=1001(appops)",
    "man -k": "chmod (1) - change file mode bits\nchown (1) - change file owner and group\nchgrp (1) - change group ownership",
    "apropos": "chmod (1) - change file mode bits\nchown (1) - change file owner and group\nchgrp (1) - change group ownership",
    "chmod g+x /opt/scripts/run.sh": "Updated mode bits successfully.",
    "chmod 750 /opt/scripts/run.sh": "Updated mode bits successfully.",
    "chmod 0750 /opt/scripts/run.sh": "Updated mode bits successfully.",
    "chmod o-rwx /etc/myapp/secrets.conf": "Updated mode bits successfully.",
    "chmod o-rw /etc/myapp/secrets.conf": "Updated mode bits successfully.",
    "chmod o-r /etc/myapp/secrets.conf": "Updated mode bits successfully.",
    "chmod o= /etc/myapp/secrets.conf": "Updated mode bits successfully.",
    "chmod 640 /etc/myapp/secrets.conf": "Updated mode bits successfully.",
    "chmod 0640 /etc/myapp/secrets.conf": "Updated mode bits successfully.",
    "sudo ls -l": "-rwxr-----. 1 root appops 44 Dec 22 04:00 /opt/scripts/run.sh\n-rw-r--r--. 1 root appops 29 Dec 22 04:00 /etc/myapp/secrets.conf",
    "sudo ls -ld": "drwxr-x---. 2 root appops 20 Dec 22 04:00 /opt/scripts",
    "sudo chmod": "Updated mode bits successfully.",
    "sudo chown": "Updated ownership successfully.",
    "sudo id": "uid=1001(appops) gid=1001(appops) groups=1001(appops)",
    "sudo man -k": "chmod (1) - change file mode bits\nchown (1) - change file owner and group\nchgrp (1) - change group ownership",
    "sudo apropos": "chmod (1) - change file mode bits\nchown (1) - change file owner and group\nchgrp (1) - change group ownership",
    "sudo chmod g+x /opt/scripts/run.sh": "Updated mode bits successfully.",
    "sudo chmod 750 /opt/scripts/run.sh": "Updated mode bits successfully.",
    "sudo chmod 0750 /opt/scripts/run.sh": "Updated mode bits successfully.",
    "sudo chmod o-rwx /etc/myapp/secrets.conf": "Updated mode bits successfully.",
    "sudo chmod o-rw /etc/myapp/secrets.conf": "Updated mode bits successfully.",
    "sudo chmod o-r /etc/myapp/secrets.conf": "Updated mode bits successfully.",
    "sudo chmod o= /etc/myapp/secrets.conf": "Updated mode bits successfully.",
    "sudo chmod 640 /etc/myapp/secrets.conf": "Updated mode bits successfully.",
    "sudo chmod 0640 /etc/myapp/secrets.conf": "Updated mode bits successfully."
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Grant group execute permission on /opt/scripts/run.sh without opening access to others (symbolic g+x or octal 750).",
      "hint": "Try: sudo chmod g+x /opt/scripts/run.sh",
      "accept": [
        "^(?:sudo\\s+)?chmod\\s+g\\+x\\s+/opt/scripts/run\\.sh$",
        "^(?:sudo\\s+)?chmod\\s+750\\s+/opt/scripts/run\\.sh$",
        "^(?:sudo\\s+)?chmod\\s+0750\\s+/opt/scripts/run\\.sh$"
      ],
      "success": "Mode is now -rwxr-x--- (750): appops members can execute run.sh while others have no access.",
      "diagnostics": [
        {
          "match": "chmod\\s+0?777",
          "why": "Never use chmod 777! It grants world-write access and fails security/exam grading. Use chmod g+x or chmod 750."
        },
        {
          "match": "chmod\\s+\\+x",
          "why": "Plain +x adds execute for others (o+x) too! Restrict it to group with chmod g+x or chmod 750."
        }
      ]
    },
    {
      "id": "t2",
      "prompt": "Remove all permissions for others on /etc/myapp/secrets.conf (mode 640 / o-rwx or o-r).",
      "hint": "Try: sudo chmod o-rwx /etc/myapp/secrets.conf",
      "accept": [
        "^(?:sudo\\s+)?chmod\\s+o\\-rwx\\s+/etc/myapp/secrets\\.conf$",
        "^(?:sudo\\s+)?chmod\\s+o\\-rw\\s+/etc/myapp/secrets\\.conf$",
        "^(?:sudo\\s+)?chmod\\s+o\\-r\\s+/etc/myapp/secrets\\.conf$",
        "^(?:sudo\\s+)?chmod\\s+o=\\s+/etc/myapp/secrets\\.conf$",
        "^(?:sudo\\s+)?chmod\\s+640\\s+/etc/myapp/secrets\\.conf$",
        "^(?:sudo\\s+)?chmod\\s+0640\\s+/etc/myapp/secrets\\.conf$"
      ],
      "success": "Mode is now -rw-r----- (640): secrets.conf is protected from non-appops users.",
      "diagnostics": [
        {
          "match": "chmod\\s+0?600",
          "why": "600 also removes group read, breaking the appops service account! Keep group read with chmod 640 or chmod o-rwx."
        }
      ]
    },
    {
      "id": "t3",
      "prompt": "Search local man page descriptions for the keyword 'owner' using man -k or apropos.",
      "hint": "Try: man -k owner",
      "accept": [
        "^man\\s+\\-k\\s+owner$",
        "^apropos\\s+owner$"
      ],
      "success": "Located chown(1) and chgrp(1) instantly from the local man database.",
      "diagnostics": [
        {
          "match": "^man\\s+owner$",
          "why": "There is no man page literally named 'owner'; search descriptions by keyword with man -k owner or apropos owner."
        }
      ]
    }
  ]
}
```

## Navigating local documentation fast during EX200

Because the EX200 exam environment has **no internet access**, knowing RHEL's three built-in offline documentation sources saves critical minutes:

| Source | Command / path | Best use under exam time pressure |
|---|---|---|
| **Manual pages (`man`)** | `man 5 fstab`, `man -k <keyword>` / `apropos <keyword>` | Exact flags, config file formats (Section 5), admin commands (Section 8) |
| **GNU Info pages (`info`)** | `info tar`, `info coreutils` | Deep examples for GNU utilities (`tar`, `find`, `grep`, `chmod`) |
| **Package docs** | `/usr/share/doc/<package>/` | Sample configs, READMEs, systemd unit examples, SELinux notes |

Memorize the three most useful **man sections**: Section **1** (user commands like `chmod`, `tar`), Section **5** (configuration file formats like `fstab`, `crontab`, `sshd_config`), and Section **8** (system admin commands like `dnf`, `semanage`, `mount`). If `man -k` returns nothing on a fresh machine, rebuild the index with `sudo mandb`.

### Verifying effective access as the actual user

Never stop at `ls -l` or testing as `root` (since `root` bypasses normal DAC permission bits):

```bash
ls -ld /opt/scripts /opt/scripts/run.sh /etc/myapp/secrets.conf
sudo -u appops test -x /opt/scripts/run.sh && echo "appops execute OK"
sudo -u nobody test -r /etc/myapp/secrets.conf || echo "nobody blocked OK"
```

## Distinguish directory search from file execution

The util-linux `namei` command follows a pathname component by component. Use its long format to identify the first ancestor that lacks search permission for the user's active credentials. The file's final mode does not compensate for an inaccessible ancestor. The reported ownership and permissions can be checked without modifying the tree, and symlinks are expanded so the path traversed by the kernel is visible.

```console
$ namei -l /opt/scripts/run.sh
$ stat -c '%a %U %G %n' /opt/scripts/run.sh
```

In this example, a read-only review also needs `id` under Alice's new session before interpreting group membership. If the mode and active groups are correct, check whether a mount option or the system's mandatory access policy prevents execution. A shell script can additionally fail because its interpreter is missing or cannot read the script. Record the first command and message for the incident before applying a broader mode change. The console uses illustrative script and secret-file paths.

For documentation, `man -k` searches the short descriptions stored in the manual index. A quiet result can mean a missing package or a missing index. Try looking up the known command and section directly, such as `man 1 chmod`. If a topic names both a command and a configuration file, section numbers disambiguate them. Inspect a related command's `SEE ALSO` section for further local documents rather than assuming an online page will be available in the practical exam.

Verify file access from the service or user that encountered the problem. A root command's ability to stat or read a file can bypass ordinary permission checks, so it is limited evidence. Test the intended positive operation and one negative operation after the change. For sensitive configuration, verify that a person outside the authorized access group cannot read the file. Confirm that the correction does not require open directory write permissions where only search is needed. This evidence is stronger than a permissive recursive chmod followed by a single successful command.

:::predict Predict before checking: `/opt/scripts/run.sh` has mode `0750` (`root:appops`), and `alice` belongs to `appops`, yet running `/opt/scripts/run.sh` as `alice` still returns `Permission denied`. What should you check next?
Check the **parent directory permissions** (`ls -ld /opt /opt/scripts`): if `/opt/scripts` has mode `0700` (`root:root`) or lacks the `x` (traverse) bit for `appops`, `alice` cannot traverse into `/opt/scripts` to reach `run.sh`.
:::

:::warning Common permission and documentation pitfalls
- **Reaching for `chmod 777` when troubleshooting**: breaks security requirements and fails EX200 grading; always fix the exact missing `u`, `g`, or `o` class.
- **Using `chmod -R +x` on a mixed folder**: marks plain text files executable; use capital `X` (`chmod -R g+rX`) to target directories and existing executables only.
- **Verifying permissions as `root`**: `root` ignores normal `rwx` denials; test via `sudo -u <target_user>` or `su -l <target_user>`.
- **Reading `man 1 passwd` when you wanted the `/etc/passwd` file format**: pass the explicit section number (`man 5 passwd`).
:::

:::exam-lens EX200 objective rhc-1.4 permissions & docs checklist
- Interpret and modify `ugo/rwx` permissions in both symbolic (`g+x`, `o-rwx`, `g+rX`) and octal (`750`, `640`) forms plus `chown` / `chgrp` / `umask`.
- Account for directory traversal (`x`) and first-match (`u -> g -> o`) evaluation, and prove effective access as the affected user.
- Locate exact syntax offline using `man <section> <topic>`, `man -k` / `apropos`, `info`, and `/usr/share/doc/`.
:::
