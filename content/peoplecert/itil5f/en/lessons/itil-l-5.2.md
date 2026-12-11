---
id: itil-l-5.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-5.2]
lang: en
title: "Value stream mapping and management"
summary: "Explain the purpose of mapping and management, the relationship between them, and the elements of a useful map."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Value Stream Mapping and Management", "identify, map, and manage value streams"]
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

A hospital discharge team draws its flow on a whiteboard after a winter of trolley waits. The picture shows twelve steps and three queues, but nobody records times, owners, or where discharge summaries bounce back for corrections. Two months later the poster is out of date and the waits sit in a different place. The operations manager restarts the work properly: map the current state with measured step times, agree the future state, then manage the stream weekly against flow metrics so the map stays a working tool instead of wall decoration.

## What you need to know

### Mapping makes flow visible and measurable

Value stream mapping records the steps a demand follows, the queues between steps, the hand-offs, and the time each step takes or waits. A good map measures work time separately from wait time, because waits usually dominate flow time and hide in hand-offs. It also marks rework loops, where missing information sends work backwards. The purpose is decision quality: improvement effort goes to the measured constraint instead of the loudest complaint.

Judge a map by whether times, queues, and owners are recorded. A box diagram without measures is an opinion, not a current state map.

### Management keeps the stream improving after the map

Value stream management is the ongoing discipline that reviews flow metrics, removes blockers, and adjusts the stream as demand and capacity change. Mapping answers where are we now and where do we want to be. Management answers how the stream performs this week, what changed, and which constraint to attack next. Teams that map once and never manage usually watch the constraint migrate to a new step while their improvements target the old one.

Choose management language when a scenario involves weekly reviews, migrating bottlenecks, or a map that stopped matching reality.

### Elements of a useful value stream map

A usable map shows the trigger event, each step in sequence, the owner of each step, queue sizes or wait times, work times, hand-offs and their failure rates, and the outcome measure at the end. It marks enabling steps and external suppliers just as carefully as internal steps. Dates and data sources matter, because a map drawn from memory in January misleads decisions in June. The final element is the measure set: flow time, throughput, rework rate, and outcome quality.

When an exam option lists map elements, prefer the complete set: steps, owners, waits, hand-offs, rework, and outcome metrics, each tied to a data source.

### Future state design follows the measured constraint

After the current state is measured, the team designs a future state that attacks the constraint block, protects it with entry criteria and work limits, and states the expected flow time gain. Small, reversible changes tested on the live stream beat large redesigns drawn in workshops. Each future state change gets an owner and a review date, which converts the map from analysis into management. The hospital discharge case improved only when summary quality at the ward step was measured and fixed, cutting bounce backs that refilled the queue.

Link every future state claim to a measured current state value. Unmeasured benefits are hopes, and exam answers rarely reward hopes over evidence.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the hospital discharge stream and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Build a current state map for hospital discharge, then design and manage the future state.

1. Walk twenty recent discharges end to end and time each step and queue from system records.
2. Add owners, hand-off failure counts, and bounce back reasons to every step on the map.
3. Publish the current state with flow time split into work time and wait time per step.
4. Design the future state around the largest wait block, with entry criteria for that step.
5. Assign stream ownership and a weekly review that tracks flow time, throughput, and rework.
6. Update the map after each change so the next constraint decision uses fresh measures.

```text
trigger: decision to discharge
steps: summary, pharmacy, transport, bed release (owners recorded)
measure per step: work minutes, queue minutes, bounce back rate
outcome measures: total flow time, discharges per day, readmission watch
review: weekly, stream owner accountable
```

Notice how the elements turn a poster into an instrument. Owners make steps actionable, wait measures expose the real constraint, and the weekly management rhythm keeps the map honest as the constraint moves. The relationship matters for the exam: mapping diagnoses, management sustains. Scenarios that praise a one-off mapping exercise but never review flow are describing incomplete value stream management.

| Map element | What to record | Question it answers |
|---|---|---|
| Steps and owners | Sequence plus accountable team or supplier | Where does work go, and who owns each step? |
| Times and queues | Work time, wait time, queue size per step | Where does flow time actually accumulate? |
| Hand-offs and rework | Failure counts and return reasons | Where does quality leak between steps? |
| Outcome measures | Flow time, throughput, outcome quality | Is the stream improving for the consumer? |

## Common pitfalls

- **Drawing steps without measures.** Flow time hides in waits, so unmeasured maps misdirect effort.
- **Mapping once and never managing.** Constraints migrate, so the poster soon describes last quarter.
- **Averaging away the peaks.** Queue behaviour at busy times decides flow time, not quiet averages.
- **Redesigning everything at once.** Test changes at the measured constraint, learn, then extend.
- **Leaving suppliers off the map.** External hand-offs set real waits and bounce back rates.

## Exam focus

- State the purpose of value stream mapping: measured visibility of flow.
- State the purpose of value stream management: sustained review and adjustment of flow.
- List map elements and match each element to the decision it supports.
- Prefer measured constraint removal over general exhortations to work faster.

## Summary

- the hospital discharge stream Start from the stated outcome, name the owner, and check the record that proves the result.
- **Mapping makes flow visible and measurable**: Value stream mapping records the steps a demand follows, the queues between steps, the hand-offs, and the time each step takes or waits.
- **Management keeps the stream improving after the map**: Value stream management is the ongoing discipline that reviews flow metrics, removes blockers, and adjusts the stream as demand and capacity change.
- **Elements of a useful value stream map**: A usable map shows the trigger event, each step in sequence, the owner of each step, queue sizes or wait times, work times, hand-offs and their failure rates, and the outcome measure at the end.
- **Future state design follows the measured constraint**: After the current state is measured, the team designs a future state that attacks the constraint block, protects it with entry criteria and work limits, and states the expected flow time gain.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
