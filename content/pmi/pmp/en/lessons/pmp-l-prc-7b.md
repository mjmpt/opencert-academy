---
id: pmp-l-prc-7b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-7]
lang: en
title: "Plan and optimise quality: cost, compliance, and improvement"
summary: "Manage cost of quality, ensure regulatory compliance, and drive continuous improvement from reviews."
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

One year after the dashboard relaunch, the quality lead reviews the cost ledger. Prevention reviews and appraisal testing cost 50000 annually. Internal failures caught before release cost 45000 in rework. External failures reaching hospitals cost 60000 in support, credits, and one contract penalty. A regulator audit also finds calibration records complete but change history filed in email threads rather than the controlled system. The lead must manage cost of quality as an optimisation problem, close the compliance filing gap, and turn quality reviews into improvement that reduces total cost rather than adding process weight.

## What you need to know

### Cost of quality makes optimisation a numbers problem

**Cost of quality makes optimisation a numbers problem**: Cost of quality totals prevention, appraisal, internal failure, and external failure costs so quality spending can be optimised rather than argued about. The dashboard ledger reads prevention 20000, appraisal 30000, internal failure 45000, external failure 60000, totalling 155000 annually. External failure dominates, which signals underinvestment in prevention and appraisal despite their visible cost. Shifting 15000 into design reviews and automated reconstruction testing plausibly cuts internal and external failure by more than the shift costs. The optimisation rule is marginal: spend the next unit where it reduces total cost most, and stop when further prevention costs exceed the failure it removes. Without the ledger, quality debates trade anecdotes while the expensive category hides.

Judge cost of quality by whether all four categories are totalled and the next spend follows marginal reduction.

### Sustainability enters the quality cost picture

**Sustainability enters the quality cost picture**: Quality cost includes waste and rework consequences beyond invoices. Rejected releases burn hospital clinician time, repeat instrument runs consume reagents, and emergency patch cycles carry incident risk. The dashboard quality reviews therefore record sustainability effects alongside money: avoided repeat runs, energy from rebuild cycles prevented, and clinician hours returned. These entries strengthen prevention cases that pure licence costs understate, because a design review preventing one hospital rejection saves clinician hours across nine sites. Sustainability also shapes tool choices, favouring automated checks that run cheaply over manual cycles that burn scarce specialist time repeatedly. Optimised quality protects patients, budgets, and staff capacity together.

Judge sustainability integration by whether avoided waste and hours appear beside money in the quality ledger.

### Regulatory compliance needs controlled evidence, not email

**Regulatory compliance needs controlled evidence, not email**: Compliance fails quietly when evidence lives in uncontrolled places. Calibration records were complete in substance, yet change history sat in email threads the auditor could not rely on as controlled records. The corrective pattern is systemic: define the controlled location per record type, migrate the thread based history, restrict edit rights, and add a filing check to the release gate. Compliance reviews then sample the controlled system directly. This is not bureaucracy for its own sake. In a regulated domain the record is part of the product, because hospitals and regulators act on the history as much as on the current reading. Filing discipline at release prevents audit findings that no amount of correct engineering can offset.

Judge compliance by whether an auditor can sample controlled records directly without asking for email exports.

### Continuous improvement comes from review evidence

**Continuous improvement comes from review evidence**: Ongoing quality reviews generate improvement when findings convert into owned changes with expected cost effects. The dashboard reviews produce three improvements: automated flag convention checks in the build pipeline, a calibration filing check at the release gate, and turnaround staffing guidance from control chart evidence. Each improvement states the failure category it attacks and the ledger line it should reduce next year. Improvement discipline also retires tools that stop earning their cost. Reviewing the quality system itself, annually, keeps processes proportionate as failure patterns shift. Quality optimisation is therefore a loop: measure cost, improve the process causing the dominant cost, remeasure.

Judge improvement by whether review findings become owned changes targeting a named cost category.

Verification needs a fresh observation, not a memory of the action just taken. Reopen the record for the cost of quality ledger and improvement actions and compare the before value, the decision made, and the after value in the same fields. Check persistence as well as the immediate result: an agreement stored in the wrong place, a revised date that never reached the shared schedule, or a stakeholder note filed under the wrong group will pass a quick glance and fail at the next review. Look sideways at neighbours too. If a plan changed, confirm the related register, backlog, or communication list still points at the current version. Record the exact source consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to reconstruct the reasoning. That habit turns a plausible answer into evidence, and evidence is what scenario options reward when two choices sound helpful but only one matches the stated goal, constraint, and moment in the project life cycle.

## How it works in practice

Optimise dashboard quality cost, close the compliance filing gap, and convert reviews into improvement actions.

1. Total cost of quality by category and identify the dominant failure cost driving the total.
2. Shift spend toward prevention and appraisal where marginal failure reduction exceeds the added cost.
3. Add rework waste, repeat runs, and clinician hours to the quality ledger beside money costs.
4. Move change history into the controlled system with edit rights and a release gate filing check.
5. Convert review findings into owned improvements, each targeting a named cost category.
6. Remeasure the ledger next quarter and retire quality activities that no longer pay for themselves.

```text
cost of quality ledger (extract, annual)
prevention 20000, appraisal 30000, internal failure 45000, external failure 60000
total 155000, external failure is 39 percent of total
decision: add 15000 prevention, automated flag and reconstruction checks
sustainability: avoided repeat runs and clinician hours logged per release
compliance: change history migrated, gate filing check live
```

The ledger makes the optimisation argument arithmetic instead of rhetorical. External failure at sixty thousand against fifty thousand of prevention and appraisal proves the current balance buys failure expensively. The fifteen thousand shift is justified by the category it attacks, and next quarter remeasurement will test the claim. Migrating change history closes the audit finding at its systemic root rather than by apologising for email filing.

| Category | Cost | Optimisation signal |
|---|---|---|
| Prevention plus appraisal | 50000 | Underfunded vs failure |
| Internal failure | 45000 | Rework still high |
| External failure | 60000 | Dominant, attack first |

## Common pitfalls

- **Debating quality without the ledger.** Anecdotes protect favourite activities while the dominant cost hides.
- **More prevention everywhere.** Spend beyond marginal benefit raises total cost while feeling virtuous.
- **Compliance by email.** Correct substance in uncontrolled places still fails audit reliance.
- **Reviews that file findings.** Unconverted review output is improvement theatre with minutes attached.
- **Ignoring waste costs.** Rework hours and repeat runs belong in quality economics.

## Exam focus

- Total all four cost of quality categories and optimise at the margin.
- Include waste, rework, and clinician time in quality cost, with sustainability effects stated.
- Hold compliance evidence in controlled systems sampled directly by auditors.
- Convert review findings into owned improvements targeting named cost categories, then remeasure.

## Summary

- Cost of quality makes optimisation a numbers problem: keep the named owner, the current evidence, and the next review point together in one record.
- Sustainability enters the quality cost picture: keep the named owner, the current evidence, and the next review point together in one record.
- Regulatory compliance needs controlled evidence, not email: keep the named owner, the current evidence, and the next review point together in one record.
- Continuous improvement comes from review evidence: keep the named owner, the current evidence, and the next review point together in one record.
- Work the cost of quality ledger and improvement actions in a fixed order: observe, decide with the right people, record, then verify with a fresh read.
- Choose the option that protects the project objective and the people who must use the result, not the option that merely looks active.
