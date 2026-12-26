---
id: dbmlp-l-2.8
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.8]
lang: en
title: Monitor inference quality and serving health
summary: Use inference tables to follow model behavior and endpoint telemetry to diagnose availability, latency, throughput, and errors.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/lakehouse-architecture/deployment-guide/observability
    title: Design observability strategy
    checked: '2026-12-19'
    expect: ["Endpoint health", "Inference tables", "latency, and throughput"]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-requests-responses
    title: Log requests and responses on custom model serving endpoints
    checked: '2026-12-19'
    expect: ["request and response", "inference tables"]
  - url: https://docs.databricks.com/aws/en/machine-learning/concepts/ml-lifecycle
    title: Machine learning lifecycle
    checked: '2026-12-19'
    expect: ["ground truth", "prediction quality metrics"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A retail company's recommendation endpoint remains available, but customer complaints increase because new products receive poor rankings. At the same time, a separate dashboard reports high request latency during a promotion. The model owner needs to distinguish prediction quality trends from serving infrastructure problems and use the correct evidence for each incident.
:::

## What you need to know

### Inference records show what the model saw and returned

An inference table can log model requests and responses for analysis. Those records can support debugging, behavior monitoring, and later evaluation when ground-truth labels become available. An inference record should retain enough context to identify the model version, request time, relevant inputs, and prediction. It should not retain fields with no monitoring or operational purpose.

Prediction and outcome are different data. A model may return a probability or ranking score today, while a verified purchase or complaint arrives later. Join labels back to the original prediction using a stable observation identifier and an explicit time policy. If labels are delayed, report both the measurement window and label coverage. A changing label population can make a quality trend difficult to compare.

Analyze trends by time and selected feature slices. Overall quality may hide a drop for a new product category or customer segment. Use the measure that matches the prediction task and decision. For ranking, use a ranking or retrieval measure that reflects the recommendation objective. For classification, consider thresholded and probability-based measures according to how the score is consumed. Compare the candidate and baseline on the same eligible records.

### Endpoint health describes the serving system

Serving observability covers endpoint availability and health, invocation counts, latency, throughput, model version usage, and errors. Infrastructure signals such as CPU and memory usage can help explain capacity problems. These metrics answer whether the endpoint can handle requests reliably and within service expectations. They do not prove that the model's predictions remain useful.

Separate latency percentiles from an average when tail behavior matters to users. Track the request rate and errors alongside latency to distinguish overload, dependency failures, and bad input payloads. A stable request rate with rising latency and resource pressure suggests a capacity or model execution problem. A spike in errors with normal resource use may instead point to request schema or model loading failures. Review the endpoint logs and deployment history before changing model weights.

An endpoint can be healthy while model quality degrades because the world or input data changes. It can also be statistically sound while the serving endpoint is unavailable. Use separate dashboards and alert routes for model-quality monitoring and platform health, then correlate them during an incident. This avoids an unnecessary retraining job when the actual problem is a serving capacity limit.

### Monitor the lifecycle across model versions

Inference records should identify the model version used to create each prediction. When traffic is split between versions, analyze the versions separately. If a candidate model receives only a small portion of traffic, compare the affected records with comparable traffic sent to the current model. A raw aggregate across versions can hide a regression in the candidate or make a rollout appear better because its traffic mix changed.

For a batch model, the pipeline already reads input rows and writes prediction outputs to governed tables. Retain the run ID, model version, scoring time, and an observation key for later joins. For online serving, request and response logging can supply the inference table. Apply access controls and retention to those tables because inputs can contain sensitive information. Sampling or minimizing logged columns may be needed to meet performance and governance requirements.

Define what happens when ground truth is unavailable. Input and prediction distribution changes can provide early warning, but they are not equivalent to measured quality. A product manager or model owner may need to wait for labels or use a separate outcome feed. Mark quality as unavailable instead of substituting predicted labels for actual outcomes.

| Signal | Evidence source | Operational interpretation |
|---|---|---|
| Prediction distribution | Inference table | Model outputs are changing; investigate inputs and version mix |
| Labeled quality trend | Inference table joined with outcomes | Model usefulness for an evaluated population |
| Request latency and throughput | Serving invocation metrics | User-facing speed and capacity |
| Endpoint errors and health | Serving endpoint telemetry | Availability, request failures, or deployment problems |
| CPU and memory usage | Serving infrastructure metrics | Resource pressure or inefficient execution |
| Model version traffic | Endpoint configuration and inference records | Effect of rollout and candidate exposure |

### Create alerts for symptoms that have clear owners

An alert for high latency should use the service objective and a time window that avoids unnecessary paging for short noise. An alert for model quality should require enough labeled records and should identify the model version and population. A drift alert can be useful before labels arrive, but it should route to an owner who can investigate data and model behavior. Keep the thresholds and response procedure documented.

When an alert fires, check the newest deployment, endpoint configuration, request rate, error rate, and model version. For quality changes, check label coverage, input completeness, and key slices. Decide whether the action belongs to platform operations, data engineering, or model development. Preserve the request or run references needed to reproduce the issue, subject to the approved data retention policy.

## How it works in practice

During a promotion, the retail endpoint's p95 latency rises while traffic triples. Operations checks endpoint health, request rate, errors, and resource metrics. The endpoint remains available, but resource pressure and latency rise together. The incident is routed to the serving owner to check scaling configuration and workload capacity. Retraining would not address the immediate service issue.

Separately, the model dashboard shows lower recommendation engagement for newly introduced product categories. The owner checks that the inference table has the correct model version, that outcome labels are mature, and that the compared periods have similar label coverage. The team examines those categories and compares the candidate against the current version on a consistent evaluation set. It may adjust data or retraining only after diagnosing the cause.

```sql
SELECT
  model_version,
  date_trunc('DAY', request_time) AS scoring_day,
  COUNT(*) AS predictions,
  AVG(CASE WHEN purchased_within_7d THEN 1.0 ELSE 0.0 END) AS purchase_rate
FROM main.monitoring.recommendation_inference
WHERE label_available = true
GROUP BY model_version, date_trunc('DAY', request_time)
ORDER BY scoring_day DESC;
```

The table and column names are illustrative. A production query must use the actual inference-table schema and a defined label maturity policy. The team validates that the metric is computed only for rows with an observed outcome and that the denominator is comparable across model versions.

The incident review records the endpoint's deployment version, latency trend, request load, and any model-quality change separately. The response may be a compute configuration change, an endpoint rollback, a feature data repair, or a new training candidate. Choosing based on the observed symptom avoids confusing service reliability with model performance.

:::predict A deployment doubles request latency. The fraction of completed predictions judged correct is unchanged, but client timeouts have tripled. Is the unchanged score enough to keep expanding traffic?
Pause expansion and examine latency and timeouts by version. The quality calculation excludes requests that timed out and therefore cannot establish that users still receive timely predictions.
:::

:::warning Common pitfalls
- **Treating a healthy endpoint as a healthy model.** Review prediction quality and labeled outcomes separately.
- **Treating a poor metric as an endpoint problem.** Check endpoint telemetry and model-quality evidence independently.
- **Using predictions as ground truth.** Join actual outcomes and show label maturity and coverage.
- **Aggregating across multiple served versions.** Preserve model version in records and compare versions separately.
- **Alerting on small or stale labeled samples.** Include data sufficiency and refresh checks in quality alerts.
- **Logging unnecessary sensitive request fields.** Minimize inputs and govern access and retention for inference tables.
:::

:::exam-lens Exam focus
- Distinguish model quality trends from serving health and infrastructure metrics.
- Use inference tables for prediction analysis and later outcome-based evaluation.
- Interpret latency, request rate, error rate, CPU, and memory as endpoint signals.
- Segment monitoring by time, model version, and relevant features.
- Design alert rules with label coverage, data volume, thresholds, and ownership.
:::

## Summary

- Inference tables preserve request and response evidence for monitoring and investigation.
- Ground-truth outcomes may arrive later and must be joined with explicit coverage rules.
- Serving telemetry measures availability, request volume, latency, errors, and resource behavior.
- A good endpoint does not guarantee useful predictions, and a good model does not guarantee endpoint health.
- Model version and feature slices help explain quality changes.
- Route alerts to the owner who can address the evidence behind the symptom.
