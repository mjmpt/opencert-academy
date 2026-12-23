---
id: psmi-l-005
exam: psm-i
objective_ids:
- psmi-framework-3
lang: en
title: Scrum Team accountabilities in operational decisions
summary: Use Scrum accountabilities to keep product ordering, Sprint planning, and impediment removal clear while
  the team self-manages.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - one Product Owner
  - The Scrum Team consists of one Scrum Master
  - self-managing
  - The Product Owner is one person, not a committee
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies
  checked: '2026-12-13'
  expect:
  - Scrum Team
  - Events
  - Artifacts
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

:::brief Cross-functional roles collide during an operational incident
A regional health network has one product team responsible for a patient appointment service. The operations director asks the Scrum Master to assign the database specialist to every database item and to require the Product Owner to approve each technical choice. The team is also asked to add a separate “testing team” inside the Sprint. The immediate concern is a missed release date, but the proposed structure would make responsibility less clear and slow feedback.
:::

## Clarify the three Scrum Team accountabilities

The Scrum Team is one cohesive unit focused on the Product Goal. It includes one Product Owner and one Scrum Master. Developers are the people who contribute to a usable Increment, whether they write code, validate a workflow, address security, or manage data. Scrum defines accountabilities rather than job titles or a required list of specialties.

The Product Owner is accountable for maximizing product value. The accountability includes developing and communicating the Product Goal, creating and clearly communicating Product Backlog items, ordering those items, and ensuring the backlog is transparent, visible, and understood. The Product Owner may delegate the work, but remains accountable. This matters when several department heads request competing changes. They may offer evidence and seek to influence ordering, while the Product Owner remains one person who is accountable for the ordering decision. A committee can advise, but it does not replace that accountability.

Developers are accountable for creating a plan for the Sprint, adhering to the Definition of Done, adapting the plan each day toward the Sprint Goal, and holding one another accountable as professionals. They decide who does what, when, and how. A manager can explain a regulatory constraint or clarify a needed outcome. The manager does not assign individual tasks as a substitute for the Developers’ planning. The team may choose a specialist for a task, pair people, or build shared capability. Scrum does not prescribe that division.

The Scrum Master helps the team and its organization practice Scrum according to its guide. That person remains accountable for the team’s effectiveness. Service includes helping team members with self-management and cross-functionality, helping the team focus on valuable Increments that meet the Definition of Done, causing impediments to be removed, and ensuring Scrum events happen and remain productive and within their timeboxes. The Scrum Master is not a project manager who directs the Developers’ daily work. Nor is the role limited to scheduling meetings. The Scrum Master also serves the Product Owner and organization, for example by helping with empirical planning and removing barriers between stakeholders and the Scrum Team.

Self-management concerns who does what, when, and how. Cross-functionality means the Scrum Team has the skills necessary to create value each Sprint, while members can share or acquire skills as needed. Neither means every person must be able to perform every task. If the appointment team has only one person who can review database changes, it can expose the risk and arrange pairing or training. It should not create a sub-team with a separate goal and handoff. The whole Scrum Team remains accountable for a valuable, useful Increment each Sprint.

The framework permits useful organizational roles and specialist expertise around the Scrum Team. Those people can advise or collaborate. But adding a hierarchy inside the Scrum Team, or treating a specialist group as a separate unit that owns quality, changes the accountabilities and obscures the shared result. A team can organize its work using a board, pairing, checklists, or other techniques. These are practices, not additional Scrum accountabilities.

A productive way to respond to the director is to clarify the desired result: a reliable appointment change with adequate data protection. Ask the Product Owner to make the value and ordering visible. Ask Developers to plan how the chosen work can meet the Definition of Done. Ask the Scrum Master to help surface organizational constraints, improve collaboration, and make impediments visible. This keeps the decision with the accountability suited to it without ignoring valid operational concerns. The director remains a stakeholder whose information matters, but does not become an additional Scrum Team accountability.

```oca-lab
{
  "id": "psmi-l-005-accountability-conflict",
  "type": "branch",
  "title": "Resolve an accountability conflict during a Sprint",
  "prompt": "A department director bypasses the Product Owner and asks Developers to pull an unrefined report into the current Sprint. Decide how the Scrum Master guides the response.",
  "trademark": "Browser simulation based on The 2020 Scrum Guide (CC BY-SA 4.0). Scrum.org and Professional Scrum Master are trademarks of Scrum.org. OpenCert Academy is not affiliated with Scrum.org.",
  "start": "bypass",
  "nodes": {
    "bypass": {
      "prompt": "Developers are unsure whether to accept the direct request. What is the Scrum Master's best first move?",
      "choices": [
        {
          "label": "Coach the director to bring the request to the Product Owner to evaluate value and priority",
          "next": "goal_check",
          "verdict": "best",
          "outcome": "Product Backlog ordering remains clear and transparent",
          "explain": "The Product Owner is accountable for maximizing value and ordering Product Backlog items."
        },
        {
          "label": "Assign the work directly to two senior Developers to keep the director happy",
          "verdict": "avoid",
          "outcome": "The Scrum Master undermines both self-management and Product Owner accountability",
          "explain": "Developers manage how work is done in the Sprint Backlog; the Scrum Master does not assign tasks."
        }
      ]
    },
    "goal_check": {
      "prompt": "The Product Owner confirms the request is urgent. Who decides how the Sprint Backlog changes?",
      "choices": [
        {
          "label": "The Product Owner and Developers negotiate scope without endangering the Sprint Goal",
          "verdict": "best",
          "outcome": "Scope is renegotiated transparently while keeping the Sprint Goal intact",
          "explain": "As the team learns during the Sprint, Developers and the Product Owner can agree on a different scope that preserves the Sprint Goal."
        },
        {
          "label": "The Scrum Master cancels the Sprint automatically",
          "verdict": "avoid",
          "outcome": "Unnecessary disruption halts achievable value",
          "explain": "Only the Product Owner has the authority to cancel the Sprint, and only if the Sprint Goal becomes obsolete."
        }
      ]
    }
  }
}
```

