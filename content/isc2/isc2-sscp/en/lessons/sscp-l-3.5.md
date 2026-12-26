---
id: sscp-l-3.5
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-3.5]
lang: en
title: "Analysing monitoring results and hunting for threats"
summary: "Analysis separates signal from noise by corroborating alerts across independent sources. Triage weighs asset criticality, user context, rarity and potential impact together. Hunting starts from hypotheses about attacker behaviour and tests them against telemetry. Timelines built from synchronised logs turn scattered events into a defensible story. Every investigation ends with disposition, lessons and detection improvements recorded."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/92/final
    title: "NIST SP 800-92, Guide to Computer Security Log Management (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Computer Security Log Management"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r2/final
    title: "NIST SP 800-61 Rev. 2, Computer Security Incident Handling Guide (NIST)"
    checked: 2026-12-10
    expect: ["Computer Security Incident Handling Guide"]
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Intrusion Detection and Prevention Systems"]
  - url: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html
    title: "OWASP Logging Cheat Sheet (OWASP)"
    checked: 2026-12-10
    expect: ["Logging"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
The duty analyst receives three alerts in one morning: a manager downloading a large report at 07:00, a server resolving an unfamiliar domain, and a workstation beaconing every ten minutes overnight. Each alert alone could be innocent, and the morning queue contains forty more. The analyst must decide what to investigate first, how to corroborate each hint, and when a hint becomes an incident. This lesson teaches that triage method, from first enrichment checks to a timeline a responder and auditor can both trust.
:::

## What you need to know

### Triage with context, not alert volume

Monitoring platforms produce hints, not verdicts. Triage enriches each hint with context before urgency is assigned. Asset criticality asks what the host holds and who depends on it. User context asks whether behaviour matches role, schedule and history. Rarity asks how often the pattern appears across the estate. Threat intelligence adds whether indicators match known campaigns. A large download by a finance manager before a board meeting differs from the same download by a dormant account at 03:00. Scoring combinations keeps attention on high value anomalies while routine events close quickly with recorded reasons. Analysts must resist two failure modes: chasing every alert until real signals bury, and dismissing alerts because most are noise. Queue discipline, severity consistency and second pair of eyes for ambiguous cases keep judgement calibrated. Exam stems embed context clues deliberately. Schedule, role and asset value in the stem should move your ranking more than raw alert counts.

### Corroboration across sources

Single source events mislead. Authentication success means little until device, location and subsequent actions are checked. DNS queries gain meaning beside proxy verdicts, process creation records and file events. Corroboration asks independent sources to agree: identity logs, endpoint telemetry, network records, email gateway data and cloud control plane events. Agreement raises confidence, contradiction explains the innocent story, such as an approved software rollout causing the beacon pattern. Enrichment automation gathers asset owner, vulnerability state, recent tickets and peer behaviour so analysts spend judgement rather than searching. When sources conflict, prefer evidence the actor could not easily forge and check clock alignment before declaring sequences impossible. Exam answers that corroborate across at least two independent source types beat answers based on one log line, however alarming its wording sounds. A hunt or investigation is a chain of corroboration, not a screenshot.

### Hypothesis driven hunting

Threat hunting differs from alert triage. Analysts start with a hypothesis drawn from attacker behaviour models, such as adversaries using signed administrative tools for persistence, then query telemetry for the footprint that behaviour would leave. MITRE ATT&CK style technique descriptions give hunts a shared vocabulary without copying vendor text. A good hunt names data sources needed, queries run, expected benign explanations, and the stopping rule when evidence goes cold. Finds feed detections when patterns prove reliable, and negative results still teach coverage gaps where telemetry was missing. Hunting must stay within authority and privacy duties: scope to owned systems, minimise personal data exposure, and coordinate with incident roles when a hunt smells live. Exam stems describing proactive searches after a campaign warning point to hunting, while reactive queue work points to triage. Choose the activity the stem asks for, then show hypothesis, sources, benign checks and disposition.

### Timelines, disposition and feedback

Investigations end when the story can be told from evidence. Timelines place synchronised events in order across identity, endpoint, network and application sources, marking unknowns honestly. Disposition records one of a small set of outcomes: benign with reason, suspicious requiring monitoring, or incident handed to responders with preserved evidence. Lessons travel back into monitoring: new detections, tuned thresholds, coverage fixes for missing telemetry, and user coaching where behaviour rather than malice caused the event. Feedback matters because yesterday benign explanation may become today attack cover if not recorded. Analysts should also note data quality problems encountered, such as unsynchronised clocks or missing fields, so platform owners fix them. Exam answers that close with timeline, disposition and detection feedback complete the analysis loop. Answers that merely label an alert true or false leave the next analyst to rediscover the same ambiguity.

## How it works in practice

The analyst works the three morning alerts in context order. The extract below shows triage notes and the timeline checks used.

```text
Triage notes, morning queue
Alert 1: manager bulk download 07:00 weekdays pattern
  Context: finance manager, board meeting today, usual report size matched
  Corroboration: proxy showed report portal only, endpoint showed no archiving tool
  Disposition: benign, reason recorded, no user contact needed

Alert 2: server DNS query to unfamiliar domain
  Context: application server, domain seen once, no proxy traffic followed
  Corroboration: change ticket showed vendor licence check changed last night
  Disposition: benign with monitoring, vendor domain added to allow list review

Alert 3: workstation beacon every 10 minutes overnight
  Context: payroll workstation, pattern started after remote access login
  Corroboration: endpoint process tree unknown, network destination rare in estate
  Disposition: incident declared, host isolated, timeline preserved for responders
  Feedback: hunt rule added for low jitter beaconing to rare destinations
```

Context ordering saved the queue. Two alarming hints dissolved under corroboration with schedules, change tickets and peer patterns, while the quiet overnight beacon became the incident because asset, timing and corroboration aligned. Each disposition records a reason, so the next analyst inherits judgement instead of mystery. The hunt rule feedback closes the loop by turning one painful pattern into earlier detection next time. For the exam, enrich before ranking, corroborate across independent sources, build timelines from synchronised evidence, and finish with disposition plus detection feedback. Single alert drama is a trap in both operations and examinations.

### Comparison

| Triage factor | Question to ask | Effect on priority |
| --- | --- | --- |
| Asset criticality | What does this host hold or control? | Payroll and identity systems rise to the top |
| User context | Does behaviour match role, schedule and history? | Board meeting download falls, night beacon rises |
| Corroboration | Do independent sources agree on the story? | Two agreeing sources raise confidence sharply |
| Benign explanation | Is there a ticket, rollout or known pattern? | Explained events close quickly with reasons recorded |
| Rarity | How many hosts show this pattern today? | Estate wide patterns suggest rollouts, singletons suggest compromise |

Rank by combined context, not by alert wording. Corroboration and benign explanations from tickets are part of evidence, not delays.

:::predict Two reports cite the same unusual sign-in. One is a forwarded copy of the other, and the username belongs to a shared support account. How much independent corroboration do the reports provide?
They represent one observation. Preserve the source event and trace the forwarding relationship. Compare it with independent records such as an approved support session or device assignment before attributing the action to an individual.
:::

:::warning Common pitfalls
- Escalating the loudest alert while context points to a quieter serious pattern.
- Declaring incidents from a single log line without independent corroboration.
- Dismissing alerts as noise with no recorded benign reason for the next analyst.
- Building timelines from unsynchronised clocks and treating sequence gaps as proof.
- Closing hunts without feeding detections, coverage fixes or lessons back to monitoring.
:::

:::exam-lens Exam focus
- Enrich alerts with asset, user, rarity and intelligence context before ranking.
- Corroborate stories across identity, endpoint, network and application sources.
- Run hypothesis driven hunts with named sources, benign checks and stopping rules.
- Build synchronised timelines with unknowns marked honestly.
- Record dispositions and feed detections and coverage fixes back to monitoring.
:::

## Summary

- Analysis separates signal from noise by corroborating alerts across independent sources.
- Triage weighs asset criticality, user context, rarity and potential impact together.
- Hunting starts from hypotheses about attacker behaviour and tests them against telemetry.
- Timelines built from synchronised logs turn scattered events into a defensible story.
- Every investigation ends with disposition, lessons and detection improvements recorded.
