---
id: rhcsa-l-8.4
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-8.4]
lang: en
title: "SELinux modes, contexts, and file labelling"
summary: "Set SELinux enforcing and permissive modes, list and identify contexts, and restore default file contexts."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/restorecon.8.html
    title: "restorecon manual page (man7.org)"
    checked: 2026-12-11
    expect: ["restore file(s) default SELinux security contexts", "correct inconsistent labels"]
  - url: https://man7.org/linux/man-pages/man8/semanage.8.html
    title: "semanage manual page (man7.org)"
    checked: 2026-12-11
    expect: ["SELinux Policy Management", "semanage"]
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/using_selinux/troubleshooting-problems-related-to-selinux
    title: "RHEL 10 SELinux denial troubleshooting"
    checked: 2026-12-23
    expect:
      - "matchpathcon"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Web Outage Ticket: Apache 403 Forbidden Under SELinux Enforcing
After an operator moved `index.html` from `/root/staging/` into `/var/www/html/`, Apache (`httpd`) runs cleanly yet returns `HTTP 403 Forbidden` even though file ownership (`root:root`) and POSIX permissions (`0644`) look identical to working pages. Disabling SELinux is strictly forbidden in production and fails EX200 immediately. You must inspect SELinux modes, read file and process contexts with `-Z`, trace AVC denials in audit logs, and restore policy-correct labels cleanly with `restorecon`.
:::

## SELinux modes: Enforcing, Permissive, and persistent boot config

**Security-Enhanced Linux (SELinux)** implements **Mandatory Access Control (MAC)** within the Linux kernel alongside ordinary Unix access checks. Even if a file is `0644` or `0777`, SELinux denies access unless policy explicitly permits the **source process type** to perform the requested operation on the **target file/port type**.

| SELinux mode | Enforcement behavior | Appropriate operational use |
|---|---|---|
| **Enforcing (`1`)** | Blocks unauthorized actions and logs AVC denials | Expected when enforcing mode is specified |
| **Permissive (`0`)** | Allows actions while still logging AVC denials | Short-lived troubleshooting only |
| **Disabled** | SELinux completely off (requires kernel boot param + full relabel on re-enable) | Avoid on RHEL 10 |

- **Inspect live and boot modes**: `getenforce` (prints `Enforcing` or `Permissive`) and `sestatus` (prints mode, config file mode, and active policy `targeted`).
- **Switch runtime mode temporarily**: `sudo setenforce 0` (Permissive) or `sudo setenforce 1` (Enforcing).
- **Persist boot mode**: edit **`SELINUX=enforcing`** inside **`/etc/selinux/config`** (never leave `SELINUX=permissive` in `/etc/selinux/config` when an exam prompt requires Enforcing across reboots).

## Reading SELinux security contexts (`user:role:type:level`)

