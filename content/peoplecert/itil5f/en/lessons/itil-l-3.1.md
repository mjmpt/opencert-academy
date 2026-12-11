---
id: itil-l-3.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.1]
lang: en
title: "The product and service lifecycle"
summary: "Explain the lifecycle, its stages, and its iterative use in management decisions."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A transport authority runs a passenger information service that started as a single city pilot. Five years later, timetables, alerts, ticketing links, and accessibility guidance arrive from different suppliers, and no team can say which stage of the service life comes next. A major timetable change forces weekly releases, yet major incidents still expect a quarterly planning cycle. The service owner must show the full lifecycle, explain where iteration happens inside it, and stop treating every release as either a restart or a crisis.

## What you need to know

### Lifecycle stages follow value, not project dates

The product and service lifecycle describes the span from discovering a need, through design, building or acquiring, transitioning, operating, delivering and supporting, to improvement and retirement. Stages overlap in practice because feedback from operation can trigger redesign while the service still runs. Procurement, staffing, and governance decisions differ by stage, so misreading the stage leads to wrong approvals and wrong measures. A stable service needs operating measures, while a new offering needs discovery and design evidence.

Locate the scenario in the lifecycle before judging urgency. A request to retire a duplicative alert channel belongs to a different decision type than a request to discover demand for a new channel.

### Iteration happens inside the lifecycle

Iteration means repeating stage work in short cycles using feedback, rather than completing every stage once in a long sequence. Discovery can be revisited after operating data arrives. Design can be tuned after transition lessons. Build work can proceed in increments that customers test early. Iteration does not remove stages; it schedules them repeatedly at a scale matched to risk and feedback speed. Weekly timetable releases need fast internal cycles inside a stable operating frame.

Choose iteration when feedback is frequent and reversibility is high. Choose fuller assurance when risk, regulation, or cost of reversal is high. Exam options test that matching judgement.

### Lifecycle ownership survives project endings

Projects end, products and services persist. The lifecycle needs an owner who carries accountability across project boundaries: outcome quality, consumer experience, supplier performance, and retirement timing. Without that continuity, each project optimises its own deliverable and nobody owns the ageing service, the accumulating workarounds, or the decision to retire. Lifecycle thinking assigns the long view to a named role even when delivery is organised as temporary projects.

Ask who owns the offering after the project closes. Orphaned ownership is the gap the lifecycle concept exists to prevent.

### The lifecycle prevents orphan ownership

Orphan services appear when build teams disband at launch and operators inherit undocumented choices. Lifecycle management keeps ownership, measures, and retirement criteria attached to the offering across stages. Continual improvement feeds each stage, while governance watches stage transitions where cost and risk jump. Sustainability also belongs here: retiring duplicated channels reduces supplier cost and user confusion at the same time.

Ask which stage owns the current decision and which record proves the offering belongs there. Missing stage evidence usually means ownership, not effort, is the real gap.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the passenger information lifecycle map and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Map the passenger information service across its lifecycle and set iteration rules for the weekly timetable change.

1. Place each current capability into discover, design, acquire or build, transition, operate, deliver and support, or retire.
2. Mark capabilities with missing owners or missing measures as lifecycle risks in the record.
3. Define the weekly iteration loop: timetable data check, small release, user notice, incident watch.
4. Define the slower loop for accessibility and procurement changes that need fuller assurance.
5. Set retirement criteria for duplicate alert channels, with consumer notice periods.
6. Publish the lifecycle map in the service record and review it at each quarterly planning meeting.

```text
stages: discover, design, acquire/build, transition, operate/deliver/support, improve, retire
weekly loop: data check, small release, notice, watch
slow loop: accessibility, supplier terms, assurance
retire candidates: duplicate alert channels
owner: passenger information service owner
```

The map ends the restart habit. Weekly change becomes a planned iteration inside operation instead of a quarterly crisis. Slow decisions keep their assurance path. Stage ownership survives supplier changes because the record, not personal memory, carries the offering history.

| Lifecycle stage | Typical decision | Evidence needed |
|---|---|---|
| Discover and design | Problem and solution shape | Demand and feasibility evidence |
| Acquire and build | Make, buy, or partner | Cost, risk, and fitness tests |
| Transition | Release into live use | Readiness and rollback plan |
| Operate and support | Run and improve | Outcome and experience measures |

## Common pitfalls

- **Treating the lifecycle as a one way conveyor.** Feedback legitimately returns work to earlier stages.
- **Iterating everything at the same speed.** High risk changes need fuller assurance than timetable data fixes.
- **Disbanding ownership at launch.** Operators inherit cost and risk that builders must help prevent.
- **Ignoring retirement.** Duplicate channels consume money and confuse users until somebody retires them.
- **Confusing project dates with stages.** A calendar milestone does not prove lifecycle readiness.

## Exam focus

- Locate the offering stage before judging which decision or measure fits.
- Match iteration speed to feedback frequency and reversal cost.
- Keep ownership and retirement criteria attached across all stages.
- Reject one pass only lifecycle descriptions in scenario options.

## Summary

- the passenger information lifecycle map Start from the stated outcome, name the owner, and check the record that proves the result.
- **Lifecycle stages follow value, not project dates**: The product and service lifecycle describes the span from discovering a need, through design, building or acquiring, transitioning, operating, delivering and supporting, to improvement and retirement.
- **Iteration happens inside the lifecycle**: Iteration means repeating stage work in short cycles using feedback, rather than completing every stage once in a long sequence.
- **Lifecycle ownership survives project endings**: Projects end, products and services persist.
- **The lifecycle prevents orphan ownership**: Orphan services appear when build teams disband at launch and operators inherit undocumented choices.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
