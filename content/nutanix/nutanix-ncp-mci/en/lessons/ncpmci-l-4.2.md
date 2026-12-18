---
id: ncpmci-l-4.2
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-4.2]
lang: en
title: "Manage platform and performance"
summary: "Monitor cluster health, analyze CPU/memory/storage latency metrics, run NCC checks, interpret alerts, and gather Log Collector bundles for effective troubleshooting."
scenario: "Users report intermittent slowness on an ERP application every afternoon. You must isolate whether the bottleneck sits in guest CPU scheduling, host memory contention, storage I/O latency, or network congestion using Prism Central."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism Datasheet"
    checked: 2026-12-18
    expect: ["proactive health monitoring", "customizable health checks", "log collection", "task and event logging"]
  - url: https://www.nutanix.com/blog/what-is-new-in-nutanix-prism-7-5
    title: "What is New in Nutanix Prism Central 7.5"
    checked: 2026-12-18
    expect: ["multi-cluster health checks from the alerts page", "ncc-based health checks across their environment", "run health checks from alerts"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An ERP service owner escalates a ticket stating that order-entry screens freeze for several seconds every afternoon between 14:00 and 15:00. Restarting the web VM temporarily clears nothing, and no hard outage alert paged the on-call engineer. Rather than blindly adding vCPUs or rebooting hosts, you need to correlate Prism Central alerts, performance charts, health checks, and task logs to identify the root layer accurately.

## What you need to know

### Proactive health monitoring and NCC checks

Prism Central consolidates health status, alerts, and event logs across all managed clusters. Nutanix Cluster Check (NCC) runs a comprehensive framework of diagnostic scripts covering hardware, networking, AOS services, storage resiliency, time sync, and configuration drift.

Modern Prism Central releases allow administrators to run NCC-based multi-cluster health checks directly from the Alerts page, making it easier to validate multiple sites quickly during an incident or after a maintenance window. Treat health check results systematically:

- **PASS:** Component meets expected baseline.
- **INFO / WARN:** Potential drift, non-critical condition, or configuration notice needing documented review.
- **FAIL / ERR:** Active fault or threshold violation requiring immediate investigation.

### Diagnosing performance bottlenecks by layer

When troubleshooting slowness, correlate metrics across the exact timestamp of user complaints rather than inspecting a single live gauge:

- **CPU:** Look at both overall CPU usage and **CPU Ready time**. High CPU Ready means the VM wants to run instructions but waits for physical host cores to become available, often caused by noisy neighbors or oversized vCPU counts on the same host.
- **Memory:** Check host memory utilization and swap/ballooning behavior. Memory exhaustion degrades performance dramatically faster than moderate CPU saturation.
- **Storage:** Compare **IOPS**, **bandwidth (throughput)**, and **controller/I/O latency**. Rising latency alongside steady IOPS suggests contention on SSD/HDD tiers, CVM saturation, or a runaway batch/backup job competing on the same host.
- **Network:** Inspect dropped packets, CRC errors, uplink saturation, and bond state on virtual switches and physical uplinks.

### Alerts, events, tasks, and custom dashboards

Use the correlation between three Prism views to reconstruct incident timelines:

- **Alerts:** Threshold breaches or detected platform faults (often with recommended resolution guidance).
- **Events:** Chronological audit trail of state changes (host disconnects, HA restarts, login events, policy changes).
- **Tasks:** Active and completed administrative operations (live migrations, snapshots, container updates, upgrades).

Create **custom dashboards and analysis charts** in Prism Central pinning the ERP VM's CPU Ready, memory, storage latency, and hosting AHV node metrics side by side. Comparing guest demand against host health instantly separates a single-VM application bug from a shared host bottleneck.

### Log Collector and Nutanix Support escalation

When evidence points to a deeper AOS, AHV, or hardware defect requiring vendor assistance, generate a **Log Collector** bundle covering the affected time window and cluster components. Gather the cluster serial number, AOS version, hypervisor version, exact timestamps, and recent change history before opening a support case so Nutanix Support can triage immediately without delays.

### Establishing baselines and alert hygiene

Effective monitoring requires knowing what normal looks like before an incident starts. Document baseline averages for peak CPU Ready, host memory utilization, average controller I/O latency, and daily replication durations for each production cluster. Review recurring informational alerts monthly so genuine warnings are never buried under stale notifications. When an engineer resolves a recurring alert, capture the root cause and fix inside your team runbook so the next shift can triage similar symptoms quickly and consistently during high-pressure incident bridges.

| Diagnostic tool / view | What it reveals | When to use it |
|---|---|---|
| NCC Health Checks | Configuration drift and service faults | Pre-change, post-change, and during incidents |
| Alerts & Events | Faults, thresholds, and timeline changes | First step when triaging escalations |
| Analysis Charts | Correlated CPU, RAM, latency, and network graphs | Pinpointing recurring slowdowns like afternoon spikes |
| Tasks View | Running or failed admin jobs | Checking if snapshots or migrations caused load |
| Log Collector | Comprehensive diagnostic archive | Escalating verified platform issues to Nutanix Support |

## How it works in practice

Investigate the recurring afternoon ERP slowdown methodically:

1. In Prism Central, inspect **Alerts** and **Events** around 14:00 to 15:00 across the target cluster and hosting node.
2. Open the **Tasks** view to check whether scheduled backups, snapshots, replication jobs, or Curator tasks coincided with the slowdown.
3. Run an **Analysis Chart** plotting ERP VM CPU Ready, memory usage, and storage I/O latency alongside the host's total CPU and memory utilization over the past 24 hours.
4. Identify the correlating neighbor or resource spike (for example, a reporting batch VM driving storage latency or high CPU Ready on the same host).
5. Run targeted **NCC health checks** (from the Alerts page or Health view) to confirm there are no underlying hardware, disk, or CVM faults.
6. Apply the matching fix: adjust the noisy batch job schedule, migrate the conflicting VM, right-size overprovisioned vCPUs, or rebalance host placement.
7. If an unexpected platform error appears, collect a targeted **Log Collector** bundle covering the incident window and attach it to a Nutanix Support case with AOS/AHV versions and serial numbers.

## Common pitfalls

- **Looking only at "right now" metrics for an intermittent problem.** Always align chart ranges to the exact window users reported slowness.
- **Adding more vCPUs when CPU Ready is already high.** Extra vCPUs worsen scheduling waits on a contended host instead of speeding up the VM.
- **Treating all warnings as noise.** Unresolved WARN alerts often precede critical failures during upgrades or node outages.
- **Forgetting to check scheduled tasks.** Backups, replication bursts, and reporting exports routinely explain predictable daily spikes.
- **Opening support cases without versions, timestamps, or Log Collector bundles.** Missing baseline evidence slows resolution significantly.

## Exam focus

- Know how to run NCC health checks from Prism and interpret PASS, WARN, and FAIL results.
- Correlate Alerts, Events, and Tasks to reconstruct incident timelines.
- Diagnose CPU Ready, memory pressure, storage latency, and network errors accurately using Prism analysis charts.
- Understand what information and logs (Log Collector, serial number, AOS/AHV version) to gather when escalating to Nutanix Support.

## Summary

- Prism Central unifies multi-cluster health monitoring, alerts, events, tasks, and performance analytics.
- Run NCC-based health checks proactively and after changes to catch configuration drift and service faults.
- Diagnose intermittent slowdowns by correlating guest and host metrics across the exact incident time window.
- High CPU Ready indicates scheduling wait times, while rising I/O latency indicates storage contention or bottlenecked tiers.
- Collect targeted Log Collector bundles and exact version metadata whenever escalating platform issues to vendor support.
