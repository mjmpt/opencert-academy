---
id: gcpnet-l-031
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-5.1
lang: en
title: Turn network logs into service metrics
summary: Use log-based counter metrics for event rates and Cloud Monitoring service metrics for component health,
  then alert on the signal that matches the incident.
origin: ai-draft
sources:
- url: https://cloud.google.com/logging/docs/logs-based-metrics/counter-metrics
  title: Configure counter metrics
  checked: '2026-12-13'
  expect:
  - count the number of log entries that match a given filter
- url: https://cloud.google.com/monitoring/api/metrics_gcp
  title: Google Cloud metrics overview
  checked: '2026-12-13'
  expect:
  - track the performance, health, and resource usage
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
A logistics company sees intermittent connection failures between regional services. Engineers have dashboards for some infrastructure metrics, but no count of the matching error events and no alert when a network component's health changes. The on-call lead needs to pair a log-derived event signal with native service metrics so the team can detect impact and investigate causes.
:::

## What you need to know

### Metrics and logs serve different jobs

Cloud Monitoring metrics are time-series measurements used to track performance, health, and resource use. A metric has a type that identifies its service domain and a path for the specific measurement. Use the metric reference to confirm the exact metric name, resource type, labels, and availability before building an alert. Names and labels are service-specific, so do not guess them from a dashboard title.

Cloud Logging stores individual log entries. A log-based counter metric counts entries that match a filter. This is useful when the event of interest is recorded in logs but no suitable native metric represents its frequency. Include a resource type in the filter when appropriate, then preview matches before creating the metric. A filter that is too broad counts unrelated events; one that is too narrow misses relevant events.

### Choose the signal that matches the question

Use a native service metric for component behavior such as utilization, health, or a supported networking event count. Use a log-based metric when you need to count a well-defined class of log entry. The two signals complement one another. A native metric can show degradation, while a counter metric can show that a particular error message or event is becoming frequent.

A counter is not a copy of every log field. It aggregates matching entries into a time series. If an investigator needs the individual record, they must query the underlying logs. Use logs for context and metrics for trend, alerting, and dashboards.

### Alert design and cardinality

An alert policy should describe an operational condition, not merely the existence of a metric. Choose a time window that avoids paging for one transient event while still meeting the response objective. Define a threshold using observed baseline behavior and document the intended responder action. Avoid sensitive information in metric filters because filters are treated as service data.

Labels can split a metric into dimensions, but excessive unique values make a signal difficult to interpret and can increase time-series cardinality. Use only stable, useful dimensions such as service or region when they are present in the source record. Do not label by request ID or another value that changes for every event.

### Monitoring networking components

Networking services expose product-specific metrics through Cloud Monitoring. Find the metric reference for the component and inspect whether it is a gauge, delta, or cumulative measurement before interpreting a graph. A gauge is a sampled value; a count or cumulative total may need a rate or alignment operation to describe activity per interval. Confirm units and labels before comparing series.

Monitoring coverage should include the transport and the workload. For hybrid connectivity, observe tunnel or attachment health and route-related behavior where metrics are available. For a service path, monitor the relevant load balancer or backend signal as well. A healthy link does not guarantee application success, and an application error count alone does not identify a failed network component.

## How it works in practice

The logistics team identifies a structured error log emitted by its network service. In the Log-based Metrics page, it creates a counter metric, selects the project or log bucket scope, and adds a filter that includes the appropriate resource type and error field. It previews results across the incident window and compares the count with known examples before saving.

The team then opens the Cloud Monitoring metric explorer and confirms the new time series appears. It adds a chart beside the service's documented native health metric. After observing normal traffic, it creates an alert for a sustained rise in the error counter, with a notification that asks the responder to inspect the matching logs and component health.

```text
resource.type="gce_instance"
jsonPayload.component="network-agent"
severity>=ERROR
```

This example is illustrative. A production filter must match the actual resource type and field names in the team's logs. Verify it by previewing entries. Do not assume a filter from one service applies to another resource type.

During a test, emit a controlled error record using an approved method. Verify the log entry, metric increment, chart interval, and alert behavior. Remove the test condition afterward. Record the metric type, filter, scope, labels, alert window, threshold rationale, and runbook action in the service's operations documentation.

Review the metric after the first real incident as well. Compare its increments with the matching raw entries and note any entries that were missed or counted unexpectedly. Update the filter through change control, then preview it again before replacing the production definition. A metric is only as useful as its event definition. Teams should include a short description that explains which event is counted and which resource population is in scope.

For network components, use the service's metric reference to identify what a series represents. A metric may report bytes, packets, state transitions, or a utilization measure. Similar names can refer to different resources or measurement types. Check the monitored resource labels before joining series across regions or projects. An alert that compares unlike resources can produce misleading thresholds even when each underlying time series is valid.

Set expectations for missing data as well as high values. A quiet metric can mean normal traffic, a stopped component, a filter that no longer matches, or a collection gap. The runbook should tell the responder which of these conditions is expected for the service and how to verify it. This prevents teams from reading a flat chart as proof of health without checking whether the component is still reporting.

| Need | Use | Validate |
| --- | --- | --- |
| See a component's reported health | Native Cloud Monitoring metric | Metric type, labels, units, and resource |
| Count matching error records | Counter-type log-based metric | Filter preview and expected matching entries |
| Investigate one failure | Cloud Logging query | Principal, resource, timestamp, and full entry |
| Notify on sustained degradation | Alert policy | Window, threshold, notification, and response steps |

:::warning Common pitfalls
- Using a dashboard as a substitute for an alert policy. A chart displays a signal but does not notify the responder.
- Counting logs with a filter that lacks a resource type. Add the type where appropriate and preview the matches.
- Assuming a metric proves the underlying cause. Open the corresponding logs and correlate the time range.
- Alerting on one isolated event without considering the response objective. Choose a deliberate alignment window and threshold.
- Inventing metric names or units. Verify them in the current metric reference for the service.
:::

:::predict During the logistics outage, the network-agent counter rises from 2 to 48 matching errors in five minutes, while the documented native component-health metric remains within its normal range. The dashboard also shows one failed user request. Which signal should page the network on-call, and what evidence should the responder check next?
Page on a sustained, baseline-tested rise in the counter if those records represent the user-impacting event, then inspect the matching log entries and correlate their timestamps with the native health metric. A single failed request is too little evidence for a new threshold. The healthy component metric weakens the hypothesis of broad component failure but does not disprove a localized or unmeasured fault. Verify the filter preview and actual log fields before treating the increase as a reliable event rate.
:::

:::exam-lens Exam focus
- Distinguish built-in service metrics from log-based metrics.
- Select a counter metric when the need is to count matching log entries.
- Use metric references to verify networking metric types, labels, and units.
- Connect dashboards and alert policies to a documented operational response.
:::

## Summary

- Metrics expose trends; logs preserve individual events and context.
- Counter log-based metrics count entries that match a filter.
- Preview filters and validate the resulting time series before alerting.
- Native metrics and log-derived counts provide complementary signals.
- Alert windows and thresholds should map to a clear responder action.
