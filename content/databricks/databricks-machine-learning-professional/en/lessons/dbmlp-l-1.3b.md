---
id: dbmlp-l-1.3b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.3]
lang: en
title: Run and track distributed Optuna and Ray searches
summary: Select an Optuna or Ray Tune execution pattern, provide shared search state, and keep each trial’s measurements attributable.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/automl-hyperparam-tuning/optuna
    title: Hyperparameter tuning with Optuna
    checked: '2026-12-19'
    expect: [MlflowStorage, MlflowSparkStudy, parallel Optuna studies]
  - url: https://docs.databricks.com/aws/en/machine-learning/ray/ray-mlflow
    title: Integrate MLflow and Ray
    checked: '2026-12-19'
    expect: [parent run, child runs, Ray Tune]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A subscription company needs to tune a churn model before a seasonal campaign. Each trial trains a single-node scikit-learn estimator, but the search space is large enough that sequential execution misses the release window. The platform engineer must choose a supported parallel search pattern and make results comparable across workers.
:::

## What you need to know

### Separate the optimization problem from the execution engine

Hyperparameter tuning repeatedly evaluates a model under different parameter settings. An objective function receives a trial, proposes values from a defined search space, fits a model, evaluates it, and returns a score. The search algorithm chooses the next values. The execution engine decides whether trials run sequentially or concurrently and where their work runs.

This distinction helps select a tool. Databricks documents Optuna as an option that can be scaled horizontally across compute resources. Its MLflow integration includes `MlflowStorage` as a storage backend and `MlflowSparkStudy` for parallel Optuna studies using Spark executors. Ray Tune uses Ray as a distributed computing backend and is useful when the overall tuning workload is already organized around Ray tasks, Ray Train, or other Ray components.

The framework does not make an unsuitable estimator distribute its internal fit automatically. If a trial fits a single-machine scikit-learn model, parallel tuning can run separate trials at the same time, with each trial training its own model. If the estimator itself is distributed, the parallelization design must avoid oversubscribing the cluster with too many concurrent model fits. Trial parallelism and training parallelism are separate resource decisions.

### Define the search space and objective carefully

The search space should represent parameters that can plausibly improve the objective. Set valid types, ranges, and categorical choices. A logarithmic range can be appropriate for a parameter spanning orders of magnitude, such as a regularization strength. A categorical choice is appropriate for a finite set of model families or solvers. Avoid combinations that are invalid for a selected model. A dynamic search space can propose different parameters depending on an earlier model choice.

The objective must evaluate candidates consistently. Use the same train and validation logic, metric, feature set, and preprocessing path. If the business chooses a threshold after comparing metrics, store that threshold too. Return the value in the direction the optimization study expects. A loss is typically minimized; a quality score may need maximization. An inverted objective can select the worst candidate while still producing a technically successful run.

Parallel search trades off elapsed time, compute cost, and adaptivity. Some samplers use results from previous trials to choose later values. Launching many trials concurrently can reduce the amount of completed feedback available to each decision. Increase parallelism when the release deadline requires it, but monitor worker utilization, data input costs, and storage writes. Do not assume that maximum concurrency yields the best model.

### Make trial state and experiment records durable

Distributed workers need access to shared study state. `MlflowStorage` uses the MLflow Tracking Server as the Optuna storage backend. `MlflowSparkStudy` launches parallel studies through PySpark executors. This provides a single service to coordinate study records rather than independent local databases on each worker. Keep the experiment and study name stable for the intended run, and distinguish retries or new search attempts explicitly.

Ray and MLflow have a separate parent-child run pattern. Start a parent MLflow run in the driver. Each Ray task or Tune trial creates a nested child run under that parent and logs its own parameters and metrics. The task must receive the parent run ID and the credentials needed to access the tracking server. Without this handoff, workers may fail to authenticate or write runs to an unrelated experiment.

Record enough information to reproduce a result: trial parameters, metric, model family, feature version, code revision, and relevant data period. Store useful charts or reports as artifacts. Do not log secrets or large raw datasets into the run. The experiment is a searchable record, not a substitute for access controls on the source data.

### Keep the search aligned with current Databricks guidance

Databricks identifies Optuna and Ray Tune as current choices for distributed hyperparameter tuning. Hyperopt is no longer maintained upstream and is not included in Databricks Runtime ML after 16.4 LTS ML. Existing older examples can still explain concepts such as trial search, but they should not be copied as a current platform recommendation without checking the runtime and library support. MLlib automated MLflow tracking is also deprecated and disabled by default on newer runtimes. Use explicit MLflow tracking or the current autologging guidance for the library and runtime in use.

| Search setup | Trial execution | State and tracking pattern | Main concern |
|---|---|---|---|
| Optuna sequential study | One objective at a time | Optuna storage, optionally MLflow | Simple, but slow for a wide search |
| Optuna with `MlflowSparkStudy` | Parallel Optuna studies on Spark executors | `MlflowStorage` and MLflow experiment | Balance concurrency with compute and feedback |
| Ray Tune | Ray Tune tasks and trials | Parent MLflow run with nested child runs | Pass credentials and run context to tasks |
| Legacy Hyperopt | Runtime-dependent | Historical integrations may exist | Verify lifecycle and current runtime support |

## How it works in practice

