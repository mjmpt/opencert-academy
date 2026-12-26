---
id: gcd-l-034
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-4.3
lang: en
title: Design metric alerts that lead to action
summary: Set metric alert conditions and notifications around user impact, data quality, and an actionable response.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/monitoring/alerts
  title: Alerting overview
  checked: '2026-12-13'
  expect:
  - When the monitored data meets the conditions that you specify
  - notification channel defines how you receive notifications
- url: https://docs.cloud.google.com/monitoring/alerts/using-alerting-ui
  title: Create metric-threshold alerting policies
  checked: '2026-12-13'
  expect:
  - Metric-threshold alerting policies in Cloud Monitoring send notifications
  - for at least five minutes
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
A subscription platform’s checkout team receives repeated pages for brief CPU spikes on application instances. Most spikes resolve without customer impact, while a sustained increase in failed payments is sometimes discovered from customer reports. The team must replace noisy host-only alerts with policies that identify service impact, reach the right responders, and provide context for diagnosis.
:::

## What you need to know

### A policy has a condition and a response path
A Cloud Monitoring alerting policy describes conditions that require a response and how to notify people. A metric condition selects time series, applies filters and aggregation, then compares values with a static or dynamic threshold. A policy can include multiple conditions. Notification channels specify delivery destinations, while policy documentation can include context and links shown with an alert. The alert itself is a persistent record that helps responders inspect the evaluated signal and its history.

A threshold is only meaningful with its measurement window and aggregation. A five-minute sustained breach filters short spikes differently from an instantaneous breach. A high-percentile latency threshold targets slow user requests, while a request failure ratio relates failures to total traffic. For a ratio, confirm that numerator and denominator use compatible scope and alignment. A raw error count may rise simply because traffic increased; a ratio better represents the fraction of traffic affected. A ratio can also behave poorly at very low traffic, so consider minimum-volume handling in the design.

### Choose signal and trigger deliberately
Alert on symptoms that need a human response, such as an high failure ratio or exhausted capacity with imminent user impact. A CPU threshold may be useful for capacity management, but does not always mean users are affected. Pair symptoms with a diagnostic dashboard rather than paging on every supporting metric. Use a retest window to reject transient noise, but make sure it does not postpone action beyond the service’s recovery budget.

Metric-threshold policies are not the only alert type. Log-based policies notify when matching entries occur. Metric absence policies detect missing telemetry, and forecast policies identify a predicted threshold crossing. These solve distinct problems. A healthy metric value does not prove that the collector is still reporting. Conversely, an absence alert should allow for expected quiet periods or collection delays.

### Notifications need ownership and context
A notification channel answers where an alert is delivered, not whether the policy is useful. Route high urgency alerts to an actively staffed channel and lower urgency notices to an appropriate queue. Keep channel ownership current and test delivery after configuration changes. Policy documentation should state the service, impact, dashboard, runbook, and first safe checks. Avoid embedding secrets or customer data. A message without an owner or next step tends to be ignored.

Monitoring evaluates policies continuously after they are enabled. A snooze can temporarily suppress notifications for a known maintenance window; it is not a substitute for removing obsolete policies or documenting a planned change. When an alert resolves, the record remains useful for incident review. Check whether notification-on-closure suits the team’s workflow and avoid creating duplicate policies for the same signal.

## How it works in practice

The checkout team identifies a user-facing signal: the ratio of failed payment requests to all payment requests. It uses a stable service and location filter, aligns the numerator and denominator to the same period, and tests the query in Metrics Explorer. The team checks several ordinary days and one known incident to understand normal variation. They then create a metric-threshold policy, choose a threshold based on the service objective, and configure a retest window long enough to ignore brief noise but short enough for response.

In the console, open Monitoring, select Alerting, choose Create policy, and select the metric or query. Configure filters, grouping, and the condition. Add the on-call notification channel and a descriptive policy name. Include links to the checkout dashboard and response runbook in the documentation. Preview the policy against available data, save it, and verify that the intended channel is selected. A policy with a correct threshold and no working route is not operationally complete.

Suppose failed payments rise during a regional dependency incident. The policy opens an alert after the configured condition is met. The notification identifies the policy and links back to the alert. The responder checks the dashboard, validates the time interval, and compares the application signal with payment dependency errors. If the metric is missing rather than low, the responder checks telemetry and the collection path before concluding that the service is healthy. This is why signal and missing-data behavior must be considered separately.

