---
id: pmle-l-1.1b
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-1.1]
lang: en
title: "Choosing among BigQuery ML model types and tuning options"
summary: "Model family follows the shape of the business output. Each family uses its own OPTIONS settings. Time based splits suit forecasting and churn tasks. Query cost control applies to training statements. Keep a model that beats a simple baseline."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/bigqueryml-syntax-create
    title: "The CREATE MODEL statement (BigQuery)"
    checked: 2026-12-10
    expect: ["The CREATE MODEL statement"]
  - url: https://docs.cloud.google.com/bigquery/docs/model-overview
    title: "Model creation workflow in BigQuery ML (Google Cloud)"
    checked: 2026-12-10
    expect: ["Model creation workflow"]
  - url: https://docs.cloud.google.com/bigquery/docs/best-practices-costs
    title: "Estimate and control costs in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["Estimate and control costs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A logistics company has three requests in one sprint. Dispatch wants to forecast daily order volume per depot, operations wants to group delivery addresses into service zones, and the finance team wants a price model from historical quotes. The data lead can satisfy all three inside BigQuery, but picks the wrong tool when every request becomes a logistic regression. She needs a short rule for matching label type and data shape to a BigQuery ML model family, plus a tuning habit that stays cheap enough for a monthly rerun.
:::

## What you need to know

### Match the model family to the task

Forecasting a numeric series over time, clustering rows without labels, and predicting a numeric price are different tasks, and BigQuery ML exposes different statement families for them. A forecasting model learns from a time series keyed by the entity you forecast for, a clustering model groups rows by similarity in the selected columns, and a regression model predicts a number from features. Classification predicts a category. The exam stem usually hides the family choice inside the output the business wants: a count per day, a segment name, a price, or a yes or no decision. Name that output first and the model family follows.

Remote and imported models extend the same SQL surface. A remote model references a model deployed elsewhere, while an imported model brings a trained model into BigQuery for inference. Those options matter when a specialised model already exists and the team only needs SQL scoring over BigQuery tables. They do not remove the need to test quality on representative rows. Whether the model was trained by CREATE MODEL, imported, or referenced remotely, ML.PREDICT style scoring still requires that input columns match what the model expects at inference time.

### Options, splits and cost control

Each model family accepts its own OPTIONS settings, and copying settings across families is a common source of failed statements. Read the syntax page for the family in use, set the label and split behaviour you intend, and keep the training query small enough to review. A time based split trains on earlier rows and evaluates on later rows, which suits forecasting and churn work where the future must be predicted from the past. A random split can flatter a model when rows from the same customer or depot appear on both sides and the model learns entity specific patterns instead of general rules.

BigQuery charges follow the work a query processes, so training statements deserve the same cost discipline as reporting queries. Select only needed columns, filter to the training window, and dry run or estimate large training queries where the workflow allows it. Partitioned and clustered tables can reduce bytes scanned when filters align with the partition and cluster keys. The cost page for BigQuery stresses estimating and controlling query cost, and that advice applies with extra force to CREATE MODEL statements that scan a full feature table. A model that costs more to retrain than the campaign earns is a design failure even when its metrics look strong.

### Tuning without a tuning department

Automatic tuning and manual options both exist across BigQuery ML workflows, and the console path exposes tuning choices for supported model types. Treat tuning as a small controlled experiment: change one meaningful setting at a time, evaluate on the same held out rows, and keep the setting only when the held out metric improves enough to justify the added complexity. Record the model family, the options, the training window and the evaluation result beside the model. Without that record, next month nobody can tell whether a better score came from better data, different options, or a luckier split.

Stop tuning when the metric that matters stops improving. Extra complexity that raises a training score but not the held out evaluation buys operational risk for no business gain. For clustering, quality has no label based accuracy, so judge segments by stability across windows and by whether operations can act on the groups. For forecasting, compare against a simple baseline such as the recent average for the same depot and weekday. If a complex model cannot beat that baseline on later data, the honest answer is to fix the data or choose the simpler model, not to add more options.

## How it works in practice

The data lead writes one training statement per request, each with the family that matches the output. The forecast statement shows the shape clearly because the time column and the series key must be explicit.

```sql
-- Forecast daily orders per depot for the next 30 days.
SELECT *
FROM ML.FORECAST(
  MODEL `logistics_ml.order_forecast`,
  STRUCT(30 AS horizon, 0.8 AS confidence_level));

-- Train a numeric price model from closed quotes.
CREATE OR REPLACE MODEL `logistics_ml.price_model`
OPTIONS (model_type = 'LINEAR_REG',
         input_label_cols = ['final_price']) AS
SELECT
  route_distance_km,
  weight_kg,
  service_band,
  final_price
FROM `logistics_ml.closed_quotes`
WHERE quote_date >= DATE '2026-01-01';
```

