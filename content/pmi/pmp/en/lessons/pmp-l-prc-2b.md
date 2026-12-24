---
id: pmp-l-prc-2b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-2]
lang: en
title: "Develop and manage scope: breakdown and control"
summary: "Break scope into manageable work packages and control scope through to acceptance."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%", "Business Environment 26%"]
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
The patient record scope baseline is signed, yet delivery planning stalls. The notes module alone contains triage recording, prescribing support, and letter generation, estimated by three teams with three different totals. Clinic managers cannot tell what will be usable at the first go live because the scope lives as paragraphs, not as deliverable pieces. The project manager must break the agreed scope into a work breakdown structure with a dictionary, align work packages with team ownership and estimates, and establish control that verifies delivered scope against the baseline at acceptance.
:::

## Scope breakdown and change control

### Breakdown converts scope prose into deliverable pieces

**Breakdown converts scope prose into deliverable pieces**: A work breakdown structure decomposes the agreed scope into manageable deliverable oriented components until each piece can be estimated, assigned, and verified. Registration decomposes into patient matching, consent capture, and visit check in. Notes decomposes into the three sub functions the teams estimated differently, which immediately exposes that letter generation depends on excluded referral templates. The breakdown respects the baseline: pieces outside agreed scope stay out, however convenient. Deliverable orientation matters because activities alone hide missing outputs. A branch ending in a noun the sponsor can accept is verifiable. A branch ending in a verb such as designing is progress theatre until its output appears.

Judge a breakdown by whether every lowest piece names a deliverable that can be accepted or measured complete.

### The dictionary makes each package unambiguous

**The dictionary makes each package unambiguous**: Each breakdown element carries a dictionary entry: description, deliverables, owner, estimates, assumptions, and acceptance criteria. The dictionary entry for clinic notes states which note types, which prescribing alerts, and which templates, resolving the three totals dispute by giving estimators the same boundary. Dictionary discipline also assigns ownership, ending the pattern where everyone contributes and nobody delivers. When scope questions arise mid build, the dictionary answers first and meetings second. Keeping dictionary entries concise but complete is a skill: too thin and ambiguity survives, too thick and maintenance collapses under its own weight at the first change.

Judge the dictionary by whether two estimators reading one entry produce compatible estimates.

### Roll up connects packages to cost, schedule, and acceptance

**Roll up connects packages to cost, schedule, and acceptance**: Work packages roll up into control accounts that carry budget, schedule milestones, and quality checks, linking scope to the integrated plan from the earlier lesson. The notes package budget rolls into the clinic workflow control account, whose milestone gates the first go live. Roll up exposes gaps: a package with cost but no milestone, or a milestone with no owning package, signals a decomposition error while correction is cheap. Acceptance criteria travel upward too, so the sponsor acceptance at control account level rests on package criteria the teams already tested. Scope, spending, and proving are then one structure instead of three documents reconciled by hope.

Judge roll up by whether every package ties to budget, milestone, and acceptance criteria upward.

### Scope control verifies delivery against the baseline

**Scope control verifies delivery against the baseline**: Control means comparing delivered work against the agreed scope at defined points, not at the final acceptance meeting alone. Package reviews at clinic workflow gates confirm each deliverable exists, works, and matches its dictionary criteria. Gaps become either corrective work inside scope or change requests outside it, priced and decided. The letter generation dependency surfaces here: templates sit in the excluded list, so notes go live with clinic typed letters and the referral feature enters as a priced phase two option. Control prevents the quiet substitution of near enough deliverables, which sponsors discover at go live when substitution is most expensive.

Judge control by whether package acceptance happens at gates against dictionary criteria, before go live depends on it.


## Preventing silent scope creep

Break the patient record scope into packages, write the dictionary, and run the first gate control review.

1. Decompose agreed scope into deliverable oriented components down to estimable, assignable, verifiable packages.
2. Write a dictionary entry per package: deliverables, owner, estimate, assumptions, acceptance criteria.
3. Roll packages into control accounts with budget, milestones, and quality gates, and check for orphan totals.
4. Resolve the notes estimate dispute by reestimating from the single dictionary boundary.
5. Run gate reviews comparing delivered packages against dictionary criteria, logging gaps as corrective work or changes.
6. Price the excluded referral letter feature as a phase two option with cost and schedule impact.

```text
work breakdown roll up (extract)
1.1 registration: matching, consent, check in, owner clinic ops, milestone week 20
1.2 clinic notes: triage record, prescribing support, typed letters, owner clinical lead
 dictionary fixes boundary, estimate revised from 3 team totals to 1
control account 1: budget 1.4m, gate at notes acceptance week 26
excluded dependency: referral templates out of scope, phase 2 priced option 180k
```

The breakdown exposes the hidden dependency between notes and excluded referral templates before build commits to it. One dictionary boundary replaces three incompatible estimates, which is the practical payoff of decomposition. The control account line ties scope to money and a dated gate, so the sponsor can see what acceptance of the notes package commits the budget to. The priced phase two option keeps the excluded feature alive honestly instead of smuggling it in.

