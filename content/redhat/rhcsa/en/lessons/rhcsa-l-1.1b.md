---
id: rhcsa-l-1.1b
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-1.1]
lang: en
title: "Shell syntax, jobs, and history for exam-speed work"
summary: "Issue commands with correct syntax under time pressure, manage foreground and background jobs, and reuse history safely."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Bash", "shell"]
  - url: https://man7.org/linux/man-pages/man1/ps.1.html
    title: "ps manual page (man7.org)"
    checked: 2026-12-11
    expect: ["processes"]
  - url: https://man7.org/linux/man-pages/man1/bash.1.html#JOB_CONTROL
    title: "GNU Bash job control reference"
    checked: 2026-12-23
    expect:
      - "job control"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident Ticket: Runaway Find & Tangled Admin Shells
You inherit an alert on a sluggish RHEL 10 application host with multiple open operator sessions from the previous shift. One background `find /` loop is saturating disk IO, another shell is stuck at a `>` secondary prompt with a half-typed `rm` command, and you need to re-run yesterday's verified patching report against a different target path. Under EX200 time pressure, accurate shell syntax, per-shell job control, and disciplined history inspection prevent self-inflicted outages.
:::

## Escaping syntax traps and quoting cleanly in Bash

Bash parses a command line from left to right before executing anything. Most costly keyboard errors happen in four specific places:

- **Unclosed quotes or brackets (`>` prompt)**: when a single quote `'`, double quote `"`, or `$(` is left unclosed, Bash prints the `PS2` continuation prompt (`>`) waiting for more input. Pressing Enter repeatedly appends more commands into the broken string. Press **`Ctrl+C`** immediately to abort the line cleanly and retype it deliberately.
- **Single quotes vs double quotes**: single quotes (`'...'`) treat every character literally (disabling `$VAR` expansion, backticks, and globbing). Double quotes (`"..."`) preserve whitespace while still allowing `$VAR` and `$(...)` expansion.
- **The `--` end-of-options marker**: if a filename begins with a hyphen (for example `-badfile.log`), commands interpret it as an option flag unless you pass `--` first (`rm -- -badfile.log` or `grep -- -ERROR /var/log/app.log`).
- **Absolute paths vs relative paths**: saved `tmux` panes and switched user shells rarely share the same working directory. Always specify absolute paths (`/etc/fstab`, `/usr/local/bin/patch-report.sh`) when modifying system state, especially behind `sudo`.

### Fast shell line editing shortcuts

| Keystroke | Action in Bash (Emacs mode, default) | Practical situation |
|---|---|---|
| `Ctrl+C` | Send `SIGINT` / abort incomplete line | Escape `>` continuation prompt or cancel runaway command |
| `Ctrl+Z` | Send `SIGTSTP` (suspend foreground job) | Pause an active job to inspect files or free the prompt |
| `Ctrl+A` / `Ctrl+E` | Jump cursor to start / end of line | Prefix a forgotten `sudo ` or append `> out.log` |
| `Ctrl+U` / `Ctrl+K` | Cut from cursor to start / end of line | Clear a risky half-typed path before retyping |
| `Ctrl+R` | Reverse incremental history search | Recall an earlier command **into the edit buffer** before running |
| `Alt+.` (or `Esc .`) | Insert the last argument of the previous command | Reuse a long path like `/etc/systemd/system/app.service` |

## Managing foreground, suspended, and background jobs

Every interactive Bash shell maintains its own **job table**. A job suspended in terminal 1 does **not** appear in `jobs` inside terminal 2, even though the kernel tracks the underlying process globally in `ps`.

| Command | Scope | Behavior |
|---|---|---|
| `command &` | Current shell | Starts the job in the background and prints `[job_id] PID` |
| `jobs -l` | Current shell | Lists job numbers (`%1`, `%2`), status (`Running`, `Stopped`), and PIDs |
| `fg %1` | Current shell | Brings job 1 back to the foreground |
| `bg %1` | Current shell | Resumes stopped job 1 in the background |
| `kill %1` / `kill -TERM <pid>` | Job or system PID | Sends graceful termination (`SIGTERM`, signal 15); use `-KILL` (9) only if process ignores `SIGTERM` |
| `nohup cmd > out.log 2>&1 &` | Current shell | Ignores `SIGHUP`. A login session manager can still stop the process at logout. |

Because `jobs` is shell-local, always pair it with a system-wide `ps` check before sending signals:

```bash
# 1. Identify IO/CPU hogs system-wide with owning user, PID, and full command line
ps -eo user,pid,ppid,stat,%cpu,%mem,cmd --sort=-%cpu | head -n 15

# 2. Inspect jobs belonging to your current shell
jobs -l

# 3. Rehearse cleanup on an owned child, then verify the shell collected its status
sleep 60 &
demo_pid=$!
ps -p "$demo_pid" -o pid,ppid,pgid,stat,comm
kill -TERM "$demo_pid"
wait "$demo_pid"
```

