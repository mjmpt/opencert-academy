---
id: itil-l-4.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.4]
lang: en
title: "Value chain terms and activities"
summary: "Explain value chain terms and the activities that turn demand into value."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The ITIL Value System and its role in translating opportunity and demand into value", "The four dimensions shaping digital product and service management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A parcel network loses evening capacity because customer promises expand faster than sorting, transport, and delivery planning. Sales teams promise next day upgrades, depots absorb exceptions informally, and finance cannot see where margin leaks. The operations director asks for value chain language that maps demand inputs, transformation activities, outputs, and feedback in one flow, so capacity decisions stop being arguments between departments with partial numbers.

## What you need to know

### Value chain connects inputs to outcomes

The value chain is the set of activities that together create and deliver value for a specific demand or opportunity. Inputs such as demand, resources, knowledge, and partner contributions enter activities, and outputs such as delivered outcomes and feedback leave them. The chain is defined around value for a consumer, not around department boundaries. Mapping it exposes duplicate steps, missing steps, and handoffs where delay or error enters.

In a scenario, trace one customer demand through the chain from first signal to final outcome. The broken handoff usually marks the management problem.

### Activities are connected, not isolated

Chain activities depend on each other through information and timing. Engagement shapes what design must solve. Design shapes what can be built or obtained. Delivery creates the experience that improvement must learn from. Weakening one link forces compensating work elsewhere, usually as overtime, rework, or apology effort. A chain view therefore judges changes by downstream effect as well as local gain.

Ask what each activity hands to the next and in what quality. Vague handoffs convert directly into downstream cost.

### Each chain activity needs entry and exit criteria

The value chain works when each activity knows what good input looks like and what output it owes the next activity. Plan needs evaluated demand and constraints. Engage needs agreed expectations. Deliver and support need tested offerings and consumer readiness. Without criteria, activities pass defects downstream and disputes replace flow. Entry and exit criteria turn the chain from a diagram into a managed production system for value.

For any chain break, ask which hand-off lacked criteria. The defect usually sits at the boundary, not inside a team.

### Value streams run inside the chain

A value stream is one end to end path through chain activities for a particular type of demand. The parcel network may run a standard stream, a priority stream, and a returns stream through shared activities at different speeds and controls. Streams let managers improve flow for a specific demand pattern without redesigning everything. Chain language sits at system level, while stream language supports day to day flow management.

Match the question level to the answer level. System coherence questions need chain answers. Flow and delay questions need stream answers.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the parcel value chain map and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Map the parcel demand flow as a value chain with inputs, activities, outputs, and feedback.

1. Record demand inputs by segment, including promise times sold and exception rates by depot.
2. List each activity from engagement to support with its owner, inputs, and outputs.
3. Mark handoffs where information quality drops or queues form during evening peaks.
4. Cost each activity link, including informal exception handling that hides true effort.
5. Redesign the weakest handoff with a named owner and a flow measure for the next peak.
6. Publish the chain map and review it whenever sales promises change materially.

```text
inputs: demand, capacity, partner and resource contributions
activities: engage, design, obtain/build, deliver/support, improve
outputs: delivered outcome, experience, feedback
weak handoff: evening promise to depot capacity
proof: flow time and exception cost by segment
```

The map replaces departmental argument with flow evidence. Sales promises now meet capacity facts at the handoff where margin leaked. Informal exception work becomes visible cost, which lets the director fund sorting capacity or tighten promises with open eyes. Feedback from delivered outcomes returns to engagement quality.

| Chain element | Parcel example | Management test |
|---|---|---|
| Input | Priority upgrades sold | Demand signal quality |
| Activity link | Promise to depot plan | Handoff completeness |
| Output | Parcel delivered on time | Outcome and experience proof |
| Feedback | Complaints and exceptions | Learning enters next cycle |

## Common pitfalls

- **Mapping departments instead of flow.** Org boxes hide the handoffs where value actually leaks.
- **Ignoring informal work.** Hidden exception handling understates true activity cost.
- **Optimising one link alone.** Local speed can starve or flood the next activity.
- **Confusing chain with stream.** The chain is the system, a stream is one demand path through it.
- **Skipping feedback outputs.** Delivery experience must re-enter engagement and design decisions.

## Exam focus

- Trace demand through inputs, activities, outputs, and feedback end to end.
- Judge each activity by its handoff quality to the next activity.
- Distinguish system level chain answers from stream level flow answers.
- Cost informal compensating work as part of the chain.

## Summary

- the parcel value chain map Start from the stated outcome, name the owner, and check the record that proves the result.
- **Value chain connects inputs to outcomes**: The value chain is the set of activities that together create and deliver value for a specific demand or opportunity.
- **Activities are connected, not isolated**: Chain activities depend on each other through information and timing.
- **Each chain activity needs entry and exit criteria**: The value chain works when each activity knows what good input looks like and what output it owes the next activity.
- **Value streams run inside the chain**: A value stream is one end to end path through chain activities for a particular type of demand.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