After the first week, review alert history. Count repeated openings that produced no action, late detections, and alerts that lacked enough context. For each noisy policy, test whether the signal is mis-scoped, the aggregation hides key dimensions, or the threshold is too sensitive. For a missed incident, check whether the metric existed, whether the filter excluded a new revision, and whether the policy routed to a monitored channel. Change one design element at a time and document the reason so later operators can understand it.

## Comparison

| Policy signal | Detects | Typical response |
| --- | --- | --- |
| Metric threshold | A measured value crosses a configured condition | Investigate service health or capacity |
| Log based | A matching log entry or pattern occurs | Inspect the event and related logs |
| Metric absence | Expected time series stops reporting | Check service, agent, or telemetry pipeline |
| Forecasted value | A metric is predicted to cross a threshold | Plan capacity or intervene before impact |

```oca-lab
{
  "id": "gcd-034-alert-action",
  "title": "latency alert review",
  "type": "branch",
  "start": "node-1",
  "nodes": {
    "node-1": {
      "prompt": "The alert fires on a 20-second CPU spike while latency and errors remain within objectives. Select the most useful policy review.",
      "choices": [
        {
          "label": "Check whether CPU alone has a defined response, then use a sustained condition tied to capacity risk or user impact.",
          "verdict": "best",
          "outcome": "The page now corresponds to a documented response.",
          "explain": "A signal should trigger a documented action and duration. Removing delivery hides future actionable incidents.",
          "next": "node-2"
        },
        {
          "label": "Remove all notification channels so the on-call stops receiving pages.",
          "verdict": "avoid",
          "outcome": "A prolonged outage could go unreported.",
          "explain": "Removing notification delivery hides a sustained incident instead of improving its signal."
        }
      ]
    },
    "node-2": {
      "prompt": "After tuning, p95 latency breaches its objective for seven minutes and error rate rises in the same service. What response path fits?",
      "choices": [
        {
          "label": "Keep the alert informational because CPU returned to normal.",
          "verdict": "avoid",
          "outcome": "Users still experience failures without an active response.",
          "explain": "CPU recovery does not clear a continuing breach of the service target."
        },
        {
          "label": "Route the sustained user-impact alert to the owning on-call with the service runbook attached.",
          "verdict": "best",
          "outcome": "The owner receives the latency and error evidence.",
          "explain": "The measured latency and errors establish sustained user impact even after CPU recovers; route to the owner who can act."
        }
      ]
    }
  }
}
```

:::predict An alert fires on a brief CPU spike, but user latency and error rate remain within their service objectives; the condition has no sustained duration and pages the on-call every time. What should the owner change?
Tie the condition to a user-relevant symptom or documented capacity action, set an appropriate duration, and route it to a notification channel with a clear response.
:::

:::warning Common pitfalls
- Paging on CPU alone can create noise without user impact. Use it as diagnostic or capacity evidence unless it directly represents a response need.
- Setting a threshold without reviewing historical data guesses at normal behavior. Test the condition across normal and incident periods.
- Filtering only by an old revision can silently miss a newly deployed revision. Review filters during release changes.
- Forgetting notification channels creates an alert that nobody sees. Validate both the policy condition and delivery route.
- Treating a metric’s absence as a good value misses collection failures. Use a suitable absence condition where reporting is expected.
- Creating multiple near-identical policies fragments ownership and duplicates pages. Consolidate only after checking whether conditions and responders truly match.
:::

:::exam-lens Exam focus
- Identify the metric, aggregation, threshold, and retest window that match the operational risk.
- Choose between metric threshold, log based, absence, and forecast conditions.
- Route notifications to the responsible group and provide actionable documentation.
- Distinguish a supporting metric from a user-impact signal.
- Evaluate alert history to reduce noise without hiding real failures.
:::

## Summary

- An alerting policy evaluates a condition and routes notifications through configured channels.
- Signal choice, filters, aggregation, and time window determine what an alert means.
- A useful page represents an action someone must take.
- Missing telemetry requires separate treatment from a healthy metric value.
- Test delivery and review alert history after deployment.
