---
id: pca-l-2.4
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.4]
lang: en
title: "End-to-end ML workflows on Gemini Enterprise Agent Platform and AI Hypercomputer"
summary: "How to provision and automate the ML lifecycle: Agent Platform pipelines, data preparation and feature integration, training and serving on GPUs and TPUs with AI Hypercomputer, consumption models and cost control for large AI workloads."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/pipelines/introduction
    title: "Introduction to pipelines (Google Cloud ML platform)"
    checked: 2026-11-24
    expect: ["pipelines"]
  - url: https://cloud.google.com/ai-hypercomputer/docs
    title: "AI Hypercomputer documentation"
    checked: 2026-11-24
    expect: ["ai hypercomputer"]
  - url: https://cloud.google.com/tpu/docs/intro-to-tpu
    title: "Introduction to Cloud TPU"
    checked: 2026-11-24
    expect: ["tpu"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs"
    checked: 2026-11-24
    expect: ["spot vm"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ML platform standardizes training, evaluation, and model monitoring
An insurance company's data science team trains a claims-fraud model in notebooks on one data scientist's workstation. Each new version takes two weeks to reach production because an engineer rewrites the notebook as a service, and nobody can reproduce last quarter's model. The team also wants to fine-tune a large language model on claim notes, and the finance director has seen a GPU bill from another project that doubled the monthly cloud spend. The architect must design an end-to-end ML workflow that is automated, reproducible and cost-controlled.
:::

## Design end-to-end ML workflows on managed agent and AI platforms

### The ML lifecycle

An ML system has repeatable stages: **data ingestion and preparation**, **feature engineering**, **training**, **evaluation**, **registration** of the approved model, **deployment** for online or batch prediction, and **monitoring** for quality and drift, which triggers retraining. MLOps applies software delivery practices to these stages: version everything (data, code, parameters, models), automate the pipeline, and test before promotion.

### Pipelines on the managed ML platform

**Agent Platform Pipelines** (the pipelines capability of Google's managed ML platform, documented historically as Vertex AI Pipelines) run ML workflows defined with the Kubeflow Pipelines SDK or TFX. Each step is a containerized component; the platform records **lineage** (which data and code produced which model) and **metadata**, schedules runs, and stores artifacts. Pipelines connect to the rest of the platform: managed datasets, training jobs (custom containers or prebuilt), hyperparameter tuning, the **model registry**, and **endpoints** for online prediction or batch prediction jobs. **Model monitoring** compares serving data with training data to detect skew and drift.

### Data integration

Training data usually lives in BigQuery and Cloud Storage. Pipelines read it directly (BigQuery export or query components), Dataflow prepares large datasets, and a **feature store** capability serves consistent features for training and online prediction, so the model sees the same feature definitions in both places. Data access follows the same IAM, policy tag and VPC Service Controls rules as analytics.

### Compute for training and serving: AI Hypercomputer

**AI Hypercomputer** is Google's integrated stack for AI workloads: accelerator-optimized VMs with GPUs, **Cloud TPUs**, high-bandwidth networking between accelerators, storage options tuned for training data, and software such as frameworks and orchestration on GKE or managed training. Choices:

| Need | Typical choice |
|---|---|
| Small or medium training, broad framework support | Managed training jobs or GKE with GPUs |
| Large-scale training of transformer models | TPUs or large GPU clusters (AI Hypercomputer) |
| Online inference with low latency | Endpoints or GKE with GPUs or TPUs sized to traffic |
| Batch inference over millions of records | Batch prediction jobs or Cloud Run jobs, possibly on Spot capacity |
| Event-driven pre- and post-processing | Cloud Run functions |

### Consumption models

Accelerator cost depends on how you buy it: **on-demand** (flexible, highest price), **Spot** (deep discount, can be interrupted, suits fault-tolerant training with checkpoints and batch inference), **committed use** (discount for steady use), and **reservations or calendar-based capacity** for planned large runs. Large training jobs fail expensively when capacity is not available, so plan capacity in advance for big runs.

### Fine-tuning large models

Before training from scratch, try **prompting**, then **grounding**, then **parameter-efficient tuning** of a foundation model on the managed platform. Tuning needs curated, labeled examples and an evaluation set; the tuned model is deployed to an endpoint with the same safety controls as the base model.

### Governance for ML assets

Models, datasets and features are assets like code and need the same governance. Keep a model registry with an owner, intended use, training data version, evaluation results and approval record for every production model. Restrict who can deploy to production endpoints, and route deployments through the pipeline rather than the console. Document known limitations and the groups of users for whom the model was tested. When a model is retired, undeploy it from endpoints and keep the registry entry for audit. Regulators and customers increasingly ask how an automated decision was made; lineage and registry records answer that question.

## Track datasets, training jobs, model registries, and drift alerts

The architect's design for the insurer:

1. **Data**: claims features computed in BigQuery by scheduled SQL; claim notes in Cloud Storage; a feature store view serves the same features online.
2. **Pipeline** with components: extract training data from BigQuery, validate data quality, train with a custom container, evaluate against the current production model on a fixed test set, register the model if precision improves and bias checks pass, deploy to an endpoint with 10 percent traffic, then 100 percent after a week of monitoring.

```python
from kfp import dsl

@dsl.pipeline(name="claims-fraud-training")
def pipeline(project: str, train_table: str):
    data = extract_op(project=project, table=train_table)
    checks = validate_op(dataset=data.outputs["dataset"])
    model = train_op(dataset=data.outputs["dataset"]).after(checks)
    eval_ = evaluate_op(model=model.outputs["model"], baseline="fraud-prod")
    with dsl.If(eval_.outputs["better"] == "true"):
        register_op(model=model.outputs["model"])
```

3. **Compute**: training on Spot GPU VMs with checkpoints every 15 minutes; the LLM tuning job scheduled on reserved accelerator capacity for one weekend per month.
4. **Monitoring**: model monitoring alerts when feature distributions drift; drift triggers the pipeline.
5. **Cost**: budgets per project with alerts at 50 and 90 percent, labels per pipeline run, and a monthly report of accelerator hours.

New model versions now reach production in two days, and every model in the registry links to the data and code that produced it.

Automate skew and drift monitoring on live prediction inputs so silent upstream schema or distribution changes trigger retraining reviews early.

:::predict Why is a versioned model registry essential in production ML workflows?
It links every deployed prediction endpoint back to exact training data, hyperparameters, evaluation metrics, and rollback artifacts.
:::

:::warning Avoid deploying experimental notebook models directly to customer traffic
- **Notebook-to-production by hand.** Slow and not reproducible. Package steps as pipeline components.
- **No evaluation gate.** A worse model can replace a better one. Compare against the production baseline automatically.
- **Different feature logic in training and serving.** Predictions drift silently. Share feature definitions.
- **On-demand GPUs for everything.** Costs explode. Use Spot with checkpoints, commitments and reservations where they fit.
- **Training from scratch when tuning works.** It wastes time and accelerators. Start with foundation models.
- **No monitoring after deployment.** Model quality decays as data changes. Monitor skew and drift.

- **No owner for accelerator spend.** GPU jobs left running overnight cost more than a month of other services. Label jobs, set budgets per team and stop idle resources automatically.
:::

:::exam-lens Govern ML lifecycle stages from feature preparation through monitoring
- Design an automated ML lifecycle with pipelines, model registry, endpoints and monitoring.
- Integrate training data from BigQuery and Cloud Storage with consistent features.
- Choose GPUs, TPUs and AI Hypercomputer components for training and serving.
- Choose on-demand, Spot, committed or reserved accelerator capacity.
- Prefer tuning foundation models over training from scratch when it meets the need.

Key takeaways:

- MLOps automates and versions every stage from data to monitoring.
- Pipelines record lineage and gate promotion on evaluation.
- AI Hypercomputer provides GPUs, TPUs, networking and storage for large AI workloads.
- Consumption models decide accelerator cost; plan capacity for big runs.
- Monitor deployed models and retrain on drift.
:::
