---
id: psmi-l-008
exam: psm-i
objective_ids:
- psmi-framework-4
lang: en
title: Use events to adapt product plans with stakeholder evidence
summary: Connect Sprint events to product inspection, backlog adaptation, and evidence-based forecasting.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - an emergent, ordered list
  - Product Backlog refinement is the act
  - The purpose of the Sprint Review
  - inspect the results and adjust for the next Sprint
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies
  checked: '2026-12-13'
  expect:
  - Product Value
  - Product Backlog Management
  - Stakeholder & Customers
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

:::brief Stakeholder evidence reshapes the next Sprint plan
A civic technology team receives a request from a neighborhood association to prioritize a dashboard feature. A finance director separately asks for a billing export, while customer support reports that users abandon the current renewal flow. The Scrum Team has one Product Owner, and stakeholders are unsure how their input reaches decisions. At the same time, a senior manager wants to estimate a release date from a fixed feature list. The team needs a transparent route from stakeholder evidence to product decisions and a responsible forecast.
:::

## Connect Sprint Review feedback to Product Backlog adaptation

A product has a clear goal, stakeholders, and users, and its value is measurable. The Product Goal describes a future product state for the Scrum Team. Capture the goal in the Product Backlog. The other backlog items evolve as the team learns what work will achieve it. The team should not confuse a list of requested features with a product goal. A goal provides direction for evaluating requests and learning.

The Product Backlog evolves as the team learns what can improve the product, and its ordering makes current priorities visible. It is the team's shared source for product work. The Product Owner continues to own its effective management: communicating the Product Goal, clarifying and ordering items, and keeping the backlog transparent and understood. The Product Owner may delegate tasks such as drafting items, but not that accountability. Stakeholders can influence choices with evidence and context; they do not create separate queues of binding work for the team.

Product Backlog refinement is an ongoing activity. It breaks down and further defines items with useful details such as a description, order, and size. Items that can be Done within one Sprint are deemed ready for selection during Sprint Planning. The Guide does not prescribe a mandatory format, a fixed number of refinement meetings, or a required set of fields. Developers who will do the work are responsible for sizing. The Product Owner can help them understand trade-offs and clarify why an item matters.

Product value is not identical to amount of output. A delivered feature may have low use or fail to solve the customer problem. The team and stakeholders inspect outcomes and new information, then adapt the Product Backlog. During the Sprint Review, they consider the outcome, changes in the environment, and progress toward the Product Goal. Those findings can inform next steps and lead to backlog changes. The Review does not guarantee that a forecast will be accurate, but it supplies evidence for the next forecast.

Forecasting is a decision under uncertainty. Scrum relies on what has happened and what the team currently understands to inform forward-looking decisions. A forecast can use evidence such as past performance, upcoming capacity, and current Definition of Done. It is not a promise that every selected feature will be delivered on a fixed date regardless of discoveries. The more the Developers know about their past performance and upcoming capacity, the more confident their Sprint forecast can be. For a release forecast, communicate assumptions, ranges, and the evidence behind the estimate. Update it when inspection yields new information. Do not turn a forecast into a forced commitment to scope that could undermine quality or the Sprint Goal.

Stakeholder collaboration is not limited to a presentation at the end of the Sprint. The Scrum Master can facilitate collaboration as requested or needed and help remove barriers between stakeholders and the team. The Product Owner can use stakeholder evidence when ordering the backlog. Developers bring information about feasibility, dependencies, and the work needed to create a usable Increment. Each contribution informs the decision without erasing the distinct accountabilities. The Product Owner remains one person, not a committee, and the Developers determine how selected work is done.

A useful stakeholder conversation starts with the problem and evidence. Ask who experiences it, how often, what outcome would improve, and what constraints apply. Then make the resulting backlog item understandable and place it in an order that reflects the Product Goal and value. The next Increment can test an assumption. If the dashboard feature does not improve the outcome, the team can learn before investing in a larger release. This is empirical product management: transparent work, inspection of results, and adaptation based on what is observed.

## Compare Sprint Review and Sprint Retrospective purposes

