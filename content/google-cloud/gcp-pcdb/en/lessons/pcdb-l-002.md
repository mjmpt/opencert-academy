---
id: pcdb-l-002
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.1
lang: en
title: Forecast demand and storage growth
summary: Turn observed traffic, seasonality, and retention into explicit forecast assumptions.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/introduction
  title: Cloud SQL overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - As your database's usage grows
  - Increasing compute resources
- url: https://docs.cloud.google.com/spanner/docs/compute-capacity
  title: Compute capacity, nodes and processing units (Google Cloud)
  checked: '2026-12-13'
  expect:
  - amount of compute capacity
  - storage limits
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A subscription service expects to enter two new countries and add device telemetry to its customer portal. Its current database has six months of steady growth data, but the launch will change both the number of users and the volume of writes. The platform lead must propose a capacity plan with a review date and clear assumptions instead of extrapolating one recent week.
:::

## What you need to know

### Use multiple time horizons

Forecasts should distinguish near-term operational planning from longer-term architecture decisions. A short horizon can guide an upcoming change window. A longer horizon helps determine whether retention, partitioning, data placement, or service selection will need to change. Write each horizon beside its assumptions. Do not present an annual projection as certainty when the application, customer mix, or retention policy may change.

Start with a baseline from representative telemetry. Measure total writes and reads, data stored, average record size, index growth where applicable, and deletions or expirations. Separate existing traffic from planned features. When product teams provide adoption targets, record whether those targets are commitments, forecasts, or scenarios. This makes an estimate auditable and gives the next review a way to compare forecast with reality.

### Model growth drivers separately

Traffic can grow from more users, more actions per user, larger records, or background processes. These drivers have different resource effects. A new customer cohort may raise reads while a telemetry feature raises writes and storage. A data export can create a temporary read surge without changing retained storage. Model each driver explicitly rather than applying one generic percentage to every metric.

Storage forecasting should account for retained data and its physical representation. Estimate incoming records by day, average stored size, expected indexes or metadata, and the retention period. If records are deleted after a defined period, mature storage may approach a stable level. If nothing expires, a constant daily ingest still creates roughly linear accumulation. Backups and replicas can affect total service cost, even though their accounting differs from primary logical data. Confirm the selected product's current storage and backup billing rules before final budgeting.

### Include peaks and uncertainty

A forecast based on average hourly demand can miss a synchronized launch, month-end settlement, or retry storm. Keep separate normal, expected peak, and stress cases. State whether peak values are measured or modeled. Estimate burst duration as well as rate, since a brief spike and a sustained high load can have different consequences. Include safe headroom as an engineering decision tied to measured response, scaling delay, and operational tolerance, rather than choosing an unexplained percentage.

Uncertainty can be expressed with scenarios. A low case may reflect slower adoption, a central case the committed plan, and a high case a successful launch plus seasonal traffic. The high case is not a promise to provision for every theoretical extreme. It helps expose whether the proposed system can be expanded before the high-demand event. Define a trigger, such as sustained latency or utilization over an agreed period, and name who reviews it.

### Relate growth to the service model

Growth may affect compute and storage differently. Spanner documentation describes compute capacity as providing server and storage resources, with storage limits associated with capacity. Its documentation also explains that instances below one node can have non-linear scaling and performance issues for some workloads. That specific behavior matters when evaluating a small Spanner footprint. It should not be generalized to other products.

Cloud SQL configuration changes can include increasing compute resources, and some configuration changes can require downtime. This means that a forecast needs an operational lead time, not only a target size. Bigtable supports cluster resizing and autoscaling, but its scaling behavior still needs to be evaluated against the workload and configuration. An architecture review should ask how much warning the team receives before a forecasted threshold, how quickly capacity can change, and whether the change has an application impact.

## How it works in practice

The subscription service estimates current database growth from a stable six-month window. During that period, it retained approximately 18 GiB of new logical records monthly and saw 12 percent monthly growth in peak reads. The expansion team estimates 40 percent more active accounts by the end of two quarters. Telemetry will add roughly 9 GiB monthly if all devices report at the expected rate. These values are internal planning estimates; the engineer labels them as such.

The planning sheet keeps separate rows for active accounts, requests per account, write volume, average stored bytes, retention, and peak multiplier. It includes a low, central, and high adoption case. A review after the first country launch will replace modeled assumptions with observed metrics. The engineer avoids multiplying 12 percent monthly read growth across every future month without asking why growth occurred and whether it is likely to persist.

