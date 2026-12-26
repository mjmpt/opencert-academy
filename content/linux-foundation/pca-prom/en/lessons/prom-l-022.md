---
id: prom-l-022
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-instrumentation-apps
lang: en
title: Instrumenting an application around its work
summary: Add metrics that explain request health and processing progress without creating unbounded series.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/practices/instrumentation/
  title: Instrumentation practices (Prometheus)
  checked: '2026-12-13'
  expect:
  - The key metrics in such a system are the number of performed queries, errors, and latency
  - The key metric of a batch job is the last time it succeeded
- url: https://prometheus.io/docs/practices/naming/
  title: Metric and label naming (Prometheus)
  checked: '2026-12-13'
  expect:
  - MUST refer to a single unit
  - SHOULD use base units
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
A payment platform has an online authorization API and a nightly settlement job. The on-call team sees more customer complaints but cannot tell whether requests are slow, failing, or waiting on a downstream processor. The settlement owner also needs a signal when a scheduled run stops succeeding. You must add metrics that describe both workloads without turning every transaction into a separate time series.
:::

## What you need to know

### Start from the service's work pattern

Instrumentation should answer operational questions about the work a service performs. An online-serving system responds to a person or another system immediately. Useful measurements include performed requests, failures, latency, and in-progress requests. Counting a request when it finishes aligns the count with its known result and makes the count, error, and duration observations consistent.

An offline processing service does not have a caller waiting for each operation. It may have several stages and batches. For each stage, useful signals include incoming work, work in progress, work sent onward, and the most recent processing time. A heartbeat that moves through the pipeline can reveal end-to-end delay. A timestamp local to one stage cannot show whether data is delayed before reaching that stage.

A batch job is different because it does not run continuously, which makes regular pull scraping difficult. The Prometheus instrumentation guidance identifies the last successful run as the key batch metric. Runtime, completion time, stage duration, and records processed can add diagnostic context. The guidance recommends pushing gauges for these job details to Pushgateway. A batch that lasts more than a few minutes can also be scraped while it runs, so operators can observe resource use and dependency latency. Frequently running batch jobs may be better modeled as continuously running offline processors.

### Choose measurements with meaning

A counter should represent a cumulative count of completed events, such as authorization attempts. A gauge should represent a value that can increase or decrease, such as requests currently being processed or the last successful job timestamp. A histogram can record latency observations so that the distribution can be analyzed across the fleet. A metric should have one clear quantity and one unit.

Metric naming conventions help users interpret these values. Use base units, such as seconds and bytes, and include a unit suffix when there is a unit. A cumulative count generally uses a `_total` suffix. A name such as `payment_authorization_duration_seconds` is more interpretable than `payment_latency_ms`; the latter uses milliseconds and hides the unit convention preferred in the Prometheus naming practices. Keep the name stable when the measurement meaning remains stable.

Labels should identify useful bounded dimensions, such as a stable operation name or outcome class. Avoid labels for transaction ID, account number, or a full URL containing resource identifiers. Each distinct label set creates another time series. This can create an uncontrolled series count and increase memory, storage, and query costs. If operators need a particular transaction, use logs or traces for that detail and metrics for aggregate patterns.

### Instrument the boundaries that explain failure

For a request that calls a payment processor, record the request at a consistent boundary. A completed-request counter can include a bounded result label. A duration histogram measures the time from entry to completion. An in-progress gauge indicates current concurrency. Separate dependency measurements can show whether time is spent waiting on the processor or doing local work.

Do not treat every application metric as a service-level objective. Metrics are measurements; an SLI is a selected indicator, such as the fraction of successful authorizations or a latency threshold. The useful indicator depends on what customers experience. Keep raw metrics detailed enough for diagnosis while defining a small number of indicators for service health and alerting.

For asynchronous work, distinguish throughput from freshness. A high count of processed records may coexist with a growing delay if incoming work grows faster. A last-seen heartbeat timestamp or age calculation can show freshness. For a batch, a successful-run timestamp indicates whether the schedule is meeting its expected cadence; it does not reveal the cause of a failure by itself. Pair it with status, duration, and stage measurements where useful.

| Workload | Useful primary signals | Collection pattern |
|---|---|---|
| Online API | Requests, errors, duration, in-progress work | Scrape application instance endpoint |
| Continuous queue processor | Items in and out, in-progress work, heartbeat age | Scrape each processor instance |
| Scheduled batch job | Last success, duration, completion status, records processed | Push job gauges; scrape long-running execution when useful |

## How it works in practice

The payment API team first writes down the questions the on-call engineer must answer: how many authorizations completed, what fraction failed, how long they took, how many are active, and whether the processor dependency is slow. The team then chooses bounded labels, including an operation template and a small outcome classification. It keeps account and transaction identifiers out of metric labels.

An illustrative metric set might be:

```text
payment_authorization_requests_total{result="approved"}
payment_authorization_duration_seconds_bucket{le="0.25"}
payment_authorization_duration_seconds_count
payment_authorization_in_progress
payment_processor_request_duration_seconds
```

The client library supplies the concrete registration and observation calls. The request counter is incremented when authorization completes. The duration is observed once per completed request. The in-progress gauge increments at entry and decrements in guaranteed cleanup logic. The dependency duration is recorded around the processor call. If the API has multiple stable operations, add a bounded `operation` label rather than a full path.

