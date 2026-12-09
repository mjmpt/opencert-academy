---
id: linux-l-5.1
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-5.1]
lang: en
title: "Monitoring concepts and configurations"
summary: "Monitor CPU, memory, disk, and network with top, free, iostat, and ss, and set alert thresholds on sustained trends."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/top.1.html
    title: "top manual page (man7.org)"
    checked: 2026-12-09
    expect: ["top", "tasks"]
  - url: https://man7.org/linux/man-pages/man1/iostat.1.html
    title: "iostat manual page (man7.org)"
    checked: 2026-12-09
    expect: ["input/output statistics", "CPU"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "ss manual page (man7.org)"
    checked: 2026-12-09
    expect: ["socket", "statistics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The monitoring dashboard shows a server as healthy while users report slowness every afternoon. The graph averages hide short spikes, swap activity is not alerted, and disk wait is not captured at all. The monitoring ticket requires the administrator to explain load average versus CPU use, read memory and swap from top and free, check disk activity with iostat, watch network sockets with ss, and propose thresholds that alert on sustained pressure rather than momentary noise. The notes must also separate monitoring data collection from log review, because the journal answers what happened while metrics answer how busy the host was.

## What you need to know

### Core ideas for this ticket


**Load average**: Load average counts runnable plus uninterruptible processes over one, five, and fifteen minutes, and values above the CPU count suggest pressure or processes waiting on devices. It is a trend indicator, not a CPU percentage, and a high load with low CPU often points at disk or network waits. Compare load with the CPU count.

**CPU and memory views**: top shows per process CPU and memory with sorting options, free reports system totals including cache and available memory, and vmstat style data adds context switch and swap columns. Available memory matters more than free because cache is reclaimable. Read available memory, not only free.

**Disk activity**: iostat reports util, await, and read and write rates per device, where high await with high util indicates a busy or failing device. A filesystem full symptom is capacity, while high await is performance, and the tickets differ. Use iostat for performance, df for capacity.

| Signal | Tool | Interpretation |
|---|---|---|
| CPU pressure | top, load average | Load above CPU count sustained |
| Memory pressure | free, top | Available low plus swap activity |
| Disk pressure | iostat | High await and util |
| Network faults | ip -s link | Error and drop counters rising |

### How the pieces fit together

**Network observability**: ss shows sockets and connection states, ip -s shows interface counters and errors, and journal socket messages attribute binds to processes. Error counters such as drops and CRC errors separate local load from physical faults. Check interface error counters with ip -s link.

**Logging versus metrics**: Metrics are numeric time series for thresholds and trends, while logs are event records with text and context. A service failure needs journal lines, and a capacity trend needs weeks of metrics, and substituting one for the other produces vague tickets. Alerts from metrics, causes from logs.

**Thresholds and baselines**: Useful alerts compare sustained values with baselines and durations, such as five minute load above twice the CPU count, rather than a single sample. Baselines per host role prevent the noisy dashboard that trained users to ignore alerts. Alert on sustained periods, not spikes.

Exam questions on this topic reward sequencing. First identify what is actually broken, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they restart a service to fix a permission error, edit a file that is regenerated at boot, or check a listening socket to prove a client connection works. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.

### Reading output and choosing safely

Read output literally. Fields such as SIZE, USE%, STATE, enabled, active, and LISTEN each answer a narrow question, and none of them answers the others. A healthy looking percentage can hide an inode problem, an active service can still return application errors, and a bound socket proves only that one address and port were claimed. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Capture load, memory totals, a top frame, two iostat samples a second apart, socket summary counts, and interface error counters for the suspect interface.

```bash
uptime
free -h
top -b -n 1 | head -n 15
iostat -xz 1 2
ss -s
ip -s link show ens160
```

uptime gives load averages in context of how long the host has been up, and comparing the one minute value with the CPU count tells whether pressure is current or easing. free -h separates used, buffer and cache, and available memory, preventing the false alarm where free looks tiny while cache is reclaimable. The top batch frame lists the leading processes by the default CPU sort along with memory totals, naming candidates for the afternoon spikes. iostat with extended output and two samples shows await and utilisation per device, which distinguishes a busy disk from a busy CPU. ss -s summarises socket states in one line per class, useful for connection exhaustion questions, and ip -s exposes interface level errors that application logs never mention. Recording all six outputs with timestamps creates a baseline the team can alert against, with sustained thresholds on load, available memory, disk await, and error counters. Exam scenarios test exactly that mapping: load is not a percentage, free is not available, iostat answers performance while df answers capacity, and metrics trend while logs explain events. Options that chase a single spike or alert on free memory alone are the designed distractors.

## Common pitfalls

- **Treating load average as CPU percent.** Load counts waiting processes too and must be compared with CPU count.
- **Alerting on free memory.** Cache inflates the alarm, available memory is the pressure signal.
- **Using metrics to find error text.** Journals answer what failed, metrics answer how busy it was.
- **Alerting on one sample spikes.** Sustained thresholds with durations reduce noise.
- **Ignoring interface error counters.** Drops and errors indicate faults invisible to process tools.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For monitoring concepts and configurations, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Load average: Compare load with the CPU count.
- CPU and memory views: Read available memory, not only free.
- Disk activity: Use iostat for performance, df for capacity.
- Network observability: Check interface error counters with ip -s link.
- Logging versus metrics: Alerts from metrics, causes from logs.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
