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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

At week thirty the terminal programme reports delay. Quay reinforcement finished two weeks late. The dredging project handed over three days late. Crane manufacture is on time. Software increments continue steadily. Port operations ask whether the week forty eight commissioning gate still holds. The programme manager must analyse schedule variation against the baseline, identify the critical path from network logic, and present recovery options that protect the gate without pretending float exists where the network says it does not.

## What you need to know

### Critical path analysis finds where delay actually bites

**Critical path analysis finds where delay actually bites**: Schedule variation analysis starts with network logic, not with the loudest delayed activity. The crane chain segment runs manufacture to shipping to quay readiness to erection to commissioning. Quay delay of two weeks sits directly on that path, so it moves the gate unless recovered. Dredging handover delay affects berth works with float available, so it threatens less despite being discussed first in meetings. Computing path lengths makes the argument concrete: the path through quay and crane erection totals longest and drives the gate date. Recovery effort spent off that path is wasted theatre, however busy it looks in weekly reports.

Judge analysis by whether delay impact is computed through the network, path by path.

### Float is shared property spent deliberately

**Float is shared property spent deliberately**: Total float on non critical paths absorbs small delays without moving milestones, and consuming float is a managed decision, not an accident discovered later. Berth works float absorbed the dredging delay, protecting the week forty milestone. The manager tracks float consumption per path in the weekly update, because float spent silently by one team becomes criticality imposed on everyone. Near critical paths receive watch status: if their float falls below the reporting threshold, they join the recovery agenda before they become the critical path. Float discipline converts schedule reporting from date announcements into early warning about where the gate is genuinely threatened.

Judge float management by whether consumption is tracked per path with watch thresholds agreed.

### Recovery options are priced against the gate

**Recovery options are priced against the gate**: Recovering a threatened gate means choosing among resequencing, added resources, scope phasing, and accepted date movement, each priced in cost, risk, and quality consequence. Quay recovery options include night working on reinforcement remnants at premium cost, paralleling erection preparation, and phasing commissioning so software integration proceeds on berth one while berth two finishes. The manager presents options against the week forty eight gate with float effects stated. Crashing critical work without pricing quality risk on quay concrete curing repeats the original error in a new form. Priced options let port operations choose consciously between money, phasing disruption, and date movement.

Judge recovery by whether options state gate effect, cost, and quality risk before a choice is requested.

### Executing the plan keeps variance visible weekly

**Executing the plan keeps variance visible weekly**: Schedule execution under the management plan means weekly updates from actual starts and finishes, network recalculation, and variance reporting against baseline thresholds. Two weeks of quay slippage triggered the recovery agenda within one update cycle because the threshold was set at five days on critical path activities. Weekly recalculation also catches logic changes: if a predecessor finishes early out of sequence, successors are not automatically pulled forward without resource checks. The discipline produces a schedule that remains a forecasting instrument rather than a reporting ritual, and every recovery decision updates the baseline only through change control, preserving the original variance record for lessons learned.

Judge execution by whether weekly recalculation moves recovery decisions inside one cycle of threshold breach.

Verification needs a fresh observation, not a memory of the action just taken. Reopen the record for the critical path analysis and recovery options and compare the before value, the decision made, and the after value in the same fields. Check persistence as well as the immediate result: an agreement stored in the wrong place, a revised date that never reached the shared schedule, or a stakeholder note filed under the wrong group will pass a quick glance and fail at the next review. Look sideways at neighbours too. If a plan changed, confirm the related register, backlog, or communication list still points at the current version. Record the exact source consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to reconstruct the reasoning. That habit turns a plausible answer into evidence, and evidence is what scenario options reward when two choices sound helpful but only one matches the stated goal, constraint, and moment in the project life cycle.

## How it works in practice

Analyse terminal schedule variation at week thirty and prepare priced recovery options for the commissioning gate.

1. Recalculate the network from actuals and compute path lengths to identify the critical path.
2. Allocate the quay delay and dredging delay to their paths and state gate effects separately.
3. Track float consumption per path and place near critical paths on watch status.
4. Price recovery options: night working, parallel preparation, phased commissioning, date movement.
5. Present options to port operations with cost, risk, quality, and float consequences stated.
6. Record the chosen recovery, update forecasts weekly, and keep the baseline variance record intact.

```text
critical path check (worked extract)
path via quay and erection: manufacture 30 + ship 6 + erection 6 + commissioning 2 = 44 weeks driving gate
path via berth works: total 42 weeks, float 2 weeks absorbs dredging delay
quay delay +2 weeks sits on driving path, gate at risk without recovery
options: night working +18k protects gate, phased commissioning protects gate with disruption
float watch: berth path float now 1 week, weekly review
```

The calculation shows why meeting order matters: the dredging delay discussed first carries float protection, while the quay delay moves the gate. Path totals convert schedule anxiety into arithmetic the operations board can audit. Float watch status on the berth path means the absorbed delay is monitored rather than forgotten. Recovery options are priced before commitment, including the quality risk that night working on concrete would carry.

| Path | Length | Gate effect |
|---|---|---|
| Quay and erection | 44 weeks | Driving, delay moves gate |
| Berth works | 42 weeks | Float 2 weeks absorbs delay |
| Software increments | Aligned to integration | Protected by phasing option |

## Common pitfalls

- **Loudest delay first.** Meeting attention follows complaint volume instead of network logic.
- **Float spent silently.** Untracked consumption turns healthy paths critical without warning.
- **Recovery without pricing.** Uncosted crashing trades schedule risk for quality failure.
- **Monthly updates only.** Threshold breaches discovered late lose the cheap recovery window.
- **Rebaselining away variance.** Erasing the original dates destroys accountability and learning.

## Exam focus

- Analyse variation through network logic and computed path lengths.
- Track float per path as shared property with watch thresholds.
- Price recovery options against the gate with cost and quality risk stated.
- Update weekly from actuals and keep baseline variance visible under change control.

## Summary

- Critical path analysis finds where delay actually bites: keep the named owner, the current evidence, and the next review point together in one record.
- Float is shared property spent deliberately: keep the named owner, the current evidence, and the next review point together in one record.
- Recovery options are priced against the gate: keep the named owner, the current evidence, and the next review point together in one record.
- Executing the plan keeps variance visible weekly: keep the named owner, the current evidence, and the next review point together in one record.
- Work the critical path analysis and recovery options in a fixed order: observe, decide with the right people, record, then verify with a fresh read.
- Choose the option that protects the project objective and the people who must use the result, not the option that merely looks active.
