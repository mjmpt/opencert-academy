---
id: psmi-l-016
exam: psm-i
objective_ids:
- psmi-people-3
lang: en
title: Coaching a team toward its own improvement
summary: Help a team examine its own evidence, choose an improvement, and learn whether the change helped.
origin: ai-draft
sources:
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies (Scrum.org)
  checked: '2026-12-13'
  expect:
  - Coaching, Mentoring and Teaching
- url: https://www.scrum.org/resources/scrum-guide
  title: The Scrum Guide (Scrum.org)
  checked: '2026-12-13'
  expect:
  - Scrum is defined completely in the Scrum Guide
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

:::brief A repeated impediment calls for coaching, not rescuing
A regional housing nonprofit has a Scrum Team that misses its Sprint Goal whenever its database specialist is away. In a retrospective, the developers ask the Scrum Master to assign backup duties and approve a rotation. The Scrum Master needs to help them see the pattern and choose an experiment without taking over their decisions.
:::

## Adopt a coaching stance grounded in observation

### Coaching as a stance
Coaching helps people examine a situation, clarify what they want to improve, and find their own next step. It differs from directing, where one person prescribes an answer, and from teaching, where someone explains knowledge the learner lacks. A Scrum Master may use different stances as circumstances require, but should be deliberate. In this case, the developers understand their work better than an outside facilitator. A ready-made staffing plan could hide the causes of the dependency and make the team wait for approval next time.

Scrum.org identifies Coaching as a focus area in Developing People and Teams. Its competency page also names self-managing teams and facilitation, which provide context for coaching. Coaching is not a special Scrum event or a guarantee that every conversation produces agreement. It is a way to support reflection and learning while leaving accountability with the people doing the work. The Scrum Master remains accountable for establishing Scrum as defined in the Scrum Guide, including helping people understand its theory and practice. This does not grant authority to assign the Developers’ tasks.

### Start with observation and a useful question
A coaching conversation begins with a specific observation rather than a label. “The Sprint Goal was missed twice when one specialist was unavailable” is discussable. “The team is not collaborative” is a judgment. Ask permission to explore the observation, then invite the team to describe what they notice. Open questions such as “What work stopped?” or “What would make the next Sprint less dependent on one person?” can reveal assumptions.

Listening matters as much as the question. Allow silence. Reflect the team’s words accurately and check whether you understood. Avoid smuggling a proposed solution into a question, such as “Wouldn’t pairing solve this?” That is advice with a question mark. If the team asks for information, provide it transparently, then return ownership of the decision to them. Coaching is not withholding useful knowledge to force self-discovery.

### Separate the person from the system pattern
A single point of knowledge can arise from workload, access restrictions, legacy code, or a team habit. The Scrum Master should not frame the specialist as the defect. Help the team inspect workflow evidence: blocked items, handoffs, review delays, and whether work can be completed collaboratively. The aim is to make the impediment visible and help the people closest to the work decide how to respond.

A small experiment is easier to inspect than a broad promise to “share knowledge.” The team might pair on one database change, document one operational procedure, or invite another Developer to observe a support task. The team should define what signal will show whether the experiment helped. The choice should fit the product and constraints. The Scrum Master can help remove organizational impediments, but should not turn an experiment into an imposed individual performance plan.

### Coaching, mentoring, teaching, and facilitation
These stances can overlap, but they serve different needs. If a team lacks knowledge of a database migration tool, teaching or connecting them with an expert may be appropriate. If a Developer wants advice based on the Scrum Master’s experience, mentoring may help, provided advice is labeled as advice and the decision remains theirs. Facilitation helps a group conduct a conversation or reach a shared understanding. Coaching focuses on helping a person or team reason through its own situation and desired change.

No stance is automatically superior. A safety incident may require clear direction under an established incident process. A learning conversation may call for questions and reflection. The Scrum Master should make the shift explicit: “I have a relevant safety requirement to explain, then we can decide how to incorporate it.” This protects trust because participants can distinguish a constraint from a suggestion.

