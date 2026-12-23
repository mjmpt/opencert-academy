---
id: psmi-l-014
exam: psm-i
objective_ids:
- psmi-people-1
lang: en
title: Shared ownership across skills and dependencies
summary: Self-management is shared responsibility for the plan and the Increment
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html?lang=en
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - Creating a plan for the Sprint, the Sprint Backlog
- url: https://www.scrum.org/resources/professional-scrum-competency-developing-people-and-teams
  title: Developing People and Teams competency
  checked: '2026-12-13'
  expect:
  - team development is not only the responsibility of the Scrum Master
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

:::brief Skill bottlenecks slow flow across a shared team
A small payments company has a Scrum Team with backend, accessibility, and test expertise. Only one person understands the settlement simulator, and that person is away during a critical Sprint. Work is accumulating in review, while a product manager asks the Scrum Master to create a specialist queue. The team needs to organize around the Sprint Goal and reduce its dependence on one person.
:::

## Build shared ownership across skills and dependencies

### Self-management is a team capability

A self-managing team does not merely distribute tickets. It makes choices about work together and remains accountable for the Increment. A board full of individually assigned tasks may still conceal a handoff system in which work waits for a single specialist. The Scrum Team can inspect that flow and decide how to collaborate. The useful question is not whether every person is busy, but whether the team can make progress toward its goal and finish work to the Definition of Done.

Cross-functional means the team collectively has the skills needed to create value. It does not require identical skill sets or an absence of outside dependencies. Specialized knowledge may be deep, and some work can involve training, pairing, review, or external consultation. The team should make the limitation transparent and decide how to address it. A Scrum Master can coach toward shared learning and help the organization remove barriers to skill development.

Team members are professionals capable of making decisions close to the work. A self-managing team may decide that one person leads a task, that two people pair, or that work is split differently. The Scrum Master need not avoid all suggestions, but should use questions and facilitation to help the team understand consequences and choose. A preassigned rotation imposed without context can be as counterproductive as a permanent specialist queue.

### Managing work rather than optimizing individual utilization

Work in progress creates coordination and review demand. When several items are started but none meet the Definition of Done, the team has activity without usable value. Developers can choose to swarm on the oldest blocked item, pair a specialist with a colleague, or pause new starts until review catches up. The Sprint Backlog is a visible plan, not a contract that every item must remain assigned to its original owner.

No Scrum rule prescribes a specific WIP limit, pairing method, board column, or skill matrix. These are possible techniques. The team can try one, inspect its effect, and adapt. A practice is useful if it helps the team make progress and maintain quality in its context. Calling a practice mandatory Scrum can hide that it is a local experiment and make the team less able to improve it.

Capacity should reflect real availability. If the only simulator expert is away, the team should not forecast as if that person were present. It can select a smaller set of work, acquire knowledge, or work on another part of the goal. When work is partially complete, Developers can discuss with the Product Owner whether to change scope while preserving the goal. Transparency protects trust better than quietly carrying unfinished items across the Sprint boundary.

### Dependencies and organizational support

A team can be accountable for product-related work while still needing an external service, compliance decision, or subject matter expert. The dependency should be described in concrete terms: what decision is needed, by whom, by when, and what work is affected. This turns “blocked” into information the team and organization can act on. The Scrum Master can help people coordinate across organizational boundaries and address recurring constraints.

Escalation does not have to mean asking a manager to dictate a solution. It can mean making the cost of a queue visible, requesting a stable test environment, or agreeing on a way to consult specialists sooner. The Scrum Team remains responsible for its own work, while leaders are responsible for conditions they control. A healthy response reduces recurring friction instead of making the Scrum Master a permanent dispatcher.

If several teams work on one product, the Scrum Guide says they share the same Product Goal, Product Backlog, Product Owner, and Definition of Done. That provides a common basis for coordination. Creating a specialist sub-team that receives work from each Scrum Team can introduce another queue and obscure accountability. The team structures and product arrangements should support integrated value rather than functional silos.

### Learning while delivering

Learning can happen through the work itself. Pairing on a simulator test can produce a passing test and transfer enough understanding for future maintenance. A short knowledge session may help, but should be connected to an actual need rather than treated as proof of cross-functionality. The team can define a small experiment, such as having a second person reproduce one scenario, and inspect what remains difficult.

The Definition of Done still applies during an experiment. A partially understood change is not automatically a usable Increment. If validation or review remains incomplete, the team must be honest about that state. It can slice work so a smaller verified outcome is possible, or defer it. Quality cannot be traded away by relabeling unfinished work as complete.

Improvement is shared. The Scrum Master has a specific accountability for team effectiveness, but team development is not solely that person’s job. Developers can offer help, ask for review, and improve practices. The Product Owner can clarify value and trade-offs. Managers can make time for learning and remove policies that punish collaboration. Self-management is strengthened when the entire environment supports ownership.

## Optimize for completed outcomes over individual utilization

The team reviews its Sprint Goal and current flow. It sees four settlement items waiting for simulator validation and one accessibility defect that blocks acceptance. Developers agree to stop starting new settlement items for the morning. The available test specialist pairs with a backend developer on the oldest item, narrating the test setup and failure signals. Another developer takes the accessibility defect because completing it unblocks a usable Increment. The team records simulator access as an organizational dependency and asks the platform group for a stable test account. The Product Owner helps decide whether a lower-value report can move out if the dependency persists. At the end of the day, the team checks whether the second developer can run one scenario independently. It updates the Sprint Backlog and forecast based on observed progress, not the original optimistic assumption.

| Situation | Team-owned choice | Scrum Master contribution |
|---|---|---|
| One specialist owns every review | Team chooses pairing or shared review for the next item | Help remove access and scheduling constraints |
| Many started items wait for validation | Developers decide to finish the oldest valuable work first | Make flow and impediments visible |
| External simulator is unreliable | Team records the dependency and adapts its plan | Coordinate an organizational fix |
| A learning task risks displacing delivery | Team selects a small work-linked experiment | Support improvement while preserving focus |

:::predict What does it mean for a Scrum Team to be cross-functional?
Members have all the skills necessary to create value each Sprint, without implying that every individual holds every single skill.
:::

:::warning Avoid creating permanent sub-teams or single points of failure
- Creating a specialist queue as a permanent fix. Inspect the cause and improve shared capability where practical.
- Assuming cross-functional means every person has every skill. Focus on the team’s collective ability to create value.
- Starting more work to keep each specialist busy. Consider finishing and validating work already in progress.
- Treating an external dependency as an excuse to stop communicating. State the needed decision and its impact.
- Marking work done before it meets the Definition of Done. Keep quality criteria transparent.
:::

:::exam-lens Explain why cross-functionality supports self-management
- Explain how the team decides how work is organized and how it can improve capability.
- Distinguish a local technique such as pairing from a rule required by Scrum.
- Recognize how organizational impediments affect a team’s ability to self-manage.
- Apply transparency and the Definition of Done when work is blocked or incomplete.

Key takeaways:

- Self-management is shared responsibility for the plan and the Increment.
- Cross-functionality is a collective skill set, not interchangeable specialists.
- Teams can inspect WIP and experiment with collaboration techniques.
- The Scrum Master enables improvement and addresses impediments without owning every coordination task.
:::
