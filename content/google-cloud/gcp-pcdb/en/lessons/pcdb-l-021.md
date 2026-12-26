---
id: pcdb-l-021
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.2
lang: en
title: Build a database monitoring baseline
summary: Correlate database resource signals with workload and application behavior before setting response thresholds.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/postgres/observability
  title: About database observability for Cloud SQL for PostgreSQL
  checked: '2026-12-13'
  expect:
  - throughput, latency, and cost
  - custom dashboards
- url: https://docs.cloud.google.com/spanner/docs/monitoring-console
  title: Monitor instances with system insights
  checked: '2026-12-13'
  expect:
  - 50th and 99th percentile latencies
  - CPU utilization by operation type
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
A regional online retailer receives a ticket that checkout responses became slow after a catalog release. The database team has CPU charts, but no shared baseline for latency, throughput, connections, or query behavior. The team needs a monitoring view that separates a database capacity problem from an application regression and gives the on-call engineer enough context to act.
:::

## What you need to know

### Observe workload outcomes and causes

Monitoring starts with a question: what user-visible behavior should remain healthy? For a transaction database, that may include request latency, successful throughput, error rate, and saturation signals such as CPU, memory, storage, or active connections. No single metric proves a cause. A CPU increase can reflect useful work, inefficient queries, background maintenance, or a traffic spike. A latency increase with stable CPU may point toward locks, network delay, a downstream dependency, or a small number of expensive statements.

Cloud SQL observability surfaces throughput, latency, and cost signals and supports comparison with historical trends. System Insights gives instance-level signals. Query Insights adds query-level diagnostics, visual plans, and application context. Spanner System Insights can group CPU by operation type and show request latency at the 50th and 99th percentiles. These views answer different questions. Instance-level charts show whether the service is pressured. Query or operation views help locate the workload contributing to that pressure.

### Compare distributions, not just averages

An average can hide a poor experience for a minority of requests. The median, or 50th percentile, describes the center of the observed distribution. The 99th percentile describes a slower tail. When the median remains steady but the tail rises, investigate uneven data access, lock waits, noisy neighbors, or a subset of expensive query shapes. When both rise together, a broad capacity or workload change is more likely. These are diagnostic clues, not automatic conclusions.

Rates and counts also need context. Requests per second can rise while total work per request falls, or a batch operation can issue fewer requests that each scan many rows. Compare bytes, rows, transactions, and query shapes when the service exposes them. For Bigtable, rows read and rows written can explain throughput better than request counts because one request may access many rows. For relational services, connection count and query latency help distinguish a connection storm from slow SQL.

### Establish a useful baseline

Collect the same signals before and after a release. Keep dashboard filters consistent for project, instance, database, region, and time range. Mark deployments and scheduled jobs so a chart spike can be aligned with a change. Use a time window long enough to show normal daily and weekly variation, then zoom into the incident period. A dashboard should help an operator move from symptom to evidence, not provide a wall of unrelated graphs.

Set thresholds from service behavior and operational objectives. A threshold copied from a sample policy may be unsuitable for a smaller or burstier workload. Decide which level requires a page, which creates a ticket, and which belongs in a capacity review. A condition should include an evaluation window so a momentary spike does not page the team when the service objective concerns sustained degradation. Use missing-data behavior intentionally because gaps can represent service trouble or a monitoring pipeline issue.

### Understand telemetry limits

Metrics arrive with sampling and visibility delays. A fresh chart point may not appear immediately after the event. Some database metrics also have service-specific collection intervals. Logs add event details, while metrics show trends. Traces can connect a slow request to application operations. Keep timestamps and time zones aligned when comparing these sources. Avoid claiming causality from temporal overlap alone: a deployment and a latency increase may share a time without the deployment being the root cause.

Monitoring itself can fail under resource pressure. Cloud SQL documentation describes metric gaps associated with high CPU, memory pressure, connection limits, monitoring-agent health, and network disruption. A blank chart is therefore not proof that the database is idle or healthy. Check logs and neighboring resource signals, and compare the affected window with application telemetry.

## How it works in practice

