---
id: prom-l-002
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-observability-metrics
lang: en
title: Design metrics that answer service questions
summary: Turn operational questions into meaningful metric types, dimensions, and units.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/practices/instrumentation/
  title: Prometheus instrumentation practices
  checked: '2026-12-13'
  expect:
  - The key metrics in such a system are the number of performed queries, errors, and latency.
- url: https://prometheus.io/docs/practices/naming/
  title: Prometheus metric and label naming
  checked: '2026-12-13'
  expect:
  - MUST refer to a single unit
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
A hospital scheduling vendor is preparing a release for its appointment API. The operations lead has dashboards for CPU but cannot tell whether users are waiting on slow requests, receiving errors, or facing a growing work queue. The release team asks application developers to add a small, durable set of service metrics that will remain useful during an incident.
:::

## What you need to know

### Start with the operational question

Instrumentation is most useful when it describes the behavior an operator needs to understand. For an online-serving API, begin with request volume, errors, and latency. These measurements help separate demand from failure and delay. The number of in-progress requests can add context when work is backing up. Avoid adding metrics because they are easy to expose if nobody can explain how an operator would use them.

For offline processing, track inputs, work in progress, outputs, and the most recent processing time for each important stage. A heartbeat can help show that data continues to move through a multi-stage pipeline. A batch job differs because it does not run continuously, which makes regular pull scraping difficult. The Prometheus instrumentation guidance describes pushing a small set of batch job results through a Pushgateway, while longer-running jobs can also be scraped for resource use and latency.

### Choose the measurement semantics

Request totals and completed-task totals are counters because each event adds to a cumulative count. Failed requests can have a bounded status-code label or be recorded as a separate counter if the distinction is operationally useful. The label must describe a controlled set of values. A gauge is appropriate for the number of current connections, queue depth, or in-progress requests because those values can decline as work completes.

Latency is a distribution, not just a single number. A histogram records observations into buckets and also exposes sum and count. This supports reasoning about how many requests completed within configured boundaries. A mean derived from sum divided by count can hide a slow tail. If users experience occasional long waits, choose boundaries that allow the team to evaluate meaningful latency thresholds. Do not claim precision between bucket limits that the instrumentation does not expose.

### Name and dimension metrics consistently

Metric names should identify the quantity and its unit. Prometheus naming guidance recommends base units, such as seconds and bytes, and a plural unit suffix where appropriate. A cumulative event count conventionally ends in `_total`. A name such as `schedule_api_request_duration_seconds` is more informative than `request_time`, because it identifies the component, meaning, and unit.

Labels are dimensions of a measurement. `method`, `route`, and a bounded status code can help explain behavior. Use route templates such as `/appointments/{id}` rather than raw paths that contain arbitrary identifiers. Stable dimensions allow comparison across requests while limiting unnecessary series growth. Do not mix different measured quantities under one metric name simply because they share a numeric representation.

| Service question | Metric design | Useful dimensions | Interpretation |
|---|---|---|---|
| Are requests failing? | Counter of requests, with bounded result category | route, method, result | Compare failures with total request activity |
| Are users waiting? | Histogram of request duration in seconds | route, method | Evaluate distribution against meaningful thresholds |
| Is work accumulating? | Gauge for queue depth or in-progress work | queue or stage | Read as a current value that may increase or decrease |
| Did the batch finish? | Gauge timestamp of last successful run | job name | Compare the recorded time with expected operating cadence |

## How it works in practice

The scheduling vendor asks for evidence that API latency worsened during the last deployment. Developers agree to expose a request counter, error count or result dimension, duration histogram, and in-progress gauge. They use stable route templates and omit patient identifiers entirely. This design helps operators investigate behavior without exposing sensitive data or producing a series per patient.

The team reviews names before implementing them:

```text
scheduling_http_requests_total{route="appointments",method="GET",code="200"}
scheduling_http_request_duration_seconds_bucket{route="appointments",le="0.5"}
scheduling_http_requests_in_flight{route="appointments"}
scheduling_import_last_success_timestamp_seconds{job="nightly-import"}
```

For each metric, the team documents what changes the value. A request counter increments when a request completes, matching the instrumentation guidance that completion aligns naturally with error and latency observations. The in-flight gauge increments when work begins and decrements when it ends. The histogram observes the elapsed request duration. The batch timestamp gauge updates after a successful import and uses seconds since the Unix epoch, giving the operator a value that can be compared with the current time.

Next, review whether labels are bounded. The route label contains a small set of route templates. The method label comes from a defined HTTP method set. The result category is constrained to known outcomes. The team rejects `patient_id`, full query strings, and exception text as labels. Those values may be useful for an individual investigation, but they do not belong in a metric dimension with potentially unlimited values.

Before a rollout, validate the endpoint and a small set of representative values. Check that the type declaration matches the behavior, units are consistent, and an error path still increments the correct counter. During the release, compare the same series before and after deployment. A change in request rate alone does not prove a regression. A rising duration distribution combined with stable or rising demand is stronger evidence that users may be waiting longer. If only the average is available, record that limitation and avoid drawing conclusions about the slowest requests.

For a batch import, a successful-run timestamp helps detect missed execution. It does not by itself prove that records reached every downstream stage. If the pipeline can pause between stages, instrument stage inputs, in-progress counts, outputs, and a heartbeat that passes through the full workflow. This makes the data flow observable rather than relying on one local timestamp.

When a metric is difficult to explain in one sentence, pause before exposing it. The team should write down its unit, update condition, and intended use in an alert or dashboard. This short contract catches cases where one component reports seconds and another reports milliseconds. It also gives the next on-call operator enough context to tell whether a value is a count, a duration, or a point-in-time state.

:::predict At 09:14 a batch endpoint reports 300 requests per second, 18 seconds of queue time, and 12% failures. A teammate proposes a metric named request_total_seconds with one label containing each customer ID. Which measurement design best supports capacity and reliability diagnosis while keeping the series set controlled?
Separate the questions. Count requests with a counter and label only by stable, bounded dimensions such as route and outcome. Measure current queue depth with a gauge, and represent request duration with an appropriate histogram when the instrumentation supports it. A counter answers how many events accumulated; a gauge answers the current level; a duration distribution supports percentile analysis. Customer IDs create a new series for every identity and can make storage and query costs grow without bound. Keep customer-specific investigation in access-controlled logs or traces where appropriate. Validate metric names, units, labels, and reset behavior before rollout, then compare the resulting series count and queries against the operational questions.
:::

:::warning Common pitfalls
- **Starting from available host metrics only.** Add service-level measurements that describe requests, errors, and latency.
- **Using a gauge for cumulative requests.** Use a counter when events accumulate over process lifetime.
- **Publishing a single latency average.** Preserve distribution information when tail delay matters.
- **Putting identifiers in labels.** Use stable route templates and bounded categories.
- **Naming a metric without its unit.** Use a consistent base unit and encode it in the name.
- **Assuming one batch timestamp proves end-to-end health.** Measure important stages or pass a heartbeat through the workflow.
:::

:::exam-lens Exam focus
- Map online-serving questions to request count, errors, latency, and in-progress work.
- Distinguish batch job signals from continuously scraped service measurements.
- Choose bounded labels that support diagnosis without creating unbounded series.
- Explain why unit conventions and histogram boundaries affect interpretation.
:::

## Summary

- Useful instrumentation begins with a question an operator must answer.
- Online services need measurements for activity, failure, and delay.
- Counters, gauges, histograms, and timestamps have different operational meanings.
- Stable names, base units, and bounded labels make metrics easier to query and maintain.
- Batch pipelines may need stage measurements or a heartbeat in addition to a last-success time.
