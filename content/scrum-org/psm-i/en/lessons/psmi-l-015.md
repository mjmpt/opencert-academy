---
id: psmi-l-015
exam: psm-i
objective_ids:
- psmi-people-2
lang: en
title: Facilitation for decisions and participation
summary: Good facilitation makes purpose and decision boundaries clear
origin: ai-draft
sources:
- url: https://www.scrum.org/resources/professional-scrum-competency-developing-people-and-teams
  title: Developing People and Teams competency
  checked: '2026-12-13'
  expect:
  - encourages participation, ownership and creativity by all involved
- url: https://www.scrum.org/pathway/scrum-master/developing-people-and-teams/facilitating
  title: 'Scrum Master Learning Path: Facilitation'
  checked: '2026-12-13'
  expect:
  - what facilitation is, facilitation principles, skills and traits of a facilitator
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

:::brief A tense retrospective stalls on blame and silence
A public transit agency’s Scrum Team is reviewing a proposed service alert. At the Sprint Review, operations staff dominate the discussion, while a screen-reader user representative and two Developers have not spoken. The group is debating implementation details before agreeing what rider problem matters. The Scrum Master must help the participants make progress without deciding the product solution for them.
:::

## Facilitate collaboration toward a usable decision

### Facilitation serves an agreed purpose

Facilitation helps people move toward an agreed objective while encouraging participation, ownership, and creativity. It is not simply chairing a meeting or making sure everyone gets equal speaking time. The facilitator clarifies why the group is together, what decision or learning is needed, and what constraints apply. A useful outcome may be a decision, a list of options, a shared understanding, or a clear question that needs follow-up.

The Scrum Master may facilitate Scrum events or help others learn to facilitate them. The Scrum Guide requires events to exist and be productive, but does not require the Scrum Master to lead every event. Developers own the Daily Scrum format. At the Sprint Review, the Scrum Team and stakeholders inspect outcomes and use what they learn to shape next steps. Facilitation should help the relevant people collaborate while preserving the purpose and accountabilities of the event.

Neutrality does not mean pretending that all statements are equally supported. A facilitator can surface evidence, remind the group of an agreed constraint, and invite the people closest to a concern to explain it. The facilitator should avoid steering toward a preferred product answer through leading questions. The Product Owner owns value and Product Backlog ordering; the Scrum Master enables effective discussion.

### Designing participation

Participation depends on the environment. A large group, seniority differences, remote access, language barriers, or inaccessible materials can prevent useful contributions. The facilitator can provide an agenda, share artifacts in advance, offer silent idea generation, invite written input, and make turn-taking explicit. These are techniques rather than Scrum rules. Choose them to address the barrier and check whether they actually broaden understanding.

Before an event, identify who needs to contribute to the objective. Stakeholders are not all interchangeable. The transit operations staff know dispatch constraints; the rider representative can describe barriers; Developers can explain technical risk; the Product Owner brings product direction and backlog context. The facilitator can ask each person for evidence relevant to the question without forcing someone to endorse a decision outside their authority.

Psychological safety is supported through respect, openness, and clear expectations. It is not created by a facilitator promising that every idea will be adopted. Participants need to know how input will be used. If the group is gathering options, say so. If the Product Owner will make a product ordering decision after hearing evidence, make that boundary clear. This prevents a discussion from appearing to promise consensus when consensus is not the decision method.

### Move from debate to a workable outcome

A group can get stuck in solution debate because it has not framed the problem. A facilitator can ask who is affected, what evidence is available, and what outcome would indicate improvement. Then participants can compare options against shared criteria such as rider comprehension, accessibility, operational timing, and technical risk. The criteria should reflect the actual product need, not a hidden preference for one implementation.

Consensus is not always possible or necessary. Facilitation can make disagreement visible and help the accountable decision-maker understand consequences. The team may need further discovery, an experiment, or a smaller decision. A rushed vote can conceal important risks, while endless discussion can delay learning. A timebox helps focus work but should not be used to manufacture agreement.

Close the discussion by summarizing what was learned, what remains uncertain, who owns the next action, and where the result will be recorded. If the Sprint Review reveals a new rider need, the Product Owner may adapt the Product Backlog. Developers then decide how selected work can be done. The Scrum Master is not the product decision-maker simply because they facilitated the meeting.

### Facilitation is situational

A facilitator chooses a stance based on the group’s needs. A new team may benefit from more structure and clear prompts. An experienced team may need only a brief framing question. When conflict rises, the facilitator can slow the discussion, restate the shared objective, and separate observations from assumptions. When the group is quiet, small-group discussion or individual writing can make it safer to contribute. No single technique works in every context.

Facilitation can also be shared. Developers can lead a Daily Scrum. A stakeholder may present evidence at a Review. The Scrum Master can teach facilitation skills so the team does not depend on one person. This develops team effectiveness and distributes ownership. It does not remove the Scrum Master’s accountability for establishing Scrum and enabling improvement.

