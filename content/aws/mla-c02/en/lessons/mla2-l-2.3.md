---
id: mla2-l-2.3
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-2.3]
lang: en
title: "Evaluating traditional ML models: precision, recall, F1, ROC-AUC, RMSE, and cross-validation"
summary: "Select and interpret classification, regression, and ranking metrics, debug training convergence, run k-fold cross-validation, and compare shadow variants against production baselines."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/machine-learning-engineer-associate-02/machine-learning-engineer-associate-02.html
    title: "AWS Certified Machine Learning Engineer Associate Exam Guide (MLA-C02)"
    checked: 2026-12-30
    expect: ["traditional ml models and foundation models"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/automatic-model-tuning.html
    title: "Automatic model tuning with SageMaker AI (AWS)"
    checked: 2026-12-30
    expect: ["Automatic model tuning with SageMaker AI"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Costly false-negative outage
A manufacturing QA team deploys a defect-detection classifier that reports **98.5% accuracy** and **0.94 ROC-AUC** on historical factory logs. Two weeks into live operations, 35% of cracked turbine blades slip past inspection because defective parts represent only 1.5% of total production volume. Evaluating imbalanced classifiers with raw accuracy (and neglecting threshold tuning and PR-AUC) masked severe recall failure on the minority positive class.
:::

## Classification metrics: confusion matrix, precision, recall, and AUC

For binary and multiclass classifiers, choosing the metric that reflects real business error costs matters far more than chasing a generic accuracy number. Every thresholded binary prediction falls into one of four confusion-matrix buckets: **True Positive (TP)**, **False Positive (FP)**, **True Negative (TN)**, and **False Negative (FN)**.

- **Accuracy (`(TP + TN) / Total`)**: Valid only when classes are roughly balanced and false positives carry similar cost to false negatives. Misleading on rare fraud, defect, or outage events.
- **Precision (`TP / (TP + FP)`)**: Measures how trustworthy positive alarms are. Optimize **precision** (often with higher probability thresholds, such as 0.80) when false alarms waste human time or harm users (spam filters blocking legitimate invoices, automated account lockouts).
- **Recall / Sensitivity (`TP / (TP + FN)`)**: Measures what fraction of real positive cases the model catches. Optimize **recall** (often by lowering the decision threshold, such as 0.25) when missing a positive case is dangerous or costly (cancer screening, cracked turbine blades, severe payment fraud).
- **F1 Score (`2 * Precision * Recall / (Precision + Recall)`)**: Harmonic mean of precision and recall; penalizes extreme imbalance between the two. Use **F-beta** (`F2` to weight recall higher, `F0.5` to weight precision higher) when costs are asymmetric.
- **ROC-AUC vs PR-AUC**: **ROC-AUC** plots True Positive Rate against False Positive Rate across all thresholds and is threshold-invariant. However, when negatives vastly outnumber positives (100:1), a huge number of False Positives barely moves the False Positive Rate denominator, making ROC-AUC look overly optimistic. **PR-AUC (Precision-Recall AUC)** focuses directly on minority positive detection and exposes precision collapse under severe class imbalance.

| Business scenario | Error to minimize | Primary metric | Threshold adjustment |
|---|---|---|---|
| **Cracked aerospace part / cancer screening** | False Negative (missed positive) | **Recall**, **PR-AUC**, **F2** | Lower probability threshold (e.g., `0.25`) |
| **Blocking legitimate user bank cards** | False Positive (false alarm) | **Precision**, **F0.5** | Raise probability threshold (e.g., `0.85`) |
| **Imbalanced fraud detection ranking** | Poor minority ranking | **PR-AUC**, **Log Loss** | Tune cutoff by expected dollar loss vs review capacity |
| **Balanced churn prediction** | Overall discrimination | **ROC-AUC**, **F1** | Standard `0.50` or cost-calibrated cutoff |

## Regression metrics and cross-validation discipline

For continuous numeric targets (demand forecasting, ETA minutes, house prices), select loss and evaluation metrics based on outlier sensitivity and interpretability:

- **MAE (Mean Absolute Error)**: Average of `|y_true-y_pred|`. Expressed in original target units and treats all errors linearly, making it robust against occasional huge outliers.
- **MSE / RMSE (Root Mean Squared Error)**: Square root of average squared errors. Penalizes large errors quadratically; choose **RMSE** when being off by 20 minutes is much worse than being off by 2 minutes ten times.
- **MAPE / WAPE**: Percentage error metrics useful across multi-scale SKUs (note: raw MAPE explodes toward infinity when actual values approach zero; prefer **WAPE**, Weighted Absolute Percentage Error, when zero-demand items exist).
- **R-squared ($R^2$)**: Fraction of target variance explained by the model relative to predicting the mean.

Always estimate generalization error using **k-fold cross-validation** (`KFold` or `StratifiedKFold` for imbalanced classes, typically `k=5` or `k=10`) or **rolling time-series cross-validation** (`TimeSeriesSplit`) when forecasting chronological sequences. Never compute scaling, imputation, or feature selection outside the cross-validation loop.

:::exam-lens Recognizing convergence and generalization failures
On MLA-C02, questions often present training/validation loss curves and ask for the root cause:
- **Training loss oscillates wildly or turns `NaN`**: Learning rate is too high, gradients exploded (add gradient clipping), or unscaled huge numeric features caused numerical overflow.
- **Training loss plateaus high alongside validation loss**: Learning rate is too low, dead ReLU / vanishing gradients, wrong feature representation, or insufficient model capacity (**underfitting**).
- **Training loss drops steadily while validation loss curves upward**: **Overfitting**; enable early stopping, increase regularization/dropout, simplify trees, or gather more diverse training data.
:::

## Baselines, drift baselines, and shadow variant testing

Never promote a new candidate model solely because offline notebook metrics look marginally better. Establish disciplined comparison gates:

1. **Simple heuristic and prior-production baselines**: Compare every candidate ML model against a trivial rule baseline (predicting majority class, yesterday's value, or median) plus the current production champion on the **exact same held-out time window**.
2. **Data and quality baseline capture**: Run a SageMaker Model Monitor baseline job over the training set to lock `statistics.json` and `constraints.json` so future inference drift is measured against an immutable reference.
3. **Shadow variant deployment**: Before shifting live customer traffic via A/B canary weights, deploy the challenger model as a **shadow variant** (`ProductionVariants` + `ShadowProductionVariants` on a SageMaker real-time endpoint). SageMaker mirrors a configurable percentage of real production requests asynchronously to the shadow variant, logs shadow predictions and latency to S3 without ever returning shadow answers to live callers, and lets engineers verify p99 latency, memory stability, and agreement against the production model risk-free.

```bash
# Configure a SageMaker EndpointConfig with a live production variant and a shadow challenger variant
aws sagemaker create-endpoint-config \
  --endpoint-config-name defect-detector-shadow-v2 \
  --production-variants '[{
    "VariantName":"prod-v1",
    "ModelName":"defect-xgb-v1",
    "InitialInstanceCount":2,
    "InstanceType":"ml.c5.xlarge",
    "InitialVariantWeight":1.0
  }]' \
  --shadow-production-variants '[{
    "VariantName":"shadow-v2",
    "ModelName":"defect-xgb-v2",
    "InitialInstanceCount":1,
    "InstanceType":"ml.c5.xlarge",
    "InitialVariantWeight":0.5
  }]'
```

:::warning Shadow variants add latency if sized too small? No, traffic is asynchronous, but cost scales
Shadow variant invocations are **asynchronous** and do not block the response returned by `prod-v1` to your application. However, shadow instances still incur real-time instance billing and require matching VPC/IAM access plus S3 Data Capture storage if you record both variant payloads for offline evaluation.
:::

:::predict Predict before checking: your model scores 0.96 ROC-AUC on a 99:1 negative-to-positive dataset, yet when thresholded to catch 80% of positives, precision is only 12%. Why didn't ROC-AUC warn you?
ROC-AUC uses **False Positive Rate (`FP / (FP + TN)`)** on its x-axis. When `TN` is massive (99% of the dataset), thousands of false alarms barely move the FPR axis from `0.00` to `0.05`, hiding terrible precision. Always inspect **PR-AUC** and precision-at-fixed-recall on skewed datasets.
:::

## Hands-on lab: compute precision, recall, and F1 in Python

Fix the confusion-matrix metric calculations in `eval_metrics.py` so precision, recall, and F1 reflect true positive detection accurately. Click **Run & Check** to test your calculations.

```oca-lab
{
  "id": "mla2-2-3-eval-metrics",
  "type": "code",
  "lang": "python",
  "file": "eval_metrics.py",
  "title": "Compute precision, recall, and F1 score",
  "prompt": "Fix the denominators for precision and recall and compute the harmonic mean F1 score rounded to 2 decimals.",
  "trademark": "Amazon Web Services and Amazon SageMaker AI are trademarks of Amazon.com, Inc. or its affiliates.",
  "hint": "precision = tp / (tp + fp), recall = tp / (tp + fn), and f1 = 2 * precision * recall / (precision + recall).",
  "starter": "def compute_metrics(tp, fp, fn):\n    # TODO: fix precision, recall, and f1 formulas\n    precision = tp / (tp + fn)\n    recall = tp / (tp + fp)\n    f1 = (precision + recall) / 2\n    p_r = int(precision * 100 + 0.5) / 100\n    r_r = int(recall * 100 + 0.5) / 100\n    f_r = int(f1 * 100 + 0.5) / 100\n    print(p_r, r_r, f_r)\n\ncompute_metrics(80, 20, 40)\n",
  "tests": [
    {
      "name": "Computes correct precision, recall, and harmonic F1",
      "mustMatch": "2\\s*\\*\\s*precision\\s*\\*\\s*recall\\s*/\\s*\\(\\s*precision\\s*\\+\\s*recall\\s*\\)",
      "expectOutput": "0.8 0.67 0.73",
      "okMsg": "Precision (0.8), recall (0.67), and F1 (0.73) are correct.",
      "failMsg": "Expected output '0.8 0.67 0.73'. Check precision = tp / (tp + fp), recall = tp / (tp + fn), and harmonic mean F1."
    }
  ]
}
```

## Fixing the factory defect regression

Switching the QA gate from global accuracy to **PR-AUC** and **Recall at calibrated threshold** stops defective blades from shipping:

- **Threshold calibration**: Evaluate precision-recall curves across `StratifiedKFold` validation splits and lower the classification threshold so defect recall exceeds 97%.
- **Safe rollout**: Deploy the recalibrated challenger as a **Shadow Variant** on the SageMaker endpoint for 48 hours to validate live recall and latency before promoting it to production traffic.
