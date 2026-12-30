---
id: mla2-l-3.3b
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-3.3]
lang: en
title: "Managing model lineage, MLflow, Bedrock prompts, and RAG refresh cycles"
summary: "Govern model versions and audit lineage with SageMaker Model Registry and managed MLflow, version prompts in Amazon Bedrock Prompt Management, and automate RAG knowledge base sync pipelines."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-registry.html
    title: "Model Registration Deployment with Model Registry (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["sageMaker model registry", "model registry"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/mlflow.html
    title: "Accelerate generative AI development using managed MLflow on Amazon SageMaker AI (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["managed mlflow on amazon sagemaker ai"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management.html
    title: "Construct and store reusable prompts with Prompt management in Amazon Bedrock (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["prompt management"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-create.html
    title: "Create a knowledge base by connecting to a data source in Amazon Bedrock Knowledge Bases (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["knowledge base"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Audit findings on untraceable FM fine-tunes and stale RAG answers
During an internal model risk audit, a financial advisory team could not prove which dataset snapshot produced the fine-tuned Llama model currently serving production traffic, nor which prompt wording generated Tuesday's compliance summaries. Simultaneously, support engineers discovered that product policy updates uploaded to Amazon S3 three days earlier had never been indexed into the team's Amazon Bedrock Knowledge Base because nobody ran a manual console sync.
:::

## Governing versions and lineage with SageMaker Model Registry

**Amazon SageMaker Model Registry** acts as the central system of record bridging experimentation and production deployment. Instead of tracking S3 paths in spreadsheets, teams organize assets cleanly into three levels:

1. **Model Package Groups**: A logical container holding all iterations of a model built for one business problem (for example, `credit-risk-classifier` or `support-fm-finetune`).
2. **Model Versions (`ModelPackage`)**: Each pipeline run or fine-tuning job appends a numbered immutable version pointing to the model artifact S3 URI (or custom Bedrock fine-tuned model ARN), container image digest, evaluation metrics (`ModelMetrics`), drift baselines, and **Amazon SageMaker Model Cards** documentation.
3. **Collections**: Logical groupings across Model Package Groups to organize models by domain, business unit, or risk tier.

Every model version carries an explicit lifecycle approval state (`PendingManualApproval`, `Approved`, or `Rejected`) along with **staging constructs** and **cross-account sharing** (via AWS Resource Access Manager). Automatic **SageMaker ML Lineage Tracking** connects datasets, preprocessing jobs, training runs, evaluation artifacts, and endpoints in a queryable graph for regulatory audits.

## Tracking experiments and GenAI runs with managed MLflow

While Model Registry governs deployment-ready release candidates, **managed MLflow on Amazon SageMaker AI** tracks the fast iterative experimentation loop for both classical ML and generative AI:

- **MLflow Tracking Server**: Managed serverless or provisioned MLflow server integrated with IAM authentication (`sagemaker-mlflow` plugin), eliminating the overhead of running self-hosted tracking databases.
- **Experiment and run logging**: Log hyperparameters, LoRA rank/alpha settings, dataset versions, loss curves, and prompt templates across hundreds of fine-tuning trials.
- **GenAI evaluation and trace comparison**: Compare prompt variations, temperature settings, RAG chunking sizes, and LLM-as-a-judge scores side by side, then promote the winning run directly into **SageMaker Model Registry** via `register_model` so audit lineage remains unbroken from notebook experiment to production endpoint.

| Capability | Managed MLflow on SageMaker AI | SageMaker Model Registry | Amazon Bedrock Prompt Management |
|---|---|---|---|
| **Primary phase** | Iterative training, fine-tuning, and prompt experimentation | Release governance, approval gates, and CI/CD triggers | Prompt authoring, variable binding, and runtime invocation |
| **Core artifacts** | Runs, metrics, parameters, artifacts, prompt logs | Model Package Groups, immutable versions, Model Cards | Prompt templates, variants, model/parameter configs, immutable versions |
| **Audit / approval** | Compares trial metrics and registers winning models | `PendingManualApproval` / `Approved` / `Rejected` + IAM/RAM sharing | Draft vs numbered immutable prompt versions referenced by ARN |

:::exam-lens Distinguish experiment tracking from release governance
On MLA-C02, if a team needs to compare 40 hyperparameter or LoRA fine-tuning runs and inspect training curves, choose **managed MLflow on SageMaker AI**. If the team needs approval workflows, Model Cards, cross-account deployment promotion, and EventBridge CI/CD triggers, choose **SageMaker Model Registry**. For fine-tuned FMs, store the fine-tuned weights/metadata in Model Registry and automate deployment via versioned Bedrock Provisioned Throughput or SageMaker endpoints.
:::

## Versioning prompts and testing in Bedrock Prompt Management

Hardcoding multi-paragraph system prompts inside Python application files forces full code deployments just to fix wording or adjust `temperature`. **Amazon Bedrock Prompt Management** decouples prompt lifecycle from application code:

- **Reusable templates with variables**: Define structured prompts containing `{{variable}}` placeholders (for example, `{{customer_tier}}` and `{{policy_excerpt}}`) paired with a target model, inference profile, and inference parameters (`temperature`, `topP`, `maxTokens`).
- **Prompt variants and testing**: Create side-by-side variants (for example, concise vs. chain-of-thought instructions) inside the prompt builder or automated prompt testing pipelines, run identical test cases, and compare latency and accuracy scores before selecting a winner.
- **Immutable prompt versions**: Publish a numbered version (`version: "1"`, `"2"`, etc.) once tested. Production applications and **Amazon Bedrock Flows** nodes invoke the prompt by its immutable version ARN (`arn:aws:bedrock:region:account:prompt/PROMPT_ID:2`), ensuring an engineer editing the `DRAFT` prompt in the console never alters live production behavior.

