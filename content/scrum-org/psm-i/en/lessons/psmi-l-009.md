---
id: psmi-l-009
exam: psm-i
objective_ids:
- psmi-framework-5
lang: en
title: Three artifacts, three commitments
summary: Connect each Scrum artifact to its commitment so inspection has a shared reference point.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide (HTML)
  checked: 2026-12-13
  expect:
  - For the Product Backlog it is the Product Goal
  - For the Sprint Backlog it is the Sprint Goal
  - For the Increment it is the Definition of Done
  - an emergent, ordered list
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies (Scrum.org)
  checked: 2026-12-13
  expect:
  - Understanding and Applying the Scrum Framework
  - Artifacts, Done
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

:::brief Artifacts and commitments prevent conflicting assumptions
A public-sector benefits team has finished a Sprint, but the steering group sees three different status reports. One says the renewal release is ready, another counts unfinished integration work, and a third calls the release complete. The Scrum Master helps the team make artifact information and its commitments understandable before the next inspection.
:::

## Map each Scrum artifact to its single formal commitment

### Artifacts make work and value inspectable
Scrum defines three formal artifacts: the Product Backlog, the Sprint Backlog, and the Increment. They represent work or value and are designed to maximize transparency of key information. A stakeholder should be able to inspect the relevant artifact and understand what it says without relying on a private status narrative. The artifact is not merely a document or a tool screen. It is the information that enables a shared basis for inspection and adaptation.

Each artifact has one commitment. The Product Backlog commitment is the Product Goal. The Sprint Backlog commitment is the Sprint Goal. The Increment commitment is the Definition of Done. These pairings are easy to memorize, but the operational purpose matters more: each commitment helps people focus inspection on meaningful progress. A team that reports many completed tasks without connecting them to a Product Goal can be busy without demonstrating useful product progress.

The Product Goal describes a future state of the product that can serve as a target for the Scrum Team to plan against. It resides in the Product Backlog. The rest of the backlog emerges to define what will fulfill it. The team completes or abandons one Product Goal before taking on another. That does not mean every backlog item is known at the start. The backlog is emergent because learning can change what work is understood to be needed.

The Sprint Goal is the single objective for the Sprint. Developers commit to it, and it gives the Sprint work coherence while leaving flexibility about the exact work. The Sprint Backlog combines the why, what, and how: the Sprint Goal, selected Product Backlog items, and an actionable plan. Developers own and update this plan as they learn. A task list without a Sprint Goal can hide whether the team is still pursuing a useful outcome.

An Increment is usable product progress toward the Product Goal. Check that the added work fits the previous Increments and works alongside them. The Definition of Done describes the quality requirements an Increment must meet. The commitment does not mean every Increment must be released immediately. It means work cannot be counted as part of the Increment unless it meets the Definition of Done.

### Commitments are not interchangeable
A Product Goal is longer-term than the Sprint Goal. The Sprint Goal guides one Sprint. The Definition of Done describes a quality state, rather than a business outcome or a Sprint objective. If a team uses “all tests pass” as its Sprint Goal, it has confused a quality measure with the reason for the Sprint. If it uses “launch the new service” as its Definition of Done, it has turned a quality description into a product outcome.

Transparency depends on clear, inspectable content. A vague Product Goal such as “improve the portal” does not help the team or stakeholders determine what future state is intended. A Sprint Goal such as “finish tickets 14 through 19” lists work but may not explain why those items belong together. A Definition of Done that says “good quality” provides no shared test for whether the Increment is complete. The Scrum Guide does not prescribe a template or required tool for these statements. The team makes the information clear enough for its context.

The Product Owner also owns effective Product Backlog management, including developing and communicating the Product Goal. Developers create the Sprint Backlog plan and are accountable for adhering to the Definition of Done. The Scrum Team is responsible for creating a valuable, useful Increment each Sprint. These responsibilities connect the artifacts, but they do not make the commitments synonyms or transfer all artifact work to one person.

### What artifact inspection can reveal
An artifact makes current understanding visible. Inspection can reveal a mismatch: selected backlog items may no longer support the Sprint Goal, or the Increment may fail a quality measure in the Definition of Done. The team can then adapt. It should not hide unfinished work by labeling it complete in a board, nor describe a forecast as a guaranteed outcome. Progress evidence should point to the artifact and commitment being inspected.

A stakeholder may ask whether a feature is ready for release. The relevant question is whether the work is in a usable Increment and meets the Definition of Done, not whether a developer moved a card to a column named “done.” If it fails the team's Definition of Done, the work is not part of the Increment. It returns to the Product Backlog for future consideration. This is a framework rule, not a local preference that can be waived to improve a status report.

