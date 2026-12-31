---
id: pspo-l-05
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-products-3
lang: en
title: Measure value through customer outcomes
summary: Distinguish product output from a change that benefits customers and the business.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - The Product Owner is accountable for maximizing the value of the product
  - An Increment is a concrete stepping stone toward the Product Goal
- url: https://www.scrum.org/pathway/product-owner-learning-path/managing-products-with-agility/product-value
  title: Product Owner Learning Path, Product Value
  checked: '2026-12-31'
  expect:
  - Product Value
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief More exports, same reconciliation workload
A billing product team ships a new invoice export and reports a 35 percent increase in files downloaded. Accounting teams still spend several hours each week correcting mismatches between invoices and purchase orders. The Product Owner must decide whether to promote the export, investigate the reconciliation problem, or order another backlog item.
:::

## Treat value as a product question

Value is contextual. A product can create different benefits for customers, users, and the organization. A feature that saves time for one group can increase the burden on another. A Product Owner should ask whose situation changed and what evidence supports the claim.

The export download count is an output measure. It shows that files were requested. It does not show whether the files were accurate, whether the right people used them, or whether reconciliation became easier. The accounting teams’ continued work is another signal. The two observations can coexist: more customers may use exports while the central problem remains.

The Product Owner should define the outcome that matters. In this case, it may be fewer mismatched records requiring manual correction. That outcome still needs context. A mismatch could result from a billing product defect, an outdated purchase order, a customer configuration issue, or a policy difference. A metric without diagnosis can push the team toward an ineffective fix.

The Scrum Guide assigns the Product Owner accountability for maximizing the value of the product. It does not prescribe one universal formula for value. The Product Owner should use product knowledge, evidence, and collaboration to make ordering decisions. Developers contribute technical understanding. Customers and users provide context about their work. Stakeholders can explain business constraints.

## Build a useful evidence picture

Start with a narrow question: “Did the export reduce the effort needed to reconcile invoices for accounting teams?” Then identify evidence that can answer it. The team might sample reconciliation cases before and after the release, track correction time, inspect common mismatch reasons, and interview accountants about when they still use manual workarounds.

Suppose 60 accounting users downloaded the export during a month. Only 18 report using it for reconciliation. Of those, median correction time fell from 22 minutes to 18 minutes, but the result comes from a small sample. Twelve users say that supplier names differ between the invoice and purchase order. This suggests a possible improvement, but it does not prove that the export caused the reduction. The users may handle different invoice volumes or supplier types.

| Observation | What it establishes | What it does not establish |
|---|---|---|
| Download count increased 35 percent | More export files were requested | Users completed reconciliation faster |
| 18 users applied it to reconciliation | Some users found a use for the export | The feature fits every accounting workflow |
| Median correction time fell in a small sample | A potentially useful signal exists | The export alone caused the change |
| Supplier names often differ | A recurring mismatch category exists | The billing product owns the source data |

Combine quantitative signals with direct inspection. A short observation session may show that users spend most of their time locating the correct purchase order. Support tickets may reveal a supplier mapping problem. A technical review may identify whether the product can surface that mismatch before producing the file. The purpose is to form a grounded product decision, not to collect every possible metric.

## Consider costs and affected groups

A value decision includes costs and risks. An export that saves time for accountants may create additional data handling risk. A change to supplier mappings may affect other billing workflows. Customer groups may have different process maturity. The Product Owner should consider benefit and harm together.

A cost-benefit estimate can help frame discussion, but avoid false precision. If 500 invoices are reconciled each month and a proposed feature might save four minutes per invoice, the theoretical monthly saving is 2,000 minutes, or about 33 hours. That estimate assumes the feature applies to all invoices and the four-minute reduction is real. If only 40 percent of invoices qualify, estimated savings fall to about 13 hours. If implementation and support require ongoing work, that cost also matters.

The estimate can guide the next question. Which invoice types are eligible? How many customers use the workflow? Can the team test the matching suggestion with a small group? What happens when the match is wrong? Numbers make assumptions visible; they do not transform assumptions into facts.

Customers, users, and organizational stakeholders are not always the same people. A finance director may sponsor the product, while accountants use it and suppliers provide data. Each perspective can reveal a different consequence. Product discovery should include the people who experience the work, especially those whose needs are easy to miss in a large account’s request.

## Make an order decision and state its basis

The Product Owner might order a small diagnostic improvement before adding more export formats. For example, the team could expose the supplier and purchase-order fields that generated a mismatch, then observe whether users resolve the error faster. Another option could be to improve mapping data. The correct choice depends on what the team learns about cause, technical constraints, and customer risk.

The Product Owner should make the order visible in the Product Backlog and explain the rationale to stakeholders. A concise explanation might say: “The export is being used, but the evidence does not yet show reduced reconciliation effort. We will inspect mismatch causes before expanding file formats. If supplier mapping is the main issue, we will compare a matching suggestion with a data cleanup option.” This gives stakeholders a decision path without promising an outcome that has not been demonstrated.

Do not treat every stakeholder request as a verified value signal. A large customer may request a specific export because it fits an internal process, while the underlying problem may affect many smaller customers. The Product Owner should understand the request and compare it with other evidence. The order can still favor the large customer when strategic or contractual context supports it. The reasoning should be explicit.

## Revisit value after delivery

A usable Increment is necessary for inspection, but delivery alone does not guarantee value. After a release, observe how the product behaves in use and what customer outcomes follow. The team may learn that adoption is low, that a feature helps only a segment, or that a workflow creates new support costs. That learning should influence future ordering.

A Product Owner should be careful when attributing cause. If correction time falls after the export launches, another change may also have contributed. A seasonal reduction in invoices could make the trend appear better. Product decisions are often made with incomplete evidence. State the uncertainty and seek further inspection when the decision warrants it.

The goal is not to prove that every item worked. It is to make better product decisions over time. An unsuccessful experiment can still provide valuable learning if it was bounded and produced evidence that changes what the team chooses next. Continuing to invest in a feature only to defend earlier decisions is not value management.

:::predict What does the 35 percent increase in downloads prove?
It shows more export files were requested. It does not prove that users reconciled invoices faster or that the product reduced correction work. The Product Owner needs outcome evidence and context.
:::

:::exam-lens Distinguish outputs, outcomes, and value
An output is something the team delivered. An outcome is a change in user or business behavior. Value is the benefit or consequence of that change in context. PSPO I scenarios often test whether you inspect outcomes instead of assuming that a released feature created value.
:::
