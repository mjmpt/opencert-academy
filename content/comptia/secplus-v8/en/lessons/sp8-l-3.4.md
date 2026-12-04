---
id: sp8-l-3.4
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-3.4]
lang: en
title: "\"Resilience and recovery: sites, redundancy, power, backups, testing and RTO/RPO\""
summary: "How to keep services running and recover them, from hot sites and UPS to immutable backups, failover tests and recovery metrics."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "SP 800-34 Rev. 1, Contingency Planning Guide for Federal Information Systems (NIST)"
    checked: 2026-11-24
    expect: ["contingency"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/disaster-recovery-dr-objectives.html
    title: "Disaster recovery objectives (AWS Well-Architected Reliability Pillar)"
    checked: 2026-11-24
    expect: ["Recovery Time Objective"]
  - url: https://learn.microsoft.com/en-us/azure/backup/backup-azure-immutable-vault-concept
    title: "Immutable vault for Azure Backup (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["immutable"]
  - url: https://csrc.nist.gov/pubs/sp/800/184/final
    title: "SP 800-184, Guide for Cybersecurity Event Recovery (NIST)"
    checked: 2026-11-24
    expect: ["recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional bank's core banking system went down for nine hours after a storage controller failed and the standby controller had a firmware bug. During the outage, branches could not open accounts and the call center had no customer data. The regulator asks for a resilience plan with recovery targets. At the same time, the CISO worries about ransomware, because last year a peer bank lost its backups along with its servers. The infrastructure director has to deliver one plan that covers both hardware failure and attack.

## What you need to know

### Resilience versus recovery

**Resilience** keeps a service running through a failure. **Recovery** brings it back after it stops. You need both. NIST SP 800-34 covers contingency planning for system outages, and NIST SP 800-184 focuses on recovering from cybersecurity events, where the cause may still be present.

### Recovery metrics

- **Recovery time objective (RTO)**: the maximum acceptable time from outage to restored service. AWS defines it as the maximum acceptable delay between the interruption of service and restoration of service.
- **Recovery point objective (RPO)**: the maximum acceptable amount of data loss, measured in time since the last good copy.
- **Mean time to repair (MTTR)**: the average time to fix a failure.
- **Mean time between failures (MTBF)**: the average time a component runs before it fails.

These targets come from the business. A lower RTO or RPO costs more.

### High availability

- **Load balancing**: several active nodes share the work. If one fails, the others carry the load.
- **Clustering**: nodes work together as one system, often active-passive, with automatic failover.
- **Redundancy** at every layer: power supplies, network links, storage controllers, sites.

### Site considerations

| Site | Ready to run | Data | Cost | Typical RTO |
|---|---|---|---|---|
| Hot | Fully equipped and running | Near real time | Highest | Minutes to hours |
| Warm | Hardware ready, needs setup and data | Recent backups | Medium | Hours to a day or more |
| Cold | Space, power and network only | None on site | Lowest | Days to weeks |

**Geographic dispersion** puts sites far enough apart that one regional event does not hit both.

### Diversity and capacity

- **Platform diversity**: different operating systems, vendors or technologies, so one flaw does not hit everything. The bank's identical standby controller shared the same firmware bug.
- **Multi-cloud**: using more than one provider to avoid a single provider outage, at the cost of complexity.
- **Continuity of operations (COOP)**: how the organization keeps essential functions going, including manual workarounds.
- **Capacity planning**: enough **people**, **technology** and **infrastructure** to run in degraded mode and to recover.

### Power

- **Uninterruptible power supply (UPS)**: batteries that cover short outages and the gap until generators start.
- **Generators**: run for hours or days with fuel.

### Backups

- **Onsite and offsite**: onsite copies restore fast, offsite copies survive a site loss.
- **Frequency**: set by the RPO.
- **Encryption**: backups hold everything, so protect them like production.
- **Snapshots**: point-in-time copies of volumes or VMs, fast but often on the same storage.
- **Replication**: copies data continuously to another system. It also replicates deletions and encryption by ransomware.
- **Journaling**: records changes so you can replay to a point in time.
- **Immutable backups**: cannot be changed or deleted until retention ends. Azure Backup's immutable vault, for example, blocks operations that could lead to loss of recovery points. Immutability is the answer to ransomware that deletes backups.

### Testing

- **Tabletop exercise**: people talk through a scenario. Cheap, finds gaps in the plan.
- **Simulation**: a realistic exercise without touching production.
- **Failover test**: actually switch to the secondary system.
- **Parallel processing**: run the recovery system alongside production and compare results.

### Recovering from an attack, not only a failure

Recovery from a cyberattack differs from recovery after a hardware fault. NIST SP 800-184 stresses that the cause may still be present. If you restore servers before you remove the attacker's access, you restore the attacker too. Recovery steps therefore include confirming the root cause is fixed, resetting credentials the attacker may hold, restoring from a backup taken before the compromise, scanning restored systems, and watching them closely afterwards. This is slower than a simple failover, so plans should state a separate, realistic RTO for a cyber event.

## How it works in practice

The director's plan, with targets agreed with the business:

```text
Service: Core banking       RTO 2 h   RPO 15 min
  Primary DC: active-passive cluster, dual storage controllers from two vendors
  Secondary DC (180 km away): hot site, synchronous DB replication not possible
     at that distance -> async log shipping every 5 min
  Backups: nightly full + 15-min log backups to immutable vault, 35-day retention
           monthly copy to offline tape at third location
  Power: UPS 30 min, generator 72 h fuel, monthly generator test
Service: Online banking     RTO 1 h   RPO 5 min
  Load-balanced web tier across both DCs
Service: Internal HR app    RTO 3 days  RPO 24 h
  Nightly backup only; restore to warm capacity
Tests: tabletop each quarter; failover of core banking twice a year;
       full restore from immutable backup once a year
```

### Checking the plan against both risks

Hardware failure: the cluster fails over within the primary datacenter, and the controllers come from two vendors, so the same firmware bug cannot take out both. Site loss: the hot site takes over with at most a few minutes of data loss, within the RPO. Ransomware: replication may copy encrypted data, so recovery uses the immutable backups, which the attacker cannot delete even with admin rights.

### Measuring the result

After the first failover test, the team records the real recovery time: 1 h 40 min. That is within the RTO of 2 hours. The test also reveals that the DNS change took 25 minutes, so the team lowers the record's TTL ahead of the next test.

## Common pitfalls

- **Treating replication as backup.** Replication copies mistakes and encryption.
- **Identical redundant components.** A shared bug or flaw takes out both. Use diversity for critical parts.
- **Never testing restores.** A backup you have not restored is a hope, not a plan.
- **Setting RTO and RPO in IT alone.** The business sets them and pays for them.
- **Keeping backup admin accounts in the same domain as production.** Attackers who own the domain own the backups too. Use separate credentials and immutability.

## Exam focus

- Define RTO, RPO, MTTR and MTBF and use them in a scenario.
- Compare hot, warm and cold sites and pick one for a given RTO and budget.
- Distinguish load balancing from clustering.
- Choose backup types and settings: offsite, frequency, snapshots, replication, journaling, immutability.
- Select a test type: tabletop, simulation, failover, parallel processing.

## Summary

- Resilience keeps services up. Recovery brings them back.
- RTO limits downtime. RPO limits data loss.
- Hot, warm and cold sites trade cost against recovery speed.
- Platform diversity avoids one flaw taking out every copy.
- Immutable, offsite backups protect against ransomware.
- Test plans with tabletop exercises, failovers and real restores.
