---
id: psmi-l-007
exam: psm-i
objective_ids:
- psmi-framework-3
lang: en
title: Keep the Sprint Goal useful as scope changes
summary: Use the Sprint Goal and artifact commitments to distinguish adaptation from loss of Sprint focus.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - No changes are made that would endanger the Sprint Goal
  - Only the Product Owner has the authority to cancel the Sprint
  - The Sprint Backlog is composed of the Sprint Goal
  - Work cannot be considered part of an Increment
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies
  checked: '2026-12-13'
  expect:
  - Artifacts
  - Done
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

:::brief Urgent scope arrives mid-Sprint and threatens the goal
A public transit team starts a two-week Sprint to improve fare-card renewal. Midway through, the city announces that the planned payment provider will not launch in the target region. The Developers ask whether to keep the Sprint Backlog unchanged so their original forecast remains intact. The Product Owner asks the Scrum Master to decide whether to cancel the Sprint. The team needs to protect its goal while responding to new information.
:::

## Anchor the Sprint around an outcome, not a fixed task list

A Sprint is a fixed-length event of one month or less. It contains all other Scrum events and the development work. Its consistency creates a regular opportunity to inspect progress toward the Product Goal. A Sprint begins immediately after the previous Sprint concludes. Work does not pause between events, and Scrum does not prescribe a gap for management approval.

Protect the Sprint Goal and the product’s quality while the Sprint runs. Refine the Product Backlog when needed, and let Developers and the Product Owner revisit the selected scope as new information arrives. This balance protects coherence without freezing every detail. The Sprint Goal is a commitment that creates focus, while the selected items and detailed plan can change to support it. If the team learns that one selected implementation path is unavailable, Developers and the Product Owner can consider a different scope that still supports the goal.

The Sprint Goal is the single objective for the Sprint. It encourages the team to work together rather than pursue unrelated initiatives. It is created during Sprint Planning and added to the Sprint Backlog. Developers commit to the goal, while retaining flexibility in the exact work needed. If the goal remains valuable, the team can negotiate scope within the Sprint. If the goal becomes obsolete, only the Product Owner has authority to cancel the Sprint. A stakeholder can explain why a goal may no longer matter, and a Scrum Master can help the Product Owner understand the situation, but neither takes the cancellation authority.

A Sprint Backlog comprises the Sprint Goal, selected Product Backlog items, and an actionable plan for delivering the Increment. It is a plan by and for Developers and a visible, real-time picture of the work they plan to accomplish. It is updated as more is learned. A project board or burndown chart can help inspect progress, but neither is the Sprint Backlog by itself unless it makes the goal, selected work, and actionable plan transparent.

The Product Backlog develops as the team learns what can improve the product, and its ordering makes priorities clear. It is the shared record the Scrum Team uses to guide product work. The Product Goal is its commitment: a future state that provides a target for planning. Refinement is ongoing. It breaks down and further defines items with details such as description, order, and size. Developers who will perform work are responsible for sizing. The Product Owner can clarify value and trade-offs, but does not impose estimates as a substitute for the Developers’ sizing.

An Increment moves the working product toward its Product Goal. Verify that the new work integrates with the product already built and that the combined result is usable. Multiple Increments can be created during a Sprint, and an Increment can be delivered before the Sprint ends. Release can happen before the Sprint Review. However, work cannot be considered part of an Increment unless it meets the Definition of Done. If an item does not meet that Definition, it returns to the Product Backlog for future consideration and is not released or presented as part of the Increment.

The Definition of Done is a formal description of the Increment’s state when it meets product quality measures. It supports transparency by giving people a shared understanding of completed work. If the organization has a standard, Scrum Teams must follow it at minimum. If not, the Scrum Team creates a Definition of Done appropriate for the product. Multiple Scrum Teams working together on one product must mutually define and comply with the same Definition of Done. The commitment attached to each artifact helps people inspect progress against a meaningful target: Product Goal for Product Backlog, Sprint Goal for Sprint Backlog, and Definition of Done for Increment.

```oca-lab
{
  "id": "psmi-l-007-sprint-goal-scope",
  "type": "branch",
  "title": "Respond to an urgent mid-Sprint change",
  "prompt": "Halfway through a two-week Sprint, a security team flags a login regression unrelated to the Sprint Goal. Choose how the team handles the request.",
  "trademark": "Browser simulation based on The 2020 Scrum Guide (CC BY-SA 4.0). Scrum.org and Professional Scrum Master are trademarks of Scrum.org. OpenCert Academy is not affiliated with Scrum.org.",
  "start": "assess",
  "nodes": {
    "assess": {
      "prompt": "The Developers estimate the fix takes one day. The Sprint Goal is still achievable. What should happen next?",
      "choices": [
        {
          "label": "Clarify and renegotiate Sprint scope with the Product Owner",
          "next": "quality",
          "verdict": "best",
          "outcome": "The fix is planned alongside the Sprint Goal with explicit trade-offs",
          "explain": "Developers can use new information to agree on a scope adjustment with the Product Owner."
        },
        {
          "label": "Cancel the Sprint immediately because the original backlog changed",
          "verdict": "avoid",
          "outcome": "The team discards valid progress unnecessarily",
          "explain": "A Sprint is only cancelled if the Sprint Goal becomes obsolete."
        }
      ]
    },
    "quality": {
      "prompt": "Stakeholders ask if the team can skip automated regression tests to finish faster. What is the right choice?",
      "choices": [
        {
          "label": "Keep the Definition of Done intact and reduce scope instead if needed",
          "verdict": "best",
          "outcome": "Quality remains transparent and the Increment stays usable",
          "explain": "During a Sprint, quality does not decrease even when scope is renegotiated."
        },
        {
          "label": "Lower the Definition of Done temporarily to fit both items",
          "verdict": "avoid",
          "outcome": "Technical debt and hidden risk accumulate inside the Increment",
          "explain": "Scrum explicitly prohibits decreasing quality during a Sprint."
        }
      ]
    }
  }
}
```

