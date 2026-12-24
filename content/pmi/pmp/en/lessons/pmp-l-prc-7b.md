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

:::brief Project scenario
One year after the dashboard relaunch, the quality lead reviews the cost ledger. Prevention reviews and appraisal testing cost 50000 annually. Internal failures caught before release cost 45000 in rework. External failures reaching hospitals cost 60000 in support, credits, and one contract penalty. A regulator audit also finds calibration records complete but change history filed in email threads rather than the controlled system. The lead must manage cost of quality as an optimisation problem, close the compliance filing gap, and turn quality reviews into improvement that reduces total cost rather than adding process weight.
:::

## Cost of quality, compliance and improvement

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


## Weighing prevention against failure costs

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

## Where project plans break down

- **Debating quality without the ledger.** Anecdotes protect favourite activities while the dominant cost hides.
- **More prevention everywhere.** Spend beyond marginal benefit raises total cost while feeling virtuous.
- **Compliance by email.** Correct substance in uncontrolled places still fails audit reliance.
- **Reviews that file findings.** Unconverted review output is improvement theatre with minutes attached.
- **Ignoring waste costs.** Rework hours and repeat runs belong in quality economics.

:::predict Finance questions why the project budgets extra time for automated testing, peer review, and AI bias checks before launch. How does Cost of Quality (COQ) justify it?
Prevention and appraisal costs (cost of conformance) are far lower than internal and external **failure costs** (rework, production outages, regulatory fines, customer churn, and reputational damage) incurred when defects escape.
:::

:::warning Verify compliance alongside product defects
A deliverable can pass every functional test yet fail accessibility, privacy, or sustainability standards. Include compliance criteria explicitly in quality checklists and audits.
:::

### Balancing prevention budgets with risk exposure

Match quality investment proportionally to the cost of failure. A patient-safety device or regulated financial ledger demands rigorous verification, traceability, and independent audits, whereas a disposable internal prototype can favor lighter exploratory checks without compromising core security or privacy boundaries.

### Close the audit gap and test the quality investment

The quality lead owns the cost ledger and the corrective-action record. The release manager owns the new controlled-system filing check, and the calibration-record custodian owns moving the email-thread history into that system. Before the next release gate, the custodian must link each change-history entry to its calibration record, while access control prevents untracked edits. The auditor should be able to select a sample from the controlled location and follow it without asking a team member to export email. This closes the evidence-system defect rather than merely restating that the calibration records themselves were complete.

The ledger is the baseline for the prevention decision: 20,000 prevention plus 30,000 appraisal, 45,000 internal failure, and 60,000 external failure, for 155,000 total annual cost. The lead may move 15,000 into design review and automated reconstruction checks, but should not claim a saving before observing results. The automation owner records which dashboard releases receive the checks; the quality lead records escaped defects, rework, hospital support and credits, and repeat-run waste against the same category definitions. At the next quarterly review, compare the four categories with this baseline and check whether the combined internal and external failure cost fell by more than the added 15,000. If the measured reduction does not exceed the spend, revise the intervention instead of preserving it because it was approved. Record review findings as actions with an owner, due date, target category, and next measurement date. The closeout evidence is therefore a controlled audit trail, the released checks, and a comparable ledger, not a generic statement that quality improved.

:::exam-lens What the July 2026 ECO tests
- Total all four cost of quality categories and optimise at the margin.
- Include waste, rework, and clinician time in quality cost, with sustainability effects stated.
- Hold compliance evidence in controlled systems sampled directly by auditors.
- Convert review findings into owned improvements targeting named cost categories, then remeasure.
:::
