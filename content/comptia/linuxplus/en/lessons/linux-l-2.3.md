---
id: linux-l-2.3
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-2.3]
lang: en
title: "Processes and jobs: ps, top, signals, and background work"
summary: "Inspect and control processes with ps and top, send signals safely, and manage foreground and background shell jobs."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/ps.1.html
    title: "ps manual page (man7.org)"
    checked: 2026-12-09
    expect: ["processes"]
  - url: https://man7.org/linux/man-pages/man1/top.1.html
    title: "top manual page (man7.org)"
    checked: 2026-12-09
    expect: ["top", "tasks"]
  - url: https://man7.org/linux/man-pages/man1/tmux.1.html
    title: "tmux manual page (man7.org)"
    checked: 2026-12-09
    expect: ["terminal multiplexer", "windows"]
  - url: https://man7.org/linux/man-pages/man1/ps.1.html#STANDARD_FORMAT_SPECIFIERS
    title: "procps-ng process and terminal group fields"
    checked: 2026-12-23
    expect:
      - "process group ID"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A slow deployment leaves two busy shell jobs
A deploy reports that the application server is running but responds slowly, and two administrators disagree about whether the host CPU or memory is at fault. The ticket needs a process listing with CPU and memory leaders, an explanation of the main application process state, and a decision about a stuck worker process that ignores normal termination requests. The same host runs a long report generation job from an interactive shell, raising the question of how to keep it running after logout and how to bring a background job back to the foreground for inspection.
:::

## Processes, shell jobs and signal behavior

### Job control and foreground state

**Process identity and state**: Each process has a PID, a parent PID, an owner, a state such as running, sleeping, or zombie, and a command name. A zombie is a finished child whose parent has not collected its exit status, so killing the zombie does nothing and the parent must be fixed or restarted. Read STAT and PPID together before signalling.

**Listing with ps**: ps aux gives a snapshot with CPU and memory percentages sorted by the viewer, while ps -ef shows parent relationships across the system. Options such as forest display the tree, which explains who started a suspicious process. Use ps -ef --forest for parentage questions.

**Live monitoring with top**: top refreshes a live view sorted by CPU by default, showing load average, memory totals, and per process percentages. Pressing keys such as 1 for per core views and M for memory sorting changes the question being answered, so state the sort in the ticket. Name the sort key when quoting top output.

| Question | Tool | Key fields |
|---|---|---|
| Who is using CPU? | top or ps aux | %CPU and command |
| Parent of a process? | ps -ef forest | PPID column |
| Stopped process? | jobs and STAT | T state in ps output |
| Survive logout? | tmux or nohup | Session persists after exit |

### Process snapshots and signal effects

**Signals**: Common signals include TERM for polite termination, KILL for immediate forced termination that cannot be caught, HUP for hangup handling, and INT for interrupt. Sending KILL first is discouraged because the process cannot clean up files, locks, or connections. Try TERM before KILL and verify the exit.

**Shell job control**: A plus sign and percent notation refer to the current and previous shell jobs, fg brings a stopped or background job forward, and bg resumes it in the background. Job control belongs to the interactive shell session and disappears when that shell exits unless nohup or a multiplexer is used. Explain fg and bg as shell session operations.

**Detached sessions**: nohup ignores hangup signals, redirection prevents output to a closed terminal, and tmux keeps a session alive on the server across logouts. These techniques suit long administrator jobs, while systemd services suit production daemons. Choose tmux or a service for jobs that matter.

## Distinguish a worker from its interactive job group

Snapshot the CPU leaders, show the process tree, take one batch frame from top, list shell jobs, and terminate the stuck worker politely by PID after identifying it.

```bash
ps aux --sort=-%cpu | head
ps -ef --forest | head -n 40
top -b -n 1 | head -n 15
jobs -l
kill -TERM 4210
```

