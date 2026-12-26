---
id: dbmlp-l-1.7b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.7]
lang: en
title: Publish and refresh online features for serving
summary: Choose an online feature serving path, reason about synchronization and freshness, and verify feature lookup for request-time workloads.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/feature-store/online-workflows
    title: Use features in online workflows
    checked: '2026-12-19'
    expect: [Online Feature Store, feature serving endpoint]
  - url: https://docs.databricks.com/aws/en/machine-learning/feature-store/materialized-features
    title: Materialize Feature Views
    checked: '2026-12-19'
    expect: [Expiry advances only on a trigger, online value]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A retail personalization model needs a customer’s recent activity during each page request. The source table is updated throughout the day, and the application needs low latency. The current endpoint queries a large historical table for every request. The team must choose how to publish online features and define what “fresh enough” means.
:::

## What you need to know

### Distinguish model serving from feature serving

An online feature store makes current feature values available for low-latency lookup. A feature serving endpoint is appropriate when an external application or rules engine needs features but does not call a Databricks model endpoint. A model serving endpoint can include automatic feature lookup for models logged through the Feature Engineering client. Select the interface based on what the consumer needs: a prediction from a model, or feature values for another decision system.

Online feature views or feature tables can be synchronized to an Online Feature Store. The materialized representation is designed for request-time access. A model can record feature lineage when it is logged with the Feature Engineering client, allowing serving to look up declared features automatically. Without captured metadata, the caller or application may need to provide the required values explicitly.

This lookup path does not make online and offline sources identical in timing. A batch training set can use point-in-time values from historical source data. An online materialization may update only when its configured trigger runs. The application should know which source is used, how recently it was refreshed, and how to behave when the feature is missing or stale.

### Define freshness as an operational contract

Freshness is the age of the feature value relative to the application’s decision time. A fraud model may need values updated within seconds, while an email recommendation may tolerate a daily refresh. Set the required maximum age from the use case and latency budget. Then select a materialization or refresh trigger that can meet it. Do not promise “real time” merely because the endpoint accepts a real-time request.

Materialized feature behavior depends on its trigger. The online value and expiry advance when a source table commit triggers materialization refresh. Time passing alone does not force the refresh. If a source stops publishing, an old value may remain online until a subsequent commit. A freshness monitor should therefore inspect both the source arrival time and the materialization state, not only the endpoint’s request rate.

Use the timestamp that represents when the feature became available for serving. If a source’s event timestamp is older than its publication time, offline and online joins may disagree. This can create a model that trains on one state and serves another. Keep event time, ingestion time, and feature availability time distinct in the data contract. Use point-in-time evaluation to check how each path reconstructs historical values.

### Plan keys, payload, and missing values

Feature lookup needs the entity key that identifies the row, such as `customer_id`. The key must use the same type and normalization in training and serving. If historical training uses integer IDs but the application sends strings with whitespace, lookups can miss even though the values appear equivalent to a person.

Some online features are computed from request values. For example, an application may supply the current cart total or destination. These request-time features are not stored in a feature table. The model signature should describe them as required inputs, and the calling application must include them. Separate request inputs from looked-up features so monitoring can identify whether a missing field came from the caller or the feature store.

Define what the endpoint should do for missing or stale values. It may reject a request, use a documented default, or apply a fallback model. The choice should reflect business risk. A default value can conceal a synchronization failure unless its use is measured. A fail-closed design may be safer for a regulated decision but can reduce availability. Test the behavior with a missing key and with an entity that has no online record.

### Protect the path from production and access problems

The endpoint or application needs permission to read the online feature source. A notebook author’s access does not prove that the serving identity has it. Test with the identity that will run in production. Keep feature table ownership, online store configuration, endpoint permissions, and source credentials visible in the deployment workflow.

Measure lookup latency, feature age, missing-key rate, source refresh completion, and prediction errors. These metrics answer different questions. A low endpoint latency does not guarantee fresh data. A feature refresh can succeed while the prediction model has a separate serving issue. Log request metadata and model version under approved retention rules so teams can investigate a bad decision without exposing sensitive values unnecessarily.

