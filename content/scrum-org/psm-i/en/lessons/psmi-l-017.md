---
id: psmi-l-017
exam: psm-i
objective_ids:
- psmi-products-1
lang: en
title: Forecasting outcomes and planning a release
summary: Build a release forecast from current evidence, expose assumptions, and update it as conditions change.
origin: ai-draft
sources:
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies (Scrum.org)
  checked: '2026-12-13'
  expect:
  - Coaching
- url: https://www.scrum.org/assessments/professional-scrum-master-i-certification
  title: Professional Scrum Master I Certification (Scrum.org)
  checked: '2026-12-13'
  expect:
  - Forecasting & Release Planning, Product Value, Product Backlog Management, Stakeholders & Customers
  - Developing People and Teams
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

:::brief Executives ask for a fixed release date from partial data
A public transit agency is preparing a rider alert feature for a seasonal service change. The Product Owner is asked to promise an exact launch date before the team has tested message delivery with riders. Leaders need a useful forecast and a release decision that can adapt as evidence arrives.
:::

## Frame forecasts as empirical expectations, not guarantees

### Forecasts are informed expectations
Forecasting uses what is currently known to estimate a possible future outcome. It is not a commitment that uncertainty has disappeared. Scrum.org lists Forecasting and Release Planning as a focus area for PSM I. A forecast can support a decision about timing, scope, or investment, but its assumptions and uncertainty should remain visible. A date without a basis can create false confidence and encourage scope changes that undermine quality.

A Product Goal describes a future state of the product that can serve as a target for the Scrum Team’s planning. The Product Owner owns effective Product Backlog management, including communicating the Product Goal and ordering the backlog. The Developers create a forecast for the amount of work that can be completed in a Sprint. Stakeholders can supply constraints and feedback. These responsibilities work together, but a stakeholder does not unilaterally determine how many items the Developers can complete.

### Use evidence without pretending it is certainty
A team can use past delivery, current capacity, dependencies, and new information to discuss possible outcomes. Past throughput is evidence, not a promise that the next Sprint will match it. A change in team composition, operational load, complexity, or Definition of Done can make a simple extrapolation misleading. Explain assumptions and revise the forecast when evidence changes. Keep the forecast understandable to people making funding and operational choices. A range is useful only when its underlying conditions are stated clearly.

For a release decision, focus on usable value and risk. The Scrum Guide says an Increment must be usable and meet the Definition of Done. Multiple Increments may be created within a Sprint, and an Increment may be delivered before the Sprint ends. The Sprint Review is not a release gate. Release timing is a product decision, and value can be delivered before a formal review when the product and operational context support it. A forecast is not permission to release work that fails the Definition of Done.

### Release planning is ongoing
A release plan can outline a target, likely scope, dependencies, and decision points. It should be updated as the team learns. The Product Backlog is emergent, and ordering can change as new information appears. Treat a plan as a coordination aid, not a fixed contract that freezes learning. A narrow, valuable outcome may be preferable to a large feature bundle when uncertainty is high.

In the transit example, a small pilot with one route could provide evidence about message delivery and rider comprehension. That does not automatically mean a pilot is the right choice. The Product Owner and stakeholders consider user impact, operational constraints, and the product goal. The Scrum Team provides a usable Increment and its forecast. If safety or regulatory obligations impose a date or constraint, make that explicit and incorporate it into product decisions rather than hiding it inside an optimistic estimate.

### Communicate the range and the decision
A useful forecast identifies what is known, what remains uncertain, and what decision the forecast supports. A range or scenario set is often more honest than a single date. The exact method is not prescribed by Scrum. Teams may use empirical delivery data, backlog refinement, or other appropriate techniques. The important point is to inspect the result against actual progress and adapt.

Do not confuse Sprint planning with release planning. Sprint Planning creates the Sprint Goal, selected Product Backlog items, and a plan for delivering the Increment. Release planning considers a broader product outcome and timing. Neither meeting can guarantee a future date independent of evidence. Scrum events create opportunities to inspect and adapt, while the Product Owner owns decisions intended to maximize product value.

