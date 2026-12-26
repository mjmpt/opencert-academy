---
id: prom-l-019
exam: pca-prom
objective_ids:
- pca-prom-promql-histograms
lang: en
title: Querying classic and native histograms
summary: Querying classic and native histograms.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/querying/functions/
  title: Query functions (Prometheus)
  checked: '2026-12-13'
  expect:
  - histogram_quantile(φ scalar, b instant-vector) calculates the φ-quantile
  - Use the rate() function to specify the time window for the quantile calculation.
- url: https://prometheus.io/docs/prometheus/latest/querying/basics/
  title: Querying basics (Prometheus)
  checked: '2026-12-13'
  expect:
  - The term “classic histogram” refers to a set of time series containing float samples
  - a native histograms sample contains a full histogram including count, sum, and buckets
- url: https://prometheus.io/docs/concepts/metric_types/
  title: Metric types (Prometheus)
  checked: '2026-12-13'
  expect:
  - A histogram records observations
  - cumulative counters for the observation buckets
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
A regional ticketing service reports that customers see slow page loads, but its dashboard shows only request counts and averages. The platform team already exposes a classic request-duration histogram and has begun testing native histograms on a canary. The on-call engineer needs a percentile view that combines instances without losing the bucket structure required by the query.
:::

## What you need to know

### What a histogram query represents

A histogram records observations such as request duration or response size. A classic histogram is represented as several float time series: cumulative bucket counters named with `_bucket`, a `_sum` series, and a `_count` series. Every classic bucket has an `le` label whose value is its inclusive upper bound. The `+Inf` bucket contains the total observation count and should be present for a usable classic quantile calculation.

A native histogram is different in PromQL. Its sample is a composite value carrying count, sum, and buckets together. Query expressions can process it as one sample rather than selecting a family of `_bucket` float series. Prometheus documentation uses “histogram sample” for the native form. Classic histogram buckets remain ordinary float samples from the query engine’s perspective.

Histograms are useful when the team needs a distribution summary that can be aggregated across instances. They do not preserve individual observations. A calculated percentile is an estimate based on bucket information, not a reconstruction of every request duration.

### Rates, aggregation, and quantiles

Classic bucket series are counters. Apply `rate()` to each bucket over a meaningful range before summing across instances. Then aggregate by every label that identifies the output group and retain `le`. The `histogram_quantile()` function needs `le` to interpret classic buckets. Dropping it before the function removes the boundary information.

For example, grouping by `service` and `le` combines all instances of each service while preserving cumulative bucket boundaries. The quantile function then returns one estimated value per service. Without aggregation, the result stays separated by each original label combination. With `sum by (le)`, all services and instances are merged into one fleet-wide distribution, which can hide a single degraded service.

Native histogram samples use a simpler aggregation shape because the bucket layout is inside each sample. Rate the histogram range, sum by the desired dimensions, then pass the aggregate to `histogram_quantile()`. Do not append `_bucket` to a native histogram metric name unless that metric is actually exported as classic series.

### Choosing a percentile and interpreting it

The quantile argument is a scalar from zero through one. `0.9` requests the estimated 90th percentile. A value of `0.5` estimates the median. A value of `1` estimates the maximum represented by the histogram, but it does not mean “the slowest request ever recorded” beyond the data available in the selected rate window.

For classic histograms, interpolation between bucket boundaries is required when the requested quantile does not land exactly on a boundary. Therefore the output may be a value not present as a configured boundary. The estimate depends on bucket placement and observations. If the bucket intervals are broad around the operational threshold, the estimate can be less useful for deciding whether a latency objective was breached. Choose boundaries that provide useful resolution near the thresholds the service team monitors.

| Query target | Input shape | Aggregation requirement | Typical quantile form |
|---|---|---|---|
| Classic histogram | Float series ending in `_bucket` | Keep `le` in the grouping | `sum by (service, le) (rate(metric_bucket[5m]))` |
| Native histogram | Composite histogram samples | Group by desired dimensions | `sum by (service) (rate(metric[5m]))` |
| Count or total volume | `_count` or histogram count | Rate and aggregate as needed | `sum by (service) (rate(metric_count[5m]))` |
| Total observed value | `_sum` or histogram sum | Rate and aggregate as needed | `sum by (service) (rate(metric_sum[5m]))` |

### Data quality and mixed formats

Classic buckets should be cumulative and nondecreasing as their upper bounds increase. Incorrect instrumentation, incompatible aggregation, or floating point effects can violate that expectation. Prometheus may adjust tiny precision discrepancies, and it may enforce monotonicity for larger violations while adding an annotation. Treat such annotations as evidence to inspect input data and query labels, not as proof that the underlying metric is correct.

A query range can include a transition from float samples to native histogram samples. Some operations process both types, while others omit unsupported samples or annotate the result. Inspect query warnings when a deployment is migrating instrumentation. Keep classic and native query expressions explicit until the source format is known. Also check that all targets use consistent metric meanings and units before aggregating them.

## How it works in practice

The ticketing service has a classic metric called `http_request_duration_seconds`, with labels `service`, `instance`, and `le`. The team wants a 90th percentile by service over five minutes. Run this in the Prometheus expression browser as an instant query:

