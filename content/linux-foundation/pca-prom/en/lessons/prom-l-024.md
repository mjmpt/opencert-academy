---
id: prom-l-024
exam: pca-prom
objective_ids:
- pca-prom-instrumentation-naming
lang: en
title: Naming metrics for stable queries and useful labels
summary: Design metric names and labels that communicate quantity, unit, type, and bounded dimensions.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/practices/naming/
  title: Metric and label naming (Prometheus)
  checked: '2026-12-13'
  expect:
  - MUST refer to a single unit
  - every unique combination of key-value label pairs represents a new time series
- url: https://prometheus.io/docs/instrumenting/writing_exporters/
  title: Writing exporters (Prometheus)
  checked: '2026-12-13'
  expect:
  - snake_case
  - Metrics must use base units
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
A national parcel company combines metrics from three independently developed tracking services. One service reports request duration in milliseconds, another uses seconds, and all three call the counter `requests`. A new incident dashboard sums the series and produces a figure that appears plausible but is wrong because the names do not describe consistent measurements.
:::

## What you need to know

### A metric name is part of the interface

A metric name should let an operator understand what is measured without opening the implementation. Names become dependencies for PromQL queries, dashboards, recording rules, and alerts. Renaming a metric can break those consumers just as a field rename can break an API client. Agree on conventions before a metric is widely used, and treat later changes as schema migrations with a transition plan.

Prometheus naming guidance recommends an application or domain prefix where it adds clarity. Generic instrumentation may use established names such as `process_cpu_seconds_total`. A service-specific counter could be `parcel_api_requests_total`. The name should describe one quantity in one unit. Do not mix request count and response size under one name, or seconds and milliseconds across otherwise similar series. A sum across mixed units has no operational meaning even if PromQL accepts the expression.

Use base units, such as seconds and bytes, and include a plural unit suffix where appropriate. An accumulating counter commonly ends in `_total`; a duration metric uses `_seconds`, and a byte quantity uses `_bytes`. A counter that accumulates a unit-bearing quantity may have both the unit and `_total`, such as `process_cpu_seconds_total`. Keep units consistent with the actual sample values. If an internal library records milliseconds, convert them to seconds before exposing a metric named with `_seconds`.

### Counters, gauges, and names

A counter represents a value that accumulates and is not expected to decrease except when the process resets. Names ending in `_total` help signal that interpretation. A gauge represents a value that can rise or fall, such as current queue depth or active connections. Giving a gauge a counter-like `_total` suffix misleads query authors. The name and type should tell the same story.

Metric names should describe the measured quantity, not encode all dimensions. Prefer `parcel_api_requests_total{operation="track"}` to separate metrics such as `parcel_api_track_requests_total` and `parcel_api_cancel_requests_total`, when both represent the same count and a bounded operation label is suitable. The label then supports filtering or grouping without multiplying similar metric families. Avoid embedding label names into the metric name because aggregation can remove those labels and make the name misleading.

Labels distinguish characteristics of the measurement: operation, region, response class, or stage. Every unique combination of metric name and label values is a separate time series. A label with a few known values usually has predictable cardinality. A label with a new value per customer, request, email, or user ID can create an uncontrolled number of series and large storage and memory costs. Do not use labels for arbitrary identifiers or free-form strings. If investigation needs request-level details, use logs or traces designed for that detail instead of a metric label.

### Keep one meaning across dimensions

All series in a metric family should measure the same logical thing. If `parcel_queue_items` represents the number of items waiting in each queue, a `queue` label is coherent. Combining queue capacity with current queue occupancy under one metric would mix distinct quantities. Split them into separate metrics, for example `parcel_queue_capacity_items` and `parcel_queue_depth_items`.

A useful rule of thumb is to ask whether a sum or average across label dimensions would still be interpretable. Summing request counts across services can answer total requests, while averaging queue depths may or may not answer a useful question depending on the operational decision. The test is semantic, not merely whether PromQL permits an aggregation.

Names and labels should also stay stable across application versions. Avoid labels whose values change due to deployment-generated IDs if those IDs are not meaningful dimensions. Keep label keys consistent across related metrics so queries remain understandable. If an exporter maps an inconsistent source schema, define the mapping explicitly and document any lossy conversion.

| Design choice | Example | Operational result |
|---|---|---|
| Unit in name and value | `request_duration_seconds`, samples in seconds | Queries communicate the scale directly |
| Mixed units under one name | Some samples in milliseconds, others seconds | Aggregations and thresholds become invalid |
| Bounded label | `status_class="2xx"` or `"5xx"` | Series count remains limited by known categories |
| Unbounded label | `customer_id="unique-value"` | Series count grows with customer population |
| Separate quantities | `queue_depth_items`, `queue_capacity_items` | Each family keeps one meaning |