The demonstration signals its own `sleep` child. In a real incident, verify the owner, parent and command immediately before acting. Read `STAT` in the process snapshot: `R` is runnable, `S` is sleeping, `D` is uninterruptible sleep, `T` is stopped and `Z` is an exited child that has yet to be collected by its parent.

## Reusing shell history without inheriting stale targets

Bash stores session history in memory and appends it to `~/.bash_history` on clean exit (controlled by `HISTSIZE`, `HISTFILESIZE`, and `HISTCONTROL`). Under exam pressure, history accelerates repeated `systemctl`, `semanage`, or `dnf` invocations, yet blind execution is dangerous: yesterday's command may point to a different logical volume, port, or hostname.

- **Safe pattern (recall, inspect, edit, execute)**: press **`Ctrl+R`**, type a distinctive fragment (such as `patch-report`), press `Right Arrow` or `Esc` to drop the recalled line into the editable buffer, verify every argument, then press Enter.
- **Inspecting history safely**: run `history | tail -n 10` or `history | grep -i findmnt`.
- **Avoid blind bang execution (`!42`, `!!`)** on destructive commands unless you append `:p` first (`!42:p` prints the expanded command without running it so you can inspect it).
- **Space-prefixed lines**: when `HISTCONTROL` includes `ignorespace` or `ignoreboth`, leading spaces prevent a command from being written to history.

## Executing the runaway-shell triage cleanly

Follow an explicit read-before-write sequence so you never kill a legitimate maintenance shell:

```bash
# Inspect system-wide processes and locate the runaway find PID and parent shell
ps -ef | grep '[f]ind /'

# Check your own shell's suspended or background jobs
jobs -l

# Compare each candidate before deciding which owned job to stop
ps -eo user,pid,ppid,stat,args | grep '[f]ind /'

# Inspect recent history, verify the target script exists, then execute with explicit path
history | tail -n 5
ls -l /usr/local/bin/patch-report.sh
/usr/local/bin/patch-report.sh --host app02.internal
```

Using `grep '[f]ind /'` is a classic Linux sysadmin idiom: the character class matches the literal string `find /` while preventing the `grep` process itself from matching its own command line.

## Compare a shell job with its kernel process

GNU Bash documents that the job table belongs to the interactive shell. Capture `jobs -l` in the session that launched the process and note its PID while the job is still present. A separate shell can inspect a process with `ps -p PID -o pid,ppid,pgid,stat,comm`, but has no access to the other shell's job table. A stopped process can still hold open files or a terminal, so decide how the job should finish using its documented workflow and the change ticket. When reconstructing the command from history, inspect every path, flag, and privilege change before running it again. The history record is evidence of input to a shell, not evidence that the earlier command completed successfully.

:::predict Predict before checking: an admin presses `Ctrl+Z` on a long-running `rsync` job in SSH session A, then opens SSH session B as the same user and runs `jobs`. Why does `jobs` print nothing in session B?
Job tables belong strictly to the individual interactive Bash process that spawned them. Session B has its own empty job table, even though the suspended `rsync` process (in `T` state) is visible globally via `ps -ef | grep rsync`.
:::

:::warning Shell syntax and job-control mistakes under time pressure
- **Hitting Enter repeatedly at a `>` prompt**: feeds subsequent commands into an unclosed quote string; press `Ctrl+C` and retype cleanly.
- **Running `!!` or `!number` blindly**: executes stale hostnames, paths, or flags before you can read them; use `Ctrl+R` + edit or `:p` preview.
- **Confusing suspended (`Ctrl+Z`) with terminated**: a stopped job still holds open file descriptors and locks until resumed with `fg`/`bg` or killed.
- **Killing a parent shell to stop one child job**: closing or killing a shift shell can terminate unrelated background tasks; target the specific PID confirmed via `ps`.
- **Using relative paths after `cd` or `sudo`**: always write absolute paths for system configuration files.
:::

:::exam-lens EX200 objective rhc-1.1 shell fluency checklist
- Recover cleanly from incomplete lines (`Ctrl+C`), quote special characters accurately (`'...'` vs `"..."`), and terminate option parsing with `--`.
- Manage foreground, stopped, and background jobs (`&`, `Ctrl+Z`, `jobs -l`, `fg`, `bg`, `kill`) while distinguishing shell-local jobs from system-wide `ps` state.
- Recall and edit history safely (`Ctrl+R`, `history`, `Alt+.`, `:p`) before executing privileged commands.
:::
