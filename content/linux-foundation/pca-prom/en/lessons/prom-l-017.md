---
id: prom-l-017
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-promql-dimension-aggregation
lang: en
title: Aggregate service load without losing the dimensions operators need
summary: Group request rates by the service dimensions that support incident triage and capacity decisions.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/querying/operators/
  title: PromQL operators, Prometheus
  checked: '2026-12-13'
  expect:
  - calculate sum over dimensions
  - by and without are only used to bucket the input vector
- url: https://prometheus.io/docs/prometheus/latest/querying/basics/
  title: PromQL querying basics, Prometheus
  checked: '2026-12-13'
  expect:
  - select and aggregate time series data in real time
  - Instant vector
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
A regional online retailer has a checkout latency incident during a traffic increase. Its dashboard lists hundreds of request series because each pod, route, method, and status code has its own labels. The on-call engineer needs one request-rate panel per service and a second view by service and response class, while retaining enough detail to identify a failing region.
:::

## What you need to know

### An aggregation reduces series, not the underlying samples

A PromQL aggregation operator takes the elements of one instant vector and produces fewer elements with aggregated values. The instant vector represents the samples selected at the expression's evaluation time. A graph range query evaluates the expression repeatedly at successive timestamps, so the grouping is repeated at each graph step. Aggregation across dimensions is therefore different from aggregation over time. Operators such as `sum` and `avg` combine series that exist at an evaluation timestamp. Functions such as `rate` first derive a per-series rate from a range of counter samples; that rate vector can then be grouped.

Labels identify dimensions of each time series. A metric such as `http_requests_total` might have `service`, `region`, `method`, `code`, `pod`, and `instance`. If two series differ in any label, they are distinct input elements. A useful aggregation deliberately decides which of those differences matter to the question. Removing `pod` can make a service-level view stable across replica churn. Removing `region` can hide a regional outage, so it is only appropriate when the operational question is truly global.

### Choose `by` or `without` to define the output identity

`sum by (service)` groups all matching input series with the same `service` value and returns one sum for each service. Only the listed grouping labels remain on each output series. Labels not listed, including labels added later by instrumentation, do not split the result. This is often the safer choice for a stable dashboard contract because a newly introduced label will not unexpectedly create more output rows.

`sum without (pod, instance)` groups by every label except the ones named. Other labels remain in the output, including labels introduced later. This is useful when the goal is to collapse known replica identities while keeping all business dimensions. It can also create a surprise: if an exporter adds `build_id`, `without` preserves it and splits what had been one line into many. Re-check the output label set after instrumentation changes.

Without either modifier, an aggregation combines all input series into a single output series, dropping the original dimensional labels. That can answer an overall total but is rarely enough for a useful operational dashboard. The operator name matters too. `sum` adds values, `avg` computes the arithmetic mean of input values, `min` and `max` select extrema, and `count` counts input series. `count` does not count requests; it counts vector elements. Use a request counter's rate and sum its values when the question asks for requests per second.

### Pick an operator that matches the measurement

The query must preserve the meaning and unit of the metric. Summing per-pod request rates gives the service request rate, provided the series are disjoint contributions. Averaging those rates instead yields the average pod rate, which changes when replica count changes and is not the total service traffic. For a gauge such as current queue depth, a sum across workers may estimate total queued work, while a max can reveal the busiest worker. The correct operation depends on how the instrumented values relate, not on which operator produces a smooth chart.

`topk(k, vector)` and `bottomk(k, vector)` retain a selected subset based on sample value and preserve the original labels of the chosen series. With grouping modifiers they select within each group. They are useful for identifying busiest routes or instances, but a top-k view is not a total: omitted series still contribute to system load. In an instant query results are ordered by value; range queries do not promise sorted series. Avoid using top-k as an input to a capacity total.

| Requirement | Query shape | Output identity and caution |
|---|---|---|
| Total for each service | `sum by (service) (rate(...[5m]))` | One series per service. Other labels are dropped. |
| Keep all dimensions except replicas | `sum without (pod, instance) (...)` | Other labels remain and can create new groups later. |
| Count active series per service | `count by (service) (metric)` | Counts series, not events or requests. |
| Show busiest routes | `topk(5, sum by (route) (...))` | Returns selected routes, not a complete total. |

