---
id: psmi-l-020
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-products-4
lang: en
title: Use stakeholder input to improve product decisions
summary: Engage customers and stakeholders so inspection produces evidence, learning, and useful backlog adaptation.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide, Sprint Review and Product Owner
  checked: '2026-12-13'
  expect:
  - The purpose of the Sprint Review is to inspect the outcome
  - inspect the outcome of the Sprint
  - facilitating stakeholder collaboration
- url: https://www.scrum.org/professional-scrum-competencies
  title: Professional Scrum Competencies, Managing Products with Agility
  checked: '2026-12-13'
  expect:
  - stakeholders, and users
  - The value of the product is measurable
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Conflicting stakeholder requests pull the roadmap apart
A public benefits team releases a new application status page. At Sprint Review, case workers praise the faster view, applicants report that the labels are unclear, and the call center says the page omits appeals. A director asks the Scrum Master to collect one agreed requirement before the next Sprint.
:::

## Engage stakeholders to strengthen product decisions

### Stakeholders inform product choices

A product has a clear goal, stakeholders, and users. Stakeholders can include people who fund, operate, govern, support, or depend on a product. Customers and users may overlap with those groups, but the terms are not interchangeable in every setting. A case worker uses the benefits status page; a compliance officer may govern retention; a director may sponsor the service. Each sees different consequences and brings different evidence.

The Scrum Team is responsible for product-related activities, including stakeholder collaboration, verification, operation, and research. The Product Owner represents stakeholder needs in the Product Backlog and remains accountable for its management. The Scrum Master facilitates stakeholder collaboration as requested or needed and helps remove barriers between stakeholders and Scrum Teams. The Scrum Master does not take over the Product Owner’s decisions or promise delivery on behalf of Developers.

Stakeholder engagement is not a vote on a feature list. It is a way to make the product’s results and context inspectable. Ask what users are trying to accomplish, what is preventing that outcome, and what evidence would show improvement. A stakeholder’s requested solution is a hypothesis. “Add a red warning banner” might represent a concern about missed appeal deadlines. The team can investigate the underlying need and compare possible responses.

### Sprint Review supports inspection and adaptation

The Sprint Review gives the Scrum Team and key stakeholders a chance to examine the Sprint outcome and decide what adjustments may help. They discuss progress toward the Product Goal, what was accomplished, and changes in the environment. Together, they use that evidence to choose useful next steps. The Product Backlog may change as new opportunities emerge. A Sprint Review should not be reduced to a one-way presentation or a sign-off gate.

A useful review makes the Increment available for inspection and invites concrete feedback. “Do you like it?” often yields polite approval. Better prompts connect to observable work: “Can an applicant identify whether a document is still needed?” or “Which status wording led to a call?” If a stakeholder has no direct product access, use a representative flow or evidence from real operations while protecting private information. The purpose is to learn, not to stage a performance.

Not every request should change the current Sprint. While the Sprint runs, protect its goal. Developers and the Product Owner can agree on a scope change when evidence changes what work will support that goal. A newly discovered issue can be discussed promptly. The Scrum Team considers whether it changes the Sprint Goal, how to respond, and what belongs in the Product Backlog. Only the Product Owner can cancel a Sprint, and only when its goal becomes obsolete.

### Make collaboration accessible and purposeful

Stakeholders may have unequal access to the team. A small group of frequent attendees can unintentionally dominate while people who use assistive technology, work different shifts, or handle edge cases remain unheard. The team can vary how it gathers evidence: product observation, support trends, interviews, service metrics, or a review session. These are tactics, not extra Scrum events. Choose methods that fit the product and make assumptions visible.

The Product Owner is one person, not a committee. Multiple stakeholders can explain different goals, constraints, or risks. The Product Owner synthesizes that input into transparent Product Backlog choices. The team should explain what it learned and what will happen next, while avoiding promises unsupported by capacity or evidence. If a concern is not selected immediately, record its reasoning and when it may be revisited.

