---
id: pde-l-5.5
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-5.5]
lang: en
title: "Awareness of failures: alert quality and incident response for data"
summary: "Awareness is signal quality, not alert volume. Severity tiers match response intensity to consumer harm. Runbooks make night response procedural instead of heroic. Consumer communication is part of incident duty. Reviews that fix systems prevent recurrence classes."
origin: ai-draft
sources:
  - url: https://cloud.google.com/monitoring/docs/monitoring-overview
    title: "Cloud Monitoring overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Monitoring"]
  - url: https://cloud.google.com/architecture/framework/operational-excellence
    title: "Well-Architected Framework: operational excellence pillar (Google Cloud)"
    checked: 2026-12-10
    expect: ["operational excellence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
The platform receives four hundred alerts a week and the team reads none of them. A genuine deadline breach hides among flaky warnings, responders improvise because runbooks are stale, and consumers learn about incidents from their own dashboards. Leadership asks for failure awareness that works at 03:00: fewer, better alerts tied to consumer promises, severity tiers with response expectations, runbooks kept current by ownership, and post incident reviews that convert each failure into a permanent prevention.
:::

## What you need to know

### Alert quality beats alert quantity

Alert quality measures whether each firing deserves human attention. Useful alerts derive from consumer promises, carry thresholds tuned against real variance, and group symptoms into actionable signals. Four hundred weekly alerts with a handful of real incidents train the team to ignore the channel, which is how genuine breaches hide. Tuning includes hysteresis against flapping metrics, suppression during known backfills, and retiring alerts whose underlying promise changed. The exam pattern of ignored alerts followed by a missed incident tests this discipline directly. Fewer, promise based alerts with owners and runbooks beat comprehensive noise. Awareness is a signal to noise property, not a coverage count.

### Severity tiers set response expectations

Data incidents differ in consequence. A deadline breach before finance close pages immediately with a named responder and consumer communication duty. A quarantine growth trend opens a ticket for business hours investigation. A test environment failure informs the owning team next working day. Tier definitions state who responds, within what time, and which consumers get notified at which tier. Status communication to consumers matters as much as internal paging, because finance planning around stale numbers is the actual business harm. Exam options that page everyone for every signal fail the tier test. Options that match response intensity to consumer consequence pass. Awareness includes knowing who must act and who must be told.

### Runbooks are incident user interfaces

During incidents, the runbook is the interface between a tired human and the system. Effective runbooks begin with symptom, likely causes ranked, exact commands or console paths, pause and rollback steps, backfill procedures, and escalation contacts with roles. They link dashboards and job history queries rather than describing them. Ownership keeps runbooks current: the pipeline owner reviews after every incident and quarterly regardless. Stale runbooks discovered mid incident convert a managed response into archaeology. Exam stems that praise heroic responders without procedures are describing fragility. The mature answer institutionalises response so any qualified operator executes the same steps at 03:00.

### Post incident reviews prevent recurrences

A post incident review records timeline, consumer impact, root cause in system terms, detection gap, and corrective actions with owners and dates. Corrective actions target the system, adding sensors, gates, absent data alerts, or idempotency fixes, rather than exhorting individuals to be careful. Trends across reviews reveal classes: supplier lateness, schema drift, quota exhaustion, each meriting platform level prevention. Blameless analysis keeps facts flowing, while accountability attaches to completing corrective actions. The exam connects awareness to learning loops for this reason. Teams that only restore service repeat incidents with choreography. Teams that review and fix systems convert each failure into permanent awareness.

### Game days that rehearse failure awareness

Awareness that exists only on paper fails its first real incident. Game days rehearse failures deliberately: kill a source feed during a drill window, delay a supplier file, or exhaust a quota in test, then measure detection time, tier routing, runbook usability, and consumer communication. Drills expose stale runbook steps, misrouted alerts, and dashboards only authors understand, while stakes are zero. Findings enter the same corrective action system as real incidents with owners and dates. Exam scenarios praise teams that stay calm during unprecedented failures, usually describing rehearsed procedures underneath the calm. Schedule drills per critical pipeline on a rotating calendar, include the night operator role, and publish detection metrics trend lines. Failure awareness becomes a practised muscle with improving times rather than a hope attached to tooling purchases. The cheapest incident is the one rehearsed in advance.

Detection time deserves measurement separate from resolution time. The platform records when a consumer promise actually broke, when monitoring fired, when a human acknowledged, and when consumers were notified, because each interval has different owners and fixes. A fast human response cannot compensate for a monitoring gap discovered only by finance. Trending detection intervals by pipeline exposes chronically late signals that severity reviews miss. Post incident reviews assign detection improvements with the same seriousness as root cause fixes, tracking them to closure in the corrective action register. Game day measurements feed the same series under controlled conditions. Exam scenarios that praise rapid recovery while consumers learned late are testing this separation. Recovery speed impresses inside the team. Detection and notification speed protect the business. Measure and publish both, and let the slower interval attract the next improvement investment.

## How it works in practice

The team tiers alerts by consumer promise, attaches runbooks to notification templates, and reviews firing quality weekly. The SQL below summarises publish failures by pipeline for the last seven days from run records, the input to the weekly alert review.

```sql
SELECT
  pipeline,
  COUNTIF(status = 'FAILED') AS failures,
  COUNTIF(status = 'PUBLISHED') AS successes,
  MAX(event_timestamp) AS latest_event
FROM `ops-prod-01.logs.pipeline_runs`
WHERE event_timestamp >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 DAY)
GROUP BY pipeline
ORDER BY failures DESC
```

The weekly review shows one noisy pipeline generating most pages from a flapping freshness metric, tuned with a grace window matching supplier variance. Two genuine deadline risks surface as ticket tier trends before becoming pages. Runbook updates from the last incident, adding the correction manifest sensor step, get exercised in the next game day drill. Alert volume falls while detection of real consumer risk rises, which is the awareness definition leadership wanted.

Running the first game day, the team delays the card file in test and watches detection arrive through the freshness alert in four minutes. The night operator follows the runbook to the sensor step, finds one stale command, and files the correction the same day. Consumer communication templates get exercised for the first time. Quarterly drills now track detection and communication times as platform quality metrics alongside pipeline freshness.

### Comparison

| Failure awareness element | Quality property | Decay symptom |
| --- | --- | --- |
| Alerts | Promise based, tuned, owned | Channels ignored as noise |
| Severity tiers | Response matched to consequence | Everyone paged for everything |
| Runbooks | Current, owned, linked | Heroic improvisation at 03:00 |
| Reviews | System fixes with owners | Same incident repeated quarterly |

Measure detection by consumer impact prevented, not by alert count produced. Noise is awareness destroyed.

:::predict A freshness alert fired three times during documented supplier timing variation, while a genuine missing 07:00 publish generated no notification; the runbook points to a retired dashboard. Which incident improvement should lead?
Restore the runbook link and owner routing, tune the threshold to supplier variance, and add an absent-publish signal. Noise trained responders to ignore a channel, while missing notification shows a coverage gap. Fixing only noise or only the retired dashboard leaves one failure intact.
:::

```oca-lab
{
  "id": "pde55-alert-quality",
  "type": "branch",
  "title": "Restore useful failure signals",
  "prompt": "A freshness alert fired three times during documented supplier variation. A real missing 07:00 publish generated no notification, and its runbook links to a retired dashboard.",
  "start": "noise",
  "nodes": {
    "noise": {
      "prompt": "Which improvement should the team make first?",
      "choices": [
        {
          "label": "Raise every threshold substantially and leave routing unchanged.",
          "verdict": "avoid",
          "outcome": "The missing publish remains undetected.",
          "explain": "Changing one noisy threshold does not cover absent success or repair stale response instructions."
        },
        {
          "label": "Tune the alert to supplier variance, add absent-publish detection, and repair the runbook link and owner route.",
          "verdict": "best",
          "outcome": "Alerts become quieter and actionable.",
          "explain": "The evidence shows noise, a coverage gap, and stale response guidance. Address all three with owners and deadline tests.",
          "next": "review"
        }
      ]
    },
    "review": {
      "prompt": "After the changes, what evidence demonstrates improved awareness?",
      "choices": [
        {
          "label": "Track total alert count only and stop reviewing missed deadlines.",
          "verdict": "avoid",
          "outcome": "Lower volume can hide silent failures.",
          "explain": "Alert count says little about whether consumer promises are detected."
        },
        {
          "label": "Rehearse a missing publish and verify detection, owner acknowledgement, current runbook steps, and consumer notice timing.",
          "verdict": "best",
          "outcome": "Signal and response are tested end to end.",
          "explain": "A game day checks whether the alert reaches the right person and supports a real action."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Alerting on every retry and threshold wobble without tuning.
- Paging all teams for test and exploratory failures.
- Keeping runbooks unowned until incidents expose their staleness.
- Writing reviews that blame individuals instead of fixing systems.
- Notifying responders while forgetting consumer communication duties.
:::

:::exam-lens Exam focus
- Derive alerts from consumer promises and tune signal quality.
- Tier severity by consequence with response and notice duties.
- Maintain owned runbooks linked from every alert.
- Convert incidents into system fixes through structured reviews.
:::

## Summary

- Awareness is signal quality, not alert volume.
- Severity tiers match response intensity to consumer harm.
- Runbooks make night response procedural instead of heroic.
- Consumer communication is part of incident duty.
- Reviews that fix systems prevent recurrence classes.
