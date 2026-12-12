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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A port authority plans a terminal expansion spanning civil works, crane procurement, and a new operating system. Civil works follow weather windows and tide tables. Cranes carry an eighteen month manufacturing lead. The software team works in agile increments but must integrate with fixed commissioning dates. The programme manager must build one schedule honouring the predictive backbone, estimate tasks with evidence, coordinate with port operations and the neighbouring dredging project, and baseline the schedule so variance later has something honest to measure against.

## What you need to know

### Schedule preparation follows the development approach

**Schedule preparation follows the development approach**: Preparing a schedule starts from the selected approach per component. Civil works get a predictive network backed by tide and weather constraints. Cranes get procurement milestones backwards from the manufacturing lead time. Software increments get iteration plans pinned to integration dates rather than pretending feature scope is fixed quarters ahead. Hybrid coherence comes from the seams: software integration events align to crane delivery and berth readiness dates in the backbone. One schedule artefact carries all three rhythms with their different planning horizons, detailed near term and milestone level further out. Forcing uniform detail everywhere wastes planning effort on distant software and undercommits the weather dependent works where dates are unforgiving.

Judge preparation by whether each component schedule rhythm matches its approach and seams align to backbone dates.

### Estimating uses benchmarks, history, and three points

**Estimating uses benchmarks, history, and three points**: Task estimates combine activity durations, dependencies, milestones, and where relevant story points, grounded in historical data and benchmarks. The port team benchmarks crane erection against two comparable terminals and uses three point estimates where uncertainty is wide. A package with optimistic 10, most likely 14, and pessimistic 18 weeks estimates at 10 plus 4 times 14 plus 18, all divided by 6, giving 14 weeks. Historical tide downtime rates adjust civil durations rather than leaving weather as a verbal caveat. Estimates recorded with their basis let later variance be diagnosed as estimating error, execution delay, or scope change, three causes needing three different responses.

Judge estimates by whether basis, historical source, and three point values are recorded per significant task.

### Dependencies and coordination expose the real constraints

**Dependencies and coordination expose the real constraints**: Creating the schedule means sequencing by dependencies, including external ones: dredging project channel handover, port operations berth closures, and utility diversions owned by the city. Coordination meetings with operations fix closure windows before the network hardens around wishes. The crane erection dependency chain is unforgiving: manufacture, shipping, quay reinforcement, erection, commissioning. Plotting that chain reveals the quay works as the pacing predecessor, so management attention and contingency sit there instead of spreading evenly. Dependency honesty early converts surprises later into monitored risks with owners already named.

Judge the network by whether external dependencies carry owners and confirmed dates from their owners.

### Baselining freezes the reference variance is measured against

**Baselining freezes the reference variance is measured against**: Baselining the schedule records the approved dates as the performance reference, after stakeholder agreement on milestones and float ownership. The port baseline includes the crane delivery week, berth readiness gate, and software integration events, versioned and distributed to operations and the neighbouring project. Execution then manages against the baseline with a schedule management plan stating update cadence, variance thresholds, and change routes. Without a baseline, every forecast conversation renegotiates what was promised. With one, slippage is a number with a cause, float consumption is visible shared property, and recovery options can be priced against the original commitment.

Judge baselining by whether approved milestone dates are versioned, shared with dependent parties, and change controlled.

Verification needs a fresh observation, not a memory of the action just taken. Reopen the record for the baselined schedule with estimates and dependencies and compare the before value, the decision made, and the after value in the same fields. Check persistence as well as the immediate result: an agreement stored in the wrong place, a revised date that never reached the shared schedule, or a stakeholder note filed under the wrong group will pass a quick glance and fail at the next review. Look sideways at neighbours too. If a plan changed, confirm the related register, backlog, or communication list still points at the current version. Record the exact source consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to reconstruct the reasoning. That habit turns a plausible answer into evidence, and evidence is what scenario options reward when two choices sound helpful but only one matches the stated goal, constraint, and moment in the project life cycle.

## How it works in practice

Build and baseline the terminal expansion schedule across civil works, cranes, and software increments.

1. Plan each component rhythm by approach, with detailed near term and milestone level distant horizons.
2. Estimate significant tasks from benchmarks and history, using three point values where uncertainty is wide.
3. Sequence dependencies including dredging handover, berth closures, and utility diversions with owner confirmed dates.
4. Trace the crane chain to find the pacing predecessor and concentrate contingency and attention there.
5. Agree milestones and float ownership with stakeholders, then baseline and version the schedule.
6. Publish the schedule management plan: update cadence, variance thresholds, and change route.

```text
schedule baseline extract (extract)
civil berth works: predictive network, tide windows, milestone week 40
crane chain: manufacture 30 weeks, ship 6, quay ready week 34, erect weeks 38 to 44
commissioning gate: week 48, shared with port operations
software: increments every 3 weeks, integration event week 44
three point example: (10 + 4x14 + 18) / 6 = 14 weeks
baseline version 1.0, dependent dredging project notified
```

The baseline extract shows hybrid planning working as one artefact. Agile software detail stays near term while its integration event locks to the crane chain, so neither side pretends the other rhythm away. The three point calculation is recorded with its inputs, making the fourteen week estimate auditable when actuals arrive. Notifying the neighbouring dredging project at baseline turns coordination from a later discovery into a managed dependency.

| Component | Rhythm | Key anchor |
|---|---|---|
| Civil works | Predictive network | Tide milestone week 40 |
| Cranes | Procurement milestones | Quay ready week 34 |
| Software | 3 week increments | Integration week 44 |

## Common pitfalls

- **Uniform detail everywhere.** Distant software overplanned, weather works underprotected, effort wasted both ways.
- **Estimates without basis.** Undiagnosable variance later wastes the recovery conversation.
- **External dependencies assumed.** Unconfirmed handover dates from neighbours become critical surprises.
- **Contingency spread evenly.** Pacing predecessors need protection, not equal shares for all tasks.
- **No baseline.** Slippage becomes opinion because nothing was fixed to measure against.

## Exam focus

- Prepare schedule rhythms per approach with aligned seams on one artefact.
- Estimate from history and benchmarks, with three point values recorded.
- Confirm external dependencies with owners and dates before baselining.
- Baseline approved milestones under change control with a management plan.

## Summary

- Schedule preparation follows the development approach: keep the named owner, the current evidence, and the next review point together in one record.
- Estimating uses benchmarks, history, and three points: keep the named owner, the current evidence, and the next review point together in one record.
- Dependencies and coordination expose the real constraints: keep the named owner, the current evidence, and the next review point together in one record.
- Baselining freezes the reference variance is measured against: keep the named owner, the current evidence, and the next review point together in one record.
- Work the baselined schedule with estimates and dependencies in a fixed order: observe, decide with the right people, record, then verify with a fresh read.
- Choose the option that protects the project objective and the people who must use the result, not the option that merely looks active.
