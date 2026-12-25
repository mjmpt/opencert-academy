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

:::brief Invoice-Matching Automation Review
A finance shared-services center plans to automate supplier invoice matching. In the kickoff meeting, operations invokes "focus on value" to push for immediate speed, clerks invoke "keep it simple" to defend legacy manual sign-offs, and internal audit insists nothing moves without transparent evidence. When teams wield individual ITIL Guiding Principles as isolated slogans, decisions stall. Effective management applies all **seven guiding principles** together as an interacting set.
:::

## The seven ITIL Guiding Principles in action

Each guiding principle is a universal recommendation that steers decisions regardless of organization size, technology stack, or governance structure. Know all seven names accurately and tie each one to concrete observable behaviour:

| Guiding principle | Observable behaviour in practice | Invoice-matching application |
|---|---|---|
| **1. Focus on value** | Map every activity directly or indirectly to consumer outcomes, cost, risk, and experience | Define auditor-accepted cycle-time gain and error reduction, not raw automation count |
| **2. Start where you are** | Measure and observe current reality directly before rebuilding from scratch; reuse what works | Inventory existing invoice checks, exception rates, and staff knowledge before redesigning |
| **3. Progress iteratively with feedback** | Break large changes into small, testable increments and adapt from real feedback | Pilot automated matching on one low-risk supplier family before fleet-wide rollout |
| **4. Collaborate and promote visibility** | Involve affected groups early and publish real work, bottlenecks, and metrics openly | Share weekly pilot accuracy and exception trends with finance, audit, and suppliers |
| **5. Think and work holistically** | Consider how people, processes, technology, and partners interact across the entire flow | Account for month-end peaks, supplier payment delays, and audit trails together |
| **6. Keep it simple and practical** | Use the minimum number of steps needed to achieve the outcome; drop steps that add no value | Eliminate redundant manual approval stamps while preserving mandatory legal controls |
| **7. Optimize and automate** | Simplify and stabilize the workflow first, then automate repetitive, well-understood tasks | Automate proven, low-exception invoice rules only after manual clutter is removed |

## Sequencing principles instead of quoting isolated slogans

Real-world decisions rarely rely on one principle alone. Applying a single principle without the others creates predictable failures:
- **Automating without simplifying** (`Optimize and automate` without `Keep it simple and practical`) executes a broken process faster and multiplies bad exceptions.
- **Simplifying without checking reality** (`Keep it simple` without `Start where you are`) accidentally deletes a manual check that existed for a binding tax or legal regulation.
- **Iterating without visibility** (`Progress iteratively` without `Collaborate and promote visibility`) alarms auditors and partners who see rapid changes without shared evidence.

Lead with the principle matching the primary risk in the scenario, then apply the remaining six as guardrails. Notice how each guardrail rescues a narrow decision in the invoice-matching project:
- When operations pushes for instant deployment under **Focus on value**, **Start where you are** forces them to measure the current 35% manual exception rate first so hidden tax-code errors do not get baked into code.
- When clerks defend all 19 legacy sign-offs under **Keep it simple** ("don't change our routine"), **Collaborate and promote visibility** brings internal audit and finance clerks to the same whiteboard to separate mandatory statutory checks from historical habit.
- When engineering wants to build a single massive automation release over six months, **Progress iteratively with feedback** slices the rollout into one low-risk supplier family first, proving real accuracy in two weeks before expanding.
- When automation engineers write RPA scripts directly on top of chaotic email approvals, **Think and work holistically** alongside **Optimize and automate** requires stabilizing upstream supplier invoice formats and removing redundant approval steps before writing automation code.

## Embedding principles into daily routines

Principles printed on a wall poster change nothing. They shape real outcomes when embedded into existing governance and operational ceremonies:
- **Planning reviews** ask: *Which consumer outcome does this serve (`Focus on value`), and what proven assets or data from current operations can we reuse (`Start where you are`)?*
- **Design and architecture reviews** ask: *How does this affect upstream suppliers, month-end close, and audit trails (`Think and work holistically`), and which redundant manual steps can we cut before automating (`Keep it simple and practical` followed by `Optimize and automate`)?*
- **Sprint and release reviews** ask: *What real feedback arrived from the last small increment, and which stakeholders still need open access to exception trends (`Progress iteratively with feedback` and `Collaborate and promote visibility`)?*

### Running the invoice-matching pilot with all seven principles

```text
Invoice-matching pilot record (7 principles applied):
- Focus on value:        Target = shorter supplier payment cycle + zero audit exceptions
- Start where you are:   Observed 19 steps -> 6 statutory checks kept, 7 redundant sign-offs cut
- Iterate + Visibility:  Pilot 1 supplier category for 14 days; daily exception log open to audit
- Holistic + Optimize:   Standardized supplier PDF intake before configuring RPA matching rules
```

After fourteen days, the finance shared-services team reviews exception counts and staff minutes saved together with internal audit. Because redundant approvals were stripped first and supplier intake was standardized, automation handles clean matches reliably while complex tax discrepancies still route to trained clerks.

### Avoiding principle misuse during budget cuts and urgent incidents

Under quarterly cost pressure, teams often quote **Keep it simple and practical** to justify skipping peer reviews, or quote **Progress iteratively with feedback** to push half-tested workflows onto finance clerks without training. Those shortcuts violate **Focus on value** and **Think and work holistically** because they export hidden error-correction hours onto downstream staff. Whenever a team proposes dropping a step, verify whether that step protects a mandatory audit trail, consumer safety check, or upstream data contract before removing it. Simplicity eliminates waste, never essential risk controls.

### Differentiating similar exam options on itil-4.2

Exam scenarios on the seven guiding principles test both exact principle recognition and **correct sequencing**:
- Sequence **Start where you are** before redesigning from scratch, and sequence **Keep it simple and practical** plus **Optimize** strictly ahead of **Automate**.
- Reject options where a team invokes one principle (such as **Focus on value** for speed or **Optimize and automate** for cost cuts) to bypass essential legal controls, ignore current reality, or hide work from affected stakeholders.
- Prefer choices that apply **multiple principles together** as mutual guardrails across small, visible iterations.

:::predict Predict before checking: an IT lead wants to deploy robotic process automation (RPA) immediately onto a 19-step manual invoice approval process that has a 35% rework rate and three redundant manager signatures. Which two guiding principles show why automating immediately is the wrong sequence?
**Keep it simple and practical** and **Optimize and automate.** You must **optimize and simplify** the workflow first (removing redundant approvals and stabilizing the 35% rework causes) before automating; automating a broken process merely generates errors faster.
:::

:::warning Common guiding-principle mistakes
- **Treating principles as competing slogans**: single-principle absolutism ignores the guardrails supplied by the other six principles.
- **Automating messy workflows**: always simplify and stabilize before introducing automation.
- **Throwing away working controls**: `Start where you are` demands direct observation of what already works (and why legal controls exist) before redesigning.
- **Treating principles as execution scripts**: principles sit at the steering level of the Value System; Value Chain activities and Management Practices execute the work.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-4.2 checkpoints
- Recognize all **seven guiding principles** by exact name and match each to concrete operational behaviour.
- Sequence **Keep it simple and practical** and **Optimize** strictly ahead of **Automate**.
- Look for answers that **combine multiple principles** (for example, iterating with visible feedback while starting from observed reality) rather than letting one principle override all others.
:::
