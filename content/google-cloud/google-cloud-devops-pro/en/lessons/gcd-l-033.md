---
id: gcd-l-033
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-4.3
lang: en
title: Build dashboards that answer operational questions
summary: Organize metrics, logs, alerts, and events into a dashboard that supports a specific service investigation.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/monitoring/dashboards
  title: Dashboards overview
  checked: '2026-12-13'
  expect:
  - visualize, correlate, and monitor telemetry data
  - custom dashboards let you view and analyze data from different sources
- url: https://docs.cloud.google.com/monitoring/docs/monitoring-overview
  title: Cloud Monitoring overview
  checked: '2026-12-13'
  expect:
  - Cloud Monitoring automatically collects performance metrics
  - alert is a persistent record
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
A regional online retailer has a checkout service backed by Cloud Run, Cloud SQL, and a payment API. After a release, support sees intermittent complaints, but the service dashboard shows only request counts and average latency. The on-call engineer needs one view that narrows the issue by region and revision without confusing a symptom with its cause.
:::

## What you need to know

### Start with an operational question
A dashboard is useful when it helps an operator make a decision. “Is checkout failing for users in one region after this revision?” is a better design prompt than “Which metrics can we put on a page?” The question determines the time range, filters, comparisons, and links that belong on the dashboard. A dashboard should shorten the path from an alert to a safe next action.

Cloud Monitoring offers Google Cloud managed dashboards, integration dashboards, and custom dashboards. Managed dashboards provide a curated view of a service and cannot be modified or copied as a whole. You can copy individual charts into a custom dashboard. Integration dashboards represent supported third-party software. A custom dashboard combines data and layout for your team’s own questions, and supports charts, tables, logs, alert information, and explanatory text. A team view often combines several services where no single managed dashboard can show the complete request path.

### Match a widget to a question
A time-series chart shows how a value changes. A table is better when operators need to compare resources or inspect current values. A scorecard can expose one current measurement and a threshold. A log panel is useful when an operator needs representative errors near a metric change. Text widgets can explain units, ownership, or a runbook link. Use a heatmap when distribution matters and a simple line would hide concentration. Choose the simplest widget that answers the question.

The time-range selector applies across dashboard widgets unless an individual widget defines its own time range. This behavior supports correlation: an operator can shift the whole view to the five-minute deployment window and compare request errors, database connections, and CPU. Per-widget ranges can be useful for slowly changing capacity trends, but they can also make two charts appear correlated when their windows differ. Label any deliberate difference.

### Control scope and aggregation
A chart can contain many time series. Filters restrict which resources are included. Grouping and aggregation determine whether the chart shows a fleet total, separate lines by region, or a percentile across observations. These views answer different questions. A summed request count can reveal total load, but it can hide one unhealthy region. Separate regional series expose variation, but can clutter a chart when there are many regions. A percentile latency chart answers a tail-latency question better than an average alone.

Use stable labels for drill-down, such as project, location, service, and revision. Avoid dimensions that create a line for every user or request identifier. Excessive series make charts difficult to scan and can increase metric costs when the underlying metric design creates high cardinality. A dashboard does not repair bad instrumentation. If the desired label is absent from the source metric, first decide whether adding it is worth the operational and cost impact.

### AI-assisted interpretation needs evidence
An AI assistant can summarize trends, suggest likely relationships, or help an operator formulate a query. Treat its output as a lead. Confirm the time range, resource, metric definition, and deployment events in the underlying chart or logs. A plausible narrative can still combine unrelated series or miss a telemetry gap. Do not let a generated explanation replace alert criteria, change approval, or a human check before a production action. Keep sensitive customer data out of prompts and use only approved access paths.

## How it works in practice

The checkout team chooses a custom dashboard for the incident question. In the Google Cloud console, open Monitoring, then Dashboards, and create a custom dashboard. Add a request count chart grouped by location and service revision, a latency chart showing a high percentile, a chart for Cloud SQL connections, and a log panel filtered to checkout errors. Add explanatory text with the deployment dashboard and the rollback runbook. Select a shared time range so the team can compare the same release window.

The first chart shows requests rising in both regions. The high-percentile latency chart rises only for the new revision in one region. Database connections remain steady, while matching request logs show increased upstream payment timeouts. This evidence points to a revision-specific dependency issue, not a general database shortage. The operator can route traffic away from that revision under the established change procedure, then watch the same dashboard for recovery.

Before sharing, set a sensible default time window and test the dashboard using an incident from a different day. Confirm that filters do not exclude resources created by a new deployment. Ask an engineer unfamiliar with the service to find the current error rate and the affected revision. If that takes several minutes or requires guessing at units, improve labels and descriptions. A dashboard is an operational interface, so ambiguous naming is a defect.

A useful review record includes the question answered by each widget, the source metric or log, the intended owner, and the dashboard contact. Remove panels that nobody uses or that duplicate an authoritative service view. Review the dashboard after architectural changes, such as splitting one service into two or moving a dependency across projects. A stale chart can direct responders toward a component that no longer handles the request.

## Comparison

| View | Best use | Limitation to remember |
| --- | --- | --- |
| Managed service dashboard | Quick service-specific health review | Layout is Google Cloud managed; copy useful charts for a custom view |
| Custom dashboard | Correlating multiple services and team signals | The owner must maintain filters, labels, and runbook context |
| Metrics Explorer | Exploring a metric or testing a chart idea | A temporary exploration is not automatically an operational dashboard |
| Log panel | Seeing examples of events near a metric change | Logs may be sampled, delayed, or filtered differently from metrics |

:::predict The release dashboard shows normal request volume but rising p95 latency; its single mean-latency chart is flat and the deployment event is outside the visible time range. Which dashboard correction best supports triage?
Add a percentile latency view and a deployment event timeline, then align the time range and service filters so responders can compare the change window.
:::

:::warning Common pitfalls
- Putting every available metric on one screen makes the important signal harder to find. Start from an incident decision and add only supporting evidence.
- Showing an average alone can hide a small population of very slow requests. Pair it with a percentile or distribution view when tail behavior matters.
- Comparing charts with different time windows can create a false causal story. Keep a shared range unless the exception is explicit.
- Treating a managed dashboard as editable leads to wasted time. Copy the charts needed into a custom dashboard.
- Using a dashboard as an alerting mechanism delays response. Configure an alerting policy for conditions that require notification.
- Accepting AI-generated interpretation without checking source charts can turn correlation into a false diagnosis. Verify metric definitions and event timing.
:::

:::exam-lens Exam focus
- Select a custom dashboard when the task requires correlating signals across services or data types.
- Distinguish managed service dashboards from team-maintained custom dashboards.
- Choose charts, tables, logs, and time windows based on the operational question.
- Use labels and grouping to expose affected regions or revisions while controlling clutter.
- Validate an AI-assisted explanation against observed telemetry before acting.
:::

## Summary

- Build a dashboard around a concrete operational question.
- Managed dashboards are curated; custom dashboards provide a flexible cross-service view.
- Time ranges, filters, and aggregation define what a chart actually says.
- Percentiles and per-resource grouping reveal problems that averages and totals can hide.
- AI output can guide investigation, but the underlying telemetry remains the evidence.
- Review dashboard ownership and labels as the service changes.
