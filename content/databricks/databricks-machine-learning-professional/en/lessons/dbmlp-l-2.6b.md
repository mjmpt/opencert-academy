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

:::brief Scenario
A marketplace observes that a numerical shipping-distance feature shifted after a new warehouse opened. A categorical delivery-method feature also changed after the product team launched a new option. The model owner sees different drift statistics and asks whether both changes require retraining. The analyst must choose the correct test for each type, interpret the comparison window, and separate statistical signal from operational impact.
:::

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

### Worked example: Diagnose a drift alert before retraining

A weekly profile reports a statistically detectable change in `shipping_distance_km` and a category shift in `delivery_method`. The analyst first checks that the current and baseline periods use the same event-time meaning, time zone, and intended population. They compare row counts, null percentages, numeric quantiles, category frequencies, and the reported test fields. The new delivery option may be a valid product change, a normalization change, or a source encoding defect. The test output cannot distinguish those explanations on its own.

The review finds that the new option is legitimate, but the feature pipeline maps it to an unknown bucket. The owner tests the mapping with representative records and checks prediction rates by delivery method. Mature labels are not yet available, so the team records input drift and prediction distribution without claiming a quality regression. It repairs feature engineering through the normal review process, validates the corrected dataset, and compares a candidate model against a suitable holdout only if later performance evidence supports that work. The baseline is retained so the before-and-after evidence remains interpretable.

The incident record names the baseline and current windows, sample counts, feature types, `ks_test` or `chi_squared_test` output, distance measures, data-quality findings, prediction comparison, and label status. A p-value indicates evidence under a test's assumptions, not operational importance. A distance measures a distribution difference, not prediction harm. The team closes or escalates the alert based on data validity, model sensitivity, and downstream performance, rather than a single threshold crossing.

:::predict A weekly drift alert shows a low `chi_squared_test` p-value for `delivery_method`, while the new category is absent from the model feature mapping and labels are delayed; what must be checked before retraining?
Verify window and baseline comparability, category counts and encoding, source validity, prediction rates, and label availability. Repair a confirmed mapping defect first and wait for appropriate quality evidence; a statistical result alone does not establish that retraining is the right response.
:::

```oca-lab
{
  "id": "dbmlp-2-6b-drift-review",
  "type": "branch",
  "title": "Investigate a categorical drift alert",
  "start": "signal",
  "nodes": {
    "signal": {
      "prompt": "A weekly `chi_squared_test` flags `delivery_method`; the category count table shows a new option and the p-value is low. Labels are delayed. What should the analyst check first?",
      "choices": [
        {
          "label": "Verify window comparability, category counts, source encoding, feature mapping, and prediction rates; record that labels are pending",
          "verdict": "best",
          "outcome": "The team can distinguish a data defect from a population change while preserving uncertainty.",
          "explain": "The observed category may be valid or misencoded. Input and prediction evidence can narrow the issue, while delayed labels limit quality conclusions.",
          "next": "response"
        },
        {
          "label": "Retrain immediately because the p-value crossed the alert threshold",
          "verdict": "avoid",
          "outcome": "A model change would proceed without identifying whether the input data is valid or harmful.",
          "explain": "The p-value does not establish practical impact or cause. The new category, window, counts, and mapping must be checked before choosing a response."
        }
      ]
    },
    "response": {
      "prompt": "The new option is legitimate, but the feature pipeline maps it to an unknown bucket. Labels remain unavailable. What is the appropriate next action?",
      "choices": [
        {
          "label": "Repair and validate the reviewed feature mapping, retain the baseline, and assess labeled quality when labels mature",
          "verdict": "best",
          "outcome": "The known data issue is corrected without claiming unsupported model-quality evidence.",
          "explain": "A confirmed mapping defect calls for a feature repair. Later quality evidence can show whether a candidate model is needed."
        },
        {
          "label": "Refresh the baseline to include the category and close the alert without recording the mapping defect",
          "verdict": "avoid",
          "outcome": "The reference would absorb a defect and erase useful before-and-after evidence.",
          "explain": "Changing the baseline does not fix feature encoding. Keep the prior reference and document the correction so subsequent metrics remain interpretable."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Reading `ks_test` for a categorical column or chi-squared for a numeric one.** Match test to data type.
- **Treating a p-value as the size of a change.** Review effect size and distributions too.
- **Ignoring sample count.** Large samples detect small differences; small samples may miss real ones.
- **Comparing windows with different time semantics.** Validate time zone, granularity, and late data handling.
- **Retraining on corrupted input.** Diagnose schema and pipeline changes before adapting the model.
- **Using a statistical alert as an automatic promotion rule.** Validate candidate quality independently.
:::

:::exam-lens Exam focus
- Select `ks_test` for numeric columns and `chi_squared_test` for categorical columns.
- Distinguish baseline drift from consecutive-window drift.
- Interpret test statistics and p-values with data volume and effect size.
- Investigate data quality and feature semantics before retraining.
- Use downstream prediction and label metrics to assess model impact.
:::

## Summary

- Drift tests depend on feature type and comparison window.
- Numeric and categorical tests use different assumptions and output fields.
- P-values indicate evidence of difference, not its operational importance.
- Baseline age, sample size, seasonality, and schema history affect interpretation.
- Check the data pipeline before training on changed distributions.
- Treat drift as an investigation and candidate-generation signal, not automatic promotion evidence.
