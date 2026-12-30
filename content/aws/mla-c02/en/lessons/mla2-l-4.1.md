---
id: mla2-l-4.1
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-4.1]
lang: en
title: "Monitoring ML inference with SageMaker Model Monitor, drift detection, and A/B testing"
summary: "Capture production inference payloads, detect data quality, model quality, bias, and feature attribution drift, run multi-variant A/B tests, and trigger workflow alerts and retraining."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-monitor.html
    title: "Data and model quality monitoring with Amazon SageMaker Model Monitor (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["model monitor"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-monitor-data-quality.html
    title: "Data quality (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["data quality"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-monitor-model-quality.html
    title: "Model quality (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["model quality"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/deployment-guardrails.html
    title: "Deployment guardrails for updating models in production (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["deployment guardrails"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Silent accuracy drop on a credit-risk model after an upstream schema change
Three weeks after a credit-risk XGBoost model launched on a SageMaker AI real-time endpoint, HTTP status codes stayed 200 OK and latency held steady at 22 ms. Yet loan default rates spiked because an upstream mobile app release began sending `annual_income` in cents instead of whole dollars and dropping the `employment_months` field to null. Because nobody monitored feature distributions or delayed ground-truth labels, the silent degradation continued for 18 days.
:::

## Capturing inference traffic and detecting data vs. model drift

Infrastructure metrics (`ModelLatency`, `Invocations`, `CPUUtilization`) only confirm that an endpoint is alive, not that predictions remain valid. Detecting silent ML degradation requires capturing inputs and outputs and comparing them against training baselines.

First, enable **`DataCaptureConfig`** on the SageMaker AI endpoint configuration (`InitialSamplingPercentage`, `CaptureOptions` for `Input` and `Output`, `DestinationS3Uri`, and optional KMS key). SageMaker AI asynchronously writes JSONL capture records to Amazon S3 without blocking live inference latency.

From captured payloads, **Amazon SageMaker Model Monitor** (and custom drift detection pipelines) evaluates four distinct monitoring dimensions. Note that AWS documentation states SageMaker Model Monitor is no longer open to new customers (existing customers continue operating it normally, while generative AI endpoints use Generative AI model monitoring); understanding all four drift categories and custom CloudWatch/Clarify drift pipelines remains essential across existing fleets and MLA-C02 scenarios:

| Monitoring type | Baseline input | Ground truth required? | What it catches |
|---|---|---|---|
| **Data quality** | Training dataset feature statistics and schema constraints | No | Missing features, type mismatches, out-of-range values, covariate drift (income in cents vs. dollars) |
| **Model quality** | Validation predictions vs. ground-truth labels | Yes (merged by `inferenceId`) | Accuracy, AUC, precision/recall, or RMSE drops caused by concept drift |
| **Bias drift** | Training label and facet proportions (SageMaker Clarify) | Optional (pre-training) or Yes (post-training) | Disproportionate prediction shifts across protected demographic groups |
| **Feature attribution drift** | Baseline SHAP values (SageMaker Clarify) | No | Shifts in which features drive predictions (for example, `zip_code` suddenly dominating decisions) |

:::exam-lens Separate data quality drift from model quality drift
On exam scenarios, look for whether **ground truth labels** are mentioned. If an upstream pipeline breaks a feature unit or starts sending nulls and you want immediate detection without waiting weeks for loan outcomes, that is **data quality monitoring**. If the input feature distribution looks normal but customer purchasing behavior changed (concept drift) so predictions no longer match real outcomes merged later from a database, that is **model quality monitoring**.
:::

## Merging ground truth labels for model quality checks

In credit scoring, fraud detection, or churn prediction, the true outcome (`defaulted: true/false`) arrives days or weeks after the prediction. Model quality pipelines handle that delay using two linked identifiers:

1. **Attach `InferenceId`**: When calling `invoke_endpoint`, pass a unique `InferenceId` (or let SageMaker AI generate one and record it). Data capture writes that `inferenceId` into each S3 JSONL capture record.
2. **Ingest ground truth to S3**: Once the business outcome settles, an ETL job writes JSONL ground-truth records (`{"groundTruthData": {"data": "1", "encoding": "CSV"}, "eventMetadata": {"eventId": "<InferenceId>"}}`) to a ground-truth S3 prefix.
3. **Scheduled merge and evaluation**: A scheduled monitoring job joins captured predictions with matching `eventId` ground-truth records within a configurable lookback window (`StartTimeOffset` / `EndTimeOffset`), computes regression or classification metrics, and publishes violation reports and CloudWatch metrics.

:::warning Avoid setting a tight ground-truth merge window on slow outcomes
If loan defaults take 30 days to materialize and your model quality schedule only looks back 24 hours (`-PT24H`), zero ground-truth labels match captured predictions and the job exits with empty metrics or missing-data alerts. Align `StartTimeOffset` and `EndTimeOffset` with the business label lag.
:::

## Running production A/B tests with multiple variants

Offline test metrics never capture every nuance of real user behavior. To compare a challenger model (`variant-b`) against the current champion (`variant-a`) safely in live production, host both variants behind a **single SageMaker AI endpoint** by listing multiple entries in `ProductionVariants`.

