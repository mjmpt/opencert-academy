---
id: pmp-l-prc-8b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: en
title: "Plan and manage schedule: analyse and control"
summary: "Execute the schedule management plan, analyse variation, and recover the critical path."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["longest path through the project", "critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
At the end of status week 30, a terminal upgrade team reviews two path delays. Crane manufacture is forecast to finish at week 30. Shipment then takes six weeks. Quay reinforcement and readiness is a parallel predecessor, also planned to finish at week 36, but its latest forecast is week 38, two weeks late. Erection can start only after both shipment and quay readiness finish, then takes six weeks, followed by two weeks of commissioning. Dredging and berth work form a separate 42-week path, and handover is three working days late. The approved commissioning gate is week 48. Use five working days per week, finish-to-start links, no leads or lags, and no resource leveling in this simplified model. The project manager must distinguish the network path float from the gate margin.
:::

## Analyzing variance and controlling the schedule

### Critical path analysis finds where delay actually bites

**Critical path analysis finds where delay actually bites**: Schedule variation analysis starts with network logic, not with the loudest delayed activity. The precedence is explicit: crane manufacture finishes at week 30, then shipment runs to week 36. Quay reinforcement and readiness is a parallel predecessor with a baseline finish at week 36 and a current forecast at week 38. Erection waits for both predecessors, so it starts at week 38, finishes at week 44, and commissioning finishes at week 46. The approved baseline path was 30 + 6 + 6 + 2 = 44 weeks. The late quay-ready branch now controls the forecast at week 46. Shipment has two weeks, or 10 working days, of network-relative float against quay readiness. The current forecast still meets the week-48 gate with two weeks, or 10 working days, of gate margin. The existing delay has consumed half of the original 20-working-day margin. It has not moved the external gate. Another 10 working days of delay would use the remaining margin and put forecast finish at the gate; any further delay would miss it, absent recovery or an approved gate change. The three-day dredging delay is on the other path and does not change this controlling forecast while its float remains positive.

Judge analysis by whether delay impact is computed through the network, path by path.

### Float is shared property spent deliberately

**Float is shared property spent deliberately**: Float must be reported against a named reference. For the crane and quay path, the week-46 forecast is 10 working days before the week-48 gate. The shipment branch finishes at week 36, two weeks before quay readiness at week 38, so it has 10 working days of network-relative float. Those figures are separate: one is room before the gate, and one is room before the successor can start. For the berth path, the week-42 baseline finish plus a three-working-day delay gives week 42.6. It has 27 working days to the week-48 gate and 17 working days relative to the week-46 controlling finish. The delay consumes three working days from each berth float measure. Updating both comparisons weekly shows when a path becomes controlling and whether the gate remains achievable. Float is a calculated property of this network and its stated constraints, not a reserve that each team can spend independently.

Judge float management by whether consumption is tracked per path with watch thresholds agreed.

### Recovery options are priced against the gate

**Recovery options are priced against the gate**: Recovering a threatened gate means choosing among resequencing, added resources, scope phasing, and accepted date movement, each priced in cost, risk, and quality consequence. Because the current forecast is week 46, the manager should not describe the gate as already moved. Options should show whether they protect some or all of the remaining 10 working days. The team can examine a second shift for quay readiness, early engineering and inspection preparation that does not violate the start logic, or phased commissioning if acceptance criteria permit it. Each option needs a resource check, added cost, quality and safety implications, and a clear finish forecast. Fast tracking cannot simply start erection before both required predecessors are complete. Crashing critical work without pricing quality risk on quay concrete curing repeats the original error in a new form. Priced options let port operations choose consciously between money, phasing disruption, and date movement.

Judge recovery by whether options state gate effect, cost, and quality risk before a choice is requested.

### Executing the plan keeps variance visible weekly

**Executing the plan keeps variance visible weekly**: Schedule execution under the management plan means weekly updates from actual starts and finishes, network recalculation, and variance reporting against baseline thresholds. The two-week quay-ready forecast variance exceeds the five-working-day escalation threshold in the schedule management plan. At week 30, the team records the forecast week-38 finish, checks the shipment and resource assumptions, and escalates the remaining 10 working days of gate margin. Weekly recalculation also catches logic changes: if a predecessor finishes early out of sequence, successors are not automatically pulled forward without resource checks. The discipline produces a schedule that remains a forecasting instrument rather than a reporting ritual, and every recovery decision updates the baseline only through change control, preserving the original variance record for lessons learned.

Judge execution by whether weekly recalculation moves recovery decisions inside one cycle of threshold breach.


## Using crashing and fast tracking safely

Analyse terminal schedule variation at week thirty and prepare priced recovery options for the commissioning gate.

1. Recalculate the network from actuals and compute path lengths to identify the critical path.
2. Allocate the quay delay and dredging delay to their paths and state gate effects separately.
3. Track float consumption per path and place near critical paths on watch status.
4. Price recovery options: night working, parallel preparation, phased commissioning, date movement.
5. Present options to port operations with cost, risk, quality, and float consequences stated.
6. Record the chosen recovery, update forecasts weekly, and keep the baseline variance record intact.

```text
critical path check (worked extract)
status date: end of week 30; approved commissioning gate: week 48
calendar: 5 working days/week; finish-to-start links; no leads/lags; no resource leveling
crane manufacture: finish week 30; shipment: 6 weeks, finish week 36
quay reinforcement/readiness: baseline finish week 36; current forecast week 38, 2 weeks late
erection waits for shipment and quay readiness; 6 weeks from week 38 to week 44
commissioning: 2 weeks; current controlling finish week 46
baseline controlling path: 30 + max(6 shipment, 6 quay readiness) + 6 erection + 2 commissioning = 44 weeks
baseline gate margin: 48 - 44 = 4 weeks = 20 working days
current gate margin: 48 - 46 = 2 weeks = 10 working days; existing slip consumed 10 of 20 days
additional 10 working days reaches week 48; any more delay breaches gate absent recovery/change
shipment branch relative float: week 38 - week 36 = 2 weeks = 10 working days
berth path: baseline week 42 + 3 working days = week 42.6 forecast
berth gate float: 48 - 42.6 = 5.4 weeks = 27 working days
berth relative float: 46 - 42.6 = 3.4 weeks = 17 working days
```

The calculation shows the quay delay consumes half of the original gate margin while leaving the week-48 external milestone intact. Shipment and quay readiness are parallel predecessors, so the two-week difference between their current finish forecasts is network-relative float on shipment. The berth path has 27 working days to the gate and 17 working days relative to the current week-46 finish. These values let the operations board test which delay would become controlling next. Any recovery proposal still needs a resource and quality review before commitment.

| Path | Length | Gate effect |
|---|---|---|
| Shipment and quay readiness, in parallel | Week 36 shipment, week 38 quay ready | Shipment branch has 10 working days relative float |
| Erection and commissioning | Week 38 start, week 46 finish | 10 working days remain to week-48 gate |
| Berth works | Week 42 baseline, week 42.6 current forecast | 17 working days relative float, 27 to gate |
| Software increments | Aligned to integration | Protected by phasing option |

## Common missteps to avoid

- **Loudest delay first.** Meeting attention follows complaint volume instead of network logic.
- **Float spent silently.** Untracked consumption turns healthy paths critical without warning.
- **Recovery without pricing.** Uncosted crashing trades schedule risk for quality failure.
- **Monthly updates only.** Threshold breaches discovered late lose the cheap recovery window.
- **Rebaselining away variance.** Erasing the original dates destroys accountability and learning.

```oca-walkthrough
{
  "id": "pmp-l-prc-8b-schedule-control",
  "mode": "flow",
  "platform": "PMI Schedule Control",
  "title": "Critical path monitoring and schedule compression flow",
  "caption": "Protecting milestones by tracking float, variance, and controlled compression options.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "cp",
      "label": "Critical Path",
      "sub": "Path and gate float"
    },
    {
      "id": "var",
      "label": "Schedule Variance",
      "sub": "Actual vs Baseline"
    },
    {
      "id": "comp",
      "label": "Compression Options",
      "sub": "Crash or Fast Track"
    },
    {
      "id": "upd",
      "label": "Re-baseline / Monitor",
      "sub": "Risk & cost checks"
    }
  ],
  "steps": [
    {
      "label": "1. Monitor Critical Path",
      "note": "Compare the longest forecast path with the week-48 gate; the current week-46 finish leaves 10 working days of gate margin.",
      "activeNodes": [
        "cp"
      ]
    },
    {
      "label": "2. Measure Variance",
      "note": "At week 30, record the week-38 quay-ready forecast against its week-36 baseline and refresh path dates.",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "3. Evaluate Compression",
      "note": "Assess crashing or fast tracking only after checking predecessor logic, resource availability, cost, and rework risk.",
      "activeNodes": [
        "comp"
      ]
    },
    {
      "label": "4. Update & Communicate",
      "note": "The forecast is week 46 against the unchanged week-48 gate; escalate if forecast margin approaches zero.",
      "activeNodes": [
        "upd"
      ]
    }
  ]
}
```

:::predict A sponsor demands recovering two weeks on a fixed-deadline launch. You consider **fast tracking** two sequential phases (running security review in parallel with feature coding). What trade-off must you flag first?
**Fast tracking** avoids immediate extra headcount cost compared with **crashing**, but it raises the risk of **rework, defects, and missed compliance findings**. Document the risk increase and get sponsor sign-off before proceeding.
:::

:::warning Compress only critical-path activities
Adding overtime or resources to a task with ample float spends extra money without shortening the project end date by a single day.
:::

### Communicating recovery options honestly

When a critical-path slip threatens a committed milestone, present sponsors with concrete recovery alternatives comparing extra cost (**crashing**), added rework risk (**fast tracking**), phased scope release (**de-scoping**), or a revised baseline date. Transparent trade-offs build lasting trust and prevent unworkable crunch schedules.

:::exam-lens What the July 2026 ECO tests
- Analyse variation through network logic and computed path lengths.
- Track float per path as shared property with watch thresholds.
- Price recovery options against the gate with cost and quality risk stated.
- Update weekly from actuals and keep baseline variance visible under change control.
:::


## Source note

PMI’s [Scheduling 101](https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701) describes the longest path through an activity network and the need to review paths with low slack. The worked durations and gate are assumptions for this case. Validate actual calendars, links, constraints, and resource assignments in the approved schedule before committing to a recovery date.
