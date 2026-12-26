---
id: pmle-l-4.1b
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-4.1]
lang: en
title: "Batch prediction for large offline scoring jobs"
summary: "Batch prediction scores stored data asynchronously. Outputs land in versioned tables or files. Completion and quality checks gate consumption. Batch and online can share one model version. Feature definitions must match across paths."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/get-batch-predictions
    title: "Get batch inferences from a custom trained model (Google Cloud)"
    checked: 2026-12-10
    expect: ["Get batch inferences from a custom trained model"]
  - url: https://docs.cloud.google.com/bigquery/docs/create-machine-learning-model
    title: "Create a machine learning model in BigQuery ML by using SQL (Google Cloud)"
    checked: 2026-12-10
    expect: ["Create a machine learning model in BigQuery ML by using SQL"]
  - url: https://docs.cloud.google.com/storage/docs/buckets
    title: "About Cloud Storage buckets (Google Cloud)"
    checked: 2026-12-10
    expect: ["About Cloud Storage buckets"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A retailer needs risk scores for forty million customer rows before a campaign, and a daily refresh for two million rows after that. The ML engineer rejects online endpoints for the backfill: the job has no interactive deadline and would need a small fleet of replicas to finish overnight. Batch prediction over stored data matches the shape. The design must cover input sources, output destinations, failure recovery and how batch results join back to customer records.
:::

## What you need to know

### When batch serving fits the problem

Batch prediction scores stored instances asynchronously and writes predictions to a destination your job defines, such as a BigQuery table or Cloud Storage objects, following the pattern in the batch inference documentation for custom trained models. It fits backfills, scheduled campaign scoring, nightly refreshes and any workload where results are consumed later by another process. The absence of an interactive deadline removes endpoint capacity pressure. Cost follows job size and duration rather than always on replicas, which usually wins for bursty offline work.

Batch and online serving can share one model version. The campaign team reads batch scores from a table each morning while the web service calls the same version online for interactive moments. That hybrid is common and healthy, provided both paths feed identical feature values. Divergence between batch features built in SQL and online features built in the application is a classic skew source. The design names one feature definition and proves both paths read it, or accepts a measured difference with monitoring attached.

### Inputs, outputs and job records

Batch inputs typically reference a dataset source in BigQuery or Cloud Storage with instances in the format the model expects. Keep the input query or manifest versioned beside the job, including the feature table version and row count. Outputs land in a destination with a partition or prefix per run, so a rerun never overwrites the previous run silently. Each run record carries the model version, input identifier, output location, row counts and timestamps. Downstream consumers join on keys from the input contract, so key discipline matters more than model mathematics at this stage.

Failure handling differs from online serving. A batch job can retry failed shards, resume from job state where the service supports it, and alert the owner when completion slips past the consumer deadline. Partial outputs must be labelled as partial, because a campaign that reads a half finished table makes decisions on missing customers. Incremental scoring for daily refreshes filters new or changed rows, with a periodic full rescore to catch drift in the incremental logic.

### Batch scoring inside BigQuery ML

When the model lives in BigQuery ML, ML.PREDICT over a table is the batch path in SQL form. It writes predictions as query results the team materialises into a scored table with the model version and run timestamp included as columns. That pattern keeps scoring beside the feature tables and avoids moving rows through application code. For models deployed on Agent Platform endpoints, BigQuery remote models and batch prediction jobs bridge the same idea from SQL. Either way, the scored output table is a production artefact with owners, retention and quality checks.

Quality checks for batch output mirror online checks at table scale: row count match against inputs, null prediction rate, score distribution against the previous run and key uniqueness. A distribution shift alarm on batch scores often catches feature pipeline failures before the business meeting does. The exam rewards recognising batch serving from stored data and absent deadlines, and rewards naming the output contract as part of the design.

## How it works in practice

For the BigQuery ML model, the nightly scoring step writes a versioned score table. The SQL materialises predictions with the run identifiers downstream teams need for joins and audits.

```sql
CREATE OR REPLACE TABLE `retail_ml.churn_scores_2026_10_01` AS
SELECT
  customer_id,
  predicted_churned,
  predict_churned_probs,
  'churn_model_v7' AS model_version,
  CURRENT_TIMESTAMP() AS scored_at
FROM ML.PREDICT(
  MODEL `retail_ml.churn_model`,
  (SELECT * FROM `retail_ml.current_customers`)
);
```

The destination table name carries the run date and the select list carries the model version and scoring timestamp, so any consumer table can state exactly which scores it used. After the statement, run the quality checks: compare input and output row counts, check for duplicate customer keys, and compare the mean predicted probability with the previous run. Load the campaign audience from this table at a stated hour, and keep the previous run table until the campaign closes for dispute handling. A failed check blocks consumption and pages the owner instead of letting a partial table reach the campaign tool.

Incremental batch scoring needs a correctness argument because daily deltas accumulate silent omissions. The team defines changed rows by updated timestamps and source keys, then reconciles counts daily: inputs selected, outputs written, keys matched and duplicates rejected. A weekly full rescore over the complete customer table bounds the damage from any incremental logic gap, and reconciliation differences between incremental and full outputs trigger investigation before the campaign reads either table. Output retention follows campaign needs: the score table used for a mailing stays immutable until disputes close, while working tables rotate by policy. Downstream joins guard on model version and scored timestamp columns, so a consumer cannot accidentally read a half landed partition from a failed run. Completion signals arrive through pipeline stage success and explicit quality checks, not through file presence alone. These habits sound clerical beside model mathematics, yet campaign economics turn on them. A model scoring the wrong customer set at perfect accuracy still wastes the mailing and misses the churners the budget was meant to catch. Batch serving design therefore ends with reconciliation arithmetic the finance team can audit.

### Comparison

| Shape | Online endpoint | Batch prediction |
| --- | --- | --- |
| Caller need | Immediate answer in a workflow | Result consumed later by a process |
| Cost driver | Replicas over time | Job size and duration |
| Deadline | Interactive latency budget | Completion before consumer time |
| Output | Response to the caller | Table or files for downstream joins |
| Failure mode | Timeout fallback per request | Shard retry and partial output labels |

The caller deadline selects the serving shape. Interactive decisions need endpoints. Stored data scoring with a later consumer needs batch jobs with versioned outputs and quality checks. Many systems run both shapes from one registered version.

### Incident review: resolve the competing explanations

The nightly scoring job completed, yet the finance dashboard has fewer rows than the source snapshot. Completion status alone cannot show whether records were filtered intentionally, rejected, or lost in a partial write. First compare source snapshot identity and row counts with the batch job input manifest. Then inspect job state, output location, schema, partition dates, rejected-row records and duplicate keys. A late-arriving partition is one explanation; a changed eligibility rule is another. Resolve them by reconciling counts by partition and applying the documented filter to a small sample. Do not publish a partially written destination just because the job reports success. Write to a run-scoped destination, validate completeness and uniqueness, then expose the output to consumers. Keep online and batch feature definitions aligned by checking transformations and timestamps, not only column names. A shared model version does not guarantee equivalent inputs. If the batch uses a stale feature snapshot, prediction differences may appear as model drift even though the serving artefact is unchanged. Record the model and data identities in the output metadata so downstream analysts can reproduce the score.

:::predict A batch run is marked complete but its output has fewer rows than the input manifest. Should consumers read it now?
No. Reconcile partitions, rejects and duplicate handling, validate the run-scoped output, and publish it only after completeness matches the declared batch contract. Job completion reports execution state, not business completeness.
:::

:::warning Common pitfalls
- Sizing an always on endpoint fleet for a bursty overnight backfill.
- Overwriting the previous score table so disputes cannot be reconstructed.
- Consuming partial batch output with no completion check.
- Different feature logic between the batch and online paths.
- No row count or distribution checks on the scored output.
:::

:::exam-lens Exam focus
- Choose batch serving for stored data without interactive deadlines.
- Version batch outputs with model and run identifiers.
- Label partial outputs and check completion counts.
- Keep batch and online feature definitions aligned.
- Run distribution checks on scored tables.
:::

## Summary

- Batch prediction scores stored data asynchronously.
- Outputs land in versioned tables or files.
- Completion and quality checks gate consumption.
- Batch and online can share one model version.
- Feature definitions must match across paths.
