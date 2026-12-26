---
id: awsdop-l-025
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-4-1
lang: en
title: Aggregate custom metrics for fleet operations
summary: Publish useful application metrics, preserve dimensions, and stream selected signals for centralized analysis.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain4.html
  title: DOP-C02 Domain 4 task statements
  checked: '2026-12-13'
  expect:
  - Configure the collection
  - aggregation
  - and storage of logs and metrics.
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Embedded_Metric_Format.html
  title: Embedding metrics within logs
  checked: '2026-12-13'
  expect:
  - asynchronously in the form of logs written to CloudWatch Logs
  - automatically extracts the custom metrics
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch-Metric-Streams.html
  title: Use metric streams
  checked: '2026-12-13'
  expect:
  - continually stream CloudWatch metrics to a destination of your choice
  - Amazon Data Firehose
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
A national delivery company operates a checkout API in three AWS Regions and nine workload accounts. Each team emits logs, but leadership cannot compare failed dispatches across Regions without copying files and writing one-off scripts. The operations ticket asks for a common metric schema, account-aware dashboards, and a feed to the company data lake.
:::

## What you need to know

### Choose metrics that support a decision

A metric should represent a quantity an operator can act on. Request count, rejected dispatches, queue age, and completed jobs per minute are useful when paired with a time window and clear unit. Define the measurement at the point where its meaning is reliable. For example, count a dispatch as failed when the application reaches its final retry policy, rather than counting every transient network retry as a customer-visible failure.

CloudWatch accepts standard service metrics and custom metrics. Application teams can publish custom measurements directly or use the Embedded Metric Format (EMF), which places metric metadata in structured log events. CloudWatch Logs receives those events and extracts metric data asynchronously. The same event can retain fields that explain a metric point, such as route, result, and release. This is useful when a graph shows a spike and the responder needs the original event context.

### Dimensions have a cost in operational complexity

A metric's namespace separates a workload's measurements from unrelated signals. Dimensions distinguish meaningful series, such as `Region`, `Service`, or `Result`. A series for every unique request identifier is rarely useful for an alarm or fleet trend. It also creates unnecessary metric volume. Put detailed identifiers in logs, where a query can find an individual request, and keep metric dimensions to bounded categories that support grouping.

Choose a schema before deploying it. Standardize names, units, and dimension spelling across Regions. A counter named `DispatchFailures` should mean the same thing in each account. If one service publishes `region` and another uses `aws_region`, dashboards and queries need special cases. Add ownership and environment values consistently so responders can distinguish production from test signals.

### Aggregation is not raw event storage

A statistic summarizes metric samples over a period. Sum is suitable for counts when each sample represents an increment. Average is useful for many measurements, but it can hide a small set of severe outliers. Percentiles expose the distribution when the metric contains suitable raw samples. Select a period that matches the operational question. A five-minute total helps with a short incident; a daily average may smooth away the same event.

CloudWatch dashboards can display metrics from multiple accounts and Regions when cross-account observability or dashboard sharing is configured. A central view does not erase source identity or replace authorization. Keep account and Region visible in labels or queries. For longer-term analysis outside CloudWatch, a metric stream can continually deliver metrics to a destination such as Amazon Data Firehose. A stream is an export path, so validate destination permissions, format, delivery health, and downstream partitioning before relying on it.

### Pick the pipeline by the data shape

EMF is useful when the application already writes structured logs and the team wants both metric extraction and event detail. Direct metric publishing may fit a service that already has a metrics client. Metric Streams suit continuous metric export. Logs subscriptions suit routing log events to a processor. These mechanisms can coexist, but each should have an owner and a clear failure signal.

| Need | Suitable approach | Review point |
|---|---|---|
| Extract a counter from structured application events | EMF in CloudWatch Logs | Confirm valid event structure and bounded dimensions |
| Publish measurements from a metrics client | CloudWatch custom metrics | Confirm namespace, unit, period, and permissions |
| Deliver metrics continuously to another system | CloudWatch Metric Streams | Check Firehose destination and delivery status |
| Process individual log records | CloudWatch Logs subscription | Size and monitor the consumer independently |

