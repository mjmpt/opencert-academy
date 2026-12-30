---
id: mla2-l-3.1b
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-3.1]
lang: en
title: "Deploying multi-model, multi-container, FM batch, and safe rollout endpoints"
summary: "Consolidate models with SageMaker AI multi-model and multi-container endpoints, run foundation model batch inference and Custom Model Import in Amazon Bedrock, and roll out updates with deployment guardrails and shadow tests."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/multi-model-endpoints.html
    title: "Multi-model endpoints (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["multi-model endpoints"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/multi-container-endpoints.html
    title: "Multi-container endpoints (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["multi-container endpoints"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
    title: "Process multiple prompts with batch inference (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["batch inference"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/deployment-guardrails.html
    title: "Deployment guardrails for updating models in production (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["deployment guardrails"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/shadow-tests.html
    title: "Shadow tests (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["shadow tests"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Consolidating 400 regional forecasting models and shipping an updated FM
A retail logistics platform maintains 400 store-level demand forecasting models built with XGBoost, plus a three-stage text enrichment pipeline that runs a tokenizer container followed by two PyTorch containers. Hosting 400 dedicated single-model endpoints leaves most instances below 5 percent utilization. At the same time, the team needs to process two million product catalog descriptions through an Amazon Bedrock foundation model overnight and upgrade a production endpoint container without risking user-facing errors.
:::

## Multi-model endpoints vs. multi-container endpoints

When a single workload grows beyond one model on one container, SageMaker AI provides two distinct consolidation architectures. Choosing the wrong one causes framework mismatches, memory thrashing, or blocked scaling.

- **Multi-model endpoints (MME)**: Host dozens to thousands of models that share the **same ML framework and serving container** behind one endpoint. All model artifacts (`*.tar.gz`) sit in an Amazon S3 prefix. When an invocation specifies `TargetModel`, SageMaker AI dynamically loads the requested model from S3 into instance memory (or GPU VRAM), caches hot models, and evicts cold models when memory fills. MME works best when models share similar sizes and latency profiles, and when callers can tolerate an occasional cold-load delay for rarely queried models.
- **Multi-container endpoints**: Host **multiple distinct serving containers** (often using different frameworks, libraries, or custom code) on a single SageMaker AI endpoint. Containers can run in two modes:
  1. **Inference pipeline (serial)**: Requests pass sequentially through two to fifteen containers on the same instance (for example, scikit-learn feature preprocessing into an XGBoost predictor into a post-processing formatter) over fast local loopback sockets.
  2. **Direct invocation**: Callers pass `TargetContainerHostname` in `InvokeEndpoint` to hit a specific container directly, sharing one instance fleet across unrelated models that do not share a runtime.

| Pattern | Serving containers | Invocation header | Model loading | Ideal scenario |
|---|---|---|---|---|
| **Multi-model endpoint (MME)** | One shared container (`MultiModel` mode) | `TargetModel` | Dynamic load/evict from S3 | Hundreds of per-tenant or per-store models on one framework |
| **Multi-container (Pipeline)** | 2 to 15 sequential containers | Standard endpoint call | All containers stay loaded | Preprocessing, inference, and post-processing chain |
| **Multi-container (Direct)** | Multiple independent containers | `TargetContainerHostname` | All containers stay loaded | 2 to 15 heterogeneous models sharing compute to cut idle cost |

:::exam-lens Watch for framework homogeneity and cold-load tolerance
If an exam scenario describes 500 customer-specific models trained with the same framework and uneven request frequencies, pick a **multi-model endpoint**. If the scenario requires hosting a TensorFlow model alongside an R or PyTorch model on one endpoint, or chaining preprocessing and inference containers together, pick a **multi-container endpoint**. Remember that GPU-backed MME uses Triton Inference Server or DJLServing to time-share GPU memory across models.
:::

## Deploying external models and running FM batch inference

Organizations frequently bring models trained outside AWS into production or run bulk prompt workloads against managed foundation models (FMs). Two capabilities in Domain 3 address these cases:

1. **Importing external models**: For traditional ML or custom open-weight models trained on premises or in another cloud, package the weights (`model.tar.gz`) and a compatible inference image in Amazon ECR (or use a SageMaker AI framework container such as PyTorch, Triton, or LMI/vLLM) to deploy onto SageMaker AI endpoints. For supported open-weight FM architectures such as Llama or Mistral weights customized externally, **Amazon Bedrock Custom Model Import** lets you import weights from Amazon S3 into Bedrock as a serverless on-demand resource without managing EC2 GPU clusters.
2. **Amazon Bedrock batch inference**: When you need asynchronous FM completions across thousands or millions of prompts, upload JSONL input files to Amazon S3 and submit a `CreateModelInvocationJob` request. Bedrock processes the prompts asynchronously and writes the JSONL output back to S3, reducing cost and avoiding per-minute on-demand throttling limits.

