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

## Scenario

A database host slows to a crawl at midday. Three processes compete for CPU, one is a runaway report job, and the database itself risks being starved. The administrator must identify the hogs by resource use, stop the runaway without killing the database, and lower the priority of batch work so interactive services win under load. Process literacy under pressure is a graded EX200 skill because the commands are unforgiving about targets.

## What you need to know

### ps and top rank resource consumption

ps aux lists processes with CPU and memory columns, sortable by intensity. top and htop provide live ranked views where the %CPU and %MEM columns name the current hogs. Load average from uptime or /proc/loadavg summarises pressure across cores. Identifying the right target comes before any signal: the runaway report, the database daemon, and an innocent kernel thread can sit adjacent in listings. Exam tasks specify process names or users, and killing by guessed PID from a stale listing hits recycled PIDs. Fresh identification immediately before action is the professional habit.

Identify immediately before acting. PIDs recycle, and stale listings aim signals at strangers.

### Signals escalate from polite to final

kill sends TERM by default, asking the process to shut down cleanly. A process ignoring TERM receives KILL after a measured interval, which cannot be caught and permits no cleanup. STOP pauses without killing, useful for freezing a hog while investigating. Mapping signals with kill -l avoids guessing numbers. Service processes should normally be stopped through systemctl so systemd restarts policies apply, reserving raw kill for runaways and user processes. Force-killing a database mid-write trades load relief for recovery work, so target selection matters more than signal strength.

TERM first, verify, then KILL. Escalation is a sequence, not a reflex.

### Nice values bias the scheduler toward interactive work

Linux scheduling priority outside real-time classes uses nice values from -19 (highest priority, root only) to 19 (lowest). A new process inherits a default nice of 0. nice launches a command at a chosen niceness, and renice adjusts a running process. Batch reports at nice 10 yield CPU to interactive services under contention while still progressing when the system is idle. Priority changes apply per process, not per user, unless systemd CPUWeight or slice controls say otherwise. Exam tasks check priority with ps -o ni, so the verification command is part of the skill.

Verify priority with ps output after renice. Intended nice is not applied nice.

### Process ownership ties signals to accountability

Every process runs as a user, and signals require permission: your own processes freely, others only as root through sudo. Killing another administrator's mystery process without identifying its owner and purpose recreates the incident it meant to solve. pstree shows parent-child relationships so killing a tree deliberately includes or excludes children as intended. The database starvation case resolves by identifying the report job owner, lowering its priority or stopping it with TERM, and confirming database CPU recovery in top. Process work is system intervention with names attached, not abstract percentages.

Check owner and parent before signalling. Processes are colleagues' work made visible.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the starved database host relief and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Relieve a starved database host by identifying and reprioritising the runaway batch job.

1. Rank processes by CPU and memory to name the hogs and the victim database.
2. Confirm the runaway job owner, parent, and command line before acting.
3. Lower the batch job priority with renice and observe CPU redistribution in top.
4. Stop the job with TERM if priority alone is insufficient, verifying exit afterwards.
5. Confirm database responsiveness recovered and no unintended process was harmed.

```bash
top -b -n 1 | head -15
ps aux --sort=-%cpu | head
pstree -p $(pgrep -f reportgen | head -1)
renice -n 15 -p 4211
ps -o pid,ni,pcpu,comm -p 4211
kill 4211
sleep 2; ps -p 4211
```

Ranking identifies the hog, pstree shows its tree, renice reduces contention without stopping useful batch progress, and ps confirms the applied niceness. The kill fallback uses TERM with a verification pause, because immediate KILL would deny the job its cleanup path. Each step checks state rather than assuming effect.

| Tool | Answers which question | Exam caution |
|---|---|---|
| top / ps aux | Who consumes CPU and memory now? | Stale listings aim at recycled PIDs |
| pstree | Who spawned whom? | Kill trees deliberately, not accidentally |
| renice | How do I bias priority? | Verify with ps -o ni afterwards |
| kill TERM then KILL | How do I stop it cleanly first? | Services prefer systemctl stop |

## Common pitfalls

- **Killing from stale listings.** PIDs recycle within minutes under load. Re-identify right before signalling.
- **KILL as the first signal.** Cleanup never runs. TERM, wait, verify, then escalate.
- **Renicing without verification.** Applied niceness differs from intended when permissions bite. Read ps output.
- **Stopping services with raw kill.** Systemd restart policy resurrects or orphans them. Use systemctl for services.
- **Ignoring process ownership.** Signalling colleagues work blind recreates incidents. Identify owner and parent first.

## Exam focus

- Rank processes by CPU and memory use accurately.
- Stop runaway processes with escalating signals correctly.
- Adjust scheduling priority with nice and renice, verified by ps.
- Confirm recovery of the starved service afterwards.

## Summary

- The starved database host relief comes first: read the current state before changing anything.
- **ps and top rank resource consumption**: ps aux lists processes with CPU and memory columns, sortable by intensity.
- **Signals escalate from polite to final**: kill sends TERM by default, asking the process to shut down cleanly.
- **Nice values bias the scheduler toward interactive work**: Linux scheduling priority outside real-time classes uses nice values from -19 (highest priority, root only) to 19 (lowest).
- **Process ownership ties signals to accountability**: Every process runs as a user, and signals require permission: your own processes freely, others only as root through sudo.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
