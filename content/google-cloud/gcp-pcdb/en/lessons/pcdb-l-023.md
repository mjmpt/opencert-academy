---
id: pcdb-l-023
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.2
lang: en
title: Trace slow database work to its query source
summary: Use Query Insights and application context to move from aggregate latency to a testable query diagnosis.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/postgres/using-query-insights
  title: Use Query Insights to improve query performance
  checked: '2026-12-13'
  expect:
  - detect, diagnose, and prevent query performance problems
  - trace the source of a problematic query across the application stack
- url: https://docs.cloud.google.com/sql/docs/postgres/observability
  title: About database observability for Cloud SQL for PostgreSQL
  checked: '2026-12-13'
  expect:
  - Built-in, visual query plans assist you in troubleshooting issues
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
A subscription company reports that invoice pages take six seconds to load, but the Cloud SQL instance has normal average CPU and storage use. The application team recently introduced a new ORM query path. Database operations needs to isolate whether one query shape, one caller, or a wider instance condition explains the slow requests.
:::

## What you need to know

### From aggregate symptoms to query evidence

System-level metrics show how the database behaves as a whole. Query Insights adds a view of query performance and diagnostic information. It can group and trace query activity across application concepts such as model, view, controller, route, user, and host. This context helps connect a database statement with the code path and business operation that generated it. Query tagging is especially useful when the same SQL shape serves different application actions.

The first task is to narrow the investigation by time and impact. Compare the incident window with a healthy baseline. Select the affected database and inspect query latency, execution volume, and total contribution where these measurements are available. A query with high average latency but one execution may have less impact than a moderately slow query executed thousands of times. Consider both per-execution behavior and aggregate workload contribution.

### Query plans and competing explanations

A query plan describes how the database expects or chose to access and combine data. Use the visual plan to inspect whether the work matches the query's intended selectivity and data access. A plan can help identify a broad scan, expensive join, or unexpected operation, but it does not by itself prove the production cause. Compare the plan with table size, indexes, parameter values, and the exact time range. Plan details can vary with data distribution and engine behavior.

Slow queries may be a symptom of contention rather than inefficient SQL. Check whether locking, connection saturation, CPU pressure, memory pressure, or storage behavior changed at the same time. For Spanner, operation and latency breakdowns can expose whether the issue is concentrated by API method, database, or CPU category. For Cloud SQL, combine Query Insights with System Insights and engine logs. A focused query investigation should preserve the possibility that the bottleneck lies outside the database, such as a slow client or network path.

### Application attribution and privacy

Application tagging can make query groups operationally meaningful. Query Insights supports application-level monitoring and integrations with APM tooling. Cloud SQL documentation describes sqlcommenter instrumentation for supported ORMs, as well as OpenTelemetry support for making query metrics and traces available through Google Cloud Observability APIs. Use tags that are stable and useful, such as route or service operation. Avoid putting user secrets, raw credentials, or unnecessary personal data in query comments or labels. Review who can see query text and telemetry under organizational access controls.

Instrumentation changes should be treated as application changes. Test that tags arrive as expected and do not produce unbounded cardinality. A tag that includes a unique request identifier can create too many distinct groups to use in dashboards. Prefer bounded labels and a trace ID for per-request investigation in the tracing system.

### Detection and resolution are separate steps

Query Insights helps detect and diagnose query problems, while correction may require application or schema changes. A dashboard can identify a query group; a plan can support a hypothesis; a controlled test verifies whether a change helps. Apply query or index changes through the normal review and deployment process. Monitor after deployment to check both the target query and side effects on write load, storage, and other query groups.

Cloud SQL also offers recommenders for selected operational problems. Treat recommendations as evidence to review alongside workload requirements. A recommender may identify overprovisioning or resource pressure, but the team must confirm whether its proposed action fits availability, cost, and change constraints. Recommendations do not replace incident-specific diagnosis.

## How it works in practice

The invoice team filters Query Insights to the incident interval and production PostgreSQL instance. It groups by the application route tag and sees that `invoice/detail` accounts for a large increase in total query time. The query’s per-execution latency is higher than its baseline, and its volume also rose after a release. The team examines the visual plan and confirms that a new optional filter changed the access pattern. It validates the finding in staging with representative data before changing application SQL.

The operator preserves evidence in the incident record:

```text
Service operation: invoice/detail
Database: production billing
Comparison: previous weekday, same time interval
Observed: query group latency and call volume both increased
Plan review: changed access path after application release
Cross-check: instance CPU and connections did not explain the full change
Validation: candidate query tested against representative staging data
```

Use a disciplined workflow:

1. Confirm the application symptom and align its timestamp with database telemetry.
2. Select the correct instance, database, and interval in Query Insights.
3. Rank query groups by both latency and workload contribution.
4. Use application tags or traces to identify the responsible route or code path.
5. Review the query plan and engine logs, then compare instance-level signals.
6. Form a specific hypothesis, such as changed selectivity or connection contention.
7. Test a targeted change in a representative environment and monitor for regressions.

If the query group is not tagged, inspect the available query text and coordinate with the application owner to add bounded attribution. Do not infer the owning endpoint solely from a SQL string when several routes may share it. If the plan looks healthy and database time is low in the trace, investigate the client, network, or downstream service instead. A proper handoff includes what was ruled out and what remains uncertain.

### Choose the diagnostic view

| View | Best question it answers | Limitation to remember |
| --- | --- | --- |
| System Insights | Is the instance under broad resource pressure? | Aggregate signals may hide one query group |
| Query Insights | Which query activity is expensive or changed? | A ranked query is a lead, not proof of cause |
| Query plan | How is the engine executing the selected query? | A plan needs workload and data context |
| Application trace | Where does request time accumulate across services? | Requires useful instrumentation and trace coverage |
| Engine logs | Did an error, restart, or engine event occur? | Logs may not explain routine latency by themselves |

:::warning Common pitfalls
- Ranking only by average query latency. Combine per-call delay with execution volume and total contribution.
- Assuming a query plan alone proves the outage cause. Correlate with workload, logs, and application traces.
- Using unique request values as grouping tags. High-cardinality labels make dashboards harder to use.
- Ignoring connection or lock pressure because CPU is moderate. Saturation can occur in other resources.
- Changing indexes directly during an incident without validating write impact and deployment controls.
- Treating a recommender as an automatic repair. Review its assumptions against service needs.
:::

:::predict Invoice page latency reaches six seconds after an ORM release. Average instance CPU and storage remain near baseline, while one tagged query route shows a sharp rise in executions and total time. Should the team resize the instance first or trace that route? State what evidence resolves the choice.
Trace the tagged route first. Its increase in execution count and total query time aligns with the release and the affected user path, while broad instance signals remain stable. Inspect the normalized statement, plan, and caller context, then test a correction with representative data. Resize only if measurements still show a capacity constraint after the query behavior is understood.
:::

:::exam-lens Exam focus
- Use Query Insights for query-level detection and diagnosis beyond aggregate instance metrics.
- Connect query activity to application routes, code paths, or traces when instrumentation exists.
- Compare per-execution latency with volume and aggregate contribution.
- Combine plans with instance metrics, logs, and traces to test competing causes.
- Separate diagnostic evidence from the reviewed remediation process.
:::

## Summary

- Query Insights helps move from a slow database symptom to workload-level evidence.
- Application attribution connects query shapes with business operations.
- Plans provide execution clues that require context and validation.
- A high query ranking identifies a candidate, not necessarily the root cause.
- Test changes with representative data and monitor for side effects.
