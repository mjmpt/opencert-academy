---
id: pmp-l-prc-2
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-2]
lang: en
title: "Develop and manage scope: definition and agreement"
summary: "Define project scope, obtain stakeholder agreement, and protect the agreed boundary."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "People 33%", "Process 41%"]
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
A hospital group signs a contract to deliver an electronic patient record for outpatient clinics. The scope statement promises registration, scheduling, and notes. Six weeks into design, clinic managers request waiting room displays, billing code prompts, and automatic referral letters, each described as a small addition. The supplier prices each as a change. The sponsor insists the contract already covers anything a modern record system does. The project manager must produce a scope definition precise enough to settle inclusions and exclusions, obtain recorded stakeholder agreement, and give every later addition a fair and visible route.
:::

## Defining and agreeing project scope

### Scope definition separates included, excluded, and assumed

**Scope definition separates included, excluded, and assumed**: A usable scope definition lists what the project will deliver, what it explicitly will not deliver, and the assumptions and constraints it relies on. Included here means registration, scheduling, and clinic notes with named interfaces. Excluded means waiting room displays, billing prompts, and referral letters, however reasonable they sound. Assumptions cover clinic hardware readiness and network capacity. The excluded list does more work than any other section, because disputed additions invariably claim they were obviously included. Exclusions agreed in writing convert later arguments from memory contests into lookups. Assumptions protect the team when a depended on condition fails, giving the change route a factual basis instead of a blame exchange.

Judge a scope definition by whether a disputed item can be settled by lookup in included, excluded, or assumptions.

### Agreement means recorded acceptance by decision right holders

**Agreement means recorded acceptance by decision right holders**: Stakeholder agreement is not applause at a presentation. It is recorded acceptance from the roles holding decision rights: the sponsor for funding scope, clinic leads for clinical workflow scope, and the supplier for delivery scope. The hospital project collects signatures or recorded approvals against a dated scope version, with dissent noted and resolved by sponsor ruling where needed. Agreement on scope version one does not freeze the project; it establishes the baseline every change compares against. Without recorded agreement, each party carries a private scope, and every design meeting renegotiates the boundary from memory. Baseline discipline is what makes later flexibility safe instead of chaotic.

Judge agreement by whether dated acceptance exists from each decision right holder for the same version.

### Boundaries are tested with concrete examples early

**Boundaries are tested with concrete examples early**: Abstract scope statements hide divergence until build. Testing the boundary with concrete examples exposes it in week six rather than month nine. The manager walks each stakeholder group through ten borderline items: waiting room displays, billing prompts, referral letters, patient text reminders, and six more, recording in or out for each. Clinic managers discover their assumed inclusions sit in the excluded list while their signatures are still cheap to discuss. The supplier discovers the excluded list protects them from unpaid creep. Example testing converts scope from prose into a shared mental model, and the results amend the scope statement before baseline approval.

Judge boundary testing by whether borderline items were classified in writing with each stakeholder group.

### Scope is managed continuously after agreement

**Scope is managed continuously after agreement**: Agreement starts scope management rather than ending it. The manager reviews scope fitness at each design gate, checks new requests against the baseline, and routes genuine additions through change control with cost and schedule consequences stated. Requests inside the agreed boundary proceed as planned work. Requests outside it receive priced options, including deferral to a later phase. Protecting the boundary is not refusing improvement; it is ensuring improvements compete fairly for money and time instead of entering free through enthusiasm. The scope baseline, change log, and gate reviews together keep the project delivering what was agreed while still allowing it to evolve deliberately.

Judge management by whether every new request is classified against the baseline within one review cycle.


## Locking requirements before execution

Define the patient record scope, test its boundary with stakeholders, and secure recorded agreement.

1. Draft the scope statement with included items, explicit exclusions, assumptions, and constraints in separate lists.
2. Build ten borderline examples and classify each with clinic leads, sponsor, and supplier separately.
3. Amend the scope statement where classifications reveal shared misunderstanding, and record the reason.
4. Collect dated acceptance from the sponsor, clinic leads, and supplier against one numbered scope version.
5. Set up the scope change route: classification against baseline, priced options, decision, baseline update.
6. Review the first three addition requests against the baseline and record outcomes in the scope log.

