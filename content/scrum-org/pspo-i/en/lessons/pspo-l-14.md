---
id: pspo-l-14
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-teams-2
lang: en
title: Engage stakeholders without surrendering the backlog
summary: Turn competing stakeholder requests into product options the Product Owner can order.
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

:::brief Three groups define “better scheduling” differently
A hospital scheduling product supports outpatient clinics. Operations requests fewer manual changes. Clinicians want appointment notes before each visit. Patients ask for a faster way to reschedule. Each group has approached the Product Owner directly and expects its request to be added to the next Sprint. The Product Owner needs to learn what each group values while keeping the Product Backlog coherent.
:::

## Treat stakeholders as sources of knowledge

Stakeholders can provide needs, constraints, experience, and feedback. They may include customers, users, executives, regulators, support staff, sales, and partner organizations. Their perspectives help the Product Owner understand a product’s context. They do not all have the same goals, and each request should not automatically become a backlog item.

The Product Owner is accountable for maximizing product value and for effective Product Backlog management. A stakeholder can explain a problem and propose a solution. The Product Owner considers the request in relation to the Product Goal, evidence, other needs, and the cost of delay. Developers can clarify options and dependencies. The Product Owner makes the ordering decision transparent.

In the hospital case, “fewer manual changes,” “notes before visits,” and “faster rescheduling” may connect to a common outcome: patients receive the right care at the intended time with fewer coordination failures. But each request may also represent a different problem. Manual changes might result from incorrect provider availability. Notes may be missing because a system does not surface them. Rescheduling may be slow because patients must call during limited hours.

## Ask about recent behavior, not only desired features

A stakeholder interview is more useful when it explores what happened in a real situation. Ask a clinic coordinator to describe a recent manual schedule change. How did they learn that a slot needed to move? What systems did they use? Who had to confirm? What was the consequence for the patient? These details can reveal a problem that the requested feature does not address.

Ask patients about a recent attempt to reschedule. Did they know which appointment could move? Could they see alternatives? Did they need to speak with a person? A request for a button may actually be a request for certainty that the change will not disrupt care. Observe the workflow if possible. People may not remember every step during an interview.

The Product Owner should avoid leading questions. “Would a text reminder make rescheduling easier?” nudges the patient toward a proposed solution. “Tell me about the last time you needed to change an appointment” invites a description. Interviews do not prove that a behavior is common. Combine them with product data, support cases, and observation.

| Stakeholder statement | Follow-up question | Potential evidence |
|---|---|---|
| “We need fewer manual changes” | What caused the last three changes? | Schedule change reasons and staff effort |
| “Clinicians need notes earlier” | When were notes missing and what happened? | Visit records and clinician observation |
| “Patients need faster rescheduling” | What did a patient try last time? | Completion time, calls, and abandonment |
| “Add a new calendar view” | Which decision does the view support? | User task observation and usage patterns |

This discovery does not mean every person must be interviewed before any backlog decision. The Product Owner should choose an appropriate mix based on risk, uncertainty, and affected groups. A product change with broad consequences may warrant wider input than a small reversible adjustment.

## Make conflict visible and choose deliberately

Stakeholders can have legitimate goals that conflict. Operations may want strict controls to reduce schedule churn. Patients may want more autonomy. Clinicians may need protected time for complex cases. The Product Owner should not hide these tensions inside a single feature request or a weighted score that no one understands.

Explain the tradeoff. A more open rescheduling flow may reduce calls while increasing the risk that a patient moves into an unsuitable slot. Additional clinician notes may improve preparation but increase data entry. A calendar view may reduce staff effort for some workflows and create accessibility problems for others. These consequences should be discussed with the people affected.

The Product Goal can help orient the discussion. If the goal is to reduce missed appointments while protecting appropriate care, an option that lowers call volume but increases unsuitable bookings may not be a good trade. The Product Owner can order a small test, such as offering rescheduling for one appointment type and inspecting completion and downstream corrections.

## Use the Sprint Review to inspect outcomes

The Sprint Review is an opportunity for the Scrum Team and stakeholders to inspect the outcome of the Sprint and determine future adaptations. It is not a gate where the team asks a committee to approve the Increment. It is also not only a presentation. People can inspect the working product, discuss changes in the environment, and identify what to do next.

The Product Owner can invite stakeholders who have relevant product knowledge. They should see what is usable, what remains incomplete, and what the team learned. If the schedule change flow works for one appointment type but not another, make that distinction visible. Do not present a prototype as a production capability. Work that does not meet the Definition of Done is not part of the Increment.

Stakeholder feedback at the Sprint Review is input to product decisions. It does not automatically reorder the backlog. The Product Owner should consider it alongside other evidence and may adapt the Product Backlog after the event. A stakeholder who is absent from the Review can still provide feedback through other appropriate channels. Scrum does not require that all stakeholder collaboration happen inside one event.

## Manage expectations when requests are not selected

A stakeholder may interpret “not now” as “never.” The Product Owner can explain that a request is understood and describe its current place in the order. The explanation should be specific enough to be useful: “We are inspecting whether incorrect provider availability causes most manual changes. If that is the main cause, fixing the source data may address the problem more directly than adding a new calendar screen.”

Do not promise a requested feature to end a difficult conversation. A promise creates an expectation that may conflict with later evidence or team capacity. Instead, explain the decision and what could change it. If the stakeholder provides new evidence, inspect it. If a legal or contractual requirement applies, clarify its authority and consequences.

One person can be Product Owner for a product. A committee can advise but should not issue competing orders to Developers. If an organization wants a group to provide input, the Product Owner should establish how those perspectives will be considered and who is accountable for the ordering decision.

:::predict A clinician says notes must come before every appointment. What should the Product Owner ask before ordering the request?
Ask which notes are missing, when the omission affects care, what current workflow causes it, and which patient or clinic groups are affected. Then compare options and evidence against the Product Goal.
:::

:::exam-lens Stakeholders inform the Product Owner’s choices
The Product Owner engages stakeholders and customers to understand needs and inspect outcomes. The Product Owner remains accountable for Product Backlog ordering. Strong answers use stakeholder evidence without turning every request into a commitment.
:::
