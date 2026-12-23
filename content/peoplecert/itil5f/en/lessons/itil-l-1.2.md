---
id: itil-l-1.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.2]
lang: en
title: "Experience, strategy, and transformation terms"
summary: "Explain experience, strategy, and transformation and how each term changes a management decision."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Programme Board Governance Case
A digital workplace programme board reviews a freshly launched employee portal. System uptime is 99.9%, yet training attendance dropped and two finance departments quietly kept their old spreadsheets because month-end submissions felt slower and less clear. Around the table, one executive calls any software upgrade a "transformation", another treats the annual budget sheet as a "strategy", and support points to user frustration. Before approving phase-two funding, the board needs crisp operational definitions that actually govern funding and retirement decisions.
:::

## Defining experience, strategy, and transformation by observable tests

In ITIL Foundation (Version 5), vocabulary matters only when it changes how leaders evaluate evidence and commit resources. Each of these three terms carries a concrete governance test:

| Governance term | Operational definition | Concrete proof test | Weak imitation to reject |
|---|---|---|---|
| **Experience** | How a consumer perceives and judges an offering while performing real tasks | Completed tasks without shadow workarounds, clarity of guidance, trust during failure recovery | Technical uptime or page-load milliseconds alone |
| **Strategy** | A deliberate set of choices directing finite resources toward defined outcomes over a stated period | Named priority outcome, funding shift, AND explicit **exclusions** (what will not be pursued) | An annual budget spreadsheet or wish list that approves every request |
| **Transformation** | A sustained shift in how value is created and delivered across structure, skills, technology, partners, and measures together | Months of changed daily behaviour, retired legacy workarounds, and stable improved outcomes | Swapping one tool on launch day while old habits, incentives, and metrics stay untouched |

## Experience is judged at the point of use

Technical availability and fast server response matter, yet they do not equal a good experience. A portal that loads in 200 milliseconds with confusing field labels and silent error states still produces a poor experience under month-end deadline pressure. Conversely, a workflow that takes a moment longer can still earn strong user confidence when status updates are clear and support is reachable.

Read **workarounds** as objective experience evidence. When staff maintain parallel spreadsheets beside an official system, they are reporting that the official path costs them time, clarity, or confidence. Treating workarounds as user stubbornness blinds leadership to genuine design and support gaps.

## Strategy requires explicit trade-offs and exclusions

A budget enables a strategy, but a budget alone is not a strategy. A real strategy states:
1. **The chosen outcome** over a defined timeframe.
2. **The funded priorities** that receive scarce staff and supplier capacity.
3. **The deliberate exclusions**: what the organization chooses to defer, defund, or retire when goals compete.

Test any proposed strategy document by asking what stops. If nothing was excluded or reprioritized, the paper is an activity catalogue rather than a strategic choice.

## Transformation changes the operating pattern, not just the software

Replacing a legacy portal with a newer SaaS tool while keeping identical approval chains, team silos, and activity-only metrics is a **technical upgrade**, not a **transformation**. True transformation alters roles, skills, workflows, partner rules, and performance measures together so old habits cannot rebuild the old bottleneck inside new software.

```text
Board decision record (Q2 workplace review):
- Experience evidence:  2 departments still run parallel month-end spreadsheets despite 99.9% uptime
- Strategy outcome:     One trusted portal path for month-end closing within 2 quarters
- Funded priority:      Guided task validation + live month-end support rota
- Explicit exclusion:   Custom departmental starter portals deferred until core path is trusted
- Transformation proof: Parallel spreadsheets retired and zero month-end abandonment for 3 consecutive cycles
```

:::predict Predict before checking: an organization replaces its old ITSM ticketing tool with a modern cloud platform in six weeks, keeping the exact same approval bottlenecks, departmental handoffs, and ticket-volume KPIs. The programme sponsor announces "digital transformation complete" on go-live day. Does this meet the ITIL definition of transformation?
**No.** Replacing a tool without changing operating structure, skills, workflows, incentives, and measures is a technology change or upgrade. Transformation is proven only when the underlying pattern of value creation shifts and holds over time.
:::

:::warning Common boardroom traps with these three terms
- **Equating technical uptime with experience**: availability measures system output, while experience captures real-world task confidence, clarity, and recovery.
- **Confusing a budget list with strategy**: funding without explicit priority and exclusion leaves competing teams fighting over the same scarce staff.
- **Declaring transformation on launch day**: go-live proves delivery of a change; sustained behaviour shift and retired workarounds prove transformation.
- **Dismissing shadow spreadsheets**: unofficial workarounds are high-signal evidence that the official experience is failing under pressure.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-1.2 checkpoints
- Test every **experience** claim against real task completion, user judgement, and presence or absence of workarounds.
- Recognize **strategy** by explicit priority, resource direction, and **deliberate exclusion** of competing requests.
- Distinguish a one-off tool replacement from **transformation**, which shifts structure, skills, technology, partners, and measures sustainably over time.
:::
