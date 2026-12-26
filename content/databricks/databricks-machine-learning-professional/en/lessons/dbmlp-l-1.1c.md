---
id: dbmlp-l-1.1c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.1]
lang: en
title: Score Spark ML models in streaming and online paths
summary: Distinguish micro-batch Spark scoring from synchronous serving, and define retry-safe boundaries for streaming predictions.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/structured-streaming/foreach
    title: Use foreachBatch to write to arbitrary data sinks
    checked: '2026-12-19'
    expect: [foreachBatch, micro-batch, at-least-once]
  - url: https://docs.databricks.com/aws/en/machine-learning/concepts/ml-lifecycle
    title: Machine learning lifecycle
    checked: '2026-12-19'
    expect: [Real-time serving, Batch inference]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A utility company scores smart-meter readings as they arrive. The analytics team needs a continuous stream of predictions for operational dashboards. A separate customer application needs an immediate response to an individual request. Both paths use the same trained model, but the team must avoid running a Spark job for each customer click.
:::

## What you need to know

### Streaming scoring is still a Spark data pipeline

Streaming scoring processes an unbounded input as a sequence of micro-batches or with a supported real-time execution mode. It is not simply a repeated notebook run. The job reads a streaming DataFrame, applies supported transformations, and writes prediction rows to a durable sink. Checkpointing stores progress for recovery. The query’s trigger and processing semantics determine when data is processed, while the model supplies predictions for each input row.

A fitted Spark `PipelineModel` can be used to transform data through its learned stages. The input schema must continue to meet the model’s expectations. A new sensor field with a changed type, an unknown category, or a missing required column can stop scoring. Validate the incoming schema and invalid-value policy before applying the model. Monitor empty input intervals and late or duplicated events as properties of the stream, not as model accuracy issues.

When a required operation is not supported directly on a streaming DataFrame, `foreachBatch` provides a batch DataFrame and batch ID for each micro-batch. This lets a function reuse batch operations on each piece of the stream. It also introduces retry obligations. The same batch may be processed again after a failure, so an output operation must be idempotent or deduplicate by a stable batch identifier. Treat errors carefully. A swallowed exception can make the query appear successful while dropping or duplicating predictions.

### Batch prediction and online prediction are different interfaces

Batch inference scores a bounded set of rows and writes results for downstream analysis or applications. It suits scheduled forecasts, backfills, and large scoring volumes. Streaming inference keeps a query running and handles newly arriving records. It suits ongoing event processing where predictions can be written to a table or another sink. Neither mode guarantees a synchronous response to an application request.

Real-time serving deploys a model behind a request-response endpoint. The caller sends one input payload and receives a prediction. This path has different operational requirements: request validation, latency, endpoint health, authentication, traffic handling, and model environment startup. A Spark streaming query should not be started and stopped for each online call. That adds scheduling and compute overhead and does not provide a clean request-response contract.

Training and serving can use the same registered model artifact, but they remain separate execution paths. Decide what handles feature lookup, how the input signature is enforced, where each path writes its output, and how the model version is updated. If the streaming job and endpoint use different versions, record that fact and monitor them separately. Version consistency is an explicit release decision, not an automatic consequence of sharing a model name.

### Design a stream that can recover safely

The checkpoint location belongs to the streaming query and should remain stable across normal restarts. Deleting or changing it can alter what data the query considers complete. A new checkpoint may restart batch identifiers. If those identifiers are used to make writes idempotent, the application identity must also be managed so a new query is not mistaken for an already committed batch.

Keep the micro-batch function bounded. Do not collect an unbounded DataFrame to the driver. Apply the model transformation on the batch DataFrame and write distributed results to an appropriate sink. A `foreachBatch` callback can receive an empty DataFrame, so it should handle that case without failing. If a callback writes to several destinations sequentially, latency increases and a partial write can leave sinks inconsistent. Prefer separate streaming writers where the supported sink design allows it.

