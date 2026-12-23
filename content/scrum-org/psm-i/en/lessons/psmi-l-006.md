---
id: psmi-l-006
exam: psm-i
objective_ids:
- psmi-framework-4
lang: en
title: Choose the Scrum event that enables the needed adaptation
summary: Match an operational question to the event that provides its intended inspection and adaptation.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - Sprint Planning
  - The purpose of the Daily Scrum
  - The purpose of the Sprint Review
  - The purpose of the Sprint Retrospective
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies
  checked: '2026-12-13'
  expect:
  - Events
  - Empiricism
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

:::brief Picking the right Scrum event for an emerging decision
A municipal payments team is finishing a Sprint with an incomplete fraud alert feature and a new regulatory notice from the payment processor. Managers propose replacing the Sprint Review with a slide deck, using the Daily Scrum as a status meeting for them, and skipping the Retrospective because the release is late. The Scrum Master needs to help the team use each event for its intended inspection and adaptation.
:::

## Match each formal event to its empirical purpose

A Sprint is the containing event. It is fixed length and lasts one month or less. The Sprint contains Sprint Planning, Daily Scrums, development work, the Sprint Review, and the Sprint Retrospective. A new Sprint starts immediately after the previous one concludes. Scrum events create regularity and formal opportunities to inspect and adapt artifacts. If an event is removed or repurposed, the team loses a designed opportunity for transparency and learning. This does not mean every useful conversation must happen in a formal event. Developers may adapt their plan at other times too.

Sprint Planning initiates the Sprint through collaborative planning by the entire Scrum Team. It addresses three topics. “Why is this Sprint valuable?” leads to a Sprint Goal that communicates the Sprint’s value. “What can be Done this Sprint?” covers selected Product Backlog items. “How will the chosen work get done?” is planned by Developers. The Sprint Goal is finalized before Sprint Planning ends. The selected items, Sprint Goal, and plan together form the Sprint Backlog. For a one-month Sprint, Sprint Planning has a maximum timebox of eight hours; shorter Sprints usually use less time.

The Daily Scrum is a 15-minute event for Developers. Its purpose is inspecting progress toward the Sprint Goal and adapting the Sprint Backlog as necessary. Developers choose the structure and techniques, provided the event focuses on progress toward the goal and produces an actionable plan for the next day. It is not a report to a manager, a round-robin script, or the only chance to change the plan. If the Product Owner or Scrum Master is actively working on Sprint Backlog items, that person participates as a Developer. Otherwise, the event is for Developers.

The Sprint Review examines the Sprint outcome and helps the team decide how to adapt. The Scrum Team and key stakeholders discuss what was accomplished, changes in the environment, and progress toward the Product Goal. They may update the Product Backlog in response to new opportunities. The event is a collaborative review, not merely a demonstration or a sign-off gate. A one-month Sprint Review has a maximum timebox of four hours, with shorter Sprints usually requiring less time. The team can release a usable Increment before the review; the review is not a release gate.

The Sprint Retrospective plans ways to increase quality and effectiveness. The Scrum Team inspects how the Sprint went in areas such as interactions, processes, tools, and the Definition of Done. It identifies useful changes and addresses the most impactful improvements as soon as possible. A one-month Retrospective has a maximum timebox of three hours, with shorter Sprints usually requiring less time. Skipping the Retrospective because delivery is difficult removes a moment to inspect the conditions that made delivery difficult. An improvement can be added to the next Sprint Backlog when that helps the team act on it.

These events are related but not interchangeable. Planning establishes a goal and forecast. The Daily Scrum adjusts near-term work toward that goal. The Review inspects the product outcome with stakeholders and may alter the Product Backlog. The Retrospective inspects how the team worked and seeks effectiveness and quality improvements. A team can use additional meetings, but those meetings do not replace the formal purpose of an event. The Guide does not mandate a particular Daily Scrum question list, status board, or presentation format. It specifies purpose and constraints while allowing teams to choose useful tactics.

```oca-walkthrough
{
  "id": "psmi-l-006-events-cadence",
  "mode": "flow",
  "platform": "Scrum Framework",
  "title": "The five formal Scrum events inside a Sprint",
  "caption": "The Sprint is a container event of one month or less that holds the other four events.",
  "trademark": "Illustrative diagram adapted from The 2020 Scrum Guide (CC BY-SA 4.0). Scrum.org and Professional Scrum Master are trademarks of Scrum.org. OpenCert Academy is not affiliated with Scrum.org.",
  "nodes": [
    {
      "id": "sprint",
      "label": "Sprint",
      "sub": "Container, 1 month or less"
    },
    {
      "id": "planning",
      "label": "Sprint Planning",
      "sub": "Max 8h for 1 month"
    },
    {
      "id": "daily",
      "label": "Daily Scrum",
      "sub": "15 min daily"
    },
    {
      "id": "review",
      "label": "Sprint Review",
      "sub": "Max 4h for 1 month"
    },
    {
      "id": "retro",
      "label": "Retrospective",
      "sub": "Max 3h for 1 month"
    }
  ],
  "steps": [
    {
      "label": "1. Sprint container",
      "note": "All work necessary to achieve the Product Goal happens inside consistent-length Sprints.",
      "activeNodes": [
        "sprint"
      ]
    },
    {
      "label": "2. Sprint Planning",
      "note": "The Scrum Team aligns on why the Sprint is valuable, what can be Done, and how the work will get done.",
      "activeNodes": [
        "planning"
      ]
    },
    {
      "label": "3. Daily Scrum",
      "note": "Developers inspect progress toward the Sprint Goal and adapt the Sprint Backlog for the next working day.",
      "activeNodes": [
        "daily"
      ]
    },
    {
      "label": "4. Sprint Review",
      "note": "The Scrum Team and stakeholders inspect the outcome of the Sprint and determine future adaptations.",
      "activeNodes": [
        "review"
      ]
    },
    {
      "label": "5. Sprint Retrospective",
      "note": "The Scrum Team plans ways to increase quality and effectiveness for future Sprints.",
      "activeNodes": [
        "retro"
      ]
    }
  ]
}
```

