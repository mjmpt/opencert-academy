---
id: dbmlp-l-1.3
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.3]
lang: en
title: Distribute hyperparameter search and track trials
summary: Choose Optuna or Ray Tune for parallel search, separate trial-level work from experiment tracking, and preserve a comparable record of each run.
origin: ai-draft
sources:
  - url: https://www.databricks.com/learn/certification/machine-learning-professional
    title: Databricks Certified Machine Learning Professional
    checked: '2026-12-19'
    expect: ["Databricks Certified Machine Learning Professional"]
  - url: https://docs.databricks.com/aws/en/machine-learning/automl-hyperparam-tuning/optuna
    title: Hyperparameter tuning with Optuna
    checked: '2026-12-19'
    expect: ["Hyperparameter tuning with Optuna", "Optuna"]
  - url: https://docs.databricks.com/aws/en/machine-learning/automl-hyperparam-tuning
    title: Hyperparameter tuning
    checked: '2026-12-19'
    expect: ["Hyperparameter tuning", "Ray Tune"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A lending team has a stable training dataset but spends several days trying parameter combinations one at a time. It needs to compare models under a fixed evaluation protocol, use available cluster resources, and trace every selected candidate back to its parameters and metrics.
:::

## What you need to know

### Define the search before adding workers

Hyperparameter tuning searches configuration values that affect a model but are not learned directly as model coefficients. Examples include tree depth, regularization strength, and learning rate. The search objective is a function that trains a candidate and returns a defined validation score. A distributed tuner can evaluate several candidates concurrently, but it cannot repair a misleading split, a leaking feature, or an unsuitable metric.

Fix the evaluation method before launching the search. Use the same data partitions, preprocessing, metric definition, and resource limits for candidates. For time-dependent data, preserve the temporal order. For grouped observations, keep groups separated where that matches intended use. If candidates receive different data or different validation rules, their scores do not provide a fair comparison.

The search space should represent valid configurations. Set bounds from domain knowledge and the estimator's accepted types. Avoid spending most of the trial budget on invalid combinations. For conditional choices, use a search library that can express the dependency between parameters. Record the search-space definition and the dataset version so a later run can reproduce the selection process.

### Choose the execution framework

Databricks documents Optuna and Ray Tune as current approaches for hyperparameter tuning. Optuna provides a study and trial model, with integrations that can use MLflow tracking and Spark executors for parallel trials. Ray Tune provides a tuning layer backed by Ray's distributed execution. The choice depends on the estimator, available compute, search pattern, and team familiarity. Do not select a framework because the name appears in the exam objective alone.

Optuna is suitable when the objective function and search definitions align with its trial interface. Databricks' MLflow integration includes `MlflowStorage` for using the MLflow Tracking Server as Optuna storage and `MlflowSparkStudy` for parallel studies on Spark executors. These capabilities connect trial coordination to experiment records. Confirm the installed MLflow and Optuna versions on the target runtime because integrations are versioned features.

Ray Tune is useful when the training function can run as a Ray task and the workload benefits from Ray's distributed scheduling. The Ray cluster and its worker environment must have compatible libraries, data access, and resource declarations. A Spark DataFrame does not automatically become accessible to every Ray worker. Plan how data is made available, whether it is copied or referenced, and how the trial process reports results.

| Decision | Optuna with Spark | Ray Tune |
|---|---|---|
| Trial coordination | Optuna study and trial objects | Ray Tune search and trial orchestration |
| Distributed execution | Spark executors through the documented MLflow Spark study integration | Ray workers in a configured Ray cluster |
| Best fit | Python objectives using the Optuna workflow and Spark-backed trial execution | Workloads already structured for Ray or requiring Ray scheduling capabilities |
| Main operational check | Runtime compatibility and tracking configuration | Worker resources, package setup, and data access |

### Make MLflow runs useful for comparison

MLflow experiments group runs. A run can record parameters, metrics, tags, and artifacts. For tuning, decide what belongs to the overall search and what belongs to an individual trial. A parent run can describe the dataset, code revision, search bounds, and evaluation protocol. Each trial should record its own parameter values, validation metric, status, and useful artifacts. That structure makes it possible to sort candidates without relying on notebook output.

Do not treat the best observed score as sufficient evidence. Compare the selected candidate with its neighboring configurations and repeated or cross-validation results where appropriate. Track variability as well as mean performance when the validation method produces multiple folds. A tiny gain may not justify a materially larger model or an operationally expensive feature set.

Avoid logging credentials, raw sensitive rows, or large redundant datasets as artifacts. Store references and versions for governed inputs. Record the metric direction, such as maximize recall or minimize loss, because a numeric value alone has no interpretation. Log a candidate model only when its input contract and evaluation are complete.

### Parallelism changes the cost and behavior of a search

More parallel trials may reduce elapsed time, but increase compute demand and can create contention. If trials compete for memory or accelerators, they may run slower or fail. Parallelizing a search also does not guarantee that the search algorithm sees each earlier result before proposing the next trial. Consider whether the sampler's behavior under parallel execution matches the expected optimization strategy.

Set a clear stopping condition, such as a trial budget or a time budget. Capture failed trials separately from poor-scoring completed trials. Retry only failures caused by transient infrastructure conditions. Repeating deterministic invalid configurations wastes resources. Review cluster utilization and trial duration before increasing concurrency.

## How it works in practice

The lending team optimizes a binary classifier for a defined recall target while keeping false-positive volume within an agreed review capacity. It logs the data snapshot ID and split strategy in the parent experiment record. Each trial receives the same training and validation rows and returns the selected metric. The following illustrates a framework-neutral MLflow run boundary. The exact Optuna integration classes depend on the Databricks Runtime and installed MLflow version.

```python
import mlflow

mlflow.set_experiment("/Shared/lending-model-search")

with mlflow.start_run(run_name="search-2026-12-19"):
    mlflow.log_param("data_snapshot", "claims-2026-12-18")
    mlflow.log_param("split", "time-based holdout")
    mlflow.log_param("objective", "maximize validation recall")
    # Run the configured Optuna study or Ray Tune job here.
    # Log each candidate's parameters and metrics to its own trial record.
```

Before scaling out, the team runs a few local trials to validate parameter types, objective behavior, and metric direction. Then it executes a small parallel batch and checks that every trial appears with the expected parameters in the experiment. It compares driver and worker logs when a task fails. Once the workflow is stable, it increases concurrency gradually and watches cluster utilization and total cost.

After the search, a separate selection step applies the agreed rule. It may require minimum recall and a false-positive ceiling, then rank eligible candidates by a secondary metric. The selected candidate is retrained using the approved development procedure, evaluated on data not used to select hyperparameters, and promoted only when its evidence meets the release policy. This prevents a tuning score from becoming an automatic deployment decision.

:::predict A lending search uses the same time-based split and data snapshot for most trials, but one high-scoring trial used a later snapshot. The release objective is minimum recall with a false-positive ceiling. Can that trial lead the ranking?
No. Mark it noncomparable or rerun it under the common snapshot and split before ranking. Apply the agreed recall and false-positive constraints, then use a secondary metric among eligible candidates. Validate the selected model on data not used to tune parameters.
:::

:::warning Common pitfalls
- **Searching before defining the validation protocol.** Fix splits and metrics first so the candidate scores are comparable.
- **Maximizing the wrong metric direction.** State whether the objective is minimized or maximized and test it with known outputs.
- **Assuming more parallelism always means faster completion.** Check resource contention and scheduler overhead.
- **Mixing trial parameters into one undifferentiated run.** Preserve trial-level records so candidates can be compared.
- **Ignoring runtime compatibility.** Confirm the Databricks Runtime and library versions support the chosen integration.
- **Promoting the highest tuning score automatically.** Apply eligibility constraints and a separate final evaluation.
:::

:::exam-lens Exam focus
- Distinguish Optuna study execution with Spark from Ray Tune execution on Ray workers.
- Identify `MlflowStorage` and `MlflowSparkStudy` roles in Databricks' documented Optuna integration.
- Explain why the objective function, split, and metric must be fixed across trials.
- Decide which information belongs to the search record and which belongs to each trial.
- Account for resource contention, failed trials, and reproducibility when scaling a search.
:::

## Summary

- Distributed tuning evaluates candidates concurrently, but still depends on a valid experimental design.
- Optuna and Ray Tune have different coordination and execution models.
- MLflow records make the search inspectable when parameters, metrics, artifacts, and data references are deliberate.
- Parallel trials consume additional resources and can alter the speed and proposal behavior of a search.
- Candidate selection should apply explicit constraints and a final evaluation step.