The FORECAST call asks for a 30 day horizon at a stated confidence level, so dispatch receives a range rather than a single brittle number. The price model uses linear regression because final_price is numeric, and the training window starts on a fixed date so the team can reproduce the same rows later. After each statement, evaluate on a later window and store the metric and options in the model change record. If the forecast cannot beat a recent average baseline for the same depot, keep dispatch on the baseline and investigate missing depot calendars or holiday effects before adding model complexity.

### Comparison

| Business output | Model family to consider | Quality check |
| --- | --- | --- |
| Yes or no decision | Classification model | Precision and recall on later rows |
| Numeric prediction | Regression model | Error on later rows against a baseline |
| Daily volume over time | Forecasting model | Later period error versus a simple average |
| Segments without labels | Clustering model | Stable and actionable groups across windows |
| Score from an existing model | Remote or imported model | Input columns match model expectations |

Use the output shape as the sorting test. A numeric label points to regression or forecasting, a category points to classification, and an unlabeled grouping request points to clustering. The family choice comes before any tuning discussion in a sound design.

:::warning Common pitfalls
- Using classification syntax for a numeric target, or regression syntax for a segment request with no label.
- Random splits that put the same customer or depot on both sides and inflate the estimate.
- Tuning many options at once, so nobody can tell which change helped or hurt.
- Scanning a full feature table for every retrain when a filtered window would train the same model.
- Keeping a complex forecast that cannot beat a recent average baseline on later data.
:::

:::exam-lens Exam focus
- Match label type to the BigQuery ML model family.
- Prefer time based splits for forecasting and churn style tasks.
- Control query cost before large CREATE MODEL statements.
- Judge tuning on held out rows with one change at a time.
- Recognise remote and imported models as SQL inference options.
:::

## Summary

- Model family follows the shape of the business output.
- Each family uses its own OPTIONS settings.
- Time based splits suit forecasting and churn tasks.
- Query cost control applies to training statements.
- Keep a model that beats a simple baseline.

### Case evidence and decision

In the change review, the platform owner reports that endpoint latency rose after a new model version, while request volume and machine type stayed stable. The first explanation is insufficient capacity. That can be true during a traffic increase, but the traffic graph is flat and the new version has a larger serialized artifact. The second explanation is a slow dependency or changed preprocessing path. Compare the same representative request against both versions, inspect preprocessing duration separately from prediction duration, and check whether the endpoint serves the intended model and machine configuration. Do not scale blindly: added replicas can raise cost while leaving a slow feature lookup untouched. The controlled resolution is to retain a known-good version, run a small measured comparison, and identify which stage accounts for the added time. If preprocessing is responsible, restore the compatible feature path; if prediction time dominates and the load test reproduces it, select a suitable serving configuration and verify latency and resource use again. Record the version, request shape, and measured stages in the change ticket.

:::predict A release review shows flat request volume but longer p95 latency after a model update. What should the administrator compare before scaling?
Compare preprocessing and prediction duration for the same representative request across the old and new versions. This distinguishes a feature path regression from capacity pressure.
:::

```oca-lab
{
  "id": "pmle-11b-endpoint-review",
  "title": "Endpoint latency change review",
  "type": "branch",
  "start": "triage",
  "nodes": {
    "triage": {
      "id": "traffic",
      "prompt": "The model release increased p95 latency. Request volume is flat, but preprocessing time was not recorded. What is the next diagnostic step?",
      "choices": [
        {
          "label": "Add replicas immediately because any latency rise proves saturation.",
          "verdict": "avoid",
          "outcome": "The change adds cost without identifying the slow stage.",
          "explain": "Traffic is unchanged and no utilization evidence indicates saturation. Measure the request path before changing capacity."
        },
        {
          "label": "Measure preprocessing and prediction separately on the same request for both versions.",
          "verdict": "best",
          "outcome": "Stage-level timings are now available.",
          "explain": "The flat traffic evidence weakens a capacity-only explanation. Separating stages tests whether the new feature path or prediction call accounts for the added latency.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "id": "config",
      "prompt": "The comparison shows prediction duration is stable, while the new version spends most added time on a bureau lookup. What should the change owner do?",
      "choices": [
        {
          "label": "Inspect the lookup contract and restore the approved bounded feature path, then remeasure.",
          "verdict": "best",
          "outcome": "The identified regression is addressed and verified against the same request.",
          "explain": "The stage comparison localized the delay to feature retrieval. Fixing and remeasuring that dependency directly tests the evidence."
        },
        {
          "label": "Increase accelerator size and keep the lookup unchanged.",
          "verdict": "avoid",
          "outcome": "The slow lookup remains in the request path.",
          "explain": "The model prediction stage is stable, so larger prediction hardware does not target the measured bottleneck."
        }
      ]
    }
  }
}
```
