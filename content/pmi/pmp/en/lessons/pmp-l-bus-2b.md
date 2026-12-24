---
id: pmp-l-bus-2b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-bus-2]
lang: en
title: "Plan and manage compliance: consequences and measurement"
summary: "Analyse consequences of noncompliance, act on needs, and measure the extent of compliance."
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
Four months before the packaging line opens, a pre audit finds three gaps. Allergen labelling artwork on one product family lacks a required warning. Night shifts for agency staff exceed working time calculations in two weeks of the roster. Traceability records exist for ingredients but break at the rework loop, so a mock recall cannot identify affected pallets. The retailer code makes the labelling gap a listing risk, labour law makes the roster a penalty risk, and food safety law makes traceability an operating prohibition. The project manager must analyse consequences per gap, decide actions proportionate to consequence, and measure compliance extent credibly before opening.
:::

## Compliance consequences and measurement

### Consequence analysis sizes each breach before acting

**Consequence analysis sizes each breach before acting**: Analysing consequences of noncompliance examines legal penalties, operating prohibition, contract remedies, revenue loss, and reputational harm per gap. The labelling gap risks retailer delisting of one family. The roster gap risks regulatory penalties and forced staffing changes. The traceability break risks the line being barred from operating until recall capability is proven, the gravest consequence despite sounding most technical. Consequence sizing orders the response: traceability fix gets design priority and overtime budget, roster gets immediate pattern revision, labelling gets artwork correction inside the approval cycle. Without consequence analysis, teams correct the easiest gap first and meet the audit with the fatal one untouched.

Judge consequence analysis by whether penalty, prohibition, contract, and revenue effects are sized per gap.

### Actions are proportionate to consequence and cause

**Actions are proportionate to consequence and cause**: Determine necessary actions per gap by cause, not by generic remediation. Artwork correction needs the approval authority and a reprint decision. Roster needs pattern redesign with the labour advisor checking calculations, not exhortation to managers. Traceability needs a rework loop recording redesign, tested by mock recall. Each action carries owner, date, and verification method.root cause discipline matters because symptoms recur when causes stay. A labelling fix that only corrects this artwork leaves the approval gate that let it through unchanged, guaranteeing the next family fails the same way. Actions verified by retest close gaps. Actions verified by assurance reopen them at audit.

Judge actions by whether cause, owner, date, and verification test are recorded per gap.

### Extent of compliance is measured, not declared

**Extent of compliance is measured, not declared**: Measuring the extent of compliance samples evidence against each requirement on a defined scale: fully compliant with evidence, compliant by design pending verification, partial with dated remediation, or noncompliant. The packaging programme measures line by line across forty two requirements, reporting counts and the weighted gaps by consequence. Mock recall becomes the traceability measure: pallets identified within the target time or not. Roster compliance measures calculated hours per worker per week from the actual roster system, not planned policy. Measurement converts board reporting from assertion to evidence, and it shows the opening decision resting on sampled proof across categories rather than on the absence of complaints.

Judge measurement by whether sampled evidence per requirement supports the extent reported.

### Residual noncompliance is governed openly until closed

**Residual noncompliance is governed openly until closed**: Some gaps cannot close before opening without destroying the project, and governance must carry them openly. The programme records residual items with interim controls: night shift agency hours capped by system alert, affected product family held from listing until artwork approval lands, rework pallets quarantined pending traceability verification. Each residual carries an expiry condition forcing closure or escalation. Open governance protects the company in enforcement settings, because demonstrable management of known gaps reads differently from concealment. It also protects the opening decision: the board knows exactly which risks it accepted, for how long, and what evidence will retire them.

Judge residual governance by whether interim controls, expiry conditions, and owners are recorded per open gap.


## Proving adherence through audit evidence

Respond to the packaging line pre audit gaps with consequence analysis, corrective actions, and measured compliance extent.

1. Size consequences per gap across penalties, prohibition, contract, and revenue, and order the response.
2. Assign cause based actions with owners, dates, and verification tests including mock recall.
3. Measure compliance extent requirement by requirement from sampled evidence, weighted by consequence.
4. Place residual gaps under interim controls with expiry conditions and escalation triggers.
5. Report the measured position to the opening board with evidence sources stated.
6. Close and retest each gap, updating the register until residual items reach zero or accepted expiry.

