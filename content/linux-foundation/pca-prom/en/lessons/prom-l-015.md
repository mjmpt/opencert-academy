---
id: prom-l-015
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-promql-rates-derivatives
lang: en
title: Read counter rates and gauge derivatives during an API incident
summary: Choose rate functions for counters and derivatives for gauges, then preserve reset behavior when aggregating.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/querying/functions/
  title: PromQL query functions
  checked: '2026-12-13'
  expect:
  - rate(v range-vector)
  - irate(v range-vector)
- url: https://prometheus.io/docs/prometheus/latest/querying/basics/
  title: PromQL querying basics
  checked: '2026-12-13'
  expect:
  - PromQL works exactly the same in each case
  - float samples with a counter or gauge flavor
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
A subscription service gets a ticket that its checkout API is returning more errors after a deployment. The on-call engineer sees a rising `http_requests_total` graph, but a rising counter alone does not show whether errors are accelerating. The team needs a per-second failure rate for an alert panel and a separate view of memory growth, which is a gauge. This lesson builds both queries and explains what their results mean during a restart.
:::

## What you need to know

### Start with the metric's behavior

Prometheus stores samples as labeled time series. A metric name plus its label set identifies one series, and each scrape adds a sample with a timestamp and value. PromQL range selectors such as `[5m]` select samples from a time interval. Functions including `rate`, `increase`, and `deriv` consume range vectors, then return instant vectors with results for each input series. A graph may evaluate that instant expression repeatedly at range-query steps.

A counter represents a cumulative total that normally increases. A process restart can reset it to zero. The conventional `_total` suffix helps identify float counters, but names are not proof of correct instrumentation. Check the producer's semantics and labels. A gauge can rise or fall, such as current queue depth, process memory, or temperature. Applying a counter function to a gauge can produce a plausible-looking but meaningless number. Conversely, a simple difference on a counter does not automatically account for resets.

### `rate` estimates a counter's per-second increase

`rate(v[window])` estimates the average increase per second across the selected range. It adjusts for decreases interpreted as counter resets and extrapolates toward the range boundaries to account for missed scrapes or imperfect alignment. That makes the result useful for alerting and for graphs of slow-moving counters. Choose a window with enough scrapes; longer windows smooth short changes. A query range too short for the scrape interval may return no result because it lacks enough samples.

`increase(v[window])` answers a different presentation question. It estimates the counter increase over the entire interval, applying the same reset adjustment and extrapolation. Conceptually it is `rate(v[window])` multiplied by the number of seconds in the range. Because extrapolation can yield fractional values, treat it as an estimate rather than a literal event ledger. Recording rules generally use per-second `rate` for consistent units.

### `irate` is a short-term view

`irate(v[window])` calculates a per-second instantaneous rate using only the final two samples in the selected range. It adjusts for counter resets between those points. Although the range selector may say five minutes, the calculation does not average every point in those five minutes. This can make a graph react quickly to traffic bursts, but it can also look spiky. The function documentation recommends `irate` for graphing volatile, fast-moving counters. A brief change can reset an alert's `for` period, so use `rate` for alerts and slow-moving counters.

### `deriv` fits a gauge trend

`deriv(gauge[window])` uses simple linear regression over float samples and returns a slope per second. A positive result means the fitted trend rises over time; a negative result means it falls. A result near zero indicates a relatively flat fitted trend. It needs at least two float samples. It does not convert an arbitrary gauge into a counter, and it is not the right way to estimate completed events from a cumulative total.

The slope describes a fitted line over the window, not a forecast or a guarantee of continued behavior. A short spike can influence the fit. Compare the result with raw gauge values and choose a window that matches the operational question. For example, `deriv(process_resident_memory_bytes[15m])` gives a bytes-per-second trend. It does not say that the process will exhaust memory at that rate, since allocation and garbage collection can be nonlinear.

### Preserve reset information before combining series

For multiple instances, calculate a rate for each original counter before summing. The order matters because a reset is detectable within each individual series. If counters are aggregated first, a reset on one instance can be hidden by increases from other instances. Use `sum(rate(counter[5m]))`, not `rate(sum(counter)[5m])`. In PromQL, the latter shape also does not provide the original per-series counter history to `rate` as intended.

The same order principle applies when using a function that aggregates over time: apply `rate` or `irate` to the counter range first, then aggregate the resulting rates. Preserve labels that help answer the incident question, such as `service` or `status`. Drop high-cardinality labels only when the query's purpose allows it. A global rate can hide the one failing region that triggered the ticket.

## How it works in practice

The API exposes `http_requests_total{service="checkout",status="500"}` as a counter, and `process_resident_memory_bytes{service="checkout"}` as a gauge. The monitoring team uses a five-minute window for its alert panel and examines per-instance behavior before rolling up. The following query estimates server errors each second for each instance:

```promql
rate(http_requests_total{service="checkout",status="500"}[5m])
```

If the graph needs one line per service and status, calculate each series rate first and then sum while retaining those two labels:

```promql
sum by (service, status) (
  rate(http_requests_total{service="checkout",status="500"}[5m])
)
```

The resulting unit is requests per second. If a counter moves from 500 to 0 after a restart and later reaches 40, rate treats the decrease as a reset rather than a negative 460 requests. The estimated increase then reflects activity after the reset and the samples around it. Inspect the raw counter and target restart time when a rate changes sharply. A reset adjustment helps interpret a valid counter; it cannot repair a counter that is incorrectly instrumented or labels that changed unexpectedly.

