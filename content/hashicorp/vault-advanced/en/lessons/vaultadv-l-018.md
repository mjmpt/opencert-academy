---
id: vaultadv-l-018
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-2a
lang: en
title: Interpret Vault telemetry during a service incident
summary: Separate collection faults from Vault health signals by reading metric types, node roles, and trends.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/internals/telemetry
  title: Telemetry internals (HashiCorp)
  checked: '2026-12-13'
  expect:
  - metrics are aggregated on a 10-second interval
  - Telemetry from Vault must be streamed and stored
- url: https://developer.hashicorp.com/vault/docs/internals/telemetry/metrics
  title: Metrics reference overview (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Counter metrics increment when an event occurs
  - Gauge metrics provide measurements of current values
- url: https://developer.hashicorp.com/vault/docs/internals/telemetry/key-metrics
  title: Key metrics for common health checks (HashiCorp)
  checked: '2026-12-13'
  expect:
  - common Vault monitoring patterns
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
A healthcare provider's Vault cluster remains available, but a Monday morning dashboard shows a sharp rise in request latency and one alert for failed operations. The on-call engineer sees a high counter total and proposes restarting the active node. The service owner asks for evidence that distinguishes a real degradation from a scrape gap or a metric interpreted incorrectly.
:::

## What you need to know

### Metrics describe different kinds of evidence

Vault telemetry includes runtime and subsystem measurements. The server aggregates many metrics on a short interval and keeps them in memory; high-cardinality usage gauges update less frequently. The documentation describes a default ten-minute interval for those usage gauges, configurable through `usage_gauge_period`. This means a dashboard panel may combine values that update at different cadences. A recently changed count can be meaningful even if it did not move on every scrape.

Counters increase as events happen. They can help identify accumulated failures, requests, or other events, but the absolute total does not establish that a problem is happening now. A rate or increase over a defined window answers a more useful question: how quickly is the counter changing? Counter resets after process restart or reporting behavior must be considered when interpreting a sudden drop.

Gauges represent a value at a point in time, such as a current resource or queue measure. A gauge can rise and fall, so a long-window sum may be meaningless. Summaries record observations, often durations. They can help assess latency distributions, though the exact exported series and aggregation behavior should be checked in the metric reference and the collection system. Do not compare a duration, a current count, and an event rate as if their units were interchangeable.

### Establish whether the data is trustworthy

Before interpreting a panel, confirm that Prometheus scraped the intended Vault node successfully and recently. Check target health, scrape timestamps, labels, and metric freshness. A missing series can mean no event occurred, a scrape failed, the node role changed, or a label changed. It is not automatically proof that Vault stopped producing the metric.

Vault telemetry is node-specific. The active node often carries the most useful signal for cluster activity, and some metrics are only reported by the leader. A dashboard that silently switches targets can appear to show a discontinuity. Record node identity and role as labels or annotations when the monitoring design supports it, then compare the period before and after a leadership change.

Use the health endpoint and operational logs as separate evidence sources. A metrics panel can show trend and saturation, while a health check reports the state of the particular node queried. Operational logs provide event details such as startup, leadership transition, and failures. The objective here is telemetry interpretation, so use those sources to validate conclusions rather than treating one chart as the entire diagnosis.

### Trends are more useful than isolated thresholds

HashiCorp notes that one fixed threshold will not describe every Vault environment. Establish normal behavior for the deployment, then alert on sustained deviations and combinations of signals. A latency increase alongside rising resource use and a growing error rate is stronger evidence than one high counter value. Account for expected change windows, batch jobs, and different request patterns before paging the on-call engineer.

Pick windows that match the signal. A very short rate window can be noisy because scrapes and metric aggregation happen on intervals. A very long window can hide an acute incident. Use a longer window for trend context and a shorter one for immediate response, then compare the two. Label dashboards with units and use per-second rates for counters when that is the question being answered.

Telemetry alone does not establish root cause. A high request duration can result from storage pressure, an upstream dependency, request mix, or a scrape artifact. Treat a metric as a lead to investigate. Correlate timestamps with node role changes, host telemetry, Vault logs, and the change record. Preserve the relevant samples before restarting or changing configuration, since a restart can reset counters and remove useful in-memory context.

## How it works in practice

During the incident, start by recording the affected time interval and the Prometheus target labels. Confirm that the target is the current active node and that scrapes succeeded. Compare the active node with each standby only if the cluster's listener access configuration permits the intended collection. Do not infer leader-only activity from a standby series that does not exist.

Next classify each panel. For a cumulative counter, graph a rate or increase over an interval. For a gauge, graph its current value and recent range. For a summary, inspect the exported observations and the query supported by the actual series. This avoids applying a counter expression to a gauge or summing durations as if they were event counts.

An illustrative Prometheus query for a counter named `vault_runtime_gc_pause_ns` might examine the change per second. Confirm the exact metric name and labels against the installed Vault version's metric endpoint before using any query:

```promql
rate(vault_runtime_gc_pause_ns[5m])
```

The purpose is to show the query pattern, not to prescribe an alert threshold. For an error counter, use the same principle and group by labels that identify the relevant subsystem without creating unbounded cardinality. A sudden zero after a node restart should be interpreted alongside the restart timestamp and process uptime.

Build an incident timeline from independent evidence:

| Time evidence | Check | Interpretation |
|---|---|---|
| Scrape timestamps | Target health and last successful scrape | Separates stale telemetry from a current sample |
| Node role | Active status and leadership events | Explains missing or discontinuous node-specific series |
| Counter rate | Errors or operations per interval | Shows current event frequency rather than lifetime total |
| Gauge trend | Resource or queue values over time | Shows current pressure and whether it is sustained |
| Logs and change record | Errors, restart, configuration change | Adds event context without overclaiming from a metric |

If the failure counter total is high but its rate is flat and low, the total may represent accumulated history rather than a live incident. If the rate rose at the same time as latency and successful scrapes continued, preserve the samples and inspect correlated logs and host signals. Restart only when the incident procedure supports it and evidence has been captured. After resolution, document the metric names, labels, units, baseline, and alert window so the next operator can reproduce the analysis.

### Compare common interpretations

| Observation | Weak conclusion | Better interpretation |
|---|---|---|
| High counter total | Vault is failing now | Check the rate and its time window |
| Missing standby series | Vault stopped collecting telemetry | Check node role and standby endpoint behavior |
| One latency spike | The active node must restart | Correlate repeated samples, resource signals, and logs |
| Flat usage gauge | No change occurred recently | Check its collection interval and scrape freshness |

:::predict A service incident begins at 14:02, while a plotted Vault counter rises in a dashboard whose telemetry is aggregated on a ten-second interval. Can the first changed sample identify the exact request that caused the incident?
No. Aggregated telemetry can show a pattern and help narrow the interval, but it does not identify an individual API transaction. The first changed sample may reflect collection and aggregation timing, and a counter increase does not itself establish cause. Compare related metrics over the affected interval, account for scrape timing, and correlate the pattern with request-level audit records and operational logs where available. Keep the claim limited to what each signal actually records.
:::

:::warning Common pitfalls
- **Alerting on a lifetime counter total.** Alert on a rate or increase over a stated window.
- **Treating a missing series as zero.** Verify scrape success, labels, node role, and metric update cadence.
- **Ignoring units and metric type.** Read the reference and choose a query that matches counter, gauge, or summary behavior.
- **Using a single universal threshold.** Establish deployment baselines and alert on sustained deviations.
- **Restarting before capturing evidence.** Preserve samples and correlate logs because restarts can reset counters.
- **Assuming every node reports identical metrics.** Account for leader-only and node-specific values.
:::

:::exam-lens Exam focus
- Distinguish counters, gauges, and summaries and choose an appropriate way to read each.
- Explain why metric freshness and node role affect interpretation.
- Use trends and correlated signals instead of an isolated total or fixed threshold.
- Separate telemetry collection problems from Vault service health problems.
:::

## Summary

- Vault telemetry has different update intervals, so check freshness before interpreting a value.
- Counter rates describe recent event frequency better than cumulative totals.
- Gauges show current values, while summaries describe observations such as durations.
- Node roles affect telemetry availability and can create apparent gaps during failover.
- Preserve metrics and correlate them with logs and host signals before taking disruptive action.
