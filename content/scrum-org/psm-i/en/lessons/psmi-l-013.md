---
id: psmi-l-013
exam: psm-i
objective_ids:
- psmi-people-1
lang: en
title: Self-management under delivery pressure
summary: Self-management gives the team authority over how it organizes work within Scrum goals and constraints
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html?lang=en
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - they internally decide who does what, when, and how
- url: https://www.scrum.org/resources/characteristics-self-managing-scrum-teams
  title: Characteristics of Self-Managing Scrum Teams
  checked: '2026-12-13'
  expect:
  - self-managing teams determine what to do, when and how the work should be done and who does it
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

:::brief Delivery pressure tempts leaders to take back decisions
A regional hospital software team has two days left in a Sprint when its identity provider changes an API response. A department director asks the Scrum Master to assign the remaining work and promise a delivery date. The team must respond to the new evidence while preserving its Sprint Goal and taking responsibility for its own plan.
:::

## Support self-management inside clear boundaries

### What self-management means

Self-management means the Scrum Team internally decides who does what, when, and how. It does not mean that every person works alone or that the team can ignore product direction. The Product Owner owns decisions about product value and Product Backlog management. Developers create and adapt the Sprint Backlog plan. The Scrum Master is accountable for team effectiveness and helps the team improve its practices. These accountabilities coexist without creating a line manager inside the Scrum Team.

The team works within goals and constraints. The Product Goal gives a longer-term target. The Sprint Goal gives the current Sprint a coherent purpose. The Definition of Done sets a quality threshold. Security rules, legal obligations, and operational limits may also constrain implementation. Within those boundaries, the people doing the work are best placed to decide the implementation sequence, collaboration pattern, and technical approach. The team is responsible for making its plan visible and adjusting it as it learns.

Self-management is not a license for a stakeholder to assign an individual a task through a side channel. A stakeholder can explain a need, risk, or deadline to the Product Owner and team. The Product Owner considers value and orders the Product Backlog. During the Sprint, Developers collaborate with the Product Owner about scope changes when needed, while protecting the Sprint Goal. The team can renegotiate scope without transferring ownership of its plan to a manager.

### Goals, capacity, and boundaries

A Sprint Goal helps the team make choices when the original task sequence no longer fits. It is a single objective, not a checklist of every selected item. If the hospital team’s goal is to enable safe identity verification for a pilot ward, it can decide whether to test a compatible response adapter, update monitoring, or reduce a lower-value part of the planned scope. The team must be transparent about effects on the goal and quality. It should not claim success if required work fails the Definition of Done.

Capacity is an input to a forecast, not an individual quota. Developers consider past performance, upcoming availability, and the Definition of Done when forecasting work. If an engineer is pulled into a production incident, the team can revise its plan. A manager imposing the same number of tasks on each person hides the actual constraint and can encourage local optimization. The aim is a usable Increment and progress toward the goal, not equal task counts.

Cross-functionality describes the team’s collective skills, not a requirement that every member can perform every specialty. When the API change requires identity expertise, the team can pair with a specialist, ask for help, or develop missing knowledge. It remains accountable for creating value. A dependency outside the team is visible information to manage, not proof that the team should wait silently or that the Scrum Master should take over the work.

### The Scrum Master’s enabling stance

The Scrum Master serves by coaching the team in self-management and cross-functionality, helping it focus on valuable Increments, causing impediments to be removed, and ensuring Scrum events are productive. The stance is active but not controlling. In the hospital case, the Scrum Master can clarify the request, help the director speak with the Product Owner, expose a vendor dependency, and ask the team what evidence it needs. The Scrum Master should not allocate the adapter work to the most senior developer.

An impediment may require action beyond the team’s authority. For example, a security review queue could block deployment. The team identifies the impact and raises it transparently. The Scrum Master can work with the organization to remove the systemic delay. The team still decides how to adapt its own plan while waiting. Removing an obstacle does not mean removing accountability from the people doing the work.