After an event, inspect its effectiveness. Did participants understand the purpose? Did the right people contribute? Did the discussion reach a useful outcome? Did the group leave with a clear next step? The Sprint Retrospective is an opportunity for the Scrum Team to inspect its interactions and improve. A facilitator can ask the team to change the format, but the team should participate in designing the improvement.

```oca-lab
{
  "id": "psmi-l-015-facilitate-retro",
  "type": "branch",
  "title": "Facilitate a stalled Sprint Retrospective",
  "prompt": "A retrospective turns tense after a missed Sprint Goal. Two members argue about blame while others stay silent. Choose the Scrum Master's facilitation move.",
  "trademark": "Browser simulation based on The 2020 Scrum Guide (CC BY-SA 4.0). Scrum.org and Professional Scrum Master are trademarks of Scrum.org. OpenCert Academy is not affiliated with Scrum.org.",
  "start": "tension",
  "nodes": {
    "tension": {
      "prompt": "The conversation is stuck on who caused the defect. How do you refocus the room?",
      "choices": [
        {
          "label": "Pause the debate, restate the event purpose, and invite written observations from everyone",
          "next": "action",
          "verdict": "best",
          "outcome": "All members surface system factors such as unclear acceptance criteria",
          "explain": "Structured participation creates psychological safety and shifts focus from blame to evidence."
        },
        {
          "label": "Take over the discussion and tell the team which process change to adopt",
          "verdict": "avoid",
          "outcome": "The team complies passively without owning the improvement",
          "explain": "Facilitation serves the team's decision-making rather than replacing it."
        }
      ]
    },
    "action": {
      "prompt": "The team lists five possible improvements. What turns discussion into progress?",
      "choices": [
        {
          "label": "Help the team select one or two concrete improvements to address soonest",
          "verdict": "best",
          "outcome": "The team commits to a small, inspectable improvement for the next Sprint",
          "explain": "Focused improvements are more likely to be completed and inspected in the next Retrospective."
        },
        {
          "label": "Log all five ideas in a document with no owner or next review date",
          "verdict": "avoid",
          "outcome": "Good insights fade without changing how the team works",
          "explain": "The Retrospective should conclude with actionable ways to increase quality and effectiveness."
        }
      ]
    }
  }
}
```

## Design inclusive participation for different voices

The Scrum Master opens by stating the review objective: learn whether the alert concept helps riders identify a service disruption and what should be explored next. The facilitator asks participants to silently write one observation about the current alert and one question about the proposed design. The transit operators explain dispatch timing. The rider representative describes how the icon is announced by a screen reader. Developers show a small working increment and name an unresolved risk. The group compares options against rider comprehension, accessibility, and operational feasibility. When implementation debate begins again, the facilitator asks which evidence would distinguish the options. The Product Owner summarizes the value trade-off and records a backlog question for further refinement. The Review ends with the changed understanding and owners for follow-up, not a forced vote. Developers retain control of the Sprint plan and the Product Owner retains backlog ordering accountability.

| Situation | Team-owned choice | Scrum Master contribution |
|---|---|---|
| Review has mixed stakeholder voices | Facilitator structures input around the objective | Participate as Scrum Master without taking over product choices |
| Discussion jumps to solutions | Ask for user impact and evidence first | Help the group frame the decision |
| Group cannot reach agreement | Record uncertainty and identify accountable next decision | Keep disagreement respectful and visible |
| A useful outcome needs more discovery | Define a focused follow-up question | Help the Product Owner and team inspect the result |

:::predict During a Sprint Retrospective, two vocal members dominate while three others stay silent. What should the Scrum Master do?
Adjust the facilitation format, such as silent writing or small pairs, so everyone can contribute safely and the team focuses on actionable improvements.
:::

:::warning Avoid letting the loudest voice dominate or forcing consensus
- Confusing facilitation with making the decision. Support the group’s process and leave accountable choices with the right role.
- Using round-robin speaking without a purpose. Choose participation methods that address the actual barrier.
- Treating consensus as mandatory. Make evidence and decision ownership clear.
- Allowing a loud stakeholder to define the product need alone. Invite relevant perspectives and inspect the evidence.
- Ending without a record or next step. Summarize learning, uncertainty, and ownership.
:::

:::exam-lens Choose facilitation moves that serve the event's purpose
- Recognize facilitation as helping participants toward an agreed objective.
- Select a Scrum Master action that supports participation and ownership.
- Keep the purpose of Scrum events clear while choosing suitable techniques.
- Distinguish facilitating a product discussion from owning product decisions.

Key takeaways:

- Good facilitation makes purpose and decision boundaries clear.
- Inclusive participation helps the group inspect more relevant evidence.
- The Scrum Master can use structure without prescribing the answer.
- A useful event closes with learning, uncertainty, and next actions made visible.
:::
