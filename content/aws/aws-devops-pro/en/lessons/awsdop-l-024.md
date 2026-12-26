---
id: awsdop-l-024
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-4-2
lang: en
title: Analyze telemetry to isolate operational issues
summary: Correlate metrics, logs, audit records, and configuration evidence to detect and investigate service problems.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain4.html
  title: DOP-C02 Domain 4 task statements
  checked: '2026-12-13'
  expect:
  - Audit, monitor, and analyze logs and metrics to detect issues.
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
  title: What is Amazon CloudWatch?
  checked: '2026-12-13'
  expect:
  - alarms that continuously monitor CloudWatch metrics
  - CloudWatch Logs Insights
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/MonitoringLogData.html
  title: Creating metrics from log events using filters
  checked: '2026-12-13'
  expect:
  - turn log data into numerical CloudWatch metrics
  - Filters do not retroactively filter data
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/WhatIsCloudWatchLogs.html
  title: What is Amazon CloudWatch Logs?
  checked: '2026-12-13'
  expect:
  - querying your logs with a powerful query language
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
A software company receives a spike in checkout failures shortly after a release. Its dashboard shows normal CPU utilization, but customers report errors and the team cannot tell whether the problem is isolated to one Region or tied to a recent API change. The operations lead needs a repeatable way to correlate metrics, logs, and audit events, then distinguish a real service regression from an incomplete telemetry signal.
:::

## What you need to know

### Start with a question, then choose evidence

Monitoring detects a condition that deserves attention; analysis explains what happened and where to act. A useful investigation starts with a specific question: did the error rate rise, which operation failed, what changed, and which deployment or account was affected? CloudWatch metrics provide time series for known measurements. Logs preserve event detail. CloudTrail records AWS API activity. AWS Config evaluates resource configuration against rules. These sources answer related but different questions and should not be treated as interchangeable.

A metric alarm evaluates a metric or expression over configured periods and compares the result with a threshold or anomaly model. A static threshold is appropriate when a clear operational boundary exists, such as a service error count that should remain below a known ceiling. Anomaly detection can model an expected range when normal behavior varies over time. Neither method proves root cause. An alarm is only as useful as its metric, period, missing-data treatment, and notification route. Review whether the metric has enough data and whether the alarm state transition reaches the intended responder.

### Logs and queries reveal event context

CloudWatch Logs Insights supports interactive searching and analysis of log data. Structured fields make queries clearer than brittle text matching. A query can filter for a time range, select relevant fields, aggregate by status or route, and sort by count. Narrow the time window to the reported incident and compare it with a known healthy period. A query result is evidence about events that were ingested; absence of a match can mean no event occurred, but it can also mean collection failed, parsing changed, or the wrong group was selected.

Metric filters can summarize matching log events into CloudWatch metrics for dashboards and alarms. They are useful for recurring counters, but their values are not a replacement for retaining the underlying event details. They only publish for events that arrive after creation, and duplicate delivery can occur. Use Logs Insights or an analytics destination when the investigation depends on dimensions or event fields that were not captured by a metric design.

### Audit and configuration evidence answer different questions

CloudTrail event history and trails help identify API activity, including who or what called an AWS API and when. A CloudTrail record does not necessarily explain application behavior. AWS Config rules evaluate supported resource configuration and can show whether a resource complies with a desired state. Inspector provides security findings from its supported assessments. These systems can contribute evidence to an operational review, but each has a different scope and data model. For example, a Config rule can indicate that a resource violates a configuration requirement, while an application log can show a failed request.

Correlate evidence using timestamps, account, Region, resource identifiers, deployment version, and request identifiers where safe. Check clock and parsing assumptions before drawing a timeline. A cross-account dashboard can expose metrics and logs from linked source accounts in a monitoring account. That reduces context switching, but access, source onboarding, and account identity still need deliberate configuration. A dashboard is a presentation layer; it does not collect missing telemetry or grant permissions by itself.

### Interpret telemetry limits before responding

A healthy CPU metric does not rule out a database bottleneck, downstream timeout, exhausted connection pool, or application defect. A rising queue can indicate producers outpacing consumers, but it must be interpreted with processing rate and age. A 5xx increase at an Application Load Balancer may reflect target failures or routing behavior. Select the metrics that match the service path and use logs or traces to examine the failing request.

Use a timeline with four points: symptom onset, relevant metric change, deployment or infrastructure change, and recovery. Compare Regions and versions only when their traffic and sampling are comparable. If a data stream has gaps, check agent status, permissions, throttling, and log delivery before concluding the workload was quiet. Preserve raw evidence according to retention rules, and record the query, time range, and dashboard state used for the incident report.

## How it works in practice

The checkout team opens a ticket with a five-minute onset window and two affected Regions. The responder first checks request count, 5xx count, and target response time for the load balancer, then compares them with deployment markers. The error metric rose only in one Region after a release. CPU and memory stayed normal, which narrows the hypothesis but does not establish cause. The responder checks target health and application logs for the same interval.

