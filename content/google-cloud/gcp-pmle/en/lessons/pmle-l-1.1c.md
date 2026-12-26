---
id: pmle-l-1.1c
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-1.1]
lang: en
title: "AutoML on the Agent Platform: managed datasets for tabular, image and text models"
summary: "AutoML automates architecture search for standard tasks. Managed datasets are required for AutoML training. Annotation shape selects the training objective. Evaluation review precedes registration and deployment. Registry versions make rollback a deliberate choice."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/training/automl-training-overview
    title: "AutoML training overview (Gemini Enterprise Agent Platform)"
    checked: 2026-12-10
    expect: ["AutoML training overview"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/datasets/overview
    title: "Overview of creating managed datasets on Gemini platform (Google Cloud)"
    checked: 2026-12-10
    expect: ["Overview of creating managed datasets"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-registry/introduction
    title: "Introduction to Model Registry (Gemini platform)"
    checked: 2026-12-10
    expect: ["Introduction to Model Registry"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A facilities company wants three predictive models without hiring a modelling team. Work orders need a priority classifier from tabular history, inspection photos need defect labels, and tenant messages need topic classification. The platform team proposes managed datasets and AutoML training on the Gemini Enterprise Agent Platform, formerly called Vertex AI, so operations staff can supply labelled data and review evaluation metrics. The lead engineer must explain what AutoML automates, what the data owner still controls, and how a trained model reaches the registry for controlled deployment.
:::

## What you need to know

### What AutoML automates and what it does not

AutoML training follows a repeatable workflow across data types: prepare training data, create a dataset, train a model, evaluate and iterate, then get inferences and interpret results. The service searches model architectures and training settings within the budget you choose, which removes hand written training loops for standard tasks. That automation is the appeal for teams without deep modelling experience. It is not a substitute for labelled data quality, a sensible train and test split, or a decision about which error costs more for the business.

Managed datasets are required for AutoML and optional for custom training. You create the dataset for the specific data type and objective, import rows or files from BigQuery or Cloud Storage, and then train against that dataset resource. Because the dataset is a platform resource with its own identity, the same dataset can support repeated training runs as new labelled rows arrive. Keep dataset ownership clear: the team that labels defects owns label definitions, and the modelling team owns split choices and evaluation thresholds. Exam stems that mention labelled examples in Cloud Storage or BigQuery and a need to train without custom code point toward this managed path.

### Data types and objectives in one workflow

Image classification returns categories for an image, object detection returns labels with bounding boxes, tabular classification and regression learn from structured columns, text classification assigns categories to text, and forecasting learns from time series columns. The workflow rhyme is deliberate: each path prepares examples with labels, creates the matching dataset type, trains, and reports evaluation metrics for that objective. Choose the objective from the annotation shape, not from the file format. A photo with a defect category needs classification, a photo with a box around the crack needs detection, and a message with a topic label needs text classification even when all three arrive as files in the same bucket.

Label balance and split discipline decide whether the reported metrics mean anything. A dataset where one category dominates can produce a model that favours that category while missing rare defects. Manual splits recorded in the import files let the data owner keep later inspections in the test set, which estimates performance on future work. If the platform splits the data for you, record that choice and still review errors by category and by site. A single overall score can hide a defect type the model almost never predicts, and operations will discover that gap in production if the evaluation review skips per class results.

### From trained model to registry and endpoint

After training, review the evaluation metrics and error breakdown before any deployment discussion. A model that meets the quality bar is registered in Model Registry with a name and version identity, so later teams can tell which training run produced the deployed artefact. Deployment then places a model version on an endpoint for online predictions or uses batch prediction for large offline scoring jobs. Registration does not deploy anything by itself. It creates the controlled catalogue entry from which a deployment chooses an exact version, and that separation is what makes rollback possible when a later version disappoints.

Interpretation features help the data owner sanity check the model. Feature importance for tabular models and confidence scores across model types show whether predictions rest on plausible signals. Treat those outputs as review aids during the evaluation meeting, not as proof of fairness or correctness for every subgroup. Keep the dataset version, training settings, evaluation result and registry version in one change record. When a stakeholder asks why the deployed model changed last month, that record should answer the question without archaeology through chat threads and notebook files.

## How it works in practice

The platform team creates one managed dataset per objective, trains with AutoML, and registers only the version that passes evaluation. The console steps below show the tabular path; image and text paths follow the same order with their own dataset types.

```text
Console path for a tabular AutoML run
1. Agent Platform: Datasets > Create dataset
   Tabular, regression or classification objective
   Import rows from the BigQuery table work_orders_labelled
2. Open the dataset > Train new model
   Training method: AutoML, budget set by the platform team
3. Review evaluation metrics and per class errors
4. Register the approved version in Model Registry
5. Deploy that exact version to an endpoint for online use
```

The order matters. Dataset creation fixes the objective and import source, training searches within the chosen budget, and registration happens only after evaluation. If the evaluation review finds that a rare defect class is usually missed, the team improves labels or adds examples for that class and trains again instead of deploying and hoping. The registered version then becomes the deployment candidate, and the endpoint change ticket names that version explicitly so rollback means returning to the previous registered version rather than retraining under pressure.

Dataset growth operations deserve staffing realism. AutoML quality rises with labelled examples, yet labelling capacity, adjudication of disagreements and periodic guide reviews all consume domain expert hours that project plans often omit. The facilities programme therefore budgets labelling throughput per defect class, tracks inter annotator agreement as a dataset health metric and schedules guide reviews when confusion patterns shift. New plants joining the programme bring new sites, lighting conditions and equipment variants, each requiring sample collection per class before retraining claims coverage. Managed datasets make the mechanics easy. Sustained label quality is the operational work that decides whether the models stay useful as the estate changes around them.

### Comparison

| Data and labels | AutoML objective | Output to review |
| --- | --- | --- |
| Work order rows with priority label | Tabular classification | Per class precision and recall |
| Inspection photos with category | Image classification | Confusion across defect categories |
| Photos with boxes around damage | Object detection | Labels with bounding box locations |
| Tenant messages with topic | Text classification | Missed rare topics and confidence |
| Daily counts per site | Forecasting | Later period error against a baseline |

The annotation shape selects the objective before any training budget discussion. Category labels, boxes, numeric targets and text topics each produce a different evaluation artefact, and the review meeting should ask for the artefact that matches the annotation the business actually supplied.

:::warning Common pitfalls
- Deploying the first trained model without reviewing per class errors.
- Using an overall score that hides a rare but costly defect category.
- Splitting rows from the same inspection across train and test without recording the choice.
- Assuming registration in Model Registry also deploys the model to an endpoint.
- Training on labels whose definitions changed mid collection without fixing the label guide.
:::

:::exam-lens Exam focus
- Describe the AutoML workflow from dataset to evaluation.
- Match annotation shape to image, text or tabular objectives.
- Require managed datasets for AutoML training runs.
- Review per class errors before registering a version.
- Separate registry versioning from endpoint deployment.
:::

## Summary

- AutoML automates architecture search for standard tasks.
- Managed datasets are required for AutoML training.
- Annotation shape selects the training objective.
- Evaluation review precedes registration and deployment.
- Registry versions make rollback a deliberate choice.

### Case evidence and decision

The weekly operations record contains three signals: prediction volume is unchanged, the latest evaluation cohort has a lower recall, and the feature freshness dashboard shows delayed bureau updates in one region. A stakeholder suggests changing the decision threshold because the model appears less sensitive. That may improve a chosen metric, but it does not explain why the regional cohort alone changed. Another engineer proposes retraining immediately. New training data could help if behavior changed, yet it may encode the same delayed inputs and make the defect permanent. First compare outcomes by region, event date, and feature freshness. Then inspect the input snapshot used for the affected examples and establish whether the bureau value existed at scoring time. If the delay is confirmed, correct the ingestion service level and define a freshness exclusion or fallback that operations can support. Recompute evaluation on a cohort whose input availability matches production. Only if the drop remains after data quality is restored should the team investigate population shift or threshold suitability. A durable alert should track both freshness and quality so the next incident is diagnosable.

:::predict Recall dropped only in one region while bureau feature freshness is delayed there. What is the first resolution?
Verify scoring snapshots and restore the documented freshness path, then reevaluate on production-available inputs. A threshold change or retraining cannot repair stale regional inputs.
:::