For the nightly settlement job, expose its last successful completion timestamp, duration, and processed-record count as gauges through Pushgateway. The timestamp is an epoch timestamp, not an ever-increasing counter. Operators can calculate age in a query by subtracting the timestamp from the current time. Use a stable grouping identity for the job, and ensure the job lifecycle removes or replaces stale pushed metrics according to the chosen operational design. A long settlement run can also expose a scrape endpoint during execution for resource and downstream latency metrics.

Names should describe the observed quantity and base unit. A duration is measured in seconds even if the implementation's clock returns nanoseconds. Convert at the instrumentation boundary. A count of completed authorizations uses a counter name ending in `_total`; a current queue depth or in-progress count is a gauge and should not be named like a cumulative total.

After deploying, verify that the target is present and healthy, then inspect representative samples for the expected labels and values. Compare counts against an independent request log or application counter for a limited rollout. Check that failed requests are included in the total and represented in the outcome classification. Review time series cardinality after adding labels. If the number of series grows with user or transaction volume, remove the unbounded label and move that detail to logs or traces.

For the batch signal, alerting should account for the job schedule. A missing successful-run update is meaningful only after the expected completion window has passed. A timestamp metric makes that decision possible, but the schedule and grace period belong to operational policy. Do not embed a guessed schedule into the instrumentation itself.

## Worked incident: evidence before action

The settlement run began 40 minutes ago, yet its last-success timestamp is 23 hours old. Source and destination counts both stop at 82,000 against an expected 100,000. The API dashboard, by contrast, records 2,400 requests, a 0.4 percent error ratio, and 180 ms p95 latency. These facts produce competing explanations: a batch stage may have stopped early, a transfer may have failed, or the API may be healthy while the offline path is not. Since source and destination counts match, the shortfall is upstream of transfer. The stale success marker confirms that launch did not mean completion. The operator checks stage counters and the success-marker update path before changing code. The revised instrumentation counts accepted and completed records by stable stage, observes processing duration, and updates last-success time only after full commit. It avoids per-transaction labels, which would create unbounded series and expose identifiers. The API measurements remain useful for the online path, but cannot establish settlement completion. A next responder can compare stage counts and completion time, then inspect the specific stage where progress stopped.

:::predict The API recorded 2,400 requests, a 0.4 percent error ratio, and 180 ms p95 latency. The batch success timestamp is 23 hours old; a run started 40 minutes ago, and source and destination counts both stop at 82,000 against an expected 100,000. Is this evidence enough to mark the batch successful?
No. Both counts are 18,000 short. The timestamp may describe the previous run. Check the current run's completion record and source completeness before marking the batch successful. Good API latency says nothing about batch completion.
:::

```oca-lab
{
  "id": "pca-prom-022-decision-branch",
  "type": "branch",
  "title": "Verify the batch before reporting success",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "The API recorded 2,400 requests, a 0.4 percent error ratio, and 180 ms p95 latency. The batch success timestamp is 23 hours old; a run started 40 minutes ago, and source and destination counts both stop at 82,000 against an expected 100,000. Is this evidence enough to mark the batch successful?",
      "choices": [
        {
          "label": "Compare the current run ID, completion marker and expected record count.",
          "verdict": "best",
          "outcome": "The last success belongs to yesterday.",
          "explain": "A fresh start timestamp cannot establish that the current job finished.",
          "next": "resolution"
        },
        {
          "label": "Report success because both systems show 82,000 records.",
          "verdict": "avoid",
          "outcome": "The report ignores 18,000 expected records.",
          "explain": "The same incomplete set can appear on both sides of a transfer."
        }
      ]
    },
    "resolution": {
      "prompt": "The job is still running. Which measure should change only after validation succeeds?",
      "choices": [
        {
          "label": "Update the last-success timestamp after all required records are reconciled.",
          "verdict": "best",
          "outcome": "The timestamp continues to identify a verified run.",
          "explain": "A separate progress measure can track rows processed during the active run."
        },
        {
          "label": "Update last success whenever a new batch starts.",
          "verdict": "avoid",
          "outcome": "An incomplete run appears successful.",
          "explain": "Starting and completing a batch are distinct events."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Counting requests at entry while recording errors and latency only at completion. Choose one consistent event boundary.
- Measuring only request volume. Include outcomes and latency to distinguish a busy healthy service from a failing one.
- Using a local stage timestamp to infer end-to-end pipeline freshness. Follow a heartbeat through the path when propagation delay matters.
- Treating a batch job as continuously scrapeable when it exits quickly. Publish job gauges through Pushgateway and consider pull scraping for long runs.
- Exporting customer or transaction identifiers as labels. Keep high-cardinality detail in logs or traces.
- Mixing milliseconds and seconds in one metric family. Use one base unit and encode it in the name.
:::

:::exam-lens Exam focus
- Distinguish online-serving, offline-processing, and batch workloads by how they execute.
- Select request, error, latency, in-progress, throughput, heartbeat, or last-success measurements for the operational question.
- Explain why batch job gauges are commonly pushed and when a long-running job can also be scraped.
- Recognize that a heartbeat can reveal end-to-end propagation delay better than a local timestamp.
- Apply unit and label conventions to make metrics interpretable and keep series cardinality controlled.
:::

## Summary

- Begin instrumentation design with the service's workload and operational questions.
- Online services need request volume, errors, latency, and often in-progress work.
- Pipelines need stage flow and, when freshness matters, an end-to-end heartbeat.
- Batch jobs need a last-success signal and can publish job gauges through Pushgateway.
- Use base units, clear names, and bounded labels; use logs or traces for individual events.
