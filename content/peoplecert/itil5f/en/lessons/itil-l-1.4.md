---
id: itil-l-1.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.4]
lang: en
title: "Value and value co-creation"
summary: "Explain value, its components, and how provider and consumer create value together."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Monthly Reporting Review
An analytics team delivered a financial reporting dashboard matching every line of the original specification. Three months later, department managers still export raw figures into private spreadsheets, hand-adjust totals, and email conflicting numbers to the finance director hours past the deadline. The build passed every technical test, yet the organization receives almost no value. Your job is to diagnose why specification compliance failed to produce value and how both provider and consumer co-create or erode value during live use.
:::

## Value weighs perceived benefit against cost and risk

In ITIL Foundation (Version 5), **value** is the perceived benefit, usefulness, and importance of something, judged continuously against **cost**, **risk**, **experience**, and **sustainability**. Value is never proven by a single technical output or license price:

| Value component | Provider contribution | Consumer contribution | What destroys value |
|---|---|---|---|
| **Benefit (Outcome)** | Reliable capabilities, accurate calculations, clear guidance | Applying the dashboard directly to timely board decisions | Correct software that still leaves the board pack late and distrusted |
| **Cost** | Build, licensing, hosting, and ongoing support capacity | Staff time learning, entering inputs, and maintaining habits | Cheap licenses offset by 25 hours/month of hidden manual spreadsheet reconciliation |
| **Risk** | Defect control, security, data availability, change notices | Timely source data submission, agreed sign-off checks, honest defect reports | Late or unverified inputs creating conflicting financial totals at board level |

## Value is co-created during active use, not delivered one-way

Organizations once spoke of IT "delivering value" as if a provider shipped a finished box across a counter. Modern service management recognizes **value co-creation**: value emerges only when the **provider** and **consumer** both fulfill their roles during real service use.

- The **provider** supplies dependable platform capabilities, transparent calculation rules, and responsive support.
- The **consumer** supplies clean, on-time input data, follows agreed operational procedures, and reports discrepancies instead of silently working around them.

If the analytics team ships a flawless dashboard while regional managers submit late journal entries and refuse to reconcile definitions, value collapses. Equally, if managers submit pristine data on time while opaque dashboard formulas force manual double-checking, value collapses. Both sides participate in the outcome.

## Value expires over time and is not proven by login counts

Two measurement errors repeatedly distort value reviews:

1. **Treating launch-day business cases as permanent facts**: user needs evolve, regulatory rules change, and reliability drifts. Value must be re-tested periodically against current outcomes, costs, and risks rather than assumed from a two-year-old approval slide.
2. **Equating high login volume with strong value**: mandatory corporate tools produce high traffic even when users distrust them. A rising login count paired with parallel private spreadsheets signals **captive usage**, not healthy value creation.

```text
Reporting value diagnostic (shared provider + consumer record):
- Target outcome:       One trusted monthly board pack delivered on schedule
- Provider actions:     Publish formula lineage, fix export rounding, staff close-week support
- Consumer actions:     Enforce T-2 input cutoff, retire private adjustment spreadsheets
- Proof of value:       Zero conflicting totals and zero parallel spreadsheet packs for 2 cycles
```

:::predict Predict before checking: a new expense tool shows 98% employee login adoption and reduced software license spend by 15%, yet finance clerks now spend 40 extra hours every month fixing misclassified receipts because employees find the category screens confusing. Has total value clearly increased?
**No.** Lower license cost and mandatory login adoption are only partial metrics. Once you weigh the consumer's hidden manual rework cost, delayed approvals, and poor experience against the license saving, net value has likely fallen until both guidance and consumer practice improve.
:::

:::warning Common value-assessment anti-patterns
- **Confusing specification compliance with value**: delivering every requested feature on time creates zero value if consumers still cannot trust the outcome.
- **Assigning 100% of responsibility to the provider**: ignoring consumer input quality, deadlines, and usage habits breaks co-creation.
- **Hiding consumer labor costs**: manual spreadsheet fixes are real organizational costs even when they do not appear on the IT invoice.
- **Celebrating mandatory usage metrics**: pair usage counts with outcome timeliness, error rates, and workaround elimination.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-1.4 checkpoints
- Evaluate **value** by balancing perceived **benefit/outcome** against **cost**, **risk**, and **experience** on both provider and consumer sides.
- Identify **value co-creation** explicitly: look for active contributions required from both provider and consumer during live use.
- Reject answers that treat launch-day technical delivery or raw login counts as standalone proof of ongoing value.
:::
