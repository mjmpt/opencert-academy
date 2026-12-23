---
id: psmi-l-011
exam: psm-i
objective_ids:
- psmi-framework-6
lang: en
title: Definition of Done as a shared quality boundary
summary: Apply a product-wide Definition of Done to decide what may count as part of an Increment.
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

:::brief Two teams disagree on what Done means before release
A health technology team is preparing a patient scheduling change for a Sprint Review. The feature works in a developer environment, but the audit trail test has not run and keyboard navigation has not been checked. The Product Owner wants a release date, while Developers need a transparent decision about what is complete.
:::

## Establish the Definition of Done as a quality boundary

### What the Definition of Done means
The Definition of Done states the quality requirements that determine whether an Increment is complete. It is the commitment for the Increment. A Product Backlog item contributes to an Increment once it meets those requirements. Work cannot be considered part of an Increment unless it meets the Definition of Done.

This definition protects transparency. Everyone inspecting the Increment has a shared understanding of what was completed. Without a common quality boundary, one person may mean “code written,” another may mean “tested,” and a stakeholder may infer “ready for use.” The Definition of Done makes the team's claim inspectable. It does not guarantee that the product has no defects. It says which quality measures the team has agreed are required for an Increment.

The Scrum Guide does not prescribe a universal checklist. The Definition of Done should be appropriate for the product. When it is part of organizational standards, Scrum Teams must follow that standard as a minimum. A team may add stricter measures to suit its context, but it cannot silently weaken an organizational minimum. If multiple Scrum Teams work together on one product, they must mutually define and comply with the same Definition of Done. This shared rule helps their Increments work together.

Developers are required to conform to the Definition of Done. The Scrum Master helps the team understand Scrum and supports effectiveness, but does not certify work on behalf of Developers. The Product Owner can clarify value and backlog decisions, but cannot declare an item part of the Increment when it fails the agreed Definition of Done. Accountability for creating a valuable, useful Increment belongs to the Scrum Team.

### Done, usable, released, and presented
These words describe related but different states. Work meeting the Definition of Done is part of an Increment. The Increment must be usable to provide value. Whether and when it is released is a product decision, and the Guide allows delivery before the Sprint Review. The Sprint Review is not a gate to releasing value. Conversely, an incomplete item cannot be released or even presented at the Sprint Review as part of the Increment if it does not meet the Definition of Done. It returns to the Product Backlog for future consideration.

A team's checklist can include verification, integration, or documentation measures where the product requires them. The specific measures are contextual, so a learner should not infer a single mandatory software testing checklist from Scrum. The important decision is consistent conformance to the applicable Definition of Done, including any organizational minimum. Do not confuse a local release approval or regulatory sign-off with the Definition of Done unless the team's quality description actually includes that measure.

When the team learns that its current definition is inadequate, it can inspect and improve its practices. It should not alter the definition retroactively to make a failed item appear complete. Changes should be transparent and applied consistently. If a necessary quality measure cannot be met, the honest result is that the item has not met the Definition of Done.

### The Definition of Done and quality
Quality is not a final phase assigned to a separate group after Developers finish. The Definition of Done establishes the quality state required for work to be in the Increment. Developers instill quality by adhering to it. This keeps quality visible during the Sprint rather than hiding unfinished work behind a late handoff.

A useful Definition of Done is clear enough that different team members can reach the same conclusion from evidence. “Ready for production” may be ambiguous if people disagree about what readiness means. More specific language can name the relevant quality measures, such as verified audit events for a regulated workflow. The Scrum Guide does not mandate wording, format, or a particular testing method. Teams select measures that fit the product and applicable standards.

The definition should not be confused with acceptance details for one backlog item. A Product Backlog item may have examples or conditions describing its behavior. Those details explain what that item should do. The Definition of Done describes the quality state required across work counted in the Increment. Both can matter. Passing an item-specific acceptance example does not excuse a failure against the Definition of Done.

