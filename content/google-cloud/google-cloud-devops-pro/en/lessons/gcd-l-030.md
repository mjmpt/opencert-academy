---
id: gcd-l-030
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-4.1
lang: en
title: Control telemetry volume while preserving diagnostic value
summary: Control telemetry volume while preserving diagnostic value.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/monitoring/settings
  title: Metrics scopes overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - A metrics scope in Cloud Monitoring lets you define
  - The scoping project stores the alerting policies
- url: https://docs.cloud.google.com/monitoring/api/v3/metric-model
  title: Components of the metric model (Google Cloud)
  checked: '2026-12-13'
  expect:
  - number of unique combinations of values
  - metric cardinality
- url: https://docs.cloud.google.com/monitoring/synthetic-monitors/create
  title: Create a synthetic monitor (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Synthetic monitors let you periodically test
  - records the execution status and latency
- url: https://docs.cloud.google.com/monitoring/docs/metrics-management
  title: View and manage metric usage (Google Cloud)
  checked: '2026-12-13'
  expect:
  - analyze ingestion volume
  - identify unused high-cost metrics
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
A payments provider receives a billing alert after adding labels to a latency metric. Engineers need per-region and per-release comparisons, but the metric now contains a unique series for nearly every request. The service owner must reduce ingestion while retaining the signals needed for incident response.
:::

## What you need to know

### Cardinality is a design choice
A time series is distinguished by its metric type, monitored resource, and label values. The number of possible unique combinations is cardinality. Two labels with ten possible values each can produce as many as one hundred combinations before resource labels are considered. A third label with a unique value for every request can dominate the total. The practical risk is not the number of label names alone. It is the product of their distinct values and the resources that emit them.

This explains why a metric can become expensive or difficult to query after a seemingly small code change. Adding a deployment identifier might be reasonable if releases are few and short-lived. Adding a full URL or customer ID can create a new series on every request. A metric label should help group or filter an operational question. If the value identifies one event, it usually belongs in a log entry or trace span instead.

Custom metrics complement built-in metrics. Use a built-in metric when it already measures the resource behavior you need. Use application instrumentation for a measure such as orders waiting for fulfillment. Use a log-based metric when a structured log event is the authoritative source and a count or distribution derived from those entries answers the question. Cloud Monitoring’s Metrics Management page helps inspect ingestion, query activity, use in dashboards and alerting policies, and possible cardinality problems. It can reveal metrics that appear unused, but absence of recent queries does not alone prove that a metric is safe to remove.

### Optimize at the source when possible
First identify what is generating the series. Inspect metric type, resource type, label keys, and value distribution. Compare the increase with a deployment, agent configuration change, or new label. If the source is application instrumentation, make the label values bounded. If the source is Prometheus, relabeling can modify or drop selected series before ingestion. If a built-in metric is unnecessary for the workload, Metrics Management can help configure exclusion rules. These approaches act at different points and should not be confused.

Metric exclusions stop selected data from being ingested into Monitoring. They do not repair an unsafe application label or reduce the work already performed by the source. For user-defined metrics, change the instrumentation and roll it out with an explicit compatibility plan. The metric descriptor has rules for labels, and modifying an established metric may have constraints. Google documents adding labels as a supported change, while changes beyond adding labels can require deleting and recreating the descriptor, which loses the old descriptor’s time-series data. Therefore define a stable schema early and test metric changes before deploying broadly.

### Maintain diagnostic coverage
Reducing telemetry volume is not the same as turning off observability. Preserve enough evidence to answer the incident questions: which service or revision was affected, when the change began, whether requests failed, and whether latency changed. Keep low-cardinality metrics for trends and alerts. Put exact request context in structured logs and trace spans, with access controls and retention appropriate to the data. Use a synthetic check for an important customer path if real traffic can disappear during an outage.

A metric that is not used by a dashboard might still drive an alerting policy or service-level objective. Before excluding it, inspect all consumers and ask the owning team. Check whether a log-based metric is excluded from a particular metrics-management report, because it may not be represented there like other billable metric types. Review the post-change telemetry over a representative workload cycle. A quiet overnight window does not demonstrate that peak-hour behavior remains covered.

### Comparison

| Control | Where it acts | Appropriate use |
|---|---|---|
| Bounded instrumentation labels | Application source | Prevents unbounded dimensions at creation |
| Prometheus relabeling | Collection pipeline | Removes or normalizes selected scraped series |
| Metric exclusion rule | Cloud Monitoring ingestion | Stops selected metric data from being ingested |
| Structured logs and traces | Event telemetry | Preserves request-level diagnostic detail |
| Dashboard or alert review | Operational use | Confirms whether data has an active consumer |

## How it works in practice

The provider’s latency metric has labels `region`, `release`, and `request_path`. The first two are bounded, but `request_path` contains expanded identifiers such as `/invoice/981452`. The team inspects the metric descriptor and sample values, then changes route instrumentation to emit a normalized template such as `/invoice/{invoice_id}`. It keeps the exact path in a structured log with access controls. The metric now supports regional and release comparisons without creating a series per invoice.

The team checks the resulting time-series count across a high-volume period, not only a quiet development hour. It also checks that the error-ratio alert and latency dashboard still resolve the metric. A staging rollout validates the new label schema and confirms that queries refer to the current label names. Operators update saved dashboard filters and alert conditions if the schema changed. They compare the metric against a synthetic monitor and request logs for the same period.

For other high-volume metrics, the owner checks the Metrics Management page for ingestion and usage. A candidate exclusion is reviewed against alert conditions and dashboards. If a series is collected through Prometheus, the platform team tests a relabel rule in the scraper configuration. It records the affected metric and expected reduction, then verifies ingestion after deployment. The change ticket includes a rollback path: remove the exclusion or restore the previous instrumentation configuration if required diagnostic signals disappear.

A periodic review closes the loop. The team asks whether each expensive metric supports an alert, dashboard, service-level objective, or recurring investigation. It identifies duplicate signals and stale labels. For a metric with no known owner, it contacts the service team before removal. If the measure is needed only for a short migration, it sets a removal date in the change record. This prevents short-term debug dimensions from becoming permanent costs.

:::warning Common pitfalls
- **Counting label keys but ignoring their possible values.** Estimate combinations across values and monitored resources.
- **Dropping a metric because it is not on a dashboard.** Check alerts, SLOs, and incident procedures too.
- **Replacing a metric descriptor without a data plan.** Understand query impact and historical data loss first.
- **Using exclusions as the first fix for unbounded labels.** Correct the emitting schema so telemetry remains useful elsewhere.
- **Removing request context entirely.** Move high-cardinality details to controlled logs or traces.
:::

:::exam-lens Exam focus
- Diagnose a metric-ingestion increase by inspecting label values and cardinality.
- Select a control based on where the unwanted series are introduced.
- Preserve enough signals to detect and explain customer impact.
- Distinguish metric exclusion from source-side instrumentation and Prometheus relabeling.
:::

:::predict A dashboard is blank for one production project after it was added to the operations metrics scope; project-local charts work, and the central viewer lacks the monitoring.viewer role there. Is the blank chart evidence that the service stopped emitting metrics?
No. A metrics scope centralizes visibility but does not grant IAM access. The working local chart demonstrates that telemetry exists, while the missing viewer permission explains the central gap. Grant the narrowly scoped required access through the approved IAM process, then verify the central chart and alert policy. A filter or time-range error remains possible, so check those after access is corrected rather than treating the scope itself as a permission grant.
:::

## Summary

- Cardinality grows from combinations of label values and monitored resources.
- Keep labels bounded and move request-specific detail to logs or traces.
- Use Metrics Management to investigate volume and usage, then validate consumers before changes.
- Change instrumentation or relabel at the source when those are the root cause.
- Confirm alerts, dashboards, and representative workload coverage after optimization.
