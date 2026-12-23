---
id: lfcs-l-028
exam: lfcs
objective_ids:
- lfcs-essential-commands-5
lang: en
title: Find and resolve disk-space pressure by filesystem
summary: Separate block exhaustion from inode exhaustion, locate large consumers safely, and choose a durable cleanup
  or capacity response.
origin: ai-draft
sources:
- url: https://www.man7.org/linux/man-pages/man1/df.1.html
  title: df(1) GNU coreutils manual page
  checked: '2026-12-13'
  expect:
  - "report file system space usage"
  - "df displays the amount of space available on the file system"
- url: https://man7.org/linux/man-pages/man1/du.1.html
  title: du(1) GNU coreutils manual page
  checked: '2026-12-13'
  expect:
  - estimate file space usage
  - Summarize device usage of the set of FILEs
- url: https://www.man7.org/linux/man-pages/man1/df.1.html#OPTIONS
  title: "GNU df output fields"
  checked: '2026-12-23'
  expect:
  - "field_list"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief Log writes fail on a full filesystem
A monitoring server rejects new log files and reports that its root filesystem has no available space. The dashboard shows several large directories, but an operator is unsure whether the failure is caused by data blocks, inode exhaustion, deleted files still held open, or a full separate mount. The change ticket asks for a safe diagnosis and a cleanup plan that preserves audit evidence.
:::

## Block use, inode use and directory estimates

### Start with the filesystem that contains the failing path

Disk-space diagnosis begins with the path that failed. `df` reports usage for mounted filesystems. Passing a directory such as `/var/log` asks about the filesystem containing that path, which may be different from the one containing `/`. A host can have free space overall while one small dedicated mount is full. Record the mount point, available space, and percentage for the failing path before searching for large files.

Human-readable output is convenient for operators, but consistent units are better for comparisons and automation. GNU `df -h` uses readable units. `df -P` requests a portable line-oriented format that is easier to parse in scripts. `df -i` reports inode usage rather than data blocks. Inodes represent filesystem objects. A filesystem can have available data blocks and still fail to create files when it has no free inodes, often because a workload created many tiny files.

`df` describes the filesystem's accounting, not an inventory of which directory owns the space. `du` estimates space used by files and directories it can traverse. Its results can differ from `df` because of permissions, mount boundaries, hard links, allocated blocks, sparse files, and open-but-deleted files. Use both commands for different questions: `df` identifies the constrained filesystem, and `du` helps locate visible directory consumers.

### Blocks, inodes, and allocated space

A regular file has a logical length, but the filesystem allocates storage in blocks. Sparse files can have a large apparent size while using fewer allocated blocks. Conversely, filesystem metadata and allocation overhead mean directory totals do not always equal the filesystem's used figure. `du` reports device usage by default; `du --apparent-size` asks for logical size instead. Choose the measure that answers the incident question.

Inode exhaustion is distinct from byte exhaustion. Millions of small cache entries can consume inodes while using modest capacity. Check `df -i` for the relevant mount. Then locate high file counts by directory, using bounded traversal and respecting permissions. Do not delete files simply because the inode percentage is high. Determine which application owns them and whether they can be regenerated or expired safely.

A deleted file can continue consuming blocks while a process keeps its file descriptor open. It no longer appears in ordinary directory traversal, so `du` may not account for it even as `df` remains high. Identify the process holding the deleted descriptor using approved host tools, then ask whether a controlled service restart or application-specific reopen procedure is safe. Removing more files will not release those blocks until the descriptor closes.

### Investigate without making the incident worse

Large recursive scans can add I/O load on an already stressed host. Start with a few relevant paths and limit the traversal to the filesystem in question. `du -x` stays on one filesystem. `du --max-depth=1` gives a directory-level summary that helps narrow the search without producing a line for every file. Run privileged reads only when necessary and protect output that may contain sensitive path names.

Before deleting anything, identify ownership, retention requirements, and whether a process is actively writing the file. Logs may be subject to retention or incident-evidence policies. Prefer the owning application's supported rotation, vacuum, cache purge, or retention mechanism. Deleting a pathname does not necessarily free space immediately if a process still has it open. Truncating a live log through an arbitrary method can also disrupt writers or destroy evidence.

Compare current usage with normal growth and recent deployments. A sudden change may indicate a loop, runaway debug logging, a failed rotation job, or a batch that generated unexpected files. Freeing space can restore service, but a durable response addresses the source and establishes monitoring or capacity controls.

## Find which filesystem is under pressure

