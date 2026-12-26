---
id: gdp-l-013
exam: google-data-practitioner
objective_ids:
- gdp-2.3
lang: en
title: Predicting late deliveries from structured data
summary: Train and score a supervised model for a defined operational outcome.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigquery/docs/model-overview
  title: Google Cloud BigQuery documentation
  checked: '2026-12-13'
  expect:
  - Create the model using the
- url: https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/bigqueryml-syntax-predict
  title: Google Cloud BigQuery documentation
  checked: '2026-12-13'
  expect:
  - predict outcomes by using a model
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
---

:::brief Scenario
A regional food distributor receives a daily table of orders, promised dates, actual delivery dates, route, warehouse, and carrier. Operations wants a morning list of orders at risk of arriving late, while dispatchers retain authority to reroute them. The analytics lead must decide whether this is a supervised prediction problem, prepare a defensible training workflow, and keep inference inside the existing BigQuery environment.
:::

:::predict A delivery model reports 93 percent accuracy, but only 2 percent of orders are late and almost none are flagged. What result should the analyst inspect to decide whether the model helps dispatch?
Inspect late-class recall and the confusion matrix against the dispatch review capacity. Overall accuracy can be high while the model misses nearly every late order.
:::

## What you need to know

### Frame the task

Start with the business decision rather than a model name. The target is whether an order will miss its promised delivery date, not the date itself. This is a binary classification task because past examples have a known outcome. A regression model would be more suitable if dispatch needed an estimated number of delay hours. A clustering model would group similar routes without using a known late or on-time label, which does not directly answer the dispatch question.

The label must reflect a decision that can be acted on. Define “late” consistently, for example delivery timestamp later than the customer promise timestamp, and document treatment of canceled orders and missing delivery scans. Exclude fields that become available only after delivery. A recorded delivery exception entered by a driver after the event can leak the answer into training. A model trained with leakage may look excellent in evaluation and fail at the morning decision point.

### Build a reliable training set

Use a time-aware split when operations change over seasons. Randomly mixing old and recent orders can make evaluation optimistic if routes, carriers, or service promises changed. Reserve a later period for evaluation so the measured task resembles future use. Keep the label distribution and important operational segments visible. Overall accuracy can hide poor recall for the small set of late deliveries that dispatch most needs to find.

BigQuery ML lets analysts create and use supported models with SQL over BigQuery data. The general workflow is model creation, preprocessing, optional tuning, evaluation, inference, and explainability where supported. Functions and options depend on model type, so verify the chosen model’s supported statements. Do not assume every model has identical metrics or prediction columns.

Before training, establish a feature contract. At prediction time, dispatch must have the same columns and compatible types used by the model. Route identifier, warehouse, weekday, order lead time, and carrier can be candidate features if available before the decision. Remove direct identifiers unless justified, and avoid features that encode a protected or irrelevant proxy. Check nulls, category drift, duplicate orders, and the time zone used to compare timestamps.

### Plan evaluation and use

For a binary classifier, compare precision and recall at a useful threshold. High recall finds more late orders but may send dispatchers many false alarms. High precision reduces wasted review but can miss late orders. Ask dispatch how many cases they can review per shift, then select a threshold against that capacity and the cost of a missed delay. A threshold is an operating choice, not a universal property of the model.

After model creation, evaluate against the reserved evaluation data and inspect metrics by relevant slices such as warehouse, carrier, and week. A strong aggregate score can conceal that one warehouse has poor coverage because its scanning process differs. Validate that the evaluation sample contains enough positive examples for useful estimates. If a segment is sparse, report the uncertainty and avoid claiming equal performance.

Inference means applying a trained model to records for which the desired outcome is not yet known. BigQuery ML provides `ML.PREDICT` for supported model types. Its input columns must match the model’s expected inputs. Results can include the original input columns and model output columns. Store predictions with a scoring timestamp and model reference so downstream reports do not silently overwrite history.

### Operational ownership

Model organization is operational metadata, not decoration. Use dataset and model names that identify the workload and environment, such as `ops_models.delivery_risk_v1`. Keep development and production assets separate when permissions and release controls differ. Grant analysts the least access needed to query data and models. Protect training data and prediction outputs under the same retention and access rules as their source records.

Retraining should follow evidence. A carrier change, new warehouse, or altered promise policy can shift the feature distribution or label rate. Monitor the volume of scored orders, missing feature rates, prediction distribution, and later observed outcomes. Establish an owner and review cadence. Retrain only after comparing a candidate model with the current version on a valid evaluation set and agreeing on a rollout plan.

## How it works in practice

A practical workflow begins with a curated training query, not a raw operational table. Freeze the label logic and feature selection in version-controlled SQL. Record the source table snapshot or date range, model name, training query revision, and evaluation results. This enables a later analyst to distinguish an actual model change from a changed input population.

For the delivery case, the analyst creates a curated training table with one row per order and a stable label. A representative model query is:

```sql
CREATE OR REPLACE MODEL `analytics.ops_models.delivery_risk_v1`
OPTIONS (
  model_type = 'logistic_reg',
  input_label_cols = ['is_late'],
  data_split_method = 'AUTO_SPLIT'
) AS
SELECT is_late, warehouse, carrier, route, order_lead_days,
       weekday, item_count
FROM `analytics.training.delivery_orders`
WHERE order_date < DATE_SUB(CURRENT_DATE(), INTERVAL 30 DAY);
```

