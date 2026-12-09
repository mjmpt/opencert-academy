---
id: linux-l-5.5
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-5.5]
lang: en
title: "Troubleshooting performance issues"
summary: "Diagnose CPU, memory, disk, and network performance faults with top, iostat, process state, and baseline comparisons."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/iostat.1.html
    title: "iostat manual page (man7.org)"
    checked: 2026-12-09
    expect: ["input/output statistics", "CPU"]
  - url: https://man7.org/linux/man-pages/man1/top.1.html
    title: "top manual page (man7.org)"
    checked: 2026-12-09
    expect: ["top", "tasks"]
  - url: https://man7.org/linux/man-pages/man1/ps.1.html
    title: "ps manual page (man7.org)"
    checked: 2026-12-09
    expect: ["processes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The application slows every afternoon without errors in its log, and each administrator blames a different resource. The performance ticket requires evidence rather than opinion: load and CPU from top, memory and swap behaviour, disk await and utilisation from iostat, process states that reveal I/O wait, and a check for a runaway process or a memory leak trend. The notes must distinguish a busy CPU from processes waiting on a slow disk, because the remedies, tuning the application, adding memory, or replacing storage, are completely different and expensive to confuse.

## What you need to know

### Core ideas for this ticket


**CPU saturation**: Sustained CPU near saturation with runnable processes in ps R state indicates compute pressure, while load above CPU count with few running processes indicates waiting on devices. top sorting by CPU names the consumers, and per core views show imbalance. Separate running state from load count.

**Memory pressure**: Available memory falling, swap activity rising, and major faults increasing indicate real memory pressure, while cache filling available memory is reclaimable and healthy. A leaking process grows resident memory across samples taken minutes apart. Trend resident memory over time.

**Disk performance**: iostat await rising with high utilisation and queue length points at storage latency, while disk throughput alone can look normal on a failing device. Process states in D indicate uninterruptible sleep usually on I/O, corroborating the storage view. Correlate iostat await with D state processes.

| Resource | Evidence of saturation | Tool |
|---|---|---|
| CPU | Load above cores and R state | top and ps |
| Memory | Available falling, swap in | free and top |
| Disk | High await and D state | iostat and ps |
| Network | Drops and errors rising | ip -s and ss |

### How the pieces fit together

**Runaway processes**: A process spinning at high CPU after a deploy, a tight loop in a script, or a worker ignoring termination explains sudden afternoon patterns. ps sorting and top history identify it, and signals TERM then KILL follow the process lesson when justified. Identify the exact PID before signalling.

**Network performance**: Interface counters for drops and errors, socket states showing many TIME_WAIT or retransmits in ss output, and application latency together separate local network faults from application slowness. Localhost tests that are fast while remote tests are slow point outward. Compare localhost and network test timings.

**Baseline comparison**: Performance conclusions need baselines: the same commands during a healthy morning versus the slow afternoon. Without a baseline, every busy production host looks abnormal and tuning becomes guesswork. Capture healthy and slow samples.

Exam questions on this topic reward sequencing. First identify what is actually broken, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they restart a service to fix a permission error, edit a file that is regenerated at boot, or check a listening socket to prove a client connection works. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.

### Reading output and choosing safely

Read output literally. Fields such as SIZE, USE%, STATE, enabled, active, and LISTEN each answer a narrow question, and none of them answers the others. A healthy looking percentage can hide an inode problem, an active service can still return application errors, and a bound socket proves only that one address and port were claimed. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Capture load, memory, the top memory consumers, three iostat samples one second apart, and a socket summary, then repeat the same set during a healthy period for comparison.

```bash
uptime
free -h
ps aux --sort=-%mem | head
iostat -xz 1 3
ss -s
```

uptime frames current pressure against core count, and free -h shows whether available memory is genuinely collapsing or cache is simply occupying idle RAM. Sorting ps by memory percentage names the resident heavy processes, and repeating the sample minutes later reveals whether one PID grows steadily, the signature of a leak, or whether several workers legitimately share memory. iostat extended output over three samples reports await, queue, and utilisation per device, which distinguishes a saturated disk from a merely busy one. Processes in D state in ps corroborate I/O wait at the process layer, closing the loop between device metrics and application symptoms. ss -s adds connection state totals for exhaustion questions, while interface counters from the network lesson handle physical faults. The ticket conclusion must name the saturated resource with its evidence and the competing resources ruled out, because the fix differs radically: add CPU or fix a spin loop, add memory or fix a leak, replace or rebalance storage, or repair the network path. Exam scenarios reward that elimination logic and punish tuning the loudest single percentage. They also test reading available rather than free memory, await rather than throughput, and trend over time rather than one dramatic sample.

## Common pitfalls

- **Tuning from one sample.** Baselines and repeated samples separate trends from spikes.
- **Calling cache memory pressure.** Available memory and swap activity are the real signals.
- **Blaming CPU when processes wait on disk.** Load plus D state and iostat await tell the truth.
- **Killing the top process without ownership checks.** Confirm PID, parent, and service role first.
- **Adding memory to a disk problem.** Match the remedy to the saturated resource proved.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For troubleshooting performance issues, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- CPU saturation: Separate running state from load count.
- Memory pressure: Trend resident memory over time.
- Disk performance: Correlate iostat await with D state processes.
- Runaway processes: Identify the exact PID before signalling.
- Network performance: Compare localhost and network test timings.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
