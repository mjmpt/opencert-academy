---
id: psmi-l-002
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-framework-1
lang: en
title: Inspect, adapt, and learn in short feedback loops
summary: Connect inspection to timely adaptation without mistaking metrics for certainty.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide
  checked: '2026-12-13'
  expect:
  - Inspection enables adaptation
  - the adjustment must be made as soon as possible
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies (Scrum.org)
  checked: '2026-12-13'
  expect:
  - continual improvement
  - Scrum is based on empiricism
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Billing team adapts after a failed checkout assumption
A utilities provider is replacing a paper-based field inspection process with a mobile application. After the first Sprint, the team reports that the core form works, but technicians in a low-connectivity region cannot submit it reliably. The release plan assumed continuous connectivity, and a manager asks the team to keep the original schedule while gathering more data later. The Scrum Team needs to inspect what it has learned and adapt its next steps while the evidence is fresh.
:::

## Run short empirical loops anchored by evidence

### The empirical loop

Scrum combines iterative and incremental work to improve predictability and control risk. An increment gives people something concrete to inspect. Inspection reveals a variance, a new constraint, or a result that differs from expectation. Adaptation changes the product or the process in response. The loop is useful only when all three pillars are present. Transparency makes the state visible; inspection evaluates it; adaptation changes direction where needed.

Inspection is not a fault-finding exercise. It is a deliberate examination of artifacts and progress toward agreed goals to detect undesirable variance or problems. The Scrum events provide cadence for that examination. The Daily Scrum gives Developers an opportunity to inspect progress toward the Sprint Goal and adapt their plan. Sprint Review examines the product outcome and the environment with stakeholders. Sprint Retrospective examines how the last Sprint went, including people, interactions, processes, tools, and the Definition of Done.

The events have different objects and participants, so they are not interchangeable. A Daily Scrum is for Developers and focuses on the Sprint Goal and the next actionable plan. A Sprint Review involves the Scrum Team and stakeholders in inspecting outcomes and determining future adaptations. A Retrospective focuses on quality and effectiveness. Holding a meeting without inspecting the relevant subject does not create empiricism. Conversely, Developers can adapt their plan during the day; they do not have to wait for the next Daily Scrum to respond to new information.

### Adaptation should follow evidence promptly

When a process deviates outside acceptable limits or a product result is unacceptable, the relevant process or materials should be adjusted as soon as possible to reduce further deviation. Delay has a cost. A team that learns its form loses submissions in weak coverage may create more unusable work if it continues optimizing only for strong connectivity. Prompt adaptation does not mean making a rushed permanent change from one anecdote. It means reducing the gap between discovering a meaningful signal and taking a proportionate next step.

The adaptation can be a change to the product, a revised plan, or a change to a working approach. For the utilities team, Developers might test a local draft-and-sync behavior, discuss a focused slice with the Product Owner, and revise the Sprint Backlog. The Product Backlog may be reordered if the discovery changes the relative value of upcoming work. If the Product Goal itself is no longer useful, the Product Owner may consider whether to continue toward it. A Scrum Master can help people understand the framework and remove barriers, but does not choose technical solutions for Developers.

### Data informs judgment but does not remove it

Forecasts and charts can help teams understand what has happened. They cannot make complex work certain. For complex work, the Scrum Guide grounds forecasts in observed results. Use the evidence from completed work to make the next decision. A trend is evidence for a forecast, not a promise. Teams should state the assumptions behind estimates and revisit them as results arrive.

For example, “the last three deployments passed the connectivity test” is an observation. “All technicians will be able to submit reliably” is a broader claim that may not follow from the observed sample. The team can inspect the geographic and device coverage of its tests, then choose a useful experiment. The decision should match the uncertainty and risk. When the evidence is weak, a small safe test may be better than a broad redesign or a rigid release commitment.

A Sprint provides a fixed horizon for inspection, but it does not freeze all learning. The Sprint Goal gives coherence, while scope can be clarified and renegotiated with the Product Owner as more is learned, provided changes do not endanger that goal. The Developers adapt their Sprint Backlog plan. If the Sprint Goal becomes obsolete, only the Product Owner has authority to cancel the Sprint. That is a specific decision, not a general mechanism for erasing inconvenient variance.

| Situation | Useful inspection | Proportionate adaptation |
|---|---|---|
| New user failure appears | Inspect the usable Increment and relevant user evidence | Test a focused change and update the plan |
| Work is behind a chart forecast | Inspect actual progress toward the Sprint Goal | Reforecast from observed work and discuss scope |
| A process problem recurs | Inspect the working process in Retrospective | Select an improvement and evaluate its effect |
| Product direction loses relevance | Inspect outcomes and stakeholder needs | Product Owner reconsiders Product Goal or backlog order |

