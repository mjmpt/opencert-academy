---
id: rhcsa-l-8.2
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-8.2]
lang: en
title: "Default file permissions and umask"
summary: "Manage default file permissions with umask so new files and directories receive intended modes automatically."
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
  - url: https://man7.org/linux/man-pages/man2/umask.2.html
    title: "Linux umask and default ACL reference"
    checked: 2026-12-23
    expect:
      - "default ACL"
  - url: https://www.freedesktop.org/software/systemd/man/257/systemd.exec.html
    title: "systemd per-service execution mask, version 257"
    checked: 2026-12-23
    expect:
      - "UMask="
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Security Audit Ticket: World-Readable Nightly Reports
An automated audit flagged that sensitive financial CSVs generated nightly by `/usr/local/bin/export-reports.sh` are created with mode `0644` (`-rw-r--r--`), exposing confidential data to every local user on the RHEL 10 server. Running a follow-up `chmod 640` afterward leaves a race window where files sit world-readable on disk. You must calculate and apply the right **`umask`** across interactive shells, scripts, `/etc/login.defs`, and systemd services so new files and directories land with safe modes from the moment they are created.
:::

## How `umask` bitwise subtraction calculates creation modes

Applications request initial modes. Ordinary shell file creation typically requests no execute permission. Without a parent default ACL, the kernel clears the requested permission bits selected by the process umask:

- **Base maximum for new regular files**: **`0666`** (`rw-rw-rw-`)
- **Base maximum for new directories**: **`0777`** (`rwxrwxrwx`)

Compute resulting modes by **bitwise masking** (not plain arithmetic when odd umask digits appear, because a regular file lacks the `1` execute bit to subtract):

| `umask` (octal) | `umask -S` (symbolic) | New file mode (`0666 & ~umask`) | New directory mode (`0777 & ~umask`) | Typical RHEL use case |
|---|---|---|---|---|
| **`0002`** | `u=rwx,g=rwx,o=rx` | `0664` (`-rw-rw-r--`) | `0775` (`drwxrwxr-x`) | Possible profile default for user-private groups |
| **`0022`** | `u=rwx,g=rx,o=rx` | `0644` (`-rw-r--r--`) | `0755` (`drwxr-xr-x`) | Common general default |
| **`0027`** | `u=rwx,g=rx,o=` | **`0640` (`-rw-r-----`)** | **`0750` (`drwxr-x---`)** | Group-readable sensitive reports, **zero access for others** |
| **`0077`** | `u=rwx,g=,o=` | **`0600` (`-rw-------`)** | **`0700` (`drwx------`)** | Strictly private user or key directories |
| **`0007`** | `u=rwx,g=rwx,o=` | `0660` (`-rw-rw----`) | `0770` (`drwxrwx---`) | Collaborative setgid project folders |

### Watch the odd-digit trap (`umask 0027` vs `0037`)

If you set `umask 0037` (`000 011 111`), clearing `3` (`w+x`) from a directory (`7 = rwx`) leaves `4` (`r--`, **no traversal**), whereas on a regular file (`6 = rw-`) clearing `w` and `x` leaves `4` (`r--`, **not** `3`). Always remember: `umask` **clears bits**; it never borrows across bits and never **adds** execute permission to new regular files. When an exam prompt asks for a specific newly created file permission (such as `0640` files and `0750` directories), verify the exact mask by running `umask` inside a fresh login shell and checking `ls -l` on both a newly created file and a newly created directory.

## Where `umask` is configured across every RHEL 10 entry point

A classic production frustration is setting `umask 027` in `/etc/bashrc` and wondering why files written by a systemd service or cron job still appear as `0644`. Every invocation path reads a different layer:

| Execution context | Where `umask` comes from | Persistent configuration |
|---|---|---|
| **Single user interactive shells** | `~/.bashrc` (non-login) / `~/.bash_profile` (login) | Append `umask 027` to user's `~/.bashrc` (and `~/.bash_profile` if needed) |
| **System-wide interactive Bash shells** | `/etc/bashrc` and `/etc/profile` (or drop-in `/etc/profile.d/umask.sh`) | Drop-in script under `/etc/profile.d/custom-umask.sh` |
| **PAM login & home directory creation** | `/etc/login.defs` (`UMASK` and `HOME_MODE`) + `pam_umask` | Set `UMASK 027` in `/etc/login.defs` |
| **Cron & shell scripts** | Inherits `crond` default (`0022`) | Place **`umask 027`** explicitly at line 2 of the script itself |
| **Systemd services** | Default `0022` in systemd | Add **`UMask=0027`** inside `[Service]` via `sudo systemctl edit <unit>` |