## Compare the purpose and timebox of all five Scrum events

| Situation | Scrum interpretation | Practical next step |
|---|---|---|
| A new Sprint needs a goal and delivery plan | Sprint Planning | Sprint Goal, selected work, and plan |
| Developers need to adapt work for tomorrow | Daily Scrum | Actionable plan toward the Sprint Goal |
| Stakeholders need to inspect product outcome | Sprint Review | Product discussion and possible backlog adaptation |
| Team wants to improve how it works | Sprint Retrospective | Quality and effectiveness improvement |

## Route issues to the event designed for that adaptation

For the payments Sprint, begin Planning with a discussion of why reducing duplicate charges matters now. Agree a Sprint Goal such as “Customers can identify and report a duplicate charge before payment settlement.” Developers select items they believe can be Done and create their delivery plan. They do not promise every request from the processor if the work would endanger the goal or lower quality. Scope can be clarified and renegotiated with the Product Owner as more is learned, provided the Sprint Goal is not endangered and quality does not decrease.

At a Daily Scrum, Developers inspect progress toward that goal. If processor sandbox access is blocked, they adapt the plan and identify who will pursue access. The Scrum Master can help remove the organizational impediment, but should not turn the event into a personal status collection. The team may hold a deeper technical conversation later that day.

At the Sprint Review, show the usable alert behavior, discuss what changed in processor rules, and ask stakeholders what that means for future product direction. If the alert is not Done, be transparent about what is and is not part of the Increment. At the Retrospective, inspect why sandbox access arrived late and decide on an improvement, such as confirming test credentials before the next Sprint begins.

An event-purpose matrix helps decide where to take a topic:

| Question to resolve | Event | Main participants or output |
|---|---|---|
| Why, what, and how for this Sprint? | Sprint Planning | Whole Scrum Team; Sprint Goal and plan |
| What adaptation helps progress toward the Sprint Goal? | Daily Scrum | Developers; actionable plan |
| What did the Increment reveal about product direction? | Sprint Review | Scrum Team and stakeholders; future adaptations |
| How can quality and effectiveness improve? | Sprint Retrospective | Scrum Team; improvement actions |

When urgency is high, keep the purpose and adapt the tactic. A concise Review can still support inspection and adaptation. A focused Retrospective can identify one meaningful change. Event timeboxes are maximums for a one-month Sprint, not target durations that every shorter Sprint must fill.

:::predict During a Daily Scrum, two Developers start debating an architectural redesign for 20 minutes. Where does that detailed discussion belong?
The Daily Scrum is a 15-minute event to inspect progress toward the Sprint Goal and adapt the Sprint Backlog. Detailed problem-solving should happen immediately afterward with the relevant people.
:::

:::warning Avoid replacing formal events with ad-hoc status meetings
- **Using the Daily Scrum as a manager report.** Its purpose is for Developers to inspect progress and adapt their Sprint Backlog.
- **Treating the Review as a demo only.** The team and stakeholders inspect outcomes and consider how to adapt.
- **Treating the Review as a release gate.** A usable Increment may be delivered before the Review.
- **Skipping the Retrospective during pressure.** That removes a formal opportunity to improve quality and effectiveness.
- **Confusing event timeboxes.** For a one-month Sprint, Planning is at most eight hours, Review four, Retrospective three, and Daily Scrum 15 minutes.
- **Believing Developers can change the plan only during Daily Scrum.** They can adapt and re-plan throughout the day.
:::

:::exam-lens Verify event participants, focus, and maximum timeboxes
- Select the event by its purpose, not by who requests a meeting.
- Distinguish product inspection at Review from process inspection at Retrospective.
- Explain the three Planning topics and resulting Sprint Backlog.
- Identify the Daily Scrum as a 15-minute event for Developers.
- Apply the maximum timeboxes for a one-month Sprint and recognize shorter events.

Key takeaways:

- Sprint Planning establishes why, what, and how for the Sprint.
- The Daily Scrum helps Developers adapt toward the Sprint Goal.
- The Sprint Review inspects product outcomes with stakeholders.
- The Retrospective plans improvements to quality and effectiveness.
- Events are formal opportunities for inspection and adaptation.
:::