:::warning Never bind production applications to the DRAFT prompt version
Referencing the mutable `DRAFT` state in production exposes live users to half-edited prompts during author iterations. Always publish an immutable numbered version in Prompt Management and promote the version number through staging and production environment configuration or CI/CD variables.
:::

## Automating RAG refresh cycles and KB ingestion pipelines

A RAG system is only as current as its vector index. Relying on manual console "Sync" clicks leaves policy updates invisible to users for days. Automate **Knowledge Base refresh cycles** with event-driven orchestration:

1. **S3 Event Notifications to EventBridge and Step Functions**: Enable Amazon EventBridge notifications on the source S3 bucket. When documents are created, updated, or deleted under the knowledge base prefix, EventBridge triggers an **AWS Step Functions** state machine (or AWS Lambda function) that batches rapid uploads (avoiding redundant overlapping syncs) and calls `StartIngestionJob` on the Bedrock Knowledge Base.
2. **Incremental vs. full sync (`GetIngestionJob`)**: Bedrock Knowledge Bases computes content hashes during ingestion so only new, modified, or deleted S3 objects are re-chunked and re-embedded, keeping vector refresh jobs fast and cost-effective. After triggering `StartIngestionJob`, poll `GetIngestionJob` inside Step Functions (using a Wait state and Choice loop) until status reaches `COMPLETE`, logging `statistics` (`numberOfDocumentsScanned`, `numberOfNewDocumentsIndexed`, `numberOfDocumentsFailed`) to CloudWatch and sending an Amazon SNS alert if any document fails parsing.
3. **Real-time direct ingestion (`IngestKnowledgeBaseDocuments`)**: For urgent single-document updates (such as a breaking compliance memo or dynamic catalog item) that cannot wait for a scheduled full data-source scan, use the `IngestKnowledgeBaseDocuments` API to upsert or delete individual documents with custom inline metadata immediately.
4. **Automating fine-tuned FM versioning**: When fine-tuning foundation models in Amazon Bedrock or SageMaker JumpStart, tag every fine-tuned model ARN with the exact training dataset S3 version ID, evaluation job score, and Model Package Group entry before updating Provisioned Throughput or SageMaker endpoint configurations through CI/CD.

In the Python workbench below, complete the Boto3 automation script that triggers a Bedrock Knowledge Base ingestion job and approves a passing Model Package version in SageMaker Model Registry.

```oca-lab
{
  "id": "mla2-l-3-3b-rag-registry-python",
  "type": "code",
  "lang": "python",
  "file": "promote_and_sync.py",
  "title": "Automate Knowledge Base sync and Model Registry approval",
  "prompt": "Complete promote_and_sync.py by calling start_ingestion_job with knowledgeBaseId and dataSourceId, and update_model_package with ModelApprovalStatus set to 'Approved'.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services, Amazon SageMaker, Amazon Bedrock, and AWS are trademarks of Amazon Web Services, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "starter": "def trigger_kb_sync(bedrock_agent, kb_id, ds_id):\n    # Replace TODO with start_ingestion_job call\n    return bedrock_agent.TODO(\n        knowledgeBaseId=kb_id,\n        dataSourceId=ds_id,\n    )\n\ndef approve_model(sm_client, pkg_arn):\n    # Replace TODO with Approved status\n    return sm_client.update_model_package(\n        ModelPackageArn=pkg_arn,\n        ModelApprovalStatus=\"TODO\",\n        ApprovalDescription=\"Passed evaluation gates\",\n    )\n",
  "hint": "Use bedrock_agent.start_ingestion_job(...) and ModelApprovalStatus=\"Approved\".",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Replace both TODO placeholders with the exact Boto3 method name (start_ingestion_job) and approval status ('Approved')."
    }
  ],
  "tests": [
    {
      "name": "Calls start_ingestion_job on bedrock-agent client",
      "mustMatch": "bedrock_agent\\.start_ingestion_job\\(",
      "okMsg": "Knowledge base ingestion trigger uses start_ingestion_job.",
      "failMsg": "Call bedrock_agent.start_ingestion_job(knowledgeBaseId=kb_id, dataSourceId=ds_id)."
    },
    {
      "name": "Sets ModelApprovalStatus to Approved",
      "mustMatch": "ModelApprovalStatus\\s*=\\s*[\"']Approved[\"']",
      "okMsg": "Model Registry package status updated to Approved.",
      "failMsg": "Set ModelApprovalStatus=\"Approved\" inside update_model_package."
    }
  ]
}
```

:::predict Predict before checking: an S3 bucket receives 500 PDF uploads over 90 seconds from a nightly CMS export. If your Lambda calls `StartIngestionJob` synchronously on every single `ObjectCreated` event without batching, what happens?
Bedrock rejects concurrent ingestion jobs on the same data source with a conflict/throttling error once a job is already in progress. Place an **SQS queue** or **EventBridge Scheduler / Step Functions** debounce window in front of `StartIngestionJob` so one batched ingestion job processes all 500 files cleanly.
:::

Returning to the opening audit findings, logging fine-tuning trials in **managed MLflow**, registering promoted weights in **SageMaker Model Registry** with Model Cards, publishing immutable versions in **Bedrock Prompt Management**, and automating `StartIngestionJob` via S3 EventBridge events establish full end-to-end traceability and fresh RAG retrieval.