| Forecast input | Baseline | Central case | Review evidence |
|---|---:|---:|---|
| Active accounts | Measured current count | Product launch target | Billing and account telemetry |
| Peak reads | Measured busy hour | Account growth plus new journeys | Query and request metrics |
| New logical data | 18 GiB per month | Baseline plus device telemetry | Ingest and storage reports |
| Retention | Current policy | No change assumed | Approved retention decision |
| Capacity lead time | Current change process | Verified before launch | Change rehearsal |

Before the second country launches, the team runs a load test using the central case and then the high case. It verifies latency targets and checks whether a capacity change can complete inside the available lead time. If the high case misses the objective, the team may throttle rollout, reduce unnecessary retention, optimize queries, or prepare a scale change. It does not silently revise the forecast to make the current design appear adequate.

### Review forecast quality after launch

After launch, compare actual measurements with each forecast case at a regular review. Explain material differences rather than overwriting the original estimate. Adoption may be lower than expected, or a new feature may generate more writes per account. The reason determines whether to change capacity, product assumptions, or application behavior. Preserve this history so future planning can use the observed error range.

## Comparison

| Forecast method | Strength | Limitation |
|---|---|---|
| Recent average extrapolation | Easy to calculate | Misses seasonality and product changes |
| Driver-based model | Connects users and features to demand | Depends on credible product assumptions |
| Scenario range | Makes uncertainty visible | Requires owners to define meaningful cases |
| Threshold trigger | Connects monitoring to action | Needs lead time and a named responder |

:::warning Common pitfalls
- **Extending a short growth spike indefinitely.** Identify its cause and compare multiple windows.
- **Forecasting only storage.** Include reads, writes, concurrency, and burst duration.
- **Treating a product target as observed demand.** Label commitments, estimates, and measurements separately.
- **Ignoring change lead time.** Rehearse scaling and maintenance steps before the threshold is urgent.
- **Assuming retention remains constant.** Confirm the policy with the data owner and model its effect.
:::

:::exam-lens Exam focus
- Identify the baseline measurements and assumptions behind a forecast.
- Separate growth drivers that affect reads, writes, compute, and storage differently.
- Account for seasonal peaks, uncertainty, and capacity change lead time.
- Tie scale triggers to monitoring evidence and an operational owner.
:::

:::predict The service has six months of steady growth, but the country launch adds users and telemetry writes. Recent weekly averages omit launch bursts and retention impact. What should the capacity forecast include?
Model user growth, telemetry write volume, retention, and synchronized launch peaks separately. Show normal, expected peak, and stress cases with assumptions, headroom rationale, and a post-launch review date.
:::

```oca-lab
{
  "id": "pcdb-growth-forecast",
  "type": "branch",
  "title": "Forecast demand: growth",
  "prompt": "A country launch will add users and telemetry writes. Recent averages omit launch peaks and retention.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "Which forecast is defensible?",
      "choices": [
        {
          "label": "Extend last week’s average by a fixed percentage and omit retention.",
          "verdict": "avoid",
          "outcome": "Peak writes and retained data are missing from the forecast.",
          "explain": "The shortcut hides burst demand and storage accumulation."
        },
        {
          "label": "Model user and write growth separately, include normal and launch peak cases, and record assumptions and a review date.",
          "next": "action",
          "verdict": "best",
          "outcome": "Launch demand and steady growth have separate estimates.",
          "explain": "This makes demand drivers and peak assumptions reviewable."
        }
      ]
    },
    "action": {
      "prompt": "Observed writes exceed the expected case after launch. What should the team do?",
      "choices": [
        {
          "label": "Compare observed demand and storage growth with assumptions, then update the forecast and capacity trigger.",
          "verdict": "best",
          "outcome": "The forecast can be recalibrated against actual load.",
          "explain": "The team uses production evidence and keeps a clear decision threshold."
        },
        {
          "label": "Double every resource without checking utilization.",
          "verdict": "avoid",
          "outcome": "Unused capacity may double along with the cost.",
          "explain": "Broad scaling adds cost without identifying the binding limit."
        }
      ]
    }
  }
}
```

## Summary

- Use multiple time horizons and preserve assumptions.
- Model users, actions, record size, retention, and bursts separately.
- Compare low, central, and high scenarios.
- Validate that service scaling behavior fits the time available before demand arrives.
