---
id: aip-l-1.2c
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.2]
lang: en
title: "Customizing foundation models and managing their lifecycle"
summary: "Choosing among fine-tuning, reinforcement fine-tuning, model distillation, custom model import, SageMaker JumpStart fine-tuning, and Model Registry versioning and deployment."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
    title: "Customize your model to improve its performance for your use case"
    checked: 2026-12-06
    expect: ["Supervised fine-tuning", "Reinforcement fine-tuning"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
    title: "Customize a model with distillation in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["synthetic data", "requestMetadata"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/import-pre-trained-model.html
    title: "Import a pre-trained model into Amazon Bedrock"
    checked: 2026-12-06
    expect: ["custom model import jobs", "proprietary model weights"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-registry.html
    title: "Model Registration Deployment with Model Registry"
    checked: 2026-12-06
    expect: ["Model Registry", "approval status"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/jumpstart-fine-tune.html
    title: "Fine-Tune a Model"
    checked: 2026-12-06
    expect: ["transfer learning", "model.tar.gz"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A healthcare software provider needs an extraction model that formats clinical discharge summaries into strict institutional JSON schemas. Prompting a large flagship model achieves high accuracy, but per-token inference cost and response latency exceed production budgets. Meanwhile, another team already trained proprietary open-weight models on Amazon SageMaker AI and wants unified inference, strict version lineage, and formal deployment approvals before models reach production. You must select the right customization approach for each team and establish versioned lifecycle governance.
:::

## What you need to know

### Supervised and reinforcement fine-tuning in Amazon Bedrock

Amazon Bedrock supports three managed customization methods, billed by processed tokens (tokens in training corpus multiplied by epochs) plus monthly model storage per custom model:

- **Supervised fine-tuning.** Trains a supported foundation model (such as select Amazon Nova, Claude 3 Haiku, or Meta Llama models in supported Regions like `us-east-1` or `us-west-2`) using a labeled dataset of input-output pairs. Adjusting the model parameters improves accuracy on the exact task patterns shown in training data.
- **Reinforcement fine-tuning.** Improves alignment through feedback-based learning rather than labeled output pairs. You provide prompt datasets or existing Bedrock invocation logs and define reward functions in AWS Lambda that score candidate outputs. Bedrock automates iterative training and surfaces real-time metrics to track learning progress.

### Model distillation for smaller, faster models

When a large teacher model already meets quality goals but costs too much or runs too slowly in production, **model distillation** transfers that capability to a smaller, faster, cost-efficient student model. Amazon Bedrock automates distillation in a single workflow that splits augmented data into training and validation sets and keeps the resulting distilled model private to your account.

You can feed a distillation job in two ways:

- **Prompt `.jsonl` datasets (with optional golden examples).** Bedrock calls the teacher model and may apply proprietary data synthesis techniques to generate diverse synthetic data (up to 15,000 prompt-response pairs), incurring teacher on-demand inference charges for synthesis.
- **CloudWatch and S3 invocation logs.** When invocation logging is enabled, you can filter logs using `requestMetadata` attached to `InvokeModel` or `Converse` calls. You can pass prompts only (having Bedrock regenerate teacher answers) or reuse recorded prompt-response pairs directly without regenerating teacher responses, provided the distillation job's teacher model matches the model recorded in the log.

| Customization method | Training signal | Primary advantage | Key requirement or cost note |
|---|---|---|---|
| Supervised fine-tuning | Labeled input-output pairs | Teaches specific style or task output | Supported FM in supported Region; charged by tokens times epochs |
| Reinforcement fine-tuning | AWS Lambda reward functions | Aligns quality without full labeled answers | Requires prompt dataset or logs plus Lambda reward logic |
| Model distillation | Teacher responses or invocation logs | Compresses teacher quality into smaller student | Data synthesis up to 15k pairs bills teacher on-demand rates |
| Custom model import | Pre-trained external weights | Bring proprietary weights into Bedrock | Supports open-source FMs or SageMaker-trained Amazon Nova |
| SageMaker JumpStart fine-tuning | S3 `data.csv` or `.jpg` class folders | Full control over GPU instances and hyperparameters | S3 bucket must reside in the same AWS Region |

### Importing external and SageMaker-trained models

If your data science team already customized a model outside Amazon Bedrock, you have two import paths:

- **Custom model import jobs.** Import customized open-source foundation models (such as Llama or Mistral AI) that hold proprietary model weights to run on-demand inference and use Bedrock features.
- **Custom model creation for Amazon Nova.** Import an Amazon Nova model fine-tuned on Amazon SageMaker AI using specialized SageMaker AI training recipes.

When fine-tuning directly in Amazon SageMaker JumpStart, you perform transfer learning on any model whose model card lists `fine-tunable` as `Yes`. Place training data in an Amazon S3 bucket in the **same AWS Region** (text models require a `data.csv` with integer class labels in column 1 and text in column 2; vision models require class subdirectories holding `.jpg` files). You select GPU compute such as `p3.2xlarge` (1 GPU), `p3.8xlarge` (4 GPUs), `p3.16xlarge` (8 GPUs), or `p3dn.24xlarge` (8 GPUs), along with `p2` or `g4` options, and tune hyperparameters including `Epochs`, `Learning rate`, and `Batch size` (multiplying per-GPU batch size by GPU count on multi-GPU instances). JumpStart outputs the trained artifact to S3 as `model.tar.gz` and records the parent model, training job ARN, and output path.

### Versioning, governance, and lifecycle in Model Registry

Training a custom model is only half the operational challenge; teams also need reproducible governance as versions evolve. Amazon SageMaker Model Registry provides a central catalog for production models:

- **Cataloging and lineage.** Group iterations of a model solving one problem into a **Model Package Group** (Model Group), register each pipeline run as a numbered **model version**, and organize groups into **Collections**. Model Registry tracks lineage for reproducibility, associates training metrics metadata, and surfaces Amazon SageMaker Model Cards.
- **Staging, approval, and deployment.** Define a staging construct for model lifecycle progression, manage each version's **approval status** before promotion, share approved models across users, and trigger automated CI/CD production deployments when a new version is approved.

## How it works in practice

The healthcare team uses a flagship teacher model in production while tagging discharge-summary requests with `requestMetadata` on `Converse` API calls. With invocation logging enabled, those tagged logs can later feed an Amazon Bedrock Model Distillation job using recorded prompt-response pairs to train a smaller student model without paying to regenerate teacher outputs:

```python
import boto3

client = boto3.client("bedrock-runtime", region_name="us-east-1")
MODEL_ID = "anthropic.claude-opus-4-7"

response = client.converse(
    modelId=MODEL_ID,
    messages=[
        {
            "role": "user",
            "content": [
                {
                    "text": "Extract diagnosis and follow-up instructions as JSON."
                }
            ],
        }
    ],
    requestMetadata={
        "useCase": "discharge-summary-json",
        "environment": "production",
    },
)

print(response["output"]["message"]["content"][0]["text"])
```

Meanwhile, the data science team registers fine-tuned JumpStart `model.tar.gz` artifacts from their SageMaker pipeline into a SageMaker Model Registry Model Group. A reviewer inspects the attached training metrics and Model Card, updates the model version's approval status, and lets the CI/CD pipeline promote the approved version through staging to production, or import open-weight or Nova customizations into Amazon Bedrock for unified invocation.

:::predict A support team wants a smaller model because its current model costs more than planned. The candidate completes distillation, but the held-out set shows more missed required fields. Should it replace the current model?
No. The cost goal does not override the response contract. Keep the current version while the team investigates the failures, revises the candidate or its examples, and repeats evaluation against the held-out requirements before deployment.
:::

Choose customization from a measured gap. If a prompt and retrieval provide the needed context and format, additional training adds work without a demonstrated benefit. Supervised fine-tuning is relevant when labeled examples teach a repeatable response pattern. Reinforcement fine-tuning fits a use case where the training signal can evaluate outputs against defined criteria. Distillation can transfer a larger model’s behavior into a smaller model using generated training examples, but the team must review those examples and evaluate the resulting model. Custom model import and SageMaker JumpStart provide different control paths, so compare their hosting and lifecycle responsibilities before selecting one.

Keep dataset provenance and evaluation evidence with each candidate. Separate training examples from the held-out cases used to check behavior, and look for failures in the exact task that justified customization. A successful training job only means the job completed. It does not show that the model is suitable for the application. In Model Registry, version the candidate and make deployment a deliberate, reviewable step. After release, monitor the same quality measures and operational signals used during evaluation. If performance falls below the accepted range, use the documented rollback or retraining process rather than treating the newest version as automatically better.

:::warning Common pitfalls
- **Distilling from mismatched invocation logs.** If you reuse prompt-response pairs from invocation logs, the teacher model configured in the distillation job must match the model recorded in the logs, or the logs are ignored.
- **Overlooking synthetic data charges in distillation.** Enabling Bedrock data synthesis can expand the dataset up to 15,000 pairs and bills your account at the teacher model's on-demand inference rates.
- **Placing SageMaker JumpStart training data in a different Region.** The S3 training bucket must reside in the same AWS Region as your SageMaker environment because cross-Region requests are not supported.
- **Forgetting to scale batch size across multi-GPU instances.** On multi-GPU instances such as `p3.8xlarge` (4 GPUs), divide total batch size across GPUs or multiply your per-GPU batch size by GPU count.
- **Using the wrong Bedrock import workflow for Nova vs open-source models.** Open-source weights (Llama, Mistral AI) use custom model import jobs, whereas SageMaker-trained Amazon Nova models require specialized SageMaker training recipes and Bedrock custom model creation.
:::

:::exam-lens Exam focus
- Match Bedrock customization methods to requirements: supervised fine-tuning (labeled pairs), reinforcement fine-tuning (Lambda reward functions), and model distillation (teacher-to-student compression with `.jsonl` prompts or `requestMetadata`-filtered invocation logs).
- Know the two Bedrock import paths: custom model import jobs for open-source FMs and custom model creation with specialized SageMaker AI recipes for fine-tuned Amazon Nova models.
- Remember SageMaker JumpStart fine-tuning requirements: `fine-tunable: Yes`, same-Region S3 bucket, `data.csv` vs `.jpg` subdirectories, `Epochs`/`Learning rate`/`Batch size`, and `model.tar.gz` output.
- Know SageMaker Model Registry concepts: Model Package Groups, model versions, Collections, Model Cards, lineage, staging constructs, approval status, and CI/CD automation.
:::

## Summary

- Use supervised fine-tuning for labeled task adaptation, reinforcement fine-tuning when AWS Lambda reward functions evaluate quality better than static labels, and distillation to transfer teacher accuracy into a smaller, cheaper student model.
- Tag production `InvokeModel` or `Converse` requests with `requestMetadata` so distillation jobs can filter and reuse existing invocation logs.
- Import external open-source models with custom model import jobs or bring SageMaker-trained Nova models into Amazon Bedrock using specialized training recipes.
- Track model versions, training metrics, lineage, staging lifecycle, and approval status in SageMaker Model Registry to automate safe CI/CD deployments.