| Situation | Scrum interpretation | Practical next step |
|---|---|---|
| Several stakeholders request competing features | Product Owner orders one Product Backlog | Make value evidence and ordering transparent |
| An item is too large or unclear | Ongoing refinement | Improve description and split toward work that can be Done in one Sprint |
| Sprint outcome changes understanding | Sprint Review | Inspect results and adjust future backlog decisions |
| Leaders ask for a release date | Evidence-based forecast | State assumptions and update from observed results |

## Turn live stakeholder observations into updated plans

For the civic dashboard, the Product Owner first clarifies the Product Goal, for example, “Residents can resolve a service request without calling city staff.” The neighborhood association’s dashboard request, the finance export, and support’s renewal-flow evidence are considered in that context. The Product Owner makes an ordering decision and communicates it. Stakeholders can explain urgency and evidence, but an executive does not maintain a second mandatory backlog for the Scrum Team.

During refinement, Developers help split an oversized dashboard item and size work they expect to perform. The Product Owner can discuss trade-offs, such as whether an export is needed for regulatory reconciliation or whether renewal friction blocks more users. An item becomes ready for selection when it can be Done within one Sprint. Readiness is a useful threshold, not a guarantee of selection. Developers still select work with the Product Owner during Planning and create their plan.

For a release forecast, show the assumptions: current ordering, recent delivery evidence, available capacity, and the Definition of Done. If the Sprint Review reveals that residents use the dashboard but still call staff to complete requests, the team updates its understanding. The Product Owner may reorder backlog items, and the next forecast should reflect the change. This is not a failure of planning. It is a response to evidence about value.

| Input or decision | Scrum treatment | Evidence to make visible |
|---|---|---|
| Stakeholder says a feature is urgent | Product Owner considers it for ordering | User impact, timing, constraints |
| Item is too broad for one Sprint | Refine and clarify it | Description, order, size |
| Developers estimate selected work | Developers are responsible for sizing | Their understanding and trade-offs |
| Outcome differs from expected value | Inspect and adapt backlog | Increment results and environmental change |
| Leadership requests a release date | Provide an evidence-based forecast | Past performance, capacity, assumptions |

A forecast should help stakeholders make decisions. If confidence is low, state what information is missing and what the next inspection point may reveal. Avoid hiding uncertainty behind a precise date or promising a fixed list before validating value. Scrum requires empirical decisions and transparent artifacts.

:::predict Who attends the Sprint Review, and why is it more than a slide presentation?
The Scrum Team and key stakeholders attend to inspect the Sprint outcome and changes in the environment so they can collaboratively adapt the Product Backlog.
:::

:::warning Avoid treating Sprint Review as a one-way demo meeting
- **Treating the Product Backlog as a stakeholder voting queue.** The Product Owner is accountable for ordering it, while stakeholders provide evidence and influence.
- **Confusing a feature list with Product Goal.** The goal describes a future product state that guides planning.
- **Assuming refinement is a formal event.** It is ongoing activity; Scrum prescribes no fixed cadence or item template.
- **Letting managers size Developers’ work.** Developers who perform the work are responsible for sizing.
- **Calling a forecast a guarantee.** Forecasts depend on what is known, past performance, capacity, and assumptions.
- **Using Review as a presentation only.** Stakeholders and the Scrum Team use outcomes and changed conditions to agree on next steps.
:::

:::exam-lens Separate product inspection from team-process improvement
- Explain how stakeholder evidence informs Product Backlog ordering.
- Identify the Product Goal as the commitment of the Product Backlog.
- Distinguish refinement from Sprint Planning and describe when items are ready for selection.
- Explain why Developers size work they will perform.
- Use Review outcomes and observed performance to adapt a forecast.

Key takeaways:

- The Product Backlog is the ordered, emergent source of Scrum Team work.
- The Product Owner retains ownership for its management and ordering.
- Refinement increases item transparency as ongoing work.
- Reviews inspect outcomes and support future adaptation.
- Forecasts should expose assumptions and change as evidence changes.
:::
