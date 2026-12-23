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
  - url: https://prometheus.io/docs/prometheus/latest/getting_started/
    title: "Prometheus getting-started self-scrape sample"
    checked: 2026-12-23
    expect:
      - "prometheus.yml"
      - "scrape_interval"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A healthy dashboard misses afternoon request spikes
The monitoring dashboard shows a server as healthy while users report slowness every afternoon. The graph averages hide short spikes, swap activity is not alerted, and disk wait is not captured at all. The monitoring ticket requires the administrator to explain load average versus CPU use, read memory and swap from top and free, check disk activity with iostat, watch network sockets with ss, and propose thresholds that alert on sustained pressure rather than momentary noise. The notes must also separate monitoring data collection from log review, because the journal answers what happened while metrics answer how busy the host was.
:::

## Service indicators, collection methods and sampling

### Measured resources and service objectives

**Load average**: Load average counts runnable plus uninterruptible processes over one, five, and fifteen minutes, and values above the CPU count suggest pressure or processes waiting on devices. It is a trend indicator, not a CPU percentage, and a high load with low CPU often points at disk or network waits. Compare load with the CPU count.

**CPU and memory views**: top shows per process CPU and memory with sorting options, free reports system totals including cache and available memory, and vmstat style data adds context switch and swap columns. Available memory matters more than free because cache is reclaimable. Read available memory, not only free.

**Disk activity**: iostat reports util, await, and read and write rates per device, where high await with high util indicates a busy or failing device. A filesystem full symptom is capacity, while high await is performance, and the tickets differ. Use iostat for performance, df for capacity.

| Signal | Tool | Interpretation |
|---|---|---|
| CPU pressure | top, load average | Load above CPU count sustained |
| Memory pressure | free, top | Available low plus swap activity |
| Disk pressure | iostat | High await and util |
| Network faults | ip -s link | Error and drop counters rising |

### Counters, gauges and trends

**Network observability**: ss shows sockets and connection states, ip -s shows interface counters and errors, and journal socket messages attribute binds to processes. Error counters such as drops and CRC errors separate local load from physical faults. Check interface error counters with ip -s link.

**Logging versus metrics**: Metrics are numeric time series for thresholds and trends, while logs are event records with text and context. A service failure needs journal lines, and a capacity trend needs weeks of metrics, and substituting one for the other produces vague tickets. Alerts from metrics, causes from logs.

**Thresholds and baselines**: Useful alerts compare sustained values with baselines and durations, such as five minute load above twice the CPU count, rather than a single sample. Baselines per host role prevent the noisy dashboard that trained users to ignore alerts. Alert on sustained periods, not spikes.

## Catch the application incident at the right interval

Capture load, memory totals, a top frame, two iostat samples a second apart, socket summary counts, and interface error counters for the suspect interface.

```bash
uptime
free -h
top -b -n 1 | head -n 15
iostat -xz 1 2
ss -s
ip -s link show ens160
```

uptime gives load averages in context of how long the host has been up, and comparing short and longer windows helps locate a change in load. Use interval CPU and process evidence to identify its cause. free -h separates used, buffer and cache, and available memory, preventing the false alarm where free looks tiny while cache is reclaimable. The top batch frame lists the leading processes by the default CPU sort along with memory totals, naming candidates for the afternoon spikes. iostat with extended output shows await and utilisation per device. By default the first report covers time since boot, which distinguishes a busy disk from a busy CPU. ss -s summarises socket states in one line per class, useful for connection exhaustion questions, and ip -s exposes interface level errors that application logs never mention. Recording all six outputs with timestamps creates a baseline the team can alert against, with sustained thresholds on load, available memory, disk await, and error counters. Exam scenarios test exactly that mapping: load is not a percentage, free is not available, iostat answers performance while df answers capacity, and metrics trend while logs explain events. Options that chase a single spike or alert on free memory alone are the designed distractors.

### Check the collection interval and service indicator

In the Prometheus getting-started guide, the local Prometheus endpoint is itself a scrape target. The example below adapts that published self-scraping configuration. It is an isolated example for observing whether collection is working, rather than a production configuration for the application. An application endpoint needs its own job and labels. Keep the sample interval and job name explicit so a graph can be traced to the correct target.

```yaml
global:
  scrape_interval: 15s
scrape_configs:
  - job_name: monitoring-self
    static_configs:
      - targets: ["localhost:9090"]
```

A scrape interval of 15 seconds does not guarantee visibility into a four-second latency spike. Counters or request-duration histograms can retain information about events between scrapes, whereas a single gauge point can miss a short excursion. Inspect the metric type, target labels, graph aggregation and time range before altering the collection interval. A shorter interval increases collection and storage cost, so confirm that the new frequency answers the incident question.

A target's successful scrape establishes collector-to-endpoint access. It does not show that customers received useful responses. Define a service indicator using the application workload, such as the fraction of acceptable requests during the afternoon period. Compare the indicator against an objective with a defined measurement window and make that window visible to the dashboard reader. Confirm that alerts rely on the same measurement and treat missing data as a different case from a real zero error rate.

For the incident, preserve local disk and memory samples from the same interval. A brief host I/O stall can coincide with a user-facing response delay even when resource averages across an hour look ordinary. Test the updated monitor against a controlled example or a known past period, then verify that notification reaches the intended on-call route. Document the evidence that the metric is collected, the condition is evaluated and the resulting alert is delivered.

## Averages, gaps and misleading green targets

- **Treating load average as CPU percent.** Load counts waiting processes too and must be compared with CPU count.
- **Alerting on free memory.** Cache inflates the alarm, available memory is the pressure signal.
- **Using metrics to find error text.** Journals answer what failed, metrics answer how busy it was.
- **Alerting on one sample spikes.** Sustained thresholds with durations reduce noise.
- **Ignoring interface error counters.** Drops and errors indicate faults invisible to process tools.

:::exam-lens Map service measurements to host metrics
Distinguish a host metric, request-level service indicator and alert. Choose a collection window appropriate to the symptom and verify notification delivery.
:::

## Verify the monitoring pipeline can detect the symptom

- Load average: Compare load with the CPU count.
- CPU and memory views: Read available memory, not only free.
- Disk activity: Use iostat for performance, df for capacity.
- Network observability: Check interface error counters with ip -s link.
- Logging versus metrics: Alerts from metrics, causes from logs.
