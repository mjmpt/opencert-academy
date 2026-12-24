---
id: pmp-l-prc-8
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: en
title: "Plan and manage schedule: build and baseline"
summary: "Prepare the schedule for the chosen approach, estimate tasks, and baseline the plan."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
A port authority plans a terminal expansion spanning civil works, crane procurement, and a new operating system. Civil works follow weather windows and tide tables. Crane manufacture is planned to take 30 weeks. The software team works in agile increments but must integrate with fixed commissioning dates. The programme manager must build one schedule honouring the predictive backbone, estimate tasks with evidence, coordinate with port operations and the neighbouring dredging project, and baseline the schedule so variance later has something honest to measure against.
:::

## Building and baselining the project schedule

### Schedule preparation follows the development approach

**Schedule preparation follows the development approach**: Preparing a schedule starts from the selected approach per component. Civil works get a predictive network backed by tide and weather constraints. Cranes get procurement milestones backwards from the manufacturing lead time. Software increments get iteration plans pinned to integration dates rather than pretending feature scope is fixed quarters ahead. Hybrid coherence comes from the seams: software integration events align to crane delivery and berth readiness dates in the backbone. One schedule artefact carries all three rhythms with their different planning horizons, detailed near term and milestone level further out. Forcing uniform detail everywhere wastes planning effort on distant software and undercommits the weather dependent works where dates are unforgiving.

Judge preparation by whether each component schedule rhythm matches its approach and seams align to backbone dates.

### Estimating uses benchmarks, history, and three points

**Estimating uses benchmarks, history, and three points**: Task estimates combine activity durations, dependencies, milestones, and where relevant story points, grounded in historical data and benchmarks. The port team benchmarks crane erection against two comparable terminals and uses three point estimates where uncertainty is wide. A package with optimistic 10, most likely 14, and pessimistic 18 weeks estimates at 10 plus 4 times 14 plus 18, all divided by 6, giving 14 weeks. Historical tide downtime rates adjust civil durations rather than leaving weather as a verbal caveat. Estimates recorded with their basis let later variance be diagnosed as estimating error, execution delay, or scope change, three causes needing three different responses.

Judge estimates by whether basis, historical source, and three point values are recorded per significant task.

### Dependencies and coordination expose the real constraints

**Dependencies and coordination expose the real constraints**: Creating the schedule means sequencing by dependencies, including external ones: dredging project channel handover, port operations berth closures, and utility diversions owned by the city. Coordination meetings with operations fix closure windows before the network hardens around wishes. Erection waits for both the crane shipment and the parallel quay reinforcement. The baseline puts both predecessors at week 36. A slip on either branch can then move the erection start, so assign each branch an owner and monitor both. Dependency honesty early converts surprises later into monitored risks with owners already named.

Judge the network by whether external dependencies carry owners and confirmed dates from their owners.

### Baselining freezes the reference variance is measured against

**Baselining freezes the reference variance is measured against**: Baselining the schedule records the approved dates as the performance reference, after stakeholder agreement on milestones and float ownership. The port baseline includes the crane delivery week, berth readiness gate, and software integration events, versioned and distributed to operations and the neighbouring project. Execution then manages against the baseline with a schedule management plan stating update cadence, variance thresholds, and change routes. Without a baseline, every forecast conversation renegotiates what was promised. With one, slippage is a number with a cause, float consumption is visible shared property, and recovery options can be priced against the original commitment.

Judge baselining by whether approved milestone dates are versioned, shared with dependent parties, and change controlled.


## Mapping critical path and milestones

Build and baseline the terminal expansion schedule across civil works, cranes, and software increments.

1. Plan each component rhythm by approach, with detailed near term and milestone level distant horizons.
2. Estimate significant tasks from benchmarks and history, using three point values where uncertainty is wide.
3. Sequence dependencies including dredging handover, berth closures, and utility diversions with owner confirmed dates.
4. Trace the crane chain to find the pacing predecessor and concentrate contingency and attention there.
5. Agree milestones and float ownership with stakeholders, then baseline and version the schedule.
6. Publish the schedule management plan: update cadence, variance thresholds, and change route.

