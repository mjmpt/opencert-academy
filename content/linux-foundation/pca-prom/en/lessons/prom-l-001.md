---
id: prom-l-001
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-observability-metrics
lang: en
title: Read metric time series as operational evidence
summary: Interpret a metric as timestamped numeric samples identified by a name and labels.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/introduction/overview/
  title: Prometheus overview
  checked: '2026-12-13'
  expect:
  - Prometheus collects and stores its metrics as time series data
- url: https://prometheus.io/docs/concepts/metric_types/
  title: Prometheus metric types
  checked: '2026-12-13'
  expect:
  - A counter is a cumulative metric
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A regional online retailer receives a ticket that checkout became slow after a new release. The support team sees user reports but cannot tell whether request volume increased, errors rose, or response time changed. The service team needs measurements that can be compared over time and filtered by route without turning every customer into a separate series.

## What you need to know

### Samples and time series

A metric is a numeric measurement. Prometheus stores observations as samples with timestamps. A time series is the sequence of samples belonging to one metric name and one complete set of label values. The name describes the measured quantity, such as `http_requests_total`. Labels add dimensions such as `method="POST"` or `route="checkout"`. A sample can then answer a specific question: how many requests had this route and method at a particular time?

The dimensions are useful because operators can compare groups without creating a separate metric name for every route or method. A query can select one route, sum across routes, or compare methods. Labels are part of series identity, so changing one label value creates a different series. This is expected when a deployment version changes, but unstable values such as request IDs or email addresses can create a new series for every observation. That growth consumes memory and makes queries harder to operate.

### Pick a type from behavior

A counter tracks a cumulative quantity that increases, except when the process restarts and the counter resets. Request totals and completed jobs are common examples. A counter answers “how many since the process started?” A rate or increase calculation over a range can make it useful for operational questions about recent activity. Do not interpret the raw counter value as a current rate.

A gauge represents a value that may rise or fall. Queue depth, active connections, current temperature, and memory in use are gauges. A gauge answers “what is the value now?” Applying a counter-oriented rate calculation to a gauge can produce a mathematically valid but operationally misleading result. For example, a queue depth dropping from 30 to 5 is useful information, not a counter reset.

A histogram records observations in buckets and provides a sum and count. Request duration and response size are common observations. Classic histogram exposition produces a family of series, including cumulative bucket counts with an `le` label, a sum, and a count. The bucket boundaries determine which thresholds can be evaluated from those buckets. Native histograms represent a distribution in composite samples and have different storage and query behavior. For an introductory metric choice, the key distinction is that a histogram keeps distribution information rather than only one average.

### Meaning matters more than the number

Two metrics can both contain floating point numbers but answer different questions. A counter value of 8,000 may represent cumulative events. A gauge value of 8,000 may represent a current byte count. The type and name communicate how the number changes and how it should be interpreted. The unit suffix helps prevent comparisons between seconds and milliseconds or bytes and requests.

Prometheus labels are key-value pairs. They describe bounded properties that are useful for grouping, such as `method`, `status_code`, or a stable service name. They are not a place for arbitrary text. A label with thousands of possible values can multiply series count. Before adding a label, ask whether the operational question requires grouping on it and whether its value set is controlled.

| Measurement need | Suitable type | Example | Reason |
|---|---|---|---|
| Count requests served | Counter | `http_requests_total` | Accumulates events and can be analyzed over a time range |
| Show active requests now | Gauge | `http_requests_in_flight` | The value moves up and down with concurrent work |
| Understand response-time distribution | Histogram | `http_request_duration_seconds` | Observations can be grouped into buckets and counted |

## How it works in practice

The retailer instruments its checkout handler with a request counter, an in-flight gauge, and a duration histogram. The exact client library API depends on the application language, but the metric semantics should stay consistent. The following exposition fragment shows the kind of values an operator may inspect at an endpoint:

```text
# TYPE shop_http_requests_total counter
shop_http_requests_total{method="POST",route="checkout",code="200"} 812
# TYPE shop_http_requests_in_flight gauge
shop_http_requests_in_flight{route="checkout"} 7
# TYPE shop_http_request_duration_seconds histogram
shop_http_request_duration_seconds_bucket{route="checkout",le="0.25"} 604
shop_http_request_duration_seconds_bucket{route="checkout",le="1"} 770
shop_http_request_duration_seconds_bucket{route="checkout",le="+Inf"} 812
shop_http_request_duration_seconds_sum{route="checkout"} 91.4
shop_http_request_duration_seconds_count{route="checkout"} 812
```

First, compare the same series across scrape times. If the request counter rises from 812 to 900, that means more requests were observed, not that 88 requests arrived in the last second. The elapsed time between samples matters. A query using a counter-aware rate over a range can estimate recent per-second activity while accounting for resets.

Second, read the gauge as a snapshot. Seven requests currently in flight suggests concurrent work at the sampled instant. Check the service’s expected load and related saturation signals before declaring a problem. A single gauge value is not a trend, and a scrape can miss short spikes between observations.

Third, interpret histogram buckets cumulatively. The bucket with `le="0.25"` includes observations at or below that threshold. The `+Inf` bucket equals the total observation count for a classic histogram. Comparing bucket counts across a selected interval can support a latency objective, but the histogram only provides detail at its configured boundaries. If the team needs a threshold near 300 ms, it should ensure the instrumentation has a useful boundary around that threshold before relying on precise bucket-based conclusions.

Finally, check series identity. `route="checkout"` is a bounded label. A label such as `customer_id="c-8347201"` is not suitable for this service metric because each customer could create a distinct series. If customer-specific debugging is needed, use an appropriately controlled trace or log workflow instead of turning every identifier into a metric dimension.

## Common pitfalls

- **Treating a counter as a current rate.** Use a range-based counter function and include the time window in the interpretation.
- **Using a counter for a value that can decrease.** Choose a gauge for current queue depth or active connections.
- **Calling a histogram average a latency distribution.** A sum and count can yield an average, but they do not reveal tail behavior by themselves.
- **Adding unbounded labels.** Avoid request IDs, user IDs, and raw URLs with arbitrary path values.
- **Ignoring units.** Use one consistent unit and a clear suffix, then verify dashboards use that same unit.

## Exam focus

- Explain that a time series is identified by its metric name and label set.
- Select counters for cumulative events and gauges for values that can move in either direction.
- Describe what histogram buckets, sum, and count represent.
- Identify how unbounded labels affect the number of time series.

## Summary

- A metric is a numeric observation, and Prometheus stores timestamped samples.
- Metric name and label values together identify a series.
- Counters accumulate, gauges can rise or fall, and histograms preserve bucketed observations.
- Labels should encode stable, bounded dimensions that support useful comparisons.
- Read measurements with their type, unit, time range, and collection interval in mind.