```oca-lab
{
  "id": "psmi-l-016-coaching-stance",
  "type": "branch",
  "title": "Choose a coaching stance for a recurring blocker",
  "prompt": "For three Sprints in a row, external reviews delay finished work. A Developer asks the Scrum Master to take over chasing reviewers. Pick how to respond.",
  "trademark": "Browser simulation based on The 2020 Scrum Guide (CC BY-SA 4.0). Scrum.org and Professional Scrum Master are trademarks of Scrum.org. OpenCert Academy is not affiliated with Scrum.org.",
  "start": "blocker",
  "nodes": {
    "blocker": {
      "prompt": "The team wants an immediate fix from the Scrum Master. What response builds long-term capability?",
      "choices": [
        {
          "label": "Share the observed pattern and ask what options the team has to shorten the wait",
          "next": "system",
          "verdict": "best",
          "outcome": "The team identifies ways to invite reviewers earlier and make the wait visible",
          "explain": "Coaching helps people surface system patterns and build their own problem-solving capability."
        },
        {
          "label": "Personally chase every reviewer every Sprint as a permanent service",
          "verdict": "avoid",
          "outcome": "The team becomes dependent and the underlying wait never improves",
          "explain": "Rescuing hides the organizational impediment instead of addressing it."
        }
      ]
    },
    "system": {
      "prompt": "The team realizes the review policy requires sign-off from a team outside their control. What should the Scrum Master do next?",
      "choices": [
        {
          "label": "Make the delay transparent and partner with leaders to address the organizational constraint",
          "verdict": "best",
          "outcome": "The team learns while the systemic barrier gets addressed openly",
          "explain": "Scrum Masters serve the organization by helping remove impediments beyond the team's immediate control."
        },
        {
          "label": "Tell the team to ignore the review policy quietly",
          "verdict": "avoid",
          "outcome": "Hidden non-compliance creates serious governance and quality risk",
          "explain": "Addressing systemic constraints openly preserves trust and organizational safety."
        }
      ]
    }
  }
}
```

## Distinguish coaching, mentoring, teaching, and facilitation

At the retrospective, the Scrum Master says: “The last two Sprints had work blocked when one person was unavailable. Is it useful to examine that pattern?” The team agrees. The facilitator asks which work stopped, and the Developers identify database changes that only one person can review. They inspect the workflow board and find that review begins late in the Sprint.

The Scrum Master asks what small change would test a different approach. The team proposes pairing on the next database story and starting review on the first day. They choose a signal: whether the story reaches Done without a late specialist handoff. The Scrum Master asks who will check the signal during the Sprint. The Developers decide, then add the experiment to their working agreements. The Scrum Master does not appoint a permanent backup or promise the team will hit a forecast.

At the next retrospective, the team inspects what happened. If the pairing helped, they may continue or expand it. If it did not, they can inspect why. The point is not to validate the Scrum Master’s preferred practice. The team learns from evidence and adapts its way of working. If access permissions caused the delay, the Scrum Master can help address that organizational impediment while the Developers decide how to manage work in the meantime.

| Stance | Main contribution | Appropriate signal |
|---|---|---|
| Coaching | Helps people reason through a goal or obstacle | The person owns the next step |
| Teaching | Provides knowledge or explains a concept | A knowledge gap is limiting action |
| Mentoring | Shares experience and advice | The recipient wants perspective and can judge it |
| Facilitation | Supports a group process | Participants need a fair structure for discussion |
| Directing | Gives a clear instruction or constraint | Immediate safety, policy, or incident need requires it |

:::predict How does coaching differ from teaching when a team repeatedly misses its Sprint Goal?
Teaching shares new knowledge or practices directly, whereas coaching asks open questions grounded in observation so the team discovers and owns its own improvement.
:::

:::warning Avoid solving recurring problems on the team's behalf
- **Giving the answer before understanding the problem.** Ask what the team has observed and what outcome matters first.
- **Turning a leading question into disguised advice.** State advice plainly when needed, then let the team decide.
- **Treating coaching as silence.** Share relevant facts, constraints, and expertise when they help the team act.
- **Blaming the specialist.** Inspect workflow, access, and knowledge distribution as system conditions.
- **Making the experiment the Scrum Master’s assignment.** Let the Developers select and inspect their own approach to the work.
- **Expecting a single conversation to remove a structural impediment.** Track the issue and help the organization address barriers beyond the team’s control.
:::

:::exam-lens Pick the Scrum Master stance that builds lasting capability
- Choose a coaching response that supports learning and preserves team ownership.
- Distinguish coaching from teaching, mentoring, facilitation, and directing by the need in the situation.
- Use observable evidence and open questions instead of assumptions about motivation.
- Recognize when the Scrum Master should help remove an impediment while the team decides how to do its work.

Key takeaways:

- Coaching supports reflection and self-chosen action.
- A concrete observation gives the conversation a neutral starting point.
- Scrum Masters can shift stances when knowledge, facilitation, or direction is needed.
- Developers decide how to manage their work and inspect experiments.
- Organizational impediments may need action beyond the team.
:::