## How it works in practice

The retailer's instrumentation emits a monotonically increasing request counter for each service instance and label combination. The team first calculates the rate for each counter, then sums by service and region. Performing the rate before the sum lets PromQL handle counter resets in each individual series. The resulting label set has only `service` and `region`, so pod replacement does not change the panel's identity.

```promql
sum by (service, region) (
  rate(http_requests_total{environment="production"}[5m])
)
```

Suppose checkout has two pods in `west` with rates of 18 and 22 requests per second, plus one pod in `east` at 10. The query returns checkout/west at 40 and checkout/east at 10. It does not show method or status code because those labels are not included in the grouping. If the team needs errors by service and region, it can filter to error codes before grouping or preserve `code` as another grouping label. Filtering before aggregation limits which input series contribute; grouping controls the dimensions in the output.

For a focused failure view, the team chooses `by` so extra labels do not change the panel's series count:

```promql
sum by (service, region, code) (
  rate(http_requests_total{environment="production",code=~"5.."}[5m])
)
```

The query still returns a rate per service, region, and matching status code. The regular expression selects codes beginning with 5. This is a separate diagnostic query because including `code` in the primary traffic view would split normal traffic into many lines. A dashboard should label its unit, aggregation, and filters so the displayed number is not mistaken for a per-pod or all-status value.

To compare the busiest services, aggregate first and then select the largest values:

```promql
topk(5, sum by (service) (rate(http_requests_total[5m])))
```

This produces at most five service series at an instant. If two services tie or the set changes, membership can change between graph steps. A range graph can therefore show discontinuities as services enter or leave the selected set. For an incident report that needs every service, use the full grouped sum instead of top-k.

During review, inspect the expression in the Prometheus expression browser as an instant query and examine the returned labels. Then compare a few values to known pod-level rates or a controlled test. Verify that the selector excludes non-production traffic and that the range passed to `rate` is appropriate for the scrape cadence. A syntactically valid query can still answer the wrong operational question if its label selection or unit is misunderstood.

:::predict At 14:05, three west checkout pods serve the same route and one has a concentration of 500 responses. East traffic is healthy, while a global total rises only modestly. Which grouping preserves the evidence needed to assess the regional route incident?

Start with `sum by (service, region, route, code) (rate(http_requests_total[5m]))`. Compare west with east, then remove `code` only for a separate total request panel. The evidence shows west checkout 500 responses above normal while east remains at baseline. A global rollup would hide the affected slice. Broader aggregation is useful only when its title makes the removed dimensions clear.
:::

:::warning Common pitfalls
- **Summing raw counter values.** A counter's accumulated lifetime value is not current throughput. Apply `rate` to each counter series before summing its rate.
- **Averaging when a total is required.** `avg` reports the mean series value, not the combined service load. Use `sum` for disjoint contributions.
- **Grouping by every label.** Retaining pod and instance identities recreates a high-cardinality panel and makes replica churn look like service churn.
- **Removing region without checking the purpose.** A global total can conceal one region's failure. Keep the region dimension for regional operations.
- **Treating `count` as an event count.** It counts vector elements at evaluation time. Use a counter and a rate or increase calculation for event volume.
- **Reading top-k as a total.** It omits all series outside the selected subset. Use it for ranking, not complete accounting.
:::

:::exam-lens Exam focus
- Decide which labels must remain to answer an operational question and which can be collapsed.
- Distinguish `by` output labels from `without` retained labels.
- Select `sum`, `avg`, `count`, extrema, or top-k based on metric meaning.
- Recognize that aggregation reduces an instant vector across dimensions, while a range query repeats evaluation over time.
:::

## Summary

- Aggregation combines series present in an instant vector at each evaluation time.
- `by` keeps only named grouping labels; `without` removes named labels and keeps the rest.
- Apply `rate` to each counter series before summing rates across instances.
- `count` counts series, while `sum` and `avg` have different operational meanings.
- Top-k ranks and returns a subset, so it cannot stand in for a complete total.
