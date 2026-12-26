---
id: awsdop-l-026
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-4-2
lang: en
title: Detect abnormal behavior and test telemetry evidence
summary: Combine anomaly bands, alarms, and log queries while checking whether the data supports the conclusion.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain4.html
  title: DOP-C02 Domain 4 task statements
  checked: '2026-12-13'
  expect:
  - Audit
  - monitor
  - and analyze logs and metrics to detect issues.
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Anomaly_Detection.html
  title: Using CloudWatch anomaly detection
  checked: '2026-12-13'
  expect:
  - continuously analyze metrics of systems and applications
  - determine normal baselines
  - expected range of values
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/AnalyzingLogData.html
  title: Analyzing log data with CloudWatch Logs Insights
  checked: '2026-12-13'
  expect:
  - purpose-built Logs Insights query language
  - Logs Insights QL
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
A media company sees a slow rise in image-processing latency every weekday afternoon. A fixed alarm threshold has not fired because the baseline is already higher during that period, yet the support queue shows growing delays. The operations engineer needs to identify when behavior departs from its normal pattern and verify the affected job types in logs before paging the storage team.
:::

## What you need to know

### Alarms detect conditions, not explanations

A CloudWatch alarm evaluates a metric or expression against a configured condition. A static threshold works when the service has a stable limit, such as a maximum age for a critical queue. Some workloads have predictable changes by hour, day, or season. A threshold high enough to avoid nuisance alerts during a normal peak may miss a meaningful departure from that peak. The threshold should reflect the service objective and expected behavior, not simply be raised until the alarm becomes quiet.

An anomaly detection model learns a metric's expected pattern and produces a band of expected values. The band changes as the model incorporates observed behavior. When data falls outside the band, the alarm can change state according to its configured evaluation. This is useful for signals with recurring patterns, but the model does not know whether a change is acceptable to the business. A major scheduled sale may be statistically unusual and still be healthy. Pair the model with context and a response procedure.

### Evaluate the signal before trusting the alert

Inspect the metric name, namespace, dimensions, unit, period, and statistic. A latency average may conceal a small but damaging tail. A count may rise only because request volume rose. A ratio can be more informative if its numerator and denominator share the same dimensions and time boundaries. Check missing data behavior and whether the alarm evaluates enough recent periods to balance detection speed against noise.

An alarm state is affected by the data available during evaluation. Missing measurements can mean the system emitted none, or they can indicate a broken agent, denied permission, delayed delivery, or an incorrect dimension. Confirm the collection path before treating a gap as proof that no workload activity occurred. Compare the same service, Region, release, and traffic window when investigating differences.

### Use log queries to test a hypothesis

CloudWatch Logs Insights queries search retained log events within selected groups and a time range. Start with a narrow time range around the alarm transition, then widen it if needed. Structured fields allow grouping by job type, result, release, or Region. A query can show which event categories contribute to a metric increase, but only if those fields were logged and parsed as expected.

A query returning no rows is not conclusive. Check that the selected group contains the relevant service, the time zone and interval are correct, the query field names match actual records, and the responder has permission to read the data. A query over the wrong account or Region can appear valid while excluding the failing workload. Save the query and time bounds in the incident record so another responder can reproduce the result.

### Compare detection methods

| Method | Useful when | Limitation to check |
|---|---|---|
| Static threshold alarm | A clear service limit exists | A threshold may not fit changing normal patterns |
| Anomaly detection alarm | Behavior has a meaningful learned baseline | A statistically unusual event is not automatically harmful |
| Logs Insights query | The responder needs event detail by field or category | It can only analyze retained, ingested events in selected groups |
| Metric math expression | A derived rate or ratio is more meaningful than one raw metric | Input series must be aligned and available |

## How it works in practice

The image platform tracks `ProcessingLatency` by Region and job class. The on-call engineer opens the alarm graph and compares the current metric with the anomaly detection band. The band widens during the known afternoon peak, but latency exceeds its upper edge for two job classes in one Region. The engineer checks request volume and queue age to see whether the latency increase reflects a larger workload or reduced processing capacity.

The alarm is configured to notify the image service on-call. The notification includes the metric dimensions and a dashboard link. The engineer records the first breach time, then opens the relevant log group in CloudWatch Logs Insights. An illustrative query groups structured events by job class and result:

```text
fields @timestamp, jobClass, result, release, durationMs
| filter result = "retry" or result = "failed"
| stats count(*) as events, avg(durationMs) as avgDuration by jobClass, release
| sort events desc
```

The field names must match the application's actual JSON schema. The engineer tests the query over a short interval, checks representative events, and then compares the affected release with the prior stable release. The results show retries increased in the new release, while total arrivals stayed near the expected afternoon range. This points toward processing behavior rather than a traffic surge. It is still a hypothesis, so the responder checks service dependency metrics and a sample trace before changing capacity.

The team reviews the anomaly alarm's history and the event timeline together. It confirms that the model's training window included a prior deployment incident that produced abnormal latency. If that event distorted expectations, the team evaluates the model and the metric's suitability instead of assuming the band is an objective service limit. The team may maintain a static alarm for a hard queue-age objective and an anomaly alarm for early detection. They serve different response needs.

Before closing the incident, the engineer verifies whether logs continued arriving throughout the event. A gap in one log stream prompts a check of the agent status and ingestion permissions. The team records its query, dashboard period, alarm state changes, affected Region, and release identifier. The follow-up task adds a bounded job class dimension to the latency metric and defines an owner for changes to its schema.

:::predict A weekday afternoon latency metric rises above its anomaly band, but request volume also doubled during a planned campaign and the error rate is unchanged. Should the on-call engineer page the storage team?
Not from the anomaly alone. Compare latency by workload class and release, inspect queue age and storage signals, and check the campaign context. Escalate to storage only if correlated evidence points there; the model flags deviation, not cause or business impact.
:::

:::warning Common pitfalls
- **Treating anomaly detection as a business rule.** Validate an unusual metric against service objectives and release context.
- **Raising a static threshold to silence recurring alerts.** Check whether a baseline model or a better normalized metric fits the workload.
- **Assuming the alarm explains root cause.** Use logs, traces, and audit evidence to test possible causes.
- **Reading an empty query as proof of no events.** Confirm groups, time range, schema, account, Region, and access.
- **Comparing averages without distribution context.** Check tail latency or class-specific behavior when a small group can cause impact.
- **Ignoring missing metric points.** Verify collection and delivery health before interpreting the gap.
:::

:::exam-lens Exam focus
- Distinguish a known operational threshold from a learned expected range.
- Use anomaly detection as a signal for investigation, not proof of failure.
- Analyze log fields over a relevant time window to test a telemetry hypothesis.
- Check collection gaps and metric dimensions before concluding that a workload is healthy.
:::

## Summary

- Static and anomaly alarms answer different operational questions.
- A learned baseline can flag unusual behavior without knowing business intent.
- Metric dimensions, period, statistic, and missing-data treatment affect alarm meaning.
- Logs Insights can identify event categories when the relevant fields were captured.
- Empty query results require checks of ingestion, scope, schema, and authorization.
- Preserve the alarm timeline and query so incident conclusions can be reproduced.
