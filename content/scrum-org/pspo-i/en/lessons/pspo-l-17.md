---
id: pspo-l-17
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-products-5
lang: en
title: Learn from customers before accepting a solution
summary: Investigate customer behavior and constraints behind a feature request.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - The Product Owner is accountable for maximizing the value of the product
  - The Sprint Review is to inspect the outcome of the Sprint
- url: https://www.scrum.org/pathway/product-owner-learning-path/managing-products-with-agility/stakeholders-and-customers
  title: Product Owner Learning Path, Stakeholders and Customers
  checked: '2026-12-31'
  expect:
  - Stakeholders and Customers
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief “We need this export before renewal”
A large customer asks for a custom CSV export before renewing its contract. The customer says the export will save hours, but support hears from several smaller customers that they manually compare invoice records with purchase orders. The Product Owner needs to understand whose problem the request solves and whether one requested format is the best product response.
:::

## Separate the requested feature from the need

Customers often describe solutions because they are trying to solve a problem under pressure. A requested export may be a reasonable solution. It may also be a workaround for inconsistent data, poor search, or an internal process that the product does not understand. The Product Owner should learn what the customer is trying to accomplish before deciding how the Product Backlog should change.

Ask about a recent instance. What task did the customer need to complete? What information was missing? What did they do next? How often does the problem occur? What happens when it remains unresolved? This moves the discussion from preferences to behavior and consequences.

The large account may have a renewal date, operational constraints, and significant revenue impact. Those factors matter. They do not prove that the proposed export creates the best value. Smaller customers may share a more general reconciliation problem. The Product Owner needs to compare these perspectives with the Product Goal and the available evidence.

## Use multiple sources of product evidence

A single customer interview can reveal important context but cannot represent all users. Compare what customers say with usage data, support cases, observation, and product outcomes. The goal is not to gather a large pile of data. It is to form a useful understanding of the decision.

The Product Owner might observe an accountant reconciling an invoice. Perhaps the user downloads three files, manually aligns supplier names, then copies totals into a spreadsheet. An interview may explain why a particular field matters. Support tickets may show how often the mismatch occurs. Product analytics may show whether users abandon the process. Each source has limits; together they can reveal patterns and exceptions.

| Evidence source | Useful contribution | Limitation to consider |
|---|---|---|
| Customer interview | Explains context and desired outcome | Recall and stated preference may differ from behavior |
| Workflow observation | Shows actual steps and workarounds | Small sample may not cover all customer types |
| Support records | Reveals recurring problems | Reporting behavior varies by customer |
| Product usage data | Shows interaction patterns | Does not explain why a user acted |

Protect customer information when collecting and sharing evidence. Do not copy sensitive invoice data into a product document just to make a point. Use a representative sample or anonymized example where appropriate. Product learning should respect privacy and access rules.

## Make room for diverse customer needs

Customers and users may differ by size, region, accessibility needs, technical skill, and business process. The largest account can have the loudest voice while a smaller group has a more widespread problem. The Product Owner should understand the product’s target users and notice who may be missing from the conversation.

This does not mean every feature must serve every customer equally. A product can make a deliberate choice to focus on a segment. The Product Owner should explain the choice and its tradeoffs. If a custom export benefits one account but creates a permanent support burden, the cost is part of the decision. If the account’s renewal is strategically important, that context can also matter.

Avoid leading questions such as “Would a better export solve your issue?” Ask people to describe their last attempt and what made it difficult. Then present possible options as hypotheses. A prototype can test whether a new output format helps. A data-mapping improvement might address the root problem more broadly. A correction to an existing report may be faster and safer.

## Translate learning into backlog choices

After discovery, the Product Owner can write a problem-oriented Product Backlog item or a bounded experiment. “Allow finance users to reconcile invoices without manually matching supplier names” describes an outcome. “Add columns A, B, and C to a CSV” describes a solution. The latter may be appropriate after the team understands why those fields matter.

Developers should help explore possible solutions. They may identify that supplier matching depends on an external data source or that a proposed export would expose fields to users who should not see them. The Product Owner brings customer context and orders the backlog. A Product Owner should not insist on a specific technical design because one customer requested it.

A small experiment could compare two export layouts with a few accounting users and observe time to complete a reconciliation. If the mismatch comes from inconsistent supplier IDs, a layout test will not solve the issue. The team should select the learning step that can change the next product decision.

## Communicate a respectful “not yet”

The Product Owner can decline or defer a request without dismissing the customer. Explain what was learned, how the need relates to the Product Goal, and what work is currently ordered. Tell the customer what evidence could change the decision. Do not promise that the exact feature will arrive after the next Sprint unless the team has a credible basis for that forecast.

At the Sprint Review, customer and stakeholder feedback can help inspect the Increment and the product context. The Product Owner should take the feedback into account but remains accountable for the Product Backlog. The Review is not a request queue where every attendee can add an item directly to the top.

A strong customer relationship includes honest tradeoffs. If the team cannot support a requested format before renewal, say so early. Offer a conversation about the underlying outcome or a lower-risk option. Silence or a vague green status can create more harm than a clear explanation.

:::predict A major account requests a CSV format, but several smaller customers report the same reconciliation problem. What should the Product Owner do first?
Learn about the workflow and consequences across affected customers, then compare solution options against the Product Goal. The request is important input, but it does not yet establish that a custom format is the best answer.
:::

:::exam-lens Customers inform product choices
Engage customers and stakeholders to learn needs and inspect outcomes. Do not confuse a requested feature with a verified problem. The Product Owner uses that input to order the Product Backlog and explain tradeoffs.
:::

## Respect the customer’s operating context

A workflow that looks simple in a product demo may fail under monthly close pressure. Ask whether accountants reconcile one invoice at a time or process a large batch. Find out which systems must retain an audit trail and who can approve a correction. These details affect whether an export, matching suggestion, or workflow change is safe. The Product Owner should not treat a customer’s process as an inconvenience to remove. It is part of the context in which the product must create value.