SELinux uses contexts for processes, files, directories and policy port labels (in RHEL's default `targeted` policy, the third field, **type** ending in `_t`, drives virtually all rules):

```text
system_u:object_r:httpd_sys_content_t:s0
  user     role          type        level
```

Inspect labels directly across the system using the **`-Z`** flag:

- `ls -Z /var/www/html/index.html` (file context)
- `ps -eZ | grep httpd` (process domain, e.g., `httpd_t`)
- `id -Z` (current shell user domain, e.g., `unconfined_t`)
- `ss -tlnpZ` (listening sockets with process SELinux contexts)

### Why `mv` breaks SELinux labels while `cp` preserves policy

Use the resulting label to diagnose file deployment changes:
- **`cp /root/staging/index.html /var/www/html/`** creates a **brand-new file** inside `/var/www/html/`, so it **inherits the destination directory's context** (`httpd_sys_content_t`).
- **`mv /root/staging/index.html /var/www/html/`** moves the existing inode along with its **original label** (`admin_home_t`), which `httpd_t` is forbidden from reading. (Extracting `tar` archives with `--selinux` can similarly carry old source labels.)

## Restoring default policy labels with `restorecon`

Whenever a path already has a matching policy rule (such as `/var/www/html`, `/home/*/.ssh`, or `/etc/shadow`), **`restorecon`** resets labels back to the exact policy default safely:

```bash
# Preview what restorecon would change without writing (-n dry-run, -v verbose)
sudo restorecon -Rvn /var/www/html

# Apply policy labels recursively and inspect the updated context
sudo restorecon -Rv /var/www/html
ls -Z /var/www/html/index.html
# Output: unconfined_u:object_r:httpd_sys_content_t:s0 /var/www/html/index.html
```

Verify which context SELinux policy expects for any path using `matchpathcon /var/www/html/index.html`. If `matchpathcon` returns `default_t` (for example on a brand-new custom directory like `/opt/appdata`), `restorecon` alone cannot fix it until you register a persistent custom mapping with `semanage fcontext` (covered in the next lesson).

## Reading AVC denials instead of guessing

Every SELinux denial is logged as an **AVC (Access Vector Cache)** message in `/var/log/audit/audit.log` (and summarized in `journald` if `setroubleshoot-server` is installed):

```bash
# Show recent SELinux AVC denials in human-readable form
sudo ausearch -m avc -ts recent

# Or inspect human-friendly recommendations via sealert (if setroubleshoot-server installed)
sudo sealert -a /var/log/audit/audit.log
```

A single AVC line tells you the exact diagnosis in five fields: `comm="httpd"`, `scontext=...:httpd_t:s0`, `tcontext=...:admin_home_t:s0`, `tclass=file`, `denied { read }`. Notice how that single log line eliminates all guesswork: it names the exact daemon (`httpd_t`), the offending target label (`admin_home_t`), and the exact rejected syscall (`read`), telling you immediately whether `restorecon`, `semanage fcontext`, `semanage port`, or a targeted Boolean resolves the incident without ever leaving SELinux Enforcing mode.

## Complete Apache 403 triage and verification workflow

```bash
# 1. Confirm SELinux is Enforcing and reproduce the 403
getenforce
curl -I http://localhost/index.html

# 2. Compare process domain vs file context and check recent AVC denials
ps -eZ | grep httpd | head -n 3
ls -Z /var/www/html/index.html
sudo ausearch -m avc -ts recent | tail -n 10

# 3. Restore policy labels recursively and retest while staying Enforcing
sudo restorecon -Rv /var/www/html
ls -Z /var/www/html/index.html
curl -I http://localhost/index.html
```

## Compare a specific file label with its path's policy default

The Red Hat SELinux troubleshooting guide demonstrates `matchpathcon` when checking whether a web file has the type expected for its pathname. Look up both the effective label and the expected default before restoring the context. A copied file can receive the destination directory's applicable context, while moving an existing inode within one filesystem ordinarily retains its label. Copy flags, filesystem boundaries and existing destination files can change those details, so verify the resulting label rather than relying on the command name.

```console
$ ls -Z /var/www/html/index.html
$ matchpathcon -V /var/www/html/index.html
$ sudo restorecon -n -v /var/www/html/index.html
```

The last line previews the proposed relabel without changing it. Compare the reported context difference with the intended web server content path. If the site deliberately uses a custom tree, confirm the existing file-context rule before assuming the stock type is correct. If the verification finds no mismatch, inspect the process domain, ordinary path access and the exact operation in the audit record. A legitimate denial can be caused by an independent filter or policy even when the expected file type is present.

Retest the authorized HTTP request with SELinux enforcing after the correction. Collect the timestamp and inspect the audit window for the specific process, path and permission that originally failed. The absence of a log line is only meaningful alongside successful access and working audit collection. Keep the change limited to the approved read-only content directory. A writable upload path can have a different file label and needs a separate policy review.

:::predict Predict before checking: you create `/root/logo.png` (which receives `admin_home_t`), then run `mv /root/logo.png /var/www/html/logo.png` and `cp /root/logo.png /var/www/html/logo2.png` (assuming a second copy existed). Which file works immediately in Apache under SELinux Enforcing, and how do you fix the broken one?
The **copied (`cp`)** file inherits `httpd_sys_content_t` from `/var/www/html` and works immediately. The **moved (`mv`)** file keeps `admin_home_t` and returns HTTP 403 until you run **`sudo restorecon -v /var/www/html/logo.png`**.
:::

:::warning Common SELinux mode and labeling pitfalls
- **Setting `setenforce 0` or `SELINUX=disabled` to silence an error**: fails security audits and EX200 immediately; keep Enforcing active and fix the label.
- **Editing `/etc/selinux/config` without checking `getenforce` (or vice versa)**: `setenforce` changes runtime only; `/etc/selinux/config` controls boot persistence. Verify **both**.
- **Using temporary `chcon` instead of `restorecon` / `semanage fcontext`**: `chcon` labels disappear on the next `restorecon` or filesystem relabel.
- **Checking only `ls -l` when Apache returns 403**: POSIX mode `0644` passes DAC while SELinux blocks `admin_home_t`; always check `ls -Z` and `ausearch -m avc -ts recent`.
:::

:::exam-lens EX200 objective rhc-8.4 SELinux modes & labeling checklist
- Check and set runtime (`getenforce`, `sestatus`, `setenforce 0/1`) and persistent boot SELinux modes (`/etc/selinux/config`).
- Read `user:role:type:level` labels across files (`ls -Z`), processes (`ps -eZ`), users (`id -Z`), and sockets (`ss -Z`), and understand `mv` vs `cp` label behavior.
- Diagnose AVC denials (`ausearch -m avc -ts recent`, `sealert`, `/var/log/audit/audit.log`) and restore default contexts cleanly with `restorecon -Rv` and `matchpathcon`.
:::