## Applying and proving safe creation defaults across paths

```bash
# 1. Inspect current shell umask in both octal and symbolic form
umask
umask -S

# 2. Test 027 interactively with real file and directory creation
umask 027
probe=$(mktemp -d)
touch "$probe/report-probe.csv"
mkdir "$probe/report-dir"
ls -ld "$probe/report-probe.csv" "$probe/report-dir"
# Expected: -rw-r----- (0640) and drwxr-x--- (0750)

# 3. Persist for a specific user (e.g., svc_report) in ~/.bashrc
printf 'umask 027\n' | sudo tee -a /home/svc_report/.bashrc

# 4. Persist inside a systemd service unit cleanly via drop-in
# [Service]
# UMask=0027
sudo systemctl edit nightly-report.service

# 5. Inspect system login default in /etc/login.defs
grep -E '^(UMASK|HOME_MODE)' /etc/login.defs

# 6. Prove persistence in a fresh login shell as the target user
sudo -iu svc_report bash -c 'umask'
```

Putting `umask 027` near the top of `/usr/local/bin/export-reports.sh` can make ordinary new report files `0640` when their program requests `0666` and no default ACL applies even if the script is invoked manually by an admin whose interactive shell has `0022`, from `cron`, or from a systemd timer. Combine `umask 007` with a `setgid` (`2770`) directory when multiple team members must edit each other's files inside a private shared directory.

## Reproduce the application's actual file creation mode

Linux documents permission creation as a request from the application, filtered by the process umask when no default ACL applies. Programs commonly request `0666` for files or `0777` for directories, but a program can explicitly request a more restrictive mode. If the parent has a default ACL, the inherited ACL and requested mode govern the result rather than the simple umask calculation. Inspect the actual parent path and effective ACL before treating a different output as a mask fault.

```bash
fixture=$(mktemp -d)
(
    umask 027
    : >"$fixture/report.csv"
    mkdir "$fixture/report-dir"
    stat -c '%a %n' "$fixture/report.csv" "$fixture/report-dir"
)
```

In this isolated fixture without a default ACL, the two modes are normally 640 and 750. The subshell keeps the demonstration from affecting later operations in the current shell. Use a fresh path because opening or touching an existing file does not normally recalculate its mode. If the application writes a temporary file with a restrictive mode or explicitly changes permissions after creation, its final output can differ from a simple shell probe. Test the actual report script under its normal timer or unit in addition to the basic shell example.

A systemd service setting such as `UMask=0027` is read when the service is launched. Verify the enabled drop-in and the mask in the actual process or its newly created report. Check earlier reports separately and correct them according to their independent retention policy. The new setting affects future creations, so existing sensitive reports should not be assumed protected after the new service run passes.

:::predict Predict before checking: an admin sets `umask 0000` in a Bash shell and runs `touch script.sh`. What permission mode does `ls -l script.sh` display, and can `script.sh` be executed directly?
`ls -l script.sh` displays **`-rw-rw-rw-` (`0666`)**, **not** `0777`, so `script.sh` is **not executable**. Because regular file creation starts from maximum `0666`, `umask` can only remove permissions; it can never add execute bits to newly created regular files (use `chmod +x` afterward).
:::

:::warning Common `umask` configuration pitfalls
- **Relying on post-creation `chmod` inside a nightly batch script**: leaves a window where newly created sensitive files are world-readable; set `umask 027` before opening output files.
- **Editing `~/.bashrc` for a user while the failing job runs under systemd**: systemd services ignore interactive Bash dotfiles; set `UMask=0027` in the unit drop-in or `umask 027` inside the script.
- **Using decimal subtraction on odd `umask` values**: for `umask 0037`, new files become `0640`, not `0629` or `0630`; compute bitwise AND with `~umask` or verify directly with `touch` + `ls -l`.
- **Testing `umask` inside your current `root` shell instead of a fresh login shell**: always prove persistence using `su -l <user>` or `sudo -iu <user>` with real test files and directories.
:::

:::exam-lens EX200 objective rhc-8.2 default permissions & umask checklist
- Calculate resulting file (`0666 & ~umask`) and directory (`0777 & ~umask`) modes for common masks (`002`, `022`, `027`, `077`, `007`) and odd-digit edge cases.
- Persist `umask` cleanly across `~/.bashrc`, `/etc/profile.d/*.sh`, `/etc/login.defs`, scripts, and systemd `UMask=` unit drop-ins.
- Prove actual creation modes for both files and directories inside a fresh login shell as the target user.
:::
