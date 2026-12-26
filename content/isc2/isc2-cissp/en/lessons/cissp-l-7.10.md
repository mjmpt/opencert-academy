---
id: cissp-l-7.10
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.10]
lang: en
title: "Implement recovery strategies"
summary: "Backup types and storage strategies, recovery site options, multiple processing sites, system resilience, high availability, quality of service and fault tolerance, chosen to meet RTO and RPO targets."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "SP 800-34 Rev. 1, Contingency Planning Guide for Federal Information Systems (NIST)"
    checked: 2026-11-25
    expect: ["contingency planning"]
  - url: https://csrc.nist.gov/glossary/term/hot_site
    title: "Hot site (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["hot site"]
  - url: https://csrc.nist.gov/glossary/term/redundant_array_of_independent_disks
    title: "Redundant array of independent disks (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["redundant array"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A mid-size online pharmacy completes a business impact analysis. The order system may be down for at most two hours and may lose at most five minutes of orders. The finance system may be down for three days and lose a day of data. The company's current setup does not match either: nightly backups to a NAS in the same server room, and no second site. When the CFO sees the numbers, she asks the IT director for a recovery strategy for each system, with costs, before the next budget meeting. This lesson covers the building blocks: backups, sites, resilience, high availability and fault tolerance.
:::

## What you need to know

### Recovery objectives drive the strategy

The business impact analysis sets the targets:

- **Recovery time objective (RTO)**: the maximum acceptable time to restore a system or process after a disruption.
- **Recovery point objective (RPO)**: the maximum acceptable data loss, measured in time.
- **Maximum tolerable downtime (MTD)**: the total time the business can survive the outage of a process; RTO must fit inside it.

Lower RTO and RPO cost more. The strategy matches spending to the value of each system. NIST SP 800-34 describes how contingency strategies follow from these targets.

### Backup types

| Type | What it copies | Backup speed | Restore needs |
|---|---|---|---|
| Full | All selected data | Slowest | The full backup only |
| Incremental | Changes since the last backup of any type | Fastest | Last full plus every incremental since |
| Differential | Changes since the last full backup | Medium, grows daily | Last full plus the latest differential |

Other techniques: **snapshots** (point-in-time copies of volumes or virtual machines, fast but often on the same storage), **replication** (continuous or near-continuous copy to another system, which supports very low RPO but also replicates corruption and deletions), and **journaling** (logs of transactions that can be replayed).

### Backup storage strategies

- Follow the common **3-2-1** idea: at least three copies, on two different media or systems, one offsite.
- Keep at least one copy **offline or immutable**, because ransomware targets reachable backups.
- **Encrypt** backups and protect the keys separately.
- Use **electronic vaulting** (bulk transfer of backups to an offsite location) or **remote journaling** (transfer of transaction logs) to move data offsite.
- **Test restores** regularly; a backup is only proven by a successful restore.

### Recovery sites

| Site | What it has | Recovery time | Cost |
|---|---|---|---|
| Hot site | Fully equipped, data current or nearly current, ready to run | Minutes to hours | Highest |
| Warm site | Equipment and connectivity, data needs restoring | Hours to days | Medium |
| Cold site | Space, power and cooling only | Days to weeks | Lowest |
| Mobile site | Equipment in a trailer or container, moved where needed | Varies | Medium |
| Reciprocal agreement | Another organization hosts you in a disaster | Uncertain | Low, but hard to enforce |
| Cloud recovery | Replicated systems or images started on demand in the cloud | Minutes to hours | Pay mostly when used |

### Multiple processing sites

Running workloads **active-active** in two or more sites means a site failure only reduces capacity. **Active-passive** keeps a standby site ready to take over. Sites must be far enough apart not to share the same regional disaster.

### Resilience, high availability and fault tolerance

- **Fault tolerance** lets a system keep running when a component fails, with no interruption: redundant power supplies, **RAID**, redundant network paths.
- **High availability (HA)** keeps a service available with minimal downtime, often through clustering and automatic failover; a short interruption may occur.
- **Resilience** is the broader ability to withstand and recover from disruptions, including design choices such as graceful degradation.

