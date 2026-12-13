---
id: pcdb-l-022
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.2
lang: en
title: Turn database signals into actionable alerts
summary: Design alert conditions, notification routes, and response guidance around database service impact.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/monitoring/alerts
  title: Alerting overview
  checked: '2026-12-13'
  expect:
  - Alerting policies in Cloud Monitoring detect application and infrastructure issues
  - A notification channel defines how you receive notifications
- url: https://docs.cloud.google.com/sql/docs/postgres/observability
  title: About database observability for Cloud SQL for PostgreSQL
  checked: '2026-12-13'
  expect:
  - create custom dashboards and alerts on query metrics or tags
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

A healthcare scheduling service has a database team receiving repeated alerts for harmless CPU spikes, while a connection exhaustion incident went unnoticed until users could not book appointments. The on-call lead must replace noisy thresholds with conditions tied to sustained service symptoms and route each notification to a team that can respond.

## What you need to know

### Policy, condition, and notification channel

An alerting policy defines when Monitoring should create an alert and how it should notify responders. Its condition identifies the monitored data and criteria. A notification channel determines where the notification is delivered, such as email or an incident platform. Alert documentation can add dashboard links, ownership, or a runbook pointer. These parts solve different problems: the condition detects, the channel routes, and the documentation helps the receiver act.

Cloud Monitoring can evaluate time-series metrics, individual log entries, or SQL query results over log or trace data. Metric threshold policies work well for sustained CPU, latency, disk, or connection conditions. Metric absence can detect when an expected series stops reporting. Log-based conditions are appropriate for a meaningful event such as repeated database restarts. SQL-based policies can aggregate a pattern across multiple log records. Choose the signal that expresses the failure you need to detect, rather than forcing every use case into a CPU threshold.

### Thresholds need duration and scope

A single high sample may be harmless. A retest window lets a threshold represent sustained pressure. Scope filters should identify the intended production resource and avoid accidentally combining unrelated databases. Grouping and aggregation matter: a project-wide average can conceal one overloaded instance, while an alert per ephemeral resource can create a flood. Prefer resource labels that identify the monitored resource. Google notes that metadata labels can arrive asynchronously, so sensitive policies should not rely on them as the sole selector.

Set thresholds using a service objective and known behavior. For example, a paging condition might require p99 latency above its threshold for a meaningful interval and target the checkout database. A lower-severity ticket could track a projected disk threshold with more lead time. There is no universal safe CPU percentage for every database. Capacity, workload shape, and user impact determine what warrants action. Test policies with historical data and inspect the resulting incidents before enabling broad routing.

### Missing data and notification practice

Missing metric data can mean the service stopped reporting, the resource is gone, or the telemetry pipeline has a gap. Decide whether absence should open an incident for each metric. It is often valuable for a service heartbeat and inappropriate for a metric that naturally appears only during activity. Alert closure and autoclose behavior affect incident hygiene. Configure notification channels so the primary on-call receives actionable pages and secondary audiences receive lower-severity summaries. Ensure someone owns channel maintenance when teams change.

An alert should answer: what is affected, when it began, how severe it is, and what first check to perform. Include a link to the relevant dashboard and a runbook section. Avoid putting secrets or sensitive customer details in notification text. A policy without an owner and response path is merely an alarm.

### Recommended policies and custom conditions

Cloud Monitoring integrations can provide recommended policies for services such as Cloud SQL. These are useful starting points for important signals, including failed instances and slow transactions. A prebuilt policy still needs review. Verify its resource filters, threshold, duration, notification channel, and runbook relevance in your project. Recommended values are not automatically aligned with the application’s objectives or paging boundaries.

Use custom conditions when the operational requirement needs a service-specific threshold, query tag, aggregation, or absence rule. Query Insights can expose query metrics and tags for Cloud Monitoring dashboards and alerts. This allows teams to detect a problematic workload group while keeping the alert tied to application behavior. Instrumentation and tags must be consistent; missing or changing tags can make a policy incomplete.

## How it works in practice

The scheduling team reviews six weeks of latency and connection history. Booking failures correlate with high active connections and p99 latency above its baseline for ten minutes. Short CPU spikes have not correlated with errors. They create a page for sustained connection pressure, a ticket for slow growth in disk use, and a log-based alert for a database restart event.

In Cloud Monitoring, create a policy and select the database metric and monitored resource. Filter to the production instance. Set the aggregation and evaluation duration to match the service objective. Add the primary on-call channel, then add documentation with a dashboard URL and specific first checks. For event messages, use a log-based policy with criteria narrow enough to avoid matching unrelated informational entries. The console, API, gcloud, and Terraform can all be used to configure policies; the team uses its reviewed infrastructure configuration for repeatability.

```text
Policy: Production booking database connection pressure
Resource filter: production instance only
Condition: active connections above reviewed service threshold
Retest window: sustained for 10 minutes
Notification: database primary on-call
Documentation: inspect pool saturation, rejected connections, and recent deploys
```

Before enabling paging, use a test project or a non-paging channel and inspect the policy against past incidents. Confirm that the condition fires when the incident would have required action and stays quiet during known benign spikes. Verify the channel can receive a test notification. The team then records the policy owner and review date in its operational inventory.

When a page arrives, the responder follows the documented context. They confirm the instance and time range, compare connection count with the configured limit, inspect application pool health, and check recent releases. The policy does not prove which layer caused the pressure. It identifies the point at which investigation should begin. After an incident, adjust the policy only when the evidence shows its signal or duration was wrong, and document why the adjustment is safe.

### Choose the condition type

| Need | Suitable condition | Operational use |
| --- | --- | --- |
| Sustained resource or latency threshold | Metric threshold | Page when a measured service signal stays abnormal |
| Expected time series stops reporting | Metric absence | Detect missing heartbeat or telemetry where absence is meaningful |
| Specific engine event appears | Log based | Detect restart or repeated fatal error messages |
| Aggregated pattern across records | SQL based | Detect a count or grouped pattern in logs or traces |

## Common pitfalls

- Paging on a threshold with no duration. A brief sample can create an unnecessary incident.
- Filtering only by a mutable metadata label. Asynchronous metadata can make selection inconsistent.
- Reusing a recommended threshold without checking workload history. Defaults are starting points, not service objectives.
- Sending every alert to every channel. Route by severity and response ownership.
- Leaving notification text without an action path. Add the dashboard, runbook, and first diagnostic checks.
- Treating an alert as a root-cause analysis. It detects a condition and guides investigation.

## Exam focus

- Distinguish metric, log, absence, and SQL-based policy use cases.
- Explain the roles of condition, notification channel, and alert documentation.
- Select filters and aggregation that isolate the affected database resource.
- Use duration and severity to reduce transient noise while detecting sustained impact.
- Treat recommended policies as configurable starting points.

## Summary

- Build alerts from service impact and operational objectives.
- Scope each policy to the correct resource and workload.
- Choose the data type that matches the signal being detected.
- Configure routes and documentation so responders can act quickly.
- Validate policy behavior against history and test notification delivery.