```text
schedule baseline extract
civil berth works: predictive network, tide windows, milestone week 40
cranes: manufacture ends week 30, shipment ends week 36
parallel quay reinforcement: ready week 36
erect weeks 36 to 42, then commission through week 44
commissioning gate: week 48, shared with port operations
software: increments every 3 weeks, integration event week 44
three point example: (10 + 4x14 + 18) / 6 = 14 weeks
baseline version 1.0, dependent dredging project notified
```

The baseline extract shows hybrid planning working as one artefact. Agile software detail stays near term while its integration event locks to the crane chain, so neither side pretends the other rhythm away. The three point calculation is recorded with its inputs, making the fourteen week estimate auditable when actuals arrive. Notifying the neighbouring dredging project at baseline turns coordination from a later discovery into a managed dependency.

| Component | Rhythm | Key anchor |
|---|---|---|
| Civil works | Predictive network | Tide milestone week 40 |
| Cranes | Procurement milestones | Shipment and quay ready week 36 |
| Software | 3 week increments | Integration week 44 |

## Watch for these delivery traps

- **Uniform detail everywhere.** Distant software overplanned, weather works underprotected, effort wasted both ways.
- **Estimates without basis.** Undiagnosable variance later wastes the recovery conversation.
- **External dependencies assumed.** Unconfirmed handover dates from neighbours become critical surprises.
- **Contingency spread evenly.** Pacing predecessors need protection, not equal shares for all tasks.
- **No baseline.** Slippage becomes opinion because nothing was fixed to measure against.

:::predict Task C has 6 days of **total float** and 2 days of **free float**. It slips by 4 days. Does the project finish date move?
No. Because the 4-day slip stays within Task C's 6-day **total float**, the overall project end date is unaffected, though it exceeds the 2-day **free float** and delays its immediate successor task by 2 days.
:::

:::warning Watch near-critical paths too
A path with only 1 or 2 days of float can become the new critical path after a minor supplier delay. Monitor both zero-float and near-critical activities every reporting cycle.
:::

### Sanity-checking schedule dependencies and buffers

Before publishing a baselined schedule, challenge optimistic durations with historical team data and three-point estimates where uncertainty is high. Verify leads, lags, external vendor milestones, and regulatory approval windows sit explicitly in the network diagram so the calculated critical path reflects true operational constraints.

### Quick check across predictive, agile, and hybrid settings

### Close the float decision without moving the wrong date

For the float check, the scheduler owns the network calculation and the activity owner confirms the actual finish. Record the task’s six days of total float separately from its two days of free float before approving any recovery response. A four-day slip uses all two days of free float, so the immediate successor is forecast two days later. The same slip remains within the task’s six-day total float, leaving two days of total float; under the stated network assumptions, it does not move the project finish date. The project manager should update the successor forecast, recalculate the path, and notify that owner, but should not report the project end as four days late.

Acceptance evidence is a dated schedule extract showing the baseline and forecast dates, both float values, the four-day variance, and the resulting successor date. The scheduler records the calculation; the task owner validates the actual and remaining duration; the successor owner confirms the handoff impact. The manager then checks the other paths and constraints before publishing status, since a separate constraint or changed logic could alter the finish forecast. This distinction also matches the terminal schedule case in lesson 8b, where shipment’s 10 working days of network-relative float and the 10-day gate margin are different measures. The weekly update should preserve the baseline, show which float was consumed, and assign a recovery decision only if the recalculated forecast threatens the approved gate.

:::exam-lens What the July 2026 ECO tests
- Prepare schedule rhythms per approach with aligned seams on one artefact.
- Estimate from history and benchmarks, with three point values recorded.
- Confirm external dependencies with owners and dates before baselining.
- Baseline approved milestones under change control with a management plan.
:::
