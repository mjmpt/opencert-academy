---
id: dbmlp-l-2.8b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.8]
lang: en
title: Connect inference records to delayed model quality
summary: Use logged requests, predictions, and later labels to measure production quality without confusing delayed outcomes with model errors.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-requests-responses
    title: Inference tables for model serving
    checked: '2026-12-19'
    expect: [request and response, inference tables]
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/data-quality-monitoring/data-profiling
    title: Data profiling
    checked: '2026-12-19'
    expect: [inference tables, model quality]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A subscription company uses a churn model to offer retention discounts. The model returns a score immediately, but the customer outcome is known only after several weeks. The operations dashboard shows that recent predictions are logged, yet the quality chart is empty. The ML lead must connect inference records to matured outcomes and avoid interpreting incomplete labels as model failure.
:::

## What you need to know

### Inference tables preserve request and response evidence

Model serving inference tables capture request and response data for supported endpoints. They let a team inspect what was sent to a model and what it returned. This record can support debugging, usage analysis, and downstream quality monitoring. It does not automatically supply the correct business label or guarantee that every request has a label.

Design the record so that requests can be joined to outcomes. A stable application identifier or event key is often needed. Avoid joining on approximate timestamps alone when a unique key is available. If identifiers contain personal or sensitive information, use the organization's approved access controls, retention limits, and data minimization practices. Monitoring data has governance requirements because request payloads may contain sensitive fields.

Confirm what is logged, where the table is stored, who can query it, and how the table is maintained. The endpoint's supported inference logging behavior and permissions are configuration concerns. A query that works for an administrator may fail for the monitoring job identity if it lacks access to the table or label source. Grant only the permissions needed for the pipeline.

### Labels have a maturity period

Many outcomes arrive later than predictions. A default, fraud outcome, churn event, or delivery completion may take days or weeks to confirm. If the monitoring job evaluates recent predictions before labels mature, it may count missing outcomes incorrectly or create a misleading quality trend. Define an observation delay based on the business process and the source system's finalization behavior.

Separate the prediction timestamp from the label event timestamp. The prediction says when the model acted. The label timestamp says when the outcome became available or was finalized. A backfilled label can update an earlier cohort. Decide whether the analysis groups by scoring time or label time, and document that choice. For model quality by serving date, join mature labels back to the original prediction cohort.

Use a reproducible label definition. A team may define churn as account closure within a fixed horizon, but the definition should handle reactivation, incomplete records, and accounts that have not yet reached the horizon. Exclude immature observations from quality denominators rather than counting them as negative cases. Keep an explicit label status such as pending, finalized, or excluded if the source system provides one.

### Quality trends need context and slices

Aggregate metrics can hide a regression in a specific segment. Compare quality by model version, meaningful feature slice, geography, product, or channel when those segments have sufficient observations. Avoid creating so many slices that random variation looks like a real alert. Keep a minimum cohort size and explain the segment's operational meaning.

Data profiling can compute metrics over time windows and compare distributions or model outcomes. Configure the profile to use a suitable timestamp and label column. Verify that the inference data contains the columns required by the metric definitions. If a custom quality measure is needed, document its formula and null handling. A monitoring query should be repeatable for the same input snapshot.

Do not treat input drift as measured model quality. Drift can be available before labels, but it does not tell whether the predictions are correct. Conversely, quality can change even when input distributions look stable, for example after a label process change or a decision policy update. Monitor both signal classes and state what each one measures.

| Data field or measure | Meaning | Operational question |
|---|---|---|
| Request timestamp | When the model received the input | Which serving cohort produced this prediction? |
| Model version | Which model generated the response | Did a release change quality or latency? |
| Prediction | Model output before outcome is known | What did the system decide at the time? |
| Label and label timestamp | Observed outcome and its availability | Is this cohort mature enough to evaluate? |
| Feature slice | Segment used to group records | Is a specific population affected? |

## How it works in practice

The data owner maps each serving request to a stable case identifier and documents the inference table's retention and access policy. A scheduled pipeline reads a bounded time range of inference records and joins them to finalized outcomes. It filters out records that have not reached the outcome horizon. It records both the scoring date and the label finalization date for audit.

