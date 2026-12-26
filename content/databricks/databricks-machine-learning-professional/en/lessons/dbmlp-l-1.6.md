---
id: dbmlp-l-1.6
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.6]
lang: en
title: Preserve point-in-time correctness in feature pipelines
summary: Build feature computation and training lookups that use only information available at each prediction time.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/feature-store/feature-views-api-reference
    title: Feature Views API reference
    checked: '2026-12-19'
    expect: ["point-in-time correct feature values", "FeatureEngineeringClient"]
  - url: https://docs.databricks.com/aws/en/machine-learning/feature-store/train-models-with-feature-store
    title: Train models and perform batch inference with feature tables
    checked: '2026-12-19'
    expect: ["log_model method", "feature lookup at inference time"]
  - url: https://docs.databricks.com/aws/en/machine-learning/feature-store/feature-views
    title: Feature Views
    checked: '2026-12-19'
    expect: ["create_training_set", "point-in-time aggregated features"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A subscription company trains a cancellation model from customer activity. Its features include purchases in the previous 30 days and the customer's plan at the prediction timestamp. A backfill accidentally joins every training row to the latest feature values, including activity that happened after the prediction date. Validation scores improve, but the model fails on current customers. The data team must rebuild the feature pipeline so each training row sees only the values that existed at that point in time.
:::

## What you need to know

### A feature lookup has both an entity and a time

A feature table stores values associated with entity keys, such as a customer ID or product ID. A lookup joins features to a row of training or scoring data. For static features, the entity key may be enough. For time-dependent features, the lookup also needs the time at which the prediction would have been made. Without that timestamp, a training join can select a value from the future.

Point-in-time correctness means that a training example uses feature values that were available at the example's observation time. For a prediction at noon on March 15, a feature computed from events arriving on March 16 must not appear in that row. A feature value may be derived from an event timestamp, an ingestion timestamp, or a published timestamp. The team must define which timestamp represents availability for the production system and use it consistently.

This rule is a direct defense against temporal leakage. Leakage often looks like a modeling success at first. The training score improves, the validation chart looks strong, and the production model later performs poorly because its inputs contain information that would not have existed when predictions were made. A correct join is necessary, though it does not replace checking whether the feature itself encodes the target or an outcome that occurs later.

### Use the Feature Engineering client to define the contract

For Unity Catalog feature workflows, the `FeatureEngineeringClient` provides APIs to define or retrieve features, create a training set, log models with feature metadata, and score with feature lookups. A `FeatureView` describes feature computation and its source. Its metadata lets training and inference use the same feature definitions rather than duplicating joins in unrelated notebooks.

The training input contains entity keys and, for time-series features, the event or observation timestamp needed for historical lookup. `create_training_set` computes point-in-time feature values for the training examples. The resulting training data can then be loaded and used to fit a model. Keep the outcome label and the prediction time in the source dataset so the temporal relationship can be audited.

When feature information is captured in a logged model, inference can retrieve the feature values using the entity keys. The `FeatureEngineeringClient.log_model` path preserves metadata needed for this lookup. At batch scoring time, the input DataFrame must contain the entity and time-series columns used during training. The scoring path should be tested against known records to confirm that the result matches the intended feature definitions.

### Separate offline computation from online freshness

Offline training and batch scoring prioritize historical joins, repeatability, and throughput. Online serving usually needs a current feature value with low latency. The same logical feature may have an offline source and a materialized online representation. The pipeline that maintains the online value must use the right keys, timestamps, and update cadence. If the online path uses a different rule than the historical training path, the model can receive different meanings for the same feature name.

Feature Views can support computation from source data, and supported materialization patterns can store results for reuse or online serving. Materializing an offline feature can improve repeated training or batch scoring performance. Materialization does not remove the need to identify the feature's event-time behavior. For a rolling-window feature, specify the lookback and how late-arriving records are treated in the system's data contract.

Automated feature pipelines make the calculation repeatable. A scheduled or triggered job reads governed source tables, computes or materializes the features, and writes the outputs through the supported client or pipeline interface. The workflow should be idempotent for a given source version or window. It should log the input range and output version, detect incomplete source data, and expose failures to the model training workflow. The feature definition and its dependencies should be version controlled.

### Validate temporal assumptions with records

Take a small set of entities and hand-calculate their feature values at several prediction timestamps. Include a normal case, an event that arrives late, an entity with no history, and a duplicate event. Compare those expected values with the values produced by the training-set API. This catches timestamp and join-key mistakes before a large backfill.

Check more than the final metric. Inspect feature null rates, value ranges, and row counts. Confirm that the lookup did not multiply rows because a key has multiple feature records at the same effective time. Identify whether the source uses event time or ingestion time and whether corrections overwrite prior records or are kept as history. These details determine which historical value a point-in-time join should select.

| Data need | Feature design | Validation question |
|---|---|---|
| Current plan at prediction time | Time-aware feature keyed by customer | Does each training row get the plan active then? |
| Purchases in prior 30 days | Windowed feature using the prediction timestamp | Are future purchases excluded and late events handled? |
| Current product category | Latest value by product key | Is a historical category needed, or only today's value? |
| Request-time distance | On-demand computation from request input | Are the required request fields present and validated? |
| Reusable batch features | Offline materialization where supported | Does the refresh represent the intended source window? |

## How it works in practice

The subscription team retains a training-example table with `customer_id`, `prediction_time`, and `cancelled_30d`. Its feature definitions use customer activity and plan history. The team creates a feature view with the time column and lookback semantics documented, then calls the supported training-set method to attach values as of each prediction timestamp. The exact feature-view declaration depends on source type and the installed `databricks-feature-engineering` API version, so the team uses the API reference matching its runtime.

```python
from databricks.feature_engineering import FeatureEngineeringClient

fe = FeatureEngineeringClient()

training_set = fe.create_training_set(
    df=examples,
    features=[customer_activity_30d, customer_plan_at_time],
    label="cancelled_30d",
    exclude_columns=["prediction_time"],
)
train_df = training_set.load_df()
```

The engineer checks a sample where a customer made a purchase one day after the prediction time. That purchase must not affect the earlier 30-day count. A change to the user's plan on a later date must also remain invisible to the earlier training row. The team inspects rows with missing feature values and confirms that they represent new customers rather than failed joins.

After model fitting, the team logs the model through the Feature Engineering client and retains its run lineage. For batch scoring, it supplies the keys and timestamp columns required by the captured feature contract. It compares scored rows against a direct lookup for a known sample. For an online endpoint, it separately checks that the online materialization is current and uses the same feature meaning. This verification should be part of the deployment test, not a one-time notebook check.

The automated job records the source table versions or window boundaries, the feature code revision, and the output run. If a source feed is delayed, the job reports that the feature set is incomplete and does not quietly produce a partial training set. When a feature definition changes, the team versions the code and evaluates the new feature set as a candidate. It does not silently rewrite the features behind a model that is already in production.

:::predict A training row is dated March 15. Its feature join selects an account value written March 16, and validation improves. What should the data team verify first?
Check the feature lookup's entity key and observation timestamp, then confirm the selected value was available at or before March 15. Rebuild the training set with point-in-time-correct lookup behavior and compare affected rows against known source records.
:::

### Case review: trace the value available at prediction time

The team's latest-value join is attractive because it fills every training row, but it can leak information that would not have existed when a prediction was made. Start with one affected entity and record the observation timestamp, the source event time, and the time the feature value became available. These timestamps answer different questions. A late-arriving event can describe an earlier business event while still being unavailable to the system at the prediction point.

Inspect the feature definition and the training-set lookup contract, not just the final model score. Select records around the boundary and compare the selected value with source history available at each observation time. Keep a case where a newer source value occurs later than the training row. That fixture should fail if a future value is selected. If feature computation changes, rebuild affected training data and rerun evaluation with the approved split. A higher score is not a reason to keep the leak. Preserve source lineage and lookup timestamp so another reviewer can reproduce the join. The same contract matters for inference: callers and serving logic need to agree on entity keys, timestamps, and behavior for absent values.

:::warning Common pitfalls
- **Joining historical examples to the latest feature row.** Include the prediction time for time-dependent lookups and verify historical values.
- **Mixing event time and ingestion time without a policy.** Define which time means the value was available to the production predictor.
- **Duplicating feature logic in training and serving notebooks.** Use registered feature definitions and the supported client path to preserve lineage.
- **Assuming an online copy automatically matches the offline definition.** Test keys, timestamps, refresh behavior, and late data in both paths.
- **Ignoring one-to-many joins.** Check row counts and key uniqueness so feature joins do not duplicate training examples.
- **Training while a source window is incomplete.** Make completeness checks an explicit prerequisite to materialization and retraining.
:::

:::exam-lens Exam focus
- Explain why entity keys alone are insufficient for a time-dependent feature lookup.
- Identify how `create_training_set` supports point-in-time feature computation.
- Recognize the role of `FeatureEngineeringClient` in model logging and later feature lookup.
- Distinguish offline materialization, online materialization, and request-time computation.
- Choose validation cases that expose future leakage, late events, and duplicate keys.
:::

## Summary

- A prediction-time feature must reflect only information available at that time.
- Time-aware feature joins prevent a common form of temporal leakage.
- The Feature Engineering client carries feature definitions and lookup metadata through training and inference.
- Offline throughput and online freshness create different materialization requirements.
- Hand-checked records expose timestamp errors that aggregate metrics can hide.
- Automated pipelines should record source windows and stop when required inputs are incomplete.
