---
id: pspo-l-04
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-products-2
lang: en
title: Revisit a Product Goal when conditions change
summary: Decide whether new evidence calls for a backlog adjustment or a new product target.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - The Product Goal describes a future state of the product
  - The Product Owner is accountable for maximizing the value of the product
- url: https://www.scrum.org/pathway/product-owner-learning-path/understanding-and-applying-the-scrum-framework/scrum-artifacts
  title: Product Owner Learning Path, Scrum Artifacts
  checked: '2026-12-31'
  expect:
  - Scrum Artifacts
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Patients abandon a new appointment flow
A clinic network set a Product Goal to increase online appointment completion. In a six-week pilot, patients often leave when the system asks for insurance details before showing available times. Operations suggests a smaller goal to reduce call-center load. Clinicians ask for better appointment notes. The Product Owner must decide whether the evidence changes backlog ordering or invalidates the target itself.
:::

## Separate the target from the current route

A Product Goal gives the Scrum Team a future state to plan toward. It should help the team decide what product improvements matter. The path toward that state can change. If evidence shows that one screen causes abandonment, the team can adapt the Product Backlog without changing the goal. The goal can remain “patients can schedule suitable appointments without avoidable assistance,” while the team tests a different order for insurance questions.

Changing a goal is a larger decision. It alters the target that organizes Product Backlog work. The Product Owner should consider a change when the desired future state is no longer valuable, feasible, or consistent with the product’s purpose. A stakeholder’s request for a new feature does not automatically justify replacing the goal. Nor should a goal stay unchanged simply because it appears in a quarterly plan.

The clinic’s evidence is incomplete. Patients leave at a particular step, but the team does not yet know why. Some may lack policy details. Others may be comparing appointment times before calling an insurer. Some may need accessibility support. The observation identifies a point worth inspecting. It does not prove which redesign will improve the outcome.

## Make a disciplined decision from the pilot

The Product Owner should ask what the team measured. How many patients began the flow? How many reached each step? What share completed an appointment? Were canceled sessions counted? Did the sample include different clinic types and insurance plans? A finding from one clinic may not represent the whole network.

Suppose 120 patients start the pilot. 72 reach the appointment list, 45 choose a time, and 39 confirm. The team observes that 48 left before seeing a time. That is a useful signal, but the numbers alone do not show whether the insurance prompt caused the exits. Interviewing a sample of those patients, observing the flow, and checking support calls may help distinguish friction from other causes.

| Evidence | Possible interpretation | Follow-up question |
|---|---|---|
| Many exits occur before available times appear | Patients may want to see options first | Do they have details needed for a later insurance check? |
| Calls rise after patients leave the pilot | The flow may not answer eligibility questions | Are callers asking about coverage, provider choice, or booking errors? |
| Some patients finish only with staff help | The online path may not support all users | Which access needs are missing from the current design? |
| Completion improves in one clinic | The change may work for a local context | Does that clinic differ in staff process or patient mix? |

Evidence should inform a decision, not become a performance score detached from the product. If an experiment reveals a usability problem, the team might move insurance details later in the flow. It might first test a clickable prototype or a staff-assisted flow. Developers can examine technical and privacy implications. The Product Owner can make the product choice and explain its rationale.

## Decide when to change the Product Goal

The Product Owner should inspect whether the Product Goal’s assumptions still hold. Perhaps the goal assumes patients prefer self-service, but interviews reveal that most want help comparing providers. Perhaps the goal assumes appointment completion is the primary outcome, but clinics need fewer missed visits. These findings may point to a different target.

A change is justified when the desired state itself no longer expresses the product’s most valuable direction. In that case, the Product Owner should make the change visible to the Scrum Team and stakeholders. Explain which evidence triggered the decision, what new state the team will pursue, and which work is no longer useful. The Product Backlog can then be reordered around the new target.

By contrast, if patients still need easier scheduling and the current design creates avoidable friction, the goal may remain. The team can change backlog items, acceptance details, or the next experiment. A Product Goal should provide continuity of purpose, not lock the team into a particular interface or workflow.

The distinction prevents two common errors. The first is goal churn. Every new request becomes a new goal, so the team loses focus and cannot build useful product knowledge. The second is sunk-cost defense. Leaders preserve an outdated goal because they already funded it, even when evidence suggests the underlying need has changed. Empirical product management requires both stability and willingness to adapt.

## Manage disagreement without disguising it

The clinic’s stakeholders may value different outcomes. Operations wants fewer calls. Clinicians want better context. Patients want a convenient appointment. The Product Owner should not collapse this conflict into a phrase such as “improve experience” and assume that agreement exists. Identify the outcomes, constraints, and affected groups.

A Product Goal can describe a shared future state, but it does not guarantee that every stakeholder receives every preferred feature. The Product Owner can explain which tradeoff is being made and why. If reducing call-center volume would make it harder for patients with complex needs, the product may need both a self-service path and a supported alternative. The team can then inspect whether both approaches work.

The Sprint Review can help the Scrum Team and stakeholders inspect the Increment and changes in the environment. It is an opportunity to discuss product direction, not a sign-off ceremony. If new evidence appears, stakeholders can help identify implications. The Product Owner remains accountable for managing the Product Backlog and making the next ordering decision.

## Keep decisions reversible when possible

When evidence is weak and the cost of learning is low, choose a bounded experiment. The team might test the order of insurance questions in a prototype, then inspect whether patients can find a suitable time. If the experiment has meaningful privacy or operational risk, the team must account for that before exposing it to patients. Small does not mean careless.

A useful experiment specifies a question and a decision. For example: “If patients can see appointment times before entering detailed insurance data, will more of them reach a suitable time without increasing later booking failures?” The result could lead to a product change, a revised hypothesis, or no change. If every outcome would lead to the same decision, the experiment is not helping the team learn.

The Product Owner should communicate uncertainty in plain language. “The pilot suggests that the insurance step may create friction. We have not established the cause. The next test will compare two flow orders and monitor successful bookings and later support contacts.” This is more useful than claiming that a redesign will solve abandonment.

:::predict Forty-eight of 120 pilot patients leave before seeing appointment times. Is that enough to replace the Product Goal?
No. It is a signal to inspect the flow and its assumptions. The result may call for backlog changes or a bounded experiment. Replacing the goal requires evidence that the desired future state itself is no longer the right target.
:::

:::exam-lens Distinguish adaptation of means from adaptation of the target
A Product Goal can remain valid when the team changes its solution or backlog order. Change the goal when evidence shifts the desired future state or its value. Explain the decision and make the new direction transparent.
:::
