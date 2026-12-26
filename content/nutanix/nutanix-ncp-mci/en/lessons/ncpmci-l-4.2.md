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

:::brief Scenario
An ERP service owner escalates a ticket stating that order-entry screens freeze for several seconds every afternoon between 14:00 and 15:00. Restarting the web VM temporarily clears nothing, and no hard outage alert paged the on-call engineer. Rather than blindly adding vCPUs or rebooting hosts, you need to correlate Prism Central alerts, performance charts, health checks, and task logs to identify the root layer accurately.
:::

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

:::predict The ERP ticket identifies 14:17 to 14:31 as slow. The VM's CPU Ready and host CPU remain near baseline, storage latency is unchanged, and the host uplink chart shows a burst of dropped packets during the same interval. A backup task ran from 14:00 to 14:40. Which lead should the administrator investigate first?
Investigate the uplink path and packet-drop evidence first, because it is the only measured signal aligned with the user impact. Keep the backup task as a competing hypothesis and test whether it shares the affected path, but its time overlap alone does not establish storage contention.
:::

```oca-lab
{
  "id": "ncpmci-4-2-erp-afternoon-triage",
  "type": "branch",
  "title": "Triage the ERP afternoon slowdown",
  "prompt": "Use the incident window and correlated Prism evidence to select a safe diagnostic path.",
  "start": "first-signal",
  "nodes": {
    "first-signal": {
      "prompt": "From 14:17 to 14:31, ERP response slows. CPU Ready, host CPU, and storage latency stay near baseline. Uplink drops rise in the same interval; a backup task overlaps. Which lead should come first?",
      "choices": [
        {
          "label": "Inspect the uplink path, switch and bond counters, then compare the affected VM path with the recorded drop interval.",
          "next": "corroborate",
          "verdict": "best",
          "outcome": "The only measured symptom-aligned signal guides the first check.",
          "explain": "Packet drops rise during the user impact while CPU and storage remain at baseline. This makes the uplink path the strongest initial lead, while the overlapping task remains a hypothesis to test."
        },
        {
          "label": "Move the ERP VM immediately because the backup task overlapped the complaint.",
          "verdict": "avoid",
          "outcome": "A disruptive change is proposed without evidence that storage or placement caused the delay.",
          "explain": "Time overlap does not establish causation, and unchanged storage latency weakens the backup contention theory. Preserve the chart interval and test the packet-drop path before changing placement."
        }
      ]
    },
    "corroborate": {
      "prompt": "The uplink counters show drops on the host's active physical path, but no matching CRC increase appears on the standby path. What is the next useful action?",
      "choices": [
        {
          "label": "Treat the missing CRC increase as proof the application caused the issue and close the infrastructure ticket.",
          "verdict": "avoid",
          "outcome": "One absent counter does not invalidate the observed active-path drops.",
          "explain": "The active path has a time-aligned drop signal. A stable standby CRC counter says little about packets lost on the active path, so compare switch and host counters and preserve the time window."
        },
        {
          "label": "Correlate host and switch counters for the active path during 14:17 to 14:31, then capture events and tasks before any approved corrective change.",
          "verdict": "best",
          "outcome": "The suspected network path is checked with evidence from both ends.",
          "explain": "Matching counters and timestamps can locate whether drops are observed at the host, switch, or both. Capturing the existing timeline retains evidence and avoids masking the cause with an unmeasured change."
        }
      ]
    }
  },
  "trademark": "Illustrative Nutanix performance triage exercise. Nutanix is a trademark of Nutanix, Inc. OpenCert Academy is not affiliated with or endorsed by Nutanix."
}
```

:::warning Common pitfalls
- **Looking only at "right now" metrics for an intermittent problem.** Always align chart ranges to the exact window users reported slowness.
- **Adding more vCPUs when CPU Ready is already high.** Extra vCPUs worsen scheduling waits on a contended host instead of speeding up the VM.
- **Treating all warnings as noise.** Unresolved WARN alerts often precede critical failures during upgrades or node outages.
- **Forgetting to check scheduled tasks.** Backups, replication bursts, and reporting exports routinely explain predictable daily spikes.
- **Opening support cases without versions, timestamps, or Log Collector bundles.** Missing baseline evidence slows resolution significantly.
:::

:::exam-lens Exam focus
- Know how to run NCC health checks from Prism and interpret PASS, WARN, and FAIL results.
- Correlate Alerts, Events, and Tasks to reconstruct incident timelines.
- Diagnose CPU Ready, memory pressure, storage latency, and network errors accurately using Prism analysis charts.
- Understand what information and logs (Log Collector, serial number, AOS/AHV version) to gather when escalating to Nutanix Support.
:::

### Building a timeline that separates cause from coincidence

A useful performance investigation begins with the user-visible interval and preserves enough context to compare repeated days. Ask the service owner for the first and last affected transaction, time zone, affected users, and whether the same operation is slow from another application tier. A report that says “afternoons” is too broad to correlate reliably. Mark the exact interval on a chart and compare it with a healthy period from the same weekday. Keep the chart range wide enough to show whether the symptom starts abruptly, grows gradually, or follows a scheduled task.

A storage explanation and a network explanation can produce similar user reports. If application response time rises while VM storage latency rises, inspect host and cluster storage indicators and the task timeline. If storage remains near its baseline but packet drops or uplink errors increase at the same time, investigate the virtual switch, bond, and physical path. Do not infer a network fault solely because users are remote. Likewise, a storage task that overlaps the complaint may be incidental. Check whether its start and stop align with the observed latency and whether the affected VM shares the impacted resources.

CPU evidence also needs two levels. High guest CPU utilization can reflect useful work, while high CPU Ready indicates that runnable work is waiting for host scheduling. Compare both against the hosting node and neighboring VM demand. A single VM with high utilization and normal Ready may need application-level review. Several VMs with high CPU Ready on one host point toward placement contention or excessive vCPU allocation. Moving a VM may test the placement hypothesis, but capture before and after charts so the team can tell whether the result changed the symptom. Avoid changing vCPU count and placement simultaneously because that makes the outcome difficult to interpret.

Memory pressure can be local or cluster-wide. Review host utilization, reclaim or ballooning behavior where available, and whether the affected VM's working set changed. A host-level pressure event that begins at 14:00 alongside a new reporting workload supports contention. A stable host with one guest showing an application-specific pause supports a different path. Check alerts and events for host state changes, but treat the absence of an alert as limited evidence. Thresholds may not capture brief spikes or a VM-level problem.

NCC helps validate health and configuration, but a passing check does not prove that the application is healthy or that every short performance event was captured. A warning should be tied to the component and timestamp it describes. Before making a platform change, preserve chart ranges, relevant alerts, tasks, event times, and the exact affected VM and host. If escalation is warranted, generate a Log Collector bundle for the incident window and record AOS and AHV versions, cluster serial, and recent changes. That packet lets another engineer test the same hypothesis without relying on memory from the incident call.

## Summary

- Prism Central unifies multi-cluster health monitoring, alerts, events, tasks, and performance analytics.
- Run NCC-based health checks proactively and after changes to catch configuration drift and service faults.
- Diagnose intermittent slowdowns by correlating guest and host metrics across the exact incident time window.
- High CPU Ready indicates scheduling wait times, while rising I/O latency indicates storage contention or bottlenecked tiers.
- Collect targeted Log Collector bundles and exact version metadata whenever escalating platform issues to vendor support.
