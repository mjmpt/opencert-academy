---
id: lfcs-l-023
exam: lfcs
objective_ids:
- lfcs-storage-7
lang: en
title: Read block device activity before changing storage
summary: Use interval-based device counters to separate sustained storage pressure from a misleading snapshot.
origin: ai-draft
sources:
- url: https://docs.kernel.org/admin-guide/iostats.html
  title: I/O statistics fields (Linux kernel)
  checked: '2026-12-13'
  expect:
  - The kernel exposes disk statistics via
  - All fields are cumulative, monotonic counters
- url: https://man7.org/linux/man-pages/man1/iostat.1.html
  title: iostat(1) Linux manual page
  checked: '2026-12-13'
  expect:
  - /proc/diskstats contains disks statistics
  - await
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

:::brief Backups slow down a storage host
A regional payroll service reports slow exports during the morning close. The virtual machine has two block devices, one for the operating system and one for database files. The on-call administrator needs to identify which device is busy and whether the pressure continues before requesting a storage change.
:::

## Block counters, latency and interval samples

### Observe rates, not just totals

Linux exposes block device counters through `/proc/diskstats` and `/sys/block/<device>/stat`. These are cumulative counters. A large number alone does not say whether a disk is currently slow. A disk that has served a busy database for months naturally has larger totals than a newly attached disk. Compare two snapshots separated by a known interval, or use a tool such as `iostat` that calculates interval values.

The first report from `iostat` can include averages accumulated since boot. Subsequent reports show activity during the requested interval. For a live incident, identify the interval in the command and do not diagnose from a boot average alone. Keep the sample window long enough to include the symptom, but short enough to correlate it with the export job and other monitoring.

### Interpret related measurements together

`iostat -xz` reports device utilization and extended measures. `r/s` and `w/s` show completed read and write operations per second. `rkB/s` and `wkB/s` show throughput. `await` is the average time in milliseconds for I/O requests, including time queued and service time. `aqu-sz` indicates average queue length. `%util` is the percentage of elapsed time during which I/O requests were issued to the device.

No one column proves that a disk is the bottleneck. High throughput can be normal for a sequential backup. High `await` during low utilization can indicate a different issue, including a storage path or virtualized backend. On devices that process requests in parallel, `%util` near 100 percent does not mean the device has reached a universal maximum throughput. Compare the same device over time, check application latency, and account for the storage platform's design.

The kernel's counters count activity at a block layer. Requests can be merged, and a request can pass through device mapper, a virtual disk, and a physical device. A partition's counters and its parent disk's counters describe related views of work. Do not add both as if they were independent capacity consumed. Select the device layer that corresponds to the question being investigated.

When comparing systems, normalize the collection window and device role. A busy database volume should not be compared with an idle boot disk as if they had the same expected profile. Record whether the sample includes a backup, scrub, snapshot operation, or scheduled maintenance. If the device is a network-backed volume, host counters show the guest's block requests and may not expose backend contention. Use the provider's volume telemetry to check that layer.

### Counters have boundaries

Kernel I/O fields are generally cumulative and reset at boot, device reattachment, reinitialization, or counter overflow. One field, I/Os currently in progress, is a gauge rather than a cumulative total. A monitoring script that subtracts snapshots should detect a reset or device replacement. A negative delta is not negative workload; discard that sample and establish a new baseline.

The kernel documentation explains the fields and cautions that counters are updated without locks, so small accounting discrepancies can occur. Exact equality between partitions and the whole disk is not a sound incident requirement. Use trends and corroborating application signals instead.

### Compare observation methods

| Method | Best use | Limitation |
|---|---|---|
| `iostat -xz 2 6` | Human-readable interval view across devices | Output needs context from the workload and platform |
| `/proc/diskstats` | Snapshotting many devices from one kernel interface | Fields are low-level and require careful parsing |
| `/sys/block/DEVICE/stat` | Monitoring a small known set of devices | Reading many files adds per-device overhead |
| Application latency metrics | Confirming user-visible impact | Does not by itself identify the block device |

## Collect I/O evidence during the backup

First map mounted filesystems to block devices. If the database path is a logical volume, inspect the device stack before choosing which layer to monitor. Then take an interval sample during the report window:

```sh
lsblk -o NAME,TYPE,FSTYPE,MOUNTPOINTS
iostat -xz 2 6
```

The command prints an initial report followed by reports every two seconds, six reports in total. Record the device name, time window, and the export's start and completion times. If `iostat` is unavailable, install the distribution's `sysstat` package through the approved package process rather than downloading a binary from an unverified source.

Assume the database volume maps to `vdb`. During four consecutive intervals, `vdb` has high write throughput, higher `await`, and a queue that rises while the payroll export runs. The operating system disk remains mostly idle. Application response time rises in the same window and falls when the export ends. This evidence supports a storage workload correlation. It does not by itself prove a defective disk or justify changing its size. Check database write behavior, filesystem space, hypervisor or cloud volume metrics, and the storage service's documented limits before proposing a change.

For a scripted trend, read a known device's sysfs counter twice and retain timestamps. Avoid assigning fixed meaning to a single field index without documenting the kernel interface version and the field definition. Prefer an established collector when one is already deployed. If writing a collector, calculate deltas only when the device identity is stable and all cumulative counters have not reset. Preserve raw samples so a later reviewer can reproduce the rate calculation.

During a change review, state the observation precisely: “Between 09:14 and 09:20 UTC, database writes rose with request wait time on the data volume, while the system disk remained quiet.” Include the command, interval, device mapping, and application metric. This is stronger than “disk is slow” because it names the evidence and its limits. A capacity change should follow a separate review of workload, redundancy, cost, and rollback conditions.

Keep the observation read-only while diagnosing. Avoid running synthetic write benchmarks on a production filesystem to reproduce a complaint. A benchmark can add load, alter caches, and interfere with the workload being measured. First use existing counters and application traces. If a controlled benchmark is required, schedule it in a maintenance window, agree on a safe test target, and obtain approval from the service owner.

The sysstat `iostat` manual documents `-y` to omit the first, since-boot report when sampling multiple records at intervals. Use it when the question concerns the next short window rather than historical activity, and retain the sample time and device identity alongside the report. An increase in `await` includes queueing and service time. Compare it with the application's timings from the same window and use a quiet-period run as a baseline.

```console
$ iostat -yxz 2 6
```

## Averages, utilization and device stacking

- **Reading cumulative totals as current rates.** Compare timed samples or use interval output.
- **Using only the first `iostat` report.** Treat it as a since-boot view and inspect later intervals.
- **Calling `%util` a universal saturation measure.** Interpret it with queue, latency, throughput, and device parallelism.
- **Adding partition and whole-device counters.** They can describe overlapping I/O at different layers.
- **Ignoring resets after a device reattach.** Detect a lower counter and start a fresh baseline.
- **Declaring a hardware fault from correlation alone.** Confirm the storage path and application evidence before escalation.

:::exam-lens Explain what each statistic measures
- Locate kernel block statistics and identify an interval-oriented reporting tool.
- Compare operations, throughput, queue, wait time, and utilization as related signals.
- Explain why cumulative counters need a timestamped baseline.
- Choose the device layer that matches the storage path under investigation.
:::

## Tie disk measurements to requests

- Kernel block statistics are available through `/proc/diskstats` and sysfs.
- Interval measurements show current behavior more clearly than lifetime totals.
- `await`, queue depth, throughput, and utilization require workload context.
- Partition and parent-device counters can overlap.
- A careful incident record ties device measurements to application impact and time.