## Compare Product Owner, Developers, and Scrum Master accountabilities

| Situation | Scrum interpretation | Practical next step |
|---|---|---|
| A department requests higher value work | Product Owner owns Product Backlog ordering | Make the value evidence and ordering visible |
| A technical task needs an owner | Developers decide who does what and how | Let Developers create and adapt their plan |
| A test environment is inaccessible | Scrum Master helps cause impediment removal | Surface the blocker and work with the organization |
| A specialist offers regulatory advice | Stakeholder input informs the team | Make constraints transparent and incorporate them into decisions |

## Resolve ownership ambiguity without adding hierarchy

For a concrete Sprint, suppose the Product Goal is to let patients reschedule appointments without calling the clinic. The Product Owner orders an item that allows a patient to see available times. At Sprint Planning, Developers discuss whether the work can produce a usable Increment that satisfies the Definition of Done. They build their plan, perhaps pairing a user-interface developer with the database specialist. The Scrum Master notices that access to a test environment is blocked and works with the organization to remove that impediment.

Use this accountability check when a request arrives:

1. Identify whether the request concerns product value and ordering. The Product Owner is accountable for that decision.
2. Identify whether it concerns the plan for delivering selected work. Developers own that plan.
3. Identify whether it concerns understanding Scrum, effectiveness, facilitation, or an impediment. The Scrum Master serves the team and organization in that work.
4. Identify whether it is advice or a constraint from outside the team. Make it transparent, then let the relevant accountability act on it.

For example, a privacy officer can explain a retention obligation. The Product Owner can consider the value and ordering of related backlog work. Developers determine how selected items can meet the Definition of Done, including applicable quality measures. The Scrum Master can help the organization address a slow approval path. No one needs to invent a “privacy owner” accountability in Scrum, although the team may assign a person to coordinate a technical activity.

When the team is asked to create a testing sub-team, ask what problem the request is trying to solve. If testing occurs late, the team can inspect its workflow and improve how quality is built into an Increment. A handoff can hide unfinished work and delay learning. The Definition of Done creates a shared understanding of completed work. Work that does not meet it is not part of the Increment. These boundaries let stakeholders inspect a truthful result rather than a status label.

:::predict An operations lead asks the Scrum Master to re-order the Product Backlog during an outage. Who is accountable for ordering the Product Backlog?
The Product Owner is accountable for ordering the Product Backlog, though the work itself may be delegated while accountability remains with the Product Owner.
:::

:::warning Avoid blurring accountabilities or creating proxy owners
- **Assigning tasks from outside the team.** This bypasses the Developers’ accountability for their plan. Clarify outcomes and constraints, then let Developers organize the work.
- **Treating Developers as programmers only.** The accountability includes anyone creating an aspect of a usable Increment. Use the Scrum meaning of the term.
- **Making the Product Owner a committee.** Stakeholders can advise, but one Product Owner is accountable for value and backlog management.
- **Making the Scrum Master a meeting scheduler.** The role includes effectiveness, coaching self-management, helping remove impediments, and serving the organization.
- **Creating a testing sub-team.** A handoff can conceal quality problems. Keep the Scrum Team responsible for a usable Increment and a shared Definition of Done.
- **Assuming self-management means no accountability.** Developers remain accountable for the Sprint plan, quality, adaptation, and professional collaboration.
:::

:::exam-lens Distinguish who is accountable for value, quality, and effectiveness
- Distinguish the three Scrum Team accountabilities in a concrete request.
- Explain who orders Product Backlog items and who determines the Sprint plan.
- Recognize that Developers is broader than software programmers.
- Identify the Scrum Master’s service to the team, Product Owner, and organization.
- Explain the difference between self-management and absence of constraints.

Key takeaways:

- One Scrum Team contains a Product Owner, a Scrum Master, and Developers.
- The Product Owner retains ownership when backlog work is delegated.
- Developers decide how to organize and adapt Sprint work.
- The Scrum Master supports effectiveness and helps address impediments.
- Stakeholders provide input without replacing Scrum Team accountabilities.
:::