```text
compliance measurement (extract, pre opening)
requirements sampled: 42, fully evidenced 35, partial with dates 5, noncompliant 2
traceability: mock recall 6 hours to identify pallets, target 2, line held from operation
labelling: 1 family artwork pending approval, family held from listing
roster: 2 weeks breach calculated, pattern revised, system alert live
residuals: 3 items under interim controls with expiry dates
```

The measurement replaces opening confidence with sampled extent. Mock recall timing makes traceability an evidence verdict rather than a design intention, and the line held decision follows the consequence analysis honestly. Interim controls keep residual risk governed and dated instead of forgotten. The board opens with eyes open: thirty five requirements evidenced, seven items managed by consequence weighted plan, zero items hidden.

| Gap | Consequence | Interim control |
|---|---|---|
| Traceability break | Operation prohibited | Line held, rework quarantined |
| Allergen artwork | Listing loss | Family held from launch |
| Roster hours | Statutory penalty | Pattern revised, system alert |

## Watch for these delivery traps

- **Easiest fix first.** Closing trivial gaps while fatal ones age guarantees audit posture failure.
- **Assurance as verification.** Retesting nothing and believing plans reopens gaps at enforcement.
- **Extent by declaration.** Board percentages without sampled evidence mislead opening decisions.
- **Concealed residuals.** Known gaps hidden from governance become culpability when discovered.
- **Symptom fixes only.** Unchanged approval gates reproduce the same breach next product.

:::predict An external auditor requests proof that every release in the past quarter passed accessibility and data-retention checks. Your team says "we always run those," but keeps no records. What is the compliance risk?
Unverifiable compliance counts as non-compliance during formal audits. Automate lightweight evidence capture (test reports, sign-off timestamps, approval logs, carbon/energy metrics where required) as part of every release workflow so proof stays continuously audit-ready.
:::

:::warning Measure compliance trends, not only binary pass/fail
Tracking repeat near-misses, remediation cycle times, and waived controls reveals systemic process gaps early before a minor oversight escalates into regulatory penalties or reputational damage.
:::

### Building continuous audit readiness

Prepare for external audits continuously instead of scrambling during the final week before launch. Embed compliance verification directly into CI/CD checks, supplier onboarding packets, and milestone acceptance checklists. When an exception or temporary waiver is granted, record the approving authority, compensating control, and firm expiration date so remediation never stalls silently after go-live.


:::exam-lens What the July 2026 ECO tests
- Size consequences per breach across penalty, prohibition, contract, and revenue.
- Action causes with owners, dates, and verification tests per gap.
- Measure compliance extent from sampled evidence, requirement by requirement.
- Govern residuals openly with interim controls and expiry conditions.
:::


### Opening decision: make evidence and authority visible

The opening board should receive a dated compliance status with one row per requirement and a separate row for each evidence sample. For the illustrative 42-item register, 35 items have evidence, five have dated remediation, and two are currently noncompliant. Those counts describe status only. They are not a pass percentage unless the organization has defined a meaningful denominator and treatment for partial status. The mock recall result is six hours against an illustrative two-hour target. The test record should identify the lot, start and stop times, records reviewed, pallets located, gaps, observer, and retest result. Until the responsible authority accepts the result against the actual requirement, the project must not call the requirement compliant.

The board decision paper separates legal or regulatory determinations from project controls. A project manager can recommend holding a product family, assigning a corrective action, or requesting a decision from the authorized role. The manager should not claim that a line is legally prohibited from operating unless the competent authority or verified source establishes that conclusion. Where the source or applicability is still being confirmed, label the status unresolved and keep the affected activity under a conservative hold approved by the organization. Record the decision maker, basis, conditions, and expiry or review date.

For each partial item, the owner presents the root cause, containment, corrective action, evidence required to close, and date for retest. The quality lead verifies the closure evidence independently of the person who performed the correction where the project’s controls require separation. The board tracks days open, overdue items, repeat findings, and retest pass rate. These operational measures show whether remediation is progressing. They do not substitute for a competent compliance determination.

The counts, six-hour recall result, two-hour target, listing risk, and operating consequences in this example are illustrative. They are not confirmed legal, regulatory, retailer, or PMI thresholds. Confirm the applicable requirements and decision authority before using them on a real opening decision.

## Source note

PMI’s [PMP exam update page](https://www.pmi.org/certifications/project-management-pmp/new-exam) provides exam-version context. The measurements and thresholds are assumptions for the exercise. Establish actual compliance status and consequences using current authoritative sources and the organization’s authorized specialist review.
