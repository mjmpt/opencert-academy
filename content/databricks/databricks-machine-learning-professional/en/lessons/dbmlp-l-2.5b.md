---
id: dbmlp-l-2.5b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.5]
lang: en
title: Select baselines, slices, and metric windows for profiles
summary: Choose monitoring inputs and granularity that make profile metrics comparable across time, model versions, and important data subsets.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling
    title: Data profiling
    checked: '2026-12-19'
    expect: [baseline table, time windows, slices]
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
    title: Data profiling metric tables
    checked: '2026-12-19'
    expect: [profile metrics table, drift metrics table]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A regional bank monitors a model inference table with predictions, timestamps, account segments, and labels that arrive later. The aggregate precision metric looks stable, but the risk team suspects a change in one channel. They also need to know whether current inputs differ from the approved validation population. The data scientist must choose a profile type, baseline, time window, and slices that answer these separate questions.
:::

## What you need to know

### Choose the profile from the table’s meaning

Data profiling can summarize tables, track data over time, or analyze inference records. A snapshot profile suits a table without a time-series structure. It calculates metrics over the table’s data when the profile refreshes. A time-series profile uses a timestamp column and computes metrics over configured time windows. An inference profile analyzes request rows with timestamps, input features, predictions, and optionally ground-truth labels. It can calculate model quality when both prediction and label columns are provided.

Do not select a profile based on the table name. Inspect its row grain and columns. A table called `model_features` may be a static snapshot, a time-series feature table, or request data. If each row is an endpoint invocation with predictions, an inference profile is more suitable than a generic snapshot. If it contains only daily feature aggregates, time-series profiling may be the right choice.

The terminology has evolved. Current Databricks documentation calls the capability Data profiling and notes that it was formerly known as Lakehouse Monitoring. The exam objective may retain the prior name. Map the exam language to the current profile types and metric outputs rather than assuming a different product feature.

### Select a baseline for the comparison question

A baseline table represents a known reference population, such as a validation set or a carefully selected training period. Drift metrics can compare current data with this baseline. For an inference profile, a suitable baseline is often the data used to train or validate the model being monitored, provided it represents the intended comparison population and uses compatible columns.

A baseline answers, “How does current data differ from this reference?” Consecutive-window drift answers, “How has the current period changed relative to the prior period?” These comparisons serve different purposes. A seasonal workload may differ from last week but remain close to the same season’s baseline. A recently migrated feature may need a fixed pre-migration reference even if each weekly change is small.

Choose a baseline deliberately. A baseline that contains corrupted or unrepresentative data will normalize the wrong behavior. A training baseline can also include data from a period that no longer reflects business operations. Record when the baseline was created, what it contains, and whether it is refreshed. Changing the baseline changes the meaning of future drift metrics and should be treated as a monitoring configuration change.

### Choose time granularity and slices

Time granularity determines how rows are grouped into windows. A daily window may reveal a sudden operational issue but can be noisy when volume is low. A monthly window is more stable but can delay detection. Align the interval with the model’s decision rate, label delay, expected seasonality, and response time. Inference profiles should use a timestamp that represents the relevant event or request time and should handle late labels consistently.

Slices compute metrics for subsets, such as a particular channel or region. Use slices tied to a known operational question. If one channel has a distinct acquisition process, its input distribution or model quality may differ from other traffic. Slicing by every high-cardinality field can multiply metric rows and make dashboards difficult to interpret. Start with a small set of business-relevant attributes and confirm that each slice has enough observations.

For inference analysis, model ID can help compare versions. Metrics are computed by model ID when the appropriate column is available. This supports a version comparison, but the team still needs to know whether each version received a comparable population. If traffic assignment changed, metrics may reflect different customer mixes as well as model quality.

### Understand the profile outputs

A profile creates a profile metrics table and a drift metrics table. Profile metrics contain summaries for columns and combinations of windows, slices, and grouping columns. Inference analysis can add accuracy metrics when label and prediction columns are provided. Drift metrics contain measures of distribution changes and can be visualized or used for alerts.

Metric tables are not the same as the dashboard. The tables store queryable results; the dashboard is a presentation layer and may update on a separate schedule. If a dashboard looks stale, check the latest profile run and metric table timestamps before concluding that monitoring stopped. If a metric row is missing, verify the profile type, selected columns, slice expressions, and data window.

