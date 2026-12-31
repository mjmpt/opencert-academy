---
id: focp-l-1.3
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-1.3]
lang: en
title: "Who actually does the work: core and allied FinOps personas"
summary: "Maps the six core personas and the allied disciplines that coordinate with a FinOps practice, and shows how to route a request to the right owner."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/personas/
    title: "FinOps Personas (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "personas represent broad stakeholder groups that must collaborate, not individual people"
      - "bridge business, engineering, and finance teams by applying a working knowledge of the finops framework"
      - "there are personas who will always be involved in the practice of finops"
      - "these allied personas work within traditional or emerging disciplines"
  - url: https://www.finops.org/framework/capabilities/intersecting-disciplines/
    title: "Intersecting Disciplines (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "not every organization will have all, or any, of these other disciplines"
      - "it asset management (itam) or software asset management (sam) teams"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Three requests in one week at Cedar Valley Health

Cedar Valley Health runs three hospitals and a shared technology group. On Monday the security team asks why its endpoint tooling is charged to the platform budget. On Wednesday the sustainability lead asks for energy data per clinical workload for a board report. On Friday procurement forwards a software contract with 400 unused seats out of 900 and asks who should decide whether to renew. All three requests arrive at the FinOps practitioner, and none of them is really a cost question. Each one belongs to a different persona, and the practitioner's job is to know which.

:::

## Personas are stakeholder groups, not job titles

The framework is explicit that personas represent broad stakeholder groups that must collaborate, not individual people. In a large organization one persona may cover dozens of people with different titles. In very small organizations, a single person may perform the duties of multiple FinOps personas. The persona is a role in the practice, and the same human can hold two of them at once.

That distinction keeps you out of a common trap. If you read the persona list as an org chart, you will look for a "procurement department" in a company where the finance director signs every contract, and you will conclude the framework does not apply. The correct reading is that the work still has to happen. Someone has to negotiate the contract, someone has to reconcile the invoice, and someone has to decide whether the workload is worth running.

There are personas who will always be involved in the practice of FinOps. The framework calls these core personas, and it says they provide the organizational disciplines needed to use technology effectively. Each one has a perspective, challenges, and metrics that differ from the others. That difference is the reason the practice needs all of them at the table.

## The six core personas and the question each brings

| Persona | Question they bring to a cost review | What they are accountable for |
|---|---|---|
| FinOps practitioner | How do we make this decision repeatable and evidence-based | The practice itself: framework knowledge, analysis, culture, and enablement |
| Engineering | Which resource should change, and what does the change cost in reliability | Architecture and design, infrastructure management, resource optimization |
| Finance | Is this spend forecast, budgeted, and accounted for correctly | Financial policy, budgeting and forecasting support, cost allocation analysis, invoice reconciliation |
| Product | Is this spend producing value for the product and its users | Product requirements, prioritization, and the value proposition of technology decisions |
| Procurement | What are we committed to, and what are our options at renewal | Vendor risk, contract management and negotiation, vendor selection, license monitoring |
| Leadership | What are we choosing not to fund, and who is accountable | Business and technology objectives, prioritization authority, alignment, compliance |

Read the rows in order and the shape of a working practice appears. Engineering changes the resource. Finance explains what the change does to the forecast and the accounts. Product decides whether the workload deserves the spend. Procurement controls the contract that governs the price. Leadership sets the objective the whole argument serves. The practitioner keeps the evidence moving between them.

The practitioner row deserves a second look, because the exam returns to it. The Foundation describes the FinOps practitioner as the persona who bridges business, engineering, and finance teams by applying a working knowledge of the FinOps framework in order to establish a FinOps culture and enable evidence-based decisions that maximize the business value of technology. Responsibilities listed include broad technical proficiency, analytical skills, cost management and optimization, collaboration and communication, problem solving, change management, and team leadership. Note what is absent: the practitioner is not listed as the person who approves spending. The role is enablement and evidence.

## Allied personas and where their work intersects

Organizations may also have roles that are not directly involved in the practice of FinOps. These allied personas work within traditional or emerging disciplines, including sustainability, IT asset management, IT financial management, security, and IT service management, and they may need to coordinate with FinOps practitioners. Their roles align with the intersecting disciplines capability, which outlines where their activities meet the practice.

