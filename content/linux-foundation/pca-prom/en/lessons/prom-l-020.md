---
id: prom-l-020
exam: pca-prom
objective_ids:
- pca-prom-promql-timestamps
lang: en
title: Reading sample timestamps and query time
summary: Reading sample timestamps and query time.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/querying/functions/
  title: Query functions (Prometheus)
  checked: '2026-12-13'
  expect:
  - timestamp(v instant-vector) returns the timestamp of each of the samples
  - time() returns the number of seconds since January 1, 1970 UTC.
- url: https://prometheus.io/docs/prometheus/latest/querying/basics/
  title: Querying basics (Prometheus)
  checked: '2026-12-13'
  expect:
  - The value returned will be that of the most recent sample at or before the query’s evaluation timestamp
  - The @ modifier allows changing the evaluation time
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
A managed hosting team receives a report that one node exporter appears frozen. The dashboard query still returns a memory value, so the operator needs to determine whether that sample is recent or merely the most recent value within Prometheus’s lookback behavior. A second dashboard panel uses `time()` as if it were the timestamp of the metric, producing misleading comparisons during a range query.
:::

## What you need to know

### Sample time and evaluation time are different

A Prometheus sample has a value and a timestamp. An instant vector selector evaluated at a particular time returns the most recent eligible sample at or before that evaluation time. It does not necessarily return a sample scraped at that exact instant. When the query is a range query, Prometheus evaluates the expression repeatedly at equally spaced steps. At each step, the selector can choose a recent earlier sample.

`timestamp(v)` returns the timestamp associated with each sample in instant vector `v`, expressed as seconds since the Unix epoch. This is the sample timestamp. `time()` returns the timestamp at which the expression is being evaluated, also in seconds since the Unix epoch. During a range query, `time()` changes at each step. The difference between the two can help show sample age, but query evaluation and scrape scheduling are separate processes.

A direct age expression can be written as:

```promql
time() - timestamp(node_memory_MemAvailable_bytes)
```

The result is a numeric duration in seconds for each selected series. A large value suggests the selected sample predates the evaluation point. It does not, by itself, prove why the sample is old. Inspect target health, scrape errors, labels, and staleness behavior before deciding whether the exporter, network, or monitoring configuration is responsible.

### Selecting timestamp metrics safely

Because `timestamp()` takes an instant vector, apply it directly to the metric selector when the purpose is to inspect the timestamp of each selected sample. Keep labels such as `job`, `instance`, and `cluster` if the investigation needs to isolate a target. If you aggregate values first, the output sample has a query result timestamp, and you are no longer inspecting each source series’ timestamp in the same way.

The `@` modifier is a separate mechanism. It fixes the evaluation time of a selector to a specified Unix timestamp. It is useful for comparing expressions at a chosen point, but it does not report the timestamp of the underlying sample. Similarly, an offset shifts the time at which a selector is evaluated relative to the query evaluation time. Avoid substituting either mechanism for `timestamp()` when the question is specifically about when the returned sample was recorded.

Timestamp values are epoch seconds, not milliseconds. Convert them carefully when displaying or comparing them outside PromQL. The PromQL arithmetic result from `time()-timestamp(metric)` is already a duration in seconds. Do not divide by 1000 unless another system has converted the values to milliseconds.

### Range functions and experimental timestamp functions

For retrospective analysis, the functions `first_over_time()` and `last_over_time()` return sample values from a range. Prometheus also documents experimental `ts_of_first_over_time()`, `ts_of_last_over_time()`, `ts_of_min_over_time()`, and `ts_of_max_over_time()` functions behind the `promql-experimental-functions` feature flag. These return timestamps for selected samples in the range. Since they are experimental, confirm the flag and version policy before making them a dependency of production alerts or dashboards.

The ordinary `timestamp()` function is distinct from those experimental range functions. It operates on an instant vector and yields timestamps for the samples selected at the evaluation point. A range selector such as `metric[15m]` has range-vector type and cannot simply be passed to `timestamp()`. Use an instant selector for `timestamp()`, or use an appropriate range function when the problem asks about a sample within a historical interval.

| Need | PromQL construct | What the returned time means |
|---|---|---|
| Age of the currently selected sample | `time()-timestamp(metric)` | Evaluation time less the selected sample time |
| Sample’s Unix timestamp at evaluation | `timestamp(metric)` | Timestamp of the selected sample in seconds |
| Query evaluation time | `time()` | Current expression evaluation timestamp, not wall-clock lookup of the sample |
| Selector at a fixed point | `metric @ 1710000000` | Evaluate selection at the supplied Unix time |
| Timestamp of an extremum in a range | Experimental `ts_of_max_over_time(metric[15m])` | Timestamp for the selected range sample, subject to feature flag |