| Package | Deliverable | Acceptance test |
|---|---|---|
| Registration check in | Working check in flow | Queue time measured in clinic |
| Prescribing support | Alert set live | Alert log reviewed by clinicians |
| Typed letters | Letter from notes | Sample letters approved |

## Common missteps to avoid

- **Decomposing by activity.** Verb branches report effort while deliverables quietly never appear.
- **Breakdown without dictionary.** Ambiguous packages reproduce the estimate dispute at every level.
- **Packages unlinked upward.** Budget or milestones orphaned from scope signal decomposition errors.
- **Acceptance only at the end.** Substitutions discovered at go live cost multiples of gate discoveries.
- **Smuggling excluded items.** Dependencies on out of scope pieces must surface as changes or options.

```oca-lab
{
  "id": "pmp-l-prc-2b-scope-creep",
  "type": "branch",
  "title": "Respond to an unapproved scope request",
  "prompt": "Choose the disciplined action to protect the scope baseline.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "start": "sc1",
  "nodes": {
    "sc1": {
      "prompt": "During testing, a department head asks a developer directly to add a brand-new export format not in the approved WBS. What should the project manager do?",
      "choices": [
        {
          "label": "Log a formal change request and assess schedule, cost, quality, and risk impacts",
          "next": "sc2",
          "verdict": "best",
          "outcome": "Scope baseline protected",
          "explain": "Evaluate every post-baseline change through integrated change control before modifying work."
        },
        {
          "label": "Approve it verbally because the developer says it takes only one day",
          "verdict": "avoid",
          "outcome": "Encourages silent scope creep",
          "explain": "Unassessed side additions accumulate into missed milestones and unbudgeted testing."
        }
      ]
    },
    "sc2": {
      "prompt": "The Change Control Board approves the new export format. What must happen before developers start coding?",
      "choices": [
        {
          "label": "Update the scope baseline, WBS, schedule, cost, and notify affected stakeholders",
          "verdict": "best",
          "outcome": "Synchronized execution",
          "explain": "Updating baselines and records ensures everyone measures progress against the newly approved truth."
        },
        {
          "label": "Tell developers to begin immediately and fix the documents at closure",
          "verdict": "avoid",
          "outcome": "Creates baseline drift",
          "explain": "Outdated baselines invalidate earned value metrics and stakeholder reporting."
        }
      ]
    }
  }
}
```

:::predict During a sprint review, a developer proudly demonstrates an extra unrequested reporting filter built overnight "to delight the client." How should the project manager respond?
Acknowledge the developer's initiative privately, then explain why unapproved **gold plating** consumes budget, adds testing/maintenance burden, and bypasses product prioritization. Route future feature ideas through the Product Owner or change control process.
:::

:::warning Check the WBS Dictionary before accepting work
A short WBS label can hide huge effort differences. Keep concise WBS Dictionary entries specifying included work, excluded work, acceptance criteria, and accountable owner for every major deliverable.
:::

### Educating stakeholders on scope protection

Framing change control as value protection rather than bureaucracy earns cooperation from busy stakeholders. Explain clearly how assessing each proposed addition against schedule, cost, quality, and sustainability goals lets the business consciously swap lower-value work out instead of silently overloading the delivery team.

### Close the first package gate against the baseline

The project manager owns the WBS, dictionary, and scope control log. The clinic operations owner accepts registration and check-in; the clinical lead accepts notes and prescribing support; the sponsor accepts the control-account funding and any proposed scope change. Package owners provide test evidence before each gate. The notes package cannot pass on a demo alone: it must meet the dictionary boundary for triage recording, prescribing support, and typed letters, while referral templates remain excluded. The three teams re-estimate from that same entry, and the project manager records one reconciled estimate rather than carrying three incomparable totals into the control account.

At the week 20 registration milestone, the clinic operations owner records the check-in flow test and measured queue time. At the notes acceptance gate in week 26, the clinical lead reviews the alert log and sample typed letters against the dictionary criteria. The manager records each result as accepted, corrective work within baseline, or a proposed change outside baseline. The acceptance packet must link each package to its accountable owner, estimate, control-account budget, milestone, and test result. The control account remains within its 1.4m budget, and no package can be reported complete while a required test or decision is missing. Referral templates remain a phase two option with the existing 180k cost and schedule assessment. The sponsor decides whether to fund that option; the delivery team does not absorb it as quiet scope. This gate evidence lets the sponsor verify what the first go-live contains and gives the next team a dated record of what is still excluded.

:::exam-lens What the July 2026 ECO tests
- Decompose agreed scope into deliverable oriented, estimable, assignable packages.
- Write dictionary entries that make estimates and acceptance unambiguous.
- Roll packages up into control accounts carrying budget, milestones, and quality gates.
- Verify delivered scope against the baseline at gates, and route gaps correctly.
:::