RAID levels to know: **RAID 0** stripes data with no redundancy (performance only); **RAID 1** mirrors; **RAID 5** stripes with distributed parity and survives one disk failure; **RAID 6** uses double parity and survives two; **RAID 10** combines mirroring and striping. RAID protects against disk failure, **not** against deletion, corruption or ransomware, so it is never a backup.

### Quality of service

**Quality of service (QoS)** prioritizes critical traffic, such as voice, replication or order processing, over less important traffic during congestion, which keeps key services usable in degraded conditions.

## How it works in practice

### The pharmacy's strategy

```text
Order system (RTO 2 h, RPO 5 min)
  Database: synchronous replication to a cloud region 300 km away (RPO near zero)
  App tier: images ready in the cloud; automated failover runbook (RTO < 1 h)
  Protection against corruption: snapshots every 15 min + immutable daily backup
  Local resilience: clustered app servers, RAID 10 storage, dual power, two ISPs

Finance system (RTO 3 days, RPO 24 h)
  Nightly full backup to immutable cloud storage; restore to cloud on demand
  Quarterly test restore with finance users validating data

All systems
  3-2-1 backups; one immutable copy; backup admin accounts with phishing-resistant MFA
  QoS gives replication and order traffic priority on the WAN
```

### Checking the numbers

The IT director confirms with a test: failing over the order system takes 47 minutes, and data loss in the test is under one minute. The finance restore takes 9 hours. Both meet their targets, and the results go into the BC report.

### Reconcile the order system's recovery evidence

The pharmacy's order database reports a healthy replica in the alternate region, but the quarterly restore exercise finds that the application image there uses an older configuration. The business target is two hours for service restoration and five minutes of order loss. Replication status alone does not demonstrate that the complete service can meet the RTO, and it does not protect against every form of corruption. The recovery owner records the observed replication point, measures the time to start the application with the current configuration, and asks the order manager to verify a sample of recovered orders. The team also confirms that an immutable backup remains available if replicated data is unusable. It records the measured restore time and data point against the targets, then assigns an image update and a repeat exercise. This evidence can justify the strategy more clearly than a green backup status. It also distinguishes a fast copy from a recoverable business service, while preserving a separate recovery path for damaged or deleted data.

:::predict The order database replica is current, but the alternate region has an older application configuration. The business targets are a two-hour RTO and five-minute RPO. Is the replica status enough to claim recovery readiness?
No. Measure full service restoration with the correct application configuration, verify recovered orders with the business owner, and compare elapsed time and data loss with both targets. Keep the immutable backup as a separate recovery option because replication can also copy corruption or deletion.
:::

:::warning Common pitfalls
- **Treating RAID or replication as backup.** Both copy deletions and corruption.
- **Backups in the same room as the servers.** One fire or ransomware attack takes both.
- **Never testing restores.** Untested backups often fail when needed.
- **Choosing a cold site for a system with a two-hour RTO.** Match the site to the RTO.
- **Reciprocal agreements without capacity checks.** The partner may be hit by the same event.
- **Forgetting backup security.** Attackers target backup consoles and accounts.
:::

:::exam-lens Exam focus
- Relate RTO, RPO and MTD to recovery choices.
- Compare full, incremental and differential backups and their restore needs.
- Choose among hot, warm, cold, mobile, reciprocal and cloud recovery sites.
- Distinguish fault tolerance, high availability and resilience; know RAID levels.
- Explain why offline or immutable backups and test restores matter.
:::

## Summary

- RTO and RPO from the business impact analysis drive the strategy and the cost.
- Incremental backups are fast to take but slow to restore; differentials are in between.
- Keep 3-2-1 copies with one offline or immutable, encrypted and tested.
- Hot, warm and cold sites trade cost against recovery time; cloud recovery adds flexibility.
- Fault tolerance avoids interruption; HA minimizes it; RAID is not a backup.
- QoS keeps critical traffic flowing when capacity is short.
