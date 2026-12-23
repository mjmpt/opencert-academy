---
id: netp-l-3.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.3]
lang: en
title: "Disaster recovery: RPO, RTO, recovery sites and high availability"
summary: "Disaster recovery and availability concepts for networks: RPO, RTO, MTTR and MTBF, cold, warm and hot sites, active-active and active-passive designs, backups and DR testing."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/recovery_point_objective
    title: "Recovery point objective (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["recovery point objective"]
  - url: https://csrc.nist.gov/glossary/term/recovery_time_objective
    title: "Recovery time objective (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["recovery time objective"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
    title: "NIST SP 800-34 Rev. 1, Contingency Planning Guide"
    checked: 2026-11-24
    expect: ["contingency planning"]
  - url: https://csrc.nist.gov/glossary/term/hot_site
    title: "Hot site (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["hot site"]
  - url: https://csrc.nist.gov/glossary/term/warm_site
    title: "Warm site (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["warm site"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Storage failure tests backup restore speed against RTO targets
A regional insurance office lost its building for three days after a burst pipe flooded the ground floor, including the server and network room. Staff could not take customer calls or open policy files. The insurer had backups, but they were on a NAS in the same room. The board now asks the IT manager: how long can we be down, how much data can we lose, and what would it cost to do better? This lesson gives the vocabulary and the options for that answer.
:::

## Compare RPO, RTO, MTBF, MTTR, and cold/warm/hot sites

### The key numbers

- **Recovery point objective (RPO)**: the maximum amount of data, measured in time, that the business accepts to lose. An RPO of 4 hours means backups or replication at least every 4 hours.
- **Recovery time objective (RTO)**: the maximum time to restore a service after a disruption.
- **Maximum tolerable downtime (MTD)**: the longest outage before the damage is unacceptable. RTO must be shorter than MTD.
- **Mean time between failures (MTBF)**: average time a component runs before it fails. Higher is better.
- **Mean time to repair or restore (MTTR)**: average time to fix it. Lower is better.

A **business impact analysis (BIA)** identifies critical processes and their RPO, RTO and MTD, and is the starting point for any plan.

### Recovery sites

| Site type | What is ready | Recovery time | Cost |
|---|---|---|---|
| Cold site | Space, power, cooling, maybe network circuits; no equipment or data | Days to weeks | Lowest |
| Warm site | Equipment installed, some connectivity, data restored from backups | Hours to days | Medium |
| Hot site | Equipment, current data (replicated), ready to take over | Minutes to hours | Highest |
| Cloud site | Resources in a cloud provider, started or scaled on demand | Minutes to hours, depends on design | Pay as used plus replication |

### High availability designs

- **Active-passive**: one system handles traffic, a standby takes over on failure (for example a firewall pair). Simple, but the standby must be tested.
- **Active-active**: both systems handle traffic at the same time and share load; if one fails, the other carries everything. Each must be sized to carry the full load alone.
- **Redundancy** at every layer: dual internet circuits from different providers and paths, redundant power supplies, link aggregation, first hop redundancy protocols (VRRP, HSRP) for default gateways, clustered firewalls.
- **Diversity**: two circuits that share the same conduit or street cabinet fail together. Ask providers for path diversity.

### Backups

- **Full**, **incremental** (changes since the last backup of any kind) and **differential** (changes since the last full backup) backups trade backup time against restore time.
- The **3-2-1 rule**: three copies of data, on two different media, with one copy off-site (or offline or immutable, which also protects against ransomware).
- Back up **network device configurations** as well as data.
- **Snapshots** are quick but often live on the same system; they are not a replacement for off-site backups.

### Testing the plan

A plan that was never tested usually fails. Test methods, from light to heavy:

- **Tabletop exercise**: walk through a scenario in a meeting.
- **Validation tests**: restore a backup, fail over one system.
- **Parallel processing**: run the recovery site alongside production.
- **Full failover**: move production to the recovery site.

Record actual recovery times and compare them with the RTO.

### Contingency documents

A **business continuity plan (BCP)** keeps the business running during a disruption (people, processes, alternate work locations); a **disaster recovery plan (DRP)** restores IT systems. Both list contacts, roles, decision authority, communication templates and step-by-step runbooks. Keep printed or offline copies, because the documents must be reachable when the network is not.

## Match replication and HA clusters to business continuity SLAs

The IT manager runs a quick BIA with department heads:

| Service | RPO | RTO | Notes |
|---|---|---|---|
| Phone system (cloud PBX) | n/a | 1 hour | Needs internet from any site |
| Policy database | 15 minutes | 4 hours | Customer-facing |
| File shares | 24 hours | 2 days | Internal |
| Email | n/a (cloud) | 1 hour | Already in a SaaS service |

Recommendations:

1. **Policy database**: replicate every 5 minutes to a cloud recovery environment (a warm site in the cloud) with a runbook to start it in under 2 hours.
2. **File shares**: nightly backups to an immutable cloud backup, plus local snapshots for quick restores of single files.
3. **Network**: dual internet circuits from two providers using different entry points into the building; a firewall pair in active-passive mode; nightly configuration backups of all network devices to the cloud.
4. **People**: staff laptops can work from home with VPN and the cloud phone app, which covers the phone RTO even if the building is lost.
5. **Testing**: a tabletop exercise each quarter and a full database failover test twice a year.

The board accepts the cost after comparing it with the three-day outage, which cost more in lost business than the yearly DR budget.

Conduct timed restore drills at least twice a year; discovering that a tape or cloud snapshot takes eight hours to restore defeats a two-hour RTO promise.

:::predict Which metric specifies the maximum acceptable age of data lost during an outage?
Recovery Point Objective (RPO) defines how much recent data loss the business can tolerate, driving backup and replication frequency.
:::

:::warning Avoid relying on unverified backups or single-region replicas
- **Backups in the same room as production.** One flood or fire destroys both. Keep a copy off-site or in the cloud.
- **Never testing restores.** Backups may be incomplete or corrupt. Restore regularly.
- **Two circuits on the same physical path.** One excavator cuts both. Ask for path diversity.
- **Active-active nodes sized at 50 percent each.** When one fails, the other cannot carry the load. Size each for the full load.
- **RTO set without the business.** IT guesses do not match business needs. Use a BIA.
- **Forgetting network device configurations.** Rebuilding a firewall from memory delays recovery. Back them up.
- **Forgetting people and access in the plan.** Staff need to know where to go, how to connect and whom to call. A plan that covers servers but not VPN capacity, laptops and contact lists fails on the first morning of a disaster.
:::

:::exam-lens Calculate recovery site tiers and availability trade-offs
- Define RPO, RTO, MTD, MTBF and MTTR and apply them in a scenario.
- Compare cold, warm, hot and cloud recovery sites.
- Explain active-active and active-passive designs and redundancy at each layer.
- Explain backup types, the 3-2-1 approach and DR testing methods.

Key takeaways:

- RPO limits data loss; RTO limits downtime; both come from a business impact analysis.
- Recovery sites trade cost against recovery time: cold, warm, hot, cloud.
- Redundant, diverse components and HA pairs remove single points of failure.
- Backups need off-site or immutable copies and regular restore tests.
- Test the plan and compare real recovery times with the targets.
:::