Organizational leaders support self-management by setting clear outcomes and constraints, then allowing decisions close to the work. They may establish safety or regulatory standards. They should avoid prescribing every technical action or rewarding individual utilization at the expense of shared outcomes. If teams repeatedly lack access to a required test environment, the issue may be an organizational impediment that needs more than a meeting reminder.

### Inspect and adapt without hiding the trade-off

The Daily Scrum is for Developers to inspect progress toward the Sprint Goal and adapt their plan. It is not a report to the Scrum Master. Developers choose the structure, provided the event produces an actionable plan and stays focused on the goal. The team can coordinate again later for detailed design. The Sprint Backlog changes as more is learned, so a plan from Sprint Planning is not a frozen contract.

When scope pressure appears, make the trade-off explicit. A Product Owner may clarify which outcome matters most. Developers estimate the technical consequences and propose viable approaches. The team then updates its plan. If the goal becomes obsolete, the Product Owner may cancel the Sprint. That is a specific accountability, not a routine response to every surprise. Most changes should be addressed through collaboration while the Sprint continues.

Transparency matters because a status label can conceal risk. “In progress” does not tell stakeholders whether the identity provider test passed, whether the Increment meets the Definition of Done, or whether the goal remains feasible. A useful update names the observed fact, its effect, and the next decision needed. This makes inspection possible and gives the team room to adapt instead of defending a stale promise.

## Protect team autonomy while keeping risks visible

At the Daily Scrum, the Developers inspect the Sprint Goal and discover the new response field. They update the Sprint Backlog to show a spike for reproducing the change, a paired adapter task, and a test of the existing authentication flow. They ask the Product Owner whether the optional department dashboard can move out of the Sprint while keeping the pilot objective. The Product Owner confirms the dashboard is lower priority. The team decides who pairs, when to run the test, and how to keep the Increment releasable. The Scrum Master contacts the platform group to get a safe test tenant and helps the director understand the revised forecast. The team reports the risk and evidence, not an unsupported guarantee. If the pilot goal cannot be achieved without lowering quality, they make that fact visible and discuss options with the Product Owner.

| Situation | Team-owned choice | Scrum Master contribution |
|---|---|---|
| Unexpected API behavior | Developers reproduce and adapt the plan | Help obtain a test tenant and remove access barriers |
| Lower-value scope competes with the goal | Developers and Product Owner negotiate Sprint scope | Make the goal and trade-off visible |
| Security rule constrains deployment | Team follows the constraint and finds a compliant route | Work with the organization on the blocking review |

:::predict Who decides internally who does what, when, and how inside a Scrum Team?
Scrum Teams are self-managing, meaning they internally decide who does what, when, and how.
:::

:::warning Avoid rescuing the team with directive task assignment
- Assigning tasks to individuals because a deadline is close. Let Developers organize the work and make capacity visible.
- Treating the Sprint Backlog as fixed after Planning. Update it when inspection changes the best plan.
- Confusing self-management with absence of accountability. Keep the Sprint Goal, Definition of Done, and Product Goal visible.
- Letting a stakeholder insert urgent work directly into a developer’s queue. Bring the request to the Product Owner and discuss its effect.
- Using individual utilization as the main success measure. Inspect outcomes, quality, and progress toward the goal.
:::

:::exam-lens Recognize what self-managing Scrum Teams decide internally
- Distinguish team-owned decisions about who, when, and how from Product Owner accountability for value and ordering.
- Choose an enabling Scrum Master response that develops team self-management.
- Use the Sprint Goal and Definition of Done to reason about adaptation under pressure.
- Recognize that Developers update their Sprint Backlog plan during the Sprint.

Key takeaways:

- Self-management gives the team authority over how it organizes work within Scrum goals and constraints.
- The Product Owner orders work and collaborates on scope; Developers own the Sprint plan.
- The Scrum Master enables effectiveness and removes impediments without assigning the team’s tasks.
- Visible evidence lets the team adapt while maintaining quality.
:::
