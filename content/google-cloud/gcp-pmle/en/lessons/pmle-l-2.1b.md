---
id: pmle-l-2.1b
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-2.1]
lang: en
title: "Preprocessing and feature engineering without leakage"
summary: "Categories, units and outliers need explicit handling. Window features must end at the prediction moment. Target encoding needs out of fold care. Feature stores keep training and serving consistent. Version feature definitions with the model."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["BigQuery overview"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/featurestore
    title: "Introduction to feature management in Gemini platform (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to feature management"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/training/automl-training-overview
    title: "AutoML training overview (Gemini Enterprise Agent Platform)"
    checked: 2026-12-10
    expect: ["AutoML training overview"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A churn model stalls at mediocre quality. The notebook shows raw columns fed straight into training: country codes as text, income in mixed currencies, a free text field no one reads, and a feature that counts support tickets in the month after the churn date. The lead engineer stops the modelling discussion and orders a preprocessing pass: encode categories properly, fix units, build window features as of the prediction date, and prove no feature uses future information.
:::

## What you need to know

### Transformations that belong before training

Models consume numbers, so categorical values need encoding that preserves the right relationships. One hot encoding creates a column per category for nominal values, ordinal encoding suits categories with a real order, and target encoding uses label information and therefore needs careful out of fold handling to avoid leakage. Numeric features often need scaling or clipping when units and outliers differ wildly, although tree based models tolerate scale differences better than linear ones. Text fields need token counts, presence flags or embeddings depending on the model, and timestamps need parts such as day of week or days since an event.

BigQuery ML and AutoML apply some transformations internally for supported types, which tempts teams to skip the preprocessing review entirely. That shortcut fails when the meaning of a column is the problem: mixed currencies, sentinel values such as 999 for unknown, and codes that changed meaning mid history all pass through automated pipelines unchanged. Explicit preprocessing in SQL or in a documented pipeline step keeps those fixes visible and testable. The exam distinguishes between a transformation the platform performs for a model type and a data correction only the team can make.

### Window features and the prediction moment

Behavioural features summarise history up to a moment: orders in the last 90 days, days since last support contact, average basket over the previous quarter. Each window must end at the prediction moment, not at the end of the dataset. In SQL this means aggregating events with timestamps before the prediction timestamp for each scored entity. The same rule governs labels: the outcome window starts at the prediction moment and extends a fixed period forward, so every training row has the same chance to exhibit the outcome.

Test window features with a leakage audit. Pick a feature definition and list every source column it reads. For each column ask whether its value could change after the prediction moment. Ticket counts after churn, refund amounts after cancellation and notes written during collections all fail that test. Then run a temporal sanity check: train on an earlier period, evaluate on a later period, and compare with a random split result. A large gap between the two estimates is a warning that random split rows share future information across the boundary.

### Feature stores and consistent serving transforms

Training serving skew appears when the transform used in training differs from the transform applied online. A feature store addresses that class of problem by defining features once and serving the same values to training and prediction, with point in time correctness for training reads. The platform feature management documentation presents the feature store as the place where features are managed and served consistently. For teams whose features come from streaming events or low latency lookups, that consistency is worth the operational cost. For a monthly batch model over BigQuery tables, the same logic can be achieved with a shared SQL view used by both training and scoring queries.

Choose the mechanism by serving pattern, not by fashion. Batch scoring over tables favours shared SQL definitions and a versioned feature table. Online scoring in an application favours a store or service that the endpoint and the training pipeline both read. Either way, version the feature definitions with the model. When a feature definition changes, the model trained on the old definition may no longer match serving inputs, and that mismatch must be treated as a model change requiring evaluation, not as a harmless data tidy up.

## How it works in practice

The SQL below builds two window features as of each prediction date. The event filter inside the aggregation is the leakage control: only events before the prediction moment contribute.

```sql
SELECT
  a.customer_id,
  a.prediction_ts,
  COUNT(o.order_id) AS orders_90d,
  DATE_DIFF(
    DATE(a.prediction_ts),
    MAX(DATE(o.order_ts)), DAY) AS days_since_last_order
FROM `shop_ml.prediction_points` a
LEFT JOIN `shop_ml.orders` o
  ON o.customer_id = a.customer_id
 AND o.order_ts >= TIMESTAMP_SUB(a.prediction_ts,
                                  INTERVAL 90 DAY)
 AND o.order_ts <  a.prediction_ts
GROUP BY a.customer_id, a.prediction_ts;
```

Read the join conditions as the contract. The 90 day lower bound defines the window and the strict upper bound excludes events at or after the prediction moment, including the outcome event itself. Customers with no orders in the window return a count of zero from the left join, which is a true behavioural value rather than missing data. Save this feature table with its definition version, train on an earlier cohort, and evaluate on a later cohort. If the later cohort score collapses while a random split looked strong, audit the feature list for anything whose source table updates after the prediction moment.

Feature definition reviews benefit from a naming convention that carries timing in the name itself. Columns such as orders_90d_asof_prediction state the window and the as of rule, while vague names such as recent_orders invite the leakage errors this lesson targets. The convention costs nothing at build time and prevents a class of reading errors during audits, when a reviewer must reconstruct intent from names under time pressure. Pair the convention with a feature catalogue entry per column covering source tables, window logic, availability date and owner. New features enter the catalogue through review, and renames that change timing semantics require catalogue updates with version bumps.

### Comparison

| Feature type | Correct handling | Leakage trap |
| --- | --- | --- |
| Nominal category | One hot or equivalent encoding | Treating codes as ordered numbers |
| Numeric with outliers | Scale or clip with a stated rule | Sentinel values read as real values |
| Window behaviour | Aggregate events before prediction moment | Window ending at dataset end |
| Target encoded category | Out of fold encoding only | Encoding computed over all rows |
| Online lookup feature | Same definition in store and training | Training reads a different version |

Every feature needs three answers: how it is computed, as of when, and which version served it. Preprocessing reviewed that way removes a whole class of production failures before training begins, and the review artefacts double as model documentation.

:::warning Common pitfalls
- Encoding categories as integers that imply an order the labels do not have.
- Computing target encodings over all rows including the evaluation rows.
- Building window features that end at the dataset end instead of the prediction moment.
- Feeding sentinel values such as 999 into training as if they were measurements.
- Changing a serving transform without retraining or reevaluating the model.
:::

:::exam-lens Exam focus
- Encode categories according to their structure.
- Build window features as of the prediction moment.
- Audit every source column for future information.
- Use out of fold methods for target encoding.
- Keep training and serving feature definitions consistent.
:::

## Summary

- Categories, units and outliers need explicit handling.
- Window features must end at the prediction moment.
- Target encoding needs out of fold care.
- Feature stores keep training and serving consistent.
- Version feature definitions with the model.

### Case evidence and decision

A churn feature called `tickets_30d` has a strong relationship with churn, and a reviewer notices that its source query includes events through month end. The prediction is made on the first day of each month. One explanation is that customers who are already unhappy open more tickets before prediction. Another is that the aggregation includes tickets after the prediction date, making the apparent relationship partly future information. Inspect the event timestamp filter and build a small hand-check using one customer with ticket dates on both sides of the boundary. The query must include only events at or before the prediction timestamp, with a precise window definition. Compare temporal evaluation after correcting the feature. If the relationship remains, it may represent a legitimate historical signal; if it collapses, the earlier score was leakage. Apply the same feature logic in training and serving, and version the definition so the next query edit cannot silently alter its meaning. Target encoding and normalization must also be fit within training folds, never using held-out labels.

:::predict A monthly churn score is generated on day one, but `tickets_30d` includes events through month end. Which change resolves the leakage?
Bound the event aggregation at each prediction timestamp and apply that identical definition in training and serving.
:::
