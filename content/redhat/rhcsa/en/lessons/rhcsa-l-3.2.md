---
id: rhcsa-l-3.2
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-3.2]
lang: en
title: "Processes: identifying hogs, killing, and scheduling priority"
summary: "Identify CPU and memory intensive processes, kill them correctly, and adjust process scheduling priority with nice and renice."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/ps.1.html
    title: "ps manual page (man7.org)"
    checked: 2026-12-11
    expect: ["processes"]
  - url: https://www.redhat.com/en/services/training/ex200-red-hat-certified-system-administrator-rhcsa-exam
    title: "RHCSA exam EX200 (Red Hat)"
    checked: 2026-12-11
    expect: ["performance-based", "configurations must persist after reboot"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident Ticket: Starved Database Host & Runaway Batch Job
At 12:15, a RHEL 10 database server becomes sluggish as load averages spike past core count. Three user processes are consuming 95% CPU, including a runaway `reportgen` script starving PostgreSQL. You must pinpoint the exact CPU and memory hogs with live tooling, inspect parent-child trees and owners before acting, lower batch priority with `nice`/`renice`, and escalate signals safely (`SIGTERM` before `SIGKILL`) without disturbing the database daemon.
:::

## Finding CPU and memory hogs accurately

Never act on a stale PID copied from five minutes ago; Linux recycles PIDs under heavy fork churn. Always query live kernel state right before sending any signal:

- **`uptime` / `w` / `/proc/loadavg`**: inspect 1-, 5-, and 15-minute load averages alongside `nproc` (a load average of 8.0 on a 2-vCPU host indicates severe CPU/IO queuing; on a 16-vCPU host it is comfortable).
- **`ps` with custom columns and sorting**:

```bash
# Top 10 CPU consumers with user, PID, PPID, nice value, CPU%, MEM%, and command
ps -eo user,pid,ppid,ni,pcpu,pmem,stat,cmd --sort=-%cpu | head -n 11

# Top 10 memory consumers
ps -eo user,pid,ppid,ni,pcpu,pmem,rss,cmd --sort=-%mem | head -n 11

# Find PIDs matching a process name or command string
pgrep -af reportgen

# Inspect parent-child hierarchy before terminating a process tree
pstree -p $(pgrep -f reportgen | head -n 1)
```

- **`top` interactive triage**: press **`P`** to sort by `%CPU`, **`M`** to sort by `%MEM`, **`r`** to renice a PID live, **`k`** to signal a PID, **`c`** to toggle full command line arguments, and **`q`** to quit. For scripts or tickets, capture one non-interactive snapshot via `top -b -n 1 | head -n 20`.

## Escalating Linux signals cleanly

Signals let the kernel notify or terminate processes. List every signal name and number with `kill -l`:

| Signal | Number | Effect & when to use |
|---|---|---|
| `SIGHUP` | `1` | Hangup / **reload configuration** without dropping connections on supporting daemons |
| `SIGINT` | `2` | Keyboard interrupt (`Ctrl+C`) |
| `SIGKILL` | `9` | **Forced immediate termination** (cannot be caught or ignored; skips cleanup and flushing; last resort only) |
| `SIGTERM` | `15` | **Default `kill` signal**: polite shutdown request allowing open files and locks to close cleanly |
| `SIGSTOP` / `SIGCONT` | `19` / `18` | Freeze a runaway process in place to inspect state, then resume it later |

Always follow the escalation rule:

1. If the target is a **systemd service** (like `postgresql` or `httpd`), use `systemctl stop` or `systemctl reload`, **not** raw `kill` (systemd restart policies will simply respawn killed services).
2. For user or batch processes, send **`SIGTERM`** first (`kill 4211`), wait two seconds, verify with `ps -p 4211`, and escalate to `kill -9 4211` only if the process ignores `SIGTERM`.
3. `pkill -u <user> <pattern>` or `killall <name>` targets multiple processes by owner or name; preview matching PIDs with `pgrep -af` first.

## Adjusting scheduling priority with `nice` and `renice`

Normal Linux processes use scheduling **niceness (`NI`)** ranging from **`-20`** (highest CPU priority) to **`+19`** (lowest CPU priority), defaulting to **`0`**:

- **Regular users** can only **increase** niceness (make their own processes *nicer* / lower priority, e.g., `0 -> +10` or `+15`). They can never lower niceness back toward `0` or negative values.
- **`root` (via `sudo`)** can assign any niceness from `-20` to `+19` on any process.
- **`nice`** launches a **new** command with a chosen niceness; **`renice`** modifies one or more **already-running** processes (by PID `-p`, process group `-g`, or owning user `-u`).

```bash
# Start a new heavy compression batch at low priority (+15)
nice -n 15 tar -czf /var/backups/archive.tar.gz /srv/reports

# Lower priority of an already-running runaway job (PID 4211) to +15
sudo renice -n 15 -p 4211

# Raise priority of an urgent troubleshooting tool (root only, negative nice)
sudo renice -n -5 -p 5120

# Prove the applied niceness directly from the kernel
ps -o pid,user,ni,pri,pcpu,comm -p 4211
```

## Step-by-step relief of the starved database host

```bash
# 1. Confirm CPU pressure and identify the runaway job vs PostgreSQL
uptime && nproc
ps -eo user,pid,ppid,ni,pcpu,pmem,cmd --sort=-%cpu | head -n 10

# 2. Verify parent tree and lower reportgen priority first
pstree -p 4211
sudo renice -n 19 -p 4211
ps -o pid,ni,pcpu,comm -p 4211

# 3. If database latency persists, stop reportgen gracefully with SIGTERM and confirm exit
sudo kill -TERM 4211
sleep 2
ps -p 4211 || echo "reportgen exited cleanly"
```

| Tool | Best operational question | Verification habit |
|---|---|---|
| `ps -eo ... --sort=-%cpu` | Snapshot of top CPU/RAM hogs | Always re-run immediately before signaling |
| `pgrep -af` / `pstree -p` | Match PIDs & parent trees | Preview before `pkill` or `kill` |
| `nice -n` / `renice -n` | Bias CPU scheduling (`-20` to `+19`) | Confirm `NI` column with `ps -o pid,ni,comm` |
| `kill -TERM` -> `kill -KILL` | Terminate runaway non-service process | Confirm gone with `ps -p <pid>` |

:::predict Predict before checking: non-root user `analyst` starts a script with `nice -n 10 ./report.sh`, realizes it is running slowly, and runs `renice -n 0 -p <pid>` to restore default priority. Does it succeed?
No. Regular unprivileged users can only **increase** niceness (further lowering CPU priority, such as `10 -> 15`). Decreasing niceness back to `0` or into negative values (`-1` to `-20`) requires `root` privilege (`sudo renice`).
:::

:::warning Common process management pitfalls
- **Defaulting straight to `kill -9`**: skips flush/cleanup handlers and can corrupt open data files or leave stale lockfiles behind; always try `SIGTERM` (15) first.
- **Using raw `kill` on a systemd-managed daemon**: systemd may immediately respawn the service under `Restart=on-failure` or mark the unit failed; manage daemons via `systemctl`.
- **Mixing up nice sign direction**: **`-20` is highest priority** (least nice to neighbors) and **`+19` is lowest priority** (nicest to neighbors).
- **Forgetting to verify applied niceness**: always prove the new `NI` value with `ps -o pid,ni,comm -p <pid>`.
:::

:::exam-lens EX200 objective rhc-3.2 process & priority checklist
- Identify CPU and memory hogs live with `ps` (`--sort=-%cpu`, `--sort=-%mem`), `top`, `pgrep`, and `pstree`.
- Escalate signals properly (`SIGTERM` 15 before `SIGKILL` 9, `SIGHUP` 1 for reload) and use `systemctl` for managed services.
- Launch processes with `nice -n` and adjust running processes with `renice -n` across `-20` to `+19`, confirming results via `ps -o pid,ni,comm`.
:::
