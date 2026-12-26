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

:::brief Scenario
A regional warehouse operates a three-node Nutanix cluster running local inventory VMs. Corporate policy requires hourly off-site replication directly to the headquarters cluster over a constrained WAN link. Because this branch uses a straightforward cluster-to-cluster topology without complex multi-tier boot runbooks, the team uses Prism Element-based Data Protection (Remote Sites and Protection Domains). You must configure the remote site pairing, protect the required VMs and Volume Groups, verify snapshots, and prepare a clean failback checklist.
:::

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

:::predict The warehouse domain is scheduled hourly. At 13:00 the source snapshot starts, its remote replication finishes at 13:53, and the 14:00 task is already queued. The WAN team confirms there was no outage, and the same long transfer appears on three ordinary weekdays. What should the administrator verify before changing the schedule?
Check whether the repeated delta volume and transfer duration exceed the available WAN throughput, then compare the measured remote snapshot age with the accepted RPO. The evidence describes sustained queueing, so verify workload change rate and throttling with the link owner before selecting a new interval or bandwidth window.
:::

```oca-lab
{
  "id": "ncpmci-3-3-warehouse-replication-review",
  "type": "branch",
  "title": "Review the warehouse replication queue",
  "prompt": "Use the recorded transfer timings and recovery requirement to choose the next administrative check.",
  "start": "timing",
  "nodes": {
    "timing": {
      "prompt": "Three ordinary weekdays show a 13:00 snapshot transfer finishing at 13:53, with the 14:00 run queued. The WAN team reports no outage. Which evidence should you inspect next?",
      "choices": [
        {
          "label": "Compare repeated delta sizes and transfer duration with link throughput and the accepted RPO.",
          "next": "membership",
          "verdict": "best",
          "outcome": "A sustained capacity mismatch is tested against the actual recovery target.",
          "explain": "The same long transfer recurs without an outage, which supports queue pressure as a working explanation. Delta volume and usable throughput establish whether throttling, workload growth, or the interval needs attention."
        },
        {
          "label": "Increase the interval immediately because any queue proves the hourly schedule is wrong.",
          "verdict": "avoid",
          "outcome": "The change could silently increase the recoverable data gap.",
          "explain": "A queued task is evidence to investigate, but changing the interval before measuring the delta and accepted RPO can make recovery less current without addressing the limiting transfer rate."
        }
      ]
    },
    "membership": {
      "prompt": "The application inventory lists a database Volume Group added last week, but the Protection Domain entity list does not. What should the operator do before declaring recovery coverage complete?",
      "choices": [
        {
          "label": "Add or explicitly account for the Volume Group under the approved change, then verify a remote snapshot contains the intended recovery set.",
          "verdict": "avoid",
          "outcome": "Coverage remains unresolved until membership and snapshot evidence are checked.",
          "explain": "The missing Volume Group is concrete evidence of a protection gap. Follow the domain change process and verify the resulting remote point rather than assuming the VM entry includes separately managed data."
        },
        {
          "label": "Confirm the Volume Group is included or document an approved exclusion, then check a completed remote snapshot against the application recovery inventory.",
          "verdict": "best",
          "outcome": "The recovery set is reconciled with explicit domain membership.",
          "explain": "Protection Domains use explicit entity membership. Matching the application inventory to a completed remote snapshot tests both configuration and actual recoverability for the newly added data."
        }
      ]
    }
  },
  "trademark": "Illustrative Nutanix cluster protection exercise. Nutanix is a trademark of Nutanix, Inc. OpenCert Academy is not affiliated with or endorsed by Nutanix."
}
```

:::warning Common pitfalls
- **Forgetting the reverse Remote Site definition.** Configuring only one direction delays failback until an outage forces manual setup under pressure.
- **Omitting new VMs from a manual Protection Domain.** Unlike category-based policies, Protection Domains do not automatically protect newly deployed VMs.
- **Ignoring replication lag against WAN throughput.** Scheduling 15-minute snapshots over a link that needs 40 minutes to transfer delta blocks silently breaks RPO.
- **Deploying Metro Availability without an external Witness.** Placing the Witness inside one of the two sites defeats split-brain protection.
- **Powering VMs back on at the source site after an unplanned Activate.** Starting stale source VMs causes conflicting writes and duplicate IPs unless the old site is properly fenced and resynced first.
:::

:::exam-lens Exam focus
- Know the architectural differences between Prism Element Protection Domains and Prism Central Protection Policies / Recovery Plans.
- Distinguish **Migrate** (planned, final sync, zero data loss) from **Activate** (unplanned, promotes latest remote snapshot).
- Understand the role of Remote Sites, container mappings, Consistency Groups, and WAN throttling.
- Remember the purpose of a third-site Witness for Metro Availability split-brain prevention.
:::

### Reading replication evidence before changing protection

A healthy Protection Domain status is not by itself proof that the warehouse meets its recovery point objective. The administrator should compare the schedule, the age of the newest remote snapshot, and the completion time of the replication task. A schedule says when work is intended to start. A completed remote snapshot shows what data is actually available at the destination. If a replication task remains active when the next interval begins, the displayed schedule can look compliant while the recoverable point grows older. Check several cycles, including a busy business period, before accepting the design.

Suppose the branch records a local snapshot at 13:00, starts transferring it at 13:04, and reports completion at 13:53. The next hourly run begins at 14:00. That leaves little room for a larger delta or a brief WAN interruption. The first explanation might be that the interval is too short. Another possibility is that a large first synchronization is still in progress, or that a one-time backup created an unusually large change set. Compare the initial seed with later deltas and inspect task durations before changing the recurring schedule. If later deltas consistently finish quickly, the seed event should not be mistaken for normal steady-state behavior. If each delta takes nearly the full interval, the RPO target and available throughput are misaligned.

Use a measured response. Confirm the protected entities and their change rate, inspect replication history, then coordinate a bandwidth window or adjust throttling only when the link owner agrees. Extending an interval can reduce queue pressure but also increases the maximum amount of data lost during an outage. Shortening it without increasing usable transfer capacity can make the queue worse. Document the expected remote snapshot age, the observed worst case, and the owner who accepts the gap.

Protection membership also needs routine review. Because the domain uses explicit membership, a VM created after the last review may never be protected. Compare the current application inventory with the entities listed in the domain and verify any associated Volume Groups. A new database VM without its data Volume Group can produce a bootable but unusable recovery. A newly added reporting VM may be intentionally excluded, but that decision belongs in the application recovery record. Recheck membership after migrations, renames, and application changes rather than assuming the protection construct follows business ownership automatically.

During recovery, record the decision boundary between planned migration and unplanned activation. Planned work allows the source to stop cleanly and send a final delta. An outage may make that final transfer impossible, so activation uses the newest available remote point. Before restarting the original site after activation, establish which site is authoritative and prevent both copies from accepting writes. The old site may have continued processing locally during a network partition. Reconcile those writes through the approved recovery procedure before returning service. A reverse Remote Site definition makes the path available, but it does not decide which copy contains the valid business record.

## Summary

- Prism Element-based DR pairs clusters directly via Remote Sites and Async DR Protection Domains.
- Entities must be added explicitly to Protection Domains; use Consistency Groups for multi-VM point-in-time alignment.
- Use **Migrate** for planned zero-loss cutovers and **Activate** for unplanned outages.
- Always configure reverse Remote Sites and test replication throughput against scheduled RPO intervals.
- Metro Availability stretches synchronous containers across low-latency sites with a third-site Witness preventing split-brain.
