---
id: lpidev-l-036
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-704.2
lang: en
title: Use PromQL to read counter behavior over time
summary: Select time series by labels, distinguish instant and range vectors, and calculate request rates without
  misreading counter resets.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/querying/basics/
  title: Querying basics (Prometheus)
  checked: '2026-12-13'
  expect:
  - PromQL (Prometheus Query Language)
  - Instant vector
  - Range vector
- url: https://prometheus.io/docs/prometheus/latest/querying/functions/
  title: Query functions (Prometheus)
  checked: '2026-12-13'
  expect:
  - rate()
  - counter resets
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
A SaaS operations team receives reports that the checkout dashboard shows a flat line during a busy period. The service metric is a counter, and each instance restarts during a rolling deployment. The on-call engineer must choose a PromQL expression that measures request throughput across instances and a time window, then explain why a raw counter value is not a request rate.
:::

## What you need to know

### Selectors identify series

PromQL expressions begin with selectors that choose time series. A metric name such as `checkout_requests_total` selects every series with that name. Label matchers narrow the selection: `checkout_requests_total{job="checkout",status="500"}` selects matching series for that job and response status. Equality and inequality matchers compare exact values. Regular expression matchers select a set of label values and are fully anchored, so a pattern such as `status=~"5.."` matches a three-character value beginning with 5.

A selector's labels are part of the series identity. A service that reports a counter for each instance, status, and route may produce many series. Querying the metric without filters can include unrelated jobs or environments if instrumentation reuses a metric name. Start with a narrow selector, inspect the returned label set, then decide which dimensions to retain in an aggregation. Avoid aggregating away labels needed to diagnose which service or region is failing.

### Instant vectors and range vectors

PromQL has several expression value types. An instant vector contains a current sample for each selected series at one evaluation time. A range vector contains multiple samples from each series across a time interval. Appending a range such as `[5m]` to a selector requests recent samples for each series. A range vector is commonly an input to functions such as `rate`, `increase`, and time-based aggregations.

The Prometheus UI runs instant queries at one time and range queries at equally spaced evaluation steps. A graph is not a different query language. It evaluates an expression repeatedly across the selected time span. The expression must produce a value type that the chosen query mode can display. For example, a range vector selector is useful as function input but is not itself a directly graphable scalar result.

### Counters and rates

A counter represents a cumulative total that normally increases as events occur. The process may restart and begin counting again from zero. A raw counter graph therefore usually rises in steps and can reset. It answers “how many events have accumulated since this process started?” It does not directly answer “how many events happen per second now?”

The `rate` function estimates average per-second increase over a range vector. It accounts for counter resets and extrapolates to the range boundaries. Use a range long enough to contain multiple samples and smooth short gaps, but short enough to show operational changes at the desired resolution. Prometheus evaluates the function at each instant in a range query, so the resulting graph shows a rolling rate.

For a fleet, apply `rate` to each counter series first, then aggregate the rates. For example, `sum by (status) (rate(checkout_requests_total{job="checkout"}[5m]))` returns per-second request rates grouped by status. This ordering preserves reset detection on each original counter before combining values. If an aggregation removes `instance`, the result becomes a fleet total for each status. Keep `instance` in the grouping when the diagnostic question is about a particular replica.

`increase` estimates the total counter increase over a range and is useful for interval totals. It is related to `rate` multiplied by the range duration, with boundary extrapolation. Do not interpret it as the exact number of events in a strict wall-clock bucket. Scrape timing and range boundaries affect the estimate.

### Gauges and aggregation

A gauge can rise or fall. Examples include queue depth, temperature, or current memory usage. A `rate` applied to a gauge can produce a mathematically valid result with a meaningless operational interpretation. Confirm whether a metric is a counter or gauge from its instrumentation documentation or metadata. Then select a function whose assumptions match the metric's behavior.

Aggregators such as `sum`, `avg`, `min`, and `max` combine vector elements. A `by` clause retains only the listed labels in the output; other labels are removed. A `without` clause removes listed labels while retaining the others. Choose one based on the desired output schema. Aggregation can make a dashboard readable, but it can also hide a single bad instance or mix different traffic classes.

| Question | Appropriate expression shape | What it returns |
|---|---|---|
| What is the current accumulated total per series? | Metric selector | Latest sample for each selected series |
| What is the recent per-second counter change? | `rate(counter[window])` | Average per-second increase per series |
| How many events increased over a window? | `increase(counter[window])` | Estimated increase across the range |
| What is fleet throughput by status? | `sum by (status) (rate(counter[window]))` | Combined rates while retaining status |
| What is a queue's current size? | Gauge selector, optionally aggregate | Current gauge value, not a counter rate |

## How it works in practice

The dashboard currently graphs `checkout_requests_total`, yielding a steadily increasing value and occasional drops when a container restarts. The operator first narrows the series to production checkout instances, then computes rate per series and totals by status.

```promql
checkout_requests_total{job="checkout",environment="production"}

rate(
  checkout_requests_total{job="checkout",environment="production"}[5m]
)

sum by (status) (
  rate(checkout_requests_total{job="checkout",environment="production"}[5m])
)
```

Run the selector as an instant query and inspect whether the expected instances and status labels exist. Then run the rate expression in a graph over the incident window. Finally compare the fleet total with the service's known request volume. If only one status appears, confirm that the application exports other status values and that the time window includes samples. If the result is empty, check the exact metric spelling, labels, scrape health, and whether enough samples exist in the range.