```oca-walkthrough
{
  "id": "psmi-l-017-forecast-flow",
  "mode": "flow",
  "platform": "Scrum Framework",
  "title": "Empirical forecasting across Sprints",
  "caption": "Release forecasts improve as real Done Increments replace early assumptions.",
  "trademark": "Illustrative diagram adapted from The 2020 Scrum Guide (CC BY-SA 4.0). Scrum.org and Professional Scrum Master are trademarks of Scrum.org. OpenCert Academy is not affiliated with Scrum.org.",
  "nodes": [
    {
      "id": "goal",
      "label": "Product Goal",
      "sub": "Target outcome"
    },
    {
      "id": "backlog",
      "label": "Ordered Backlog",
      "sub": "Scope options"
    },
    {
      "id": "delivery",
      "label": "Done Increments",
      "sub": "Empirical pace"
    },
    {
      "id": "forecast",
      "label": "Updated Forecast",
      "sub": "Range and trade-offs"
    }
  ],
  "steps": [
    {
      "label": "1. Define the target outcome",
      "note": "Anchor forecasting to the Product Goal rather than an arbitrary feature count.",
      "activeNodes": [
        "goal"
      ]
    },
    {
      "label": "2. Order scope options",
      "note": "The Product Owner orders items by value, risk, and learning priority.",
      "activeNodes": [
        "backlog"
      ]
    },
    {
      "label": "3. Measure Done delivery",
      "note": "Use completed Increments meeting the Definition of Done as empirical evidence.",
      "activeNodes": [
        "delivery"
      ]
    },
    {
      "label": "4. Refresh the forecast",
      "note": "Update the expected range and discuss scope or date trade-offs with stakeholders.",
      "activeNodes": [
        "forecast"
      ]
    }
  ]
}
```

## Communicate ranges and update plans as evidence arrives

The transit team has three completed Sprints of delivery data, but the new alert service depends on an external message gateway and rider testing. The Product Owner frames the release question: “Can riders on the pilot route receive a clear disruption alert before the seasonal timetable begins?” The team identifies the gateway integration, accessibility review, and operational support as uncertainties.

The Developers review the Product Backlog and discuss a forecast based on recent work and the unfamiliar integration. They explain that the gateway has not yet been exercised in a realistic environment, so current completion projections have a wide range. The Product Owner works with stakeholders to decide whether to test the integration early and whether a limited pilot would provide enough value. The Scrum Master helps keep the discussion transparent and prevents the forecast from being presented as certainty.

After an Increment is Done, the Product Owner can decide whether to release it, considering the product context and stakeholder needs. If the pilot is released, rider and operations feedback becomes evidence for subsequent ordering. If the integration exposes a serious risk, the Product Owner can change the plan and the backlog order. The Scrum Team does not lower its Definition of Done to preserve the original date.

| Planning concept | Useful question | What it does not guarantee |
|---|---|---|
| Sprint forecast | What work may the Developers complete toward the Sprint Goal? | A fixed output or scope irrespective of learning |
| Release forecast | What product outcome may be ready, and when? | A certain date under changing conditions |
| Release decision | Is this Done Increment appropriate to deliver now? | That every stakeholder will prefer the choice |
| Product Goal | What future state guides the Scrum Team? | A detailed schedule for every backlog item |

:::predict Why should a team communicate a forecast as a range rather than a single guaranteed date?
Product work involves uncertainty and emerging requirements; a range updated with real Sprint outcomes supports honest trade-offs instead of false certainty.
:::

:::warning Avoid presenting velocity as a productivity promise
- **Calling an estimate a commitment.** Explain assumptions and revisit the forecast when evidence changes.
- **Using past throughput as a guaranteed rate.** Check whether capacity, work type, and conditions are comparable.
- **Treating the Sprint Review as a release approval meeting.** The event inspects outcomes and adapts; it is not a mandatory release gate.
- **Planning only a date and not the outcome.** State the user or product result the release should achieve.
- **Reducing quality to protect a public target.** Keep the Definition of Done intact and adapt scope or timing.
- **Freezing scope after release planning.** Keep ordering responsive to evidence and stakeholder feedback.
:::

:::exam-lens Recognize honest empirical forecasting and release planning
- Distinguish a forecast from a guarantee or fixed scope commitment.
- Identify the Product Owner’s role in product and release decisions and the Developers’ role in their Sprint forecast.
- Use empirical evidence while acknowledging uncertainty and assumptions.
- Recognize that a Done Increment can be released before the Sprint Review when appropriate.

Key takeaways:

- Forecasts support decisions while making uncertainty visible.
- Release planning is ongoing and can adapt to evidence.
- The Product Owner manages product value and backlog ordering.
- Developers forecast work toward a Sprint Goal.
- Quality and the Definition of Done remain in force when dates are pressured.
:::