Operational monitoring should distinguish pipeline health from model quality. Query progress and failures indicate the streaming job’s execution state. Prediction distributions, labels, and evaluation metrics indicate model behavior. Endpoint latency and errors describe online serving health. The same incident may involve more than one layer, so connect the source event, model version, prediction output, and endpoint or pipeline logs where applicable.

| Path | Input boundary | Output behavior | Best fit |
|---|---|---|---|
| Batch inference | Bounded DataFrame | Writes a completed scoring result | Periodic scoring and backfills |
| Structured Streaming | Ongoing stream processed in batches or supported real-time mode | Continuously writes prediction events | Event-driven scoring pipelines |
| Model Serving endpoint | Individual request payload | Returns a prediction to the caller | Low-latency application decisions |

## How it works in practice

The utility company loads one versioned model for the stream. It uses `foreachBatch` only because the sink operation needs a batch writer. The callback applies the model to the micro-batch and uses the batch ID to make the destination write retry-safe. The output path and checkpoint should be configured for the environment. This fragment illustrates the boundary; it is not a complete deployment configuration.

```python
model = mlflow.spark.load_model(model_uri)
stream = spark.readStream.table("ops.raw_meter_events")

def score_batch(batch_df, batch_id):
    if batch_df.isEmpty():
        return
    scored = model.transform(batch_df)
    (scored.write
        .format("delta")
        .mode("append")
        .option("txnAppId", "meter-score-v4")
        .option("txnVersion", batch_id)
        .saveAsTable("ops.meter_predictions"))

query = (stream.writeStream
    .foreachBatch(score_batch)
    .option("checkpointLocation", checkpoint_path)
    .start())
```

The team verifies the output schema, prediction row count, checkpoint behavior, and duplicate handling before enabling the job. The function does not catch arbitrary exceptions and mark the batch complete. If an error occurs, the orchestration layer can retry the failed work using the same batch identity. If the checkpoint is deliberately replaced, the team also reviews the transaction application identifier and its deduplication semantics.

The customer application uses a Model Serving endpoint instead. It sends a request payload that matches the model’s input signature. It receives a prediction from the endpoint without waiting for the streaming query to process a new batch. The online path has its own endpoint health monitoring and release check. The streaming job remains responsible for durable event predictions and analytics.

:::predict Meter events arrive continuously for a dashboard, while a customer application needs an individual response. The streaming job writes durable Delta predictions with a checkpoint; the app must not wait for a new micro-batch. Which path should serve the app?
Use a Model Serving endpoint for the request-response path and retain the streaming query for durable event predictions. Validate the endpoint payload signature, health, and latency separately. Do not start a Spark job for each customer request.
:::

:::warning Common pitfalls
- **Starting a Spark job for each online request.** Use a request-response serving endpoint for synchronous decisions.
- **Treating `foreachBatch` as exactly-once by default.** It provides at-least-once writes unless the application makes its sink operations idempotent.
- **Moving a checkpoint without considering progress.** Checkpoint changes can alter restart and batch-ID behavior.
- **Collecting each micro-batch to the driver.** Keep scoring and writes distributed.
- **Assuming the model solves late events or duplicates.** Define those policies in the streaming pipeline.
- **Confusing endpoint errors with model drift.** Diagnose serving health and prediction quality with their respective signals.
:::

:::exam-lens Exam focus
- Distinguish batch, streaming, and real-time request-response scoring.
- Use a fitted model pipeline while respecting its input contract.
- Recognize `foreachBatch` retry and idempotency requirements.
- Place checkpoint and output responsibilities in the streaming pipeline.
- Monitor model quality separately from query and endpoint health.
:::

## Summary

- Streaming inference processes new rows through a persistent query, not a synchronous application request.
- A serving endpoint returns predictions directly to an application caller.
- `foreachBatch` exposes a micro-batch DataFrame and batch ID, with at-least-once write semantics.
- Retry-safe output needs idempotency, stable checkpoint handling, and explicit duplicate policy.
- Model version, schema, output, and health signals should be clear for each scoring path.