| Situation | Useful engagement | Scrum distinction |
|---|---|---|
| Users struggle with a label | Observe task completion and ask where meaning breaks down | Evidence informs Product Backlog choices |
| Sponsor requests a feature | Clarify desired outcome, urgency, and trade-offs | Sponsor does not directly order Developers’ work |
| Review reveals a changed regulation | Inspect impact and discuss adaptation | Review is collaborative, not approval-only |
| One stakeholder dominates | Invite missing user and operational perspectives | Scrum does not prescribe one research technique |
| Sprint concern appears mid-cycle | Discuss impact on Sprint Goal with Product Owner | Scope may be renegotiated without endangering the goal |

## Keep Sprint Review collaboration focused and accessible

For the benefits status page, the Scrum Master first clarifies the director’s request: “one agreed requirement” could hide meaningful differences in applicant, case worker, and compliance needs. The Scrum Master helps arrange a short session with representatives, but does not ask them to vote on the backlog. The Product Owner participates to understand outcomes and make product choices.

The team reviews a safe demonstration using sample records. It asks an applicant representative to locate the next action, a case worker to explain the status wording, and support staff to identify common confusion. The team also examines anonymized call categories. The evidence shows that “Pending” covers two states: waiting for an agency review and waiting for an applicant document. Users cannot tell who must act next.

At Sprint Review, the Developers show the completed status page and the Scrum Team and stakeholders discuss outcomes and changes. They discover that the missing appeals path is more consequential than the director’s requested color change. The Product Owner updates and orders backlog items: clarify actor and next action in each status; then investigate how appeal information should be presented. The details are refined with Developers, and estimates or sizing remain with those who do the work.

An example item might state:

```text
Outcome: Applicants can tell whether they need to act next.
Evidence: In moderated checks, 4 of 6 applicants chose the wrong next step.
Question: Can the page distinguish agency review from missing documents?
Constraint: Do not expose case details to an unauthenticated visitor.
```

The outcome and question invite learning rather than dictate a design. The security constraint is important context, but the example is not a substitute for the team’s Definition of Done or applicable policy. The team can test alternate wording in a later Increment and inspect whether applicants identify the correct next action. If new evidence changes the order, the Product Owner makes that change visible.

If the missing appeals information is found during an active Sprint, first inspect whether it endangers the Sprint Goal. The Product Owner and Developers can clarify or renegotiate scope while preserving the goal. The Scrum Master can facilitate the conversation and remove an organizational barrier, such as a blocked compliance contact. If the goal is obsolete, the Product Owner may cancel the Sprint. A stakeholder cannot cancel it by issuing a new request.

:::predict Two executives give conflicting priorities during a Sprint Review. Who makes the final ordering decision for the Product Backlog?
The Product Owner is accountable for effective Product Backlog management, including ordering items to maximize product value, informed by stakeholder input.
:::

:::warning Avoid letting the loudest stakeholder override backlog ordering
- **Using Sprint Review as a demo and approval meeting.** Use the event to inspect outcomes with stakeholders and consider adaptations.
- **Taking a requested solution at face value.** Understand the need and evidence before deciding what product change is useful.
- **Letting a stakeholder direct Developers.** Stakeholders provide input; the Product Owner manages and orders the backlog.
- **Promising a date during feedback.** Explain the next decision and let the team forecast through its Scrum work.
- **Changing Sprint scope without considering the goal.** Clarify or renegotiate scope with the Product Owner while protecting the Sprint Goal.
:::

:::exam-lens Distinguish stakeholder input from Product Owner accountability
- Explain how stakeholders and customers contribute evidence and feedback.
- Identify Sprint Review as a collaborative inspection and adaptation event.
- Distinguish the Scrum Master’s facilitation from the Product Owner’s accountability.
- Decide how new information affects the Product Backlog and, during a Sprint, the Sprint Goal.

Key takeaways:

- Stakeholders bring distinct user, operational, governance, and business perspectives.
- Product decisions use evidence about outcomes, not popularity votes.
- Sprint Review inspects results and context and supports future adaptation.
- The Product Owner retains ownership for backlog choices; the Scrum Master facilitates collaboration.
- During a Sprint, discuss new information while protecting the Sprint Goal.
:::
