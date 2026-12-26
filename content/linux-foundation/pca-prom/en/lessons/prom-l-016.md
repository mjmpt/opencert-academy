---
id: prom-l-016
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-promql-time-aggregation
lang: en
title: Aggregate sampled values over a time window
summary: Select time aggregation functions for gauges, understand sample weighting, and distinguish time aggregation
  from event rates.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/querying/functions/
  title: PromQL query functions
  checked: '2026-12-13'
  expect:
  - <aggregation>_over_time()
  - same weight in the aggregation
- url: https://prometheus.io/docs/prometheus/latest/querying/basics/
  title: PromQL querying basics
  checked: '2026-12-13'
  expect:
  - Range vector
  - range query is just like an instant query run multiple times at different timestamps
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
A regional operations team reviews a storage gateway's queue depth after users report slow uploads during a maintenance window. The dashboard currently shows only the latest queue sample, so the review cannot tell whether the queue was usually small or had a sustained backlog. The team wants a time-window average, the worst observed sample, and a sample count to identify gaps in collection. It must not confuse these per-series time summaries with a request rate.
:::

## What you need to know

### A range vector is a set of samples, not a precomputed statistic

A selector such as `gateway_queue_depth{region="west"}[30m]` asks Prometheus for the samples of each matching series in the preceding thirty minutes. The resulting range vector keeps each series' labels and its samples over time. A function ending in `_over_time` applies a statistic to the samples of each series and returns an instant vector. It does not by itself merge different instances or regions. Cross-series aggregation is a separate operation using operators such as `sum` or `max`.

PromQL range queries evaluate an expression at equally spaced timestamps. At each step, the range selector refers to the window relative to that step. A panel therefore displays a sequence of window summaries, not one single calculation for the whole displayed chart. The step size and window length are different controls. The step controls how often the expression is evaluated; the selector controls how much historical data each evaluation sees. If the window is longer than the step, adjacent outputs overlap in their input samples.

### Choose the time function that answers the ticket

`avg_over_time(range-vector)` returns each series' arithmetic average across its samples. `min_over_time` and `max_over_time` return the lowest and highest float samples. `sum_over_time` adds sample values. `count_over_time` counts samples, which can help reveal whether a series had the expected density. `last_over_time` returns the most recent sample in the range, and `first_over_time` returns the oldest. `quantile_over_time(q, range-vector)` calculates a quantile across float samples for each series.

These functions answer different questions. For queue depth, average gives a typical sampled level, maximum shows the worst sampled level, and quantile can reduce the influence of a rare spike while still showing an upper tail. A maximum is not necessarily the exact physical peak between scrapes. Prometheus evaluates observed samples. Likewise, an average across samples is not automatically a time-weighted average of a continuously changing physical value.

The official function reference notes that all values in the interval receive the same weight even when they are not equally spaced. This matters when scrape gaps occur. If one part of a range has dense samples and another has few, the dense interval can contribute more samples to the arithmetic average. Review scrape health and sample count when uneven sampling could change the operational conclusion.

### Distinguish sample aggregation from counter rates

`sum_over_time` adds the stored sample values in one series. It is not a request-count function for a counter unless the metric's semantics and sampling make that operation appropriate, which is generally not the desired meaning. For a counter such as `upload_requests_total`, use `increase(upload_requests_total[30m])` to estimate the counter increase over the window. If the desired output is requests per second, use `rate(upload_requests_total[30m])`. Then aggregate across series if a combined view is needed.

For gauges that represent a rate, integrating over time may be a separate calculation, but it requires attention to units and sampling assumptions. Avoid turning a queue-depth average into a throughput claim. The metric's type and unit determine what can be inferred. The function does not know that a value means bytes, requests, or items; it operates on samples and labels.

### Output remains labeled by source series

Time aggregation works independently per input series. If the selector returns one series per instance, the result still has one output per instance. Use a cross-series operator only after deciding which dimensions matter. For example, `max by (region)(max_over_time(queue_depth[30m]))` finds the worst per-instance sampled queue depth in each region over the rolling window. By contrast, `sum by (region)(avg_over_time(queue_depth[30m]))` adds each instance's average queue depth, which may be useful for total queued items if those series represent disjoint queues.

Aggregation changes the labels on the output. A `by` clause keeps only the listed labels, while `without` removes listed labels and preserves the others. If you drop `instance` or `region`, you may lose the ability to identify the affected gateway. Keep the labels required for the incident workflow, then build a separate rolled-up expression for a higher-level panel.

## How it works in practice

