---
id: ncpmci-l-4.1
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-4.1]
lang: en
title: "Manage capacity"
summary: "Monitor compute, memory, and storage runway in Prism Central, model upcoming workload growth with What-If scenarios, and right-size overprovisioned VMs proactively."
scenario: "Finance asks whether your existing Nutanix cluster can absorb 25 new VMs next quarter without triggering low-capacity alerts. You must analyze current runway, identify waste, and run a capacity planning model."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism Datasheet"
    checked: 2026-12-18
    expect: ["infrastructure health, performance, and capacity", "real-time monitoring and advanced analytics", "prism central management plane"]
  - url: https://www.nutanix.com/blog/what-is-new-in-nutanix-prism-7-5
    title: "What is New in Nutanix Prism Central 7.5"
    checked: 2026-12-18
    expect: ["cpu, memory, and disk resources", "resource consumption before issues arise"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An application consolidation project plans to move twenty-five new VMs onto your six-node production cluster in ninety days. Meanwhile, storage usage has climbed steadily over the past quarter and a weekly health review flagged occasional memory pressure on one host. Before procurement approves a hardware purchase order, leadership wants data-backed answers: how many days of runway remain, which resource runs out first, can right-sizing reclaim capacity, and how many additional nodes would restore healthy headroom?

## What you need to know

### Capacity runway and the three constrained resources

In a hyperconverged cluster, capacity is bounded by whichever core resource runs out **first**:

- **CPU:** Measured by sustained host utilization, CPU Ready wait times, and growth trends.
- **Memory:** Often the first bottleneck in enterprise virtualization environments because active guest memory cannot be deduplicated or compressed as aggressively as disk data.
- **Storage:** Bounded by usable capacity after accounting for Redundancy Factor (RF2 or RF3), container optimization savings, snapshots, and mandatory rebuild reserve headroom.

Never average utilization across unrelated clusters when planning a single application deployment. Evaluate each cluster's **Capacity Runway** view inside Prism Central, which forecasts days remaining until CPU, memory, or storage reaches threshold limits based on historical consumption patterns.

### Effective capacity versus raw capacity

Understand the difference between raw physical hardware and **effective capacity** usable for workloads. On a cluster protected with RF2 or RF3, replica copies reduce raw storage immediately. High Availability (HA) reservations reduce usable compute and memory because one node's worth of capacity must remain available to restart VMs during a host failure. Treating 100 percent of installed RAM or raw disk as allocatable creates an outage waiting to happen when a single node fails or goes into maintenance mode.

### Identifying and reclaiming VM inefficiency

Before buying new hardware, inspect workload efficiency analytics inside Prism Central (and Intelligent Operations / X-FIT capabilities where licensed). Look for four common inefficiency categories:

- **Overprovisioned VMs:** VMs allocated far more vCPUs or RAM than historical peaks justify. Right-sizing them frees real host memory and reduces CPU scheduling contention.
- **Inactive (Zombie) VMs:** Powered-off or idle test VMs retaining storage allocations and abandoned backups for months.
- **Bully VMs:** Workloads generating disproportionate I/O or CPU demand that starve neighbor VMs.
- **Constrained VMs:** VMs consistently hitting CPU or memory limits that genuinely need more resources.

Always confirm ownership and peak business cycles (such as month-end billing or annual reporting) with the application team before shrinking an apparently overprovisioned VM.

### What-If capacity planning scenarios

Prism Central **Capacity Planning (What-If)** scenarios let administrators model future demand against real cluster telemetry before opening purchase orders. You can simulate adding specific workload profiles (number of VMs, vCPUs, RAM, storage, and expected growth rate), observe how the runway chart shifts, and receive node-expansion recommendations matching your cluster's hardware family.

Run separate scenarios for both *normal operations* and *N+1 failure headroom* so procurement understands both minimum compliance and safe operating margins.

### Automated reporting and expansion triggers

Configure automated capacity runway alerts and scheduled monthly reports for infrastructure leadership. Establish clear internal lead times (for example, begin hardware quoting when runway falls below 120 days and place orders before 90 days) because server procurement, racking, cabling, and Foundation expansion take weeks.

When presenting capacity recommendations to finance or executive stakeholders, separate organic baseline growth from discrete project additions such as database migrations or VDI expansions. Showing both scenarios side by side makes budget approvals straightforward and avoids surprise emergency orders when a major business initiative accelerates ahead of schedule. Keep historical monthly snapshots of runway reports so your team can compare projected versus actual consumption and refine future planning assumptions continuously.

| Capacity metric or tool | Primary question answered | Action triggered |
|---|---|---|
| Capacity Runway | Which resource (CPU, RAM, storage) runs out first? | Prioritize targeted expansion before SLA breach |
| Effective Capacity | How much capacity survives RF + HA reserve? | Prevent over-commitment during node outages |
| Overprovisioned / Inactive VMs | Where is wasted capacity sitting unused? | Reclaim space and right-size before buying nodes |
| What-If Scenarios | Can the cluster absorb upcoming project VMs? | Generate accurate node-add forecasts |
| Rebuild Reserve | Is enough free disk left for self-healing? | Protect data resiliency during drive/node failures |

## How it works in practice

Prepare a data-backed capacity answer for the twenty-five incoming VMs:

1. Open Prism Central **Capacity Runway** for the target six-node cluster and record current days remaining for CPU, memory, and storage individually.
2. Check **Data Resiliency Status** and effective capacity to verify HA reservation and rebuild reserve space remain intact.
3. Review VM efficiency findings to list overprovisioned VMs, powered-off VMs, and old snapshots. Share the reclaim list with application owners for approval.
4. Create a **What-If Planning Scenario** representing the twenty-five incoming VMs (accurate vCPU, RAM, disk size, and expected start date).
5. Compare the projected runway against your organization's minimum headroom policy (for example, at least 180 days post-onboarding and N+1 failover headroom).
6. If memory or storage drops below threshold, capture the Prism recommended node addition and attach both the scenario report and reclaim savings summary to the procurement ticket.
7. Schedule a recurring monthly capacity review so unexpected growth or snapshot sprawl is caught early.

## Common pitfalls

- **Planning with raw disk capacity instead of usable effective capacity.** Ignoring RF2/RF3 overhead and rebuild reserves causes premature low-space emergencies.
- **Averaging CPU and RAM across multiple clusters.** One exhausted production cluster fails even if a separate DR cluster sits mostly idle.
- **Shrinking "overprovisioned" VMs without checking monthly peaks.** A payroll or tax VM that looks idle mid-month may spike hard during month-end close.
- **Waiting until runway drops below 30 days to quote hardware.** Supply chain and rack provisioning cycles often exceed a month.
- **Leaving forgotten snapshots and abandoned test VMs uncleaned.** Stale artifacts silently erode usable storage runway.

## Exam focus

- Know that capacity runway evaluates CPU, memory, and storage independently and highlights the first constraint.
- Distinguish raw hardware capacity from effective usable capacity (accounting for RF and HA reservations).
- Identify overprovisioned, inactive, bully, and constrained VM profiles and know the right remediation for each.
- Understand how What-If capacity planning scenarios model future workloads and hardware expansion needs.

## Summary

- Cluster capacity is constrained by whichever resource (CPU, memory, or storage) reaches threshold first.
- Always plan against effective capacity with RF2/RF3 overhead, rebuild reserve, and HA headroom intact.
- Use VM efficiency views to reclaim inactive VMs and right-size overprovisioned workloads before expanding hardware.
- Model upcoming projects with Prism Central What-If scenarios to justify hardware expansion accurately.
- Automate capacity runway alerts with enough lead time to cover procurement and installation windows.
