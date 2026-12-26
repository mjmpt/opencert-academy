---
id: dbmlp-l-2.5
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.5]
lang: en
title: Select a Lakehouse Monitoring profile for the table
summary: Match snapshot, time-series, and inference profiles to the data and monitoring questions a team needs to answer.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/sap/en/create-lakehouse-monitor
    title: Create a monitor using the Databricks UI
    checked: '2026-12-19'
    expect: ["Time series profile", "Inference profile", "Snapshot profile"]
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
    title: Data profiling metric tables
    checked: '2026-12-19'
    expect: ["profile metrics table", "drift metrics table"]
  - url: https://docs.databricks.com/aws/en/lakehouse-architecture/deployment-guide/observability
    title: Design observability strategy
    checked: '2026-12-19'
    expect: ["Inference tables", "Endpoint health"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A utilities provider runs a demand-forecasting model and a real-time outage classifier. Its analytics team wants to monitor data quality, compare daily customer demand, measure classifier behavior after outcomes are labeled, and check if serving requests are slowing down. The team initially tries to create one monitor on a generic table, but it does not have the timestamp, prediction, or model identifiers required for every analysis. The ML operator must choose the appropriate profile for each table and keep endpoint health separate from statistical model monitoring.
:::

## What you need to know

### Snapshot profiles describe a table at a point in time

A snapshot profile is appropriate for a Delta table or view when the question concerns the table's overall profile. It can help identify changes in row counts, null percentages, numeric summaries, or categorical distributions between the current snapshot and a comparison baseline. Use it for a point-in-time table whose records do not need to be grouped into a sequence of time windows for the monitoring question.

Snapshot monitoring is useful for data quality and distribution checks on a current table. It does not by itself answer how a metric changes each day or whether an individual model version's predictions degrade over time. Those questions require a profile and columns that preserve the relevant time and model context.

### Time-series profiles need a usable timestamp

A time-series profile monitors values over time. The table must contain a timestamp column, and the monitor uses time granularities to partition the data into windows. The timestamp needs to represent the time the observation should be analyzed. If a batch arrives late, choose whether the monitoring window should follow event time, processing time, or another documented definition.

Time windows allow an operator to compare recent periods with a baseline or successive periods. Window sizes should fit the data cadence. A daily demand table with one row per day can support daily or weekly analysis. If the timestamp is missing or malformed, the monitor cannot provide useful time-oriented results. Validate the timestamp type and coverage before creating the monitor.

### Inference profiles connect predictions to labels

An inference profile is intended for a table containing prediction outputs from a classification or regression model. The table should have a timestamp, model identifier, model inputs or features, and a prediction column. A ground-truth label can be included when it becomes available. The model identifier allows analysis to distinguish predictions produced by different model versions.

When outcomes arrive later, the inference table can initially support prediction and feature distribution monitoring. Once labels are joined or recorded, it can support model performance analysis over time. Do not treat predicted values as if they were actual labels. Define how late labels join to the original prediction record and whether an observation may be revised after initial evaluation.

The monitor's profile type determines required configuration. For time series, select a timestamp and granularities. For inference, also provide the problem type, prediction column, model ID, and optionally the label column. Use the actual columns in the monitored table. Incorrect configuration can create results that are empty or semantically wrong even if the monitor job itself completes successfully.

### Understand monitor outputs and ownership

Lakehouse Monitoring creates metric tables that can be queried in Databricks SQL or a notebook. Profile metrics describe the monitored data. Drift metrics compare a current window against a comparison window or baseline, depending on the monitor configuration. Custom metrics can add a business-specific measure. Slicing expressions allow analysis at chosen feature values or segments, but each additional slice can increase the volume of results.

The output tables live in a Unity Catalog schema and have an owner. Teams should explicitly grant the read access needed by data scientists and stakeholders. A dashboard or alert can use these tables, but those downstream objects are separate from the monitor. Assign owners for monitor refresh, dashboard interpretation, alert response, and metric-table access.

Monitor refresh cadence should match the question. A nightly batch model may need daily refresh after the input data lands. A real-time model may write inference data continuously, but monitoring metrics may still be computed in batches. The endpoint's live latency and error rate should be monitored through serving observability, rather than inferred from a table profile that refreshes later.

| Profile | Appropriate table | Key configuration | Typical question |
|---|---|---|---|
| Snapshot | Current Delta table or view | Baseline or comparison configuration | Has the current table distribution or completeness changed? |
| Time series | Observations with a timestamp | Timestamp column and time granularities | How does this metric differ across time windows? |
| Inference | Prediction records from model scoring | Timestamp, model ID, prediction, problem type, optional label | How do inputs and model quality change for a deployed model? |
| Endpoint health monitoring | Serving endpoint telemetry | Endpoint and infrastructure metrics | Are requests slow, failing, or arriving at an unusual rate? |

## How it works in practice

The forecasting table has a `forecast_date` and measured demand. The team creates a time-series profile, selects `forecast_date` as the timestamp, and chooses time granularities that match the model's daily output and reporting cycle. The outage classifier writes an inference table with request time, model ID, features, predicted probability, and an incident label joined later from operations. It receives an inference profile with the correct prediction and label columns.

The team inspects the profile and drift metric tables after the first refresh. It checks row counts, time coverage, model IDs, and whether the label column is populated for the expected historical window. It creates a slice for a business-relevant service region only after verifying that the slice values are complete and governed. Stakeholders query the metrics tables through a dashboard, while endpoint health remains in the serving metrics view.

```sql
SELECT
  window.start AS window_start,
  column_name,
  avg,
  percent_null
FROM main.monitoring.outage_profile_metrics
WHERE column_name IN ('predicted_probability', 'temperature')
ORDER BY window_start DESC;
```

This example shows the type of query a team might use after confirming the generated metric table schema. The actual table names and columns depend on the monitor configuration and profile. The operator validates them in the monitor output before creating a production dashboard. A dashboard query should handle missing or delayed windows explicitly instead of displaying a stale value as current.

For deployment health, operations separately watches endpoint availability, request rate, latency, and error rate. A slow endpoint can cause a service issue even when the data distribution is stable. A drift alarm can signal a modeling concern even while the endpoint is healthy. The incident playbook routes each alert to the owner who can diagnose that failure mode.

### Worked example: Validate the profile before interpreting its chart

A risk team sees a blank quality chart for an inference table and assumes that monitoring stopped. The latest profile run is successful, but the selected timestamp column is the ingestion time, not the request event time, and the label column is still incomplete for the newest period. The analyst checks the profile type, source table grain, selected timestamp, prediction and label columns, latest completed run, and the metric table timestamps. This separates a presentation delay from a profile configuration issue and a genuine absence of eligible labels.

The team keeps the inference profile because each row represents a model request and the table contains prediction and delayed outcome fields. It corrects the timestamp selection through reviewed configuration, records the expected label delay, and checks whether the documented lookback includes the desired history. It then compares row counts and label completeness by channel before interpreting accuracy. A small channel slice with few matured labels is reported as uncertain, not as evidence of sudden model failure. The dashboard is refreshed from the resulting metrics, but the metric tables remain the queryable evidence.

The review record includes the profile type, source grain, baseline reference, time window, slice definition, last successful run, counts, and label availability. If the chart remains empty after a successful run, the owner checks the generated profile and drift metric rows and the selected columns before changing the model. The absence of a plotted metric is not equivalent to zero drift or zero error. Monitoring configuration and business performance must be evaluated separately.

:::predict The inference profile run succeeded, but its quality chart is empty; the selected timestamp is ingestion time and only 31% of this week's labels have matured. What should the analyst verify before concluding monitoring has stopped?
Check the profile type and source grain, event-time column, prediction and label selection, latest metric-table timestamps, lookback, and label coverage. A successful run with delayed labels or the wrong timestamp can leave the quality view incomplete without proving that monitoring stopped.
:::

:::warning Common pitfalls
- **Using a snapshot profile for a time-window question.** Select a time-series profile and a timestamp that matches the observation semantics.
- **Creating an inference profile without model identity.** Retain model IDs so metrics can be attributed to the deployed version.
- **Treating missing labels as model errors.** Account for label delay and distinguish unavailable outcomes from incorrect predictions.
- **Using endpoint health as a proxy for model quality.** Monitor infrastructure and prediction quality as separate signals.
- **Adding every possible slice.** Start with slices that support an operational or fairness question and keep outputs interpretable.
- **Assuming the monitor output schema without checking it.** Inspect the generated metric tables before building alerts and dashboards.
:::

:::exam-lens Exam focus
- Match snapshot, time-series, and inference profiles to the source table and analytic question.
- Identify required timestamp, model ID, prediction, and label columns for an inference profile.
- Explain how profile and drift metric tables support dashboards and alerting.
- Keep model behavior metrics distinct from endpoint infrastructure metrics.
- Choose time granularity, refresh cadence, and feature slices that fit the data cadence and use case.
:::

## Summary

- Snapshot profiles analyze a table without a time-series grouping requirement.
- Time-series profiles use a timestamp and granularities to compare observations over time.
- Inference profiles connect model inputs, predictions, model IDs, and optional outcomes.
- Metric tables provide data for queries, dashboards, and alerts.
- Endpoint health and model quality answer different operational questions.
- A useful monitor depends on correct columns, refresh timing, access, and clear ownership.
