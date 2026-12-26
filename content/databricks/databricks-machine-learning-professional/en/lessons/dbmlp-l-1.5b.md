---
id: dbmlp-l-1.5b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.5]
lang: en
title: Build an experiment record that supports model review
summary: Organize nested runs, custom metrics, parameters, artifacts, and model lineage so reviewers can compare and reproduce candidates.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow/runs
    title: View training results with MLflow runs
    checked: '2026-12-19'
    expect: [MLflow run, parameters and metrics]
  - url: https://docs.databricks.com/aws/en/mlflow/tracking
    title: MLflow tracking
    checked: '2026-12-19'
    expect: ["parameters, metrics, tags, and artifacts", "tracking server"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A consumer lending team trained a candidate model in a notebook and reported a higher validation score than the current version. During review, nobody can determine which feature snapshot, threshold, or library configuration produced that score. The artifact is present in a workspace folder, but the team cannot connect it reliably to the training data or code. The ML engineer must make the next experiment useful to an independent reviewer.
:::

## What you need to know

### Treat an experiment as a set of related runs

An MLflow experiment organizes runs that belong to a project or investigation. A run represents one execution of model code and can record its parameters, metrics, tags, artifacts, and model information. A useful experiment name describes the project or business problem. A run name distinguishes an execution such as a feature ablation, a tuning trial, or a final candidate.

Use a parent and nested child runs when the experiment has a natural hierarchy. For example, a parent run can represent one model family, while child runs represent different feature windows or trial configurations. The hierarchy helps reviewers see both an overall search and each individual attempt. Avoid putting unrelated projects in the same experiment simply because they share a notebook.

Parameters describe inputs to an execution, such as a regularization value, maximum depth, or feature set version. Metrics describe measured outputs, such as validation recall, average precision, or latency from a defined evaluation. Use consistent metric names and units across candidate runs. If a number represents percentage points, dollars, milliseconds, or a dimensionless score, record enough context to interpret it correctly.

Tags add searchable context that is not itself a model parameter or measured metric. A team may tag the code commit, data window, evaluation split, owner group, or release candidate status. A tag should not be the only place that a key result is stored if a value needs numeric comparison. A numeric metric should be logged as a metric so it can be charted and queried.

### Log custom metrics that answer the review question

Built-in model autologging can record common metrics and parameters, but it may not capture the business measure that drives the decision. A custom metric can quantify a false-negative cost, a policy-specific recall, or an operational constraint. Define it clearly, calculate it consistently, and log it with every candidate. A custom name is only useful if reviewers know the column, population, threshold, and direction of improvement it represents.

Evaluation code should use a fixed dataset and method for comparable candidate runs. If a custom metric is computed on a special slice, document the slice and include the sample count. A metric based on a handful of examples can change sharply with one row. Log the count and, where useful, a confidence or uncertainty measure. Do not mix training metrics with validation metrics under the same name.

Metric history can matter for iterative training. A final metric answers how the run ended, while a sequence of values can reveal divergence or overfitting. Use metric steps that reflect epochs or iteration count consistently. When comparing runs with different training lengths, do not assume the last step represents the same amount of work.

### Store review artifacts and preserve lineage

Artifacts are files associated with a run, such as a confusion matrix, feature report, evaluation plot, or configuration document. They supplement numeric metrics; they do not replace them. Use a stable artifact layout and names so an automated review can find the outputs. Do not log secrets, personal data, or full production datasets as artifacts. Follow data access controls and retain only what the review requires.

The model artifact should be logged in a standard MLflow format and linked to the experiment run that created it. This relationship helps trace the model to parameters, metrics, and code. When the model depends on feature metadata, use the relevant Feature Engineering model logging path so feature lineage and lookup behavior are captured. If a model is registered in Unity Catalog, the registry adds governed versioning and deployment status; it does not replace the experiment record.

Run organization should match the question being investigated. One run can compare several feature windows only if all outputs are distinguishable. Usually, each candidate setting deserves its own run so its parameters and metric values stay attached. Avoid overwriting a metric or reusing a run ID for unrelated executions. A reproducible record is built from immutable facts about that execution, not from a notebook’s current state.

| Record type | Example | How it helps review |
|---|---|---|
| Parameter | `max_depth=8` | Reproduces the model configuration |
| Metric | `validation_recall=0.84` | Compares measured outcomes |
| Tag | `git_commit=...` | Finds code and operational context |
| Artifact | `confusion_matrix.png` | Lets a reviewer inspect error patterns |
| Model | MLflow model artifact URI | Connects the candidate to its producing run |

## How it works in practice

The lending team creates one parent run for its model family. Each feature-window trial logs its own parameters, validation metrics, sample counts, and artifacts. The final candidate is logged with its signature and input example, then registered only after it passes the agreed checks. The example below records a metric and report for one run.

```python
import mlflow

with mlflow.start_run(run_name="rolling-window-90d"):
    mlflow.log_params({
        "feature_window_days": 90,
        "threshold": 0.42,
        "model_family": "gradient_boosted_tree",
    })
    mlflow.log_metrics({
        "validation_recall": 0.84,
        "validation_false_positive_rate": 0.07,
        "validation_rows": 25000,
    })
    mlflow.log_artifact("reports/error_by_channel.png")
```

For an experiment with several trials, the parent or orchestration code creates a nested run for each candidate and records a stable run name. The reviewer can then filter by feature window, compare recall and false-positive rate, inspect the chart, and open the model artifact. The team includes the code revision and evaluation period so the result remains understandable after the notebook changes.

:::predict Two feature-window candidates report `validation_recall=0.84`, but one run evaluated a different population and omitted its sample count. Which candidate evidence is insufficient for a fair comparison?
The run without the matching evaluation population and sample count is not comparable. Confirm the metric definition, slice, sample count, threshold, and data window before ranking candidates; record each candidate in its own run and preserve a report as an artifact when it helps explain the metric.
:::

### Case review: make a custom metric reviewable

A lending team compares feature windows because reviewers need to understand false negatives as well as overall recall. One candidate logs `validation_recall`, `validation_false_positive_rate`, and `validation_rows`; another logs only a custom value called `score`. The second number cannot answer the review question until its formula, population, threshold, units, and direction of improvement are documented. Ask whether both candidates used the same validation data and whether the same positive class and threshold were applied.

If a metric comes from a special slice, retain the slice definition and sample count with the run. A small population can make a measure move sharply when only a few records change, so the count is evidence about how much support the result has. Keep metric history when the decision depends on training behavior across steps, and use comparable step meanings. Store a confusion matrix or concise report as a run artifact, not as the only numeric record. The reviewer should be able to trace the metric to its candidate, input settings, code revision, and evaluation context after the notebook has changed. A clear run record supports a decision; it does not by itself establish that the chosen metric is the correct business objective.

```oca-lab
{
  "id": "dbmlp-15b-metric-review",
  "type": "branch",
  "title": "Compare candidates with metric evidence",
  "start": "compare",
  "nodes": {
    "compare": {
      "prompt": "Two candidate runs both report `validation_recall=0.84`. Run A also logs `validation_false_positive_rate=0.07` and `validation_rows=25000`; Run B used a different population and has no sample count. What should the reviewer do first?",
      "choices": [
        {
          "label": "Compare the two recall values because the metric names match.",
          "verdict": "avoid",
          "outcome": "The ranking treats different evaluation populations as equivalent.",
          "explain": "A matching label does not establish a matching slice, threshold, or sample basis."
        },
        {
          "label": "Request Run B’s metric definition, population, threshold, and row count before ranking it.",
          "verdict": "best",
          "outcome": "The reviewer can determine whether the candidate measurements are comparable.",
          "explain": "Metric context and sample support are part of the evidence, not optional decoration.",
          "next": "select"
        }
      ]
    },
    "select": {
      "prompt": "Both candidates now use the same validation window and threshold. Run A has higher recall, while Run B has lower false-positive rate. The release requirement prioritizes recall but caps false positives at 0.08. What is the next review step?",
      "choices": [
        {
          "label": "Check whether each candidate meets both the recall objective and the false-positive cap, then retain the metric report with the selected run.",
          "verdict": "best",
          "outcome": "Selection uses the stated tradeoff and leaves reviewable evidence attached to the candidate.",
          "explain": "A single score could hide a constraint violation; the logged measures expose both conditions."
        },
        {
          "label": "Choose Run A from recall alone and omit the false-positive result from the release note.",
          "verdict": "avoid",
          "outcome": "The decision may pass a candidate that violates the stated cap.",
          "explain": "The release requirement includes a second metric, so it must be checked and reported."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using one run for many unrelated candidates.** Give each candidate a run whose parameters and metrics stay attached.
- **Logging an ambiguous custom metric.** Document its formula, population, threshold, units, and direction.
- **Storing numeric results only as tags or text.** Log comparable measures as metrics.
- **Saving charts to a temporary driver path only.** Log review files as run artifacts.
- **Treating a registered model as the full experiment record.** Keep its producing run and evaluation evidence.
- **Logging sensitive data in artifacts.** Store only approved review material and follow data controls.
:::

:::exam-lens Exam focus
- Assign experiments, parent runs, and child runs to a meaningful investigation hierarchy.
- Distinguish parameters, metrics, tags, artifacts, and model artifacts.
- Add custom metrics with stable definitions for candidate comparison.
- Preserve the link between an execution, its model, its code, and its evaluation.
- Use review evidence to select a candidate rather than relying on a notebook output.
:::

## Summary

- An MLflow run is an execution record with associated configuration, results, and artifacts.
- Log each candidate separately so its parameters and measurements remain attributable.
- Use custom metrics that answer the operational decision and define them consistently.
- Store plots and reports as artifacts while keeping numerical measures queryable as metrics.
- Preserve model lineage and review evidence through registration and deployment.