For an operator dashboard that wants estimated errors during the last five minutes, use:

```promql
sum by (service) (
  increase(http_requests_total{service="checkout",status="500"}[5m])
)
```

This produces an estimated count over the window, not a rate. For an exploratory graph of a highly volatile request counter, `irate(http_requests_total{service="checkout"}[5m])` reacts to the latest pair of samples. Compare it with `rate` before using it as an alert input. If the alert condition requires sustained error levels, `rate` is usually easier to reason about because its average is less sensitive to one pair of samples.

To inspect whether memory is trending upward, query the gauge directly and its derivative separately:

```promql
process_resident_memory_bytes{service="checkout"}
deriv(process_resident_memory_bytes{service="checkout"}[15m])
```

The first expression returns bytes. The second returns bytes per second as a fitted slope. A negative slope can reflect memory being released. Neither query alone proves a leak. The operator checks whether the gauge repeatedly grows across comparable workload periods, and checks container limits and restart history in their appropriate systems before deciding on an intervention.

| Need | Function and input | Interpretation | Typical use |
|---|---|---|---|
| Smooth per-second counter trend | `rate(counter[window])` | Average increase per second with reset adjustment | Alerts and slower counters |
| Rapid counter changes | `irate(counter[window])` | Per-second increase from the last two samples | Exploratory graph of volatile counters |
| Estimated increase in a period | `increase(counter[window])` | Approximate total counter increase for the window | Human-readable dashboard total |
| Gauge trend | `deriv(gauge[window])` | Linear-regression slope per second | Memory or queue trend investigation |

:::predict Checkout instance a falls from 500 server errors to 20 after a restart; instance b rises from 900 to 960, so the raw aggregate falls from 1,400 to 980. Logs show b kept serving traffic. What query distinguishes a counter reset from a real fleet-wide improvement?

The reset-aware result is per-instance `rate(http_requests_total{service="checkout",status="500"}[5m])`, followed by summing those rates. A reset on a is then interpreted within its own series instead of being hidden by b. Compare the output with the restart event before assigning cause. For memory, inspect raw gauge samples alongside `deriv`; one positive slope is a clue, not proof of a leak. The evidence supports a reset plus continuing errors on b, not a negative error burst.
:::

```oca-lab
{
  "id": "pca-prom-015-case-branch",
  "type": "branch",
  "title": "Investigate the 015 incident evidence",
  "start": "reset",
  "nodes": {
    "reset": {
      "prompt": "Instance a falls from 500 to 20 after restart; instance b rises from 900 to 960. The raw aggregate falls. Choose the next diagnostic.",
      "choices": [
        {
          "label": "Apply deriv to the summed raw counter",
          "outcome": "The result mixes counter reset behavior with a fitted slope.",
          "verdict": "avoid",
          "explain": "A derivative is for gauge trend analysis and does not restore hidden counter resets."
        },
        {
          "label": "Calculate rate for each labeled counter over [5m], then aggregate those rates",
          "next": "memory",
          "outcome": "Per-series reset-aware rates retain each instance identity.",
          "verdict": "best",
          "explain": "A counter reset must be interpreted before combining instances."
        }
      ]
    },
    "memory": {
      "prompt": "The reset-aware error rate is stable, but memory on instance a rose during a traffic burst and then fell after traffic eased. Choose the next step.",
      "choices": [
        {
          "label": "Compare raw gauge samples and deriv across comparable workload intervals",
          "outcome": "The slope is treated as evidence to investigate, not proof of a leak.",
          "verdict": "best",
          "explain": "A gauge can rise and fall; workload context and repeated behavior matter."
        },
        {
          "label": "Page for a confirmed memory leak from one positive derivative",
          "outcome": "No leak has been established from a single fitted interval.",
          "verdict": "avoid",
          "explain": "A derivative describes a window trend and does not forecast or diagnose cause."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a counter as a current value.** A cumulative total only rises with activity. Use `rate` or `increase` to describe recent activity.
- **Applying `rate` to a gauge.** A gauge may decrease by design. Use `deriv` for a fitted gauge trend, or inspect its raw values.
- **Summing counters before applying `rate`.** A reset can be obscured. Calculate per-series rates and aggregate those outputs.
- **Using `irate` for a sustained alert.** Its last-pair behavior is noisy. Prefer `rate` for alert conditions that must remain true.
- **Calling `increase` an exact event count.** Boundary extrapolation can produce a fractional estimate. Use it as a range estimate, not an audit ledger.
- **Interpreting no result as zero.** A series may be absent, stale, or missing enough samples. Check target health and labels.
:::

:::exam-lens Exam focus
- Identify counters and gauges from their semantics, not only their names.
- Choose `rate` for an average per-second counter increase and `increase` for a window total estimate.
- Explain why `irate` is responsive but can be noisy.
- Use `deriv` for the per-second linear-regression slope of a gauge.
- Apply the counter function before aggregation so resets remain detectable.
:::

## Summary

- Range selectors provide samples to rate and derivative functions.
- `rate` adjusts for counter resets and returns an average per-second increase.
- `irate` uses the last two samples and is suited to volatile counter graphs.
- `increase` estimates the counter change across a window and can be fractional.
- `deriv` fits a slope to gauge samples and does not forecast future values.
- Calculate counter rates before aggregating across instances.
