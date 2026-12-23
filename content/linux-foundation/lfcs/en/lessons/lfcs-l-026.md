---
id: lfcs-l-026
exam: lfcs
lang: en
objective_ids:
- lfcs-essential-commands-3
origin: ai-draft
status: draft
title: Diagnose Linux performance and service symptoms
summary: Build a repeatable evidence trail with load, process, memory, paging, CPU, and device statistics.
sources:
- title: top(1), Linux manual page
  url: https://man7.org/linux/man-pages/man1/top.1.html
  checked: '2026-12-13'
  expect:
  - dynamic real-time view
  - time waiting for I/O completion
- title: vmstat(8), Linux manual page
  url: https://man7.org/linux/man-pages/man8/vmstat.8.html
  checked: '2026-12-13'
  expect:
  - The first report produced gives averages since the last reboot
  - Additional reports give information on a sampling period
- title: iostat(1), Linux manual page
  url: https://man7.org/linux/man-pages/man1/iostat.1.html
  checked: '2026-12-13'
  expect:
  - input/output statistics for devices and partitions
  - Each subsequent report covers the time since the previous report
- title: ps(1), Linux manual page
  url: https://man7.org/linux/man-pages/man1/ps.1.html
  checked: '2026-12-13'
  expect:
  - report a snapshot of the current processes
exam_version: No version identifier published on the current official pages checked
---

:::brief Appointments slow down during a work shift
A regional clinic reports that its appointment service responds slowly each morning. The service remains active, and restarting it only helps briefly. The administrator must identify whether CPU scheduling, memory pressure, blocked I/O, or a single process is responsible before changing the service or host configuration.
:::

## Process, CPU, memory and disk indicators

Performance commands answer different questions and observe different time windows. `uptime` and `top` show load averages, but a load average is not a CPU utilization percentage. On Linux, runnable tasks and tasks in uninterruptible sleep contribute to load. Compare load with the number of available CPU cores and inspect CPU state and process state before concluding that the processors are saturated. A high load with substantial idle CPU can indicate many tasks waiting on I/O.

`top` gives a changing summary and process list. Its CPU fields distinguish user work, kernel work, idle time, I/O wait, and virtual-machine steal time when available. The process area can identify a CPU-heavy process or tasks in states such as running, sleeping, uninterruptible sleep, stopped, or zombie. Memory fields need care: virtual size is not the same as resident physical memory. `RES` describes resident memory, while `VIRT` includes address space that may be reserved or mapped. System memory pressure should be assessed with available memory and paging activity, not by treating low free memory alone as an emergency.

`vmstat` samples process queues, memory, paging, block I/O, and CPU activity. Its first rate report covers time since boot. Later rate reports cover the interval between samples. A command such as `vmstat 2 6` provides six reports two seconds apart. Interpret the repeated rows for current behavior rather than mistaking a long-running average for a recent incident. Sustained nonzero swap-in and swap-out activity can support a memory-pressure diagnosis, but swapping may be normal in some workloads. Correlate it with latency and available memory.

`iostat` reports CPU and device I/O statistics. Use `iostat -xz 2 5` for extended device statistics at repeated intervals where the installed sysstat version supports those flags. The first report generally covers the period since boot; later reports cover each interval. Device utilization and latency-related fields help identify a busy or slow storage path. A high utilization number alone does not prove that a particular application is blocked, and virtualized storage may expose metrics with different meanings. Correlate with process behavior and the service's own request timing.

Process inspection can narrow the source. `ps -eo pid,ppid,stat,%cpu,%mem,comm --sort=-%cpu` produces a process snapshot ordered by CPU use. This is a point-in-time view, whereas `top` is dynamic. `systemctl status` confirms the service manager's view and main process. The service journal can reveal recurring timeouts or application errors. An active unit can still provide slow or incorrect responses; service state is not a performance benchmark.

| Symptom | Useful first tool | What it helps establish | Follow-up |
|---|---|---|---|
| One process appears CPU-heavy | `top` or sorted `ps` | Process CPU share and state | Compare repeated samples and service logs |
| Load rises while CPU is idle | `vmstat`, `top` | Runnable and blocked queues, I/O wait | Check `iostat` and blocked task context |
| Memory appears low | `top`, `vmstat` | Available memory and paging trend | Correlate swap activity with latency |
| Requests pause during storage activity | `iostat` | Device activity and interval trends | Match device findings to application timings |
| Service says active but users see errors | `systemctl`, `journalctl` | Manager state and recent application output | Test the service endpoint and dependencies |

