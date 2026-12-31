---
id: pspo-l-07
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-products-4
lang: en
title: Order the Product Backlog under competing demands
summary: Compare customer benefit, risk, learning, and dependencies when choosing what comes next.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - The Product Backlog is an emergent, ordered list
  - The Product Owner is accountable for maximizing the value of the product
- url: https://www.scrum.org/pathway/product-owner-learning-path/managing-products-with-agility/product-backlog-management
  title: Product Owner Learning Path, Product Backlog Management
  checked: '2026-12-31'
  expect:
  - Product Backlog Management
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Three urgent requests and one small team
A payroll product serves 18,000 employees across several regions. A regulator has announced a reporting change effective in five months. Customers request a dashboard that compares labor costs. The team also has evidence of intermittent calculation delays near payroll close. The Product Owner cannot put everything first and needs an order that reflects product consequences rather than stakeholder volume.
:::

## Ordering is a continuing product decision

The Product Backlog is an emergent, ordered list of what is needed to improve the product. The Product Owner is accountable for effective Product Backlog management, including communicating its items and ordering them. Ordering is not a one-time vote. As the team learns about customer needs, technical risk, dependencies, and the operating context, the order may change.

The phrase “highest priority” often hides several different questions. Is an item valuable to users? Is it needed to meet a legal obligation? Does it reduce a risk that could block later work? Does it support useful learning? Is there a time-sensitive cost of delay? Does the team have enough information to make progress? The Product Owner should identify which consideration matters in a specific case rather than using one label for all of them.

In the payroll example, regulatory reporting has a real deadline. Calculation delays create operational risk at a sensitive time. The dashboard may help customers make staffing decisions, but its value is not yet demonstrated. Each item can matter for a different reason. A simple vote asking stakeholders to choose the top request may ignore legal exposure and product reliability.

## Compare consequences, not titles

A useful comparison starts with evidence and consequences. The regulatory change has a known effective date, but the team should confirm the exact reporting requirement and whether current data can support it. The calculation delay has occurred intermittently; the team should understand how often, which customers are affected, and what happens if it recurs during payroll close. The dashboard request may be important, but the team should learn whether customers need a new visualization or more reliable underlying data.

| Item | Customer or business effect | Uncertainty to reduce | Timing concern |
|---|---|---|---|
| Regulatory report | Avoid noncompliant submissions | Exact field and validation requirements | Five month effective date |
| Payroll delay investigation | Protect timely employee payment | Trigger and affected configurations | Risk rises near payroll close |
| Labor cost dashboard | Support staffing decisions | Which decisions users cannot make today | No external date established |
| Data export cleanup | Improve downstream analysis | Whether fields are inconsistent | Depends on data model changes |

This comparison is not a universal formula. A score can help reveal assumptions, but it can also imply that a legal obligation and a customer outcome are directly comparable on one scale. The Product Owner should explain how the decision was made. Stakeholders can challenge the evidence or clarify a constraint.

The team may order a thin regulatory slice first because the deadline creates a clear cost of delay. It may also prioritize reliability investigation if delay threatens payroll correctness. The Product Owner can discuss sequencing with Developers and stakeholders. Developers may find that the report depends on changes in the same data pipeline implicated by the delay. That discovery can alter the best next slice.

## Understand dependencies and option value

An item may be valuable because it reduces uncertainty or enables another item. For example, a small instrumentation change could identify which payroll configurations experience delay. That work may not deliver a visible customer feature, but it can help the team decide whether to optimize a specific query or restructure data access.

Dependencies can be technical, operational, legal, or organizational. The dashboard may depend on trustworthy labor categories. The regulatory report may require confirmation from compliance specialists. A release may depend on customer migration support. Product Backlog ordering should account for important dependencies without turning the backlog into a fixed project plan.

The Product Owner can choose an item with option value when its results make later choices clearer. A small investigation might reveal whether a large rewrite is necessary. However, “learning” should not be used to prioritize endless analysis. The item needs a decision it will inform and a practical stopping point.

Ordering can also consider the cost of delay. If a capability is tied to a regulatory date, postponement can have a different consequence than delaying a dashboard. If a reliability issue threatens a payroll run, the cost may be high even without a formal deadline. The Product Owner should not assume that a fixed date makes every related feature equally urgent. Confirm what must be ready and by when.

## Keep stakeholders informed about the order

Stakeholders may expect their request to appear first because they raised it. The Product Owner can acknowledge the need while explaining the current order. A clear answer might say: “The dashboard request is in the backlog. We are first verifying the regulatory fields and the payroll delay because missing the reporting change or delaying employee pay has a more immediate consequence. We will revisit dashboard ordering after the next inspection of those risks.”

This explanation should not promise an exact future Sprint unless evidence supports that forecast. It should make the order visible and describe what might change it. If a customer provides evidence that the dashboard is required for a contract renewal, the Product Owner can inspect whether that changes the cost of delay. If the regulator clarifies that a proposed field is optional, the team may reorder work.

A stakeholder committee can provide valuable context, but it does not own the Product Backlog by default. The Product Owner can invite input and seek alignment. Accountability remains with the Product Owner. This prevents a backlog from becoming a queue where each stakeholder adds an item without considering the product as a whole.

## Reorder when evidence changes

An order is not a guarantee that every item will be delivered in sequence. New information can change what is most valuable. Suppose the delay is traced to one customer’s unsupported export. The team may fix the defect quickly and then return to the regulatory report. Suppose the regulator extends a deadline. The Product Owner may choose to inspect the dashboard opportunity sooner. An evidence-based reorder is not indecision. It is product adaptation.

The Product Owner should also remove items that no longer serve the product. A backlog can grow into a record of every idea ever proposed. Large amounts of stale work obscure current choices. Remove or close items when the need has disappeared, a better option exists, or evidence shows that the expected benefit is unlikely. Preserve context where a decision history matters, but keep the active Product Backlog useful.

:::predict A senior customer asks that the dashboard be placed first, but the regulatory requirement has a confirmed deadline. What should the Product Owner inspect?
Inspect the customer impact, the regulatory consequence, dependencies, and evidence behind the dashboard value. Explain the current order and the conditions that could change it. Seniority alone is not evidence that the request has the highest product value.
:::

:::exam-lens Ordering requires product reasoning
The Product Owner orders the Product Backlog to maximize value. Strong answers consider outcomes, risk, dependencies, learning, and timing, then communicate the rationale. Avoid treating a stakeholder vote or numeric score as a substitute for an informed order.
:::
