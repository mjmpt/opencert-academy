---
id: dbmlp-l-1.3c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.3]
lang: en
title: Compare distributed tuning trials with reliable experiment evidence
summary: Track comparable tuning runs, handle failed trials, and select candidates using validation evidence rather than the best logged score alone.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/automl-hyperparam-tuning/optuna
    title: Distributed hyperparameter tuning with Optuna
    checked: '2026-12-19'
    expect: [MLflow, Optuna]
  - url: https://docs.databricks.com/aws/en/machine-learning/ray/ray-mlflow
    title: Ray and MLflow
    checked: '2026-12-19'
    expect: [Ray Tune, MLflow]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A media company runs distributed hyperparameter searches for a ranking model. One study reports an unusually high validation score, but that trial used a different data snapshot and metric definition from the other trials. Some parallel trials failed after worker restarts, and a second engineer cannot tell whether a trial resumed or restarted. The team must make the search reproducible, preserve useful trial evidence, and compare only candidates that share a valid evaluation basis.
:::

## What you need to know

### A trial is useful only when its context is recorded

Hyperparameter tuning evaluates configurations under a training and validation procedure. A metric without its context is not enough to compare models. Record the data version or time range, feature logic, split definition, metric, code version, parameters, and relevant environment. If any of these changes, the score may no longer be directly comparable.

MLflow tracking stores run parameters, metrics, and artifacts. A tuning workflow can represent a study or parent run with individual trials as child runs, depending on the integration. This structure makes it possible to review the search configuration and inspect the evidence from each candidate. Keep names and tags consistent so reviewers can filter trials by study, dataset snapshot, and code revision.

Do not log secrets or raw sensitive records as artifacts. A confusion matrix, feature importance summary, or evaluation report can be useful, but check whether it contains private information. Store large or restricted data in governed storage and log a reference with appropriate permissions rather than copying it into an unrestricted artifact location.

### Parallel search changes execution, not evaluation rules

Optuna and Ray support distributed search patterns that can execute trials concurrently. Parallelism can reduce wall-clock time when compute is available, but it does not guarantee a better search or better final model. Search strategy, resource limits, trial duration, and reproducibility still matter. Define the objective function and search space before launching a large study.

Parallel trials may complete in a different order each run. Some optimization algorithms use prior results to choose later candidates, so concurrency can affect the explored sequence. A fixed random seed can help reproduce some behavior, but it does not make distributed execution perfectly deterministic in every environment. Record the study configuration and understand the algorithm's reproducibility guarantees.

Plan for failures. A trial can fail because of invalid hyperparameters, data quality, resource exhaustion, worker loss, or a code defect. The study should preserve the error and trial parameters. Do not silently convert failures to a poor numeric metric unless that is explicitly how the optimization integration represents them. A failed trial is diagnostic evidence, not a valid model result.

### Select a candidate with a fair comparison

The maximum metric from a broad search can overfit the validation set, especially when many configurations are compared. Use a separate test set for final evaluation and do not tune against it. Compare candidates on the agreed primary metric and inspect secondary requirements such as latency, model size, stability, and subgroup behavior. The best model may not have the highest single validation value if it violates production constraints.

Check that candidates used the same data split and metric implementation. If one trial used a different fold strategy or filtered rows differently, exclude it from the direct ranking or rerun it under the common procedure. Use repeated folds or repeated seeds when variance is important and compute the final comparison under a declared protocol.

The team should preserve a clear chain from study to selected model version. Link the selected run to its logged model artifact, evaluation report, and registration record. If the chosen candidate differs from the top validation score, explain the decision with evidence such as lower latency, better calibration, or more stable subgroup performance. This creates a reviewable selection rather than a dashboard click.

| Trial outcome | What it means | Appropriate response |
|---|---|---|
| Completed with valid metrics | Candidate trained and evaluated | Compare under the shared evaluation protocol |
| Failed with invalid parameters | Search space included an unusable configuration | Inspect constraints and preserve the failure record |
| Failed from infrastructure | Compute or worker issue interrupted execution | Retry if safe; do not treat as a model score |
| Completed on a different data snapshot | Evidence is not directly comparable | Re-run with common data or label separately |
| Highest validation score | Strong result on the tuning metric | Evaluate against holdout and deployment constraints |

## How it works in practice

The ML engineer creates a study with a named objective, parameter search space, validation split, and data snapshot identifier. Each trial logs its parameters, metric values, status, and useful artifacts. The parent tracking record captures the study name, code revision, package environment, and search configuration. Workers log failures with enough details to distinguish invalid parameter combinations from infrastructure interruptions.

```python
with mlflow.start_run(run_name="ranking-optuna-study") as parent:
    mlflow.log_param("data_snapshot", snapshot_id)
    mlflow.log_param("metric", "ndcg_at_10")
    mlflow.log_param("validation_split", "time-based-v3")
    study.optimize(objective, n_trials=80, n_jobs=4)
    mlflow.log_metric("completed_trials", completed_count)
    mlflow.log_metric("failed_trials", failed_count)
```

This abbreviated example shows study-level context, not a complete distributed Optuna setup. A real Databricks integration should use the current documented Optuna or Ray pattern and its supported MLflow tracking integration. The team validates whether each trial is linked to a parent run and whether concurrent workers write to the intended tracking store.

After the study completes, the owner filters out failed or noncomparable trials, checks metric distributions, and reviews the top candidates. A finalist is evaluated once on a held-out test set that was not used for tuning. The owner compares operational constraints and slice metrics, then logs the selection rationale. The final model is linked to its exact run and artifact before registration.

If the study is interrupted, the team checks the documented persistence and resume behavior of the selected tuning integration. They inspect completed trial records before launching additional work. They do not assume that rerunning the same notebook will resume the same study. The study identifier, tracking storage, and worker configuration determine whether previous trial evidence remains available.

:::predict A ranking study has one unusually high trial on a different data snapshot and metric definition; other trials share the common basis, and some failed after worker restarts. Which records may be compared, and what should happen to the failures?
Exclude or separately label the noncomparable trial, then compare candidates sharing the same snapshot, split, and metric. Inspect persisted trial records and documented resume behavior before adding work. Retry only transient infrastructure failures, and evaluate a finalist on the untouched holdout.
:::

:::warning Common pitfalls
- **Ranking scores from different data snapshots.** Compare trials under a common split and snapshot.
- **Using the test set during tuning.** Reserve it for final candidate evaluation.
- **Treating a failed trial as a low score.** Preserve status and distinguish execution failure from model quality.
- **Assuming parallel execution is deterministic.** Record configuration and understand search behavior.
- **Selecting only by the best validation metric.** Check uncertainty, operational constraints, and subgroup behavior.
- **Logging sensitive data in artifacts.** Store governed references and protect restricted outputs.
:::

:::exam-lens Exam focus
- Identify what must be recorded to compare distributed trials fairly.
- Explain how MLflow can organize study and trial evidence.
- Distinguish trial failure from a valid low-performing candidate.
- Describe how concurrency can affect reproducibility and search order.
- Select a final model using held-out evaluation and production constraints.
:::

## Summary

- Trial metrics require data, code, split, and metric context.
- Distributed execution accelerates searches but does not guarantee better results.
- Preserve failures as diagnostic records and retry only with a clear reason.
- Avoid tuning on the final test set and compare candidates consistently.
- Link the selected model to its trial evidence and explain the selection.
