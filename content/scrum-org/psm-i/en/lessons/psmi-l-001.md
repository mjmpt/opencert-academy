---
id: psmi-l-001
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-framework-1
lang: en
title: Make work and evidence transparent
summary: Use transparency to create a shared, inspectable picture of work and outcomes.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - The emergent process and work must be visible
  - Transparency enables inspection
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies (Scrum.org)
  checked: '2026-12-13'
  expect:
  - based on empiricism, self-management, and continual improvement
  - Understanding and Applying the Scrum Framework
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Patient portal review exposes hidden verification work
A regional health services team maintains a patient appointment portal. At the Sprint Review, leaders see a polished search screen and hear that the team is nearly finished, but the live service still fails for users who need accessible navigation. The work board marks the feature complete because coding ended, while testing and accessibility review remain undocumented. The Scrum Master helps the team make the actual state and its quality evidence visible so everyone can inspect the same situation.
:::

## Build shared transparency around artifacts and evidence

### Transparency is a condition for useful decisions

Scrum is founded on empiricism: people make decisions from what they observe and learn through experience. Empiricism does not mean collecting every possible metric. It means making the important state of the work understandable enough to guide a decision. A stakeholder cannot sensibly assess progress if the board hides unfinished verification. Developers cannot adapt a plan if a dependency or impediment is known only to one person. A Product Owner cannot order upcoming work well if feedback from users is filtered into optimistic status labels.

Transparency is one of Scrum's three empirical pillars, alongside inspection and adaptation. It supports the other two. Inspection without a credible view of the product, progress, and process can mislead people. The Scrum Guide says important decisions are based on the perceived state of the three formal artifacts. These artifacts are the Product Backlog, Sprint Backlog, and Increment. Their commitments are respectively the Product Goal, Sprint Goal, and Definition of Done. The artifacts and commitments create shared reference points, not paperwork for its own sake.

Transparency is not achieved by making a dashboard public while leaving its meaning ambiguous. A metric such as “90 percent complete” needs a clear definition. Does it mean code written, acceptance evidence available, or work meeting the Definition of Done? Different interpretations invite conflicting decisions. A transparent team exposes the evidence, the remaining uncertainty, and the agreed meaning of its indicators. Stakeholders can then challenge assumptions without needing private explanations from a single developer.

### Make quality and progress inspectable

The Definition of Done provides a shared description of the state an Increment must reach to meet product quality measures. If work does not meet it, that work is not part of the Increment. A team that reports partial work as finished weakens transparency and may cause stakeholders to plan around value that cannot be used. The issue is not that every intermediate detail must be shown. It is that the shared artifact should not imply a stronger state than the evidence supports.

A Sprint Backlog is a plan by and for the Developers. It is updated as more is learned and should be detailed enough to support inspection of progress toward the Sprint Goal. The team may choose a board, a digital workflow, or another suitable representation. Scrum does not prescribe a particular tool or board design. The Scrum Master can help people identify whether the chosen representation makes work, dependencies, and impediments understandable.

Transparency also includes making the product outcome available for inspection. At the Sprint Review, the Scrum Team and stakeholders examine the outcome and changes in the environment. The event is more than a slide presentation. If a capability cannot be used or its limitations are hidden, attendees cannot make a grounded decision about what to do next. Honest communication of incomplete work is more useful than a confident status report that obscures risk.

### Evidence has limits

A transparent observation is not automatically a complete explanation. A rise in support tickets might be caused by a product defect, an increase in user adoption, a policy change, or a reporting change. The team should show the data and its limitations instead of claiming a cause before investigating. Empirical work uses observations to guide learning, while remaining open to revising an interpretation.

Teams often create local practices that support transparency, such as a work-in-progress board, a deployment log, or a visible test report. These can be valuable, but they do not replace Scrum's defined artifacts or events. A separate status meeting should not become a substitute for keeping the Sprint Backlog current or discussing the product with stakeholders at the Sprint Review. The goal is shared understanding that supports action, not the accumulation of status rituals.

| Information | Transparent evidence | Misleading substitute |
|---|---|---|
| Work state | Items visibly meet the team's Definition of Done | A completion percentage with no agreed definition |
| Sprint progress | Developers inspect progress toward the Sprint Goal | Individual utilization rankings |
| Product outcome | Stakeholders inspect usable results and limitations | Slides describing features that cannot be used |
| Product direction | Product Goal and ordered Product Backlog are understood | A private roadmap known only to managers |

## Apply the Definition of Done during the portal review

The appointment team agrees that a portal improvement is Done only when the change is integrated, automated checks pass, and the accessibility review is complete. These are local quality measures chosen for the product, not a universal Scrum checklist. During work, the team updates its Sprint Backlog to show one item awaiting accessibility review. It does not mark the item Done merely because the interface code has merged.

At the Sprint Review, the team shows the working search flow, demonstrates keyboard navigation, and explains that screen-reader verification is still incomplete. Stakeholders inspect the result and discuss whether the remaining work affects the next decision. Because the item has not met the Definition of Done, the team does not present it as part of the Increment. If the Sprint Goal remains achievable, the Developers and Product Owner can discuss scope adjustments while preserving that goal. The team records learning in the Product Backlog where appropriate.

A simple evidence note can help distinguish observation from interpretation:

```text
Observation: 14 of 30 sampled users reached the final appointment step.
Limit: The sample covers one clinic and two weekdays.
Open question: Did the new search filter cause abandonment?
Next inspection: Compare completion with the prior flow and observe users.
```

This note does not prove why users stopped. It makes the observation and its limits available for inspection. The team can then decide whether a small experiment or additional data is needed. If later evidence changes the explanation, the team should update its view instead of defending an earlier guess.

The Scrum Master can support transparency by asking neutral questions: “What evidence supports this status?” “What does Done mean for this item?” “Who has not seen this constraint?” These questions invite the team to improve visibility without taking over its plan. The Developers remain accountable for the Sprint Backlog and for instilling quality by adhering to the Definition of Done. The Product Owner owns keeping the Product Backlog transparent, visible, and understood.

:::predict A board shows an appointment feature as 90 percent complete because coding finished, but accessibility review has not started. Is that item part of the Increment?
No. Until work meets the agreed Definition of Done, it is not part of the Increment and should not be reported as finished.
:::

:::warning Avoid status theater that hides incomplete work
- **Reporting activity as value.** Count completed outcomes and their usable state, not meetings held or code lines written.
- **Treating a board as transparency by itself.** Agree on what columns and labels mean, then keep them current.
- **Hiding unfinished verification.** Show the remaining work and explain whether the item meets the Definition of Done.
- **Presenting a metric without its limits.** State the sample, time period, and uncertainty before drawing a conclusion.
- **Confusing local practices with Scrum requirements.** Use tools that help, while preserving the purposes of the artifacts and events.
:::

:::exam-lens Test whether an artifact truly reflects reality
- Explain why transparency must precede meaningful inspection.
- Recognize how artifact commitments support shared understanding.
- Distinguish evidence about an outcome from an unsupported interpretation.
- Identify when a status representation hides unfinished work or quality concerns.

Key takeaways:

- Empiricism bases decisions on observation and experience.
- Transparency makes work, outcomes, and relevant uncertainty understandable.
- Inspection can mislead when artifacts do not reflect the real state.
- A Product Backlog, Sprint Backlog, and Increment each have a commitment.
- Work that does not meet the Definition of Done is not part of the Increment.
:::
