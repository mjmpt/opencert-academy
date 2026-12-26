---
id: prom-l-025
exam: pca-prom
objective_ids:
- pca-prom-alerting-dashboard-basics
lang: en
title: Building a dashboard that answers an operational question
summary: Choose panels and PromQL that make service health, traffic, errors, and latency interpretable across time,
  while validating the query and its labels before relying on the dashboard.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/visualization/browser/
  title: Expression browser (Prometheus)
  checked: 2026-12-13
  expect:
  - expression browser
  - ad-hoc queries and debugging
- url: https://prometheus.io/docs/visualization/grafana/
  title: Grafana support for Prometheus (Prometheus)
  checked: 2026-12-13
  expect:
  - Grafana support for Prometheus
- url: https://prometheus.io/docs/prometheus/latest/querying/basics/
  title: Querying basics (Prometheus)
  checked: 2026-12-13
  expect:
  - tab is for instant queries
  - tab is for range queries
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
---

:::brief Scenario
A regional online retailer has a service dashboard that shows CPU and memory for every pod, but the on-call engineer cannot tell whether customers are experiencing failed requests. During a deployment, a short error spike appears and disappears between page refreshes. The platform team needs a view that answers whether the service is reachable, how much traffic it handles, what fraction fails, and whether latency is worsening.
:::

## What you need to know

### Start with an operational question

A dashboard is a set of related views that helps an operator answer a question and choose a next action. It is not a storage system and does not make the underlying metrics more accurate. Prometheus stores labeled time series and evaluates PromQL expressions. Its expression browser at `/graph` is useful for ad hoc queries and debugging. For ongoing, multi-panel views, the Prometheus documentation points to Grafana or console templates. Grafana queries Prometheus using expressions and presents the resulting values over a selected time range.

Before adding a panel, write its question in plain language. “Are requests failing?” is useful. “Show every metric with `http` in its name” is not. A panel should have a defined audience, unit, time range, and decision. The service owner may need a high-level error fraction. The platform operator may need a breakdown by route or instance. Avoid putting those distinct tasks into one crowded graph.

### Choose signals and dimensions deliberately

A service overview commonly combines availability, traffic, errors, and latency. These are complementary signals. A target being up means Prometheus can scrape it, not necessarily that the application is serving useful responses. Request volume establishes whether the service is active. An error ratio gives failures relative to total traffic. Latency distributions can show slow requests that do not fail. Interpret all of them with the service’s own instrumentation and service level goals.

Labels divide a metric into series. A query that retains `instance` can show one line per instance; an aggregation without that label combines instances. Keep dimensions that explain where a problem occurs, such as `job`, `route`, or `cluster`, and aggregate away dimensions that create noise. Unbounded labels such as user IDs can create an excessive number of series and make a dashboard slow or unreadable. A panel title should say what is grouped and what unit is shown. Do not compare seconds with milliseconds or a ratio with a percentage without making the conversion explicit.

### Instant and range views answer different questions

An instant query evaluates an expression at one evaluation time. It is useful for a current value or table of current series. A range query evaluates at repeated, equally spaced steps across a start and end time. The Prometheus UI’s Table tab corresponds to instant queries, while Graph corresponds to range queries. A range panel can reveal whether a value was persistently high or only briefly above its usual level.

Panel resolution matters. A range query uses a step width. If the step is too coarse, short events may not be visible in the returned points. If it is very fine across a long range, it can increase query work without helping the operator. Select a range that matches the incident question and the scrape cadence. A graph is a sequence of evaluated values, not a guarantee that every raw sample is displayed as an individual point.

### Use rates and ratios that match the question

Counters generally increase as events happen and may reset when a process restarts. For request rates, use `rate()` over a range vector rather than plotting the raw counter as if it were a per-second value. For an error fraction, aggregate error requests and total requests over compatible labels, then divide. A denominator with no traffic can produce no useful ratio; dashboards should make the no-traffic condition clear rather than implying healthy zero errors. Histograms need an appropriate bucket-based query when calculating a quantile. Averages can hide slow tails, so choose the statistic that matches the service objective.

Example expressions below assume instrumentation provides `http_requests_total` with `service`, `status`, and `route` labels, and `http_request_duration_seconds_bucket` with histogram bucket labels. Adapt names to the application’s actual metrics. The names are illustrative and do not claim a standard schema.

| Panel question | Example expression | Useful retained dimension |
|---|---|---|
| How many requests per second? | `sum by (service) (rate(http_requests_total[5m]))` | service |
| What fraction returned server errors? | `sum by (service) (rate(http_requests_total{status=~"5.."}[5m])) / sum by (service) (rate(http_requests_total[5m]))` | service |
| What is the 95th percentile latency? | `histogram_quantile(0.95, sum by (le, service) (rate(http_request_duration_seconds_bucket[5m])))` | service and bucket boundary |
| Can Prometheus scrape the target? | `up{job="checkout"}` | instance, if troubleshooting |

