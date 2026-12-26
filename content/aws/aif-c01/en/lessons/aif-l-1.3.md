---
id: aif-l-1.3
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-1.3]
lang: en
title: "The AI/ML development lifecycle: pipeline stages, model sources and production options"
summary: "The stages of an ML pipeline from business goal to monitoring, where models come from, how they are served in production, and which AWS services support each stage."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI?"
    checked: 2026-11-24
    expect: ["sagemaker"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/machine-learning-lens/machine-learning-lens.html
    title: "Machine Learning Lens (AWS Well-Architected)"
    checked: 2026-11-24
    expect: ["machine learning lens"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/sms.html
    title: "Amazon SageMaker Ground Truth"
    checked: 2026-11-24
    expect: ["ground truth"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/feature-store.html
    title: "Amazon SageMaker Feature Store"
    checked: 2026-11-24
    expect: ["feature store"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
    title: "SageMaker JumpStart (Amazon SageMaker AI)"
    checked: 2026-11-24
    expect: ["jumpstart"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock?"
    checked: 2026-11-24
    expect: ["amazon bedrock", "foundation models"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
    title: "AIF-C01 exam guide, Domain 1 (AWS)"
    checked: 2026-11-24
    expect: ["kiro", "amazon quick"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An energy utility wants to predict which transformers in its network are likely to fail in the next 90 days, so field crews can replace them before an outage. A data scientist built a promising model in a notebook last quarter, but nobody knows how to get it into production, who owns it, or how to keep it accurate. The operations manager raises a ticket: "We need a repeatable process from data to a live model, with clear stages and named AWS services, before we fund phase two." The cloud architect sets out the lifecycle.
:::

## What you need to know

### The stages of an ML pipeline

The AWS Well-Architected Machine Learning Lens describes the ML lifecycle as a set of phases. In plain terms:

1. **Business goal and problem framing.** What decision will the model support, and how will success be measured? "Reduce unplanned transformer outages by 20 percent" is a goal. Framing turns it into an ML task: binary classification, fail within 90 days yes or no.
2. **Data collection.** Gather sensor readings, maintenance records, weather and asset age from their source systems into a central store such as Amazon S3.
3. **Data preparation (pre-processing).** Clean missing values, fix units, join sources and split into training, validation and test sets.
4. **Feature engineering.** Turn raw data into inputs the model can learn from, such as "average oil temperature over 30 days" or "years since last service". Features can be stored and shared in a feature store.
5. **Labeling.** For supervised learning, each training example needs the right answer. Here: did this transformer fail within 90 days of the reading?
6. **Model training.** Run the algorithm on the training data.
7. **Hyperparameter tuning.** Try different settings of the algorithm (such as tree depth or learning rate) and keep the best.
8. **Evaluation.** Measure the model on data it has not seen, using metrics chosen at framing time.
9. **Deployment.** Make the model available for inference: an endpoint, a batch job or an API.
10. **Monitoring and feedback.** Watch the model in production, detect drift in data or quality, and feed new labeled data back into retraining.

The pipeline is a loop, not a line. Monitoring results send work back to data collection and training.

### AWS services for each stage

| Stage | AWS service or feature |
|---|---|
| Collect and store data | Amazon S3, AWS Glue |
| Prepare data | SageMaker Data Wrangler, AWS Glue |
| Store and share features | SageMaker Feature Store |
| Label data | SageMaker Ground Truth |
| Train and tune | SageMaker AI training jobs, automatic model tuning |
| Build without code | SageMaker Canvas |
| Pre-trained and open models | SageMaker JumpStart, Amazon Bedrock |
| Register and approve models | SageMaker Model Registry |
| Deploy | SageMaker AI endpoints, batch transform |
| Monitor | SageMaker Model Monitor |
| Automate the whole flow | SageMaker Pipelines |

The exam guide also names **Amazon Quick**, a workspace where business users work with data, reports and AI assistants, and **Kiro**, an AWS AI tool for developers that helps write and change code. You only need to recognize where they sit: Quick on the business user side, Kiro on the developer side, Bedrock and SageMaker AI for building and running models.

### Where models come from

- **Open-source or third-party pre-trained models.** You start from a model someone else trained on large data. SageMaker JumpStart and Amazon Bedrock offer many. This saves time and training cost.
- **Fine-tuned models.** You take a pre-trained model and continue training it on your own data for your task.
- **Custom models trained from scratch.** You build the model yourself on your own data. For tabular problems like transformer failure this is common and affordable. For large foundation models, training from scratch is rarely worth the cost.

### Ways to use a model in production

| Option | What it means | Tradeoff |
|---|---|---|
| Managed API service | Call a model hosted by the provider, such as a foundation model in Amazon Bedrock | No infrastructure to run; pay per use; less control over the runtime |
| Self-hosted API | Deploy the model on your own endpoint, such as a SageMaker AI endpoint or containers you run | Full control and customization; you size, scale, patch and pay for the capacity |

## How it works in practice

The architect writes the lifecycle plan for phase two.

```text
Transformer failure model: lifecycle plan (ticket OPS-3310)

Goal       Cut unplanned transformer outages by 20% in 12 months
Framing    Binary classification: fail within 90 days (yes/no), weekly score per asset
Data       SCADA sensor exports + maintenance system + weather -> s3://grid-ml-raw/
Prepare    Glue job nightly: clean, join, aggregate per asset per week
Features   oil_temp_avg_30d, load_peak_7d, age_years, days_since_service
           -> SageMaker Feature Store (shared with the reliability team)
Labels     From outage records: failed_within_90d = 1 / 0
Train      SageMaker AI training job, XGBoost built-in algorithm, tuning on recall
Evaluate   Hold-out year 2025, minimum recall 0.75 at precision 0.30
Register   SageMaker Model Registry, status PendingManualApproval
Deploy     Batch transform every Monday 05:00 -> list for field crews
Monitor    SageMaker Model Monitor on input data; quarterly review of recall
Retrain    Every quarter, or when drift alarm fires
```

### Why batch and self-hosted here

Field crews plan their week on Monday morning. Nobody needs a score in milliseconds, so a weekly batch transform is cheaper than a real-time endpoint. The model is a custom XGBoost model on the utility's own data, so it is self-hosted on SageMaker AI rather than called from a managed FM API.

### Who owns what

The plan names an owner per stage: the data engineering team owns collection and preparation, the data scientist owns training and evaluation, the operations manager approves models in the registry, and the platform team owns deployment and monitoring. Clear ownership is what turned a notebook into a product.

### Worked example: make the lifecycle auditable at handoffs

The utility's notebook is an experiment, not yet a production process. At framing, write the failure window, scoring cadence, and business measure so the data pipeline and evaluation can serve the same objective. For each data source, assign an owner and preserve a reproducible snapshot or version reference. Preparation should document joins, missing values, and feature calculations so the next run produces comparable inputs. Training records must connect code, data, and parameters to a model artifact. Evaluation should use held-out examples and the metric that reflects the operational cost of missed failures versus unnecessary inspections. Before deployment, record who reviews the result and approves promotion. After release, log the model version with each score and monitor both input data and model quality against the baseline. A monitored shift should create a review task, not silently retrain and replace the deployed artifact. The team's ownership table should cover collection, features, training, approval, endpoint or batch operation, and retraining. Those records let operations explain which model produced a weekly list, reproduce it, and roll back a poor version. They also reveal whether the model's output still justifies the cost of collecting and processing data.

### Release review: preserve a rollback path

The utility should compare the candidate's results with the current operating process, not only with its notebook metrics. Document the expected weekly list size, the cost of sending crews to healthy transformers, and the risk of missing an impending failure. Keep the prior approved model available so a release can be rolled back if the new version produces an unexpected change. A score list should identify the model version and generation time, and field feedback should flow back to the team as labeled evidence only after validation. These decisions connect technical monitoring to an accountable service owner and a practical response when quality changes.

:::predict The transformer model looked promising in a notebook, but no one can identify its production owner or reproduce its training; what lifecycle evidence should phase two require?
Require a repeatable, versioned pipeline from collected and prepared data through features, labels, training, tuning, and held-out evaluation. Register the model for named approval, record the deployed version with scores, assign monitoring and retraining owners, and define the operational metric that justifies continued use.
:::
```oca-lab
{
  "id": "aif-c01-transformer-lifecycle-release",
  "type": "branch",
  "title": "Turn the transformer notebook into a controlled production model",
  "start": "repeat",
  "nodes": {
    "repeat": {
      "prompt": "The utility has a promising notebook but cannot reproduce its training or name the model owner. What should the phase-two plan establish first?",
      "choices": [
        {
          "label": "Version the data, code, features, and training configuration in a repeatable pipeline with named stage owners.",
          "verdict": "best",
          "outcome": "The team can reproduce a run and identify who is accountable at each handoff.",
          "explain": "A notebook alone does not capture a repeatable production process. Linking inputs, code, settings, and ownership makes training traceable.",
          "next": "promote"
        },
        {
          "label": "Deploy the notebook output directly and let each field crew decide which score list is current.",
          "verdict": "avoid",
          "outcome": "Different crews may act on untracked model artifacts with no reproducible evaluation or owner.",
          "explain": "Production requires a known model version, controlled deployment, and clear responsibility. Informal distribution does not provide lifecycle evidence."
        }
      ]
    },
    "promote": {
      "prompt": "The repeatable run produces a candidate model. What gate should occur before crews use its weekly scores?",
      "choices": [
        {
          "label": "Evaluate on held-out data against the agreed failure metric, register the candidate, and require named approval before deployment.",
          "verdict": "best",
          "outcome": "The promoted artifact has documented evidence and an accountable approver.",
          "explain": "Held-out evaluation checks generalization, and registration plus approval makes the production choice auditable. The metric should reflect the stated operational objective."
        },
        {
          "label": "Promote the newest run because a recent training date is evidence it is more accurate.",
          "verdict": "avoid",
          "outcome": "A newer model can reach crews without proof that its quality meets the utility requirement.",
          "explain": "Recency is not an evaluation result. Compare candidate performance on unseen data and retain an approval record before promotion."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Skipping problem framing.** Without a clear target and success metric, the team cannot judge whether the model is good enough.
- **Leaking test data into training.** If the test set influences training or feature design, evaluation scores look better than real performance.
- **Treating deployment as the end.** Models degrade as data changes. Monitoring and retraining are part of the lifecycle.
- **Training a foundation model from scratch.** Start from a pre-trained model and adapt it; full pre-training costs far more.
- **Confusing Ground Truth with Model Monitor.** Ground Truth labels data before training. Model Monitor watches models after deployment.
:::

:::exam-lens Exam focus
- Put the ML pipeline stages in order and say what each one produces.
- Name the AWS service that supports a given stage (Ground Truth, Feature Store, Data Wrangler, Model Registry, Model Monitor, Pipelines).
- Describe model sources: pre-trained open-source models, fine-tuned models and custom training.
- Compare a managed API service with a self-hosted API for using a model in production.
- Recognize where Amazon Bedrock, SageMaker AI, Amazon Quick and Kiro fit.
:::

## Summary

- The ML lifecycle runs from business goal through data, features, training, evaluation and deployment to monitoring, and loops back.
- SageMaker AI covers most stages: Ground Truth, Feature Store, training, Model Registry, endpoints, Model Monitor, Pipelines.
- Models come from pre-trained sources, fine-tuning or custom training.
- Managed APIs remove infrastructure work; self-hosted endpoints give more control at more effort.
- Name an owner for each stage so the model stays maintained.