## Sample the incident window and compare

The clinic reports a slowdown at 09:00. First record a baseline and repeat measurements during the symptom window. Avoid installing tools or changing process limits before determining what the host is doing. If `sysstat` is already installed, collect short interval samples:

```sh
uptime
top -b -n 3 -d 2
vmstat 2 6
iostat -xz 2 5
ps -eo pid,ppid,stat,%cpu,%mem,comm --sort=-%cpu | head
systemctl status appointments.service
journalctl -u appointments.service --since "09:00" --no-pager
```

The first `vmstat` row rate columns summarize time since boot. Interpret the next five intervals for the slowdown. Imagine the later rows show a persistent blocked-process count and CPU idle time, while device reports show one volume continuously busy. That combination points toward an I/O path worth investigating. It does not yet prove the appointment process is the cause. Check whether the service process is in an uninterruptible sleep state, inspect the relevant mount and storage health using the platform's approved tools, and correlate the device with application logs.

If instead one process consumes nearly all available CPU across repeated samples, record its PID, command, and parent. Confirm it belongs to the expected service with `systemctl status` and process details. Inspect application logs for a request loop or repeated work. Do not terminate a process solely because it ranks first: a short legitimate batch can briefly dominate a sample. If it is safe and the incident procedure permits, capture evidence before taking corrective action.

If memory pressure is suspected, compare `MemAvailable` with swap-in and swap-out rates over time. Do not use the `free` column as the only signal. Linux uses otherwise idle RAM for cache, and some cache is reclaimable. A high resident footprint may be expected for a cache-heavy application. Determine whether paging coincides with user-visible delays and whether one or several processes account for the resident use.

Keep the incident record reproducible: capture the time, exact commands, intervals, host CPU count, service name, and a small set of representative outputs. Performance is time-dependent, so a single snapshot after the issue clears is weak evidence. Repeat the same sampling during a quiet period for comparison. Then make one targeted change through the change process and measure again. This separates an actual improvement from a coincidental change in workload.

The procps-ng `vmstat` manual describes `-y` to omit the initial report. In the default view, the first report contains since-boot averages for counters that are reported as rates. The process and memory fields are instantaneous, including on the first row. The `-t` switch records timestamps to align later samples with the request log. Capture and compare equivalent intervals before interpreting a change in paging or CPU wait.

```console
$ vmstat -yt 2 6
```

## Wrong conclusions from one sample

- **Reading load average as CPU percentage.** Load includes tasks waiting in uninterruptible sleep. Compare it with CPU state and blocked tasks.
- **Treating the initial `vmstat` rates as current.** Use subsequent rate samples for the incident window.
- **Equating `VIRT` with physical RAM.** Inspect resident and available memory values and verify pressure with paging trends.
- **Diagnosing a disk from one `iostat` report.** The first report covers a longer period. Use interval reports and correlate with the affected service.
- **Restarting an active but slow service first.** A restart destroys useful process evidence and may hide a storage or dependency problem. Capture measurements before remediation.
- **Assuming the top-ranked process is at fault.** A snapshot can catch a brief batch. Compare several intervals and confirm process ownership and behavior.

:::exam-lens Separate snapshots from interval statistics
- Match each tool to the evidence it reports: process snapshot, live view, virtual memory intervals, or device I/O.
- Read repeated samples and separate since-boot values from current interval values.
- Correlate load, CPU state, memory pressure, and storage activity instead of inferring cause from one metric.
- Use systemd status and logs to examine a service without confusing active state with healthy performance.
:::

## Measure before and after the change

- Establish when the symptom occurs and collect repeatable samples during that window.
- Load average, CPU utilization, free memory, and device utilization describe different conditions.
- `vmstat` and `iostat` first reports may cover since-boot history; later reports use the requested interval.
- `top` and `ps` help identify process-level evidence but require repeated observation.
- Correlate host metrics with service logs and request behavior before making a change.
