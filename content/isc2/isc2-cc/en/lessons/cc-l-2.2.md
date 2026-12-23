---
id: cc-l-2.2
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-2.2]
lang: en
title: "Redundancy, business continuity and disaster recovery"
summary: "How redundancy and high availability keep systems running through component failures, and how business impact analysis, RTO, RPO, backups, recovery sites and tested plans keep the business running through larger disruptions."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/high_availability
    title: "High availability (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["high availability"]
  - url: https://csrc.nist.gov/glossary/term/business_continuity_plan
    title: "Business continuity plan (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["business continuity plan"]
  - url: https://csrc.nist.gov/glossary/term/disaster_recovery_plan
    title: "Disaster recovery plan (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["disaster recovery plan"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "SP 800-34 Rev. 1, Contingency Planning Guide (NIST)"
    checked: 2026-11-24
    expect: ["contingency planning"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Primary data center power loss tests RTO and RPO targets
A city's emergency dispatch centre runs its call-routing system on two servers in one building. A burst water pipe floods the server room on a Sunday night. The backup copies are on a NAS in the same room. Calls are routed by hand on paper for nine hours. In the review, the city manager asks the IT security team for a plan so that the next failure, whether a disk, a server, a building or a ransomware attack, does not stop the service that saves lives.
:::

## Distinguish redundancy, business continuity, and disaster recovery

### Redundancy and high availability

**Redundancy** means having more than one of a critical component, so that if one fails another takes over. It removes **single points of failure**. Common forms:

- **Power**: dual power supplies, uninterruptible power supplies (UPS) for short gaps, generators for long outages.
- **Storage**: RAID arrays where several disks hold data so one disk can fail without loss.
- **Servers**: clusters with two or more nodes, so a workload moves to a healthy node.
- **Network**: two internet providers, two switches, two firewalls in a failover pair.
- **Sites**: a second location that can run the service if the first is lost.

**High availability (HA)** is the goal that redundancy serves: a system that stays operational for a very high percentage of time, often stated as "nines" (99.9% is about 8.8 hours of downtime a year; 99.99% is under one hour). HA designs use **failover**, the automatic switch from a failed component to a standby one.

Redundancy is not the same as backup. A mirrored disk copies a deletion or a ransomware encryption instantly. Backups give a separate copy from an earlier point in time.

### Business continuity and disaster recovery

- **Business continuity (BC)** keeps **essential business functions** running during and after a disruption. It covers people, processes, facilities and suppliers, not just IT. A **business continuity plan (BCP)** describes how.
- **Disaster recovery (DR)** restores **IT systems and data** after a disaster. A **disaster recovery plan (DRP)** is usually part of the wider continuity effort.
- **Incident response** handles a security event. A ransomware attack may start as an incident and trigger the DR plan.

NIST groups these under **contingency planning**.

### Business impact analysis

A **business impact analysis (BIA)** finds which functions matter most and how long the business can survive without them. For each function it sets:

- **Maximum tolerable downtime (MTD)**: the longest the function can be down before the harm is unacceptable.
- **Recovery time objective (RTO)**: the target time to restore the function or system after a disruption. RTO must be shorter than MTD.
- **Recovery point objective (RPO)**: the maximum acceptable amount of **data loss**, measured in time. An RPO of 15 minutes means backups or replication must capture data at least every 15 minutes.

Low RTO and RPO cost more. The BIA lets leaders decide where that money is justified.

### Backups

Common backup types:

- **Full**: copies everything. Simple to restore, slow and large.
- **Incremental**: copies changes since the last backup of any type. Fast to take, slower to restore (full plus every incremental).
- **Differential**: copies changes since the last full backup. Restore needs the full plus the latest differential.

A common rule is **3-2-1**: three copies of data, on two different types of media, with one copy **off-site**. Many organizations add an **offline or immutable** copy that ransomware cannot encrypt. Backups that are never restored in a test cannot be trusted.

### Recovery sites

- **Hot site**: fully equipped, with current data and running systems, ready in minutes to hours. Most expensive.
- **Warm site**: equipment and connectivity in place, but data and systems need loading. Ready in hours to days.
- **Cold site**: space, power and cooling only. Equipment must be brought in. Ready in days to weeks. Cheapest.
- **Cloud recovery**: replicas or backups in a cloud region, started when needed, often a cost-effective warm or hot option.

### Testing the plans

Plans must be tested. Types, from light to heavy:

- **Checklist review** and **tabletop exercise**: people walk through the plan on paper.
- **Simulation** or **walk-through** of a scenario with the teams involved.
- **Parallel test**: recovery systems are brought up and run alongside production.
- **Full interruption test**: production is switched off and the recovery site takes over. Most realistic, highest risk.

```oca-lab
{
  "id": "cc-l-2-2-bcdr-triage",
  "type": "branch",
  "title": "Choose the right BC/DR response during a regional outage",
  "prompt": "A primary server room loses power. The critical order platform has an RPO of 15 minutes and an RTO of 1 hour. Pick the next step.",
  "trademark": "Browser simulation aligned to the ISC2 Certified in Cybersecurity (CC) exam outline. ISC2 and Certified in Cybersecurity are trademarks of ISC2, Inc. OpenCert Academy is not affiliated with ISC2.",
  "start": "outage",
  "nodes": {
    "outage": {
      "prompt": "Failover to the secondary site is available, but power restoration is estimated at 8 hours. What should the incident lead initiate?",
      "choices": [
        {
          "label": "Activate the disaster recovery failover to the warm/hot standby site",
          "next": "verify",
          "verdict": "best",
          "outcome": "Service restoration begins inside the 1-hour RTO target",
          "explain": "Waiting 8 hours violates the approved RTO when standby capacity exists."
        },
        {
          "label": "Wait for primary power to return before checking backups",
          "verdict": "avoid",
          "outcome": "The outage exceeds the 1-hour RTO with major business impact",
          "explain": "BC/DR plans exist to maintain or restore critical operations promptly."
        }
      ]
    },
    "verify": {
      "prompt": "The standby site is online. What must the team confirm before declaring recovery complete?",
      "choices": [
        {
          "label": "Verify data currency against the 15-minute RPO and test critical user workflows",
          "verdict": "best",
          "outcome": "Recovery is confirmed with validated data integrity and availability",
          "explain": "Confirmed service function and data freshness prove RTO and RPO were met."
        },
        {
          "label": "Close the incident immediately once the servers power on",
          "verdict": "avoid",
          "outcome": "Hidden replication gaps or broken integrations remain unnoticed",
          "explain": "Server startup alone does not prove business operations have recovered."
        }
      ]
    }
  }
}
```

## Match recovery sites and backups to RTO and RPO

The team's plan for dispatch:

```text
BIA: call routing  MTD 15 min  RTO 5 min   RPO 0 (no lost calls)
     CAD records   MTD 4 h     RTO 1 h     RPO 5 min
     Payroll       MTD 5 days  RTO 2 days  RPO 24 h
Redundancy (primary site):
  - Two routing servers in an active/standby cluster, UPS + generator
  - Two network carriers, two firewalls in a failover pair
Second site (hot): routing cluster at the county building 12 km away,
  synchronous replication of call state, failover tested monthly
Backups: CAD database every 5 min to second site; nightly full;
  weekly immutable copy in a cloud vault (3-2-1 plus offline)
Testing: tabletop each quarter; parallel test twice a year; one
  full interruption test per year during a low-volume window
```

### Why each choice

Call routing has no tolerance for downtime or data loss, so it gets a hot site and synchronous replication, the most expensive option. Payroll can wait days, so nightly backups and a manual restore are enough. Spending is matched to impact.

### The first full test

During the yearly test, the primary site is switched off at 03:00. Routing moves to the county site in 3 minutes, inside the RTO. The team finds one gap: the radio console at the second site uses an old configuration. It is fixed and added to the monthly checklist.

Test recovery plans under realistic constraints rather than reading binders during calm periods. Verify that backup credentials, DNS changes, and vendor support contacts remain reachable when primary identity services are offline. Include AI-assisted workflows and automated ticketing pipelines in dependency maps so teams know which manual fallback steps are required during a severe outage. After each exercise, compare actual recovery time and data loss against the approved RTO and RPO, then assign concrete remediation tickets for every gap that delayed restoration or reduced confidence in failover.

:::predict A service accepts up to 15 minutes of data loss and must be restored within 2 hours. Which metric is 15 minutes and which is 2 hours?
15 minutes is the Recovery Point Objective (RPO), and 2 hours is the Recovery Time Objective (RTO).
:::

:::warning Avoid calling an untested backup a recovery plan
- **Treating RAID or replication as backup.** Both copy mistakes and malware instantly.
- **Keeping backups in the same room** as the systems they protect.
- **Setting RTO and RPO without a BIA**, so they match neither business need nor budget.
- **Never testing restores or failover.**
- **Thinking DR covers everything.** Continuity also needs people, workspace and suppliers.
:::

:::exam-lens Calculate RTO and RPO trade-offs across outage scenarios
- Explain redundancy, single points of failure, failover and high availability.
- Distinguish business continuity, disaster recovery and incident response.
- Define MTD, RTO and RPO and use them to choose solutions.
- Compare full, incremental and differential backups and the 3-2-1 rule.
- Compare hot, warm and cold sites and plan test types.

Key takeaways:

- Redundancy removes single points of failure and supports high availability.
- Continuity keeps essential functions running; DR restores IT after disaster.
- A BIA sets MTD, RTO and RPO for each function.
- Backups need off-site and offline copies and regular restore tests.
- Hot, warm and cold sites trade cost against recovery speed.
:::
