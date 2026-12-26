---
id: prom-l-012
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-fundamentals-data-model
lang: en
title: Read the time-series identity in metrics and labels
summary: Model each Prometheus series as a metric name and complete label set, then design labels that support useful
  queries without uncontrolled cardinality.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/introduction/overview/
  title: Prometheus overview
  checked: '2026-12-13'
  expect:
  - metrics information is stored with the timestamp at which it was recorded
  - key-value pairs called labels
  - time series data identified by metric name and key/value pairs
- url: https://prometheus.io/docs/practices/naming/
  title: Metric and label naming
  checked: '2026-12-13'
  expect:
  - MUST refer to a single unit
  - SHOULD represent the same logical thing-being-measured across all label dimensions
- url: https://prometheus.io/docs/prometheus/latest/querying/basics/
  title: PromQL querying basics
  checked: '2026-12-13'
  expect:
  - Instant vector
  - Range vector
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
A logistics company has started instrumenting its dispatch API. Its first dashboard needs request volume by service, route, and response class. A code review finds labels for full request paths, customer account numbers, and build timestamps, so the series count changes sharply with every deployment. The monitoring lead needs a stable model that answers operational questions without creating a separate series for each request or release.
:::

## What you need to know

### A time series has a complete identity

Prometheus stores samples as time series. The identity combines the metric name with all labels and their values. For example, `dispatch_http_requests_total{method="POST",code="201"}` is a different series from the same metric with `code="500"`. If an additional label `region="west"` is added, that is another distinct identity. The values and timestamps belong to each series over time.

This identity model explains why labels are dimensions, not annotations attached after collection. A query selector matches series by metric name and label matchers. If a team wants to break a request counter down by method and response class, those attributes must be represented consistently in the instrumented metric. Conversely, if an attribute has too many possible values, it can create an excessive number of series.

A time series is not the same thing as one sample. One series can have many samples, each pairing a numeric value with a timestamp. PromQL can evaluate data at a point in time or over a range. An instant vector contains one sample for each matching series at an evaluation time. A range vector contains samples over a time interval. These query result forms operate over the underlying series identities; they do not alter the identity rules.

### Choose labels for bounded questions

Labels are useful when they divide a measurement into a manageable set of meaningful groups. Common dimensions include service, environment, region, HTTP method, and a normalized route template. Before adding a label, ask what decision a dashboard or alert will support. If an operator will never group or filter by the value, it may not deserve a label.

High-cardinality labels are a risk because every new label-value combination can add series. A customer ID, session ID, trace ID, raw URL, or changing timestamp can vary almost every request. Adding several such labels multiplies the combinations. A metric with 20 methods, 50 route templates, and 5 response classes has at most 5,000 combinations before other labels. An unbounded customer ID can expand that count far beyond the useful dimensions.

Do not solve cardinality by deleting all dimensions. The point is to choose a stable vocabulary that matches operational questions. Route templates preserve distinction between `/shipments/{id}` and `/health` while avoiding a unique path for each shipment. A response class or bounded status code helps identify failures. A deployment version may be useful for limited comparisons, but it changes when releases roll and should be justified. Build timestamps almost always add a new value with no durable aggregation benefit.

### Metric names describe one quantity and unit

The Prometheus naming recommendations say a metric should refer to a single unit and a single quantity. A request-duration metric should not mix duration and payload size. A capacity gauge should not sometimes mean configured capacity and sometimes mean used capacity. If two measurements have different meanings, split them into separate metrics so aggregation remains interpretable.

Use a descriptive name and a consistent unit. The naming page gives examples such as `http_request_duration_seconds` and `http_requests_total`. A base unit such as seconds or bytes helps downstream calculations and comparisons. A count that accumulates can use the `_total` suffix. These naming conventions are recommendations, while the data model's valid-character rules determine whether a name is accepted. Teams should apply a consistent convention so a metric remains understandable when viewed outside the source code that defines it.

Metric type and behavior also matter. A counter accumulates events and normally does not decrease except when the process restarts. A gauge can move up or down to represent a current value such as active connections. Names should describe the measured quantity rather than encode every dimension. Labels carry dimensions such as route or region. This separation makes it possible to aggregate across one dimension while preserving another.

| Design choice | Example | Operational result |
|---|---|---|
| Metric name | `dispatch_http_requests_total` | Identifies the measured quantity |
| Bounded label | `method="POST"` | Allows useful grouping by method |
| Normalized route label | `route="/shipments/{id}"` | Groups requests without one series per shipment |
| Unbounded label | `customer_id="acct-948201"` | Can create a series for each customer value |
| Unit-bearing duration name | `dispatch_request_duration_seconds` | Communicates the quantity and unit |
| Mixed meaning | One metric for queue capacity and queue depth | Makes sums and averages ambiguous |