Sorting ps by CPU percentage puts the loudest consumers first, while the forest view proves parentage for the application process and any helper it spawned, which matters when deciding what a restart will actually replace. The batch top frame adds load average and memory totals that a single ps line cannot show, and quoting the sort key keeps the evidence honest. jobs -l ties shell job numbers to PIDs for the interactive session, separate from system wide ps output. The kill command sends TERM, the polite signal that allows the worker to close files and release locks; only if the PID remains after a grace period and the ticket permits forced termination would KILL be justified. Zombies deserve a specific note in the ticket: a Z state process cannot be killed because it has already exited, and the remedy is to make its parent collect the status or restart the parent. Exam options often test that distinction alongside the TERM before KILL rule, the meaning of plus and percent in jobs output, and the difference between a shell job and a systemd managed daemon that survives logout by design.

### Include the process group in a targeted snapshot

For an interactive shell with job control, members of one pipeline normally share a process group. The job number in `jobs` is local to that shell. The kernel process group ID is visible outside the shell, so use it when correlating the command with output from the monitoring session. The procps-ng `ps` manual defines `pgid` and `tpgid`. The latter names the foreground group on the process's controlling terminal. Capture the working PIDs before considering signaling so a similarly named process from another deployment stays untouched.

```console
$ ps -p 4199,4210 -o pid,ppid,pgid,tpgid,stat,tty,comm
```

The PIDs belong to a simulated incident. A head process waiting for one worker can share the worker's PGID and yet be in a different state. A `T` state records a stopped or traced process, and a `Z` state records a dead process whose status has not been collected. Neither state alone tells you whether a systemd unit is healthy. Before sending a graceful signal, inspect parentage, start time, and arguments. If the process is managed by a unit, use its documented shutdown workflow to let its lifecycle policy handle related processes.

Compare at least two samples during the reported period. A busy `ps` entry can reflect CPU time over the process lifetime, while an interval collector shows a recent rate. A process doing delayed I/O can spend a large fraction of elapsed time waiting while using little CPU. Capture the timestamp for both process and service metrics and check whether the worker's failure correlates with the deployment's own completion log.

If the ticket is a shell cleanup, verify that the expected pipeline has gone from the initiating shell's `jobs` view and that its PIDs no longer refer to the same executable. If the actual issue is application latency, verify requests with a separate service check after the operator action.

```oca-lab
{
  "id": "linuxplus-2-3-process-check",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Distinguish shell and foreground process groups",
  "prompt": "Read-only terminal simulation. The sample worker is in a stopped background process group.",
  "promptText": "[learner@process-check ~]$",
  "hostTitle": "learner@process-check:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation. The sample worker is in a stopped background process group.",
  "commands": {
    "ps -p 4199,4210 -o pid,ppid,pgid,tpgid,stat,tty,comm": "    PID    PPID    PGID   TPGID STAT TT       COMMAND\n   4199    4001    4199    4001 T    pts/1    importer\n   4210    4199    4199    4001 T    pts/1    report-worker"
  },
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Show the two PIDs and their process group columns.",
      "hint": "Use the ps command above.",
      "accept": [
        "^ps\\s+\\-p\\s+4199,4210\\s+\\-o\\s+pid,ppid,pgid,tpgid,stat,tty,comm$"
      ]
    }
  ]
}
```

## PID reuse and misleading resource snapshots

- **Sending KILL as the first signal.** TERM gives the process a chance to clean up and usually succeeds.
- **Killing a zombie PID.** The process is already dead and waiting for its parent to reap it.
- **Quoting top without the sort key.** CPU sorted and memory sorted views name different leaders.
- **Assuming background jobs survive logout.** Interactive jobs end with the shell unless detached properly.
- **Killing by name while multiple matches exist.** Confirm the exact PID from ps output first.

:::exam-lens Read shell job and kernel process identifiers
Relate a job number to one shell and process identifiers to the system. Capture process state and ownership before deciding whether a signal is warranted.
:::

## Record the correct process and its outcome

- Process identity and state: Read STAT and PPID together before signalling.
- Listing with ps: Use ps -ef --forest for parentage questions.
- Live monitoring with top: Name the sort key when quoting top output.
- Signals: Try TERM before KILL and verify the exit.
- Shell job control: Explain fg and bg as shell session operations.
