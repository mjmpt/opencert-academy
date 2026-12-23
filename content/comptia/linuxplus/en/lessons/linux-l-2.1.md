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
  - url: https://man7.org/linux/man-pages/man1/namei.1.html
    title: "util-linux namei manual"
    checked: 2026-12-23
    expect:
      - "Use the long listing format"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A service loses write access to one log
A deployment ticket reports permission denied when the application tries to write its log file, while the operations team can write to the same path without trouble. The administrator must inspect the file mode and ownership, the directory execute permission that gates access to names inside it, and the group membership of the service account. A second request asks for files older than thirty days in the uploads area, with names that may contain spaces, so a hand typed loop is not acceptable. The ticket must end with a corrected command sequence and a short explanation a junior administrator can reuse.
:::

## Mode bits, identity and path traversal

### Ownership and mode bits

**File types and modes**: Regular files, directories, and links are distinguished by the first character of the ls mode, and the following nine permission characters form owner, group, and others triplets for read, write, and execute. Directories need execute permission to reach named files inside them, a point juniors often miss when read appears set. Read modes as type plus three triplets, owner then group then others.

**Numeric chmod**: chmod accepts symbolic forms such as g+w and numeric forms such as 750, where each digit sums read as 4, write as 2, and execute as 1 for one class. The setgid bit in the leading digit, shown as an s in the group execute position, makes new files inherit the directory group. Use stat to confirm the numeric mode after chmod.

**Ownership with chown**: chown changes the owner and optionally the group, using forms such as user:group or -R for recursive directory trees. Recursive ownership changes are powerful and should follow a find listing of affected paths, because a wrong target can break service accounts across a tree. Preview recursive changes with find before chown.

| Need | Tool | Safe form |
|---|---|---|
| See mode and owner | ls -l or stat | stat proves numeric mode and inode |
| Change mode | chmod | 750 for owner filled directory |
| Change owner | chown -R | Preview targets with find |
| Act on old files | find -mtime | -print0 with xargs -0 |

### Links, directories and file discovery

**Hard and symbolic links**: A hard link is another name for the same inode and shares data and metadata, while a symbolic link stores a path string that is resolved at use time. Hard links cannot cross filesystems or link directories normally, while symlinks can dangle when their target moves. Choose hard links for same filesystem aliases and symlinks for path redirection.

**Finding files**: find walks a directory tree testing expressions for name, type, age, size, and ownership, then can act with -exec or -print0. The -mmin and -mtime tests distinguish minutes from periods, and -print0 with xargs -0 handles names with spaces safely. Use find with -print0 for scripted actions.

**The stat command**: stat reports size, blocks, inode, links, ownership, and access, modification, and change times in one view. Access time, modification time, and status change time answer different questions, and confusing them produces wrong conclusions about recent edits. Quote atime, mtime, and ctime separately in tickets.

## Inspect the whole path and change one log

Inspect the file and its parent directory, list the uploads older than thirty days using a null delimited stream that survives spaces, then apply the group and mode correction.

```bash
stat /srv/app/logs/app.log
ls -ld /srv/app/logs
find /srv/app/uploads -type f -mtime +30 -exec ls -l -- {} +
sudo chgrp applog /srv/app/logs/app.log
sudo chmod 0660 /srv/app/logs/app.log
```

stat gives the files inode, size, owner, group, and the full numeric mode, while ls -ld on the parent directory shows whether the service account has execute permission on the directory itself, without which the file mode is unreachable. The find command limits itself to regular files whose age rounded down to completed 24-hour periods is greater than 30. The -exec form passes each filename as one argument even when it contains spaces. Only after that inspection does the change apply chgrp to the application log group and chmod 0660 so the group that owns the log can write it. Verification repeats stat and tries the write as the service account with sudo -u, because root testing hides permission faults. The ticket conclusion then states the exact fault: the file group differed from the service group and the group write bit was absent, while directory execute permission was already correct. That level of specificity is what scenario questions reward, since options that only chmod the file, or only recurse the whole tree, fix less than the ticket requires and risk wider changes than intended.

### Verify every component in the path

The util-linux `namei -l` report lists the name, mode and owner of each component, including any symlink that redirects the lookup. Compare the effective groups of the running service with each directory, beginning at the root. A group can have write access to the log file and still lack search permission on one ancestor. In that case, the file's permissions are irrelevant until the path can be traversed.

```console
$ namei -l /srv/app/logs/app.log
$ sudo -u reportsvc test -w /srv/app/logs/app.log
```

The account name `reportsvc` is illustrative. Substitute the service identity from the unit configuration, and verify any supplemental groups or sandbox restrictions that affect its running process. A `test -w` result for a separate process is a useful diagnostic. A test write by the application itself is stronger evidence when the service has an additional mount namespace or security policy. Use the smallest permitted log entry during the change window so you can remove or account for it in downstream reporting.

The old file listing also needs an empty-result check. GNU xargs normally runs its command once even if it reads no filenames. That can make a bare `ls -l` show the operator's current directory. With GNU find, `-exec ls -l -- {} +` avoids a separate pipeline and never calls the command if there are no matches. Keep the listing operation separate from deletion until the retained files have been reviewed.

If the service rotates its log, repairing the current file alone can be temporary. Identify how the next log is created and whether its intended group is inherited from the directory or set by a rotation rule. Test one approved rotation and inspect the new file before closing an incident described as fixed permanently.

```oca-lab
{
  "id": "linuxplus-2-1-log-check",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Trace ownership through every directory",
  "prompt": "Read-only terminal simulation. The log lives beneath a group-searchable directory.",
  "promptText": "[learner@log-check ~]$",
  "hostTitle": "learner@log-check:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation. The log lives beneath a group-searchable directory.",
  "commands": {
    "namei -l /srv/app/logs/app.log": "f: /srv/app/logs/app.log\ndrwxr-xr-x root root   /\ndrwxr-xr-x root root   srv\ndrwxr-xr-x root root   app\ndrwxr-x--- root applog logs\n-rw-r----- root root   app.log"
  },
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Show mode and owner for each component of the log path.",
      "hint": "Use namei -l with the full absolute path.",
      "accept": [
        "^namei\\s+\\-l\\s+/srv/app/logs/app\\.log$"
      ]
    }
  ]
}
```

## Recursive mode changes and empty find results

- **Forgetting directory execute permission.** A readable file inside a directory without search permission still returns permission denied.
- **chmod 777 as a shortcut.** It hides the ownership fault and creates a security finding.
- **Deleting with find based on a glob.** Shell glob expansion breaks on spaces and can expand nothing or everything.
- **Confusing atime with mtime.** Access time tracks reads, modification time tracks content writes.
- **Recursing chown without preview.** List affected paths with find first, especially under service homes.

:::exam-lens Directory search and file access
Check search permission for every parent directory before changing file mode. Apply the smallest owner, group, ACL or mode correction for the documented service identity.
:::

## Prove the service can append

- File types and modes: Read modes as type plus three triplets, owner then group then others.
- Numeric chmod: Use stat to confirm the numeric mode after chmod.
- Ownership with chown: Preview recursive changes with find before chown.
- Hard and symbolic links: Choose hard links for same filesystem aliases and symlinks for path redirection.
- Finding files: Use find with -print0 for scripted actions.