```oca-walkthrough
{
  "id": "psmi-l-009-artifacts-commitments",
  "mode": "flow",
  "platform": "Scrum Framework",
  "title": "Three Scrum artifacts and their three commitments",
  "caption": "Each artifact contains information to maximize transparency of key information.",
  "trademark": "Illustrative diagram adapted from The 2020 Scrum Guide (CC BY-SA 4.0). Scrum.org and Professional Scrum Master are trademarks of Scrum.org. OpenCert Academy is not affiliated with Scrum.org.",
  "nodes": [
    {
      "id": "pb",
      "label": "Product Backlog",
      "sub": "Product Goal"
    },
    {
      "id": "sb",
      "label": "Sprint Backlog",
      "sub": "Sprint Goal"
    },
    {
      "id": "inc",
      "label": "Increment",
      "sub": "Definition of Done"
    }
  ],
  "steps": [
    {
      "label": "1. Product Backlog -> Product Goal",
      "note": "An emergent, ordered list of what is needed to improve the product. The Product Goal is its long-term objective.",
      "activeNodes": [
        "pb"
      ]
    },
    {
      "label": "2. Sprint Backlog -> Sprint Goal",
      "note": "A real-time picture of the work Developers plan to accomplish during the Sprint to achieve the Sprint Goal.",
      "activeNodes": [
        "sb"
      ]
    },
    {
      "label": "3. Increment -> Definition of Done",
      "note": "A concrete stepping stone toward the Product Goal. Work enters the Increment only when it meets the Definition of Done.",
      "activeNodes": [
        "inc"
      ]
    }
  ]
}
```

## Use commitments to reveal misaligned expectations

A benefits team has the product goal of allowing eligible residents to renew online without a phone call. During Sprint Planning, the team agrees to reduce failed identity checks for renewal applicants. Developers select backlog items to improve the identity retry flow and write an actionable plan in the Sprint Backlog. The Sprint Goal remains the outcome, even if the team changes task sequence during the Sprint.

At review time, developers demonstrate an integrated flow. One item passes unit checks but fails accessibility verification, which the team's Definition of Done requires. The Product Owner asks whether that item can be counted as part of the Increment. The answer is no. It is unfinished work and returns to the Product Backlog for future consideration. The team can still inspect the usable parts of the Increment, but it does not claim the failing item is done.

The Scrum Master can facilitate a short artifact walk-through. First, ask what future state the Product Goal describes. Second, ask how the Sprint Goal advances that state. Third, inspect the Sprint Backlog for a current plan and selected work. Finally, inspect the Increment against the Definition of Done. This sequence tests whether the artifacts tell a coherent story, without converting the Sprint Review into a status presentation.

| Artifact | Commitment | Useful inspection question |
|---|---|---|
| Product Backlog | Product Goal | What future state is the team pursuing? |
| Sprint Backlog | Sprint Goal | What is the objective and current plan for this Sprint? |
| Increment | Definition of Done | Which work is usable and meets required quality measures? |

:::predict Which commitment provides transparency and focus against which progress toward the Product Backlog is measured?
The Product Goal is the commitment for the Product Backlog. It describes a future state of the product that serves as a long-term objective for the Scrum Team.
:::

:::warning Avoid inventing extra artifacts that obscure accountability
- **Treating a board as the artifact by itself.** Inspect the information it represents and whether it is transparent.
- **Using the Product Goal as a Sprint task list.** Keep the long-term product target distinct from a Sprint's single objective.
- **Calling a group of selected items the Sprint Goal.** State why the Sprint is valuable, then show the selected work separately.
- **Counting partially verified work in the Increment.** Apply the Definition of Done consistently.
- **Assuming the Sprint Review is a release gate.** The Guide says a usable Increment may be delivered before the Sprint Review.
:::

:::exam-lens Pair Product Backlog, Sprint Backlog, and Increment correctly
- Match each of the three artifacts to its commitment.
- Distinguish the longer-term Product Goal from the Sprint Goal.
- Explain how commitments improve transparency and provide a basis for inspection.
- Determine whether work that misses the Definition of Done belongs to the Increment.

Key takeaways:

- Scrum has three artifacts and each has a distinct commitment.
- The Product Goal is in the Product Backlog and describes a future state.
- The Sprint Goal is the Developers' single objective for the Sprint.
- The Definition of Done describes the required state of the Increment.
- Artifact inspection supports adaptation when current evidence differs from the intended outcome.
:::
