---
id: dbmlp-l-2.7b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.7]
lang: en
title: Turn monitoring results into actionable alerts
summary: Set thresholds, owners, and response steps for data profiling metrics so alerts lead to investigation rather than noise.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-alerts
    title: Data profiling alerts
    checked: '2026-12-19'
    expect: [alerts, SQL alert]
  - url: https://docs.databricks.com/aws/en/lakehouse-architecture/operational-excellence/best-practices
    title: Operational excellence best practices
    checked: '2026-12-19'
    expect: [Databricks SQL alert, monitor metrics table]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A retail forecasting team creates a data profile and SQL alert for every metric. Analysts receive frequent messages about small changes in low-volume categories, while a missing source feed goes unnoticed because no one owns the freshness metric. The team must choose a small set of operational signals, define their thresholds, and route each condition to a responder who can take action.
:::

## What you need to know

### Alerts should represent a decision

A monitoring alert is useful when it means someone should investigate or act. A metric without a threshold or response owner is a chart, not an operational alert. Start from the failure modes that matter: source table stops updating, a critical feature becomes null, the input schema changes, a latency measure crosses its service objective, or a business quality measure declines.

Data profiling alert workflows use monitor metric outputs as an input to alert conditions. The exact metric table and supported alert configuration depend on the profile type and product interface. Review the current documentation for the available metrics and alert setup rather than assuming a table name from an older monitor implementation. A custom SQL alert can query profile outputs when the built-in alert path does not express the required business condition.

Write each condition in terms of a measured value, comparison period, threshold, and action. For example, “the critical feature null rate exceeds the agreed ceiling for two complete windows; notify the feature pipeline owner and pause automated promotion.” This is clearer than “alert on bad data.” A threshold should reflect operational tolerance and historical behavior, not an arbitrary round number.

### Thresholds need noise controls

Monitoring windows affect how quickly an alert fires and how much noise it produces. A short window reacts quickly but has fewer rows and more natural variation. A long window smooths random changes but can hide a fast incident. Pick the interval based on source update frequency, event volume, and response time. Ensure late arriving data is not mistaken for a failed pipeline.

Use minimum sample counts when rates or statistical tests are involved. A high null percentage from four rows may not justify the same response as a similar percentage from millions of rows. For percentage metrics, define the denominator and behavior when no rows are present. A missing metric should not silently behave like zero. Treat missing data as a separate condition when freshness is part of the service expectation.

Avoid alerting on every feature and slice. Prefer a small number of indicators that map to decisions, then provide diagnostic tables for follow-up. If a team creates many alerts for correlated metrics, one pipeline incident can generate dozens of messages. Group or route them by owning system where possible. Review alert history and adjust thresholds after an incident or a material workload change.

### Route to an owner and preserve context

An alert should identify the table or endpoint, metric, current value, threshold, time window, and a link to the investigation query or dashboard. Route it to a team that has permission and authority to respond. A model owner may handle performance changes; a data platform owner may handle freshness or schema failures. Avoid routing every alert to one central mailbox without a triage plan.

Define what the recipient should do. A feature null spike may require checking the upstream job and recent schema changes. A quality regression may require confirming label maturity before pausing a rollout. A drift alert may require data semantics review before retraining. The alert should not automatically retrain or promote a model unless a separate workflow validates the candidate and has explicit approval gates.

Test the alert with a known condition or controlled query before relying on it. Confirm the notification reaches the right recipient, includes context, and avoids exposing sensitive payload data. Record alert ownership and escalation in the service runbook. Review whether the metric is still relevant after source, product, or model changes.

| Alert design choice | Tradeoff | Practical control |
|---|---|---|
| Short window | Faster detection, noisier measurements | Require adequate sample count and complete window |
| Long window | Smoother trend, slower response | Add a separate freshness signal for feed outages |
| Many per-feature alerts | Detailed but high message volume | Prioritize critical features and group diagnostics |
| One broad alert | Low noise but weak diagnosis | Include metric identity and investigation link |
| Automatic action | Fast response but can amplify errors | Gate with validation and a rollback path |

## How it works in practice

The monitoring owner lists the failure conditions and their responders. For each condition, they select a built-in metric or custom metric, choose a time window, set a threshold based on service expectations, and define the minimum sample volume. They confirm that the metric is present in the profile output and that its value has the expected unit and null behavior.

```sql
SELECT
  window_start,
  table_name,
  column_name,
  null_rate,
  row_count
FROM data_profile_metrics
WHERE column_name = 'customer_id'
ORDER BY window_start DESC
LIMIT 20;
```

The sample query illustrates the investigation fields, not a universal generated table schema. The owner uses the actual profile output table and column names for the configured workspace. The alert query evaluates complete windows, checks row count, and distinguishes missing output from a healthy zero value. It returns one row per actionable condition so the notification remains readable.

The team tests the alert using a development profile with a deliberately selected condition. They verify the SQL result, notification target, and response instructions. In production, the on-call engineer receives the table, metric, threshold, period, and runbook link. After an incident, the owner records whether the threshold was useful, whether the right person responded, and what change should be made.

For a drift condition, the runbook asks the analyst to validate data type, source changes, window volume, and baseline suitability. For a quality condition, it asks the model owner to confirm label completeness and compare by model version. For a feed freshness alert, it asks the platform owner to inspect source job state and ingestion lag. Each path prevents an alert from being interpreted without context.

:::predict A weekly quality alert pages the serving team every hour. The score uses labels loaded only on Mondays. Which part of the alert should change?
Evaluate quality after the expected label delivery and check that the batch is fresh. Route missing labels to the data owner. Keep a separate fast signal for failures that serving operators can correct immediately.
:::

:::warning Common pitfalls
- **Alerting without a response owner.** Route conditions to a team that can investigate.
- **Treating missing metrics as healthy zeros.** Separate absent output from a measured zero.
- **Using thresholds without considering volume.** Include window completeness and sample size.
- **Creating an alert for every column.** Alert on decisions and keep the rest for diagnostics.
- **Triggering retraining directly from drift.** Validate data and candidate quality first.
- **Failing to test notification delivery.** Exercise the full path before relying on it.
:::

:::exam-lens Exam focus
- Build an alert from a metric, threshold, window, and response action.
- Explain how volume and window size affect alert reliability.
- Distinguish missing output from a low measured value.
- Route monitoring conditions to owners with the relevant diagnostic context.
- Keep automated retraining and promotion behind separate validation gates.
:::

## Summary

- Alerts should map a measured condition to a clear decision and responder.
- Thresholds depend on volume, window size, source cadence, and business tolerance.
- Missing values and missing metric rows need explicit handling.
- A manageable alert set improves response and reduces noise.
- Test notification delivery and review alert usefulness after incidents.