| Consumer need | Appropriate path | Key operational check |
|---|---|---|
| Application needs a prediction | Model Serving with automatic feature lookup when metadata is present | Model signature, lookup success, and endpoint health |
| External rules engine needs feature values | Feature Serving endpoint | Key schema, online freshness, and authorization |
| Offline training or batch scoring | Feature Engineering client with historical source data | Point-in-time consistency and source version |
| Request supplies an ephemeral value | Request feature in the model signature | Caller payload validation and missing-field behavior |

## How it works in practice

The retailer computes daily purchase totals in a feature view and materializes them to the online store when the source table updates. The model is logged with feature metadata. The request sends a customer key and an on-demand cart value. The serving path looks up the stored purchase total and uses the caller-provided cart value.

```python
from databricks.feature_engineering import FeatureEngineeringClient

fe = FeatureEngineeringClient()

# The model is logged with registered features and its training set.
fe.log_model(
    model=model,
    artifact_path="personalization_model",
    flavor=mlflow.sklearn,
    training_set=training_set,
    registered_model_name="prod.retail.personalization",
)

# At inference, callers provide the entity key and request-only values.
request = {
    "customer_id": "C-1042",
    "cart_total": 78.50,
}
```

Before launch, the team verifies that the feature view is registered, materialization succeeds after a source update, and the online endpoint can resolve an existing customer key. It checks a new customer with no feature row and confirms the agreed fallback behavior. It also checks feature age when the source has stopped committing data. An endpoint request that returns a prediction is not enough evidence if the feature value is stale.

:::predict A feature-serving endpoint returns a value for `customer_id=C-1042`, while model serving returns a prediction with an empty segment field. The source refresh completed after the training snapshot. What evidence should the owner compare first?
Compare the model's captured feature metadata and request contract with the feature-serving lookup, including key normalization, feature age, missing-value handling, and response schema. A successful lookup alone does not establish that the model received the expected value.
:::

### Case review: distinguish lookup success from usable inference

A support team sees successful HTTP responses from both a feature-serving endpoint and a model endpoint, yet a downstream report has blank segment values. Treat transport success as one signal. Inspect a synthetic request with the exact entity key, then trace the feature lookup result into the model input and the model output into the response contract. This separates a key mismatch from a missing feature and from a response serialization problem.

The review should name the feature definition, expected type, source timestamp meaning, and the behavior for an entity with no stored row. If the lookup uses a different key format from the training set, normalize it at a documented boundary and test both forms. If the value is stale, investigate source activity and materialization timing before changing model code. A fallback can keep a request running while hiding a data-quality failure, so record fallback frequency and define when a request should be rejected. Finally, compare the response schema with the consumer's required fields. Keep these checks separate so a passing endpoint health check cannot mask an invalid feature value or incomplete response.

:::warning Common pitfalls
- **Using a model endpoint when the consumer needs features only.** Expose online features through feature serving where appropriate.
- **Assuming elapsed time refreshes a materialized feature.** Check the configured trigger and source commits.
- **Confusing event time with availability time.** Align training and online freshness semantics.
- **Leaving entity key normalization implicit.** Validate names, types, and formatting at the request boundary.
- **Silently defaulting missing values.** Measure fallback use and define when to reject a request.
- **Checking only endpoint latency.** Monitor feature age, lookup misses, and source refresh completion too.
:::

:::exam-lens Exam focus
- Choose feature serving or model serving according to the consumer.
- Explain automatic lookups for models logged with Feature Engineering metadata.
- Reason about materialization triggers, stale values, and feature expiry.
- Identify entity keys and request-source values required by the endpoint.
- Monitor data freshness separately from endpoint health and model quality.
:::

## Summary

- Online features support low-latency lookups; batch tables serve a different execution path.
- Model endpoints can perform automatic feature lookup when model metadata captures dependencies.
- Feature-serving endpoints expose online values to external consumers that need features directly.
- Materialized values advance on configured triggers, so age and source activity must be monitored.
- Define keys, request inputs, missing-value handling, and access identity before launch.
- Test both successful lookups and stale or missing records.
