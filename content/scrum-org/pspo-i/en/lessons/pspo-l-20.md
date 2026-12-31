---
id: pspo-l-20
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-framework-2
lang: en
title: Protect the Sprint Goal while adapting scope
summary: Respond to new product information without treating selected backlog items as a fixed contract.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - The Sprint Goal is the single objective for the Sprint
  - Scope may be clarified and renegotiated with the Product Owner as more is learned
- url: https://www.scrum.org/pathway/product-owner-learning-path/understanding-and-applying-the-scrum-framework/sprint-goal
  title: Product Owner Learning Path, Sprint Goal
  checked: '2026-12-31'
  expect:
  - Sprint Goal
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Address validation rejects apartment numbers
A shipping product team set a Sprint Goal to reduce delivery failures caused by invalid addresses. Midway through the Sprint, customer support reports that the new validation rejects valid apartment formats. The Developers planned several backlog items to improve the address form. The Product Owner must decide how to respond without discarding the Sprint Goal or insisting that every selected item remain unchanged.
:::

## Sprint Goal gives selected work a purpose

The Sprint Goal is the single objective for the Sprint. It creates coherence and focus, encouraging the Scrum Team to work together rather than on separate initiatives. It is the commitment associated with the Sprint Backlog. The Developers select Product Backlog items and create a plan for achieving the goal. The selected items are important, but the goal is the objective that gives them context.

The shipping team’s goal is to reduce delivery failures caused by invalid addresses. The newly reported apartment format issue may help or hinder that goal. It could be a defect in the validation change, a gap in address data, or a new requirement. The Product Owner should clarify the customer impact and discuss options with Developers.

If the team can adapt the selected work and still reduce delivery failures, the Sprint Goal remains useful. Some planned items may be removed, replaced, or narrowed. The Developers update the Sprint Backlog plan. The Product Owner can help reorder product options and explain which outcome matters most.

## Renegotiate scope instead of pretending the plan cannot change

A Sprint is not a fixed contract that prevents the team from responding to learning. Scope may be clarified and renegotiated with the Product Owner as more is learned as more is learned. This does not mean the Product Owner can unilaterally change the Sprint Goal or assign new tasks. The Scrum Team should inspect whether the goal remains valid and adapt the plan.

Suppose the team planned three items: normalize postal codes, add a confirmation message, and display delivery zones. Developers discover that apartment formats are rejected by the new normalization rule. They may decide the apartment fix is necessary to meet the goal. The confirmation message could be postponed if the team has limited capacity. The Product Owner can discuss the product impact, while Developers determine how to change the plan.

| New information | Product Owner discussion | Developer planning question |
|---|---|---|
| Address validation rejects valid apartments | Is correcting this path central to reducing delivery failures? | What change and tests are needed? |
| New request for a map view | Does this support the current Sprint Goal? | Can it be done without risking the goal? |
| Vendor data is incomplete | What product outcome is still possible? | Is a fallback technically safe? |
| Existing goal no longer matters | Should the Sprint be canceled? | What work is still useful? |

The Product Owner should not add an unrelated request just because a customer is available to discuss it. A new item may be valuable but still belong in the Product Backlog for future ordering. The team should protect focus while remaining open to evidence that changes what matters.

## Know when the Sprint Goal is obsolete

Sometimes new information means the Sprint Goal has become obsolete. If a regulator cancels the address requirement or a safety issue shifts the product’s immediate need, continuing the same Sprint may not make sense. The Product Owner can cancel a Sprint when its goal becomes obsolete. The Product Owner should not cancel a Sprint only because the team’s forecast changed or a stakeholder wants different work.

Cancellation is a significant choice. The Scrum Team should understand the evidence and consider whether adapting the current scope can still produce value. If the goal remains useful, changing the Sprint plan may be sufficient. If the goal no longer has value, continuing may waste capacity. The Product Owner should communicate the reasoning and the next Product Goal or Product Backlog choice.

A missed Sprint Goal does not automatically make a Sprint obsolete. The team may still inspect what was achieved and learn from the result. The Sprint Review can help the Scrum Team and stakeholders inspect the Increment and discuss future adaptations. The Retrospective can help the Scrum Team improve its process.

## Keep product quality intact while scope changes

Pressure to meet the Sprint Goal should not weaken quality. An address validation feature that accepts invalid data to avoid rejecting apartment numbers may create delivery failures elsewhere. Developers remain accountable for creating a usable Increment and adhering to the Definition of Done. The Product Owner can discuss which scope supports the outcome, but should not ask the team to report unfinished work as Done.

The team may discover that a narrow fix is safer than a broad normalization change. It could support the apartment pattern used by the largest affected carrier while logging unsupported formats for further inspection. That might be a useful Increment if it meets the Definition of Done and supports the Sprint Goal. The team should make the limitation visible and understand the risk of excluding other customers.

A Product Owner should avoid saying “do whatever it takes.” That phrase can pressure Developers to compromise quality or hide risk. State the outcome, constraints, and customer impact. Let Developers propose a plan. The team can then inspect whether the scope is feasible and what evidence is still needed.

## Learn from the Sprint outcome

At the Sprint Review, show the result and explain how the address change affected delivery failures. If the new path works for apartments but misses rural routes, describe that gap. Stakeholders can share updated information. The Product Owner can adapt Product Backlog ordering after considering the result.

At the Sprint Retrospective, the Scrum Team may inspect why the apartment format was not identified earlier. Perhaps customer examples were missing from refinement. Perhaps test data covered only standard addresses. The team can improve its practice without assigning blame. Developers may add representative address cases. The Product Owner may bring support evidence earlier. The Scrum Master can help the team inspect whether the change improves effectiveness.

The Sprint Goal provides focus, not a shield against reality. A team should avoid unplanned churn, but it should also avoid completing a plan that no longer serves the objective. Scrum supports both commitment to a goal and adaptation of the plan.

:::predict A valid apartment address fails validation, and fixing it means dropping the planned map view. What should the Product Owner discuss?
Discuss whether the apartment fix contributes more directly to the Sprint Goal of reducing delivery failures. Developers decide how to adapt their plan. The Product Owner should not insist that both items stay or assign the work.
:::

:::exam-lens Scope can change while the Sprint Goal remains
Selected Product Backlog items are not a fixed contract. The Sprint Goal remains the focus. The Product Owner and Developers can renegotiate scope when they learn more, while Developers adapt their Sprint Backlog plan and maintain quality.
:::

## Keep the customer impact in view

A delivery validation change affects more than the form. It can change support volume, carrier handoffs, and a customer’s confidence that a shipment will arrive. The Product Owner should listen to the groups who deal with rejected addresses and understand which failures matter most. If the team has time for only one scope option, prioritize the one that best supports the Sprint Goal and make the consequence of deferring other work visible. This keeps the discussion grounded in product outcomes rather than the number of tickets completed.
