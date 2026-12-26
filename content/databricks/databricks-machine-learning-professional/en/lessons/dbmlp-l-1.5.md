---
id: dbmlp-l-1.5
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.5]
lang: en
title: Organize complex ML experiments with MLflow
summary: Structure search, validation, and final training runs so teams can compare candidates and reproduce the selected result.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow/runs
    title: View training results with MLflow runs
    checked: '2026-12-19'
    expect: ["MLflow runs", "parameters and metrics"]
  - url: https://docs.databricks.com/gcp/en/machine-learning/automl-hyperparam-tuning/optuna
    title: Hyperparameter tuning with Optuna
    checked: '2026-12-19'
    expect: ["MlflowStorage", "MlflowSparkStudy"]
  - url: https://docs.databricks.com/aws/en/machine-learning/feature-store/train-models-with-feature-store
    title: Train models and perform batch inference with feature tables
    checked: '2026-12-19'
    expect: ["FeatureEngineeringClient", "Custom MLflow pyfunc models"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A regional bank retrains a delinquency model every month. The team evaluates many feature sets and hyperparameter combinations, then compares the selected candidate with the current model. A flat collection of notebook runs makes it hard to see which validation results belong to which search. The team needs an experiment structure that preserves the relationship between the search, its trials, and the final model.
:::

## What you need to know

### A run is the record of one execution

An MLflow run records a specific execution of model code. A run can contain parameters, metrics, tags, and artifacts. Parameters describe inputs to the run, such as a learning rate or feature-set version. Metrics describe measured outputs, such as validation area under the precision-recall curve. Tags hold descriptive metadata, for example a source commit, dataset snapshot, or business segment. Artifacts hold files such as plots, reports, and model outputs.

These fields answer different questions. A parameter records what the code was told to do. A metric records what it measured. A tag helps locate or group runs. An artifact preserves a larger output that does not fit naturally into a scalar metric. If a team records a threshold only in a notebook cell, the run comparison cannot reliably explain which threshold produced a reported metric. Log decisions that affect interpretation.

An experiment groups related runs. Give it a stable name that describes the project or model family, rather than a transient notebook session. Set the intended experiment explicitly in code or in the workspace so that a scheduled job does not silently write into a personal notebook experiment. Access controls and retention policies still matter: an experiment is a tracking container, not a substitute for data governance.

### Use parent and child runs for a search

Nested runs provide a parent-child structure. A parent can represent one search or overall training campaign. Child runs can represent individual trials, folds, or candidate configurations. The hierarchy helps a reviewer distinguish the overall operation from each measured choice. It also makes the UI easier to inspect when a search has many trials.

Decide what each run means before adding nesting. If each child is one hyperparameter configuration, log that configuration as parameters and put validation metrics on the same child. If each child is a data fold, use the same fold convention across candidates. Avoid mixing folds, parameters, and unrelated retraining runs in one ambiguous level. The run tree should expose the comparison unit that matters to the decision.

Do not treat the best trial's score as an unbiased final estimate when that score was used to select the trial. Selection among many candidates can overfit the validation set. Keep a separate final evaluation set or use the validation design approved for the project. Retrain the chosen configuration on the allowed training data, then evaluate it against data that was not used to select the candidate. Record the evaluation protocol in tags or artifacts.

### Record custom measures and artifacts deliberately

MLflow metrics are numeric values associated with a run. Use stable metric names and units. For example, `validation_pr_auc` communicates both the split and the measure. A metric named only `score` is difficult to interpret later. Log thresholds, averaging rules, positive-class definitions, and the data window when these affect the measure.

Parameters are intended for configuration values, not every row-level value. They are useful for comparing choices such as estimator type, regularization strength, and feature-set identifier. For sensitive or high-cardinality metadata, use an appropriate tag or a governed artifact rather than logging records that should not be in experiment tracking. Tracking metadata can be widely visible to project collaborators, so avoid customer identifiers and secrets.

Artifacts are useful for evaluation reports, confusion matrices, calibration plots, feature summaries, and environment manifests. A metric table supports quick comparisons. An artifact can explain the shape behind a metric. Keep the report concise and include the evaluation split and model version. Do not log full training data as an artifact when a governed table reference or version is sufficient.

### Integrate tuning with tracking

Distributed search separates the logic that proposes candidates from the compute that evaluates them. Databricks documents Optuna integration through MLflow storage and `MlflowSparkStudy`, which can run parallel trials using Spark executors. Ray Tune provides a separate Ray-based approach for parallel search. The choice depends on the workload, library requirements, and the team's existing execution design. Do not assume that installing a tuning library makes its trials distributed; the study or scheduler must use the distributed backend.

For a trial to be useful, its objective function must return the value the search is meant to optimize and must log any additional information needed for review. Configure direction correctly. A loss is usually minimized, while a quality metric may be maximized. If the function returns a value with the wrong sign or uses the test set for every trial, the search can select a misleading candidate even when tracking is perfect.

### Keep real-time feature logic consistent

Some model inputs are known only when a request arrives. A travel model may need the request's current location before it can calculate distance to a destination. Such a value is different from a precomputed feature that is already stored by entity key. The Feature Engineering client can preserve feature lineage and support consistent feature lookup when a model is logged through the client. A custom MLflow PyFunc model can package preprocessing or postprocessing code when the model needs custom behavior.

Place one-time loading work, such as loading an artifact, in the model's loading hook where supported. Request-specific computation belongs in prediction logic. The distinction avoids repeating expensive initialization on every request. It also makes the model contract reviewable: identify which columns callers provide, which values are looked up, which values are calculated, and how the output is shaped.

| Tracking element | Best use | Example for a monthly retrain |
|---|---|---|
| Experiment | Group related model development | `credit-risk-monthly` |
| Parent run | Identify a search campaign | `2026-12-search` |
| Child run | Compare a candidate or fold | `trial-017` with its parameters and validation metric |
| Parameter | Record a configured input | Regularization value or feature-set version |
| Metric | Compare a measured result | Validation PR AUC or calibration error |
| Tag | Find or qualify a run | Git commit, data snapshot, or evaluation split |
| Artifact | Preserve a detailed output | Calibration plot or model card |

## How it works in practice

The bank defines a single validation objective and uses an MLflow experiment dedicated to the delinquency model. A parent run records the training campaign and data snapshot. The search creates child runs, each with its own parameter set and validation metric. The selected candidate is then retrained under a distinct run and evaluated on the reserved final evaluation set.

The following sketch shows the run relationship. The exact Databricks integration depends on the tuning library and runtime selected for the project. The documented Optuna integration uses `MlflowStorage` and `MlflowSparkStudy` when distributing Optuna studies on Spark.

```python
import mlflow
from mlflow.optuna.storage import MlflowStorage
from mlflow.pyspark.optuna.study import MlflowSparkStudy

mlflow.set_experiment("/Shared/credit-risk-monthly")

with mlflow.start_run(run_name="2026-12-search") as parent:
    mlflow.set_tag("data_snapshot", "claims_2026_11")
    storage = MlflowStorage(experiment_id=parent.info.experiment_id)
    study = MlflowSparkStudy(
        study_name="delinquency-search-2026-12",
        storage=storage,
    )
    study.optimize(objective, n_trials=40, n_jobs=4)
    mlflow.log_param("selection_metric", "validation_pr_auc")
```

The objective should log candidate parameters and validation metrics under the trial context provided by the tuning integration. After the search, the team reviews the candidate table and confirms that every candidate used the same split strategy and comparable preprocessing. A separate retraining job fits the selected configuration on the approved training data. It logs the final model and a report that states which data windows and metric definitions were used.

For a request-time derived value, the team documents whether the caller supplies the input or whether the model computes it. It tests representative payloads, null handling, and output schema before endpoint deployment. If feature lookups come from a governed feature source, the model is logged through the Feature Engineering client so the serving path can use the captured feature metadata. The bank tests training and inference parity with records whose expected feature values are known.

During review, the engineer opens the parent run, checks child trial metrics, inspects the final evaluation artifact, and follows the final model's run lineage. A reviewer can now answer which candidate won, what data and code it used, and whether the final model met the agreed acceptance criteria. The structure does not prove that the experiment is valid. It makes the evidence available for that judgment.

:::predict A monthly delinquency search has many nested trials, but its winning score came from the same validation split used to choose the candidate. Which evidence should the reviewer request before treating that score as final?
Inspect the recorded split and selection process, then evaluate the chosen configuration on the approved final evaluation set that was not used to select it. Keep the final evaluation run distinct from the search parent and its child trials.
:::

### Case review: separate selection evidence from final evaluation

The bank's parent run identifies one training campaign and its data snapshot. Each child run represents a candidate configuration and records the parameters and validation metric used for selection. That structure answers which trial won, but it does not make the winning validation score an unbiased estimate. Confirm that candidates used the same split strategy and preprocessing. A changed window or positive-class definition can make a numeric comparison look stronger without measuring the same task.

Next, inspect the final evaluation artifact and confirm that it names the data window, metric definition, and model version. The final retraining run should have a traceable relationship to the selected configuration without being confused with an individual search child. If an artifact is missing or the metric name is only `score`, the reviewer lacks the context needed to interpret the result. Request missing evidence and repeat the approved evaluation if necessary. Do not select a new candidate from the reserved final set, because doing so would turn that set into another selection set. The goal is a reviewable chain from campaign, to trials, to selected configuration, to an evaluation that was not used to make the selection.

:::warning Common pitfalls
- **Logging every run as an unrelated top-level item.** Use a parent run for a campaign and a consistent child-run meaning for its trials.
- **Using vague metric names.** Include the split and measure in the metric name and record the calculation details.
- **Comparing candidates on different data windows.** Keep the validation protocol fixed or record why a controlled difference is necessary.
- **Treating a search winner as a final unbiased score.** Evaluate the selected configuration on data not used to choose it.
- **Calling a search distributed without a distributed backend.** Confirm the library's scheduler or study implementation uses the intended compute.
- **Logging sensitive row data or secrets.** Store governed references and non-sensitive metadata in tracking records.
:::

:::exam-lens Exam focus
- Use parent and child runs to express the relationship between a search and its trials.
- Match parameters, metrics, tags, and artifacts to the kind of evidence each should preserve.
- Recognize the Databricks Optuna integration components and the purpose of distributed study execution.
- Separate model selection evidence from final evaluation evidence.
- Explain when feature lineage and request-time computation belong in a logged model's serving contract.
:::

## Summary

- An MLflow run records one execution and can store parameters, metrics, tags, and artifacts.
- A nested run tree makes complex searches easier to compare and audit.
- Stable metric names and evaluation protocols make candidate comparisons meaningful.
- Distributed tuning requires an execution backend that actually schedules trials across workers.
- The search winner needs a separate final evaluation under the project's approved protocol.
- Feature lookups and custom request-time logic must be represented in the model's inference contract.