## How it works in practice

The delivery company defines `DispatchOutcome` in a `Delivery/Checkout` namespace. Each event includes a bounded `Region`, `Service`, and `Outcome` dimension. The application does not place order IDs or customer IDs in metric dimensions. Those values remain in access-controlled logs for a specific investigation. A representative EMF event could look like this:

```json
{
  "_aws": {
    "Timestamp": 1797160800000,
    "CloudWatchMetrics": [{
      "Namespace": "Delivery/Checkout",
      "Dimensions": [["Region", "Service", "Outcome"]],
      "Metrics": [{"Name": "DispatchCount", "Unit": "Count"}]
    }]
  },
  "Region": "eu-west-1",
  "Service": "checkout",
  "Outcome": "failed",
  "DispatchCount": 1,
  "release": "2026.12.13"
}
```

The application sends the record to CloudWatch Logs using its approved log delivery path. CloudWatch extracts the metric asynchronously. The team tests the format in a nonproduction group, then verifies that the metric appears with the expected namespace, dimensions, unit, and timestamp. It also queries the original events to ensure `release` remains available for diagnosis. If the extraction is delayed or absent, the team checks the raw log event and permissions before changing the alarm.

The monitoring account uses a dashboard to compare failed dispatch counts by Region and service. It displays account labels, because identical resource names can exist in several accounts. A threshold alarm is tied to a response runbook and service owner. For seasonal traffic, the team compares the rate of failed dispatches with total dispatches instead of alerting on a fixed raw count that rises predictably during peak periods. Metric math can express the ratio when the necessary series are present and aligned.

For data science, the platform team creates a separate Metric Stream with a Firehose delivery destination. It tests a limited selection first and verifies records arrive in the expected destination format. Data lake consumers partition records using timestamp and source account metadata. The stream is monitored independently from the application alarm. A healthy application metric does not prove that the export path is delivering, and a healthy export path does not prove that the application emitted every intended event.

Before expanding the schema, the reviewer compares the proposed dimensions with existing metric series. New dimensions can multiply the number of time series. The change ticket records why each dimension is bounded and how long the exported data is retained downstream. This keeps the central dashboard useful while allowing detailed event investigations through the log store.

:::predict A new EMF event contains a unique request ID as a metric dimension, and the dashboard now shows thousands of separate series. What change should the team make?
Remove the request ID from metric dimensions and retain it as a structured log field. Keep bounded dimensions such as service, Region, and result for useful aggregation. Validate that the intended metric is extracted from new events and that request-level investigation remains possible in logs.
:::

:::warning Common pitfalls
- **Putting request identifiers into dimensions.** Keep per-request detail in logs and use bounded categories in metrics.
- **Using inconsistent names across Regions.** Publish a shared schema and test it before fleet rollout.
- **Assuming asynchronous extraction is immediate.** Validate the raw event and allow for the extraction path before diagnosing missing points.
- **Using averages for bursty failures.** Inspect sums, rates, or percentiles that match the operational question.
- **Treating a dashboard as collection.** Confirm every source is onboarded and authorized to publish or share data.
- **Assuming a metric stream is a durable event archive.** Select log storage and retention separately when event-level history is required.
:::

:::exam-lens Exam focus
- Match EMF, custom metrics, metric streams, and log subscriptions to the required signal and destination.
- Choose bounded dimensions that support useful aggregation without request-level cardinality.
- Preserve account and Region context in centralized views.
- Validate both metric extraction and downstream delivery as separate operational paths.
:::

## Summary

- Define a metric around an operational decision and use a consistent schema across accounts.
- EMF extracts custom metrics asynchronously from structured log events.
- Keep high-cardinality identifiers in logs instead of metric dimensions.
- Aggregation periods and statistics change what an operator can see.
- Cross-account dashboards require source identity and access configuration.
- Metric Streams deliver metric data continuously, while log pipelines handle event records.
