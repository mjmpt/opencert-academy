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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A deploy reports that the application server is running but responds slowly, and two administrators disagree about whether the host CPU or memory is at fault. The ticket needs a process listing with CPU and memory leaders, an explanation of the main application process state, and a decision about a stuck worker process that ignores normal termination requests. The same host runs a long report generation job from an interactive shell, raising the question of how to keep it running after logout and how to bring a background job back to the foreground for inspection.

## What you need to know

### Core ideas for this ticket


**Process identity and state**: Each process has a PID, a parent PID, an owner, a state such as running, sleeping, or zombie, and a command name. A zombie is a finished child whose parent has not collected its exit status, so killing the zombie does nothing and the parent must be fixed or restarted. Read STAT and PPID together before signalling.

**Listing with ps**: ps aux gives a snapshot with CPU and memory percentages sorted by the viewer, while ps -ef shows parent relationships across the system. Options such as forest display the tree, which explains who started a suspicious process. Use ps -ef --forest for parentage questions.

**Live monitoring with top**: top refreshes a live view sorted by CPU by default, showing load average, memory totals, and per process percentages. Pressing keys such as 1 for per core views and M for memory sorting changes the question being answered, so state the sort in the ticket. Name the sort key when quoting top output.

| Question | Tool | Key fields |
|---|---|---|
| Who is using CPU? | top or ps aux | %CPU and command |
| Parent of a process? | ps -ef forest | PPID column |
| Stopped process? | jobs and STAT | T state in ps output |
| Survive logout? | tmux or nohup | Session persists after exit |

### How the pieces fit together

**Signals**: Common signals include TERM for polite termination, KILL for immediate forced termination that cannot be caught, HUP for hangup handling, and INT for interrupt. Sending KILL first is discouraged because the process cannot clean up files, locks, or connections. Try TERM before KILL and verify the exit.

**Shell job control**: A plus sign and percent notation refer to the current and previous shell jobs, fg brings a stopped or background job forward, and bg resumes it in the background. Job control belongs to the interactive shell session and disappears when that shell exits unless nohup or a multiplexer is used. Explain fg and bg as shell session operations.

**Detached sessions**: nohup ignores hangup signals, redirection prevents output to a closed terminal, and tmux keeps a session alive on the server across logouts. These techniques suit long administrator jobs, while systemd services suit production daemons. Choose tmux or a service for jobs that matter.

Good practice is to treat every change as a small experiment with a rollback thought through in advance. Note the current value before you touch it, prefer a dry run or a validation mode where the tool offers one, and keep a second terminal or session open when the change could affect remote access. After the change, verify from a fresh shell rather than the shell that made the change, because cached environment, loaded modules, and already open sessions can hide a mistake. Finish by confirming permissions, ownership, and persistence across the expected restart path.

### Reading output and choosing safely

Document the verification in plain terms that another administrator can audit. State the command, the relevant line of output, and the expected condition. Avoid copying a full screen of output into a ticket when a status field, a counter, or a single log line proves the point. If verification fails, the next step is to narrow the layer again rather than widening the change. Repeated broad changes destroy the evidence you need and are a favourite trap in scenario questions.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Snapshot the CPU leaders, show the process tree, take one batch frame from top, list shell jobs, and terminate the stuck worker politely by PID after identifying it.

```bash
ps aux --sort=-%cpu | head
ps -ef --forest | head -n 40
top -b -n 1 | head -n 15
jobs -l
kill -TERM 4210
```

Sorting ps by CPU percentage puts the loudest consumers first, while the forest view proves parentage for the application process and any helper it spawned, which matters when deciding what a restart will actually replace. The batch top frame adds load average and memory totals that a single ps line cannot show, and quoting the sort key keeps the evidence honest. jobs -l ties shell job numbers to PIDs for the interactive session, separate from system wide ps output. The kill command sends TERM, the polite signal that allows the worker to close files and release locks; only if the PID remains after a grace period and the ticket permits forced termination would KILL be justified. Zombies deserve a specific note in the ticket: a Z state process cannot be killed because it has already exited, and the remedy is to make its parent collect the status or restart the parent. Exam options often test that distinction alongside the TERM before KILL rule, the meaning of plus and percent in jobs output, and the difference between a shell job and a systemd managed daemon that survives logout by design.

## Common pitfalls

- **Sending KILL as the first signal.** TERM gives the process a chance to clean up and usually succeeds.
- **Killing a zombie PID.** The process is already dead and waiting for its parent to reap it.
- **Quoting top without the sort key.** CPU sorted and memory sorted views name different leaders.
- **Assuming background jobs survive logout.** Interactive jobs end with the shell unless detached properly.
- **Killing by name while multiple matches exist.** Confirm the exact PID from ps output first.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For processes and jobs: ps, top, signals, and background work, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Process identity and state: Read STAT and PPID together before signalling.
- Listing with ps: Use ps -ef --forest for parentage questions.
- Live monitoring with top: Name the sort key when quoting top output.
- Signals: Try TERM before KILL and verify the exit.
- Shell job control: Explain fg and bg as shell session operations.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
