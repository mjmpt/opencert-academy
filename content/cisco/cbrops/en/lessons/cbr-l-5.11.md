---
id: cbr-l-5.11
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-5.11]
lang: en
title: "SOC metrics: time to detect, contain, respond and control"
summary: "How time-based SOC metrics (time to detect, time to acknowledge, time to contain, time to respond, time to control) are defined and measured, how they relate to scope analysis, and how to use them to improve the SOC without encouraging bad behaviour."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/key_performance_indicator
    title: "Key performance indicator (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["performance"]
  - url: https://csrc.nist.gov/pubs/sp/800/55/v1/final
    title: "SP 800-55 Vol. 1, Measurement Guide for Information Security (NIST)"
    checked: 2026-11-25
    expect: ["measurement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
The CFO of an online retailer wants to know whether the money spent on a new SIEM and two more analysts has made a difference. The SOC manager has a dashboard with dozens of charts, but the CFO asks for something simple: "Are we finding attacks faster, and stopping them faster, than last year?" The manager decides to present four time-based metrics and to explain what each one says about the SOC, and also how they connect to the scope of an incident, since a faster SOC should mean smaller incidents.
:::

## What you need to know

### Why time-based metrics

Time matters in incident response because damage grows while an attacker is active. The longer an attacker stays undetected, the more systems they reach and the more data they take. Time-based metrics show how quickly the SOC moves through each stage. NIST SP 800-55 describes how to develop and use measures for information security: they should be tied to goals, be measurable with available data, and be used to improve performance. A key performance indicator (KPI) is a measure chosen to show progress towards a key goal.

### Common time metrics

The CyberOps blueprint lists several time-based measures. Definitions vary between organizations, so each SOC must write down its own and keep them stable.

- **Time to detect (TTD).** From the start of malicious activity (or the earliest evidence of it) to the moment the SOC detects it. Often called dwell time when measured to discovery. Hard to measure, because the start is usually known only after investigation.
- **Time to acknowledge or triage.** From alert to an analyst picking it up. Shows staffing and queue health.
- **Time to respond (TTR).** From detection to the start of response actions, or in some definitions to the end of the response. The SOC must say which.
- **Time to contain (TTC).** From detection to containment: the attacker can no longer spread or cause further damage.
- **Time to control.** From detection to the point where the organization is fully in control of the situation: the threat is contained and the remaining work, such as eradication and recovery, is planned and under way.

Averages are distorted by a few very long incidents, so medians and percentiles (for example the 90th) are usually more honest. Metrics should be split by severity: a high-severity incident should be contained much faster than a low one.

### Relationship to scope analysis

Scope is how far an incident spread: how many hosts, accounts and records were affected. Time and scope are linked. If detection is fast, the attacker has less time to move, so scope is smaller and recovery is cheaper. When analyzing a past incident, the SOC can compare its timeline with the attacker's: when did the attacker reach each new system, and when did the SOC detect and contain? The gap shows exactly where delays allowed the scope to grow.

### Using metrics well

Metrics change behaviour, so choose them carefully:

- If analysts are judged only on time to close, they may close alerts without proper investigation.
- If false positives are not tracked, a SOC can look fast while it misses real attacks.
- Combine time metrics with quality metrics: percentage of incidents reopened, missed detections found later, and results of red team or purple team exercises.
- Report trends over quarters, not single numbers, and explain the causes of changes.

### Sources of the data

Accurate metrics need accurate timestamps. The ticketing or case management system should record the time of each state change (new, acknowledged, investigating, contained, resolved), and analysts should record the earliest evidence found during investigation. Clock synchronization across log sources and tools is essential.

### Setting targets

Targets turn metrics into goals. A SOC might aim to acknowledge high-severity alerts within 15 minutes, contain them within 4 hours, and keep the 90th percentile of time to contain under 12 hours. Targets should be realistic for the staffing and tools available, agreed with management, and reviewed each year. When a target is missed, the review asks why: missing data, a slow handover between teams, or a gap in tooling. Each answer leads to an improvement action with an owner.

### Communicating to executives

Executives need few numbers, explained in business terms. Instead of a chart of alert volumes, show the trend in time to detect and contain for serious incidents, the typical scope of an incident, and one or two examples of what changed. Link each metric to a risk the business cares about, such as downtime of the online shop or the number of customer records at risk.

## How it works in practice

### The retailer's numbers

The SOC manager pulls a year of incidents and compares the last two quarters with the same period last year, for high-severity incidents:

```text
Metric (median, high severity)      Last year     This year
Time to detect (dwell)              9 days        2 days
Time to acknowledge                 45 min        8 min
Time to contain                     11 h          3 h
Time to control                     3 days        20 h
Reopened incidents                  12%           5%
```

Time to detect improved most, because the new SIEM correlates endpoint and identity data. Time to acknowledge improved with the extra analysts and a 24 by 7 rota.

### Linking to scope

The manager adds one more slide: the average number of hosts affected per high-severity incident fell from 14 to 3. Comparing timelines shows why: last year attackers often reached domain controllers before detection; this year most incidents were contained on the first or second host. For the CFO, this is the business case: smaller scope means less downtime, fewer records exposed and lower recovery cost. The manager also notes the next goal: reduce time to contain for cloud incidents, which still takes longer because cloud teams are not on call at night.

:::warning Common pitfalls
- **Undefined metrics.** Write down exactly where each clock starts and stops.
- **Averages only.** A few long incidents hide improvement; use medians and percentiles.
- **Speed without quality.** Track reopened incidents and missed detections too.
- **Ignoring severity.** Mixing low and high incidents hides the important trend.
- **Bad timestamps.** Without synchronized clocks and state changes, metrics are guesses.
:::

:::exam-lens Exam focus
- Define time to detect, time to respond, time to contain and time to control.
- Explain why shorter detection and containment times reduce incident scope.
- Know that metrics should be defined, measured consistently and tied to goals (SP 800-55).
- Recognize misuse of metrics that encourages bad behaviour.
:::

## Case review: evidence, alternatives, and resolution

A plan needs authority, goals, communication paths, roles, and a way to coordinate response with business operations. A list of teams is not enough if no one can approve a service shutdown or determine customer obligations. Confirm a primary and alternate for the service owner, a current legal and privacy escalation route, and tested contact channels for affected partners. Establish who can declare an incident, authorize containment, preserve evidence, and approve restoration. Keep the plan at the governance level so it remains useful across event types. Procedures can define repeatable tasks, while playbooks can guide a specific scenario such as a supplier account compromise. The exercise should reveal whether those documents agree and whether staff can find them during an outage. A competing interpretation is that the SOC can act alone because it owns detection. That fails when a response affects contractual service, regulated information, or business continuity. Conversely, waiting for every stakeholder before taking a clearly authorized protective action can increase harm. Define delegated authority and escalation thresholds in advance, then capture decisions and rationale during the event. Validate contact lists with the owners, set review triggers after organization changes, and record exercise findings as assigned work with dates. The plan is effective only when participants can reach the right decision makers and execute their responsibilities under realistic constraints.

## Summary

- Time metrics show how fast the SOC detects, responds, contains and controls.
- Use medians and percentiles, split by severity.
- Faster detection and containment mean smaller scope.
- Pair speed metrics with quality metrics.
- Accurate timestamps and clear definitions make metrics trustworthy.

:::predict A tabletop exercise starts with a suspected compromise of a supplier portal. The plan names the SOC and IT, but the service owner is unavailable, legal is not listed, and the only customer contact is an outdated mailbox. What should the coordinator repair before calling the plan effective? Distinguish plan content from incident-specific procedures.
Repair owner and alternate contacts, legal and customer escalation routes, approval authority, and tested communication channels, then retest them in an exercise. Revisit the evidence before escalating the conclusion.
:::