:::warning Two Bedrock batch inference rules that break automated jobs
First, Bedrock batch inference is **not supported for Provisioned Throughput models**; jobs run against on-demand supported models. Second, if your batch records include tool calling (`toolConfig`), jobs formatted with the `Converse` invocation type fail with a `400` error. Use the `InvokeModel` invocation type with each `modelInput` formatted in the model's native request schema when batch records use tool calling, whereas structured JSON outputs work with both `InvokeModel` and `Converse`.
:::

## Safe production updates with deployment guardrails

Updating a live SageMaker AI endpoint in place with an all-at-once cutover exposes 100 percent of traffic to container crashes, schema bugs, or latency spikes. **SageMaker AI deployment guardrails** automate blue/green updates (`BlueGreenUpdatePolicy`) with controlled traffic shifting and automatic CloudWatch-triggered rollbacks:

- **All-at-once**: Provisions the new fleet alongside the old fleet, shifts 100 percent of traffic immediately after health checks pass, and keeps the old fleet active during a bake period (`TerminationWaitInSeconds`) for fast rollback.
- **Canary**: Shifts a small fixed percentage (for example, 5 or 10 percent) to the green fleet, monitors CloudWatch alarms during a bake interval (`BakeTimeInSeconds`), and only then shifts the remaining traffic.
- **Linear**: Shifts equal traffic increments at fixed intervals (for example, 20 percent every 5 minutes) until the green fleet handles 100 percent.

If any CloudWatch alarm listed in `AutoRollbackConfiguration` enters `ALARM` state (such as `Invocation5XXErrors` or `ModelLatency` breaching SLA thresholds) during traffic shifting or the bake period, SageMaker AI halts the update and routes all traffic back to the blue fleet automatically.

## Validating changes safely with shadow tests

Canary deployments still send live user requests to the new variant, meaning a fraction of customers experience errors if the new model breaks. When you must validate a new model version, container image patch, or ML instance family against live production traffic with **zero customer impact**, use **SageMaker AI shadow tests**.

In a shadow test, SageMaker AI deploys the **shadow variant** alongside the existing production variant. It duplicates a configured sampling percentage of live inference requests asynchronously to the shadow variant, captures latency, error rate, and invocation metrics (and optionally logs shadow responses to Amazon S3 for offline accuracy comparison), while returning **only the production variant's response** to end users.

```bash
# Create an endpoint update using a Canary deployment guardrail and auto-rollback
aws sagemaker update-endpoint \
  --endpoint-name retail-search-ranker \
  --endpoint-config-name retail-search-ranker-v4 \
  --deployment-config '{
    "BlueGreenUpdatePolicy": {
      "TrafficRoutingConfiguration": {
        "Type": "CANARY",
        "CanarySize": { "Type": "CAPACITY_PERCENT", "Value": 10 },
        "WaitIntervalInSeconds": 300
      },
      "TerminationWaitInSeconds": 600,
      "MaximumExecutionTimeoutInSeconds": 1800
    },
    "AutoRollbackConfiguration": {
      "Alarms": [
        { "AlarmName": "retail-search-5xx-alarm" },
        { "AlarmName": "retail-search-p99-latency-alarm" }
      ]
    }
  }'
```

:::predict Predict before checking: during a canary deployment with `WaitIntervalInSeconds: 300` and `TerminationWaitInSeconds: 600`, when does SageMaker AI terminate the old blue instances?
After the canary bake interval completes, SageMaker AI shifts the remaining 90 percent of traffic to the green fleet and then waits the full 600-second `TerminationWaitInSeconds` bake period before terminating the blue fleet. If an alarm fires during either window, traffic shifts back to the blue instances immediately.
:::

## Putting the logistics platform plan together

Returning to the opening logistics release:

1. **400 store-level XGBoost models**: Consolidate all 400 artifacts under one S3 prefix behind a **multi-model endpoint** running the XGBoost container, passing `TargetModel` on each request.
2. **Three-stage text enrichment**: Keep the tokenizer and two PyTorch containers on a **multi-container inference pipeline** so data moves serially in memory over localhost without network round-trips between separate endpoints.
3. **Two million catalog descriptions**: Write JSONL prompts to Amazon S3 and submit an **Amazon Bedrock batch inference** job using EventBridge to capture job completion without polling.
4. **Container upgrade**: Run a **shadow test** first to benchmark the new container's p99 latency on sampled live traffic with zero user impact, then promote the configuration with a **canary deployment guardrail** backed by CloudWatch auto-rollback alarms.