To isolate a single replica, add `instance="checkout-2.internal:9102"` to the selector and keep the result unaggregated. To compare regions, use `sum by (region)`. Do not group by a high-cardinality request identifier. A useful dashboard should answer a specific question while keeping the result small enough to interpret.

During a rollout, a counter reset on one process is expected. `rate` processes each series separately and compensates for observed resets. If the dashboard instead sums raw counters across replicas, an instance restart can make the fleet total fall, even while traffic continues. Calculating each series' rate before summing avoids treating unrelated process lifetimes as one counter. It does not fix missing scrapes or uninstrumented requests, so validate the collection path independently.

### Review the expression as an operational artifact

Name panels with both the measured quantity and unit, such as “Checkout requests per second by status.” Keep the PromQL in version control or in the dashboard review system used by the team. A reviewer should be able to identify the metric type, selection labels, range window, aggregation labels, and expected result. When the dashboard changes, compare it against a known service period and check whether a deployment or traffic shift explains differences.

For alerting, avoid choosing a threshold merely because a graph looks high. Relate the rate to a service objective, error budget, or capacity test. A request rate alone does not tell whether the service is healthy. Pair it with latency, failures, saturation, and the user impact relevant to the service. PromQL calculates the expression; the operating procedure defines what action follows.

### Worked diagnostic: calculate each counter rate before aggregation

The dashboard graphs the fleet sum of `checkout_requests_total`. Its total falls when a container restarts, although other replicas continue receiving requests. This is expected counter behavior, not evidence that negative traffic occurred. Confirm that the selected series are counters and that the production labels match the active targets. Apply `rate` to each series over the chosen range, then aggregate the per-series rates by the dimension needed for the question, such as status. If the range returns no result, check the exact metric name, labels, scrape health, and whether enough samples exist. Keep the range and units visible in the panel title. A correct query can still be misleading if the scrape path is incomplete or a target disappeared.

```oca-lab
{
  "id": "lpidev-l-036-counter-rate-triage",
  "type": "branch",
  "title": "Read a counter across a restart",
  "prompt": "Separate process-local counter resets from service request rate.",
  "start": "reset",
  "nodes": {
    "reset": {
      "prompt": "The fleet sum of `checkout_requests_total` drops after one replica restarts, while the other replicas still serve requests. What should the operator do?",
      "choices": [
        {"label": "Treat the drop as negative traffic and page the application team for a sudden request-volume collapse.", "verdict": "avoid", "outcome": "Misread a reset as a traffic event", "explain": "The series is a counter, and one process restarted. A raw sum can fall when that replica begins a new counter lifecycle."},
        {"label": "Check the production selector and calculate `rate` per series over a range before aggregating the result.", "next": "result", "verdict": "best", "outcome": "Measure counter change before combining replicas", "explain": "Per-series rate handles observed resets before aggregation. The selector and sample range still need validation."}
      ]
    },
    "result": {
      "prompt": "The rate query is empty for one expected replica, while other series return values. What should be checked before interpreting service throughput?",
      "choices": [
        {"label": "Verify that the replica is still a scrape target, that its metric name and labels match, and that the range has enough samples.", "verdict": "best", "outcome": "Check target and selector coverage", "explain": "An empty range result can reflect a missing scrape, label mismatch, or insufficient samples. It is not automatically zero traffic."},
        {"label": "Use `rate` on a gauge from another panel and assume it represents the missing counter.", "verdict": "avoid", "outcome": "Substitute an unrelated metric type", "explain": "A gauge has different semantics from a monotonically increasing counter. Confirm the metric type and instrumentation before choosing a function."}
      ]
    }
  },
  "trademark": "Illustrative, simulated PromQL operations exercise."
}
```

:::predict The sum of `checkout_requests_total` drops after one replica restarts, while other replicas remain active. Is request volume falling, and how should the query be changed?
The raw counter sum can fall because one process restarted; it does not show negative traffic. Select the intended series, calculate `rate` per series over a suitable range, and then aggregate. Check target presence and scrape health before interpreting an empty or lower result.
:::

:::warning Common pitfalls
- **Graphing a raw counter as throughput.** Use a counter rate for per-second change and label the unit clearly.
- **Applying `rate` after summing counters.** Calculate the per-series rate first so individual resets are handled.
- **Using `rate` on a gauge.** Confirm the metric type and use its current value or a suitable gauge function.
- **Aggregating away the label needed for diagnosis.** Decide whether the panel answers a fleet or instance question.
- **Assuming an empty result means zero.** Check metric spelling, labels, samples, and scrape status.
- **Using an arbitrarily tiny range.** Ensure the window can include enough scraped samples for a stable estimate.
:::

:::exam-lens Exam focus
- Distinguish instant vectors from range vectors and identify how selectors use labels.
- Explain why counters need rate or increase functions for change over time.
- Recognize reset handling and the reason to rate each series before aggregation.
- Select grouping labels that preserve the dimension needed by an operational question.
- Distinguish counter functions from gauge interpretation.
:::

## Summary

- PromQL selectors choose series by metric name and labels.
- Range selectors provide samples over time for functions such as `rate`.
- Counters accumulate events, while gauges represent values that can move either way.
- Calculate per-series rates before combining a fleet's results.
- Aggregation determines which dimensions remain visible to the operator.