Each variant specifies its own `ModelName`, `InstanceType`, `InitialInstanceCount`, and `InitialVariantWeight`. SageMaker AI routes incoming requests proportionally according to weights (for example, `0.9` to `variant-a` and `0.1` to `variant-b`) unless the caller specifies `TargetVariant` explicitly to pin a user cohort or run deterministic canary checks.

Two operational rules govern SageMaker AI A/B tests:

- **Independent scaling and metrics**: CloudWatch emits `Invocations`, `ModelLatency`, and error metrics tagged separately by `VariantName`, and Application Auto Scaling registers each variant as its own scalable target.
- **Sticky routing and clean promotion**: When a downstream system converts clicks or loan approvals days later, tag logs with the returned `InvokedProductionVariant` header so business KPIs map back accurately. Once `variant-b` proves statistically superior, call `update-endpoint-weights-and-capacities` to shift 100 percent of traffic (`DesiredWeightsAndCapacities`) without tearing down the endpoint, then remove `variant-a` in the next configuration update.

```bash
# 1. Enable 20% data capture on an endpoint config
aws sagemaker create-endpoint-config \
  --endpoint-config-name credit-risk-ab-cfg \
  --production-variants '[
    {"VariantName":"champion-v1","ModelName":"credit-xgb-v1","InitialInstanceCount":2,"InstanceType":"ml.m5.xlarge","InitialVariantWeight":0.8},
    {"VariantName":"challenger-v2","ModelName":"credit-xgb-v2","InitialInstanceCount":1,"InstanceType":"ml.m5.xlarge","InitialVariantWeight":0.2}
  ]' \
  --data-capture-config '{
    "EnableCapture": true,
    "InitialSamplingPercentage": 20,
    "DestinationS3Uri": "s3://acme-ml-monitor/credit-risk/capture/",
    "CaptureOptions": [{"CaptureMode": "Input"}, {"CaptureMode": "Output"}]
  }'

# 2. Shift 100% traffic to challenger-v2 after A/B validation passes
aws sagemaker update-endpoint-weights-and-capacities \
  --endpoint-name credit-risk-prod \
  --desired-weights-and-capacities '[
    {"VariantName": "champion-v1", "DesiredWeight": 0.0},
    {"VariantName": "challenger-v2", "DesiredWeight": 1.0}
  ]'
```

## Workflow alerting, custom drift pipelines, and anomaly detection

Model monitoring schedules and data processing pipelines emit detailed CloudWatch metrics under `/aws/sagemaker/Endpoints/<endpoint-name>/<schedule-name>` (such as `feature_baseline_drift_annual_income` or `accuracy`). Wire those metrics to automated operational responses:

- **CloudWatch Anomaly Detection**: Apply anomaly-detection bands to `Invocations`, `ModelLatency`, and `Invocation4XXErrors`/`5XXErrors` so seasonal weekday/weekend patterns do not trigger false pages while sudden pipeline failures fire immediately.
- **Constraint violations and SNS/PagerDuty alerts**: Configure CloudWatch Alarms with `ComparisonOperator: GreaterThanThreshold` on drift metrics (`feature_baseline_drift_*`) to notify ML engineers via Amazon SNS when upstream schemas break.
- **Custom Clarify and batch drift schedules**: When running Batch Transform or Asynchronous Inference jobs without persistent real-time Model Monitor schedules, or when building custom drift pipelines on captured S3 logs, schedule an AWS Step Functions workflow (or SageMaker Processing job running **SageMaker Clarify** or **Evidently/SciPy** statistical tests such as Population Stability Index and Kolmogorov-Smirnov distance) to compute feature drift, emit custom CloudWatch metrics via `PutMetricData`, and gate downstream scoring.
- **Automated pipeline remediation**: Route critical drift alarms through Amazon EventBridge to pause automated batch scoring or trigger a SageMaker Pipeline retraining run on fresh validated data.

When diagnosing a firing drift alarm, distinguish **upstream data pipeline regressions** from genuine **world concept drift** before triggering an expensive full model retrain. Inspect the Model Monitor `constraint_violations.json` file in Amazon S3 first: if violations show `data_type_check` or `completeness_check` failures (for example, `employment_months` dropping from 100 percent completeness to 0 percent), fix the upstream API serializer or ETL schema instead of retraining a model on broken null inputs. Conversely, if schemas remain valid while numerical quantiles shift steadily over months (`baseline_drift_check`), retrain on recent labeled cohorts.

:::predict Predict before checking: an A/B endpoint runs `champion-v1` (weight 0.8) and `challenger-v2` (weight 0.2), and you want to verify `challenger-v2` with an automated QA smoke script without waiting for random 20% routing. How do you hit `challenger-v2` deterministically?
Pass `TargetVariant="challenger-v2"` in the `InvokeEndpoint` API call. SageMaker AI bypasses weighted random selection and routes that specific request directly to `challenger-v2`.
:::

Returning to the credit-risk incident, enabling 20 percent `DataCaptureConfig` paired with data quality baseline constraints catches the `annual_income` unit jump and null `employment_months` violation on the very first hourly monitoring run, firing a CloudWatch alarm before 18 days of bad loans accumulate.
