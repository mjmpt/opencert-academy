---
id: psmi-l-019
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-products-3
lang: en
title: Keep the Product Backlog useful and ordered
summary: Help a product group turn competing requests into an emergent, transparent Product Backlog connected to
  a Product Goal.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide, Product Backlog and Product Owner
  checked: '2026-12-13'
  expect:
  - an emergent, ordered list
  - The single source of work
  - accountable for effective Product Backlog management
- url: https://www.scrum.org/professional-scrum-competencies
  title: Professional Scrum Competencies, Managing Products with Agility
  checked: '2026-12-13'
  expect:
  - Product Backlog Management
  - stakeholders, and users
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief A bloated Product Backlog slows planning and hides value
A regional transit agency receives a dozen requests after riders report confusing fare adjustments. The operations director asks for a dashboard, customer support wants clearer receipts, and a regulator needs an auditable correction path. The Product Owner must make the backlog understandable and ordered without turning it into a queue of promises.
:::

## Maintain one ordered, emergent Product Backlog

### One ordered source of product work

The Product Backlog evolves with new learning about how to improve the product, and its ordering shows which work currently matters most. It gives the Scrum Team a shared view of product work. User feedback, operational evidence, regulation, and delivered Increments can all change what the team understands. Separate department queues cannot each claim priority over that shared view.

The Product Goal is the commitment associated with the Product Backlog. It describes a future state that can guide planning. For the transit agency, “riders can understand and correct a fare charge without a call” is more useful than a feature inventory. The goal gives stakeholders a reason to compare requests. The backlog then evolves to describe what may fulfill that goal. The team completes or abandons one Product Goal before taking on another.

The Product Owner continues to own effective Product Backlog management. This includes developing and communicating the Product Goal, creating clear backlog items, ordering them, and ensuring the backlog is visible and understood. Tasks such as drafting descriptions or gathering evidence can be delegated, while accountability stays with the Product Owner. A steering committee may advise, but it does not replace that role.

### Refinement improves shared understanding

Product Backlog refinement is ongoing work to break down and further define items. A refined item can gain a description, order, and size. Attributes vary by domain. A fare correction item might describe the rider problem, the evidence needed to investigate it, affected transaction types, and operational constraints. It need not use a fixed user-story template. The goal is shared understanding sufficient for a useful conversation and eventual selection.

The team can consider selecting an item during Sprint Planning when it can meet the Definition of Done in that Sprint. Scrum does not prescribe a separate “ready” gate or a mandatory refinement meeting. Refinement is a continuous activity, and the Developers doing the work are responsible for sizing. The Product Owner can help the Developers understand trade-offs, but should not impose a size. During Sprint Planning, Developers select items in discussion with the Product Owner and may refine them further.

Ordering is not the same as sorting by one numeric score. The Product Owner considers value, risk, dependencies, learning, urgency, and the Product Goal. An item with lower immediate revenue impact might uncover whether a regulatory correction is needed. A support-volume spike might make receipt clarity more valuable than a dashboard. Make the reasons inspectable so stakeholders can question assumptions and bring better evidence.

### Transparency supports adaptation

The backlog should be visible and understood by those who need to inspect it. Hiding items in private department lists creates conflicting expectations and makes ordering difficult to inspect. Transparency does not require every stakeholder to edit the backlog directly. It requires a clear account of the product direction and current choices. Stakeholders can seek a change by trying to convince the Product Owner with evidence or a better trade-off.

The Product Owner is one person, not a committee, even when representing many stakeholders. The organization must respect the Product Owner’s decisions as visible in backlog content and ordering and in the inspectable Increment at Sprint Review. That authority is paired with accountability. A Product Owner who accepts every request without considering the Product Goal has not made ordering transparent or useful.

| Work practice | What it supports | Who remains accountable |
|---|---|---|
| Product Goal discussion | A shared future state for the product | Product Owner |
| Ongoing refinement | Clearer, smaller, more understood items | Product Owner for backlog management; Developers for sizing |
| Ordering items | Visible trade-offs and focus | Product Owner |
| Sprint Planning selection | A forecast and plan for one Sprint | Developers select items with the Product Owner |
| Stakeholder input | New evidence and alternatives | Product Owner decides backlog changes |

## Refine items just enough for shared understanding

The agency begins with the Product Goal above and records each request with a short problem statement, affected users, available evidence, and unknowns. The Product Owner asks support for call categories, operations for failed correction cases, and compliance for the applicable audit requirement. These are discovery inputs, not commitments to build each requested solution.

A small excerpt might look like this:

```text
Product Goal: Riders can understand and correct a fare charge without a call.

1. Show fare calculation details on a receipt
   Evidence: 31% of fare-related calls ask how a transfer was priced.
   Unknown: Which transfer cases cause the most confusion?

2. Provide an auditable correction path for duplicate charges
   Evidence: Operations found duplicate settlement records in two depots.
   Unknown: Which corrections require supervisor review?

3. Build an operations dashboard for fare adjustments
   Evidence: Requested by operations leadership.
   Unknown: Which decision would the dashboard change?
```

This is not a claim that the first item must always win. The Product Owner compares evidence, risk, and the goal, then makes the order explicit. If the regulator’s deadline reveals that the correction path is urgent, the order may change. The change should be visible, with its rationale available for inspection. Keep a request’s source and relevant evidence, but do not imply that position guarantees delivery in a particular Sprint.

The Product Owner and Developers refine the leading items together. The Developers explain technical uncertainty and size the work. If correction handling crosses settlement systems, the item may be split into investigation and a safely testable correction path. The Product Owner clarifies the desired outcome and trade-offs; the Developers decide how much they can forecast and how to do the work. When an item becomes small and understood enough to be Done within one Sprint, it can be selected in Sprint Planning. “Ready” is a useful description, not a second Scrum artifact or an approval ceremony.

After an Increment is inspected at Sprint Review, stakeholders may reveal that receipt details reduced calls but did not solve correction disputes. The Product Owner can adapt the backlog and ordering. The team should not preserve an obsolete sequence just because it appeared in an earlier plan. The Product Goal provides continuity while the path toward it remains emergent.

:::predict Is Product Backlog refinement a formal timeboxed Scrum event in The 2020 Scrum Guide?
Refinement is ongoing. The team splits larger Product Backlog items and adds details so that the work is easier to understand and select.
:::

:::warning Avoid treating refinement as a mandatory formal event
- **Treating a stakeholder request as an order.** Capture the need and evidence, then let the Product Owner make the ordering decision.
- **Turning the backlog into a fixed contract.** Keep it emergent and update it when inspection changes what is understood.
- **Letting a committee own priority.** Invite advice, while keeping one Product Owner accountable for management and ordering.
- **Having managers size the work.** Developers doing the work are responsible for sizing; the Product Owner can clarify trade-offs.
- **Creating a mandatory readiness gate.** Refine continuously and select items in Sprint Planning when they can be Done within a Sprint.
:::

:::exam-lens Verify Product Backlog ordering and refinement rules
- Identify the Product Owner’s accountability for Product Goal, clear items, ordering, and transparency.
- Distinguish ongoing refinement from a formal event or required gate.
- Recognize that Developers size the work and select items with the Product Owner during Sprint Planning.
- Apply the Product Goal when comparing new requests and evidence.

Key takeaways:

- The Product Backlog is the emergent, ordered, single source of Scrum Team work.
- The Product Goal is its commitment and guides what the backlog evolves to describe.
- The Product Owner retains ownership even when backlog tasks are delegated.
- Refinement adds detail continuously, and Developers are responsible for sizing.
- Stakeholders influence decisions with evidence; the Product Owner makes ordering visible.
:::
