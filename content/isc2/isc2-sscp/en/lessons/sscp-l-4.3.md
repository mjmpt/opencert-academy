---
id: sscp-l-4.3
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-4.3]
lang: en
title: "Business continuity and disaster recovery planning"
summary: "Business continuity keeps essential functions running, while disaster recovery restores systems after damage. Recovery time and recovery point objectives quantify how fast and how current recovery must be. Backups, replication and alternate sites must be tested by real restores, not assumed. Plans assign owners, dependencies, communication duties and manual workarounds. Exercises before disasters reveal missing dependencies and stale contact lists."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
    title: "NIST SP 800-34 Rev. 1, Contingency Planning Guide (NIST)"
    checked: 2026-12-10
    expect: ["Contingency Planning Guide for Federal Information Systems"]
  - url: https://csrc.nist.gov/pubs/sp/800/184/final
    title: "NIST SP 800-184, Guide for Cybersecurity Event Recovery (NIST)"
    checked: 2026-12-10
    expect: ["Guide for Cybersecurity Event Recovery"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A flood closes the local office of a claims firm for a week while the phone system and file server are unreachable. Staff can work from home if systems return within one business day and no more than four hours of transactions are lost, but nobody recorded those targets before the flood. The manager asks how much downtime is tolerable and how fresh backups must be, and the IT lead has only vendor brochures to offer. This lesson defines recovery objectives, backup strategies and plan contents so the next disruption is a rehearsed procedure rather than an improvisation.
:::

## What you need to know

### Continuity compared with disaster recovery

Business continuity planning keeps essential functions operating during disruption, through workarounds and alternate arrangements, while disaster recovery restores the underlying systems, data and facilities after damage. A claims firm might take new claims by phone and paper forms during the flood week, which is continuity, then restore servers and networks, which is recovery. Plans start with a business impact analysis: which processes matter most, what harm delay causes over hours and days, which dependencies they share, and what manual or alternate methods bridge the gap. Recovery objectives then express numbers the business must fund. Continuity thinking prevents an all or nothing mindset where staff idle until servers return. It also surfaces dependencies IT often misses, such as a single employee holding supplier credentials or a paper form stored in the flooded room. Exam stems signal continuity with alternate sites, manual procedures and essential function language, and recovery with restore, rebuild and failover language. Keep the two plans linked but distinct.

### Recovery time and recovery point objectives

Recovery time objective, shortened RTO, states how quickly a service must be restored after disruption. Recovery point objective, shortened RPO, states how much data loss measured in time is acceptable, meaning backups or replicas must be no older than that point. A firm with RTO of one business day and RPO of four hours needs systems back next day and data captured at least every four hours, which points to frequent replication or backups and a tested restore path. Tighter objectives cost more: near zero RPO implies continuous replication, near zero RTO implies hot standby sites with automatic failover. Objectives are set per service by impact, not uniformly across the estate. Payroll during payment runs may need tighter targets than an archive browser. Exam calculations and scenarios use RTO for downtime tolerance and RPO for data age tolerance without ambiguity. Confusing the two reverses the design: fast restore of week old data fails an RPO duty, and fresh data on slowly rebuilt systems fails an RTO duty.

### Backup, replication and site strategies

Recovery capability comes from copies and alternates matched to objectives. Local backups handle accidental deletion and corruption with fast restore. Off site or cloud copies survive building loss. Replication to a standby system reduces RPO and RTO but can faithfully replicate ransomware encryption or bad transactions, so immutable and air gapped copies add a safety layer. Site strategies range from cold sites needing full rebuilds, to warm sites with infrastructure ready for data load, to hot sites mirroring production for near instant failover. Manual workarounds, alternate premises and staff cross training cover the human side. Testing decides credibility. Restore tests to isolated environments prove backups readable, dependencies complete and timings realistic. Untested backups are hopes with timestamps. Exam answers should match strategy cost to RTO and RPO, protect at least one copy from the disaster being survived, and include restore test evidence. Vendor brochures promising recovery without tests fail that standard.

### Plan contents, roles and exercises

A usable plan names activation authority, incident roles, communication trees, system dependencies in restore order, vendor contacts, alternate site procedures, manual workarounds and decision points for declaring disaster. Restore order matters: identity, network, databases and applications rarely return in arbitrary sequence without breakage. Staff need instructions for working during the gap, including customer messages that regulators accept. Exercises range from tabletop walks through key scenarios to full restore tests and failover drills. Each exercise updates contact lists, dependency maps and timings. Plans decay as suppliers, staff and systems change, so review triggers include major projects and incidents. After a real event, recovery blends into incident lessons learned, with timelines compared against RTO and RPO targets. Exam stems test whether objectives, owners, restore order and tests exist. Choose the plan that quantifies objectives, assigns an owner able to declare disaster, and proves recovery by exercise.

## How it works in practice

The claims firm sets objectives by service and tests a restore against them. The extract below shows the plan figures adopted after the flood.

```text
Continuity objectives extract, claims firm
Claims intake service:
  RTO 1 business day, RPO 4 hours, manual phone intake bridges the gap
  Restore order: identity, network, claims database, intake application
Customer records database:
  RTO 2 business days, RPO 1 hour by replication to alternate site
  Immutable nightly copy kept offline separate from replication
Payroll system:
  RTO 3 days outside payment run, same day procedure during payment week
Test result this quarter:
  Intake restored to alternate site in 6 hours, data age 2 hours, test passed
  Contact tree reached every required role within 30 minutes
Plan owner declares disaster, next exercise is a full weekend failover test
```

Objectives now drive spending instead of brochures. Intake balances speed and data freshness with a manual bridge, records replication protects the tighter RPO, and payroll targets shift with the business calendar. The tested restore matters most: six hours and two hours of data age are evidence, while the original vendor promise was marketing. Restore order and a named declaration owner remove improvisation from the next flood. For the exam, translate disruption stories into RTO for downtime and RPO for data age, match backup and site strategy to those numbers, protect one copy from the disaster itself, and demand exercise evidence.

### Comparison

| Objective or strategy | Meaning | Design consequence |
| --- | --- | --- |
| RTO | Maximum tolerable time to restore service | Hotter standby and faster restore as RTO shrinks |
| RPO | Maximum tolerable data loss measured in time | More frequent replication or backup as RPO shrinks |
| Manual workaround | Essential function continues without systems | Phone intake and paper forms during the gap |
| Immutable copy | Copy attackers and accidents cannot alter | Offline protection against ransomware spread |
| Restore test | Proof objectives are achievable with dependencies | Timed drill evidence before disaster strikes |

RTO governs downtime, RPO governs data age. Strategies must match both numbers and survive the disaster they plan for, proven by timed restores.

:::predict A recovery exercise completes in 80 minutes against a 90-minute time objective. The newest usable data is 45 minutes old against a 15-minute recovery point objective. Did the service meet both goals?
The elapsed recovery time meets the target. The data gap exceeds the permitted loss by 30 minutes. Review the backup or replication interval and the availability of usable recovery points separately from restart speed.
:::

```oca-lab
{
  "id": "sscp-4.3-review",
  "type": "branch",
  "title": "Review a recovery exercise",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The database opens at minute 40. Users can transact only at minute 95. The service target is 90 minutes. Which result should be reported?",
      "choices": [
        {
          "label": "Report a five-minute miss against the service target.",
          "verdict": "best",
          "outcome": "The result reflects actual usability.",
          "explain": "The exercise measures service recovery through a completed transaction.",
          "next": "second"
        },
        {
          "label": "Report a 50-minute margin based on database startup.",
          "verdict": "avoid",
          "outcome": "The report excludes the application delay.",
          "explain": "A working database is one dependency of the service."
        }
      ]
    },
    "second": {
      "prompt": "The exercise log shows 35 minutes waiting for a network approval. What follow-up is most useful?",
      "choices": [
        {
          "label": "Assign an owner to rehearse the approved network recovery process.",
          "verdict": "best",
          "outcome": "The retest can measure the identified delay.",
          "explain": "The timeline points to a specific coordination dependency."
        },
        {
          "label": "Increase backup frequency to reduce the approval wait.",
          "verdict": "avoid",
          "outcome": "The approval delay remains.",
          "explain": "More recovery points address data loss without changing the approval path."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Confusing RTO downtime tolerance with RPO data age tolerance when setting targets.
- Buying replication without an immutable copy, so corruption replicates faithfully.
- Trusting untested backups that fail on missing dependencies during real recovery.
- Writing plans with objectives but no declaration owner, restore order or contacts.
- Imposing one uniform target on every service regardless of business impact.
:::

:::exam-lens Exam focus
- Separate continuity workarounds for essential functions from system restoration.
- Set RTO for downtime and RPO for data age per service from impact analysis.
- Match backup, replication and site strategies to the objectives and cost.
- Protect at least one recovery copy from the disaster being survived.
- Prove plans with timed restore exercises, owners and updated dependencies.
:::

## Summary

- Business continuity keeps essential functions running, while disaster recovery restores systems after damage.
- Recovery time and recovery point objectives quantify how fast and how current recovery must be.
- Backups, replication and alternate sites must be tested by real restores, not assumed.
- Plans assign owners, dependencies, communication duties and manual workarounds.
- Exercises before disasters reveal missing dependencies and stale contact lists.
