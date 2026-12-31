---
id: pspo-l-11
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-framework-1
lang: en
title: Use empiricism to make a product decision
summary: Turn product observations into transparent inspection and a timely adaptation.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - Scrum is founded on empiricism
  - Transparency enables inspection
- url: https://www.scrum.org/pathway/product-owner-learning-path
  title: Product Owner Learning Path
  checked: '2026-12-31'
  expect:
  - Empiricism
  - Product Value
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Ticket volume changes after a search update
A help desk product team releases a new search experience. Over the next two weeks, reported tickets rise from 240 to 310. One manager says the search update caused confusion. Another says that new customers started using the product. The Product Owner must decide whether to roll back the change, improve search, or inspect the evidence first.
:::

## Empiricism starts with what can be observed

Scrum is founded on empiricism: knowledge comes from experience and decisions are based on what is observed. Scrum uses transparency, inspection, and adaptation as its empirical pillars. These pillars are connected. If people cannot see the relevant state, inspection is weak. If inspection is weak, adaptation may respond to a false story rather than a real condition.

The ticket count is an observation, but it does not explain the cause. The increase might follow the search release, new customer onboarding, a change in ticket classification, or an outage in another service. The Product Owner should resist turning correlation into certainty. The team needs enough context to choose a responsible next step.

Transparency does not mean publishing every raw record to every person. It means making the important state of the product and work understandable to those who need to inspect and adapt. For this case, the team may need clear definitions for “search-related ticket,” a time comparison, customer counts, and a view of the affected search queries. Privacy and access controls still apply.

## Inspect the evidence that supports the decision

The Product Owner can first ask whether the ticket categories changed during the two weeks. If a form update made it easier to report issues, more tickets may represent better visibility rather than a worse product. The team can compare ticket counts per active user, inspect the topics, and review whether customers are failing to find known content.

Suppose weekly active users grew from 4,000 to 5,600 while tickets grew from 240 to 310. The raw count increased about 29 percent, while active users increased 40 percent. Tickets per 1,000 active users fell from 60 to about 55. That may be a favorable signal, but it is not conclusive. The customer mix could have shifted, or tickets may be more severe despite being less common.

| Observation | Rate per 1,000 users | Possible interpretation |
|---|---:|---|
| 240 tickets among 4,000 users | 60 | Earlier comparison point |
| 310 tickets among 5,600 users | About 55 | Fewer tickets per active user |
| 90 tickets tagged “search” | About 16 | Search may still be a concentrated issue |
| 34 search tickets show zero results | About 6 | Index coverage may need inspection |

The calculation changes the question. Rather than immediately reverting, the team can inspect whether the rise is concentrated in search, whether zero-result queries increased, and which user groups are affected. A metric should help select an investigation, not substitute for one.

The Product Owner should work with Developers to inspect the product and its behavior. Support teams can provide context about reported issues. Customers can explain what they attempted. If the team has an Increment that can be inspected, a Sprint Review can help the Scrum Team and stakeholders discuss outcomes and changes in the environment.

## Move from inspection to adaptation

Adaptation means changing course when evidence indicates that the current process or product is not meeting expectations. In this case, the team may need to improve index coverage, adjust ranking, or undo a harmful change. The decision should match the evidence and the cost of waiting.

A severe defect that blocks users may justify immediate action. The team does not need to wait for a scheduled review if urgent response is warranted. A smaller pattern with unclear cause may call for investigation before a broad rollback. The Product Owner can discuss product options and order the Product Backlog. Developers decide how to implement an adaptation and maintain a usable Increment.

An adaptation should have a purpose and a way to inspect its effect. If the team changes ranking for zero-result queries, it should observe whether those searches produce useful results and whether other queries regress. If the search update is rolled back, inspect whether customer behavior and ticket patterns change. Otherwise the team can repeat a change without learning.

## Keep the evidence honest

Data quality limits what the team can conclude. Ticket tags may be incomplete. Some customers may use chat instead of tickets. Active users may include trial accounts that never search. The team should report these limitations alongside the trend. A precise chart with a weak definition can mislead more than a rough but honest observation.

The team should also avoid setting a target that creates harmful incentives. If a product manager is rewarded for reducing ticket count, support staff may discourage reporting. A better product outcome may combine search success, user task completion, issue severity, and customer feedback. The measures should be chosen for the decision, not to produce a favorable status.

Transparency can surface uncomfortable facts. If the search update introduced a defect, show it and address it. If the cause is uncertain, say that. Product work depends on a shared picture of reality. An optimistic status report is not useful if it prevents the team from adapting.

## Use the Scrum artifacts to support transparency

The Product Backlog should reflect current product needs and be understandable to stakeholders. The Sprint Backlog is the Developers’ plan for the Sprint and should evolve as they learn. The Increment is the usable result that can be inspected. Each artifact has a commitment that helps focus discussion: Product Goal, Sprint Goal, and Definition of Done.

These artifacts are not interchangeable. The Product Backlog is not a detailed task plan for the Sprint. The Sprint Backlog is not a management promise to deliver every selected item. The Increment is not a presentation of work that fails the Definition of Done. When the ticket report indicates a problem, make the issue visible in the appropriate product work and preserve a clear account of quality and progress.

:::predict Tickets rise 29 percent, but active users rise 40 percent. Should the Product Owner roll back search immediately?
Not from those two counts alone. Inspect normalized rates, issue severity, search-specific evidence, and possible data changes. If evidence shows a severe defect, act promptly. Otherwise choose a focused investigation before making a broad change.
:::

:::exam-lens Follow transparency, inspection, adaptation
A useful answer identifies an inspectable state, examines evidence and its limitations, and adapts based on what the team learns. Avoid an immediate product decision based only on an unexplained metric or stakeholder opinion.
:::

## Choose a proportionate response

The right response depends on the severity and confidence of the signal. If the search update prevents users from finding critical help during an outage, the Product Owner and Developers should address it promptly. If the evidence is a modest rise in an ambiguous category, a targeted investigation may be safer than a full rollback. In either case, state what evidence supports the action and what result will be inspected afterward. A response without a follow-up measure risks repeating the same argument at the next review.
