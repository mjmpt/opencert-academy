---
id: aif-l-1.3b
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-1.3]
lang: en
title: "MLOps, model metrics and business metrics"
summary: "The MLOps practices that make ML repeatable and production ready, how to read accuracy, precision, recall and F1, and the business metrics that show whether a model is worth running."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/mlops.html
    title: "MLOps (Amazon SageMaker AI)"
    checked: 2026-11-24
    expect: ["mlops"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-monitor.html
    title: "Data and model quality monitoring with Amazon SageMaker Model Monitor"
    checked: 2026-11-24
    expect: ["model monitor", "data quality", "model quality"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/pipelines.html
    title: "Amazon SageMaker Pipelines"
    checked: 2026-11-24
    expect: ["pipelines"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-registry.html
    title: "Model Registry (Amazon SageMaker AI)"
    checked: 2026-11-24
    expect: ["model registry"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/autopilot-metrics-validation.html
    title: "Metrics and validation (Amazon SageMaker Autopilot)"
    checked: 2026-11-24
    expect: ["precision", "recall", "harmonic mean"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hospital group runs a model that predicts which patients will miss their outpatient appointment, so staff can call them the day before. It worked well at launch. Six months later, the clinic managers complain: the call lists are full of people who turn up anyway, and many no-shows were never called. The data scientist who built the model has left, the training notebook will not run any more, and no one knows which version is in production. The new ML lead gets the incident ticket and two goals: make the process repeatable, and prove with numbers whether the model is still worth running.
:::

## What you need to know

### What MLOps is

**MLOps** applies DevOps ideas to machine learning. It is the set of practices that take a model from experiment to a reliable production system and keep it healthy. The exam guide lists the key ideas:

- **Experimentation**: track every training run, its data, code, parameters and results, so you can compare and reproduce them.
- **Repeatable processes**: training and deployment run as automated pipelines, not by hand from a laptop.
- **Scalable systems**: the same pipeline works for more data, more models and more teams.
- **Managing technical debt**: ML systems collect hidden debt such as undocumented data dependencies, glue code and stale features. MLOps keeps them visible and cleaned up.
- **Production readiness**: versioned models, approvals, rollback plans, security and monitoring before a model goes live.
- **Model monitoring**: watch input data and prediction quality in production.
- **Model re-training**: retrain on fresh data on a schedule or when monitoring shows drift.

### Drift: why models decay

A model learns the world as it was in the training data. When the world changes, accuracy falls.

- **Data drift**: the input data changes. After the hospital added evening clinics, appointment times shifted.
- **Concept drift**: the relationship between inputs and outcome changes. A new text reminder service changed who misses appointments.

**SageMaker Model Monitor** compares live data and predictions with a baseline and raises alerts on data quality, model quality, bias drift and feature attribution drift.

### MLOps on AWS

| Need | SageMaker AI feature |
|---|---|
| Automate data prep, training, evaluation, registration | SageMaker Pipelines |
| Version models, record metrics, approve for production | SageMaker Model Registry |
| Detect drift and quality issues | SageMaker Model Monitor |
| Track experiments and runs | SageMaker AI experiment tracking |
| Repeatable infrastructure | Infrastructure as code, CI/CD |

### Model performance metrics for classification

Everything starts from the **confusion matrix**:

| | Actually positive (no-show) | Actually negative (attends) |
|---|---|---|
| Predicted positive | True positive (TP) | False positive (FP) |
| Predicted negative | False negative (FN) | True negative (TN) |

- **Accuracy** = (TP + TN) / all predictions. The share of predictions that were right. Misleading when classes are imbalanced: if only 10 percent of patients miss appointments, a model that always says "attends" is 90 percent accurate and useless.
- **Precision** = TP / (TP + FP). Of the patients we flagged, how many really missed? High precision means few wasted calls. Important when a false positive is costly.
- **Recall** = TP / (TP + FN). Of the patients who really missed, how many did we flag? High recall means few missed no-shows. Important when a false negative is costly, such as missing a cancer case.
- **F1 score** = 2 x (precision x recall) / (precision + recall), the harmonic mean of the two. Useful when you need a balance and the classes are imbalanced.
- **AUC** (area under the ROC curve) summarizes performance across all thresholds. 0.5 is no better than random; 1 is perfect.

For regression, common metrics are **MAE**, **MSE**, **RMSE** and **R squared**: they measure how far predictions are from actual numbers.

### Business metrics

A model can score well and still lose money. The exam guide lists business metrics to track alongside model metrics:

- **Cost per user** or per prediction: hosting, inference and support costs divided by usage.
- **Development costs**: people, data labeling, training compute.
- **Customer feedback**: complaints, satisfaction scores, staff feedback on the tool.
- **Return on investment (ROI)**: (benefit minus cost) / cost over a period.

## How it works in practice

The ML lead pulls last month's production predictions and the actual attendance records, then computes the metrics.

```text
No-show model: last 30 days (12,000 appointments)

                     Actual no-show   Actual attended
Predicted no-show         540              1,460
Predicted attends         660              9,340

Accuracy  = (540 + 9,340) / 12,000        = 0.82
Precision = 540 / (540 + 1,460)           = 0.27
Recall    = 540 / (540 + 660)             = 0.45
F1        = 2 x 0.27 x 0.45 / (0.27+0.45) = 0.34

At launch (validation set): precision 0.41, recall 0.72, F1 0.52
```

Accuracy still looks fine at 0.82, which is why nobody noticed. Precision and recall both fell sharply: staff waste most calls, and more than half of the no-shows are never called. That matches the clinic managers' complaint.

### Business view

```text
Cost of a missed appointment slot:          120
No-shows prevented last month (estimate):   540 flagged x 35% saved by call = 189
Benefit:                                    189 x 120 = 22,680
Cost: hosting + 2,000 calls x 3 staff cost: 1,800 + 6,000 = 7,800
ROI last month: (22,680 minus 7,800) / 7,800    = 1.9
ROI at launch (same method):                about 3.6
```

The model still pays for itself, but half as well as at launch.

### The MLOps fix

The ML lead rebuilds the process as a SageMaker Pipelines pipeline: pull the last 18 months of appointments, prepare features, train, evaluate on the most recent month, and register the model in the Model Registry only if recall is at least 0.65 and precision at least 0.35. A manager approves the new version before deployment. Model Monitor runs on daily input data with alerts on drift, and the pipeline reruns every quarter. Every version now has its data, code, metrics and approver on record.

### Worked example: interpret the metric change with clinic costs

The 12,000-appointment table provides more useful evidence than accuracy alone. The class distribution is imbalanced, so a model can correctly predict many attendances and still miss a large share of no-shows. Precision of 0.27 means only a minority of called patients were predicted correctly; recall of 0.45 means more than half of actual no-shows were not identified. The fall from launch values should trigger a review of input changes, outcome labeling, and the operating threshold, but it does not establish a single cause. Evening clinics and reminders are plausible changes to investigate because they can alter input patterns or the relationship between features and attendance. Compare the live population with the training baseline and check data quality before interpreting a drift signal. Then assess whether a candidate retrained model improves the balance of missed no-shows and unnecessary calls on a suitable validation set. The business calculation also deserves review: an estimate of prevented appointments is not automatically causal evidence that calls produced the result. Track realized operational outcomes alongside model metrics and cost, and keep the deployed version and approval visible so staff know which scores drove their work.

### Review note: keep business measures beside model scores

Before a replacement goes live, compare the expected number of staff calls with clinic capacity and confirm that the prediction list reaches the right team on time. Document the accepted tradeoff between missed no-shows and unnecessary calls, then review that tradeoff after the threshold changes. A versioned comparison makes a later result interpretable instead of turning a metric change into an unexplained model swap.

:::predict The no-show model now has 0.82 accuracy, 0.27 precision, and 0.45 recall, down from launch values, while evening clinics and reminders changed; what should the ML lead investigate?
Treat the decline as a production-quality issue despite the accuracy figure. Compare live inputs and outcomes with the baseline for data or concept drift, verify labels and threshold behavior, then evaluate a candidate on held-out data and compare staff-call costs and appointment outcomes before approved promotion.
:::

:::warning Common pitfalls
- **Watching only accuracy.** On imbalanced data, accuracy hides failure. Track precision, recall and F1.
- **Mixing up precision and recall.** Precision asks "of my alerts, how many were right?" Recall asks "of the real cases, how many did I catch?"
- **No version control for models.** Without a registry you cannot tell which model is live or roll back.
- **Retraining by hand when someone remembers.** Use a pipeline with a schedule or a drift trigger.
- **Ignoring business metrics.** A model with good F1 can still have negative ROI if running it costs more than it saves.
:::

:::exam-lens Exam focus
- Describe MLOps practices: experimentation, repeatability, scalability, technical debt, production readiness, monitoring and retraining.
- Name SageMaker Pipelines, Model Registry and Model Monitor and what each does.
- Calculate and interpret accuracy, precision, recall and F1, and choose which matters most for a scenario.
- Pick business metrics such as cost per user, development cost, customer feedback and ROI to judge a model.
:::

## Summary

- MLOps makes ML repeatable: pipelines, versioned models, approvals, monitoring and retraining.
- Data drift and concept drift make models decay; Model Monitor detects it.
- Precision limits false alarms, recall limits missed cases, F1 balances both; accuracy misleads on imbalanced data.
- Business metrics such as cost per user and ROI decide whether a model is worth running.
- Gate new model versions on agreed metrics before they reach production.