For a scikit-learn candidate on Databricks, the engineer defines the trial objective and uses an MLflow-backed Optuna storage object. A parallel study runs multiple trials on Spark executors. The example is abbreviated to emphasize how the study connects to MLflow. The training and validation data preparation must be appropriate for the model and use case.

```python
import mlflow
import optuna
from mlflow.optuna.storage import MlflowStorage
from mlflow.pyspark.optuna.study import MlflowSparkStudy

experiment_id = mlflow.get_experiment_by_name("/Shared/churn-tuning").experiment_id
storage = MlflowStorage(experiment_id=experiment_id)

def objective(trial):
    depth = trial.suggest_int("max_depth", 3, 12)
    leaf = trial.suggest_int("min_samples_leaf", 2, 20)
    model = make_model(max_depth=depth, min_samples_leaf=leaf)
    model.fit(train_x, train_y)
    return score_validation(model, validation_x, validation_y)

study = MlflowSparkStudy(study_name="campaign-churn-v2", storage=storage)
study.optimize(objective, n_trials=40, n_jobs=4)
```

The team checks that parameter values and metrics appear in the intended MLflow experiment, then inspects failed trials and resource use. If Ray Tune is selected instead, the driver starts a parent run and passes its run ID to each task. Each task logs a child run so a reviewer can compare trial results under one search. The team tests worker authentication and tracking access before launching a large search.

After the study completes, the team does not automatically deploy the best trial. It retrains or packages the selected candidate using the production training path, evaluates it on the reserved holdout, and records the model version. Search ranking chooses a candidate for further validation; it does not replace release validation.

:::predict Forty single-node scikit-learn trials must finish before a seasonal release. The selected Optuna integration writes to MLflow, but worker authentication and child-run tracking have not been tested. What is the safe next step?
Run a small parallel batch first, verify worker authentication and that each trial’s parameters, metrics, and status reach the intended MLflow experiment. Increase concurrency gradually only after the tracking and resource behavior are correct; do not launch the full search on an unverified setup.
:::

```oca-lab
{
  "id": "dbmlp-1-3b-distributed-search-branch",
  "type": "branch",
  "title": "Validate a parallel trial search",
  "start": "trial",
  "nodes": {
    "trial": {
      "prompt": "The campaign search uses single-node scikit-learn trials. Optuna can run four trials in parallel, but worker authentication and MLflow tracking have not been checked. What should the engineer do first?",
      "choices": [
        {
          "label": "Launch all forty trials so the cluster can reveal any tracking problems under real load.",
          "verdict": "avoid",
          "outcome": "A tracking or authentication failure can waste the full search budget",
          "explain": "The worker setup is unverified. A small parallel batch can validate the integration and resource behavior before a large time-sensitive search."
        },
        {
          "label": "Run a small parallel batch and verify worker access plus trial parameters, metrics, and statuses in the intended experiment.",
          "verdict": "best",
          "outcome": "The search boundary is tested before concurrency grows",
          "explain": "The chosen integration must let workers authenticate and write comparable trial evidence to MLflow. Check that evidence before increasing the trial count.",
          "next": "failure"
        }
      ]
    },
    "failure": {
      "prompt": "In the test batch, one trial fails because a worker restarts; another fails with the same invalid parameter combination on retry. Which failure should be retried?",
      "choices": [
        {
          "label": "Retry the worker interruption if the integration documents safe retry behavior; preserve the deterministic parameter failure as failed evidence.",
          "verdict": "best",
          "outcome": "Transient infrastructure failure is separated from invalid configuration",
          "explain": "The worker interruption may be transient. Repeating a deterministic invalid configuration wastes resources and does not change its cause."
        },
        {
          "label": "Retry both trials repeatedly until every trial has a score.",
          "verdict": "avoid",
          "outcome": "Invalid trials consume budget and obscure the search record",
          "explain": "A completed score is not a suitable goal when a parameter combination is invalid. Track failed trials separately and retry only failures with a justified transient cause."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Confusing parallel trial execution with distributed model fitting.** Decide whether Spark or Ray distributes trials, the model fit, or both.
- **Launching too many concurrent trials.** Reserve capacity for data preparation and keep cluster utilization within limits.
- **Using inconsistent data splits across trials.** That makes the metric comparison noisy and hard to interpret.
- **Forgetting shared study storage or worker credentials.** Workers then lose coordination or fail to log results.
- **Reversing the objective direction.** Verify whether the study minimizes loss or maximizes a score.
- **Promoting the top trial without final validation.** Evaluate the candidate through the production validation pipeline.
:::

:::exam-lens Exam focus
- Choose Optuna or Ray Tune based on the workload and execution model.
- Describe shared Optuna state using MLflow storage and Spark executors.
- Structure Ray task results as nested MLflow child runs under a parent.
- Distinguish trial parallelism from parallel training inside a model.
- Identify why concurrency, metric direction, and final validation affect candidate quality.
:::

## Summary

- A tuning study searches parameter values; its execution backend schedules trials.
- Optuna supports horizontal scaling, MLflow-backed storage, and Spark study execution.
- Ray Tune can log each trial as an MLflow child run under a driver-created parent.
- Trial concurrency affects runtime, cluster cost, and how much prior feedback informs the search.
- Log comparable trial settings and metrics, then validate the selected candidate separately.
- Check current runtime guidance before using legacy Hyperopt or automated tracking examples.
