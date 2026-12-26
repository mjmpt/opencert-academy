---
id: dbmlp-l-1.1b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.1]
lang: en
title: Validate and compare Spark ML pipelines
summary: Evaluate candidates on held-out data, choose metrics that reflect business error costs, and retain the evidence needed to select a pipeline.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/train-model/distributed-training/distributed-ml-for-spark-connect
    title: Train Spark ML models on Databricks Connect with pyspark.ml.connect
    checked: '2026-12-19'
    expect: [Evaluator, CrossValidator]
  - url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
    title: MLOps workflows on Databricks
    checked: '2026-12-19'
    expect: [held-out data, evaluation]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A regional insurer has two candidate claim classifiers. The first has higher accuracy, but misses more costly claims. The second catches more claims but sends too many cases to manual review. The team must compare them on data that was not used to fit either model and record why one proceeds to staging.
:::

## What you need to know

### Separate fitting from evaluation

An estimator learns parameters from a DataFrame. An evaluator measures predictions against a label or target column. Treat these as separate operations. If the team fits preprocessing or a model on the data used to report the final metric, that metric no longer measures unseen examples. The result can look better than future performance.

Build the pipeline with estimators that learn from the training portion only. Split the data before fitting. Fit the pipeline on the training portion, then transform the held-out portion with the fitted `PipelineModel`. Evaluate the predictions from that transformation. This keeps learned category mappings, imputation values, and model coefficients out of the holdout fit.

The split method must reflect how predictions will be made. A random split can be reasonable when rows are independent and drawn from the same population. It can leak information when the same person, device, or account appears in both sets. In that case, keep related records together. For a forecast or a future outcome, use an earlier period for training and a later period for evaluation. The evaluation set should approximate the production population and decision horizon.

### Match the metric to the decision

The metric is part of the business decision, not a decorative property of a notebook. Accuracy counts correct predictions, but it can conceal poor recall when positive cases are rare. Precision measures how many predicted positives are truly positive. Recall measures how many actual positives were found. A false negative rate or a cost-weighted metric may be more useful when missing an event is substantially more expensive than reviewing a false alarm.

Ranking metrics compare orderings across thresholds. They do not select an operating threshold for the business. If an endpoint returns a probability, the downstream decision still needs a threshold chosen against the cost of errors, staff capacity, policy, and customer impact. Record the threshold and the validation method with the metric so a reviewer can reproduce the decision.

Use the Spark ML evaluator that matches the prediction and label types. The Spark Connect ML module includes evaluators for regression, binary classification, and multiclass classification. Do not select an evaluator because it is already present in an example. Check the `labelCol`, `predictionCol`, and, for ranking measures, the probability or raw prediction column expected by the evaluator.

### Use cross-validation for a controlled comparison

Cross-validation evaluates parameter settings over multiple folds. A `CrossValidator` fits the estimator pipeline for each parameter map and fold, evaluates the result, and selects a best model according to the supplied evaluator. This is useful when the dataset is large enough to support the repeated fitting cost and a single split would give an unstable comparison.

Cross-validation does not repair leakage. The fold splitter must respect groups or time when records are dependent. Preprocessing estimators belong inside the pipeline so each training fold learns its transformations only from that fold. If a team computes category indices or scaling values once on the complete dataset before cross-validation, information from validation folds can influence the training folds.

Distributed search can consume substantial compute. Keep parameter grids tied to a real modeling question. Start with a baseline, vary a small number of influential parameters, and log the configuration and metric for each candidate. A broad Cartesian grid can multiply work quickly. A handful of documented candidate settings is easier to explain and reproduce than a large unexplained search.

### Preserve evidence and choose a candidate

The training run should record parameters, metrics, and relevant artifacts in MLflow. Record the split or time range, feature version, evaluator, threshold, and the model artifact. A metric without its data period or parameter settings is difficult to interpret. A chart, confusion matrix, or validation report can be logged as an artifact for later review.

Compare a new candidate with the current production model on the same held-out observations whenever possible. A metric difference is meaningful only if the population, labels, and evaluation method are aligned. Inspect slices that matter to the use case, such as claim type, channel, or geography. A good overall score can hide a failure in one critical group. Set minimum acceptance conditions before looking at candidate results to avoid moving the goalposts after an inconvenient outcome.

| Evaluation method | Useful when | Main caution |
|---|---|---|
| Single holdout | A quick, representative comparison | Results can depend on one split |
| Time-based holdout | Future observations are the target | Use the correct cutoff and avoid future features |
| Group-aware split | Rows from the same entity are related | Keep each entity in one side of the split |
| Cross-validation | Repeated folds improve comparison stability | Fitting cost grows with folds and parameter settings |

## How it works in practice

The claims team first reserves a recent month as a time-based holdout. It fits candidate pipelines on earlier claims. Each candidate transforms the same holdout rows. The team evaluates recall and precision, then checks the false-positive count against the review team’s weekly capacity. The sample below shows the key separation between fitting, transformation, and evaluation. Exact label and prediction column names depend on the pipeline.