```oca-walkthrough
{
  "id": "psmi-l-002-empiricism-loop",
  "mode": "flow",
  "platform": "Scrum Framework",
  "title": "Empirical process control cycle in Scrum",
  "caption": "Three empirical pillars turn visible observations into timely team adaptation.",
  "trademark": "Illustrative diagram adapted from The 2020 Scrum Guide (CC BY-SA 4.0). Scrum.org and Professional Scrum Master are trademarks of Scrum.org. OpenCert Academy is not affiliated with Scrum.org.",
  "nodes": [
    {
      "id": "transparency",
      "label": "Transparency",
      "sub": "Shared visible state"
    },
    {
      "id": "inspection",
      "label": "Inspection",
      "sub": "Detect variance early"
    },
    {
      "id": "adaptation",
      "label": "Adaptation",
      "sub": "Adjust plan or process"
    },
    {
      "id": "learning",
      "label": "Updated Artifact",
      "sub": "Next observable increment"
    }
  ],
  "steps": [
    {
      "label": "1. Make state transparent",
      "note": "The team exposes actual work, quality evidence, and remaining uncertainty in its artifacts.",
      "activeNodes": [
        "transparency"
      ]
    },
    {
      "label": "2. Inspect frequently",
      "note": "Scrum events create regular opportunities to inspect progress toward goals and product outcomes.",
      "activeNodes": [
        "inspection"
      ]
    },
    {
      "label": "3. Adapt promptly",
      "note": "When an aspect deviates outside acceptable limits, adjust the process or material as soon as possible.",
      "activeNodes": [
        "adaptation"
      ]
    },
    {
      "label": "4. Capture learning",
      "note": "Reflect the updated understanding in the Product Backlog, Sprint Backlog, or working agreements.",
      "activeNodes": [
        "learning"
      ]
    }
  ]
}
```

## Close the inspection and adaptation loop promptly

The field application team receives reports from three technicians who worked in areas with intermittent service. The developers first reproduce the failure with a device in airplane mode, then inspect logs and confirm that the form data disappears after submission fails. This establishes a more precise observation than “mobile sync is broken.” The team notes which app version, workflow, and network condition produced the issue.

During the Daily Scrum, the Developers inspect how the finding affects progress toward the Sprint Goal: “Let a technician record an inspection in the field and deliver it to dispatch.” They update the Sprint Backlog to include a small investigation and a test for preserving a draft. They discuss the next day's plan rather than giving individual status reports to a manager. The Product Owner collaborates on scope trade-offs. The Sprint Goal remains relevant, so the team continues while adapting the work.

At Sprint Review, technicians and dispatch staff inspect the working flow. The team demonstrates both a successful online submission and the new behavior under weak connectivity. Stakeholders point out that duplicate submissions could create safety confusion. The team records that risk and inspects a design for idempotent retry behavior in a later slice. At Retrospective, the team notices that field users were invited too late. It chooses to involve a technician during backlog refinement and checks in the next Sprint whether earlier feedback reduced rework.

A simple decision record keeps the loop explicit:

```text
Observed: submission loses a saved form during an offline test.
Impact: the Sprint Goal is still achievable, but reliability is at risk.
Adaptation: preserve a local draft and test reconnect behavior.
Follow-up: inspect duplicate handling with dispatch users at Review.
```

This record does not replace the Scrum artifacts. It helps the team communicate what it learned and why it changed its plan. The Sprint Backlog remains the Developers' plan and evolves as understanding improves. The Product Owner owns Product Backlog ordering and can use the new evidence to revisit priority. The team then compares actual results with the expectation rather than assuming the chosen adaptation worked.

:::predict A team discovers mid-Sprint that users misunderstand a required billing field. Should it wait until next quarter's roadmap meeting to respond?
No. Scrum promotes prompt adaptation based on observed evidence, while keeping the current Sprint Goal in view.
:::

:::warning Avoid delayed inspection and unexamined assumptions
- **Waiting for a scheduled event to respond.** Events provide cadence, but Developers can adapt their plan whenever they learn something material.
- **Treating a chart as certainty.** Use observed results to forecast, state uncertainty, and revise the forecast as evidence changes.
- **Using the Daily Scrum as a manager status round.** Focus it on progress toward the Sprint Goal and an actionable plan.
- **Confusing event purposes.** Inspect product outcomes with stakeholders at Review and team effectiveness at Retrospective.
- **Changing scope without protecting the goal.** Collaborate with the Product Owner and ensure the Sprint Goal is not endangered.
:::

:::exam-lens Connect each Scrum event to inspection and adaptation
- Match each Scrum event to the kind of inspection it supports.
- Identify when new evidence calls for adapting the Sprint Backlog or Product Backlog.
- Explain why forecasts remain uncertain in complex work.
- Recognize who may cancel a Sprint and under what condition.

Key takeaways:

- Empiricism links visible evidence, inspection, and adaptation.
- Events create a regular opportunity to inspect and respond.
- The Daily Scrum focuses on the Sprint Goal and an actionable plan.
- Sprint Review inspects outcomes with stakeholders; Retrospective examines effectiveness.
- Developers adapt their plan as new information appears, while the Product Owner may cancel an obsolete Sprint Goal.
:::
