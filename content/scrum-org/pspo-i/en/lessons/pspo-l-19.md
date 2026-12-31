---
id: pspo-l-19
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-framework-3
lang: en
title: Keep product artifacts transparent and useful
summary: Make the Product Backlog, Sprint Backlog, and Increment reflect the real product state.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - The Product Backlog is an emergent, ordered list
  - The Sprint Backlog is a plan by and for the Developers
- url: https://www.scrum.org/pathway/product-owner-learning-path/understanding-and-applying-the-scrum-framework/scrum-artifacts
  title: Product Owner Learning Path, Scrum Artifacts
  checked: '2026-12-31'
  expect:
  - Scrum Artifacts
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Three dashboards show three different states
A leadership dashboard labels backlog items “committed,” “90 percent complete,” and “ready.” The Product Backlog shows different ordering from the executive spreadsheet. Developers say the Sprint plan changed after a dependency appeared. The Product Owner needs to restore a shared view that stakeholders can inspect without converting Scrum artifacts into a reporting bureaucracy.
:::

## Artifacts need shared meaning

Scrum artifacts represent work or value and are designed to maximize transparency of key information. The Product Backlog is an emergent, ordered list of what is needed to improve the product. The Sprint Backlog is the Developers’ plan for the Sprint. The Increment is a concrete, usable step toward the Product Goal. When people see conflicting representations, they cannot make sound decisions about progress or next steps.

The words “committed” and “ready” can mean different things to different people. A manager may use “committed” to mean promised to a customer. A Developer may mean selected for the Sprint. A Product Owner may mean ordered near the top of the backlog. The label should be replaced or defined so the team and stakeholders understand what the artifact says.

A “90 percent complete” value is especially risky if no shared rule explains it. Does it mean code exists, tests passed, integration completed, or the item meets the Definition of Done? Percent complete is not a Scrum artifact commitment. If it obscures the item’s actual state, it weakens transparency.

## Keep each artifact aligned with its commitment

The Product Backlog has the Product Goal as its commitment. The Product Goal describes a future state of the product that can serve as a target for the Scrum Team. The Sprint Backlog has the Sprint Goal as its commitment. The Sprint Goal creates coherence and focus for the Sprint. The Increment has the Definition of Done as its commitment. It describes the quality state required before work is part of the Increment.

These commitments help people interpret the artifacts. A Product Backlog item should be understood in relation to product improvement and ordering. The Sprint Backlog should show the Developers’ current plan to meet the Sprint Goal. The Increment should include only work that meets the Definition of Done. If a spreadsheet says a capability is ready when its tests fail, the reporting representation is inconsistent with the artifact’s commitment.

| Artifact | Commitment | Transparency check |
|---|---|---|
| Product Backlog | Product Goal | Do people understand the current ordered options toward the target? |
| Sprint Backlog | Sprint Goal | Can Developers see and adapt their plan toward the Sprint objective? |
| Increment | Definition of Done | Is the result usable and consistent with the agreed quality state? |

A tool does not make an artifact transparent by itself. A digital board can be outdated. A spreadsheet can be useful if it accurately represents the work and is understood. Scrum does not prescribe one tool. The Product Owner should keep the Product Backlog transparent, visible, and understood. Developers own the Sprint Backlog plan. The Scrum Team collaborates on an inspectable Increment.

## Resolve the conflicting status views

The Product Owner can first compare the Product Backlog with the executive spreadsheet. If the spreadsheet records customer commitments or budget forecasts, it may serve a different purpose. Keep it, if useful, but label its meaning and connect it to the current product view. Do not let a second document silently become the real ordering source.

The Sprint Backlog may have changed because of a dependency. That is expected as Developers learn. The plan should be current enough to support inspection and adaptation. A stale snapshot from Sprint Planning does not show the team’s present plan. Developers should update their view in a way that supports their coordination.

If stakeholders need a high-level update, the Product Owner can summarize product state without asking Developers to maintain duplicate dashboards. State what is Done, what remains incomplete, which risk affects the Product Goal, and what decision is needed. Avoid converting the update into individual status accounting.

## Make progress visible without implying false certainty

A forecast can be useful if it includes assumptions. It is not the same as marking backlog items “committed.” The Product Owner can say that the team expects to inspect a usable increment after a certain number of Sprints, based on current scope and dependencies. If the plan changes, update the forecast and explain why.

A Product Backlog item that is not Done may still be valuable to discuss. The Product Owner can describe its current state, remaining work, and expected outcome. It should not be presented as part of the Increment. If a stakeholder asks for a partial demonstration, show it only with clear boundaries. A prototype and a production capability are not the same thing.

Transparency also includes uncertainty. The team may not know whether a vendor dependency can be resolved this Sprint. Marking the item “green” does not remove that uncertainty. Explain what evidence would clarify the issue and when the team expects to inspect it again.

## Avoid adding artifacts that compete with Scrum

Organizations can have audit and compliance records. A product team may need release logs, dependency maps, or customer reports. These can be useful. The risk is creating a new board for every stakeholder, each with a separate definition of done and status. People spend time synchronizing reports instead of inspecting the product.

Before adding a tracking field, ask what decision it supports and who needs the information. If the same information already exists in the Product Backlog or Sprint Backlog, link to it or improve its clarity. If a separate artifact is required, define its relationship to Scrum artifacts and assign a clear owner. Do not let a local reporting process redefine the Scrum accountabilities.

The team should inspect whether its artifact practices work. If the Product Backlog contains hundreds of stale items, the Product Owner can remove obsolete options. If the Sprint Backlog is not useful to Developers, they can adapt how they represent their plan. If quality failures are hidden, the Scrum Team can strengthen the way it reports the Definition of Done.

:::predict A dashboard says “90 percent complete,” but tests for a supported path fail. What should the Product Owner communicate?
Describe the actual quality state and explain that the work is not part of the Increment until it meets the Definition of Done. Clarify what the percentage means or stop using it if it misleads stakeholders.
:::

:::exam-lens Transparency depends on accurate artifacts
The Product Backlog, Sprint Backlog, and Increment each have a commitment. Strong answers use those artifacts to inspect actual product state. More status fields do not improve transparency when definitions conflict or work is stale.
:::
