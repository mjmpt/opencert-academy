---
id: mla2-l-4.2
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-4.2]
lang: en
title: "Optimizing ML inference instance families, capacity, Savings Plans, and cost quotas"
summary: "Select right-sized SageMaker AI inference instance families, leverage Savings Plans and Spot capacity safely, prevent Regional Service Quota exhaustion, and enforce AWS Budgets alerts."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/deploy-model.html
    title: "Deploy models for inference (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["deploy models for inference"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans? (Savings Plans)"
    checked: 2026-12-30
    expect: ["savings plans"]
  - url: https://docs.aws.amazon.com/servicequotas/latest/userguide/intro.html
    title: "What is Service Quotas? (Service Quotas)"
    checked: 2026-12-30
    expect: ["service quotas"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing your costs with AWS Budgets (AWS Cost Management)"
    checked: 2026-12-30
    expect: ["aws budgets"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/mlops-checklist/introduction.html
    title: "Evaluating your ML project with the MLOps checklist (AWS Prescriptive Guidance)"
    checked: 2026-12-30
    expect: ["mlops checklist"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Runaway GPU spend and a blocked Black Friday scale-out
An e-commerce search team deployed six inference endpoints on `ml.p4d.24xlarge` training-class GPU instances without benchmarking smaller inference accelerators or purchasing commitment plans. Monthly compute spend tripled over forecast, and when peak traffic arrived on Friday morning, auto scaling failed at four instances because the AWS account hit its Regional SageMaker endpoint instance quota.
:::

## Selecting SageMaker AI inference instance families

Matching hardware architecture to model math eliminates the largest source of inference waste. Running small tabular models on GPU instances wastes accelerated compute, while running large transformers on oversized multi-GPU training nodes leaves VRAM and NVLink interconnects idle.

| Instance prefix | Compute hardware | Primary inference workload | Cost and performance note |
|---|---|---|---|
| `ml.m5`, `ml.m6i`, `ml.m7i` | General-purpose x86 CPUs (plus Graviton `m6g`/`m7g`) | Balanced tabular, light NLP, multi-container API routing | Good baseline when memory and CPU ratios are balanced |
| `ml.c5`, `ml.c6i`, `ml.c7i` | Compute-optimized CPUs (plus Graviton `c6g`/`c7g`) | Low-latency tree ensembles (XGBoost, LightGBM), preprocessing | Higher CPU clock and core ratio per unit of memory |
| `ml.r5`, `ml.r6i` | Memory-optimized CPUs | Large feature-lookup embeddings, wide multi-model CPU endpoints | Avoids out-of-memory errors when RAM exceeds CPU needs |
| `ml.g5`, `ml.g6`, `ml.g6e` | NVIDIA A10G / L4 / L40S GPUs | Computer vision, medium-to-large LLMs, diffusion models | Purpose-built inference GPUs with strong price-performance |
| `ml.inf2` | AWS Inferentia2 accelerators | High-throughput transformer and GenAI inference compiled via AWS Neuron | Dedicated ML inference chips lowering cost per prediction |
| `ml.p4d`, `ml.p5` | High-bandwidth NVIDIA A100 / H100 nodes | Distributed training and massive multi-hundred-billion-parameter FMs | Rarely optimal for standard small-model inference |

Use **Amazon SageMaker Inference Recommender** before committing to production sizing. Inference Recommender benchmarks your model container automatically across candidate instance types, records throughput, p99 latency, CPU/GPU memory utilization, and cost efficiency, and outputs ranked instance and container tuning recommendations.

:::exam-lens Match Inferentia2 and G-series to production inference
When an exam question asks how to lower cost on a steady, high-throughput PyTorch or Hugging Face transformer endpoint currently running on general-purpose GPUs, **AWS Inferentia2 (`ml.inf2`)** instances compiled with the **AWS Neuron SDK** (or right-sizing from `ml.p4d` down to `ml.g5`/`ml.g6` when TensorRT/FP16 suffices) is the standard optimization pattern.
:::

## Optimizing capacity with Savings Plans and Spot options

Once instance families are right-sized and auto scaling trims overnight excess, select purchasing models that fit traffic predictability:

- **Amazon SageMaker Savings Plans (and Compute Savings Plans)**: Offer significant discounts over On-Demand rates in exchange for committing to a consistent hourly spend amount over a **1-year or 3-year term**. SageMaker Savings Plans apply automatically across eligible SageMaker AI usage regardless of instance family, size, or AWS Region (supporting Studio, Processing, Training, Batch Transform, and Real-Time Inference), making them flexible when teams upgrade from `ml.g5` to `ml.g6` or shift Regions.
- **On-Demand capacity**: Best for unpredictable bursts, short-lived proof-of-concept endpoints, and auto-scaled peak headroom above your steady-state Savings Plan baseline.
- **Spot capacity for batch and fault-tolerant jobs**: Managed Spot Training and EC2 Spot instances cut compute cost steeply for interruption-tolerant training and stateless batch/async worker fleets (for example, ECS/EKS self-hosted batch workers with checkpointing to Amazon S3). Persistent synchronous real-time SageMaker endpoints do **not** run on interruptible Spot capacity because a 2-minute reclamation notice breaks customer SLAs.

:::warning Avoid locking 100 percent of peak capacity into Savings Plans
Commit only your **24/7 baseline floor** to a 1-year or 3-year SageMaker Savings Plan. If peak daytime traffic is 3x higher than overnight traffic and auto scaling removes instances every night, committing peak hourly spend leaves unused Savings Plan commitment sitting wasted for 12 hours a day.
:::

## Preventing quota exhaustion and enforcing AWS Budgets

Auto scaling fails silently when an account hits a **Service Quota** ceiling or when a runaway loop burns through budgets unnoticed.

1. **AWS Service Quotas**: SageMaker AI enforces per-Region limits on each instance type for real-time hosting (for example, `ml.g5.2xlarge for endpoint usage`), training jobs, and total endpoints per account. Before launch events or multi-variant blue/green rollouts (which temporarily **double** instance counts while both blue and green fleets run simultaneously), inspect current quotas in the **Service Quotas** console or CLI and submit quota increase requests in advance.
2. **AWS Budgets and Cost Allocation Tags**: Tag every SageMaker model, endpoint, and Bedrock application profile with `Project`, `Environment`, and `CostCenter`, and activate those user-defined cost allocation tags in the AWS Billing and Cost Management console. Configure **AWS Budgets** with both **actual spend** thresholds (for example, 80 percent and 100 percent of monthly budget) and **forecasted spend** alerts, plus **AWS Budget Actions** to notify owners via SNS or apply restrictive IAM policies to non-production provisioning roles if runaway jobs exceed hard cost quotas.
3. **CloudWatch Dashboards, Cost Explorer, and AWS X-Ray**: Build unified operational dashboards combining SageMaker utilization (`CPUUtilization`, `GPUUtilization`, `GPUMemoryUtilization`) with **AWS X-Ray** traces across API Gateway, Lambda pre/post-processors, and inference calls. Seeing a `10 percent GPUUtilization` alongside `100 percent Lambda duration` exposes upstream serialization bottlenecks immediately before engineers waste money scaling up GPUs. Pair real-time telemetry with weekly **AWS Cost Explorer** reviews filtered by service and usage type (`SageMaker:Hosting`, `SageMaker:Processing`, `DataTransfer-Out`) so cross-AZ transfer or idle Studio notebook instances do not erode instance-family savings.

## Balancing availability zones, capacity, and performance

Cost optimization never means sacrificing production reliability blindly. Single-AZ endpoint placement reduces cross-AZ network hops inside a VPC, yet leaves production traffic vulnerable to a single Availability Zone impairment. Deploy production real-time endpoints across multiple subnets in distinct Availability Zones (`VpcConfig`), keep minimum capacity at two instances for critical tiers so an instance failure or AZ event leaves capacity serving, and run non-critical staging and dev endpoints on Serverless Inference (scaling to zero overnight) or scheduled stop/start automation via EventBridge so non-production clusters do not bill 24/7.

Similarly, audit container startup sizes and model loading footprints across your inference fleet. Pruning unused build dependencies from custom ECR images and storing quantized weights (such as INT8 or FP16 formats validated against accuracy baselines) lets models fit onto smaller single-GPU instances such as `ml.g5.xlarge` instead of multi-GPU instances, shrinking both instance-hour spend and scale-out boot times.

```bash
# Check current SageMaker endpoint quota for ml.g5.2xlarge in us-east-1
aws service-quotas get-service-quota \
  --service-code sagemaker \
  --quota-code L-19344E46 \
  --region us-east-1

# Request a proactive quota increase before peak traffic events
aws service-quotas request-service-quota-increase \
  --service-code sagemaker \
  --quota-code L-19344E46 \
  --desired-value 24 \
  --region us-east-1
```

:::predict Predict before checking: your endpoint currently runs 6 `ml.g5.2xlarge` instances and your account's Regional quota for `ml.g5.2xlarge for endpoint usage` is 10. You trigger a blue/green all-at-once deployment update. What happens?
The deployment fails during green-fleet provisioning. Blue/green all-at-once (and canary/linear guardrails that stand up full replacement capacity) needs **12 total instances** (6 blue + 6 green) concurrently during the update window, exceeding the Regional quota of 10.
:::

Returning to the e-commerce search team, benchmarking with Inference Recommender moves the search embedder from `ml.p4d.24xlarge` onto right-sized `ml.g5.2xlarge` (or `ml.inf2`) instances, covering the steady daytime floor with a 1-year SageMaker Savings Plan, raising Regional Service Quotas with headroom for blue/green updates, and adding AWS Budgets forecasted-spend alarms prevents both surprise bills and peak-day scale blocks.