### Cardinality connects schema decisions to operations

The safest point to manage cardinality is instrumentation design. Removing a bad label after ingestion does not recover the value of the lost dimension, and changing label schemas can break dashboards or alerts. Review new label keys and expected value ranges before rollout. Consider whether a value has a finite vocabulary, whether it changes frequently, and whether operators need to filter or group on it. If the answer is unclear, begin with a smaller schema and add a bounded dimension when a real diagnostic need appears.

Labels are identity dimensions. Samples carry timestamps. A changing timestamp label would create new identities instead of adding samples to stable series.

## How it works in practice

The dispatch API serves requests in three regions. The SRE team wants counts by route and response class, plus latency by region. The instrumentation uses normalized routes and bounded values:

```text
dispatch_http_requests_total{method="POST",route="/shipments/{id}",code="201",region="west"} 1842
dispatch_http_requests_total{method="POST",route="/shipments/{id}",code="500",region="west"} 13
dispatch_request_duration_seconds_bucket{route="/shipments/{id}",region="west",le="0.5"} 1770
dispatch_request_duration_seconds_count{route="/shipments/{id}",region="west"} 1855
```

Each line represents a named series and its current sample in the exposition. When the next scrape occurs, Prometheus records another timestamped sample for the matching identity. The `_bucket` and `_count` examples illustrate classic histogram series; those names are distinct metric series, and `le` identifies a finite bucket boundary. The schema avoids a shipment identifier, so requests for different shipments update the same relevant series when their other label values match.

The instrumentation review rejects the initial `path` label containing `/shipments/829401`. The corrected code records the route template `/shipments/{id}`. It also removes `customer_id` and `request_timestamp`. The service still has a useful route dimension, while customer-specific investigations use access-controlled logs or traces. This division keeps aggregate monitoring useful and avoids putting sensitive or high-cardinality data into metric labels.

Next, estimate combinations before deploying. Suppose there are 8 route templates, 4 methods, 6 response classes, and 3 regions. That schema allows up to 576 combinations for the request counter. Adding 200,000 customer IDs would make the combination count impractical. Include labels from instrumentation and scrape configuration in the review.

Validate metric meaning as well. The request counter increases as requests complete and ends in `_total`. Duration is expressed in seconds. Queue capacity and depth stay separate because combining them has no useful interpretation. Group by `route` for route-level errors and by `region` for regional behavior.

:::predict Two Prometheus servers scrape the same three application targets. One server is restarted for maintenance, and its dashboards have a gap; the other continues collecting fresh samples. An operator proposes that the servers must share a distributed storage cluster to avoid this gap. What does the evidence support about the collection architecture and the maintenance risk?
The observations fit standalone Prometheus servers with independent collection and storage. The second server continuing to scrape does not fill the first server’s historical gap automatically. Treat the servers as separate failure and retention domains, and plan maintenance around the data each one collects. Do not claim shared distributed storage from this evidence.
:::

:::warning Common pitfalls
- **Treating a label as ordinary metadata.** Its value contributes to series identity. Keep it when it enables a bounded operational question.
- **Using raw URLs or identifiers as labels.** Normalize paths and move per-request identifiers to logs or traces.
- **Putting timestamps in labels.** Timestamps belong to samples; a timestamp label creates a new series identity.
- **Mixing measurements in one metric.** Keep one quantity and unit per metric so aggregation remains meaningful.
- **Assuming the metric name alone identifies a series.** Every label key and value also participates in identity.
- **Removing useful labels to reduce all cost.** Retain bounded dimensions needed for diagnosis and test the schema's expected combinations.
:::

:::exam-lens Exam focus
- Identify a series using its metric name and complete label set.
- Distinguish a sample timestamp from a label that forms part of series identity.
- Predict how adding a high-cardinality label affects the number of series.
- Choose metric names and units that describe one quantity consistently.
- Select bounded labels that support concrete aggregation and filtering needs.
:::

## Summary

- A time series is identified by its metric name and complete set of label values.
- Samples add timestamped values to an existing series identity.
- Labels should encode stable, bounded dimensions that support operational questions.
- Unbounded identifiers and changing values can multiply series and operational cost.
- Metric names should describe a single quantity and unit; labels carry useful dimensions.
- Keep unrelated measurements in separate metrics so aggregation remains meaningful.
