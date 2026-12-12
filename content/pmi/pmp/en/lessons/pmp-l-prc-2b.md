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

## Scenario

The patient record scope baseline is signed, yet delivery planning stalls. The notes module alone contains triage recording, prescribing support, and letter generation, estimated by three teams with three different totals. Clinic managers cannot tell what will be usable at the first go live because the scope lives as paragraphs, not as deliverable pieces. The project manager must break the agreed scope into a work breakdown structure with a dictionary, align work packages with team ownership and estimates, and establish control that verifies delivered scope against the baseline at acceptance.

## What you need to know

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

Verification needs a fresh observation, not a memory of the action just taken. Reopen the record for the work breakdown with dictionary and control accounts and compare the before value, the decision made, and the after value in the same fields. Check persistence as well as the immediate result: an agreement stored in the wrong place, a revised date that never reached the shared schedule, or a stakeholder note filed under the wrong group will pass a quick glance and fail at the next review. Look sideways at neighbours too. If a plan changed, confirm the related register, backlog, or communication list still points at the current version. Record the exact source consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to reconstruct the reasoning. That habit turns a plausible answer into evidence, and evidence is what scenario options reward when two choices sound helpful but only one matches the stated goal, constraint, and moment in the project life cycle.

## How it works in practice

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

## Common pitfalls

- **Decomposing by activity.** Verb branches report effort while deliverables quietly never appear.
- **Breakdown without dictionary.** Ambiguous packages reproduce the estimate dispute at every level.
- **Packages unlinked upward.** Budget or milestones orphaned from scope signal decomposition errors.
- **Acceptance only at the end.** Substitutions discovered at go live cost multiples of gate discoveries.
- **Smuggling excluded items.** Dependencies on out of scope pieces must surface as changes or options.

## Exam focus

- Decompose agreed scope into deliverable oriented, estimable, assignable packages.
- Write dictionary entries that make estimates and acceptance unambiguous.
- Roll packages up into control accounts carrying budget, milestones, and quality gates.
- Verify delivered scope against the baseline at gates, and route gaps correctly.

## Summary

- Breakdown converts scope prose into deliverable pieces: keep the named owner, the current evidence, and the next review point together in one record.
- The dictionary makes each package unambiguous: keep the named owner, the current evidence, and the next review point together in one record.
- Roll up connects packages to cost, schedule, and acceptance: keep the named owner, the current evidence, and the next review point together in one record.
- Scope control verifies delivery against the baseline: keep the named owner, the current evidence, and the next review point together in one record.
- Work the work breakdown with dictionary and control accounts in a fixed order: observe, decide with the right people, record, then verify with a fresh read.
- Choose the option that protects the project objective and the people who must use the result, not the option that merely looks active.
