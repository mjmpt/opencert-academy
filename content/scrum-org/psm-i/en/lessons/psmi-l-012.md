---
id: psmi-l-012
exam: psm-i
objective_ids:
- psmi-framework-6
lang: en
title: Maintaining quality when work is unfinished
summary: Respond transparently when an item or Increment fails the agreed Definition of Done.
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

:::brief Unfinished Sprint work arrives at the review boundary
A municipal data team finds a privacy regression during final integration checks. The Sprint Goal remains useful, but one selected backlog item cannot meet the team’s Definition of Done before the Sprint ends. The Developers need to adapt the plan and report the Increment accurately without weakening quality or hiding risk.
:::

## Handle incomplete work transparently without distorting metrics

### Apply the commitment to evidence
The Definition of Done is not an aspiration to reach later. It is the formal quality description for the state of the Increment. Developers are required to conform to it. If work does not meet the Definition of Done, it cannot be counted as part of the Increment. The work returns to the Product Backlog for future consideration. This keeps the team's transparency aligned with what is actually usable and verified.

This rule can be uncomfortable when a Sprint is near its end or stakeholders expect a feature. Scrum's artifacts and commitments exist to make the real state visible, not to protect a forecast or avoid a difficult conversation. A Scrum Team remains accountable for creating a valuable, useful Increment every Sprint, but it does not satisfy that accountability by calling incomplete work complete.

The Definition of Done applies to the Increment, not just to an isolated ticket label. An Increment is additive to prior Increments and thoroughly verified so that the Increments work together. Multiple Increments may be created in a Sprint. Work that meets the definition can form an Increment even if another backlog item remains unfinished. The team should be precise about what is included and avoid suggesting that an unverified part belongs to it.

The quality commitment is also separate from the Sprint Goal. The Sprint Goal supplies a single objective; the Definition of Done supplies the quality state required for Increment work. If one item fails a privacy measure, Developers inspect the Sprint Goal and adapt the Sprint Backlog plan. They may change the plan or collaborate with the Product Owner to renegotiate scope without endangering the goal. The quality rule remains in effect.

### Transparency during inspection
The team should make the issue visible with enough context for stakeholders to understand the impact. “Not done” is clearer than “almost done” when the latter could be interpreted as part of the Increment. The team can explain what evidence is missing, what work remains, and what decision is needed. It should not imply that a later test result already exists.

At the Sprint Review, the team and stakeholders inspect the outcome and consider future adaptations. The event is not limited to a presentation. However, an item that fails the Definition of Done cannot be presented as part of the Increment. The team can discuss the impediment or unfinished work transparently, while making clear that it is not an Increment contribution. The Product Backlog may be adjusted based on what the team and stakeholders learn.

The Scrum Master can help people understand why the team must uphold the commitment and can help remove impediments. The Scrum Master does not lower the Definition of Done to satisfy a deadline. The Product Owner is accountable for value and backlog management, but cannot override Developers' requirement to conform. Developers create the Sprint Backlog and are responsible for quality through adherence to the Definition of Done.

### Improve the system without concealing the result
A recurring failure may indicate that the team's workflow or Definition of Done needs attention. The team can inspect its practices and improve them. If an organizational standard applies, the team cannot define a weaker minimum. If multiple Scrum Teams build one product, they mutually define and comply with one shared Definition of Done. This allows combined Increments to be inspected consistently.

Improvement does not mean adding every possible control. The Scrum Guide leaves specific tactics to the context. The team should choose quality measures appropriate to the product and any organizational requirements. A municipal privacy regression may call for a clear privacy check, but the exact test method is a local engineering choice. Avoid presenting a particular tool or workflow as a Scrum requirement unless it appears in the Guide.

The Definition of Done is a commitment associated with the Increment. It helps the team and stakeholders make decisions against a common quality boundary. When evidence reveals a failure, adapt work and communicate the current state. Do not rewrite the history of the Increment, quietly omit a failed measure, or count an incomplete item to preserve a metric.

## Return unfinished items to the Product Backlog cleanly

The municipal data team has a Sprint Goal to let residents correct an address in a permit application. During integration, the privacy check finds that an internal identifier appears in an exported audit record. The team investigates and confirms that the defect violates its Definition of Done. The planned release date does not change that result.

Developers update the Sprint Backlog and collaborate with the Product Owner about scope. If the goal can still be met with a narrower set of completed items, they renegotiate that scope and preserve the goal. The failing item remains outside the Increment and returns to the Product Backlog. If the defect makes the Sprint Goal obsolete, the Product Owner can consider cancellation. A single difficult item alone does not grant anyone authority to cancel.

At the Sprint Review, the team presents the usable Increment and reports the privacy issue as unfinished work. It does not present the failed item as a completed Increment component. The stakeholders inspect what exists and discuss future adaptations. At the Retrospective, the team can examine how the data exposure escaped earlier checks and decide how to improve its process.

| Situation | Correct response | Avoid |
|---|---|---|
| A quality measure has not been verified | Keep the item outside the Increment until evidence meets the definition | Assume a green task status proves quality |
| One item is unfinished but the Sprint Goal remains useful | Adapt plan and renegotiate scope with the Product Owner | Cancel automatically or weaken quality |
| Multiple teams build one product | Use one mutually defined Definition of Done | Count work under incompatible local meanings |
| A defect reveals a process gap | Inspect and improve practices | Retroactively label the failed item complete |

:::predict A Product Backlog item fails one Definition of Done check when the Sprint ends. Can the team count it as Done and finish the check next Sprint?
No. Unfinished work cannot be released or presented at the Sprint Review as Done; it returns to the Product Backlog for future consideration by the Product Owner.
:::

:::warning Avoid hiding undone work or claiming partial credit
- **Protecting a metric instead of transparency.** Report the real Increment state, including unfinished work.
- **Assuming the Sprint must end with every selected item done.** The commitment concerns quality of Increment work; backlog scope can adapt.
- **Treating the Sprint Review as permission to show incomplete Increment work.** Discuss it transparently, but do not claim it as part of the Increment.
- **Letting a deadline overrule the Definition of Done.** Preserve the quality boundary and adapt the plan.
- **Confusing impediment removal with quality waiver.** Remove barriers while retaining required quality measures.
:::

:::exam-lens Verify what happens to items that miss the Definition of Done
- Apply the Definition of Done when evidence is incomplete or fails a measure.
- Distinguish unfinished backlog work from the Increment.
- Explain how Developers adapt the Sprint Backlog while maintaining the Sprint Goal.
- Identify when a Product Owner may cancel a Sprint and what multi-team consistency requires.

Key takeaways:

- A failed Definition of Done measure means the work is not part of the Increment.
- Be explicit about what is usable, verified, unfinished, and included.
- Developers may adapt plans and negotiate scope while protecting the Sprint Goal.
- The Product Owner alone can cancel a Sprint when its goal becomes obsolete.
- Inspect recurring quality failures and improve practices without concealing the current result.
:::
