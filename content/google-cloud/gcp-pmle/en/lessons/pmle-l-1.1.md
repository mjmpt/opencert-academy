---
id: pmle-l-1.1
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-1.1]
lang: en
title: "BigQuery ML with SQL: CREATE MODEL, evaluation and prediction"
summary: "BigQuery ML trains models from SQL over BigQuery tables. CREATE MODEL options set model type and label columns. ML.EVALUATE tests the model on held out rows. ML.PREDICT scores tables and returns probabilities. Later period evaluation gives a more honest estimate."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/bigquery/docs/create-machine-learning-model
    title: "Create a machine learning model in BigQuery ML by using SQL (Google Cloud)"
    checked: 2026-12-10
    expect: ["Create a machine learning model in BigQuery ML by using SQL"]
  - url: https://docs.cloud.google.com/bigquery/docs/bqml-introduction
    title: "Introduction to ML in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to ML in BigQuery"]
  - url: https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/bigqueryml-syntax-create
    title: "The CREATE MODEL statement (BigQuery)"
    checked: 2026-12-10
    expect: ["The CREATE MODEL statement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A subscription retailer stores orders, payments and support contacts in BigQuery. The retention team wants a churn model that an analyst can rebuild every month without moving data into a notebook service. The data lead asks for the smallest reliable path: train inside BigQuery with SQL, report a quality metric the business can read, and score a table of current customers for a save offer campaign. The model must use only information known before the campaign date, and the team must be able to explain which columns the model used.
:::

## What you need to know

### Why BigQuery ML fits tabular work

A model in BigQuery ML is trained where the table already lives, so the team avoids exporting rows to another service for a first version. The CREATE MODEL statement creates a model resource inside a dataset, and the same SQL dialect then scores new rows with ML.PREDICT. That close fit matters for analysts who control permissions, partitions and query cost in one place. It also keeps the training data under the same dataset controls as reporting queries, which simplifies audit questions about who could read customer rows during training.

The trade off is scope. BigQuery ML handles tabular and some other model types well, but it is not a general notebook for image pipelines or custom training loops. Start there when the task is a standard classification, regression or forecasting problem over BigQuery tables and the team values a short SQL path. Move to a managed AutoML dataset or a custom training job only when the data type, feature logic or serving pattern does not fit the BigQuery ML model types. The exam often tests that boundary by describing data that already sits in BigQuery and a team that needs a defensible baseline quickly.

### The CREATE MODEL statement and its options

CREATE MODEL names the target model and can carry an OPTIONS clause that sets model_type and input_label_cols. For a binary churn problem, a logistic regression model predicts the probability of the churned label, while for a numeric target such as days until cancellation a linear regression model predicts a value. The SELECT query that follows the AS keyword supplies training rows, so feature choice is visible in SQL rather than hidden in a notebook cell. Columns you do not want the model to use should be excluded from that query or handled through the documented options for the model type you choose.

Read the options as a contract. input_label_cols names the label the model learns to predict, and that column must not also be passed as a predictive feature at scoring time. Split options and other type specific settings belong to the model family, so check the syntax page for the exact family you use instead of copying settings from a different model type. If CREATE OR REPLACE MODEL replaces an existing model with the same name, downstream queries that depended on the old model now score with a new one. In production work that replacement should be deliberate, versioned in your change record and tested before campaign use.

### Evaluating and reading training information

Training loss alone does not tell the retention team whether the model helps. ML.EVALUATE scores the model against a table and returns metrics for the model type, and ML.TRAINING_INFO exposes training statistics that help you see convergence and loss during training. For classification, read precision, recall and related threshold based metrics together with the business cost of a false alarm and a missed churner. A model that catches many churners but flags half the customer base may waste save offers, while a precise model that misses most churners may look cheap and still lose revenue.

Keep the evaluation table honest. Use rows the model did not train on, ideally customers from a later period than the training window, so the metric estimates performance on future campaigns rather than memorised rows. Join labels with the same point in time rule used in training, for example churn observed within a fixed window after the feature date. If ML.EVALUATE and the campaign result disagree, inspect that join first. Many disappointing models are not weak algorithms at all. They are trained or scored with features that leak the outcome, labels joined at the wrong date, or a test set drawn from the same customers and same week as training.

## How it works in practice

The analyst builds the training table with a fixed feature date, trains a logistic regression model, evaluates it on a later cohort, then scores current customers. Every step is one SQL statement, which makes peer review straightforward.

```sql
CREATE OR REPLACE MODEL `retail_ml.churn_model`
OPTIONS (
  model_type = 'LOGISTIC_REG',
  input_label_cols = ['churned']
) AS
SELECT
  customer_id,
  tenure_months,
  orders_90d,
  support_contacts_90d,
  churned
FROM `retail_ml.customer_features`
WHERE feature_date < DATE '2026-09-01';

SELECT *
FROM ML.EVALUATE(MODEL `retail_ml.churn_model`,
  (SELECT * FROM `retail_ml.customer_features`
   WHERE feature_date >= DATE '2026-09-01'));

SELECT customer_id, predicted_churned, predict_churned_probs
FROM ML.PREDICT(MODEL `retail_ml.churn_model`,
  (SELECT * FROM `retail_ml.current_customers`));
```

Run the statements in order and keep the outputs with the change ticket. The training SELECT fixes the feature list, so a reviewer can see that customer_id is carried for joining results and that the label is the final column. Evaluation uses a September feature date while training stopped before September, which tests the model on later rows. The prediction query returns a label and a probability list for each current customer, so the campaign team can rank customers by probability instead of treating every flag as equal. If the model must be refreshed monthly, wrap the feature table build and the CREATE MODEL statement in a scheduled query and record each run date beside the model name in use that month.

### Comparison

| Choice | Use it when | Watch out for |
| --- | --- | --- |
| Logistic regression | Binary outcome such as churned or not churned | Threshold choice and class imbalance |
| Linear regression | Numeric outcome such as days to cancellation | Outliers and skewed targets |
| ML.EVALUATE on later rows | You need an honest quality estimate | Labels joined at the wrong date |
| ML.PREDICT on a table | Batch scoring of many customers | Features that were not available at training time |

The table is the decision the analyst repeats each month. Pick the model family from the label type, prove quality on later rows, and only then score the campaign table. Reversing that order produces a fluent report attached to a model nobody has tested on future data.

:::warning Common pitfalls
- Training and evaluating on the same rows, then reporting the training fit as expected campaign quality.
- Including a column that is recorded only after churn, such as a cancellation reason, as a training feature.
- Replacing the production model with CREATE OR REPLACE MODEL before anyone evaluates the replacement.
- Treating the predicted label as final and ignoring the probability that ranks save offer priority.
- Letting customer_id or another identifier dominate the feature list when it carries no generalisable signal.
:::

:::exam-lens Exam focus
- Choose a BigQuery ML model type from the label type in the stem.
- Use ML.EVALUATE on held out rows and read metrics for the model family.
- Spot leakage when a feature would not exist at prediction time.
- Score many rows with ML.PREDICT and rank by predicted probability.
- Recognise when data already in BigQuery makes BigQuery ML the low code path.
:::

## Summary

- BigQuery ML trains models from SQL over BigQuery tables.
- CREATE MODEL options set model type and label columns.
- ML.EVALUATE tests the model on held out rows.
- ML.PREDICT scores tables and returns probabilities.
- Later period evaluation gives a more honest estimate.

### Case evidence and decision

The platform team’s review packet adds useful evidence: feature tables refresh nightly, training jobs run weekly, and the same customer identifier appears in both batch scoring and an online endpoint. The team initially blames model drift because the newest evaluation score is lower. That explanation is plausible, but the timeline shows a schema migration began two days before the score fell. A field called `monthly_spend` changed from dollars to cents in one producer while retaining its name. The model now sees values roughly one hundred times larger for that source. This is a data contract failure, not evidence that the model suddenly forgot the task. Compare distributions by producer and date, then restore a canonical unit and record the transformation. A second possibility is a genuine change in customer behavior. Resolve the competition by checking unaffected features and a stable, independently measured cohort. If only the migrated field shifts abruptly, repair the contract and rerun evaluation before retraining. Preserve the old model and data snapshot so the comparison remains reproducible.

:::predict Which evidence best separates model drift from a changed input contract when the score falls immediately after the spend field migration?
The producer and date stratified feature distribution shows a hundredfold shift isolated to the migrated producer, indicating a unit contract break. Retraining first would hide the defect.
:::
