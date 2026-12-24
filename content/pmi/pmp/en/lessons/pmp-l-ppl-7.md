---
id: pmp-l-ppl-7
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-ppl-7]
lang: en
title: "Help ensure knowledge transfer"
summary: "Identify critical knowledge, gather it from the right people, and build an environment where transfer happens."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["Business Environment 26%", "180 questions", "4 hours"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
A water utility replaces its control room supervisory system. Two veteran operators hold undocumented knowledge about pump behaviour during storms, valve quirks on the oldest network section, and the manual fallback sequence when telemetry drops. One retires in five weeks. The project builds the new system on schedule while the knowledge that keeps it safe during the first storm season sits in two heads and a notebook of abbreviations. The project manager must identify the critical knowledge, gather it into usable form with the operators, and create working arrangements where transfer continues after go live rather than ending at handover.
:::

## Designing effective knowledge transfer

### Critical knowledge is found by consequence, not by volume

**Critical knowledge is found by consequence, not by volume**: Not all knowledge matters equally. The manager identifies critical knowledge by asking what failure would hurt: which undocumented judgement prevents flooding, service loss, or unsafe operation if the holder is absent tomorrow. Storm pump sequencing and the telemetry fallback qualify. Preferences for report formatting do not. A simple criticality test lists each knowledge item, the consequence of its absence, how many people hold it, and the date the holder becomes unavailable. That test concentrates scarce transfer effort where absence is dangerous. It also protects experts from endless documentation requests on trivia, which is how willing knowledge holders become reluctant ones.

Judge identification by whether each item lists consequence of absence, holders, and unavailability date.

### Gathering means working sessions and tested artefacts

**Gathering means working sessions and tested artefacts**: Knowledge held by practitioners transfers best in working sessions tied to real tasks, not retirement questionnaires. The utility runs storm scenario walkthroughs where each veteran talks through a past incident while a successor operates the new screens, and the session output is a tested fallback procedure with screenshots from the live system. Abbreviated notebook entries become a glossary confirmed by both veterans. Gathering also includes verification: a successor performs the fallback unsupervised during a scheduled drill, and gaps found become the next session agenda. Documents produced without a performance test in the real tool routinely omit the step that matters under pressure.

Judge gathering by whether a successor has performed the task unaided in the actual system.

### Transfer needs an environment, not an event

**Transfer needs an environment, not an event**: A single handover day fails because transfer is behavioural: successors need repeated practice, access to experts during odd hours, and permission to ask basic questions without embarrassment. The utility schedules paired shifts through the first storm season, keeps a staffed expert channel during severe weather, and adds transfer progress to the weekly project review. New operators join the paired shifts on a rota, so knowledge spreads beyond the first successors. The environment also includes tooling: screen recordings indexed by incident type, the confirmed glossary, and the fallback procedure linked from the control room display. Environment beats event because projects always meet their real test after the formal transfer milestone.

Judge the environment by whether transfer activity continues on the rota weeks after the handover milestone.

### Fostering transfer protects the people and the record

**Fostering transfer protects the people and the record**: Experts share more when the project treats their knowledge as valuable and their remaining time as scarce. The manager negotiates protected sessions away from shift pressure, credits contributors by name in the artefacts, and updates organisational process assets so the next project inherits the procedures and the glossary. Recognition matters practically: a veteran who sees storm knowledge saving a successor during a drill teaches the whole control room to document. The manager similarly records what transfer remains incomplete at retirement, such as one valve behaviour only partially explored, and carries it as an explicit project risk with a mitigation of scheduled call back sessions.

Judge fostering by whether contributors are credited, time is protected, and residual gaps appear as tracked risks.


## Preventing single-point expertise loss

Secure storm season knowledge from the two retiring operators before the new supervisory system goes live.

1. List critical knowledge items with consequence of absence, current holders, and the retirement date for each holder.
2. Run storm scenario walkthroughs where successors operate the new screens while veterans narrate past incidents.
3. Convert notebook abbreviations into a confirmed glossary, and produce a tested telemetry fallback procedure.
4. Drill each successor performing the fallback unaided, and turn gaps found into the next session agenda.
5. Schedule paired shifts and an expert channel through the first storm season, with transfer progress in weekly reviews.
6. Log residual incomplete knowledge as a tracked risk, with named call back sessions as mitigation.

```text
critical knowledge log (extract)
storm pump sequencing: consequence flooding, holders 2, retirement day 35
fallback on telemetry loss: consequence service loss, drill passed by 3 successors
oldest section valve quirks: consequence unsafe operation, partially explored
mitigation: call back sessions booked, paired shifts through storm season
glossary: 84 terms confirmed by both operators
```

The log concentrates effort by consequence, so the flooding prevention knowledge is transferred first and tested hardest. The drill result matters more than document counts: successors performed the fallback unaided in the real tool. The partially explored valve item stays visible as a risk instead of being hidden behind a completed handover milestone, and call back sessions give the project a dated mitigation.

| Knowledge item | Consequence | Transfer proof |
|---|---|---|
| Storm pump sequencing | Flooding risk | Scenario walkthroughs complete |
| Telemetry fallback | Service loss | Unaided drill passed |
| Valve quirks, old section | Unsafe operation | Call back sessions booked |

## Practical pitfalls in delivery

- **Documenting everything equally.** Trivia requests exhaust experts and bury the flooding knowledge in volume.
- **Retirement questionnaires.** Forms capture what people write calmly, and omit what they do under storm pressure.
- **One handover day.** Real tests arrive after the milestone, when the expert has left.
- **Untested documents.** Procedures never performed in the live tool skip the step that fails under pressure.
- **Hiding residual gaps.** Unexplored knowledge declared transferred becomes an unowned operational risk.

:::predict A key database architect plans to retire six weeks before production cutover. Simply asking them to write a 60-page document has failed in past projects. What knowledge-transfer approach works better?
Pair living documentation (runbooks, architecture decision records, known risks) with active shadowing, reverse-shadowing drills where the successor executes tasks while the architect observes, and recorded walkthroughs tied to real operational scenarios.
:::

:::warning Verify knowledge transfer by testing recall without the expert
Documentation stored inside an unindexed folder creates false comfort. Confirm the receiving team can locate, execute, and troubleshoot core tasks independently before the departing specialist rolls off the project.
:::

### Close the five-week transfer window deliberately

The project manager should treat the retiring operator’s departure in five weeks as a real availability boundary, not as a handover milestone that can be declared complete by counting pages. The immediate decision is to reserve one protected storm-scenario session this week for the oldest-section valve quirks, because that item still has an unsafe-operation consequence and is only partially explored. The successor operates the new control screens while the veteran narrates the conditions that change the valve response. The safety lead observes, records the confirmed limits in the procedure, and marks any unverified condition as an open risk rather than converting it into a confident instruction.

The existing telemetry fallback has stronger evidence: three successors passed the unaided drill. The project manager records the drill date, system version, observers, and any prompts required. If a successor needed a prompt, that is a failed independence check and becomes a follow-up session, even if the written runbook looks complete. The operations manager owns the paired-shift rota through the first storm season, while the project manager owns the weekly transfer review and confirms that the expert channel has a staffed escalation path during severe weather.

Before the operator leaves, the manager reviews the critical-knowledge log with both veterans and the successors. The log shows two holders for pump sequencing, a passed fallback drill, 84 glossary terms confirmed by both operators, and the remaining valve gap with two dated call-back sessions requested. The utility records who can answer after retirement and the terms on which they can be reached. The gate decision is therefore based on demonstrated performance and a visible residual risk: transfer of the fallback is accepted, but the incomplete valve knowledge remains open until the safety lead verifies it or the project approves another mitigation. The transfer environment continues on the rota after the formal handover.

:::exam-lens What the July 2026 ECO tests
- Prioritise knowledge by consequence of absence, holder count, and unavailability date.
- Gather through scenario sessions in the real system, ending with an unaided performance test.
- Build a transfer environment: paired shifts, expert channel, indexed artefacts, weekly review.
- Credit contributors, protect their time, and carry residual gaps as tracked risks.
:::