### Naming rules and useful exceptions

Prometheus metric and label naming conventions are best practices, while valid characters are defined by the data model. Prefer `snake_case` for readability and consistency. Exposed metric names should not contain colons; colons are reserved by convention for user-defined recording rules. Metric name components can be ordered to make related names appear together when sorted, as long as unit, quantity, and other conventions remain clear.

Some metric families have conventional suffixes. Histograms expose related bucket, sum, and count series, and counters commonly use `_total`. Avoid using these suffixes on unrelated metrics because they signal specific behavior. Exporter authors have a narrow exception for generated names when implementing a custom collector or exporter, but direct application instrumentation should keep names explicit and stable.

## How it works in practice

For the parcel dashboard, inventory the three existing families and compare their types, units, and labels. Do not simply add them together. Define a target contract first:

```text
parcel_api_requests_total{operation, status_class}
parcel_api_request_duration_seconds{operation}
parcel_queue_depth_items{queue}
parcel_queue_capacity_items{queue}
```

Document that durations are converted to seconds before observation, request count is cumulative, `status_class` has a small agreed set, and `queue` comes from a controlled queue list. Do not add a customer identifier or request ID label. Check whether each quantity can be aggregated meaningfully across its dimensions and state what a dashboard aggregation means.

Update one service at a time. In code review, verify that each family has one type and unit and that labels are present consistently. Compare sample values against application logs or an independent test. For a duration histogram, ensure the underlying observations and `_seconds` name agree. Use `rate()` on counters for a per-second change, not on a gauge whose current value may legitimately fall. Query examples should preserve the dimension needed by the operator, such as grouping request rate by `operation` or response class.

Before removing old names, expose the new contract alongside the old one for a short migration period if storage and policy allow. Update recording and alerting rules, dashboards, and downstream integrations. Search repository configuration for old metric strings, and test rules against representative samples. Once consumers have moved, remove the legacy names in a planned release. Record the change because a silent rename can look like missing telemetry during an incident.

Use a metric review checklist at design time: what is measured, what type is it, what unit is stored, which label values are bounded, and which aggregations have a useful interpretation? This catches semantic defects before dashboards make them harder to spot. For an exporter, apply the same review to translated source fields and optional collectors. Confirm that generated names remain stable when source versions or configuration change.

## Worked incident: evidence before action

Three parcel services feed a shared latency panel. One reports seconds, another milliseconds, and a third uses a name with no unit. Raw samples differ by roughly a factor of one thousand. One operator suspects a regional slowdown, another a query grouping bug, and another a metric contract mismatch. Inspecting exposition and instrumentation confirms inconsistent units. PromQL can combine values without detecting this semantic error. The team standardizes on seconds, introduces a correctly named metric, and migrates dashboards with an explicit overlap. Historical values are not relabeled as if they had always used seconds. Labels are limited to service, region, and bounded route class; request IDs stay in logs or traces. The old and new series appear separately during migration. The apparent regional gap disappears once comparable series are plotted. Metric naming is therefore an interface contract for queries, dashboards, and alerts, not a cosmetic preference.

:::predict Three services expose duration names with seconds, milliseconds, and no unit, and raw samples confirm different scales. Does a shared region label make the combined latency panel comparable?
No. A shared region groups observations but cannot convert units. Confirm the unit of the unlabeled series, convert durations to one documented base unit and check that all three services measure the same operation before aggregating.
:::

:::warning Common pitfalls
- **Mixing units under a shared name.** Convert values to one base unit before exposure and keep the unit suffix accurate.
- **Naming a gauge like a counter.** Match the suffix and help text to whether the value accumulates or can fall.
- **Embedding dimensions in names.** Use bounded labels for characteristics that should be filtered or grouped.
- **Using IDs as labels.** Avoid unbounded values such as user IDs, email addresses, and request identifiers.
- **Combining different quantities.** Split queue capacity, queue depth, bytes, and durations into separate metric families.
- **Renaming without migrating consumers.** Update rules and dashboards in a coordinated release and verify queries before deleting old series.
:::

:::exam-lens Exam focus
- Select names that communicate the application, quantity, unit, and counter behavior.
- Decide when a characteristic belongs in a bounded label.
- Identify label values that create high cardinality.
- Recognize when two measurements require separate metric families.
- Explain why a metric schema change can break alerts and dashboards.
:::

## Summary

- A metric family should describe one quantity in one unit across its label dimensions.
- Use base units and suffixes that match stored values and metric behavior.
- Labels represent bounded characteristics and each value combination creates another series.
- Unbounded identifiers belong in logs or traces, not metric labels.
- Treat metric names and labels as an interface that needs a tested migration when changed.
