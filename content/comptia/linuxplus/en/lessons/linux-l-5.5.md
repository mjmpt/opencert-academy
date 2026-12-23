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
  - url: https://docs.kernel.org/accounting/psi.html
    title: "Linux pressure stall information reference"
    checked: 2026-12-23
    expect:
      - "all non-idle tasks are stalled"
      - "total absolute stall time"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief An afternoon slowdown needs resource evidence
The application slows every afternoon without errors in its log, and each administrator blames a different resource. The performance ticket requires evidence rather than opinion: load and CPU from top, memory and swap behaviour, disk await and utilisation from iostat, process states that reveal I/O wait, and a check for a runaway process or a memory leak trend. The notes must distinguish a busy CPU from processes waiting on a slow disk, because the remedies, tuning the application, adding memory, or replacing storage, are completely different and expensive to confuse.
:::

## CPU, memory and storage stalls

### Load, available memory and I/O activity

**CPU saturation**: Sustained CPU near saturation with runnable processes in ps R state indicates compute pressure, while load above CPU count with few running processes indicates waiting on devices. top sorting by CPU names the consumers, and per core views show imbalance. Separate running state from load count.

**Memory pressure**: Available memory falling, swap activity rising, and major faults increasing indicate real memory pressure, while cache filling available memory is reclaimable and healthy. A leaking process grows resident memory across samples taken minutes apart. Trend resident memory over time.

**Disk performance**: iostat await rising with high utilisation and queue length points at storage latency, while disk throughput alone can look normal on a failing device. Process states in D indicate uninterruptible sleep usually on I/O, corroborating the storage view. Correlate iostat await with D state processes.

| Resource | Evidence of saturation | Tool |
|---|---|---|
| CPU | Load above cores and R state | top and ps |
| Memory | Available falling, swap in | free and top |
| Disk | High await and D state | iostat and ps |
| Network | Drops and errors rising | ip -s and ss |

### Socket and process indicators

**Runaway processes**: A process spinning at high CPU after a deploy, a tight loop in a script, or a worker ignoring termination explains sudden afternoon patterns. ps sorting and top history identify it, and signals TERM then KILL follow the process lesson when justified. Identify the exact PID before signalling.

**Network performance**: Interface counters for drops and errors, socket states showing many TIME_WAIT or retransmits in ss output, and application latency together separate local network faults from application slowness. Localhost tests that are fast while remote tests are slow point outward. Compare localhost and network test timings.

**Baseline comparison**: Performance conclusions need baselines: the same commands during a healthy morning versus the slow afternoon. Without a baseline, every busy production host looks abnormal and tuning becomes guesswork. Capture healthy and slow samples.

## Measure the same window and separate plausible causes

Capture load, memory, the top memory consumers, three iostat samples one second apart, and a socket summary, then repeat the same set during a healthy period for comparison.

```bash
uptime
free -h
ps aux --sort=-%mem | head
iostat -xz 1 3
ss -s
```

uptime frames current pressure against core count, and free -h shows whether available memory is genuinely collapsing or cache is simply occupying idle RAM. Sorting ps by memory percentage names the resident heavy processes, and repeating the sample minutes later reveals whether one PID grows steadily, evidence that should be correlated with workload before diagnosing a leak, or whether several workers legitimately share memory. iostat extended output reports await, queue, and utilisation per device. Use its interval reports for this incident, which distinguishes a saturated disk from a merely busy one. Processes in D state are in uninterruptible sleep and may be waiting in a kernel I/O path, closing the loop between device metrics and application symptoms. ss -s adds connection state totals for exhaustion questions, while interface counters from the network lesson handle physical faults. The ticket conclusion must name the saturated resource with its evidence and the competing resources ruled out, because the fix differs radically: add CPU or fix a spin loop, add memory or fix a leak, replace or rebalance storage, or repair the network path. Exam scenarios reward that elimination logic and punish tuning the loudest single percentage. They also test reading available rather than free memory, await rather than throughput, and trend over time rather than one dramatic sample.

### Read pressure stall information in the incident window

The Linux kernel documents pressure stall information in `/proc/pressure`. For I/O, the `some` line estimates how much time at least some tasks stalled on I/O, while `full` estimates time when all non-idle tasks were stalled at once. The averages cover ten, sixty and three hundred seconds. The cumulative total uses microseconds, so sample it across a specific window when a short spike would be hidden in longer averages.

```console
$ cat /proc/pressure/io
$ cat /proc/pressure/memory
```

The terminal exercise's I/O values are simulated and represent one sampled window, not a threshold recommendation. An increasing I/O stall metric can corroborate an application timeout, but pressure values do not identify the individual device. Map the application path to its mount and compare the affected device's interval latency and queue data. If a container has its own pressure data, compare its cgroup values with the host totals before assigning the entire host's activity to that container.

Higher memory stall pressure can accompany reclaim or swapping. Compare its window with major faults, available memory and process growth instead of assuming every larger resident process leaked memory. A cache-heavy service can legitimately grow then stabilize. A reproducible leak hypothesis needs the same workload or request count and the same metric over time. Changes in the application workload can produce different totals even if you have changed no system setting.

When running disk samples, omit since-boot aggregation if the aim is the current slowdown. Record a neutral baseline and repeat identical commands during the incident and after the single approved remediation. Document the observed reduction in stall, request latency and error rate. If the user experience does not improve even though one host metric falls, keep investigating related dependencies before claiming the bottleneck was resolved.

```oca-lab
{
  "id": "linuxplus-5-5-pressure-check",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Read the host I/O pressure report",
  "prompt": "Read-only terminal simulation of two I/O pressure lines from the incident period.",
  "promptText": "[learner@pressure-check ~]$",
  "hostTitle": "learner@pressure-check:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation of two I/O pressure lines from the incident period.",
  "files": {
    "/proc/pressure/io": "some avg10=24.00 avg60=8.20 avg300=2.30 total=31000400\nfull avg10=6.00 avg60=2.10 avg300=0.50 total=9100000"
  },
  "commands": {},
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Read the I/O pressure file.",
      "hint": "Use cat /proc/pressure/io.",
      "accept": [
        "^cat\\s+/proc/pressure/io$"
      ]
    }
  ]
}
```

## Single snapshots and premature tuning

- **Tuning from one sample.** Baselines and repeated samples separate trends from spikes.
- **Calling cache memory pressure.** Available memory and swap activity are the real signals.
- **Blaming CPU when processes wait on disk.** Load plus D state and iostat await tell the truth.
- **Killing the top process without ownership checks.** Confirm PID, parent, and service role first.
- **Adding memory to a disk problem.** Match the remedy to the saturated resource proved.

:::exam-lens Link measured pressure to user-facing latency
Choose interval sampling and stall evidence for performance incidents. Correlate pressure, devices and service request latency before modifying resource controls.
:::

## Verify improvement under comparable load

- CPU saturation: Separate running state from load count.
- Memory pressure: Trend resident memory over time.
- Disk performance: Correlate iostat await with D state processes.
- Runaway processes: Identify the exact PID before signalling.
- Network performance: Compare localhost and network test timings.