```oca-walkthrough
{
  "id": "psmi-l-011-dod-gate",
  "mode": "flow",
  "platform": "Scrum Framework",
  "title": "From Product Backlog item to Done Increment",
  "caption": "Work that fails to meet the Definition of Done cannot be released or presented as Done.",
  "trademark": "Illustrative diagram adapted from The 2020 Scrum Guide (CC BY-SA 4.0). Scrum.org and Professional Scrum Master are trademarks of Scrum.org. OpenCert Academy is not affiliated with Scrum.org.",
  "nodes": [
    {
      "id": "pbi",
      "label": "Backlog Item",
      "sub": "Selected in Sprint"
    },
    {
      "id": "build",
      "label": "Integrated Work",
      "sub": "Built by Developers"
    },
    {
      "id": "dod",
      "label": "Definition of Done",
      "sub": "Shared quality check"
    },
    {
      "id": "inc",
      "label": "Increment",
      "sub": "Usable stepping stone"
    }
  ],
  "steps": [
    {
      "label": "1. Select item for Sprint",
      "note": "Developers select Product Backlog items that support the Sprint Goal.",
      "activeNodes": [
        "pbi"
      ]
    },
    {
      "label": "2. Build and integrate",
      "note": "Work is developed, integrated, and tested continuously during the Sprint.",
      "activeNodes": [
        "build"
      ]
    },
    {
      "label": "3. Verify against Definition of Done",
      "note": "Confirm the work meets every organizational and team quality measure.",
      "activeNodes": [
        "dod"
      ]
    },
    {
      "label": "4. Born as Increment",
      "note": "The moment an item meets the Definition of Done, an Increment is born and can be inspected at Sprint Review.",
      "activeNodes": [
        "inc"
      ]
    }
  ]
}
```

## Align multiple Scrum Teams on a shared minimum standard

The health technology team has a shared Definition of Done requiring integrated changes to pass the team's stated audit-trail and accessibility checks. The scheduling flow works in a developer environment, but its audit trail test has not run and keyboard access is unknown. Developers inspect the evidence and conclude the item does not meet the Definition of Done. The item is not included in the Increment and returns to the Product Backlog for future consideration.

The team still demonstrates the usable, completed parts of its Increment. It explains the unfinished item transparently and avoids claiming that it is done. If several teams contribute to the same product, they use the same mutually defined Definition of Done so one team's local interpretation cannot create an incompatible claim of completion.

A practical review sequence is:

1. Identify the product's Definition of Done and any organizational minimum.
2. Inspect evidence for each relevant quality measure.
3. Decide whether the item meets the Definition of Done, not merely whether its code or task is complete.
4. Include only conforming work in the Increment.
5. Return nonconforming work to the Product Backlog and make the status transparent.

| Term | What it answers | Scrum implication |
|---|---|---|
| Item-specific acceptance detail | Does this item behave as described? | Helps refine and inspect the item |
| Definition of Done | Does the work meet required quality measures? | Determines whether it may be part of the Increment |
| Usable Increment | Can the integrated result provide value? | Required for an Increment to provide value |
| Release decision | When is value delivered to users? | May occur before the Sprint Review |

:::predict When multiple Scrum Teams work together on the same product, must they share the same Definition of Done?
They must mutually define and comply with the same Definition of Done. Individual teams may add stricter standards if needed, without weakening the shared minimum.
:::

:::warning Avoid lowering the Definition of Done to hit a Sprint date
- **Treating “code complete” as Done.** Inspect the agreed quality measures.
- **Waiving an organizational minimum.** The team's Definition of Done can be more stringent, not less than the applicable organizational standard.
- **Using different Definitions of Done across teams on one product.** Teams must mutually define and comply with the same one.
- **Equating Done with released.** A usable Increment may be delivered before the Sprint Review, but release timing is distinct.
- **Changing the checklist to rescue a failed item.** Make improvements transparently and do not relabel past evidence.
:::

:::exam-lens Distinguish Done, usable, released, and organization standards
- State what the Definition of Done describes and why it is a commitment.
- Decide whether work that misses a required quality measure belongs to an Increment.
- Explain the organization-standard minimum and multi-team shared-definition rules.
- Distinguish item acceptance details, Definition of Done, usability, and release timing.

Key takeaways:

- The Definition of Done formally describes the Increment's required quality state.
- Work that does not meet it is not part of the Increment.
- Organizational standards set a minimum, and teams on one product share a Definition of Done.
- Done, usable, presented, and released are related but distinct.
- Evidence and consistent conformance make quality transparent.
:::