The retailer records a normal weekday and a known campaign peak. During the incident, checkout p99 latency rises while median latency stays nearly flat. CPU is moderate, active connections climb, and Query Insights shows a new query shape associated with the catalog endpoint. The team does not immediately resize the instance. It first compares the query plan and connection behavior with the baseline.

Build a dashboard with separate rows for outcomes, saturation, and workload attribution. In Cloud Monitoring, choose the correct monitored resource and metric, then filter to the production instance. For a Spanner instance, the System Insights page can show latency percentiles and CPU by operation type. In Cloud SQL, use System Insights for resource trends and Query Insights for query diagnostics. A written investigation should note the time range and filters so another operator can reproduce it.

```text
Incident window: 14:05 to 14:25 UTC
Checkout p99: elevated from baseline
Checkout median: near baseline
Database CPU: below prior campaign peak
Active connections: rising after release
Query Insights: new catalog query shape, high total latency
Next check: compare plan and connection-pool behavior
```

Use the following sequence during triage:

1. Confirm the affected service, project, instance, database, and region.
2. Select a time range that includes a healthy interval and the incident.
3. Compare latency percentiles, errors, throughput, and resource utilization.
4. Break down the workload by query, API method, operation type, table, or application tag where supported.
5. Correlate the change with releases, batch jobs, maintenance, and traffic.
6. Form a testable hypothesis and validate it with logs, plans, traces, or a controlled rollback.

If the p99 rise disappears when the new query is routed away, the query is a stronger candidate cause. If the connection count alone tracks latency, inspect pool configuration and client retry behavior. If CPU is high across many operations, capacity may be constrained, but verify query efficiency before adding resources. Record both the evidence and the remaining uncertainty in the incident handoff.

### Compare observation layers

| Layer | What it shows | Useful next step |
| --- | --- | --- |
| Service metrics | Aggregate latency, errors, throughput, and saturation | Scope the affected resource and interval |
| Query or operation insights | Workload groups, query shapes, operation categories, plans | Identify the contributor to the aggregate symptom |
| Logs | Engine events, errors, restarts, and connection failures | Confirm a specific event or failure mode |
| Application traces | Request path and time spent across components | Separate database time from upstream or downstream delay |

:::warning Common pitfalls
- Treating average latency as the complete user experience. Inspect a tail percentile when slow requests are the complaint.
- Adding CPU alerts without examining workload context. A brief planned batch can be noisy without harming service.
- Comparing different filters or time zones. Keep project, resource, and time boundaries explicit.
- Assuming missing metric points mean zero usage. Check logs, agent health, resource pressure, and network delivery.
- Resizing before checking query shape and connection behavior. More capacity can mask an avoidable regression.
- Treating a simultaneous deployment as proof of causation. Validate with plans, traces, or controlled change evidence.
:::

:::predict Checkout p99 latency doubled after a catalog release. CPU rose from 38% to 44%, successful transaction throughput stayed level, and the same query fingerprint now accounts for a larger share of total database time. Which evidence should the on-call engineer inspect first, and why?
Inspect the query fingerprint and its application context over the incident window, then compare its plan and call volume with the healthy baseline. The small CPU change does not establish a capacity shortage. A changed query path can increase database work while aggregate utilization remains moderate. Correlate the query evidence with checkout latency and the release boundary before considering instance resizing.
:::

:::exam-lens Exam focus
- Select signals that measure both user impact and resource pressure.
- Use percentiles and workload breakdowns to investigate tail latency.
- Distinguish instance-level observability from query-level diagnostics.
- Correlate metrics with logs, application traces, and change events.
- Treat telemetry gaps as an investigation problem rather than a healthy reading.
:::

## Summary

- Build dashboards around user outcomes, saturation, and workload attribution.
- Compare percentiles and historical baselines before drawing conclusions.
- Cloud SQL System Insights and Query Insights serve complementary roles.
- Spanner exposes latency and CPU breakdowns that help locate workload contributors.
- Validate hypotheses with logs, plans, traces, and controlled changes.
- Document filters, time ranges, and remaining uncertainty for handoffs.
