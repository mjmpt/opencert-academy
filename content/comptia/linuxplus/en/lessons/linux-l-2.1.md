---
id: linux-l-2.1
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-2.1]
lang: en
title: "Files and directories: permissions, ownership, links, and find"
summary: "Manage files and directories with ls, chmod, chown, stat, links, and find, and diagnose permission denied errors precisely."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/chmod.1.html
    title: "chmod manual page (man7.org)"
    checked: 2026-12-09
    expect: ["permissions"]
  - url: https://man7.org/linux/man-pages/man1/stat.1.html
    title: "stat manual page (man7.org)"
    checked: 2026-12-09
    expect: ["display file or file system status", "size"]
  - url: https://man7.org/linux/man-pages/man1/find.1.html
    title: "find manual page (man7.org)"
    checked: 2026-12-09
    expect: ["search for files", "expression"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A deployment ticket reports permission denied when the application tries to write its log file, while the operations team can write to the same path without trouble. The administrator must inspect the file mode and ownership, the directory execute permission that gates access to names inside it, and the group membership of the service account. A second request asks for files older than thirty days in the uploads area, with names that may contain spaces, so a hand typed loop is not acceptable. The ticket must end with a corrected command sequence and a short explanation a junior administrator can reuse.

## What you need to know

### Core ideas for this ticket


**File types and modes**: Regular files, directories, and links are distinguished by the first character of the ls mode, and the following nine permission characters form owner, group, and others triplets for read, write, and execute. Directories need execute permission to reach named files inside them, a point juniors often miss when read appears set. Read modes as type plus three triplets, owner then group then others.

**Numeric chmod**: chmod accepts symbolic forms such as g+w and numeric forms such as 750, where each digit sums read as 4, write as 2, and execute as 1 for one class. The setgid bit in the leading digit, shown as an s in the group execute position, makes new files inherit the directory group. Use stat to confirm the numeric mode after chmod.

**Ownership with chown**: chown changes the owner and optionally the group, using forms such as user:group or -R for recursive directory trees. Recursive ownership changes are powerful and should follow a find listing of affected paths, because a wrong target can break service accounts across a tree. Preview recursive changes with find before chown.

| Need | Tool | Safe form |
|---|---|---|
| See mode and owner | ls -l or stat | stat proves numeric mode and inode |
| Change mode | chmod | 750 for owner filled directory |
| Change owner | chown -R | Preview targets with find |
| Act on old files | find -mtime | -print0 with xargs -0 |

### How the pieces fit together

**Hard and symbolic links**: A hard link is another name for the same inode and shares data and metadata, while a symbolic link stores a path string that is resolved at use time. Hard links cannot cross filesystems or link directories normally, while symlinks can dangle when their target moves. Choose hard links for same filesystem aliases and symlinks for path redirection.

**Finding files**: find walks a directory tree testing expressions for name, type, age, size, and ownership, then can act with -exec or -print0. The -mmin and -mtime tests distinguish minutes from periods, and -print0 with xargs -0 handles names with spaces safely. Use find with -print0 for scripted actions.

**The stat command**: stat reports size, blocks, inode, links, ownership, and access, modification, and change times in one view. Access time, modification time, and status change time answer different questions, and confusing them produces wrong conclusions about recent edits. Quote atime, mtime, and ctime separately in tickets.

Work in a fixed order: confirm the ticket symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because Linux tools often report different layers at once. A service can be enabled yet inactive, a filesystem can be mounted yet full, and a route can exist while the neighbour is down. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.

### Reading output and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a mount that is not in the boot configuration, a service that is enabled but not started, or a rule added to the wrong runtime set will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the parent directory of a new mount, the other users in a group you modified, or the other zones on the same firewall host.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Inspect the file and its parent directory, list the uploads older than thirty days using a null delimited stream that survives spaces, then apply the group and mode correction.

```bash
stat /srv/app/logs/app.log
ls -ld /srv/app/logs
find /srv/app/uploads -type f -mtime +30 -print0 | xargs -0 ls -l
sudo chgrp applog /srv/app/logs/app.log
sudo chmod 664 /srv/app/logs/app.log
```

stat gives the files inode, size, owner, group, and the full numeric mode, while ls -ld on the parent directory shows whether the service account has execute permission on the directory itself, without which the file mode is unreachable. The find command limits itself to regular files older than thirty periods because -mtime +30 rounds down to whole days, and piping through -print0 and xargs -0 passes each filename as one argument even when it contains spaces. Only after that inspection does the change apply chgrp to the application log group and chmod 664 so the group that owns the log can write it. Verification repeats stat and tries the write as the service account with sudo -u, because root testing hides permission faults. The ticket conclusion then states the exact fault: the file group differed from the service group and the group write bit was absent, while directory execute permission was already correct. That level of specificity is what scenario questions reward, since options that only chmod the file, or only recurse the whole tree, fix less than the ticket requires and risk wider changes than intended.

## Common pitfalls

- **Forgetting directory execute permission.** A readable file inside a directory without search permission still returns permission denied.
- **chmod 777 as a shortcut.** It hides the ownership fault and creates a security finding.
- **Deleting with find based on a glob.** Shell glob expansion breaks on spaces and can expand nothing or everything.
- **Confusing atime with mtime.** Access time tracks reads, modification time tracks content writes.
- **Recursing chown without preview.** List affected paths with find first, especially under service homes.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For files and directories: permissions, ownership, links, and find, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- File types and modes: Read modes as type plus three triplets, owner then group then others.
- Numeric chmod: Use stat to confirm the numeric mode after chmod.
- Ownership with chown: Preview recursive changes with find before chown.
- Hard and symbolic links: Choose hard links for same filesystem aliases and symlinks for path redirection.
- Finding files: Use find with -print0 for scripted actions.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