The first profile run may have a limited historical backfill. The current creation workflow documents the lookback and profile settings. Set expectations about how much history exists before using the profile for a long-term trend. If a monitor begins today, an empty chart does not mean there was no drift last quarter; those observations may simply not have been profiled.

| Question | Reference or grouping choice | Interpret carefully |
|---|---|---|
| What does the table look like now? | Snapshot profile | Entire table summaries do not show temporal change |
| How are inputs changing over time? | Time-series profile and windows | Window size trades speed against noise |
| Is current data different from an approved reference? | Baseline table | Baseline quality and age define the comparison |
| Does model quality differ by channel? | Inference profile with label, prediction, and a channel slice | Check sample volume and label delay |

## How it works in practice

The bank creates an inference profile on its request table. It selects request timestamp, prediction, delayed label, model ID, and a channel slice. The validation dataset is registered as the baseline. Daily windows catch emerging issues, while a monthly view supports a steadier risk review. The team checks row counts alongside metrics so a small slice does not drive an overconfident conclusion.

Before interpreting a drift chart, analysts inspect the profile configuration, baseline timestamp, latest completed run, and time-window coverage. If a channel’s metric changes, they compare its row count and label completeness with the prior period. If the population shifted because a campaign began, that context is attached to the review rather than silently changing the baseline.

### Worked example: Choose the reference for a channel review

A model owner compares this week's inference data with the immediately preceding week and sees a large change in one acquisition channel. The change coincides with a campaign that altered the mix of new customers. The first question is whether the monitor is intended to detect short-term change or deviation from an approved reference. Consecutive-window drift answers the first question; a fixed validation baseline answers the second. The owner checks the profile's table grain, timestamp semantics, time zone, window boundaries, baseline creation period, and slice expression before interpreting either comparison.

The channel slice has only 84 labeled rows, while the overall table has several thousand. Its accuracy movement is therefore reviewed with the row count and label completeness, not presented as a stable estimate. The team compares the current channel with the same channel in the reference population and checks whether traffic assignment changed. It retains the existing baseline while documenting the campaign context. A baseline refresh would change the meaning of subsequent drift results, so it requires a reviewed reason and saved prior reference rather than being used to make the current alert disappear.

The operator records the metric window, baseline version, slice, sample count, and any delayed labels. If the distribution change is real but expected, the team can annotate that context while continuing to monitor model quality. If the change reflects an incorrect slice or timestamp, the profile configuration is corrected and the affected metrics are regenerated. This ensures that the selected profile and reference answer the actual monitoring question.

:::predict This week's inference profile shows a large channel shift after a campaign, but the affected slice has 84 labeled rows and the comparison uses the prior week; what should the owner establish before refreshing the baseline?
Verify the slice definition, sample and label counts, window and timestamp meaning, campaign context, and whether the question is short-term change or deviation from a fixed approved reference. Preserve the existing baseline until a reviewed change is justified; a small slice and campaign-driven mix shift do not by themselves establish model degradation.
:::

:::warning Common pitfalls
- **Selecting a profile from the table name.** Use the row grain and available columns.
- **Comparing every week only to the prior week.** Use a baseline when the decision requires a fixed reference.
- **Using a stale or unrepresentative baseline.** Document and review the reference population.
- **Choosing a window that is too short for the sample volume.** Check metric stability and row counts.
- **Creating too many high-cardinality slices.** Focus on subsets with a business or risk question.
- **Treating a dashboard gap as proof of no data.** Check profile runs and metric tables directly.
:::

:::exam-lens Exam focus
- Match snapshot, time-series, and inference profiles to table structure.
- Choose a baseline or successive-window comparison based on the question.
- Select time granularity and slices based on volume and response needs.
- Identify when labels and predictions are needed for model-quality metrics.
- Distinguish metric tables from dashboards and verify data coverage.
:::

## Summary

- Profile type follows the table’s row grain and time semantics.
- A baseline supports comparison to a fixed reference; consecutive windows show recent changes.
- Window size affects noise, timeliness, and sample volume.
- Slices isolate important groups but should be limited to meaningful questions.
- Profile and drift metric tables provide queryable outputs behind dashboard views.
- Validate baseline age, label completeness, sample counts, and profile history before drawing conclusions.
