---
id: ncpmci-l-3.3
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-3.3]
lang: en
title: "Configure Prism element-based DR"
summary: "Configure remote sites, Protection Domains, replication schedules, Metro Availability concepts, and manual failover/failback workflows using Prism Element."
scenario: "A remote branch cluster needs direct asynchronous replication to a central datacenter cluster without relying on full Prism Central Recovery Plan orchestration. You must configure Prism Element remote sites and Protection Domains."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism Datasheet"
    checked: 2026-12-18
    expect: ["prism element is for single cluster operations", "prism central management plane"]
  - url: https://www.nutanix.com/library/datasheets/nci-edge
    title: "Nutanix Cloud Infrastructure Edge"
    checked: 2026-12-18
    expect: ["built-in data replication and recovery", "tunable redundancy factor with choice of rf2 or rf3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional warehouse operates a three-node Nutanix cluster running local inventory VMs. Corporate policy requires hourly off-site replication directly to the headquarters cluster over a constrained WAN link. Because this branch uses a straightforward cluster-to-cluster topology without complex multi-tier boot runbooks, the team uses Prism Element-based Data Protection (Remote Sites and Protection Domains). You must configure the remote site pairing, protect the required VMs and Volume Groups, verify snapshots, and prepare a clean failback checklist.

## What you need to know

### Prism Element-based DR versus Prism Central-based DR

Prism Element-based Data Protection operates directly between individual Nutanix clusters using **Remote Sites** and **Protection Domains (PDs)**. Unlike Prism Central-based DR, which uses categories, Availability Zones, and automated Recovery Plans, Prism Element-based DR protects explicitly selected VMs, Volume Groups, or consistency groups manually assigned inside each Protection Domain.

This model remains important in branch/edge topologies, direct cluster-to-cluster replication, legacy environments, and recovery workflows when Prism Central is unavailable. However, it lacks automated multi-stage boot orchestration and category-driven assignment found in Prism Central Recovery Plans.

### Remote Site configuration

Before building Protection Domains, configure a **Remote Site** inside Prism Element on both the source and target clusters. Supply the remote cluster's virtual IP address (or CVM addresses where required), bandwidth throttling policies if the WAN link is shared with live business traffic, and network mappings (vStore / container mappings) so replicated data lands in the right storage container at the target cluster.

Test connectivity and verify that firewall ports allow AOS replication traffic between the two clusters. Always set up reverse Remote Site definitions on the target cluster as well so future failbacks work cleanly without scrambling during an outage.

### Async DR Protection Domains and Consistency Groups

An **Async DR Protection Domain** groups VMs and Volume Groups that share a common snapshot and replication schedule (for example, hourly with 24 local and 7 daily remote snapshots). Inside a Protection Domain, entities can be grouped into **Consistency Groups** so related disks capture crash-consistent (or VSS application-consistent with NGT) snapshots at the exact same moment.

Be mindful of WAN bandwidth when scheduling replication intervals. If a scheduled snapshot takes longer to replicate than the interval between schedules, pending replications queue up and actual RPO drifts past target SLA. Adjust schedule intervals, enable compression on the wire if appropriate, or apply network bandwidth schedules during peak business hours.

### Metro Availability overview

For environments demanding near-zero downtime across very low-latency sites, Nutanix **Metro Availability** stretches a single storage container synchronously between two clusters (active-passive write access per container), paired with a **Witness** service placed in a third independent failure domain to prevent split-brain scenarios during a link partition. Remember that Metro Availability requires strict low-latency networking and matching configuration prerequisites; verify Nutanix release requirements before proposing Metro for a remote site.

### Activate, Migrate, and Failback workflows

During a real outage or planned maintenance window, Prism Element provides two primary takeover actions on a Protection Domain:

- **Migrate (Planned):** Stops active workloads cleanly at the source, runs one final delta replication, moves ownership to the remote cluster, and updates direction cleanly for zero data loss.
- **Activate (Unplanned):** Promotes the remote cluster's latest available replicated snapshot immediately when the source cluster is offline or unreachable.

After the primary site recovers, do not simply reverse replication blindly before reconciling split data. Re-establish communication, restore or re-sync changed blocks from the active recovery site back to the primary site, and use a planned **Migrate** back during a maintenance window.

| Feature | Prism Element DR (Protection Domains) | Prism Central DR (Protection Policies / RPs) |
|---|---|---|
| Management plane | Individual Prism Element cluster UI | Centralized Prism Central UI |
| Entity selection | Manual VM/VG selection per PD | Dynamic category-based assignment |
| Orchestration | Manual activation and VM power-on | Automated Recovery Plan stages & scripts |
| Site pairing | Direct Remote Site cluster pairing | Availability Zones (PC-to-PC) |
| Typical use case | Simple cluster-to-cluster or ROBO Async DR | Multi-cluster enterprise DR with strict RTO |

## How it works in practice

Set up direct cluster-to-cluster Async DR between the branch cluster and headquarters cluster:

1. Verify that both clusters have healthy data resiliency, matching NTP time, adequate free storage capacity, and open replication firewall ports.
2. In Prism Element on the branch cluster, open **Data Protection > Remote Site** and add the headquarters cluster VIP, storage container mapping, and optional WAN throttling schedule.
3. Repeat the reverse Remote Site configuration on the headquarters cluster pointing back to the branch cluster.
4. On the branch cluster, create a new **Async DR Protection Domain** (`pd-warehouse-core`).
5. Add the warehouse inventory VMs and any attached Volume Groups to the Protection Domain, grouping dependent database and app VMs inside a Consistency Group.
6. Configure the replication schedule (for example, every 60 minutes) and define local and remote retention counts aligned with available container capacity.
7. Monitor the initial replication task until it completes, then verify that recent snapshots appear cleanly on the headquarters cluster. Document step-by-step **Activate** and **Migrate** failback instructions in the branch runbook.

## Common pitfalls

- **Forgetting the reverse Remote Site definition.** Configuring only one direction delays failback until an outage forces manual setup under pressure.
- **Omitting new VMs from a manual Protection Domain.** Unlike category-based policies, Protection Domains do not automatically protect newly deployed VMs.
- **Ignoring replication lag against WAN throughput.** Scheduling 15-minute snapshots over a link that needs 40 minutes to transfer delta blocks silently breaks RPO.
- **Deploying Metro Availability without an external Witness.** Placing the Witness inside one of the two sites defeats split-brain protection.
- **Powering VMs back on at the source site after an unplanned Activate.** Starting stale source VMs causes conflicting writes and duplicate IPs unless the old site is properly fenced and resynced first.

## Exam focus

- Know the architectural differences between Prism Element Protection Domains and Prism Central Protection Policies / Recovery Plans.
- Distinguish **Migrate** (planned, final sync, zero data loss) from **Activate** (unplanned, promotes latest remote snapshot).
- Understand the role of Remote Sites, container mappings, Consistency Groups, and WAN throttling.
- Remember the purpose of a third-site Witness for Metro Availability split-brain prevention.

## Summary

- Prism Element-based DR pairs clusters directly via Remote Sites and Async DR Protection Domains.
- Entities must be added explicitly to Protection Domains; use Consistency Groups for multi-VM point-in-time alignment.
- Use **Migrate** for planned zero-loss cutovers and **Activate** for unplanned outages.
- Always configure reverse Remote Sites and test replication throughput against scheduled RPO intervals.
- Metro Availability stretches synchronous containers across low-latency sites with a third-site Witness preventing split-brain.