## How it works in practice

The hosting team wants to rank exporter samples by age and retain the target labels for triage. Start with an instant query:

```promql
time() - timestamp(node_memory_MemAvailable_bytes{job="node"})
```

If the `node` job has several instances, the result is one age value per matching series. A value near the expected scrape interval may be normal, depending on scrape cadence and evaluation timing. A steadily increasing value suggests that the series is no longer receiving fresh samples or that the query is observing an old value. Check `up` and scrape logs alongside this expression rather than treating age as a root-cause diagnosis.

To focus on one cluster, include its label matcher:

```promql
time() - timestamp(node_memory_MemAvailable_bytes{job="node",cluster="west"})
```

If the team wants the timestamp itself for a table, query:

```promql
timestamp(node_memory_MemAvailable_bytes{job="node",cluster="west"})
```

This produces epoch seconds. A dashboard can format the result as a date and time, but the PromQL value remains numeric. Document the expected units in the panel so operators do not mistake epoch seconds for a memory value or milliseconds.

Now consider a range query over the last hour. At each step, the selector looks up a sample for that step, and `time()` gives the step’s evaluation timestamp. Graphing the age expression over time can show when the returned sample stopped advancing. A flat or increasing age line has a different interpretation from a flat metric value. Compare `timestamp(metric)` across steps with `time()` to see whether the source sample time advances as expected.

If investigating the timestamp of the largest sample within a 15-minute window, check whether the server enables the experimental function before using:

```promql
ts_of_max_over_time(node_memory_MemAvailable_bytes{job="node"}[15m])
```

This returns the time of the last float sample that has the maximum value in the interval. It does not return the largest value itself. Pair it with `max_over_time()` if the analysis needs both the maximum and its timestamp, and verify the feature is enabled. Do not silently deploy an experimental expression into a shared rule group without checking the Prometheus configuration and upgrade plan.

For a reproducible historical comparison, the `@` modifier can pin the selector to an epoch time:

```promql
node_memory_MemAvailable_bytes{job="node"} @ 1710000000
```

That asks for the selector evaluated at the specified time. It does not reveal the timestamp of the sample selected at that point. Use `timestamp()` around an instant vector selector when you need the sample timestamp itself.

:::predict At 09:00 a node exporter begins failing; its last memory sample is timestamped 08:58. At 09:04 the panel still shows the value, while a peer node has fresh data. Which comparison shows whether the selected sample is old?

Compare `time()-timestamp(node_memory_MemAvailable_bytes{instance="node-a"})` with `up` and the peer. During range evaluation `time()` advances while the selected sample timestamp remains old, so age grows. The fresh peer weakens a query-wide outage explanation. Scrape logs and the target health evidence point to a failed scrape path with lookback returning an earlier eligible sample. Age is diagnostic, not root cause by itself.
:::

:::warning Common pitfalls
- **Calling `time()` the scrape time.** It is the expression evaluation time; use `timestamp()` for the selected sample time.
- **Assuming the selector returns a sample exactly at evaluation time.** It may select a recent earlier sample within the lookback period.
- **Passing a range vector to `timestamp()`.** The function expects an instant vector; use a range function for historical samples.
- **Mixing seconds and milliseconds.** PromQL timestamps are seconds since the Unix epoch.
- **Confusing `@` with a sample timestamp.** `@` fixes selector evaluation time; it does not report the selected sample’s timestamp.
- **Relying on experimental functions without checking configuration.** Confirm the feature flag and deployment version first.
:::

:::exam-lens Exam focus
- Explain the difference between sample timestamp and expression evaluation time.
- Use `timestamp()` to inspect the timestamps of selected instant vector samples.
- Calculate sample age in seconds with `time()-timestamp(metric)`.
- Distinguish timestamp extraction from `@` and offset modifiers.
- Recognize experimental range timestamp functions and their feature flag requirement.
:::

## Summary

- `timestamp()` returns selected sample timestamps as Unix seconds.
- `time()` returns the current expression evaluation timestamp.
- A selector may return an earlier sample, not one recorded exactly at evaluation time.
- Subtracting sample time from evaluation time gives age in seconds.
- Range timestamp helper functions may require an experimental feature flag.