The framework names five allied groups on the persona page:

- **IT asset management (ITAM).** Collaborates with FinOps, finance, and procurement to achieve efficiency, transparency, and value in managing IT assets. Brings asset discovery and inventory, license management, and cost analysis.
- **IT financial management (ITFM).** When it operates separately from finance, it collects, categorizes, and reports IT spending so that spending is recorded, aligned to business priorities, and mapped to measurable value. Brings cost accounting, financial analysis, and investment prioritization.
- **IT service management (ITSM and ITIL).** Collaborates to standardize and streamline IT service operations while balancing service levels against cost management priorities. Brings service design, service level monitoring, and change management.
- **Security.** Collaborates to improve transparency of usage in operational and security domains, optimize security spending, and strengthen financial governance. Brings monitoring, anomaly response, and policy compliance.
- **Sustainability.** Collaborates to make technology use well understood so the organization can optimize for environmental impact and drive accountability. Brings waste reduction, efficiency analysis, and policy compliance.

The intersecting disciplines capability adds an important caveat: not every organization will have all, or any, of these other disciplines. In some organizations the FinOps team performs software asset management functions itself, and there may be no ITFM team outside finance. The capability exists to prepare a FinOps team to coordinate, cooperate, and collaborate with other technology and IT management disciplines where they are in place, not to force the organization to create them.

## Routing three requests at Cedar Valley

Here is how the week's three requests resolve once you name the persona and the discipline involved. Each row shows the request, the primary owner, and the supporting role the practitioner plays.

```text
request                                     primary persona      support from FinOps
400 unused SaaS seats in a 900 seat renewal procurement, product usage evidence and cost per active user
security tooling charged to platform budget  security, finance  allocation of the charge to the correct owner
energy data per clinical workload           sustainability      workload telemetry and unit metrics
```

The seat question is a procurement and product decision, informed by usage data the practitioner can supply. The security charge is an allocation problem that security and finance settle together once the tooling is tagged. The energy question needs the same workload telemetry that allocation uses, which is why sustainability and FinOps share data rather than build separate pipelines.

:::exam-lens Core and allied, and who is missing from the answer

The objective tests whether you can distinguish core personas from allied personas and describe what each contributes. Expect questions that present a situation and ask who should be involved. The most common error is answering "the FinOps team" for every request. The framework's position is that FinOps is not done by a single person or team, and the practitioner enables rather than approves. A second error is classifying an allied persona as core. Sustainability, security, ITAM, ITFM, and ITSM coordinate with the practice; they are not listed among the core six. A third error is assuming every organization has all of these teams. The capability page states the opposite, and a correct answer may describe the FinOps team absorbing an absent discipline.

:::

:::predict A hospital wants to know the carbon cost of a radiology imaging pipeline before it moves the pipeline to a new region. Which personas should be at the table, and who owns the decision?

Sustainability brings the environmental objective and the reporting requirement. Engineering owns the architecture decision and the workload telemetry that shows energy use per job. Finance confirms how the move changes the forecast and any carbon cost treatment. The FinOps practitioner supplies the normalized usage data and keeps the analysis consistent with the cost view. Sustainability does not own the migration decision, and engineering does not own the environmental target; the decision needs both, plus the practitioner's evidence.

:::

:::warning Treating a persona as a person, or a person as a persona

Two failures cause most persona confusion in practice. The first is asking "who is our finance persona" and writing one name into a template, which turns a stakeholder group into a single bottleneck. The second is assuming that a person who holds two roles must choose one. A small organization may have a finance director who also performs procurement and ITFM work, and the framework expects that. When you map personas, record the group and the work, then record which people currently cover it. If one name appears against four personas, you have found a concentration of risk, not a tidy org chart.

:::

## Back to Cedar Valley

By the following Monday, the three requests have three different owners and one shared data source. Procurement has the usage evidence for the seat renewal. Security and finance have agreed which cost center carries the tooling. Sustainability has the workload telemetry it needs, taken from the same dataset that feeds allocation.

The practitioner did not answer any of the three questions alone. That is the point of the objective. Knowing which persona owns a decision, and which allied discipline has to be consulted before it is made, is what turns a cost request into a decision that sticks.