The monitoring server reports write failures under `/var/log/collector`. First check the filesystem that contains the exact path and then check inode availability:

```sh
df -h /var/log/collector
df -i /var/log/collector
findmnt -T /var/log/collector
```

The `findmnt` command helps connect the path with its mount. If block usage is high, summarize top-level directories on that filesystem without crossing into other mounts:

```sh
sudo du -x -h --max-depth=1 /var
sudo du -x -h --max-depth=1 /var/log
```

If inode usage is the constraint, use a count-oriented inspection on likely directories rather than assuming the largest byte total is responsible. Account for access errors and avoid traversing network or pseudo filesystems unintentionally. Capture the command, time, mount, and result in the ticket. Repeat the measurement after any cleanup to establish that the intended filesystem recovered.

Suppose `/var/log/collector/archive` accounts for most visible usage. Check the service's rotation policy, file ages, and retention requirement. If old archives are approved for removal, use the service owner’s documented cleanup path. If current logs are growing rapidly, correct the logging level or rotation configuration first. Do not remove arbitrary files from `/var/lib`, because database and package-manager state may be critical even when it is large.

If `df` reports substantially more space used than visible `du` totals, investigate deleted-open files. Use the platform's process inspection tooling to find open descriptors marked deleted. Confirm the process and file, then use the application's supported reopen signal or an approved restart. Recheck `df` after the descriptor closes. This mismatch can also arise from permissions that prevent `du` from reading directories, so distinguish a measurement gap from a deleted file.

Choose a response based on the evidence:

| Observation | Likely direction | Safe next check |
|---|---|---|
| `df` blocks full and `du` finds a large directory | Visible data consumer | Confirm owner, retention, and rotation policy |
| `df -i` full while block space remains | Excessive file count | Find the directory with many small entries |
| `df` much higher than visible `du` | Open deleted files or unreadable paths | Inspect open descriptors and traversal permissions |
| Root mount healthy but one application mount full | Separate filesystem boundary | Scope investigation to that mount and workload |
| Apparent size differs from allocated usage | Sparse files or allocation effects | Compare default `du` with `--apparent-size` |

When deleting approved files, prefer a narrow path and an age or retention rule that has been reviewed. Avoid broad patterns evaluated from the wrong working directory. Keep a record of what was removed and by whose authority. If safe cleanup cannot restore headroom, escalate capacity through the storage owner and address the workload's growth rate. A filesystem expansion without fixing a runaway writer can delay, rather than resolve, the next outage.

After recovery, confirm the application can create its expected files, check service logs for continued errors, and set an alert before the filesystem reaches the same threshold. If the event involved audit data, document its disposition and retention basis. A useful report states whether blocks or inodes were exhausted, which path or process caused the pressure, how service was restored, and what control will prevent recurrence.

The GNU coreutils `df` manual supports choosing a fixed output column list for comparing multiple snapshots. Query the actual application path because an apparently similar path can reside on a different mount. The fields below distinguish block usage and inode availability in one report. A nearly full inode table can prevent a new file from being created even when many data blocks remain. Capture the same columns before and after any approved cleanup.

```console
$ df --output=source,pcent,iavail,itotal,target /var/log/collector
```

## Deleted open files and misleading totals

- **Running `du /` before identifying the affected mount.** Start with `df` on the failing path, then search within that filesystem.
- **Assuming free blocks mean files can be created.** Check inode availability with `df -i` when many small files are plausible.
- **Deleting the largest directory without checking its owner.** Confirm retention, application state, and an approved cleanup method.
- **Expecting `du` to show every block that `df` counts.** Investigate open deleted files, unreadable directories, and mount boundaries.
- **Crossing into other filesystems during a scan.** Use a filesystem boundary option such as `du -x` when scoping an incident.
- **Treating a one-time cleanup as the full fix.** Correct growth, rotation, or capacity planning and verify the service recovers.

:::exam-lens Choose the right measurement
- Use `df` on the failed path to identify its filesystem and available capacity.
- Distinguish block exhaustion from inode exhaustion.
- Use scoped `du` results to locate visible consumers without confusing them with filesystem totals.
- Explain why deleted files held open by a process can keep space allocated.
- Select cleanup actions that preserve service state and required records.
:::

## Verify recovered usable capacity

- `df` reports filesystem usage, while `du` estimates visible directory consumption.
- A full inode table can prevent file creation even when blocks remain.
- Mount boundaries, permissions, sparse files, and open deleted files can cause totals to differ.
- Investigate the path, owner, and retention policy before removing data.
- Verify recovery and control the workload that caused the growth.
