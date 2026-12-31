---
id: pspo-l-15
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-framework-3
lang: en
title: Protect product quality with the Definition of Done
summary: Report usable product state accurately and keep quality separate from scope pressure.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - The Definition of Done is a formal description of the state of the Increment
  - Work cannot be considered part of an Increment unless it meets the Definition of Done
- url: https://www.scrum.org/pathway/product-owner-learning-path/understanding-and-applying-the-scrum-framework/done
  title: Product Owner Learning Path, Done
  checked: '2026-12-31'
  expect:
  - Done
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief “The code is merged, so call it complete”
A payments team merges a checkout change before a seasonal campaign. Automated verification passes for four currencies but fails for the fifth, which is used by a small customer group. Sales asks the Product Owner to call the feature complete so it can appear in the launch announcement. The Product Owner must distinguish scope pressure from the product’s agreed quality state.
:::

## Definition of Done makes quality transparent

The Definition of Done is a formal description of the state of the Increment when it meets the product’s quality measures. It creates a shared understanding of what work must satisfy before it can be considered part of the Increment. When a Product Backlog item does not meet the Definition of Done, it is not part of the Increment.

This distinction matters to the Product Owner because stakeholders make product decisions from the state they can see. If the team calls the checkout change complete while one supported currency fails, a customer may rely on a capability that is not usable. The issue is not that every test failure blocks every release in every product. The issue is that the team should not misrepresent the Increment or quietly redefine quality under pressure.

If the organization has a Definition of Done, all Scrum Teams must follow it as a minimum. A Scrum Team may make its Definition of Done more stringent for its product. A team cannot make a weaker local definition to avoid an organizational standard. The Product Owner should understand the applicable definition, while Developers are accountable for instilling quality by adhering to it.

## Separate the quality boundary from optional scope

A stakeholder may suggest removing the fifth currency from the release. That could be a valid product scope decision if the product can safely and transparently support a smaller group. It is not automatically a valid Definition of Done change. The team must understand whether the failing currency is part of the product’s supported behavior and whether the quality standard applies to all supported currency paths.

The Product Owner can ask Developers what the failure means. Is the code defective? Is the test environment wrong? Does the feature require a data migration? Can a smaller, usable capability be separated from the failing path without pretending that the whole item is Done? Developers should inspect the implementation and quality evidence. The Product Owner contributes product context and decides whether a reduced scope still provides value.

| Situation | Product state | Appropriate product conversation |
|---|---|---|
| Test environment has invalid currency data | Quality evidence may be unreliable | Verify the test setup before describing the product as defective |
| Fifth currency path is broken | Change does not meet agreed quality | Keep it out of the Increment and inspect scope options |
| Fifth currency is not supported by this capability | Scope may be narrower by design | Make the limitation explicit and confirm it is safe |
| Stakeholder wants an exception only for launch | Quality boundary is under pressure | Do not relabel unfinished work as Done |

A Definition of Done should be practical and shared. It may include integration, testing, security checks, documentation, or deployment conditions where appropriate. Scrum does not prescribe one universal checklist. The team should choose quality measures suitable for the product and follow any organizational minimum.

## Explain what is usable, not just what was attempted

A useful update might say: “The checkout change is integrated. Four currencies pass. One supported currency fails verification, so this change does not meet our Definition of Done and is not part of the Increment. The team is investigating whether the issue is in the currency calculation or test data. We will update the release options after that check.” This is specific, transparent, and does not hide progress.

Avoid “90 percent done” without a shared definition. Percentage estimates often combine incomparable work. If the product is 90 percent implemented but no one can safely use it, the percentage does not represent product value. A completed activity is not the same as a usable Increment.

The Sprint Backlog can show the Developers’ plan for addressing the failure. Developers adapt that plan as they learn. The Product Owner should not assign the debugging task to a particular person. If the issue changes expected scope, the Product Owner and Developers can discuss how to preserve the Sprint Goal or whether it should be renegotiated. Quality remains a condition of the Increment.

## Consider technical debt and future product cost

A shortcut around the failed currency test may seem inexpensive because the campaign date is near. The future cost could be larger. A workaround can create inconsistent calculations, customer support cases, or a later migration. The Product Owner should consider both immediate and long-term consequences when ordering product work.

Not every technical improvement must be delivered immediately. The Product Owner and Developers can discuss the risk and when it should be addressed. But a risk should not be hidden by calling a nonconforming change Done. If the Definition of Done is not met, make the state clear. If the product has a separate release decision, evaluate the release with accurate information.

A product can also have explicit quality limits. For example, an experimental feature may be available only to a small internal group. If the product’s Definition of Done supports that limited Increment, the team can release it under those constraints. The important point is that the scope and quality state are understood and transparent.

## Use the review to inspect the Increment honestly

At the Sprint Review, the Scrum Team and stakeholders inspect the outcome and adapt what to do next. If the checkout change is not Done, do not present it as a completed Increment. The team can explain what it learned, show the failure safely, and discuss the next options. The event is not a pass/fail ceremony, but honest inspection depends on a credible account of product state.

The Product Owner should also avoid shielding the team from useful feedback. A stakeholder may identify a currency use case the team missed. That information can change the Product Backlog. The Product Owner can incorporate it into ordering after considering customer impact, risk, and other work. The Review does not transfer backlog ownership to attendees.

:::predict The fifth currency is rarely used, and the campaign is tomorrow. Can the Product Owner mark the entire checkout item Done?
No. The Product Owner should not misstate the agreed quality state. The team can discuss a smaller supported scope or a release decision if the product genuinely supports it, but unfinished work cannot be labeled Done merely because a date is close.
:::

:::exam-lens Quality and scope are different decisions
The Definition of Done describes the quality state required for an Increment. Product scope and backlog ordering can change, but work that does not meet the applicable Definition of Done is not part of the Increment. Look for answers that preserve transparency rather than report partial work as usable.
:::
