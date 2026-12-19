---
id: dbmlp-l-2.6b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.6]
lang: en
title: Interpret statistical tests for numerical and categorical drift
summary: Read drift statistics in context, match tests to column types, and avoid treating p-values as a measure of business impact.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling/monitor-output
    title: Data profiling metric tables
    checked: '2026-12-19'
    expect: [chi_squared_test, ks_test, population_stability_index]
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling
    title: Data profiling
    checked: '2026-12-19'
    expect: [baseline table, successive time windows]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

## Scenario

A marketplace observes that a numerical shipping-distance feature shifted after a new warehouse opened. A categorical delivery-method feature also changed after the product team launched a new option. The model owner sees different drift statistics and asks whether both changes require retraining. The analyst must choose the correct test for each type, interpret the comparison window, and separate statistical signal from operational impact.

## What you need to know

### Numerical and categorical features use different statistics

Distribution drift compares how a feature’s values are distributed in one period against a reference period or baseline. Data profiling produces several drift fields. The Kolmogorov-Smirnov test (`ks_test`) is calculated for numeric columns. The chi-squared test (`chi_squared_test`) is calculated for categorical columns. The metric table includes a statistic and p-value for these tests. Other numeric measures, such as Wasserstein distance or population stability index, describe distribution differences using different properties.

Do not interpret a numeric test on a categorical column or a categorical test on a continuous measurement. The metric table may show null for a test that does not apply to a column type. This is expected. Check the `data_type` field and the metric definition before comparing rows. A null test result is not the same as zero drift or a successful validation.

For categorical columns, category encoding and unseen values need attention. A new category may appear, or values that were separate may be normalized into one label. Category distributions can shift even if the set of observed categories stays the same. For numeric columns, inspect the shape, scale, outliers, and null fraction. A mean change can be caused by a few extreme values while most observations remain similar.

### Understand the reference window

Drift metrics can compare a current window with a baseline or compare consecutive windows. The baseline provides a fixed reference, often a training or validation population. Consecutive drift compares one period to the prior time window. Use the fixed baseline when the question is whether live data still resembles the approved reference. Use consecutive comparison to detect a recent change relative to immediately preceding behavior.

The window boundaries matter. If the monitoring granularity changes, metrics may compare populations of different sizes or seasonality. A weekly retail pattern can make consecutive days look different even when behavior is normal. A seasonal business may require comparing like periods or adding a contextual baseline. Record the timestamp semantics, time zone, aggregation window, and data delay used by the profile.

Baseline selection affects every downstream alert. If the baseline contains a feature migration or data incident, later data may appear stable against an already bad reference. If the baseline is old, expected product evolution may create a persistent alert. Baseline refreshes should follow a review process and retain the prior reference and reason for change.

### Read p-values without overstating them

A p-value helps assess whether a statistical difference is detectable under the test’s assumptions. With a very large dataset, a small difference can yield a small p-value. That does not automatically mean the change matters to model quality or business operations. With a small sample, a meaningful change can be hard to detect. Combine the test output with the size of the distribution shift, sample count, feature importance, model sensitivity, and downstream performance.

The statistic and p-value answer different questions. A p-value is not the magnitude of the change. A distance metric may describe distribution separation, but it does not by itself show whether predictions worsened. Review the raw or summarized distributions, missingness, and impact on model outputs. For inference tables, use delayed labels to measure quality trends when available.

Do not use a single threshold as a universal drift policy. Set alert rules from the model’s risk and data characteristics. A minor shift in a noncritical feature may only need investigation. A change in a highly influential feature, schema, or protected process may require immediate review. Keep business acceptance thresholds separate from statistical tests.

### Diagnose before retraining

When drift appears, first confirm that the data pipeline is correct. Check schema changes, parsing, null rates, source freshness, and recent product or policy changes. A unit conversion or categorical mapping bug can cause a distribution shift that retraining would encode as normal. If the data is invalid, repair the pipeline and rebuild the affected dataset instead of adapting the model to the error.

If the change is valid, determine whether the model is affected. Compare predictions and performance by feature slice or model version. A drifted feature can be irrelevant to the decision, while a modest shift in one critical feature can degrade calibration. If labels are delayed, monitor input drift and prediction distributions first, then evaluate quality after labels mature.

The response may be a data correction, feature update, threshold change, or retraining experiment. Retraining should produce a candidate that is validated against a suitable holdout. Do not deploy a new model solely because a statistical test crossed a threshold. Preserve current model performance and feature lineage for a fair comparison.

| Feature type | Example drift outputs | Useful checks |
|---|---|---|
| Numeric | KS test, Wasserstein distance, PSI | Quantiles, tails, nulls, units, sample count |
| Categorical | Chi-squared test, total variation distance | New categories, frequency shifts, normalization, null bucket |
| Any type | Count and null deltas, consecutive drift | Source freshness, schema changes, window volume |

## How it works in practice

The analyst compares `shipping_distance_km` with a baseline validation period using numeric drift outputs. For `delivery_method`, the analyst reviews categorical tests and category counts. The current week has a statistically detectable change, but the analyst also finds that a new delivery option was added. They check whether the feature pipeline registered that category and whether the model can represent it before deciding on retraining.

The review records the baseline period, current window, number of rows, data types, test statistics, and distance measures. The model owner compares prediction rates and, once labels arrive, quality by delivery method. If the category is valid but the model handles it poorly, the team trains and validates a candidate. If the category was incorrectly mapped, the team repairs feature engineering first.

## Common pitfalls

- **Reading `ks_test` for a categorical column or chi-squared for a numeric one.** Match test to data type.
- **Treating a p-value as the size of a change.** Review effect size and distributions too.
- **Ignoring sample count.** Large samples detect small differences; small samples may miss real ones.
- **Comparing windows with different time semantics.** Validate time zone, granularity, and late data handling.
- **Retraining on corrupted input.** Diagnose schema and pipeline changes before adapting the model.
- **Using a statistical alert as an automatic promotion rule.** Validate candidate quality independently.

## Exam focus

- Select `ks_test` for numeric columns and `chi_squared_test` for categorical columns.
- Distinguish baseline drift from consecutive-window drift.
- Interpret test statistics and p-values with data volume and effect size.
- Investigate data quality and feature semantics before retraining.
- Use downstream prediction and label metrics to assess model impact.

## Summary

- Drift tests depend on feature type and comparison window.
- Numeric and categorical tests use different assumptions and output fields.
- P-values indicate evidence of difference, not its operational importance.
- Baseline age, sample size, seasonality, and schema history affect interpretation.
- Check the data pipeline before training on changed distributions.
- Treat drift as an investigation and candidate-generation signal, not automatic promotion evidence.