The table and column names are illustrative. Confirm model options and data-splitting support for the selected model type before running this query. The cutoff is an example of excluding the newest period from training; the actual evaluation design should reflect the operational timeline. Inspect the model creation result and use the documented evaluation workflow before scheduling predictions.

To score a current batch, use a compatible input query and preserve an audit timestamp:

```sql
CREATE OR REPLACE TABLE `analytics.ops_scores.delivery_risk_daily` AS
SELECT CURRENT_TIMESTAMP() AS scored_at, p.*
FROM ML.PREDICT(
  MODEL `analytics.ops_models.delivery_risk_v1`,
  (SELECT warehouse, carrier, route, order_lead_days, weekday, item_count
   FROM `analytics.features.open_orders`)
) AS p;
```

In a production workflow, avoid replacing prior results if investigators need score history. Partition or append according to the reporting design, and attach a model version. Confirm the result schema because model output fields depend on the trained model and label.

Feature preprocessing can improve consistency, but it must be reproducible at inference. If training converts route strings to categories or derives order lead time, implement the same transformation for new rows. BigQuery ML supports automatic preprocessing for some model types and manual transformations through supported SQL features. Inspect the specific model documentation rather than assuming a transformation is available or applied identically.

The team should preserve a clear chain from request to outcome: business question, label definition, query revision, model identifier, evaluation report, threshold decision, and scoring output. A prediction without this context is difficult to challenge when a dispatcher disputes it. The model owner should also provide a fallback process for delayed or failed scoring jobs, such as the existing rule-based exception queue.

### Compare approaches

| Need | Suitable starting point | Review question |
| --- | --- | --- |
| Known outcome label and structured features | Supervised classification or regression | Is the label available only after the decision time? |
| No outcome label, need groups | Clustering | Will groups lead to a concrete operational action? |
| Text needs a generated summary or category | Pretrained generative model | How will each output be checked and restricted? |
| Fixed business rule with clear conditions | SQL rule or alert | Is a learned model adding measurable value? |

When comparing a simple baseline with a more complex model, use the same evaluation records and operational objective. Complexity is not evidence of improved value. If a majority-class baseline already appears accurate, inspect recall for late orders before concluding it is useful. Compare expected workload and missed cases, then test the candidate in a limited advisory mode before relying on its output.

:::warning Common pitfalls
- **Label leakage:** remove information recorded after the target event and split data to match future use.
- **Accuracy-only review:** inspect class-level metrics and operational costs, especially when positive outcomes are rare.
- **Unmatched scoring inputs:** test input names, types, nulls, and preprocessing against the trained model contract.
- **Unversioned outputs:** retain scoring time and model identity so decisions can be reconstructed.
- **Automatic action from a score:** define human review and a fallback before the model affects customers.
:::

:::exam-lens Exam focus
- Match classification, regression, clustering, and generative tasks to the business question.
- Put data preparation, model creation, evaluation, and inference in a sensible sequence.
- Distinguish a held-out evaluation from predictions on new operational data.
- Explain why the model’s inputs, label, and evaluation design must reflect the use case.
:::

```oca-lab
{
  "id": "gdp013-delivery-model-review",
  "type": "branch",
  "title": "Review a late-delivery model before dispatch use",
  "start": "metric",
  "nodes": {
    "metric": {
      "prompt": "The model reports 93 percent accuracy, but late orders are 2 percent of the data and almost none are flagged. What should the analyst inspect first?",
      "choices": [
        {"label": "Inspect late-class recall and the confusion matrix against dispatch capacity", "verdict": "best", "outcome": "This reveals whether the high aggregate score hides missed late orders.", "explain": "The review workload and cost of misses determine whether the score supports dispatch.", "next": "shift"},
        {"label": "Approve the model because 93 percent accuracy exceeds the baseline", "verdict": "avoid", "outcome": "A majority-class prediction could reach similar accuracy while finding few late orders.", "explain": "Accuracy alone does not measure detection of the operationally important class."}
      ]
    },
    "shift": {
      "prompt": "Late predictions then rise sharply at one warehouse. Feature null rates are also higher there. What is the next diagnostic step?",
      "choices": [
        {"label": "Retrain immediately on the newest warehouse records", "verdict": "avoid", "outcome": "Retraining could encode a data collection defect as a learned pattern.", "explain": "First establish whether the null shift reflects a real operating change or broken capture."},
        {"label": "Compare carrier mix, feature completeness, and label arrival by warehouse before retraining", "verdict": "best", "outcome": "The checks separate operational disruption from an input or label pipeline change.", "explain": "Preserve the current model and scoring records while the warehouse-specific evidence is reviewed."}
      ]
    }
  }
}
```

## Case evidence and interpretation

For the distributor, keep a dated evaluation slice and compare predictions with outcomes after delivery events have settled. Suppose overall accuracy is 93 percent, yet only 2 percent of orders are late and the model flags almost none of them. A competing explanation for the high score is not strong learning but class imbalance: predicting on-time for nearly every order can look accurate. Inspect recall and precision for late orders, the confusion matrix, and the number of cases dispatch can review per shift. Separately, a sudden jump in late predictions at one warehouse might indicate a real carrier disruption or a changed scan process. Compare feature null rates, carrier mix, and delayed label arrival by warehouse before retraining. The team should preserve model version and scoring time so later outcome reconciliation uses the right prediction.

## Summary

- Define the decision and target label before selecting a model.
- Prevent leakage by using only information available at scoring time.
- Evaluate on data that represents future use and relevant operational segments.
- Treat prediction thresholds and downstream actions as explicit business decisions.
- Organize model versions and outputs so scoring can be reviewed and reproduced.
