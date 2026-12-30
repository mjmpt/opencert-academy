---
id: mla2-l-2.2c
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-2.2]
lang: en
title: "Processing jobs, JumpStart foundation models, and reproducible training setups"
summary: "Run isolated feature and evaluation steps on SageMaker Processing, customize open-weight models from SageMaker JumpStart, combine ensemble models, and enforce reproducible MLflow experiment tracking."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
    title: "SageMaker JumpStart pretrained models (AWS)"
    checked: 2026-12-30
    expect: ["Amazon SageMaker JumpStart provides pretrained"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/processing-job.html
    title: "Data transformation workloads with SageMaker Processing (AWS)"
    checked: 2026-12-30
    expect: ["Data transformation workloads with SageMaker Processing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Non-reproducible notebook experiment
An ML engineer fine-tunes an open-weight Mistral model in a SageMaker Studio Jupyter notebook using interactive shell commands, trains an ensemble of XGBoost and LightGBM models, and achieves strong accuracy. Three weeks later, a security audit asks how the winning artifact was built. No random seeds, dataset hashes, container image digests, or hyperparameter runs were logged, and the Studio notebook state was cleared. Moving transformations to **SageMaker Processing**, sourcing models via **SageMaker JumpStart**, and tracking every run in **MLflow on SageMaker AI** restores full auditability.
:::

## Isolating workloads with SageMaker Processing

While SageMaker Training jobs optimize model weights and emit model artifacts (`model.tar.gz`), **Amazon SageMaker Processing** handles everything *before* and *after* training on ephemeral, isolated compute:

- **Pre-processing and feature engineering**: Transforming raw S3 tables into deterministic train/validation/test splits (`train.parquet`, `val.parquet`, `test.parquet`) using `SKLearnProcessor`, `PySparkProcessor` (Spark jobs managed without an EMR cluster), or custom Docker images (`ScriptProcessor`).
- **Post-processing and offline model evaluation**: Scoring held-out test sets, computing confusion matrices and ROC curves, generating evaluation JSON reports that drive conditional SageMaker Pipeline registration gates, and executing **SageMaker Clarify** bias and SHAP analyses.
- **Input and output distribution controls**: When scaling a Processing job across multiple instances (`instance_count > 1`), use `s3_data_distribution_type="ShardedByS3Key"` on `ProcessingInput` so each worker processes a disjoint slice of S3 files, and configure `ProcessingOutput` with `s3_upload_mode="EndOfJob"` (default) or `"Continuous"` (streaming logs or checkpoints during long runs).

Because every Processing job declares immutable S3 input URIs, an exact container image URI, and versioned script files, rerunning the Processing step reproduces identical output splits without manual notebook execution. You can also attach `NetworkConfig(enable_network_isolation=True)` and KMS `volume_kms_key` / `output_kms_key` parameters directly on the Processor so sensitive transformations run with zero outbound internet access and encrypted EBS scratch volumes.

## Customizing open-weight FMs with SageMaker JumpStart

When your compliance policy requires **full control over open-weight model checkpoints inside your own VPC**, custom inference containers, or specialized QLoRA/PEFT workflows not exposed via serverless APIs, use **Amazon SageMaker JumpStart**.

JumpStart provides a curated hub of pretrained open-weight foundation models (Meta Llama, Mistral, Hugging Face models, DeepSeek, Qwen, and vision encoders), domain solution templates, and executable SDK estimators:

- **Deploy or fine-tune directly**: Instantiate `JumpStartEstimator(model_id="huggingface-llm-mistral-7b-v3")` in Python or launch from SageMaker Studio's Models catalog.
- **VPC and EULA governance**: JumpStart lets administrators host private model hubs inside isolated VPCs (`network_isolation=True`, private S3 model weights, KMS encryption) and inspect model license terms before granting team deployment permissions.
- **Incremental fine-tuning**: JumpStart estimators come pre-configured with tested distributed/LoRA hyperparameters and instance-type recommendations (such as `ml.g5.12xlarge` or `ml.p4d.24xlarge`), eliminating container dependency conflicts.
- **Solution templates**: JumpStart also supplies end-to-end solution templates (such as fraud detection, demand forecasting, or RAG question-answering stacks) that wire S3 buckets, Processing scripts, Training jobs, and endpoints together as reproducible starting baselines.

| Capability | Amazon Bedrock custom models | Amazon SageMaker JumpStart |
|---|---|---|
| **Infrastructure management** | Serverless managed training and hosting | Managed SageMaker EC2 instances (`ml.g5`, `ml.p4d`, `ml.p5`) |
| **Model weight access** | Weights remain AWS-managed inside Bedrock | Full access to `model.tar.gz` weights in your S3 bucket |
| **Custom training loops / PEFT** | Managed JSONL SFT, CPT, and Distillation | Full script/LoRA/QLoRA/DPO customization inside containers |
| **Cost structure** | Per-token / Provisioned Throughput | Per-second instance billing (Training + Endpoint instances) |

:::exam-lens Choosing JumpStart vs Bedrock for FM customization
If an exam question stresses **zero infrastructure management, serverless API consumption, or Bedrock Knowledge Bases/Guardrails integration**, choose **Amazon Bedrock**. If the question requires **downloading or owning open-weight model files (`model.tar.gz`), custom PyTorch/LoRA training loops, or hosting inside a strict private VPC with custom instance scaling**, choose **Amazon SageMaker JumpStart**.
:::

## Combining multiple ML models: ensembles and cascades

Objective `mlac02-2.2` also tests knowing when and how to **combine multiple ML models** to boost predictive accuracy or cut serving cost:

- **Bagging (Bootstrap Aggregating, e.g., Random Forest)**: Trains independent models in parallel on random bootstrap samples and averages predictions to reduce **variance** (overfitting).
- **Boosting (XGBoost, LightGBM, CatBoost)**: Trains weak trees sequentially where each tree corrects residual errors from previous trees, reducing **bias** and excelling on tabular data.
- **Stacking / Blending**: Combines diverse model families (for example, XGBoost + LightGBM + a tabular neural network) using a lightweight meta-learner (such as Logistic Regression) trained on **out-of-fold** cross-validation predictions so heterogeneous strengths complement one another.
- **Model cascading (cost/latency routing)**: Routes incoming requests first to a fast, cheap model (such as a compact classifier or small Bedrock FM); only low-confidence predictions escalate to a heavy ensemble or flagship frontier FM, cutting median latency and cost sharply while keeping top-end accuracy.

:::warning Never train a stacking meta-learner on in-sample predictions
If you train a meta-learner on predictions generated from the *same* training rows each base model saw during fitting, the meta-learner learns to trust whichever base model overfit hardest. Always generate base-model predictions using **out-of-fold cross-validation** before fitting the stacking blender.
:::

## Enforcing reproducibility with MLflow on SageMaker AI and Bedrock Prompt Management

Reproducibility requires capturing **code commit, container image digest, dataset version, random seeds, hyperparameters, and evaluation metrics** automatically on every run:

- **MLflow on Amazon SageMaker AI**: Managed MLflow tracking servers integrated directly into SageMaker Studio and Training/Processing jobs. Calling `mlflow.start_run()` inside `train.py` logs parameters, random seeds (`np.random.seed`, `torch.manual_seed`), metric curves per epoch, dataset S3 ETags/versions, and serialized model artifacts into a centralized, queryable registry tied to SageMaker Model Registry.
- **Amazon Bedrock Prompt Management**: Versions prompt templates, model identifiers, and inference settings (`temperature`, `topP`, `maxTokens`) as immutable numbered snapshots (`DRAFT` -> `Version 1`, `Version 2`) so generative AI experiments never rely on untagged prompt strings buried in application code.

```python
import mlflow
import os

mlflow.set_tracking_uri(os.environ["MLFLOW_TRACKING_ARN"])
mlflow.set_experiment("fraud-ensemble-v2")

with mlflow.start_run(run_name="xgb-seed42"):
    mlflow.log_params({
        "seed": 42,
        "max_depth": 6,
        "eta": 0.05,
        "train_s3_uri": os.environ["SM_CHANNEL_TRAIN"],
    })
    # Train model and compute validation AUC
    val_auc = 0.934
    mlflow.log_metric("validation_auc", val_auc)
    mlflow.log_artifact("/opt/ml/model/xgboost-model")
```

You can also inspect JumpStart hub model specs or SageMaker Processing jobs directly from the AWS CLI during CI/CD audits:

```bash
# Describe a completed SageMaker Processing job for audit lineage
aws sagemaker describe-processing-job \
  --processing-job-name fraud-feature-split-2026-12-30 \
  --query '{Status:ProcessingJobStatus,Image:AppSpecification.ImageUri,Inputs:ProcessingInputs[*].S3Input.S3Uri}'

# List available JumpStart pretrained models from the public SageMaker hub
aws sagemaker list-hub-contents \
  --hub-name SageMakerPublicHub \
  --hub-content-type Model \
  --name-contains mistral
```

:::predict Predict before checking: your team sets `torch.manual_seed(42)` inside `train.py`, yet two SageMaker runs on the same S3 prefix produce slightly different AUC scores. What non-code factor commonly breaks reproducibility?
Unpinned mutable S3 inputs (files overwritten in-place without S3 Versioning or dated prefixes), floating container tags like `:latest` instead of pinned ECR image digests, or non-deterministic GPU cuDNN kernels / parallel multi-worker data shuffling order. Pin immutable S3 dataset snapshots (or LakeFS/Iceberg snapshot IDs), immutable ECR container digests, and deterministic worker seeds.
:::

## Restoring auditability to the team's workflow

Replacing ad-hoc notebook runs with managed SageMaker primitives passes the security audit cleanly:

- **Deterministic splits**: Move data preparation and test-set evaluation into **SageMaker Processing** jobs reading versioned S3 dataset snapshots.
- **Controlled FM customization**: Source and fine-tune the Mistral model through a **SageMaker JumpStart** estimator inside the team's private VPC.
- **Full lineage**: Connect Training and Processing scripts to a managed **MLflow on SageMaker AI** tracking server and store Bedrock prompts inside **Amazon Bedrock Prompt Management** with immutable version IDs.
