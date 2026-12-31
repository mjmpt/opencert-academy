---
id: pspo-l-16
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-framework-2
lang: en
title: Use Scrum events for product feedback
summary: Preserve each event’s purpose so the Scrum Team can inspect and adapt product work.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - The Sprint Review is to inspect the outcome of the Sprint
  - The purpose of the Daily Scrum is to inspect progress toward the Sprint Goal
- url: https://www.scrum.org/pathway/product-owner-learning-path/understanding-and-applying-the-scrum-framework/scrum-events
  title: Product Owner Learning Path, Scrum Events
  checked: '2026-12-31'
  expect:
  - Scrum Events
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief “Just send the executives a status deck”
A product team completes a Sprint with an Increment that changes how customers approve invoices. Executives ask the Product Owner to replace the Sprint Review with a presentation to leadership. They want a red, yellow, or green status and a list of completed stories. The team needs stakeholders to inspect the product and discuss changes in invoice policy, but the current Review format is a slide deck.
:::

## Events exist to inspect and adapt

Scrum events create regular opportunities for inspection and adaptation. Each has a purpose. They are not interchangeable meetings or administrative boxes. The Sprint is the container for the other events. Sprint Planning starts the Sprint by establishing why it is valuable, what can be done, and how the work will be accomplished. The Daily Scrum helps Developers inspect progress toward the Sprint Goal. The Sprint Review inspects the outcome and considers future adaptations. The Sprint Retrospective inspects how the Sprint went and plans ways to improve.

The executives’ request is about visibility, but a status deck may not provide the right kind of visibility. A report that says “8 of 10 stories complete” does not show whether customers can approve invoices, what changed in policy, or how the product behaves. The Product Owner can address the need for leadership information without replacing product inspection with activity reporting.

The Scrum Team can invite executives to inspect the Increment at the Sprint Review and discuss the current environment. If leaders need a shorter summary for governance, the Product Owner can share an additional concise update. That update should not displace the event’s purpose or claim that story completion equals product value.

## Choose the event that matches the question

A stakeholder asks whether the product should support an additional approval level. That is a product direction question and can be discussed at the Sprint Review. A Developer asks whether the integration test is failing for a known reason. That is working-level coordination among Developers and may be handled in their daily plan or through direct collaboration. A team conflict about handoffs is a process improvement concern for the Sprint Retrospective.

The Product Owner should not force every question into a formal event. Scrum events provide a useful cadence, but people can collaborate whenever needed. The Scrum Master helps ensure that events are productive and within their timeboxes. The Product Owner should respect each event’s purpose and participate in the way appropriate to their accountability.

| Event | Product Owner’s useful contribution | Common distortion |
|---|---|---|
| Sprint Planning | Explain Product Goal and highest value options | Assign Developers’ tasks or promise all scope |
| Daily Scrum | Usually allow Developers to coordinate their plan | Ask each person for a status report |
| Sprint Review | Help inspect the product and discuss adaptations | Present slides for approval only |
| Sprint Retrospective | Share product context when useful | Turn the event into a performance audit |

A Sprint Review is not merely a demonstration. The team and stakeholders discuss what happened, what changed, and what to do next. A demo may help people inspect a capability, but a demo without discussion can miss product decisions. Likewise, the Review is not a gate where the Product Owner seeks approval before any Increment can be released.

## Make the Review about an inspectable outcome

For invoice approvals, the team can show an actual flow using a representative case. It can explain which policy rules are implemented and which are not. Stakeholders can inspect whether the approver sees the right information, whether the product records the decision, and how exceptions behave. If a new regulation appeared during the Sprint, participants can discuss its effect on future work.

A transparent Review distinguishes the Increment from unfinished work. If the second approval level fails the Definition of Done, do not report it as a completed capability. The team can describe what was learned and show a safe prototype only if the limitations are clear. Stakeholders should not leave believing they can rely on a feature that is not usable.

The Product Owner should prepare enough context for meaningful discussion, but avoid scripted approval questions. Ask stakeholders what they observe, which customer needs may have changed, and what constraints now matter. The Review should help the Scrum Team adapt the Product Backlog, not transfer backlog ownership to a room of attendees.

## Keep Planning connected to product direction

Sprint Planning begins by discussing why the Sprint is valuable. The Product Owner can propose how the product might increase value during the Sprint, and the Scrum Team collaborates on a Sprint Goal. Developers select Product Backlog items and create a plan. The Product Owner should not arrive with a fixed set of assigned tasks and call it a plan.

The event produces a Sprint Goal, selected Product Backlog items, and a plan by Developers. The Sprint Goal creates coherence and flexibility. If a selected item becomes infeasible, the team can discuss scope while protecting the goal. The team should not add unrelated work that undermines focus merely because a manager asked for it.

The Daily Scrum is for Developers to inspect progress toward the Sprint Goal and adapt the Sprint Backlog plan. It is not a daily report to the Product Owner. The Product Owner can answer product questions outside or within the event when helpful. If a new customer need changes the product direction, the Product Owner can discuss it with Developers rather than using the Daily Scrum to announce a new task list.

## Use the Retrospective to improve the way the team works

The Sprint Retrospective is an opportunity for the Scrum Team to inspect how the last Sprint went with regard to individuals, interactions, processes, tools, and the Definition of Done. The team identifies improvements. The Product Owner participates as a member of the Scrum Team, but should not use the event to rank people or demand individual utilization reports.

If the invoice team repeatedly discovers policy changes late, the retrospective may reveal that compliance specialists are not included in product conversations. The team can experiment with earlier policy review. The Product Owner can help make the relevant stakeholders accessible. The Developers can adjust their testing plan. The Scrum Master can help the team inspect whether the improvement works.

Events should be useful and focused. Repeatedly shortening or skipping them to create more “delivery time” can reduce opportunities to learn and adapt. A team can change how it conducts an event, but should preserve its purpose. If a meeting has become status theater, improve the conversation rather than remove product inspection.

:::predict Executives require a weekly status report. Must the Product Owner replace the Sprint Review?
No. The Product Owner can provide a concise update for the governance need while keeping the Sprint Review focused on inspecting the Increment and adapting product direction with stakeholders.
:::

:::exam-lens Match each event to its purpose
The Daily Scrum supports Developers’ plan toward the Sprint Goal. The Sprint Review inspects product outcomes with stakeholders. The Retrospective improves team effectiveness. Choose the event or conversation that supports the decision being made.
:::
