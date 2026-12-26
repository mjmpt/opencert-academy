---
id: gdp-l-015
exam: google-data-practitioner
objective_ids:
- gdp-2.3
lang: en
title: Evaluate models and control inference handoff
summary: Compare model performance and govern prediction handoffs.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigquery/docs/evaluate-overview
  title: Google Cloud BigQuery documentation
  checked: '2026-12-13'
  expect:
  - evaluation metrics
- url: https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/bigqueryml-syntax-predict
  title: Google Cloud BigQuery documentation
  checked: '2026-12-13'
  expect:
  - ML.PREDICT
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
A subscription company has two churn models. One catches more customers who later cancel, but it also sends many customers to an expensive retention team unnecessarily. The data science lead has a reserved evaluation period and needs to report model quality, select an operating threshold with the business owner, and build a scoring handoff that can be audited.
:::

## What you need to know

### Separate training, evaluation, and inference

Training fits a model to examples whose outcomes are known. Evaluation estimates how the model behaves on data that was not used to fit it. Inference applies the trained model to records for which the desired outcome is not yet known. These are different activities with different data and purpose. A score calculated on training examples does not by itself show how the model will behave on future customers.

BigQuery ML supports evaluation workflows, including `ML.EVALUATE` for supported model types. You can evaluate using the model's evaluation data or provide a separate table, subject to the model's supported inputs and documented behavior. Ensure the evaluation columns and types are compatible with the model. Some model types use different evaluation functions or have limitations, so check the reference for the selected type instead of assuming one function covers every model.

The evaluation set should represent the decision population. For a changing subscription business, a later time period may better represent future use than a random split. Check whether each important customer segment has enough examples and whether labels are complete. If the evaluation set excludes canceled accounts that were hard to contact, its metrics may not describe the actual workload. Record the date range, inclusion rules, and label definition.

### Select metrics that match the cost of errors

For binary classification, a confusion matrix distinguishes true positives, false positives, true negatives, and false negatives. Precision asks what fraction of predicted positives were actually positive. Recall asks what fraction of actual positives the model found. A retention team with limited capacity may care about precision and the number of contacts per day. A business that considers missed cancellations especially costly may prioritize recall. No single score should substitute for those operational costs.

Accuracy can be misleading when one class is much more common. A model that predicts “will not cancel” for almost everyone can appear accurate while missing most cancellations. Compare relevant metrics, inspect the class distribution, and look at the threshold's effect on both errors and review volume. A threshold is a policy choice based on capacity and cost, not a universal model setting. The owner should approve it and document when to revisit it.

Compare candidate models on the same held-out records and with the same label definition. Report the metric values along with the period, data volume, segment coverage, and any exclusions. If metrics differ substantially across regions or account types, show the differences rather than hiding them in an aggregate. Sparse segments create uncertainty, so avoid overstating small apparent gains.

### Make inference reproducible

BigQuery ML provides `ML.PREDICT` for supported model types. Prediction input must match the model's expected feature columns and compatible types. Confirm which output fields the model returns. A prediction table should retain a stable record key, scoring timestamp, model version, and whatever model output is needed by downstream reviewers. Do not overwrite prior scores if an audit or investigation needs to reconstruct what the system recommended at an earlier time.

Inference input must use the same feature definitions and transformations that were used during training. A missing feature, altered category encoding, or changed time zone can make scores invalid or incomparable. Validate schema and null rates before the scoring query runs. Keep a fallback when a batch fails, such as the current rules-based review queue. If an automated decision depends on a score, define the approval and rollback process separately from the query itself.

| Question | Evaluation evidence | Operational implication |
|---|---|---|
| How many likely cancellations are found? | Recall at the reviewed threshold | Estimates missed cases when compared with known outcomes |
| How many outreach cases are worthwhile? | Precision and predicted-positive volume | Helps size the daily review workload |
| Does performance vary by segment? | Metrics by region, plan, or customer cohort | Reveals weak coverage hidden by an overall score |
| Can a historical score be explained? | Model ID, scoring time, input period, and output record | Supports review of prior recommendations |

## How it works in practice

The lead freezes a feature definition and uses a later month as an evaluation period. The churn label is defined as cancellation within a documented observation window. Fields created after the prediction cutoff, such as a cancellation request timestamp, are excluded because they would reveal the outcome. The team checks that the evaluation data includes enough positive cases and compares the candidate with the existing model on the same records.

For a supported binary classifier, an illustrative evaluation query is:

```sql
SELECT *
FROM ML.EVALUATE(
  MODEL `analytics.churn_models.churn_v3`,
  TABLE `analytics.evaluation.churn_holdout_2026_10`
);
```

