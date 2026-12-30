---
id: mla2-l-3.3
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-3.3]
lang: en
title: "Orchestrating MLOps CI/CD with SageMaker Pipelines and AWS developer tools"
summary: "Build repeatable ML and AI delivery workflows using Amazon SageMaker AI Pipelines, AWS CodePipeline, CodeBuild, CodeConnections, CodeDeploy, automated testing gates, rollbacks, and retraining triggers."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/pipelines-overview.html
    title: "Pipelines overview (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["pipelines overview"]
  - url: https://docs.aws.amazon.com/codepipeline/latest/userguide/welcome.html
    title: "What is AWS CodePipeline? (AWS CodePipeline)"
    checked: 2026-12-30
    expect: ["what is aws codepipeline"]
  - url: https://docs.aws.amazon.com/codebuild/latest/userguide/welcome.html
    title: "What is AWS CodeBuild? (AWS CodeBuild)"
    checked: 2026-12-30
    expect: ["what is aws codebuild"]
  - url: https://docs.aws.amazon.com/codedeploy/latest/userguide/welcome.html
    title: "What is CodeDeploy? (AWS CodeDeploy)"
    checked: 2026-12-30
    expect: ["what is codedeploy"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/deployment-guardrails.html
    title: "Deployment guardrails for updating models in production (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["deployment guardrails"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Manual notebook promotions break staging parity
A fintech fraud-scoring team trains models from Jupyter notebooks in Amazon SageMaker Studio, copies `.tar.gz` artifacts into a shared Amazon S3 folder by hand, and runs ad-hoc `update-endpoint` CLI commands to push updates. Last Friday, a model built against a mismatched feature schema overwrote staging without running evaluation checks, forcing a two-hour manual rollback. Leadership wants automated CI/CD separating model build pipelines from endpoint deployment pipelines.
:::

## Structuring SageMaker AI Pipelines as a DAG

**Amazon SageMaker AI Pipelines** turns ad-hoc notebook runs into a reproducible **directed acyclic graph (DAG)** defined in Python via the Pipelines SDK (`sagemaker.workflow`) or JSON pipeline definitions. Every step declares explicit inputs and outputs (`Properties`), so SageMaker AI tracks data dependencies, caches unchanged intermediate steps when `CacheConfig` is enabled, and logs execution lineage automatically.

Typical ML training and validation DAGs combine these core step types:

- **`ProcessingStep`**: Runs scikit-learn, Spark, or custom container scripts for feature preprocessing, dataset splitting, or post-training evaluation.
- **`TrainingStep` / `TuningStep`**: Executes managed model training or hyperparameter tuning jobs on ephemeral GPU/CPU compute clusters using preprocessed S3 outputs.
- **`ClarifyCheckStep` / `QualityCheckStep`**: Generates data quality baselines, model quality baselines, or bias metrics before promotion.
- **`ConditionStep`**: Evaluates metrics (such as `rmse <= 0.45` or `f1 >= 0.88`) read from an evaluation JSON report (`JsonGet`). If the threshold fails, the DAG branches cleanly or stops without registering a degraded model.
- **`RegisterModel` (`ModelStep`)**: Registers a passing model package into **SageMaker Model Registry** with status `PendingManualApproval` or `Approved`, capturing evaluation metrics and lineage.
- **`FailStep`**: Stops execution with an explicit diagnostic message when upstream validation catches corrupted data or failing thresholds.

:::exam-lens Separate the ML training pipeline from the deployment pipeline
On MLA-C02, notice the boundary between **SageMaker AI Pipelines** and **AWS CodePipeline**. SageMaker AI Pipelines orchestrates ML workflow steps (data prep, training, evaluation, conditional registration). **AWS CodePipeline** orchestrates software and infrastructure release stages (source pull, container/IaC build, staging deploy, integration tests, manual approval, production deploy). Connecting the two with **Amazon EventBridge** keeps training repeatable and deployments auditable.
:::

## Connecting CodePipeline, CodeBuild, CodeConnections, and CodeDeploy

Modern AWS MLOps repositories use **AWS CodeConnections** to link CodePipeline directly to GitHub, GitLab, Bitbucket, or existing AWS CodeCommit repositories (note that AWS CodeCommit is no longer open to new customers, so CodeConnections with external Git providers is the standard pattern for new setups).

A production MLOps CI/CD pipeline splits cleanly into two coordinated flows:

1. **Model build and training flow**: Code changes to `train.py`, preprocessing scripts, or `pipeline.py` trigger **CodePipeline** via CodeConnections. **CodeBuild** runs unit tests, builds custom inference Docker images into **Amazon ECR**, and upserts and starts the **SageMaker AI Pipeline** (`upsert` + `start_pipeline_execution`).
2. **Model deployment flow**: When a candidate model package transitions to `Approved` in SageMaker Model Registry, **Amazon EventBridge** matches the `SageMaker Model Package State Change` event and triggers the deployment **CodePipeline**. CodeBuild packages CloudFormation or AWS CDK templates referencing the immutable model package ARN and ECR image digest, deploys to **staging**, runs automated smoke and shadow tests, pauses at a manual approval gate (if required by compliance), and promotes to **production**.

| CI/CD service or tool | Primary responsibility in MLOps | Common failure mode to watch |
|---|---|---|
| **AWS CodeConnections** | Secure OAuth/App connection from GitHub or GitLab to CodePipeline | Expired connection token or missing branch filter triggering builds on every branch |
| **AWS CodeBuild** | Runs pytest, container builds (`docker push` to ECR), and `cdk synth` | Missing `ecr:GetAuthorizationToken` or `iam:PassRole` on the CodeBuild service role |
| **AWS CodePipeline** | Orchestrates Source, Build, Test, Approval, and Deploy stages | Artifact bucket KMS key policy blocking cross-account CodePipeline/CloudFormation reads |
| **AWS CodeDeploy / CFN** | Executes blue/green shifts for Lambda/ECS wrappers or SageMaker endpoint stacks | Missing CloudWatch rollback alarms or mismatched IAM pass-role permissions |

For **agentic AI** and **FM prompt applications**, apply the exact same pipeline discipline: store agent code (such as Strands Agents SDK graphs), OpenAPI tool schemas, prompt templates, and evaluation datasets in Git, run automated LLM evaluation suites and Bedrock Guardrails checks in CodeBuild on every pull request, and deploy versioned agent aliases or AgentCore containers through staged environments. Pinning immutable prompt versions, Knowledge Base IDs, and guardrail versions in environment parameter files ensures staging and production run identical agent graphs while pointing to isolated backend APIs and data stores.

## Automated testing strategies and rollback actions

Automated testing inside CI/CD prevents defective models and broken container updates from reaching users:

- **Pre-build static and unit checks**: Validate feature transformation functions, prompt template variable bindings, OpenAPI tool schemas, and container `/ping` and `/invocations` contracts inside CodeBuild before launching expensive GPU jobs.
- **Pipeline evaluation gates (`ConditionStep`)**: Block model registration whenever accuracy, calibration, latency, or bias metrics regress below baseline thresholds.
- **Staging endpoint smoke and shadow tests**: Deploy the approved model to a staging endpoint, send golden test payloads verifying JSON schema compliance and p95 latency, or run a **SageMaker shadow test** against sampled production traffic before shifting any customer requests.
- **Canary / linear rollouts with auto-rollback**: Configure **SageMaker AI deployment guardrails** (`BlueGreenUpdatePolicy` with `CANARY` or `LINEAR` traffic shifting) or **CodeDeploy** blue/green hooks for serverless/container APIs fronting Bedrock, paired with `AutoRollbackConfiguration` alarms on `Invocation5XXErrors` and latency.

:::warning Troubleshooting silent CodePipeline deployment stalls
When a CodePipeline CloudFormation or CodeBuild deploy stage hangs or fails updating a SageMaker endpoint, inspect three common root causes: insufficient `iam:PassRole` permission on the deployment role to pass the SageMaker execution role, an auto-rollback alarm already in `INSUFFICIENT_DATA` or `ALARM` state at deployment start, or a subnet IP shortage in `VpcConfig` when SageMaker provisions the green fleet alongside the blue fleet.
:::

## Automating retraining triggers

Production models degrade as data distributions shift or seasonal behavior changes. Rather than relying on manual calendar reminders, wire **automated retraining pipelines** using two event sources:

1. **Scheduled retraining**: An **Amazon EventBridge Scheduler** rule invokes the SageMaker AI Pipeline weekly or monthly on fresh feature store or S3 partitions.
2. **Drift-triggered retraining**: **SageMaker Model Monitor** (or a custom CloudWatch metric alarm evaluating prediction drift or Bedrock evaluation score drops) transitions a CloudWatch alarm to `ALARM`, firing an EventBridge rule that starts a new SageMaker Pipeline execution automatically.

```bash
# EventBridge rule pattern matching Model Package approval in SageMaker Model Registry
cat << 'EOF' > model-approved-pattern.json
{
  "source": ["aws.sagemaker"],
  "detail-type": ["SageMaker Model Package State Change"],
  "detail": {
    "ModelPackageGroupName": ["fraud-scoring-models"],
    "ModelApprovalStatus": ["Approved"]
  }
}
EOF

aws events put-rule \
  --name trigger-fraud-deploy-pipeline \
  --event-pattern file://model-approved-pattern.json \
  --state ENABLED
```

:::predict Predict before checking: your SageMaker Pipeline passes `ConditionStep`, registers Model Package v14 with `ModelApprovalStatus="PendingManualApproval"`, and stops. Does the EventBridge deployment rule shown above fire right away?
No. The EventBridge rule filters specifically for `"ModelApprovalStatus": ["Approved"]`. Model Package v14 waits in Model Registry until an authorized reviewer (or an automated shadow-test evaluation step) calls `update_model_package` to change its status to `Approved`.
:::

Returning to the fintech fraud team, moving notebook logic into a versioned SageMaker AI Pipeline with a `ConditionStep` gate, connecting Git via CodeConnections to CodePipeline and CodeBuild, and wiring EventBridge approval events to canary CloudFormation deployments eliminates ad-hoc S3 copies and enforces repeatable validation before any endpoint changes.
