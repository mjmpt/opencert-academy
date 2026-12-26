---
id: aip-l-4.3
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-4.3]
lang: en
title: "Monitoring GenAI applications: CloudWatch metrics, invocation logs, and anomaly detection"
summary: "Building full-stack observability for Amazon Bedrock runtime inference, Knowledge Bases ingestion, and Guardrails using CloudWatch metrics, invocation logs, and anomaly detection alarms."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-runtime-metrics.html
    title: "Monitor bedrock-runtime inference using CloudWatch metrics"
    checked: 2026-12-06
    expect: ["upfront reservation of input tokens", "Estimated Tokens Per Minute"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
    title: "Monitor model invocation using CloudWatch Logs and Amazon S3"
    checked: 2026-12-06
    expect: ["invocation logging is disabled", "Log entry format"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-bases-logging.html
    title: "Monitor knowledge bases using CloudWatch Logs"
    checked: 2026-12-06
    expect: ["PutDeliverySource API", "bedrock:AllowVendedLogDeliveryForResource permission"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-guardrails-cw-metrics.html
    title: "Monitor Amazon Bedrock Guardrails using CloudWatch metrics"
    checked: 2026-12-06
    expect: ["guardrails intervened", "ApplyGuardrail API"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Anomaly_Detection.html
    title: "Using CloudWatch anomaly detection"
    checked: 2026-12-06
    expect: ["ANOMALY_DETECTION_BAND metric", "two weeks of metric data"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise support application runs in production on `bedrock-runtime` with a Knowledge Base and Guardrails. Over the last week, users reported intermittent failures during morning peaks, finance flagged an unexpected jump in token consumption, and several new compliance PDFs failed to appear in search answers. The operations dashboard only graphs `Invocations` filtered by `ModelId` with a fixed threshold alarm, so it missed pre-validation errors, could not identify which IAM caller drove the token spike, and had no visibility into ingestion failures. You must design a monitoring architecture covering runtime metrics, model invocation logs, knowledge base vended logs, guardrail metrics, and anomaly detection.
:::

## What you need to know

### Bedrock runtime metrics and dimension nuances

The `bedrock-runtime.<region>.amazonaws.com` endpoint publishes inference metrics to Amazon CloudWatch under the `AWS/Bedrock` namespace. Core operational metrics include `Invocations`, `InvocationLatency`, `TimeToFirstToken` (for `ConverseStream` and `InvokeModelWithResponseStream`), `InvocationClientErrors`, `InvocationServerErrors`, `InvocationThrottles`, `InputTokenCount`, `OutputTokenCount`, `OutputImageCount`, `LegacyModelInvocations`, `EstimatedTPMQuotaUsage`, `CacheReadInputTokenCount`, and `CacheWriteInputTokenCount`.

Several counting rules directly affect incident triage and exam scenarios:

- **What `Invocations` counts.** `Invocations` includes requests to `Converse`, `ConverseStream`, `InvokeModel`, `InvokeModelWithResponseStream`, and OpenAI-compatible Responses and Chat Completions APIs on `bedrock-runtime` that Bedrock accepted for processing, including requests that later failed with client or server errors. It excludes throttled requests and requests rejected during input validation before processing begins.
- **Errors versus throttles.** `InvocationClientErrors` counts client-side failures, including requests rejected for exceeding a service quota. Those quota rejections are not counted as throttles. `InvocationThrottles` tracks system-throttled requests separately (never counted in `Invocations`, `InvocationClientErrors`, or `InvocationServerErrors`), and its count depends on your SDK retry behavior.
- **Quota estimation vs actual throttling.** `EstimatedTPMQuotaUsage` is an approximation. Throttling decisions rely on upfront reservation of input tokens plus `max_tokens`, so do not use `EstimatedTPMQuotaUsage` as the sole signal for quota capacity planning. Note also that `CacheReadInputTokenCount` tokens are billed at a reduced rate and do not count toward TPM quota, whereas `CacheWriteInputTokenCount` tokens do count toward TPM quota.
- **Dimension traps.** Bedrock publishes metrics both with and without `ModelId`. Requests failing before Bedrock determines the target model emit metrics without `ModelId`, so filtering by `ModelId` undercounts errors. Similarly, requests billed at a long-context rate publish under `ModelId + ContextWindow` (dimension value `1M`) as a subset of `ModelId`, not an additive series; subtract `ModelId + ContextWindow` from `ModelId` to isolate standard-context usage.

When model invocation logging is enabled, Bedrock also emits delivery health metrics under `AWS/Bedrock` (`Across all model IDs`): `ModelInvocationLogsCloudWatchDeliverySuccess`, `ModelInvocationLogsCloudWatchDeliveryFailure`, `ModelInvocationLogsS3DeliverySuccess`, `ModelInvocationLogsS3DeliveryFailure`, `ModelInvocationLargeDataS3DeliverySuccess`, and `ModelInvocationLargeDataS3DeliveryFailure`.

### Model invocation logging to CloudWatch Logs and Amazon S3

Model invocation logging captures full request bodies, response bodies, and metadata for `Converse`, `ConverseStream`, `InvokeModel`, and `InvokeModelWithResponseStream` calls on `bedrock-runtime` (calls to other endpoints such as `bedrock-mantle` are not captured). Logging is disabled by default; once enabled via console or `PutModelInvocationLoggingConfiguration`, `GetModelInvocationLoggingConfiguration`, and `DeleteModelInvocationLoggingConfiguration`, logs continue until the configuration is deleted.

You can deliver logs to Amazon S3 only, CloudWatch Logs only, or both, provided destinations reside in the same AWS account and Region. You can filter by modalities (`Text`, `Image`, `Embedding`, `Video`), noting that selecting a modality logs all models supporting that modality as input, output, or both. Pay attention to payload size limits: CloudWatch Logs events and S3 gzipped JSON batches hold JSON request and response bodies up to 100 KB inline. Any JSON body larger than 100 KB or binary data such as images is uploaded as a separate object under the S3 data prefix, so large payloads and binary outputs require an S3 destination.

Every log record shares a consistent `ModelInvocationLog` JSON schema (`schemaVersion`, `timestamp`, `accountId`, `region`, `requestId`, `operation`, `modelId`, `identity.arn`, optional `requestMetadata`, `input.inputBodyJson`, `input.inputTokenCount`, `output.outputBodyJson`, and `output.outputTokenCount`). Every field is populated automatically except `requestMetadata`, which appears only when supplied by the caller. Even without custom tags, you can group by `identity.arn` in CloudWatch Logs Insights to attribute `input.inputTokenCount` and `output.outputTokenCount` to specific IAM roles or sessions.

### Knowledge base ingestion logs and guardrail metrics

To debug why specific documents failed to index, enable vended logging for Amazon Bedrock Knowledge Bases (`APPLICATION_LOGS`). Unlike model invocation logging, Knowledge Base logging uses CloudWatch vended log APIs (`PutDeliverySource`, `PutDeliveryDestination`, and `CreateDelivery`, or CloudFormation `DeliverySource`, `DeliveryDestination`, and `Delivery`) and requires the `bedrock:AllowVendedLogDeliveryForResource` permission. Supported destinations are CloudWatch Logs, Amazon S3, and Amazon Data Firehose, with output formats `json`, `plain`, `w3c`, `raw`, or `parquet`. Log delivery is not supported for knowledge bases backed by a structured data store or a Kendra GenAI Index.

Knowledge Base logs emit two event types: job-level `StartIngestionJob.StatusChanged` (reporting `ingestion_job_status` and `resource_statistics`) and document-level `StartIngestionJob.ResourceStatusChanged` (reporting `document_location`, `status`, `status_reasons`, and `chunk_statistics`). Resource statuses such as `RESOURCE_IGNORED`, `EMBEDDING_FAILED`, `INDEXING_FAILED`, and `PARTIALLY_INDEXED` allow CloudWatch Logs Insights queries to pinpoint failing S3 URIs immediately.

Amazon Bedrock Guardrails publishes separate runtime metrics under the `AWS/Bedrock/Guardrails` namespace, including `Invocations` (for `ApplyGuardrail`), `InvocationLatency`, `InvocationClientErrors`, `InvocationServerErrors`, `InvocationThrottles`, `TextUnitCount`, and `InvocationsIntervened`, alongside Automated Reasoning metrics (`FindingCounts`, `TotalFindings`, `Invocations`, and `Latency` for `InvokeAutomatedReasoningCheck`). Dimensions let you slice interventions by `Operation`, `GuardrailContentSource` (`Input` or `Output`), `GuardrailPolicyType` (`ContentPolicy`, `TopicPolicy`, `WordPolicy`, `SensitiveInformationPolicy`, `ContextualGroundingPolicy`), and `GuardrailArn` with `GuardrailVersion`.

### Proactive alerting with CloudWatch anomaly detection

Static thresholds struggle with GenAI traffic that rises during business hours and drops overnight. CloudWatch anomaly detection applies statistical and machine learning algorithms to historical metric data to build a model of expected values that accounts for trends as well as hourly, daily, and weekly seasonality. The algorithm trains on up to two weeks of data (though you can enable it with less), binds the model to a specific metric and statistic (such as `AVG`), and continually retrains as traffic evolves. You can also exclude unusual windows such as major deployments from training so they do not distort the baseline.

You can set an anomaly detection threshold to widen or narrow the expected gray band, create alarms that trigger above, below, or outside the band on either raw metrics or metric math expressions (`PutAnomalyDetector`), and retrieve band bounds programmatically using `GetMetricData` with `ANOMALY_DETECTION_BAND`.

| Telemetry source | CloudWatch namespace or destination | Key signals captured | Primary diagnostic use |
|---|---|---|---|
| Bedrock runtime metrics | `AWS/Bedrock` | `Invocations`, `InvocationLatency`, `TimeToFirstToken`, `InvocationThrottles`, token counts | Real-time health, latency, quota pressure |
| Model invocation logs | CloudWatch Logs and/or Amazon S3 | Full prompt/response JSON (<= 100 KB inline), `identity.arn`, `requestMetadata` | Caller token attribution and prompt inspection |
| Knowledge base logs | CloudWatch Logs, S3, or Firehose (`APPLICATION_LOGS`) | `StartIngestionJob.StatusChanged` and `ResourceStatusChanged` (`status_reasons`) | Pinpointing ignored or failed ingestion files |
| Guardrails metrics | `AWS/Bedrock/Guardrails` | `InvocationsIntervened`, `TextUnitCount`, `FindingCounts`, `GuardrailPolicyType` | Tracking policy blocks and safety unit volume |

## How it works in practice

To restore visibility into failing compliance PDFs, the operations engineer configures Knowledge Base vended log delivery to CloudWatch Logs using the exact CloudWatch Logs delivery APIs (`PutDeliverySource`, `PutDeliveryDestination`, and `CreateDelivery`). The engineer first ensures their IAM identity has `bedrock:AllowVendedLogDeliveryForResource` and `logs:CreateDelivery`:

```python
import boto3

logs = boto3.client("logs", region_name="us-east-1")
kb_arn = "arn:aws:bedrock:us-east-1:111122223333:knowledge-base/my-kb-id"
log_group_arn = "arn:aws:logs:us-east-1:111122223333:log-group:/aws/bedrock/kb-ingestion"

source_resp = logs.put_delivery_source(
    name="my-knowledge-base-delivery-source",
    resourceArn=kb_arn,
    logType="APPLICATION_LOGS",
)

dest_resp = logs.put_delivery_destination(
    name="my-knowledge-base-delivery-dest",
    outputFormat="json",
    deliveryDestinationConfiguration={
        "destinationResourceArn": log_group_arn
    },
)

delivery_resp = logs.create_delivery(
    deliverySourceName=source_resp["deliverySource"]["name"],
    deliveryDestinationArn=dest_resp["deliveryDestination"]["arn"],
)
print(delivery_resp["delivery"]["id"])
```

Once `APPLICATION_LOGS` flow into CloudWatch Logs, the engineer runs a Logs Insights query filtering `level = "ERROR" or level = "WARN"` and `event.status = "RESOURCE_IGNORED"` to read `status_reasons` for the skipped PDFs. Simultaneously, they enable model invocation logging to both CloudWatch Logs and an encrypted S3 bucket (so payloads over 100 KB still succeed), run a Logs Insights query grouping `input.inputTokenCount` by `identity.arn` to find the role behind the token surge, remove the `ModelId` filter on their error alarm so pre-routing failures are captured, and attach an anomaly detection alarm on `InputTokenCount` to catch future bursts dynamically.

:::predict A CloudWatch error alarm filtered by `ModelId` stays quiet while callers report validation failures, and the metric has no `ModelId` dimension. What should the operator check first?
Remove the `ModelId` filter from the error alarm and inspect the unfiltered error series. A request rejected before Bedrock resolves a target model can lack that dimension, so the filtered alarm can miss the failure even while the application sees errors.
:::

:::warning Common pitfalls
- **Filtering error alarms exclusively by `ModelId`.** Requests that fail before Bedrock resolves the target model emit metrics without `ModelId`, causing dashboards to undercount client and validation errors.
- **Treating `EstimatedTPMQuotaUsage` as exact quota capacity.** Throttling is driven by upfront reservation of input tokens plus `max_tokens`, so relying solely on the estimated usage metric can cause surprise `InvocationThrottles`.
- **Sending large payloads or images to CloudWatch Logs without S3.** CloudWatch Logs only stores JSON bodies up to 100 KB inline; larger bodies and binary images require an S3 destination under the data prefix.
- **Adding `ModelId + ContextWindow` to `ModelId` totals.** The `ContextWindow` (`1M`) series is a subset of `ModelId` rather than an extra count; adding them double-counts long-context usage.
- **Attempting Knowledge Base log delivery on unsupported store types.** Vended `APPLICATION_LOGS` delivery is not supported for knowledge bases configured with a structured data store or a Kendra GenAI Index.
:::

:::exam-lens Exam focus
- Know which requests are counted in `Invocations`, `InvocationClientErrors`, and `InvocationThrottles`, and why `ModelId` filtering can hide early failures.
- Remember the 100 KB inline JSON boundary for model invocation logging, why S3 is mandatory for larger payloads and binary images, and how `identity.arn` enables caller attribution even without `requestMetadata`.
- Distinguish Knowledge Base vended logging (`APPLICATION_LOGS` via `PutDeliverySource`, `PutDeliveryDestination`, `CreateDelivery`) from model invocation logging (`PutModelInvocationLoggingConfiguration`).
- Know the `AWS/Bedrock/Guardrails` dimensions (`GuardrailContentSource`, `GuardrailPolicyType`) and how CloudWatch anomaly detection adapts to seasonal GenAI traffic patterns.
:::

## Summary

- `bedrock-runtime` publishes operational metrics to `AWS/Bedrock`, with distinct counting semantics for `Invocations`, quota errors, `InvocationThrottles`, prompt cache reads/writes, and `ContextWindow` subsets.
- Model invocation logging records full prompts, responses, token counts, `identity.arn`, and optional `requestMetadata` to CloudWatch Logs and/or Amazon S3.
- Knowledge Base vended logging (`APPLICATION_LOGS`) surfaces job-level and document-level ingestion statuses such as `RESOURCE_IGNORED`, `EMBEDDING_FAILED`, and `INDEXING_FAILED`.
- Guardrails emit intervention, text unit, latency, and automated reasoning finding metrics under `AWS/Bedrock/Guardrails`.
- CloudWatch anomaly detection learns hourly, daily, and weekly trends over up to two weeks of data to alert on unexpected token or latency shifts without brittle static thresholds.
