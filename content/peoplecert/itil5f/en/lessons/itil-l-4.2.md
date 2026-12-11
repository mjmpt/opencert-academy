---
id: itil-l-4.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.2]
lang: en
title: "The seven guiding principles"
summary: "Explain the seven guiding principles and how they interact in decisions."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Guiding Principles", "make better decisions"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The guiding principles that inform practical decision-making", "The practices that enable digital product and service delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A finance shared service introduces automated invoice matching. One team quotes the principle of focusing on value to justify a faster process, another cites keeping things simple to defend the old manual checks, and a third warns that progress must be visible before auditors accept savings. The service owner needs all seven principles stated plainly, with guidance on which principle leads in which situation and how conflicts get resolved without turning principles into slogans for pet projects.

## What you need to know

### Seven principles steer without scripting

The seven guiding principles are: focus on value, start where you are, progress iteratively with feedback, collaborate and promote visibility, think and work holistically, keep it simple and practical, and optimise and automate. They guide decisions rather than prescribing steps for every task. A principle leads when the scenario stresses its concern, while the other principles remain as checks. Exam options often quote one principle correctly and the other six incorrectly, so each principle needs exact wording in memory.

Memorise the seven names exactly and attach one observable behaviour to each. Recognition speed matters because scenario wording varies while principle names stay stable.

### Principles interact as a set

Real decisions rarely honour one principle in isolation. Automation without visibility worries auditors. Simplification without starting point analysis can break controls that exist for legal reasons. Iteration without holistic thinking can speed one step while burdening finance partners downstream. The skill is sequencing: lead with the principle that matches the dominant risk, then apply the remaining principles as constraints and measures.

When two principles seem to conflict, look for the option that sequences them with feedback and visibility. Single principle absolutism is a reliable wrong answer pattern.

### Principles become habits through routines

Guiding principles change little as posters. They change behaviour when routines invoke them: planning reviews ask what value means for whom, architecture reviews ask what the current state supports, and improvement reviews ask what feedback arrived. Teams that embed principle checks into existing ceremonies get the benefit without extra bureaucracy. Teams that recite principles annually and decide by habit get neither.

Look for principles inside recurring decisions and reviews. Wall charts without routines are decoration.

### Principles connect to the value system

Principles sit above governance and practices as decision guidance. Governance sets limits inside which principle led choices operate. Practices supply proven methods that principles help select and adapt. Continual improvement tests principle led choices against outcomes and revises habits. That placement explains why principles appear in strategy, governance, and improvement answers at the same time.

Classify a principle action as steering, not execution. Choosing to pilot with feedback is principle led governance of the work, while running the pilot is value chain activity.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the invoice matching principle sequence and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Apply all seven principles to the invoice matching decision and write the sequencing rationale.

1. Focus on value: define auditor accepted savings and cycle time gain in consumer terms.
2. Start where you are: inventory current checks, exceptions, and staff expertise before redesigning.
3. Progress iteratively: pilot on one invoice family with feedback before fleet rollout.
4. Collaborate and promote visibility: publish pilot measures to finance, audit, and suppliers.
5. Think and work holistically: include payment risk, supplier relations, and month end peaks.
6. Keep it simple and practical, then optimise and automate only the proven stable steps.

```text
focus on value: trusted saved effort
destart where you are: current checks inventoried
iterate: pilot one family, feedback first
visibility: measures shared with audit and suppliers
holistic: payment risk and month end included
simple then automate: stable steps only
```

The rationale shows sequencing instead of slogan trading. Value focus cannot erase control needs, so the pilot runs inside audit visibility. Automation waits until the simplified process proves stable. That order respects every principle while giving iteration the lead role during rollout uncertainty.

| Principle | Observable behaviour | Paired check |
|---|---|---|
| Focus on value | Outcome measures first | Include consumer cost |
| Start where you are | Inventory current reality | Reuse proven strengths |
| Progress iteratively | Pilot with feedback | Widen visibility |
| Collaborate and promote visibility | Shared measures and decisions | Holistic outcome view |
| Think and work holistically | Whole flow considered | Simple practical steps |
| Keep it simple and practical | Remove needless steps | Automate stable work |
| Optimise and automate | Automate proven steps | Feedback after change |

## Common pitfalls

- **Memorising slogans without behaviour.** Exam scenarios test observable action, not recitation.
- **Letting one principle veto all others.** Principles interact, so sequencing usually beats absolutism.
- **Automating before simplifying.** Automation of a messy process preserves the mess at higher speed.
- **Hiding pilot results.** Visibility is what lets auditors and partners trust iteration.
- **Ignoring the starting point.** Current controls may exist for legal reasons that design must honour.

## Exam focus

- Recite the seven principles exactly and attach one behaviour to each name.
- Lead with the principle matching the dominant risk, then apply the rest as checks.
- Sequence simplification before automation in efficiency scenarios.
- Use visibility and feedback to resolve principle conflicts.

## Summary

- the invoice matching principle sequence Start from the stated outcome, name the owner, and check the record that proves the result.
- **Seven principles steer without scripting**: The seven guiding principles are: focus on value, start where you are, progress iteratively with feedback, collaborate and promote visibility, think and work holistically, keep it simple and practical, and optimise and automate.
- **Principles interact as a set**: Real decisions rarely honour one principle in isolation.
- **Principles become habits through routines**: Guiding principles change little as posters.
- **Principles connect to the value system**: Principles sit above governance and practices as decision guidance.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
