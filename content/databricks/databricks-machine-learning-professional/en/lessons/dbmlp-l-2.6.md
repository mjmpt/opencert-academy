---
id: dbmlp-l-2.6
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.6]
lang: en
title: Interpret statistical drift metrics
summary: Choose numerical and categorical drift measures and interpret statistical evidence together with the size of the change.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
    title: Data profiling metric tables
    checked: '2026-12-19'
    expect: ["ks_test", "chi_squared_test", "tv_distance"]
  - url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
    title: MLOps workflows on Databricks
    checked: '2026-12-19'
    expect: ["data drift", "performance issues"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A regional hospital monitors a readmission model. The distribution of patient age shifts slightly after a new clinic begins contributing data, while one categorical insurance value grows sharply. The statistical test reports strong evidence of a change, but the model's overall quality metric remains stable. The ML operator must identify the right test for each feature and decide whether the difference requires investigation or a model response.
:::

## What you need to know

### Drift is a comparison between defined populations

Data drift describes a change in a data distribution between a current population and a reference. A monitor needs a meaningful comparison: a baseline dataset or a preceding time window. The conclusion depends on the windows, sample sizes, feature types, and the way the data was collected. Comparing a holiday period with an ordinary month may identify a real seasonal change that should not be treated as an unexpected defect.

Drift is not the same as model performance degradation. Input distributions can change while model quality stays acceptable. Conversely, model performance can worsen even when aggregate inputs appear stable, for example when a relationship between a feature and the outcome changes. Monitor input distributions, output distributions, labels, and business outcomes as distinct signals where the data supports them.

### Match the statistic to the feature type

Databricks profile metrics include the Kolmogorov-Smirnov test (`ks_test`) for numerical columns and the chi-squared test (`chi_squared_test`) for categorical columns. The drift output also includes total variation distance (`tv_distance`) for categorical columns and L-infinity distance for categorical distributions. A metric that is not applicable to a column type is null in the documented output.

The KS test compares empirical distributions of a numeric feature. Its statistic summarizes the maximum difference between cumulative distributions, while its p-value represents evidence against the assumption that the compared samples come from the same distribution under the test's conditions. The chi-squared test evaluates whether categorical frequency patterns differ. Its interpretation depends on the category counts and adequate expected frequencies. For a categorical measure, total variation distance gives a magnitude of difference between distributions; L-infinity distance emphasizes the largest category-level difference.

Do not swap tests just because they produce a convenient value. Numeric values should not be converted into arbitrary categories only to use a categorical test. Categorical labels have no numeric order for a mean or KS test. Confirm the type in the source table and the type reported in the metric output.

### Interpret significance and magnitude together

A small p-value can indicate strong evidence that the distributions differ, but it does not state how large the difference is or whether it matters to the business. With a very large dataset, a modest shift can be statistically detectable. With few observations, an operationally meaningful shift may not pass a statistical threshold. Inspect the test statistic, distribution-difference measure, data volume, and domain impact.

The metric output includes ordinary summary deltas such as changes in count, average, null percentage, zero percentage, and distinct percentage. These can help explain what changed. For a numeric feature, a shift in the mean may be relevant even if the shape is similar. For a categorical feature, a change in one rare value may be obscured by a stable total count. Check important features and slices instead of relying only on a table-wide aggregate.

Multiple features and repeated windows create many opportunities for a statistically unusual result. A team should define alert rules that account for operational impact and repeated monitoring. Avoid paging an operator for every metric movement. Set a threshold from historical behavior and business requirements, then review the signal with data quality and model quality evidence. An alert is a prompt to investigate, not a proof of root cause.

### Choose the baseline and window carefully

A baseline can be a fixed reference dataset or a prior period. A fixed baseline supports comparison to a known training or acceptance population. A successive-window comparison can reveal recent changes but may gradually follow a sustained shift. For a time-series profile, the monitor partitions observations by configured time windows. Choose window lengths that balance freshness, sufficient sample size, and the expected data cadence.

Before interpreting a drift result, check the following: both windows contain the expected records, timestamps use the intended time zone and event meaning, columns have stable types, and the source has not omitted a partition. A sudden change in missing values can produce a statistical difference because the data pipeline broke, not because the population changed. Always inspect counts and null rates along with distribution tests.

| Data type or question | Suitable metric | What to inspect with it |
|---|---|---|
| Numerical feature distribution | KS test | KS statistic, p-value, sample counts, and summary deltas |
| Categorical feature distribution | Chi-squared test | Category counts, expected frequency adequacy, and changed categories |
| Categorical distribution difference size | Total variation or L-infinity distance | Which values contribute most to the change |
| Missingness or coverage | Null percentage and count deltas | Source completeness and affected time windows |
| Model usefulness | Labeled inference performance metric | Label delay, cohort slices, and production decision thresholds |

## How it works in practice

The hospital monitors daily inference data against an approved baseline. The team first confirms that the current and comparison windows contain complete daily records. It reviews `ks_test` for age, `chi_squared_test` for insurance category, and the categorical distance metrics for the insurance distribution. It also checks null percentage and counts because a changed source feed can mimic a population shift.

The observed age shift has a low p-value but a small KS statistic, stable missingness, and no movement in readmission performance for the monitored cohorts. The team records the result and watches the next window rather than launching retraining automatically. The insurance distribution shows a larger distance concentrated in the new clinic's records. The team verifies the clinic mapping and evaluates the model by clinic before deciding whether its operating thresholds or training data need attention.

```sql
SELECT
  column_name,
  ks_test,
  chi_squared_test,
  tv_distance,
  percent_null_delta
FROM main.monitoring.readmission_drift_metrics
WHERE column_name IN ('age', 'insurance_type');
```

The query illustrates how an operator might inspect relevant fields after confirming the generated metric table schema. The actual table name depends on the monitor's configured schema and source table. For each alert, the runbook records the current and comparison windows, counts, affected feature, statistic, practical size of the change, and related model-quality evidence.

If the monitor detects a new categorical value, the team checks whether it represents a new legitimate insurance plan or a source encoding defect. If the age distribution changes because a data pipeline began excluding older records, the response is a source repair, not model retraining. The team retrains only after confirming that the training window is valid and that the performance evidence supports that action.

### Worked example: Separate a detectable shift from its cause

A daily monitor reports a low `ks_test` p-value for age, but the KS statistic is small, row counts are stable, and the monitored readmission measure has not moved. At the same time, a categorical insurance feature has a larger `tv_distance` concentrated in one clinic. The analyst does not rank these signals by p-value alone. They confirm that both windows contain complete records, compare sample counts and null rates, and inspect the category frequencies. The age result is statistically detectable in a large sample, while the clinic-level insurance shift is a larger distribution change that needs source and model review.

The team checks the clinic mapping and feature pipeline for a new value or encoding change. It also compares model predictions and labeled performance by clinic, with the same window and population definition. If the clinic feed changed legitimately, the shift may represent a new population; if a mapping defect introduced the values, the appropriate action is data repair. Neither case is settled by a statistic alone. The result, window dates, sample sizes, feature type, statistic, distance, null percentage, and relevant performance evidence are captured in the monitoring record.

Retraining is considered only after the input data is confirmed valid and quality evidence indicates a model problem. A low p-value does not specify practical magnitude, while a large distance does not show that predictions became worse. The owner defines a follow-up window and escalation condition based on operational risk. This keeps the response proportional and prevents an alert from becoming an automatic training trigger.

:::predict The age `ks_test` p-value is low but its statistic is small and performance is stable; the insurance `tv_distance` is larger and concentrated in a new clinic. What should the analyst verify before deciding whether retraining is warranted?
Confirm window completeness, counts, null rates, feature types, category values, clinic mapping, and model performance by clinic. Record statistic and magnitude separately, then determine whether the shift is valid population change, a data defect, or a quality impact before proposing retraining.
:::

:::warning Common pitfalls
- **Using a numerical test on categories or vice versa.** Select the test supported for the data type in the monitor output.
- **Treating a low p-value as proof of business impact.** Review the statistic, distance, sample size, and task consequences.
- **Calling every drift alert model failure.** Check data quality and labeled performance separately.
- **Comparing seasonal or incomplete periods as if they were equivalent.** Choose windows and baselines that fit the data cadence and operating context.
- **Ignoring categories or important slices inside aggregate metrics.** Inspect affected values and cohorts where the business decision requires them.
- **Retraining on an unverified source change.** Confirm the data window and lineage before creating a candidate model.
:::

:::exam-lens Exam focus
- Match KS tests to numerical drift and chi-squared tests to categorical drift.
- Recognize total variation and L-infinity distance as categorical distribution measures.
- Interpret p-values as statistical evidence rather than business impact or causal explanation.
- Choose an appropriate baseline and time window for the monitoring question.
- Combine drift results with data quality and model performance before triggering an action.
:::

## Summary

- Drift is a change between a defined reference distribution and a current distribution.
- Databricks reports KS metrics for numeric columns and chi-squared metrics for categorical columns.
- Categorical distance measures help describe the size of distribution change.
- Statistical evidence depends on sample size and window design, and does not establish operational harm.
- Data completeness, null rates, and source changes should be checked alongside drift statistics.
- Retraining decisions need both verified input data and model-quality evidence.