```sql
SELECT
  i.model_version,
  DATE(i.request_time) AS scoring_day,
  i.region,
  COUNT(*) AS mature_cases,
  AVG(CASE WHEN i.prediction = o.actual_outcome THEN 1.0 ELSE 0.0 END) AS accuracy
FROM inference_records AS i
JOIN finalized_outcomes AS o
  ON i.case_id = o.case_id
WHERE o.finalized_at <= current_timestamp()
  AND i.request_time < current_timestamp() - INTERVAL 30 DAYS
GROUP BY i.model_version, DATE(i.request_time), i.region;
```

The query is illustrative. The label horizon, join key, metric, timestamp semantics, and interval must match the business definition. A binary accuracy measure may be unsuitable for an imbalanced task. The model owner may instead evaluate recall at a review capacity, calibration, or a cost-weighted measure. The definition and threshold should be approved by the business owner.

The monitoring job compares mature cohorts across model versions and segments. It includes counts beside the metric so users can see sample size. It also checks for duplicate case identifiers, missing labels, and unexpected version values. If an outcome source changes its status codes, the pipeline fails a data-quality check rather than silently treating new codes as negative outcomes.

An alert for quality regression links to the affected cohort, the model version, count, label maturity, and owner. The first responder checks whether the label feed is delayed, whether the segment has enough volume, and whether a deployment or policy change occurred. Retraining is considered after this diagnosis, not triggered by an empty chart alone.

:::predict A parcel received two predictions before delivery. A join on parcel ID returns the same final delivery event twice. Is dropping one row safe?
First define the evaluation unit. Both rows may be valid for a per-prediction score. For the estimate shown at dispatch, select the prediction actually shown at that point and keep its version and timestamp.
:::

```oca-lab
{
  "id": "dbmlp-2.8b-review",
  "type": "branch",
  "title": "Follow delayed outcomes",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The dispatch screen showed the first prediction. A revised prediction arrived an hour later. Which estimate should measure the dispatch promise?",
      "choices": [
        {
          "label": "Keep whichever prediction is closer to delivery.",
          "verdict": "avoid",
          "outcome": "The score benefits from hindsight.",
          "explain": "Selecting by observed error uses the outcome to decide which prediction counts."
        },
        {
          "label": "Use the recorded screen event to select the first prediction.",
          "verdict": "best",
          "outcome": "The score evaluates the original promise.",
          "explain": "The later prediction used information unavailable when the customer saw the estimate.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Some delivered parcels have two identical copies of the final event after a retry. What should happen before scoring?",
      "choices": [
        {
          "label": "Check event IDs and keep one copy of each confirmed duplicate.",
          "verdict": "best",
          "outcome": "Each dispatch contributes once.",
          "explain": "Duplicate outcome rows would otherwise give retried deliveries more weight."
        },
        {
          "label": "Keep both copies because the event arrived twice.",
          "verdict": "avoid",
          "outcome": "Retried parcels count twice.",
          "explain": "The retry records a second transmission of one delivery."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating missing recent labels as bad predictions.** Exclude or mark immature outcomes.
- **Joining on a loose timestamp.** Use a stable key and validate duplicates.
- **Grouping quality only by current model version.** Retain the version that generated each prediction.
- **Using input drift as a substitute for outcome quality.** They answer different questions.
- **Ignoring sensitive request data.** Apply access, retention, and minimization controls.
- **Reporting a metric without cohort counts.** Include denominator and label maturity evidence.
:::

:::exam-lens Exam focus
- Explain how inference tables support request and response analysis.
- Distinguish scoring time from label availability time.
- Exclude immature labels from quality calculations.
- Analyze quality by model version and meaningful slices with sufficient samples.
- Separate feature drift from measured prediction quality.
:::

## Summary

- Inference records support debugging and downstream evaluation when they contain joinable context.
- Delayed outcomes require an explicit maturity window and label definition.
- Quality cohorts should be grouped by prediction time and model version.
- Counts, slices, and data-quality checks make trends interpretable.
- Drift is an early signal, not proof that model outcomes are wrong.