```python
from pyspark.ml.evaluation import BinaryClassificationEvaluator
from pyspark.ml.tuning import CrossValidator, ParamGridBuilder

train = claims.where("claim_month < '2026-10'")
holdout = claims.where("claim_month >= '2026-10'")

pipeline = build_claim_pipeline()
fitted = pipeline.fit(train)
predictions = fitted.transform(holdout)

evaluator = BinaryClassificationEvaluator(
    labelCol="label",
    rawPredictionCol="rawPrediction",
    metricName="areaUnderPR",
)
score = evaluator.evaluate(predictions)
```

For a parameter comparison, the team can use `CrossValidator` with the pipeline and an evaluator. The grid should be small and the folds must preserve the time boundary. A standard random fold assignment is not appropriate when training on later claims would make the model appear to predict earlier claims. The team also avoids fitting category mappings outside the pipeline, because those mappings would then see the validation records.

After evaluation, the run stores the model artifact, parameters, metric, cutoff date, and slice results. A candidate is not promoted solely because its aggregate score is larger. The reviewer checks required recall, false-positive volume, and critical claim slices. If a candidate fails an agreed condition, it stays out of staging even if another metric improved.

:::predict On the same time-based holdout, Candidate A has higher accuracy but misses more costly claims; Candidate B has higher recall but exceeds manual-review capacity. Which evidence should decide staging?
Compare the agreed recall requirement and false-positive ceiling on that same holdout, including critical claim slices. Select only a candidate meeting the operating constraints; accuracy alone does not resolve missed-claim cost or review capacity. Record the threshold and validation basis.
:::

```oca-lab
{
  "id": "dbmlp-1-1b-holdout-branch",
  "type": "branch",
  "title": "Choose a claim model for staging",
  "start": "candidate",
  "nodes": {
    "candidate": {
      "prompt": "On the same time-based holdout, Candidate A has higher accuracy but misses more costly claims. Candidate B catches more claims but creates more manual reviews. What should the reviewer compare?",
      "choices": [
        {
          "label": "Compare recall, false-positive volume, and critical claim slices against the agreed constraints on the shared holdout.",
          "verdict": "best",
          "outcome": "The candidates are assessed against the actual operating decision",
          "explain": "Both candidates use the same time-based observations. The agreed recall and review-capacity limits determine eligibility before a secondary metric ranks candidates.",
          "next": "threshold"
        },
        {
          "label": "Choose Candidate A because accuracy is the highest aggregate score.",
          "verdict": "avoid",
          "outcome": "The decision ignores costly misses and operational review capacity",
          "explain": "Accuracy can conceal low recall for rare costly claims. The team's stated decision also includes review volume, so one aggregate metric cannot settle staging."
        }
      ]
    },
    "threshold": {
      "prompt": "Candidate B meets minimum recall but is slightly over the review ceiling at the current cutoff. What is the defensible next step?",
      "choices": [
        {
          "label": "Promote the candidate because its recall is better and let operations absorb the extra reviews.",
          "verdict": "avoid",
          "outcome": "The agreed review-capacity condition is bypassed",
          "explain": "The release rule includes a review ceiling. A stronger recall value does not remove that requirement or justify an undocumented operating change."
        },
        {
          "label": "Evaluate an operating threshold on validation data against the review ceiling, then retain the threshold and evidence with the candidate.",
          "verdict": "best",
          "outcome": "The staging decision has a documented threshold and constraint check",
          "explain": "A ranking score does not set an operational cutoff. Test the cutoff against error costs and review capacity without changing the held-out evidence after selection."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Fitting preprocessing before splitting.** Fit all learned transformations on training rows only.
- **Using accuracy for rare events without inspecting class metrics.** Compare precision, recall, and the operational cost of each error.
- **Randomly splitting related or time-ordered records.** Choose group-aware or temporal validation when the production question requires it.
- **Treating a ranking metric as a deployment threshold.** Select and record the operating threshold separately.
- **Comparing candidates on different populations.** Use the same holdout rows, labels, and evaluator where possible.
- **Searching a large parameter grid without a hypothesis.** Limit the grid and record why each setting is included.
:::

:::exam-lens Exam focus
- Separate model fitting from transformation and evaluation.
- Select a split that matches entity dependence and the production time horizon.
- Match the Spark evaluator to the task and output columns.
- Recognize the cost and leakage risks of cross-validation.
- Compare a candidate with a production model using aligned holdout evidence and relevant slices.
:::

## Summary

- Fit estimators on training data and use the fitted pipeline to transform held-out data.
- Choose metrics based on the consequences of false positives and false negatives.
- Use group-aware or time-based splits when random rows would leak information.
- Cross-validation repeats fitting, so its cost and fold design matter.
- Log enough context in MLflow to explain and reproduce the candidate comparison.
- Promote only candidates that meet pre-defined quality conditions.