## Compare Sprint Goal protection with scope negotiation

| Situation | Scrum interpretation | Practical next step |
|---|---|---|
| Sprint Goal remains useful, one item becomes infeasible | Negotiate scope | Update the Sprint Backlog while preserving quality |
| Sprint Goal becomes obsolete | Product Owner may cancel | Do not let a stakeholder or Scrum Master cancel |
| Work is incomplete against quality measures | Not part of Increment | Return the item to Product Backlog consideration |
| Done work creates usable value before Sprint end | May deliver it | Review is not a release gate |

## Renegotiate Sprint scope while protecting the Sprint Goal

For fare-card renewal, first state the Sprint Goal in outcome terms, such as “Riders can renew a fare card without visiting a service desk.” The provider announcement may invalidate a selected item or implementation approach, but does not automatically make the goal obsolete. Developers and the Product Owner inspect the new information. If another option can still achieve the goal, they renegotiate scope and update the Sprint Backlog. If no workable path exists and the goal itself is no longer valuable, the Product Owner decides whether to cancel.

At the next Daily Scrum, Developers can update their actionable plan and surface the blocker. They should keep quality and the Definition of Done intact. A partially coded integration that cannot be verified does not become an Increment merely because it was in the forecast. If a separate usable renewal improvement meets the Definition of Done, that Increment can be delivered without waiting for the Sprint Review.

Use this sequence when a mid-Sprint request arrives:

1. Ask whether it changes the Sprint Goal or only the means and scope.
2. Make new information transparent to the Product Owner and Developers.
3. If the goal remains valid, negotiate scope without endangering the goal or lowering quality.
4. Update the Sprint Backlog so it remains a current plan by and for Developers.
5. If the goal is obsolete, the Product Owner alone can cancel the Sprint.
6. Inspect any completed work against the Definition of Done before calling it an Increment.

| Evidence discovered | Likely response | Accountability or artifact |
|---|---|---|
| Selected provider unavailable, goal still valuable | Re-negotiate scope and plan | Product Owner and Developers; Sprint Backlog |
| Sprint Goal no longer has value | Consider cancellation | Product Owner |
| Item is coded but misses agreed verification | Do not count as Increment | Definition of Done |
| Usable item meets quality measures early | It can be delivered | Increment |

This logic avoids two opposite errors. Rigidly freezing scope can prevent adaptation even when the goal remains achievable. Treating every new request as permission to replace the goal can dissolve focus. Scrum gives the team a commitment to protect and a plan that can change as learning occurs. The Daily Scrum, Review, and Retrospective each provide inspection opportunities, but Developers may adapt their plan whenever they learn something relevant.

:::predict If a stakeholder asks for a small urgent fix that does not affect the Sprint Goal, what must happen first?
The Developers and Product Owner clarify and renegotiate scope in the Sprint Backlog while ensuring the Sprint Goal remains achievable and quality does not decrease.
:::

:::warning Avoid treating every change request as a Sprint cancellation
- **Treating the Sprint Backlog as frozen.** It is updated as Developers learn and remains a real-time plan.
- **Treating every requested change as acceptable.** A change must not endanger the Sprint Goal or decrease quality.
- **Letting a stakeholder cancel the Sprint.** Only the Product Owner has authority to cancel when the goal becomes obsolete.
- **Calling unfinished work an Increment.** Work must meet the Definition of Done.
- **Confusing selected scope with the Sprint Goal.** Scope may be renegotiated when the goal remains coherent.
- **Waiting for the Review to release value.** A usable Increment may be delivered earlier.
:::

:::exam-lens Recognize when scope changes versus when a Sprint Goal is obsolete
- Identify the Sprint Goal as the single objective and commitment of Developers.
- Decide whether new information makes a goal obsolete or only changes scope.
- Identify the Product Owner as the only person authorized to cancel a Sprint.
- Explain what information comprises the Sprint Backlog.
- Apply the Definition of Done when deciding whether work is an Increment.

Key takeaways:

- The Sprint Goal gives coherence while allowing scope flexibility.
- Developers and the Product Owner can negotiate scope during the Sprint.
- Only the Product Owner can cancel an obsolete Sprint.
- The Sprint Backlog contains why, what, and how.
- Only work meeting the Definition of Done belongs to an Increment.
:::