The gateway exports `upload_queue_items{region,instance}` as a gauge. The ticket asks whether a backlog persisted during the last maintenance window and whether all samples arrived. First show a rolling average for each instance:

```promql
avg_over_time(upload_queue_items{region="west"}[30m])
```

Then compare it with the worst sampled value in the same interval:

```promql
max_over_time(upload_queue_items{region="west"}[30m])
```

If `instance="gw-3"` has an average of 24 items and maximum of 190, the average alone hides a short but large backlog. The operator correlates the peak with deployment and upload timing. A high maximum could represent a brief event; it does not establish that the queue stayed high. Conversely, a moderate average and high maximum may still warrant investigation when uploads have a strict latency target.

To see sample count per instance, query:

```promql
count_over_time(upload_queue_items{region="west"}[30m])
```

Compare the count with the expected number based on the configured scrape interval and window, allowing for range boundary behavior and legitimate target interruptions. Do not hard-code an expectation without confirming the scrape configuration. A lower count can indicate a scrape gap, a recently created series, or missing data. It does not mean queue depth was zero during the missing period.

For a regional worst-case panel, first compute each series' window maximum, then combine those values by region:

```promql
max by (region) (
  max_over_time(upload_queue_items[30m])
)
```

The inner function reduces time within each gateway series. The outer aggregation reduces across gateway series and preserves the `region` label. If the incident review instead needs total backlog across disjoint gateways, use a sum after time aggregation, but confirm that the series are not duplicate views of the same queue.

Now consider a separate counter for uploads. To estimate uploads during the window, use:

```promql
sum by (region) (
  increase(upload_requests_total[30m])
)
```

This first handles resets on each source counter, then sums the estimated increases by region. The units are estimated requests during thirty minutes. A query such as `sum_over_time(upload_requests_total[30m])` would instead add cumulative counter snapshots, a quantity that usually has no useful operational interpretation. Name the panel with units so reviewers do not confuse sampled queue items, request totals, and rates.

| Function | Input interpretation | Output meaning per series | Useful operational question |
|---|---|---|---|
| `avg_over_time` | Float or histogram samples | Average sample value | What level was typical across observed samples? |
| `max_over_time` | Float samples | Highest observed float sample | What was the worst sampled value? |
| `count_over_time` | Samples | Number of samples in the window | Did the series provide the expected observations? |
| `quantile_over_time` | Float samples and quantile | Quantile of observed values | What was an upper or lower sampled percentile? |
| `increase` | Counter samples | Estimated counter growth across range | How many events occurred approximately? |

:::predict During a 30-minute storage maintenance review, west queue samples are mostly 2 to 5, then 31, 34, 29, and 7; the latest value is 4. East has sparse samples and no matching spike. Which time aggregations distinguish typical level, peak, and collection coverage?

Use `avg_over_time`, `max_over_time`, and `count_over_time` per series. The average captures typical sampled level, the maximum exposes the burst, and count reveals sparse collection. Compare raw samples with the maintenance timestamps. Repeated high samples in the west align with the window and the later value of 7 shows recovery. Equal sample weighting does not establish how long each value persisted, and this is not a request rate.
:::

:::warning Common pitfalls
- **Assuming the average is time-weighted.** Each sample has equal weight. Check scrape gaps and irregular intervals when they affect the decision.
- **Reading a maximum as a continuous peak.** It is the highest observed sample. A brief event between scrapes may be missed.
- **Using `sum_over_time` on a cumulative counter.** That adds snapshots. Use `increase` for estimated counter growth.
- **Expecting `_over_time` to combine instances.** It computes per input series. Add an outer aggregation when a cross-series rollup is intended.
- **Dropping labels too early.** Keep region and instance during diagnosis so the affected gateway remains identifiable.
- **Treating missing samples as zeros.** A lower sample count signals less evidence, not necessarily a healthy empty queue.
:::

:::exam-lens Exam focus
- Select a time aggregation function based on whether the question asks for an average, maximum, count, or quantile.
- Explain that `_over_time` functions operate per time series over a range vector.
- Distinguish the query window from the range-query evaluation step.
- Recognize equal weighting of samples despite uneven spacing.
- Separate counter growth via `increase` or `rate` from statistics over gauge samples.
:::

## Summary

- Range vectors contain each series' samples across a selected interval.
- `_over_time` functions summarize each series independently.
- Sample averages weight observations equally, not by elapsed time.
- Maxima describe observed samples and can miss events between scrapes.
- Cross-series aggregation is a separate outer operation that changes labels.
- Counter increases and rates use counter-aware functions, not sums of snapshots.
