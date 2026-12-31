---
id: pspo-l-13
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-teams-1
lang: en
title: Support self-management when delivery is under pressure
summary: Make the outcome and constraints clear while Developers organize their work.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - They are also self-managing, meaning they internally decide who does what, when, and how
- url: https://www.scrum.org/pathway/product-owner-learning-path/understanding-and-applying-the-scrum-framework/scrum-roles
  title: Product Owner Learning Path, Scrum Team
  checked: '2026-12-31'
  expect:
  - Scrum Team
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief A partner changes the interface mid-Sprint
A benefits platform team planned to let employees update dependents before enrollment. On the third day, an integration partner changes a response field without notice. Developers discover that the current plan cannot meet the Sprint Goal without an adapter. A director asks the Product Owner to assign the adapter to the most experienced Developer and tell the rest to finish their tickets.
:::

## Self-management includes adapting the plan

They are also self-managing, meaning they internally decide who does what, when, and how. They create the Sprint Backlog plan and adapt it as they learn. Self-management is not a lack of accountability or a promise that outside changes will have no impact. It means the team organizes its work and coordinates the response within the shared Sprint Goal.

The partner change is new information. The Product Owner should clarify its product consequence: employee enrollment depends on valid dependent data, and an incorrect update could affect benefits. The Product Owner can discuss whether the Sprint Goal remains meaningful and whether a scope change would preserve it. Developers examine the adapter, tests, and delivery options. The Product Owner should not dictate which Developer writes which code.

A useful response is to make the constraint visible and bring the right people together. The Developers can describe what failed and the current options. The Product Owner can explain which customer outcome matters most. The Scrum Master can help the team collaborate and address impediments. The partner may need to clarify its interface behavior. These perspectives support a decision without replacing the Developers’ plan.

## Clarify outcomes before assigning activity

A task list can create an illusion of control. Assigning the adapter to one expert may appear efficient, but it can create a bottleneck and leave the rest of the team waiting. It may also make the plan brittle if the expert discovers that the issue requires broader changes. The team should inspect how skills and knowledge can be shared.

The Product Owner can restate the Sprint Goal: “Employees can safely update dependent information before enrollment closes.” The Developers can then decide whether they can preserve that goal with a changed plan, a smaller scope, or a different approach. If the goal is no longer achievable or valuable, the Product Owner and Developers can discuss renegotiating scope. They should not lower the Definition of Done to preserve the appearance of progress.

Self-management does not prevent the Product Owner from making a product decision. If the team has time for only one outcome, the Product Owner can order the options and explain which customer benefit matters most. Developers decide how to implement the selected option and how to organize the Sprint Backlog.

## Handle dependencies as product risks

The partner interface is an external dependency. The team might have reduced risk earlier by testing the interface contract, using a stub, or confirming change notifications. That learning can inform future Product Backlog ordering. An investigation may be more valuable than another visible feature if it prevents future integration surprises.

The Product Owner should ask whether the partner dependency affects the Product Goal, a specific Sprint Goal, or release timing. A change to one API field might require an adapter and still leave the product outcome intact. A change that invalidates data protections could make the planned Increment unsafe. The response depends on the consequence, not on the size of the code change.

| Question | Product Owner contribution | Developer contribution |
|---|---|---|
| What user outcome is most important? | Explain product need and ordering | Identify technical implications |
| Can the Sprint Goal still be met? | Discuss goal and scope value | Inspect plan and feasibility |
| What changed in the dependency? | Make partner impact visible | Examine interface and tests |
| What risk remains? | Explain customer and business consequence | Explain quality and system behavior |

This split is not a script for a meeting. It shows how different accountabilities can contribute to one decision. The Product Owner should stay available as new information appears, but should not become a dispatcher for every technical step.

## Encourage coordination instead of individual competition

Teams may default to handing a problem to one specialist. That can be reasonable for focused work, but repeated dependence on one person creates a knowledge risk. Developers can pair on the adapter, review interface tests together, or create a short explanation for the rest of the team. The method is for Developers to choose.

The Product Owner can support shared understanding by making the product impact visible to all Developers and clarifying which behavior must remain correct. The Product Owner should avoid using a customer deadline to pit team members against each other. Pressure does not make individual utilization a better measure of value.

A Scrum Team is cross-functional, with the skills needed to create value each Sprint. It does not mean every person has identical skills or that no specialist input is needed. It means the team collectively has the capability and can self-manage its work. If the partner integration requires expertise the team lacks, that is an organizational constraint to surface, not a reason to silently overload one person.

## Learn from the miss without blame

After the Sprint, the Scrum Team can inspect how the partner change was discovered and how the response worked. Perhaps the team did not know that the API contract was unstable. Perhaps the partner’s release notice went to an unused mailbox. Perhaps the adapter was not tested against a realistic response. The Sprint Retrospective is where the Scrum Team plans ways to improve quality and effectiveness.

The Product Owner can contribute product context but should not turn the retrospective into an audit of who caused the miss. A blame response encourages people to hide uncertainty. A learning response identifies changes to the system, the product backlog, or the collaboration with the partner.

The team may add a small compatibility check or request that the partner provide a change notice. It might order this work if dependency risk threatens product outcomes. Developers own the Sprint Backlog plan and adapt it daily. The Product Owner can make the resulting product item clear and help stakeholders understand why it matters.

:::predict A director tells the Product Owner to assign the adapter to one Developer. What is the better response?
Clarify the product outcome and partner constraint, let Developers inspect and adapt their plan, and discuss whether the Sprint Goal or scope should change. The Product Owner should not assign individual implementation tasks.
:::

:::exam-lens Self-management is not absence of direction
The Product Owner provides product direction and ordering. Developers decide how to organize work. Strong answers preserve both accountabilities and help the Scrum Team adapt its plan transparently.
:::