A Logs Insights query groups recent JSON events by route and status. The following is an illustrative query for fields that the application actually emits. Field names must match the log schema; a query copied without validating the schema can return empty results.

```text
fields @timestamp, requestId, route, status, release
| filter status >= 500
| stats count(*) as failures by route, release
| sort failures desc
```

The query shows that one checkout route and one release account for most failures. The responder inspects representative events, removes any sensitive values from the incident notes, and compares a successful request with a failed one. CloudTrail then shows a security group update by the deployment role near the same time. This is a lead, not proof: the team checks the change set and target reachability before attributing the failures to it.

Next, the operator opens AWS Config's timeline for the affected resource and checks whether the security group change matches the approved configuration. The team uses CloudTrail for actor and API evidence, Config for configuration history and compliance evaluation, and application logs for request behavior. An anomaly detection alarm can highlight an unusual departure from baseline, while a static threshold can alert on a known unacceptable error level. The incident route sends the alarm to the service on-call through the configured notification target.

For multi-account analysis, the operations account uses CloudWatch cross-account observability to view metrics, logs, and traces from linked source accounts. The dashboard includes account and Region labels and a link to the relevant Logs Insights query. The incident commander records the exact time range, query, deployment ID, and change event. When recovery is confirmed, the team checks that the alarm returns to normal and that telemetry continued during mitigation. The follow-up action is to improve the missing signal or control, not to add a dashboard panel without an owner.

| Evidence source | Best question it answers | What it does not establish alone |
|---|---|---|
| CloudWatch metric and alarm | When did a measured signal cross its condition? | Why the service changed |
| CloudWatch Logs Insights | Which recorded events match the incident pattern? | Whether uncollected events existed |
| AWS CloudTrail | Which identity made an AWS API call, and when? | Whether that call caused user impact |
| AWS Config | Does resource configuration match a rule or recorded state? | What an application request experienced |
| AWS X-Ray traces | Which instrumented service segment contributed latency or error? | Behavior for requests that were not traced |

:::predict After release 8.4, booking 5xx responses double while CPU stays flat; Logs Insights returns no matching records for one account. What is the next evidence check?
First verify the query time range, account and Region, log group, field names, ingestion status, and permissions for that account. Then correlate the release timestamp with request errors and dependency telemetry. Flat CPU does not rule out an application or downstream failure.
:::

```oca-lab
{
  "id": "awsdop-024-branch",
  "type": "branch",
  "title": "Telemetry triage",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A 5xx alarm rises after a release. CPU is steady, and one account’s query returns no rows. What should be checked first?",
      "choices": [
        {
          "label": "Declare the service healthy because CPU is steady.",
          "verdict": "avoid",
          "outcome": "Customer errors remain unexplained.",
          "explain": "Normal CPU utilization cannot rule out failures in dependencies or missing log collection."
        },
        {
          "label": "Verify the account, Region, log group, query window, ingestion, schema, and access, then correlate with release and dependency signals.",
          "verdict": "best",
          "outcome": "The responder can distinguish missing records from an empty result.",
          "explain": "Verify the query and ingestion path before treating an absence of log events as evidence of health.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The query now returns records and confirms errors began after release 8.4. What evidence should guide escalation?",
      "choices": [
        {
          "label": "Correlate the error records with dependency and release evidence before naming a cause.",
          "verdict": "best",
          "outcome": "Escalation follows corroborating evidence.",
          "explain": "Matching error timestamps and request identifiers to dependency metrics narrows the failing path."
        },
        {
          "label": "Page storage based only on the timing of the release.",
          "verdict": "avoid",
          "outcome": "Timing alone does not identify root cause.",
          "explain": "A coincident timing change does not identify a storage failure."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a normal CPU chart as proof of health.** Check service-level errors, latency, dependencies, and logs.
- **Assuming an empty query means no failures occurred.** Verify the log group, time range, schema, ingestion, and permissions.
- **Using CloudTrail as an application log.** Use it for AWS API activity and correlate it with application evidence.
- **Treating an alarm as root cause.** An alarm identifies a condition; use correlated evidence to explain it.
- **Comparing unlike periods or Regions.** Account for traffic, release version, and sampling before interpreting differences.
- **Building a central dashboard without access validation.** Confirm that the monitoring account is linked and authorized to see the source telemetry.
:::

:::exam-lens Exam focus
- Match CloudWatch metrics and alarms to operational thresholds or changing baselines.
- Use Logs Insights or analytics services to analyze event-level evidence.
- Distinguish CloudTrail API auditing from AWS Config compliance evaluation and application logs.
- Correlate account, Region, resource, and deployment evidence to isolate an operational issue.
:::

## Summary

- Metrics show measured trends, logs show event detail, and audit services answer identity and configuration questions.
- Alarm state identifies a condition, not its root cause.
- Logs Insights queries depend on correct group, time range, permissions, and field schema.
- CloudTrail and Config provide complementary evidence with distinct purposes.
- Cross-account views help correlate telemetry when source identity and access are configured.
- Preserve the query and timeline used so another responder can reproduce the analysis.
