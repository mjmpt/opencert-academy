---
id: gcd-l-036
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-4.4
lang: en
title: Diagnose missing metrics and broken monitoring views
summary: Investigate empty charts and telemetry gaps by checking time range, scope, access, metric availability,
  and ingestion.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/monitoring/charts/troubleshooting-charts
  title: Troubleshoot charts
  checked: '2026-12-13'
  expect:
  - No data is available for the selected time frame
- url: https://docs.cloud.google.com/monitoring/support/troubleshooting
  title: Troubleshoot Monitoring
  checked: '2026-12-13'
  expect:
  - project hasn’t been configured for Cloud Monitoring
  - role that lets you view monitoring data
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
A platform team receives an incident notification that a dashboard’s database connections chart is blank. The service is responding slowly, but the chart has no recent points and the alert did not fire. Engineers initially assume the database stopped publishing metrics. The team must determine whether the issue is the workload, the query, permissions, project scope, or the telemetry pipeline.
:::

## What you need to know

### “No data” is a diagnostic result
An empty chart does not have one universal cause. The selected time range might precede collection or exclude the incident. A filter may select the wrong project, resource type, region, or label. The metric might be inactive, newly created, sampled less frequently than the chart window, or unavailable to the viewer. The project may not be configured for Monitoring, or the user may lack permission to see its data. A query can also be syntactically valid but select no matching series.

First establish whether the missing signal is local to one dashboard widget or widespread. Open the metric in Metrics Explorer with a broad time range and a simple filter. Compare a known active resource. If the metric appears in Explorer but not in the dashboard, inspect widget filters, dashboard variables, and per-widget time range. If no chart can retrieve it, continue checking project scope, metric type, collection, and access.

### Validate scope and access
Cloud Monitoring uses a metrics scope to determine which projects’ time series are visible together. Confirm the selected project and whether the monitored project is included in the relevant scope. A dashboard can be stored in one project while displaying data from another project in the metrics scope. Permissions also affect visibility. Ask an administrator to verify the viewer’s Monitoring permissions rather than granting broad access as a troubleshooting shortcut.

Check that the metric name and monitored resource type match the documentation and the intended service. Labels are often case-sensitive or constrained to documented values. A query copied from another environment may refer to a different project, location, or resource label. Inspect the raw filter and remove one restriction at a time. If data appears after removing a label, identify which value is wrong before changing production instrumentation.

### Check collection and ingestion path
If the metric is custom or agent-based, determine whether the producer is still running and authorized to write. Check agent health, application instrumentation, service account permissions, and recent deployment changes. For a Google Cloud service metric, compare with the service’s own resource view and verify that the resource still exists in the expected project and location. Review Monitoring API errors or metric write errors where applicable. A metric can be absent because no matching event occurred, which differs from rejected writes or a broken collector.

Metric cardinality and ingestion errors can create operational symptoms beyond an empty chart. A recent label change may generate many new time series or cause write failures. Use the Metrics Management page to examine usage and metric-write or cardinality problems when relevant. Avoid blindly broadening labels or creating duplicate custom metrics before confirming the existing signal and its intended dimensions.

## How it works in practice

The operator records the dashboard name, blank widget, selected time range, project, and metric selector. They open Metrics Explorer in the same project and query the database connection metric over a longer interval. Data appears for the database in project `prod-data`, but not when the dashboard’s project filter is applied. The dashboard is stored in `ops-observability`, and its metrics scope includes `prod-data`; the widget contains an outdated project label from a previous environment.

The operator removes only that project label, confirms the correct time series appears, then sets the filter to the current project identifier. They compare the series with the Cloud SQL instance’s resource labels and test a second instance. The chart returns data in Explorer, so the collection path is working. They update the custom dashboard, preserve the common time range, and confirm the alert condition uses the same intended resource scope. They do not broaden IAM because the test account already has read access to the data.

If Explorer also returned no data, the next sequence would be to check a wider time window, clear filters, verify project and metrics scope, inspect the metric type and resource labels, then investigate collection. For a custom metric, inspect the producer and writer identity. For agent-based data, check whether the agent process and configuration changed. For a built-in service metric, verify that the resource is active and look for service-specific collection delays. Escalate only with the metric name, project, resource labels, time window, query, and relevant errors collected.

Once restored, test the alert independently. A dashboard chart is a visualization, while an alert policy evaluates its own condition and filters. A corrected chart does not prove that the alert is fixed. Confirm the policy selects the intended series, the threshold and retest window make sense, and the notification channel is active. If the alert is meant to detect a missing metric, configure an appropriate absence condition and test its behavior without disrupting production collection.

## Comparison

| Observation | First diagnostic area | Evidence to collect |
| --- | --- | --- |
| One widget is blank, Explorer has data | Dashboard query and widget settings | Filters, per-widget range, labels |
| All views are blank for one user | IAM permissions or selected project | Principal, project, access result |
| One project is missing in a multi-project view | Metrics scope membership | Scope configuration and project ID |
| Custom metric is missing everywhere | Producer, writer identity, ingestion | Agent status, API errors, deployment changes |
| Data appears only over a wider window | Sampling, delay, or chosen time range | Collection interval and timestamps |

:::predict A Monitoring chart is blank for the last hour; the selected project is correct, the metric has recent samples in another chart, and the dashboard filter names a retired service label. What should you test?
Correct the service label and validate the chart’s resource and time filters against a known recent sample before changing instrumentation or permissions.
:::

:::warning Common pitfalls
- Concluding that a service stopped emitting because one chart is empty ignores filters and time range. Reproduce the query in Metrics Explorer.
- Switching projects at random can conceal a scope error. Record where the dashboard lives and which project owns the time series.
- Granting broad IAM roles to solve a view problem can create unnecessary access. Confirm the principal and required Monitoring permission first.
- Deleting and recreating a metric may destroy useful history or create duplicate series. Diagnose the existing writer and labels before replacement.
- Assuming dashboards and alert policies share an identical query can leave an alert broken after a chart fix. Check each policy’s condition independently.
- Treating no events as a collection failure can trigger unnecessary remediation. Check expected activity and metric sampling cadence.
:::

:::exam-lens Exam focus
- Separate query, time range, project scope, permission, and collection causes of missing data.
- Use Metrics Explorer to test a dashboard query independently.
- Validate metric names, resource types, labels, and metrics-scope membership.
- Inspect custom metric producers and write errors when built-in signals are not involved.
- Verify alert policies separately from dashboard widgets after remediation.
:::

## Summary

- An empty chart is a symptom with several possible causes.
- Start with a broad query and verify time range, project, resource, and labels.
- Check access and metrics scope before changing instrumentation.
- Investigate writers, agents, and ingestion errors for missing custom telemetry.
- Revalidate alerts separately after fixing a dashboard.