The team verifies the syntax and supported inputs for the selected model type. It records the returned metrics together with the evaluation period, label definition, and model identifier. It then evaluates several threshold choices against the business team's daily contact capacity. The threshold is chosen only after the owner reviews expected true contacts, false alarms, and missed cancellations. If one segment has too few evaluation examples, it is flagged for additional observation rather than presented as conclusive.

For new accounts, the scoring query applies the same feature contract and preserves the scoring date:

```sql
SELECT
  account_id,
  CURRENT_TIMESTAMP() AS scored_at,
  p.*
FROM ML.PREDICT(
  MODEL `analytics.churn_models.churn_v3`,
  (SELECT account_id, tenure_months, plan_type, support_cases_90d
   FROM `analytics.features.active_accounts`)
) AS p;
```

The sample shows the shape of the handoff; the actual prediction output and input requirements depend on the model. The production process writes a versioned result rather than replacing earlier scores. A downstream view exposes only the columns required by the retention team. The runbook says how to detect stale scores, identify missing feature values, rerun a failed batch without duplicate contacts, and return to the existing review process if scoring is unavailable.

After outcomes mature, the team compares realized cancellations with prior predictions. It checks drift in input distributions and outcome rates, and reviews model performance on a later period. Retraining is considered when evidence shows that the model no longer meets its agreed objective. A new model is evaluated against the current version using a comparable holdout before rollout. Model creation, evaluation, inference, and subsequent monitoring remain traceable as separate steps.

:::warning Common pitfalls
- **Reporting training metrics as future performance.** Use a suitable held-out set and document its time period.
- **Using accuracy alone.** Include metrics tied to the costs of missed cases and unnecessary outreach.
- **Choosing a threshold without the process owner.** Estimate workload and error impact, then record the approved operating point.
- **Comparing models on different records.** Use the same evaluation population and label definition.
- **Overwriting prediction history.** Preserve score time and model identity for review.
- **Scoring with changed features.** Validate schema, types, nulls, and preprocessing against the model contract.
:::

:::exam-lens Exam focus
- Distinguish model evaluation from prediction on new data.
- Relate precision, recall, and evaluation design to the business decision.
- Recognize that functions and metrics vary by model type.
- Preserve model identity and input consistency in an inference workflow.
:::


### Resolve a model result with evidence

A support ticket says that a churn model “became inaccurate” after a weekly refresh. Treat that statement as a symptom, not a diagnosis. First establish which evaluation run, dataset snapshot, split, and metric the team is comparing. A metric can move because the model changed, because the evaluation population changed, or because the calculation changed. If precision fell while recall rose, the model may be labeling more records positive. That can be a threshold or class balance effect rather than a general loss of predictive signal.

Suppose the previous evaluation contains 4,800 records and the new one contains 6,200, with a much larger share of recently acquired customers. One explanation is drift in the input population. A competing explanation is that a revised label query now includes late-arriving cancellations. Compare row counts, label definitions, date windows, null rates, and category distributions before attributing the difference to model quality. Then evaluate the same model against a fixed holdout snapshot and compare it with a simple baseline. If the fixed snapshot is stable but the rolling evaluation changed, investigate the data population or label pipeline. If both degrade, inspect feature availability and model behavior.

Metric selection must follow the operational cost. In a retention queue with limited staff, precision can matter because each false positive consumes analyst time. In a safety review where missed cases carry a higher cost, recall can matter more. Accuracy alone can conceal poor performance on a rare class. Read the confusion matrix alongside the chosen metric, and document the threshold and positive class. A metric without these details is not reproducible evidence.

A useful review record includes the evaluation date, immutable input version, split method, target definition, metric values, threshold, and the decision made. Keep training and evaluation data separated to avoid leakage. Repeatedly adjusting a model against the same holdout turns that holdout into part of the tuning process. Reserve a fresh evaluation set for a final check when the work has involved many iterations. When the evidence does not distinguish data change from model change, pause deployment and reproduce both evaluations with controlled inputs.

:::predict Which evidence should the analyst compare first when the reported score drops after a weekly refresh: model version alone, or the evaluation snapshot, label definition, split, and metric settings? The run used 6,200 new records instead of 4,800, and the positive label query was also edited.
Compare the immutable input snapshot, label definition, split, and metric configuration before judging the model. The changed record population and edited label query are competing causes, so a model version comparison by itself cannot isolate the cause. Re-run the prior model and current model against the same fixed evaluation snapshot, then compare class counts and the confusion matrix. If performance is stable on the shared snapshot, the refreshed evaluation data or labels explain the score movement. If both models degrade on that snapshot, investigate model or feature changes.
:::

## Summary

- Evaluate on data that represents the intended future decision population.
- Select metrics and thresholds according to error costs and operational capacity.
- Compare models using the same records, labels, and evaluation rules.
- Use supported `ML.EVALUATE` and `ML.PREDICT` workflows for the chosen model type.
- Retain model, time, and feature context so predictions can be reviewed and reproduced.