```text
scope baseline v1 (extract)
included: registration, scheduling, clinic notes, 2 named interfaces
 excluded: waiting room displays, billing prompts, referral letters, text reminders
assumptions: clinic workstations ready, network capacity per survey dated March
acceptance: sponsor, 4 clinic leads, supplier, dated week 7
borderline test: 10 items classified, 3 moved from assumed included to excluded
```

The baseline turns the month nine argument into a week seven lookup. The excluded list is the protective core: each popular addition was named and priced out in advance, so requests now enter as honest changes with options. The borderline test count shows agreement was tested on concrete items rather than assumed from a presentation. Recorded acceptance from three decision right types makes the baseline enforceable.

| Scope element | Example | Protects against |
|---|---|---|
| Included | Clinic notes module | Omitted delivery |
| Excluded | Referral letters | Unpaid scope growth |
| Assumed | Workstation readiness | Blame for failed conditions |

## Watch for these delivery traps

- **Scope as prose only.** Ambiguous statements let every party carry a private version into build.
- **Agreement by applause.** Unrecorded acceptance evaporates at the first disputed invoice.
- **Skipping the excluded list.** Unnamed items default to included in every requester mind.
- **Optional boundary testing.** Divergence discovered in month nine costs ten times the week six fix.
- **Refusing all additions.** A boundary that never admits priced change invites corridor creep instead.

:::predict A team starts designing architecture before confirming which features are explicitly **out of scope** for release one. What risk immediately rises?
Unbounded requirements expansion and conflicting stakeholder assumptions. Document explicit exclusions alongside acceptance criteria and assumptions so every team member and sponsor shares the same boundary.
:::

:::warning Requirements traceability prevents orphan work
Link every major requirement from business objective through deliverable, test case, and acceptance sign-off. Traceability catches both missing mandatory obligations and gold-plated features nobody requested.
:::

### Aligning acceptance criteria with users

Write requirement acceptance criteria in observable, testable language that QA engineers, end users, and sponsors interpret identically. Including negative cases, accessibility standards, privacy safeguards, and performance targets early keeps requirements disputes out of final acceptance testing.

### Close the scope baseline before design expands

The project manager owns the scope baseline and the request log. The sponsor owns funding and the final boundary decision, the four clinic leads own clinical workflow acceptance, and the supplier confirms what its delivery estimate covers. Before design proceeds beyond the week seven gate, the manager conducts the ten-item boundary test with each decision-right group and records each classification against the same numbered scope version. The waiting room displays, billing prompts, referral letters, and text reminders stay explicitly excluded in version one unless the authorized change route approves them. Any disagreement is recorded with its impact and sent to the sponsor for a dated ruling; meeting attendance or verbal enthusiasm does not count as acceptance.

The acceptance packet contains the included, excluded, assumption, and constraint lists; the ten borderline classifications; and dated approval from the sponsor, all four clinic leads, and the supplier. It also shows the clinic workstation readiness assumption tied to the March network survey and identifies who will verify it before deployment. For each of the first three addition requests, the request log records the baseline clause checked, whether the item is inside or outside scope, the priced schedule and cost options when outside, the decision owner, and the decision date. The project manager reviews new requests at each design gate and returns an initial classification within one review cycle. A request may proceed as planned work only when it matches the accepted baseline. A genuine addition proceeds only after approval and a corresponding baseline update, so the supplier does not build an unfunded feature and the clinic does not discover an omitted workflow at go live.

:::exam-lens What the July 2026 ECO tests
- Define included, excluded, assumptions, and constraints as separate testable lists.
- Test the boundary with concrete borderline items from each stakeholder group.
- Record dated acceptance from every decision right holder against one scope version.
- Manage scope continuously: classify requests against the baseline and price genuine changes.
:::
