---
id: itil-l-4.5
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.5]
lang: en
title: "Management practices and practice guides"
summary: "Explain management practices, practice guides, and adopting them locally."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["management practices", "official practice guides support consistent"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The guiding principles that inform practical decision-making", "The practices that enable digital product and service delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Multi-Depot Operations Standardization
A national facilities organization handles outages, root-cause investigations, and maintenance changes through unwritten tribal habits passed down by senior depot coordinators. When one veteran coordinator retires, response quality drops sharply, new hires invent conflicting ticket steps, and compliance auditors find zero consistent evidence across depots. Moving from fragile personal habit to dependable organizational capability requires adopting **ITIL Management Practices** using **official Practice Guides**, tailored sensibly to local reality.
:::

## What a Management Practice actually is

A **Management Practice** is a set of organizational resources (trained people, defined processes/procedures, tools, information, partner rules, and outcome measures) designed for performing recurring work and achieving a specific objective consistently.

Because a practice spans all four dimensions rather than being just a flowchart PDF:
- **Incident Management** reliably restores normal service operation quickly.
- **Problem Management** reduces the likelihood and impact of recurring incidents by identifying root causes and managing workarounds/known errors.
- **Change Enablement** maximizes successful service changes while controlling risk.
- **Service Level Management**, **Supplier Management**, and **Continual Improvement** each own distinct recurring outcomes across the Value System.

When an organization relies solely on undocumented individual heroes, capability walks out the door whenever one employee changes jobs.

## Using Practice Guides wisely: adapt, do not copy blindly

Official **ITIL Practice Guides** document each practice's purpose, key concepts, roles, workflows, success factors, metrics, and relationships to other practices. Effective adoption sits right in the middle between two common extremes:

| Adoption posture | What teams do | Predictable failure |
|---|---|---|
| **Pure local reinvention** | Ignore proven guides and invent ad-hoc habits depot by depot | Inconsistent quality, slow onboarding, repeated avoidable mistakes |
| **Rigid copy-paste adoption** | Copy every role, board, and document from 30 guides into a small team at once | Heavy paperwork bureaucracy ("shelfware") that frontline staff abandon |
| **Pain-led guided adaptation (Best)** | Start with the 2 or 3 practices hurting outcomes most today, tailor official guide structures into lean local procedures, name practice owners, and measure outcomes | Fast credibility, shared vocabulary, and sustainable audit evidence |

## Wiring practices into Value Chain flow

Practices are not standalone silos; they operate *inside* **Value Chain** activities, steered by **Guiding Principles** and bounded by **Governance**. One end-to-end user incident value stream routinely invokes **Service Desk**, **Incident Management**, **Problem Management**, **Change Enablement**, and **Knowledge Management** in sequence.

Mapping exactly where each practice plugs into the value stream closes two chronic gaps:
1. Eliminates **duplicate local procedures** written independently by two teams for the same handoff.
2. Closes **orphan recurring work** that busy staff previously absorbed informally without an owner or measure.

```text
Facilities phased practice adoption plan:
- Wave 1 (pain-led): Incident Management, Problem Management, Change Enablement
- Ownership:         One named Practice Owner per practice linked to official Practice Guides
- Local procedure:   Concise 1-page depot steps + mandatory ticket evidence fields
- Outcome metrics:   Service restoration time | Repeat-incident removal | Change success rate
- Review cadence:    Monthly outcome review refining local procedures where depot reality shifts
```

:::predict Predict before checking: a mid-sized company buys access to all 34 ITIL Practice Guides and mandates rolling out every single practice simultaneously in a 90-day "complete adoption" push, judging success by whether every team has a signed procedure manual in SharePoint. Name two reasons this rollout will fail.
**1. Completeness-led big-bang adoption creates paperwork overload** instead of sequencing from the highest-pain operational problems. **2. Measuring document possession ("shelfware") proves nothing**; genuine practice adoption is proven only by improved operational outcomes (faster restoration, fewer repeat incidents, higher change success).
:::

:::warning Practice-adoption anti-patterns
- **Mistaking tribal heroics for a practice**: unwritten personal craft is fragile and disappears on staff turnover.
- **Adopting every practice at once**: start where operational pain is highest, prove measurable value, then expand.
- **Copying guides verbatim without local tailoring**: keep required controls and strip steps that add zero value in your context.
- **Judging adoption by document count**: outcomes and audit-ready operational records prove a practice is alive, not untouched binders.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-4.5 checkpoints
- Define a **Management Practice** as a complete set of organizational resources (people, procedures, tools, partners, measures) built to achieve a specific recurring outcome.
- Prefer **pain-led, phased adoption** using **official Practice Guides** tailored into lean local procedures with named **Practice Owners** and **outcome measures**.
- Understand how multiple practices collaborate across **Value Chain** activities to eliminate duplicate procedures and unowned recurring tasks.
:::
