---
id: pspo-l-09
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-products-6
lang: en
title: Forecast with assumptions and ranges
summary: Give stakeholders useful product timing information without disguising uncertainty as certainty.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - The Product Backlog is an emergent, ordered list
  - Developers are the people in the Scrum Team that are committed to creating any aspect of a usable Increment each Sprint
- url: https://www.scrum.org/pathway/product-owner-learning-path/managing-products-with-agility/forecasting-and-release-planning
  title: Product Owner Learning Path, Forecasting and Release Planning
  checked: '2026-12-31'
  expect:
  - Forecasting and Release Planning
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Give compliance a usable date range
A financial services company must provide a new regulatory report. The compliance team wants a date for its board. The Product Backlog includes data mapping, validation, audit output, and a vendor interface. Two field definitions remain under review, and the vendor has not confirmed when its test environment will be available. The Product Owner needs to communicate what can be forecast and what could change it.
:::

## A forecast is a conditional view

A forecast describes what may happen based on current information. It is not a guarantee. A Product Owner can help stakeholders understand likely timing, scope, and uncertainty. The forecast should name assumptions and dependencies that materially affect the result. Omitting them makes the answer sound precise while making it less useful.

The compliance team has a real planning need. It may have to schedule training, update audit procedures, or notify customers. The Product Owner should not respond with “we cannot know anything.” The team does know some things: the regulatory date, current backlog, recent delivery history, and unresolved dependencies. The task is to explain what those facts support and which uncertainty needs inspection.

The team may forecast that a first report prototype could be inspected in four to six weeks if the vendor environment arrives within two weeks and the regulator confirms the field definitions. A prototype is not a production-ready report. The Product Owner should distinguish the point when stakeholders can inspect a partial result from the point when the product can safely support compliance work.

## Use delivery evidence carefully

Past delivery can inform a forecast, but it does not guarantee future throughput. Suppose a team completed 6, 8, 7, and 5 backlog items over four recent Sprints. It would be misleading to promise “26 more items in four Sprints” if upcoming items depend on a vendor and include unknown data validation. The historical count may help form a rough range, but item sizes and conditions vary.

A forecast should also avoid treating all Product Backlog items as equally important units. A report that meets the regulatory requirement may require a few integrated capabilities, while several small dashboard improvements may not contribute. The Product Owner should work with Developers to understand what could form a usable Increment and which scope choices matter.

| Forecast statement | What it communicates | Important limitation |
|---|---|---|
| “The team completed 6 to 8 items per Sprint recently” | Recent observed throughput | Future item mix may differ |
| “A prototype may be inspected in four to six weeks” | A time range for learning | It is not production readiness |
| “Production use is likely before the regulatory date” | A broad outcome forecast | Depends on vendor and regulator decisions |
| “The report will be done on May 12” | One fixed date | Hides uncertainty and scope assumptions |

Numbers should be traceable to evidence. If the team has little historical data, say so. If the backlog is unusually uncertain, explain that. A range is useful when it reflects plausible outcomes, not when it is arbitrarily wide to avoid responsibility.

## Separate the date from the scope choice

Stakeholders often ask for one date because they also need to choose scope, staffing, or customer communication. The Product Owner can help by making options explicit. A first usable report might support one regulator format and a limited customer group. A broader capability might add historical exports, multiple formats, and self-service configuration. These choices have different value and risk.

The team can discuss which scope supports the most important outcome. Developers can clarify dependencies and technical options. The Product Owner can order the Product Backlog. Compliance specialists can interpret regulatory requirements. A decision about scope should not be made by assuming that Developers can compress any amount of work into a fixed date.

A forecast might be stated in a short format:

```text
Current view: a testable report slice in 4 to 6 weeks.
Assumptions: field definitions confirmed this week, vendor test access within 2 weeks.
Uncertainty: audit format and late data corrections are not yet understood.
Next review: after a complete end-to-end sample is inspected.
Scope option: support one required format first, then add secondary exports.
```

This statement gives the board useful information. It also says when the forecast should be revisited. If the vendor misses its access date, the team can update the forecast before the board makes a dependent decision.

## Explain confidence without false precision

A percentage such as “82 percent confident” can appear scientific while having no defensible basis. Use probability only when the team has a model or evidence that supports it. Otherwise describe confidence in ordinary terms and identify the cause of uncertainty. “We have a broad range because the external test environment is not available” is more honest than a precise probability generated from guesswork.

Confidence can vary by scope. The team may have high confidence in a report prototype and low confidence in full production integration. It may know the validation rules but not how the vendor handles rejected records. The Product Owner should not combine these into one green status that conceals the difference.

If the forecast is poor, the team can improve it by reducing uncertainty. A technical investigation might test the vendor interface. A conversation with compliance may resolve field definitions. A thin end-to-end report could expose validation problems. These activities have product value when they change a decision or increase the reliability of a future forecast.

## Revisit the forecast as evidence arrives

A forecast should change when important facts change. If the vendor opens its test environment early and the regulator confirms a stable schema, the team may narrow the range. If a data gap appears, the team may need more time or a reduced first scope. The Product Owner should update stakeholders promptly, explain the reason, and describe available options.

Changing a forecast is not the same as failing to deliver a promise. A forecast is conditional. If the team did make a commitment, clarify what was committed and by whom. Avoid using the word “forecast” to disguise an executive mandate. Product ownership requires honest information about whether a date and scope are feasible.

Do not motivate Developers by asking for overtime to make a forecast look better. Such pressure can reduce quality, hide work, and damage the team’s ability to learn. If a date is fixed by law, inspect scope and risk. The Definition of Done remains important. An Increment that does not meet the Definition of Done should not be presented as complete product value.

:::predict The vendor test environment is delayed by three weeks. What should the Product Owner do with the forecast?
Update the assumptions and likely range, explain the impact on scope and timing, and offer options such as a smaller prototype or a different learning step. Do not retain the old date as if the dependency had no effect.
:::

:::exam-lens Forecasting is not a commitment by default
A forecast is a conditional view informed by evidence. Strong answers state assumptions, discuss scope and dependencies, and revise the view when facts change. Do not confuse a delivery date request with proof that the work is predictable.
:::
