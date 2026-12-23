---
id: psmi-l-010
exam: psm-i
objective_ids:
- psmi-framework-5
lang: en
title: Product and Sprint Backlogs as evolving plans
summary: Use the Product Goal and Sprint Goal to interpret backlog content as work changes.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide (HTML)
  checked: 2026-12-13
  expect:
  - For the Product Backlog it is the Product Goal
  - For the Sprint Backlog it is the Sprint Goal
  - For the Increment it is the Definition of Done
  - an emergent, ordered list
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies (Scrum.org)
  checked: 2026-12-13
  expect:
  - Understanding and Applying the Scrum Framework
  - Artifacts, Done
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
---

:::brief Backlogs evolve continuously as teams learn more
A regional transit agency is replacing a paper-based refund process. Mid-Sprint, a new policy changes which cases need review. The Product Owner and Developers must inspect backlog information, preserve a meaningful Sprint objective, and make the next plan visible without pretending the original task list is fixed.
:::

## Contrast emergent Product and Sprint Backlogs

### The Product Backlog is emergent and ordered
The Product Backlog changes as the team learns what could improve the product, while its ordering shows the current priorities. The Scrum Team uses it as the shared view of product work. New evidence from users, stakeholders, and delivery can change what the team understands. It is not a signed contract that freezes every future requirement. The Product Owner makes relative priority clear so the team and stakeholders can see what matters most now.

Product Backlog refinement is ongoing activity. The team breaks down and further defines items, adding details such as description, order, and size. Refinement is not a Scrum event and does not have a fixed timebox or prescribed meeting format. Items that can be Done within one Sprint are deemed ready for selection in Sprint Planning. Developers who will do the work are responsible for sizing. The Product Owner may help them understand trade-offs, but does not assign estimates as a command.

The Product Goal provides the target for planning. It describes a future state of the product and resides in the Product Backlog. The backlog evolves to define what will fulfill that goal. The team completes or abandons one Product Goal before taking on another. When policy, user evidence, or operating conditions change, the Product Owner can update the backlog's content and ordering while maintaining transparency about the Product Goal.

### The Sprint Backlog belongs to Developers
The Sprint Backlog is a plan by and for the Developers. It contains the Sprint Goal, selected Product Backlog items, and an actionable plan for delivering the Increment. It is a real-time picture, not a frozen baseline. Developers update it throughout the Sprint as more is learned, with enough detail to inspect progress at the Daily Scrum.

The Sprint Goal is the single objective for the Sprint. Developers commit to it, but the exact work can vary. When implementation differs from expectation, Developers collaborate with the Product Owner to negotiate Sprint Backlog scope within the Sprint, provided the Sprint Goal is not endangered. That flexibility is not permission for stakeholders to secretly add work or for the Product Owner to dictate the Developers' plan. It is a way to adapt how the objective can still be achieved.

A change to the Product Backlog does not automatically require changing the Sprint Goal. The team should inspect whether the new information changes the value or feasibility of the current objective. If the goal remains valid, Developers and the Product Owner can renegotiate scope. If it becomes obsolete, only the Product Owner has authority to cancel the Sprint. The team should not cancel a Sprint simply because a task became difficult or the planned sequence changed.

### Work transparency and accountability
A backlog should communicate enough context for people to understand the work and its order. It does not need one universal template. A well-refined item can describe the need, relevant constraints, and acceptance examples in a way that supports selection and collaboration. The Guide leaves specific tactics to the context because Scrum defines the framework rather than prescribing detailed workflows.

Delegating backlog tasks does not transfer ownership from the Product Owner. The Product Owner communicates the Product Goal and backlog items, sets their order, and keeps the backlog transparent and understood. Developers retain responsibility for sizing and for creating their Sprint Backlog plan. A Scrum Master can help people understand Scrum and facilitate collaboration, but does not become the backlog owner or the team's task manager.

A status system can reduce transparency if it encourages people to report only completed tickets. Instead, inspect whether the team's current work supports the Sprint Goal and whether the Product Backlog reflects the best current understanding of what will improve the product. Forecasts can help conversations, but the Guide cautions that in complex environments only what has happened can support forward-looking decision-making. Past performance is evidence, not certainty.

## Keep both plans visible without over-specifying early

The transit team has a Product Goal: let eligible riders request a refund online and see a clear decision. During refinement, the team clarifies a backlog item for cases requiring manual review and adds examples for the new policy. Developers size it. The Product Owner orders it relative to other work because the policy takes effect soon.

In the current Sprint, the Sprint Goal is to let riders submit a complete refund request without mailing a form. The new policy changes which cases require review, but the goal is still valuable. Developers and the Product Owner discuss whether to reduce optional receipt formats so the team can implement the required review path. They update the Sprint Backlog plan and selected scope. The Developers decide how to sequence the work.

If evidence instead showed that online submissions would be legally invalid during the Sprint, the Sprint Goal might become obsolete. The Product Owner would assess cancellation. If the goal remains valid, changing a task list alone is not a reason to cancel. The team makes the changed plan visible so that inspection is based on current information.

| Information | Accountable or responsible role | How it can change |
|---|---|---|
| Product Goal and Product Backlog ordering | Product Owner accountable | Emerges as learning changes what is needed |
| Item sizing | Developers doing the work | Revisited as understanding improves |
| Sprint Goal and Sprint Backlog plan | Developers create and update the plan | Plan adapts; scope can be renegotiated while goal remains safe |
| Sprint cancellation | Product Owner has authority | Only when the Sprint Goal becomes obsolete |

:::predict Who is responsible for updating the Sprint Backlog as new technical work is discovered mid-Sprint?
The Developers own the Sprint Backlog and update it throughout the Sprint as more is learned about the work needed to achieve the Sprint Goal.
:::

:::warning Avoid freezing the Sprint Backlog after Sprint Planning
- **Freezing the Product Backlog as a contract.** Keep it ordered and adapt it as understanding changes.
- **Treating refinement as a formal event.** It is an ongoing activity, not one of Scrum's events.
- **Having the Product Owner estimate for Developers.** Developers doing the work are responsible for sizing.
- **Letting stakeholders assign tasks mid-Sprint.** Developers own the Sprint Backlog plan and collaborate on scope changes.
- **Cancelling because one item slipped.** Assess whether the Sprint Goal is obsolete, not whether the original task sequence survived.
:::

:::exam-lens Identify who owns each backlog and how it changes
- Explain how the Product Goal guides an emergent Product Backlog.
- Distinguish backlog refinement from a formal Scrum event.
- Identify who orders, sizes, and updates backlog information.
- Apply the Sprint Goal rule when considering a scope change or cancellation.

Key takeaways:

- The Product Backlog is an emergent, ordered source of product work.
- Refinement increases understanding and continues as needed.
- Developers create and update the Sprint Backlog as their actionable plan.
- Scope can be renegotiated when learning changes the work, provided the Sprint Goal is not endangered.
- The Product Owner alone can cancel a Sprint when its goal becomes obsolete.
:::
