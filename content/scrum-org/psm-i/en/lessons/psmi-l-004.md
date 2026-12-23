---
id: psmi-l-004
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-framework-2
lang: en
title: Balance the values in everyday team decisions
summary: Recognize value tensions and turn them into collaborative, accountable choices.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - The Scrum Team commits to achieving its goals
  - members respect each other to be capable, independent people
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies (Scrum.org)
  checked: '2026-12-13'
  expect:
  - self-management, and continual improvement
  - The competencies and their Focus Areas apply to the Scrum Team
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Competing priorities stretch focus and commitment
A subscription company is improving its account recovery flow after customers report that support calls take too long. During Sprint Planning, the Product Owner proposes a broad rewrite, while Developers believe a smaller change can test the main assumption. A sales leader also requests that the team add an unrelated promotion before the quarter ends. The team must preserve a useful focus while respecting new information and making a realistic plan together.
:::

## Balance all five Scrum values in daily choices

### Values can pull in different directions

Commitment, Focus, Openness, Respect, and Courage are not independent slogans. Real choices often require the team to express several at once. Commitment to a Sprint Goal should not be used to reject new evidence automatically. Openness about a new risk should not become an excuse to abandon all work without inspection. Respect for a stakeholder does not require accepting every request. Courage can mean asking a senior person to explain the evidence behind a deadline, while respect shapes how that question is asked.

A value tension is a signal to make the reasoning visible. If an urgent request threatens focus, the team can explain the Sprint Goal and discuss the request with the Product Owner. The team records product work in the Product Backlog, whose content and ordering the Product Owner manages. The team should not create a hidden queue of executive requests that bypasses shared ordering. The Product Owner can consider new information and adjust order, while the Developers manage the Sprint plan in collaboration with the Product Owner.

### Self-management is bounded by purpose

Scrum Teams are self-managing: internally they decide who does what, when, and how. That is not unrestricted independence from product goals or quality. The Product Owner is accountable for maximizing product value, and Developers are accountable for creating a plan for the Sprint and instilling quality by adhering to the Definition of Done. The Scrum Master helps establish Scrum and improve team effectiveness. Respecting these boundaries allows the team to make decisions close to the work without erasing accountability.

Self-management is visible when team members discuss their skills and capacity, choose a workable approach, and adjust as they learn. A manager assigning every task by name can reduce ownership and block the team's ability to respond to new information. At the same time, a team that refuses to explain its choices or make progress visible is not using self-management as a reason to avoid collaboration. Transparency lets stakeholders understand the state of work and contribute relevant context.

### Values support useful disagreement

Disagreement can reveal different assumptions. A Product Owner may optimize for reducing support volume. Developers may see account takeover risk in a proposed shortcut. A sales leader may value campaign timing. Rather than vote based on seniority or split the difference without evidence, the team can clarify the desired outcome, inspect available data, and identify a small experiment. This approach supports openness and respect while keeping focus on a product goal.

Commitment is often misunderstood as a guarantee of output. A Sprint Goal is a commitment by Developers, but it gives flexibility in the exact work needed to achieve it. If work differs from expectations, the Developers collaborate with the Product Owner to negotiate Sprint Backlog scope without affecting the Sprint Goal. Commitment therefore coexists with adaptation. The team can be accountable and still update a forecast when new evidence appears.

The values also help a team respond to failure. Blaming the person who made a mistake encourages concealment. Respectful, open examination asks what conditions made the error likely and what can be improved. Courage helps the team discuss uncomfortable causes, while commitment supports following through on a meaningful improvement. A Retrospective is an opportunity to inspect how the Sprint went and plan ways to increase quality and effectiveness. It should produce learning rather than a list of vague complaints.

| Decision pressure | Values to make visible | Accountable next move |
|---|---|---|
| New request competes with the Sprint Goal | Focus, Openness, Respect | Discuss impact with Product Owner and adapt scope carefully |
| Forecast becomes unrealistic | Commitment, Courage, Openness | Explain evidence and revise the forecast |
| Technical risk is disputed | Respect, Courage, Focus | Inspect the risk and test the smallest useful assumption |
| A mistake recurs | Openness, Respect, Commitment | Examine conditions and follow through on an improvement |

## Keep self-management anchored to team purpose

The account recovery team reviews support tickets and finds that customers most often fail at a confusing identity verification step. The Product Owner suggests rewriting the whole flow. Developers propose changing the wording and adding a clearer retry path first, then observing completion rates. The sales leader's promotion request is acknowledged, but the team asks the Product Owner to evaluate it against the current Product Goal and Product Backlog order.

During planning, the Scrum Team agrees on a Sprint Goal: “Help customers recover access without avoidable support intervention.” Developers select the work they believe can advance that goal and create a Sprint Backlog plan. They do not promise every desired item. They explain that the smaller change will test whether confusion is the main cause, while security review remains part of quality. The Product Owner can bring customer evidence and clarify value trade-offs. Developers retain discretion over how to deliver the work.

Mid-Sprint, a security analyst finds that the new retry path could expose whether an account exists. Developers make the concern visible and inspect it with the analyst. They adapt their plan to test a response that does not reveal account status. The team remains focused on the goal, but changes the implementation approach. If this work makes the Sprint Goal unattainable or invalid, the team discusses that honestly. The Product Owner may cancel the Sprint only if the Sprint Goal becomes obsolete.

At the end of the Sprint, the team reviews the outcome with stakeholders. It shares the result and any limits in the evidence, such as a small sample size. At Retrospective, the Developers discuss why security review happened late and choose to include the analyst in refinement for related work. The next Sprint can inspect whether that change improved collaboration. The team does not turn a single improvement into a permanent rule without checking its effect.

A short facilitation structure can keep disagreement productive:

```text
Goal: What outcome are we trying to improve?
Evidence: What have we observed, and what remains uncertain?
Options: What small, safe choices could move us toward the goal?
Accountability: Who owns the decision and the next inspection?
```

This structure is a practical aid, not a prescribed Scrum event or required template. It reminds participants to connect opinions with an outcome and evidence. It also makes clear when the conversation needs a Product Owner decision about value and ordering, or a Developers' decision about their plan and implementation. The Scrum Master can facilitate the discussion without taking the decision away from those accountabilities.

:::predict Why can extreme focus without openness hurt a Scrum Team during a Sprint?
If Developers keep heads down on planned tasks while hiding emerging blockers or changing evidence, the team loses its ability to adapt together.
:::

:::warning Avoid weaponizing one value against another
- **Treating a value as a trump card.** Explain how the choice supports several values and the Scrum goal.
- **Assuming self-management means no stakeholder input.** Make decisions visible and invite useful context while the team manages its work.
- **Equating commitment with fixed scope.** Preserve the Sprint Goal and negotiate scope when learning changes the plan.
- **Resolving disagreement by rank.** Clarify evidence, assumptions, and who owns the decision.
- **Turning every retrospective idea into policy.** Choose an improvement, then inspect whether it helped.
:::

:::exam-lens Weigh focus, openness, courage, respect, and commitment together
- Apply more than one Scrum value to a realistic team decision.
- Identify the boundary between Product Owner and Developers' accountabilities.
- Distinguish commitment to the Sprint Goal from fixed output.
- Choose an open, respectful response to disagreement and new risk.

Key takeaways:

- Values guide behavior together and can be balanced in difficult choices.
- Self-management gives the team authority over how it organizes work within Scrum accountabilities.
- The Product Owner orders work; Developers create and adapt the Sprint plan.
- New evidence can change scope while the Sprint Goal remains the focus.
- A useful improvement is specific enough to inspect for effect later.
:::