## How it works in practice

The retailer first confirms which request metrics exist by querying the metric name in the Prometheus expression browser. It opens the Table view to inspect label sets and sample values. This catches a common mistake: the application uses `code`, not `status`, or the metric is named differently. The team checks several instances and confirms the counter includes both successful and failed requests.

Next, the operator builds an error-rate query in stages. Start with the numerator so its labels and value are understood. Then query the total rate. Aggregate both by `service` so the numerator and denominator have matching label sets. Divide the two vectors. A result of `0.02` represents a fraction, or two percent, if the panel’s unit presents it as percent. The operator tests the expression in a range graph during a known incident window and compares the rise with deployment timestamps.

For latency, the team verifies that the application exposes histogram buckets. It uses `histogram_quantile` over rates of the bucket counters and retains `le` for the calculation. If it instead aggregates away `le` first, the histogram quantile cannot be reconstructed. The team compares the p95 series with its service objective and confirms the unit is seconds. An average latency panel may be added for trend context, but it does not replace tail latency when slow requests matter.

The finished dashboard has a top row with request rate, error fraction, and p95 latency. A second row can break down errors by route or instance for investigation. The overview keeps the service dimension; drill-down panels keep only dimensions that help isolate a fault. Titles state the time window or aggregation when that context could be missed. The on-call runbook records the dashboard’s metric assumptions and the responsible service owner.

When a spike is reported, the operator expands the time range and checks whether the range-query step is sufficient to show the event. They compare the graph with `up` and target health, then inspect route-level rates. If the data is absent, they distinguish “no samples” from a numeric zero. A missing series can result from no matching label set, a scrape problem, or an instrumentation gap. It should not be silently presented as proof of health.

## Worked incident: evidence before action

At 09:12, checkout support reports slow confirmations. CPU is 42 percent, traffic is steady, one replica is missing, and one region error ratio has risen from 0.3 to 4.8 percent. Aggregated p95 latency increased from 240 milliseconds to 1.7 seconds. Responders offer competing causes: deployment regression, regional dependency, or a query that hides scope. Healthy CPU does not refute customer impact. The operator checks matching labels and expands the query by region. This shows errors concentrated in one region. Target health confirms one missing replica, while remaining replicas report high latency. That is evidence of impact and a target problem, but not proof of the root cause. The dashboard is revised to place traffic, error ratio, and latency together, with region selection and target health. A range query shows when the trend began; an instant query checks current state. The deployment marker is a useful correlation point, not causal proof. Responders can investigate while preserving uncertainty.

:::predict One region error ratio rises from 0.3 to 4.8 percent and p95 from 240 ms to 1.7 s; CPU is 42 percent and one replica is missing. Does healthy CPU rule out a customer-facing incident?
No. Requests in this region are failing more often and taking longer. Compare the affected route with another region, check traffic and remaining replica readiness, and investigate the missing replica without assuming it caused the incident.
:::

:::warning Common pitfalls
- **Treating `up` as application health.** It reports scrape success for a target. Pair it with application-level request or synthetic health signals.
- **Graphing a counter directly as a rate.** Use a rate function over an appropriate range for per-second traffic.
- **Aggregating away required labels too early.** Keep histogram bucket labels for quantile calculation and matching dimensions for ratios.
- **Using mismatched numerator and denominator groups.** Align their label sets before division, then inspect the output series.
- **Reading absence as zero.** A missing result and a measured zero have different meanings. Show missing telemetry clearly.
- **Selecting a range step without considering event duration.** Validate short incidents at a suitable resolution and avoid unnecessary over-querying.
:::

:::exam-lens Exam focus
- Distinguish an instant query from a range query and identify which interface view uses each.
- Select a dashboard tool for persistent multi-panel visualization and use Prometheus’s expression browser for ad hoc debugging.
- Choose useful signals for availability, traffic, errors, and latency instead of relying on host metrics alone.
- Explain how labels affect series count, aggregation, and dashboard interpretation.
- Recognize why counters need rate-oriented queries and why histogram bucket labels matter for quantiles.
:::

## Summary

- Build each panel around an operator question and a decision.
- Inspect metric names, labels, units, and sample values before publishing a panel.
- Instant queries show a point in time; range queries evaluate across repeated steps.
- Retain dimensions that help explain a fault and aggregate away distracting dimensions.
- A dashboard presents evidence. It does not repair missing or misleading instrumentation.