```promql
histogram_quantile(
  0.9,
  sum by (service, le) (
    rate(http_request_duration_seconds_bucket[5m])
  )
)
```

First, the range selector supplies recent samples for each bucket series. `rate()` calculates a per-second increase and accounts for counter resets. Next, `sum by (service, le)` combines instances but preserves the service and bucket bound. Finally, `histogram_quantile()` estimates the selected percentile for each service. The output value is in seconds because the source metric name and instrumentation use seconds.

Compare this with a fleet-wide result:

```promql
histogram_quantile(
  0.9,
  sum by (le) (
    rate(http_request_duration_seconds_bucket[5m])
  )
)
```

This intentionally discards `service` and combines the entire fleet. It answers a different operational question. A fleet percentile can look healthy while one region or route is impaired, so keep the grouping dimensions aligned with the incident question.

The canary exports a native histogram named `http_request_duration_seconds_native`. A comparable query is:

```promql
histogram_quantile(
  0.9,
  sum by (service) (
    rate(http_request_duration_seconds_native[5m])
  )
)
```

Here there is no `_bucket` selector and no `le` grouping label. Validate the output against known traffic and inspect annotations. Before using it in an alert, test the query through the same Prometheus version and feature configuration that evaluates production rules.

For a second signal, estimate request volume per second from the classic count series:

```promql
sum by (service) (rate(http_request_duration_seconds_count[5m]))
```

Compare volume and latency together. A percentile calculated during a period with almost no requests can be unstable and may not represent customer experience. Use dashboards and alerts that show enough context to judge the volume behind a distribution estimate.

:::predict Classic histogram bucket rates exist for west `/checkout`, but the query removed `le`. A panel averaging per-instance p95 looks normal. Stable and canary data use separate metric families. What query shape supports a defensible regional route percentile?

Apply `rate` to classic buckets, sum by region, route, and `le`, then pass the result to `histogram_quantile(0.95, ...)`. The evidence shows a longer west `/checkout` tail, not a fleet-wide shift. Averaging instance percentiles does not produce a fleet percentile. Keep native histogram data separate unless the exact operation supports the representation, and interpret the result with bucket layout and traffic volume.
:::

```oca-lab
{
  "id": "pca-prom-019-case-branch",
  "type": "branch",
  "title": "Investigate the 019 incident evidence",
  "start": "buckets",
  "nodes": {
    "buckets": {
      "prompt": "Classic histogram bucket rates are present for west /checkout, but the query removed le. An instance p95 average looks normal. Choose the next diagnostic.",
      "choices": [
        {
          "label": "Average the per-instance p95 results and call it fleet p95",
          "outcome": "The average of local percentiles does not equal a fleet percentile.",
          "verdict": "avoid",
          "explain": "Combine distribution buckets first, then calculate the quantile."
        },
        {
          "label": "Retain le while summing bucket rates by region, route, and le",
          "next": "percentile",
          "outcome": "The grouped classic bucket distribution remains available for quantile calculation.",
          "verdict": "best",
          "explain": "Classic histogram quantiles require the bucket boundary label."
        }
      ]
    },
    "percentile": {
      "prompt": "The bucket series now retain le, region, and route. Stable and canary data use separate metric families. Choose the final query review.",
      "choices": [
        {
          "label": "Run histogram_quantile on the rate and grouped classic buckets, then inspect west /checkout and traffic volume",
          "outcome": "The west route tail is longer than usual in the bucket-derived estimate.",
          "verdict": "best",
          "explain": "The quantile is interpretable with its retained distribution and scoped labels."
        },
        {
          "label": "Merge native and classic samples blindly into one vector and trust the output",
          "outcome": "Mixed representations can make the query semantics invalid or misleading.",
          "verdict": "avoid",
          "explain": "Keep formats distinct unless the documented operation supports the combination."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Dropping `le` too early.** Keep it in classic histogram aggregation until after `histogram_quantile()` consumes the buckets.
- **Applying the quantile to raw cumulative counters.** Rate counters over a range first so the result describes recent observations per second.
- **Confusing classic and native naming.** Confirm the exposed series before choosing `_bucket` or the composite metric name.
- **Aggregating every service together by default.** Choose grouping labels that match the operational question and preserve relevant failure domains.
- **Treating a percentile as an exact observation.** It is an estimate derived from bucket data, with interpolation between boundaries.
- **Ignoring query annotations.** Investigate histogram layout or monotonicity warnings rather than hiding them in a dashboard.
:::

:::exam-lens Exam focus
- Identify the classic histogram’s bucket, sum, and count series and the purpose of `le`.
- Construct a classic histogram quantile query that applies `rate()` before aggregation.
- Preserve the `le` label when aggregating classic buckets.
- Distinguish the classic bucket query shape from native histogram samples.
- Choose grouping labels and quantiles that answer the stated monitoring question.
:::

## Summary

- Classic histograms are multiple float series; native histograms are composite samples.
- Use `histogram_quantile()` to estimate a quantile from bucket information.
- Rate classic counters before summing them across instances.
- Keep `le` through classic histogram aggregation.
- Select output dimensions to match the service question and inspect data quality annotations.
