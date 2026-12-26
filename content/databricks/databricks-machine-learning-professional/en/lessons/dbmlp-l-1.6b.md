---
id: dbmlp-l-1.6b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.6]
lang: en
title: Automate feature computation and training-set creation
summary: Use FeatureEngineeringClient and registered Feature Views to compute reusable features, build point-in-time training sets, and preserve model lineage.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/feature-store/train-with-declarative-features
    title: Train models with Feature Views
    checked: '2026-12-19'
    expect: [FeatureEngineeringClient, create_training_set, point-in-time]
  - url: https://docs.databricks.com/aws/en/machine-learning/feature-store/feature-views-api-reference
    title: Feature Views API reference
    checked: '2026-12-19'
    expect: [FeatureEngineeringClient, FeatureView]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A digital marketplace recomputes a set of customer activity features in notebooks before every training run. Different analysts use slightly different aggregation windows, and the deployed model’s feature lineage is incomplete. A data scientist wants a reusable feature definition that can be refreshed and used to build a training set without copying SQL into each experiment.
:::

## What you need to know

### Treat feature definitions as reusable assets

Feature Engineering in Unity Catalog lets teams define and manage features with governed metadata. Feature Views describe how features are computed from sources such as tables, streams, or request inputs. The definitions can be reused by training and serving workflows. This reduces the risk that a training notebook calculates a feature differently from the serving path.

The feature definition includes entity keys, source data, computation, and, for time-dependent features, a time column. Entity keys specify which records belong to the same entity, such as a customer or item. A time column describes when a source observation is valid. These are modeling semantics, not just storage details. The wrong key can join one customer’s feature to another; the wrong timestamp can leak future information into a training row.

Register derived features and their upstream dependencies in Unity Catalog before logging a model that needs them. The current Feature Engineering API exposes `FeatureEngineeringClient` methods for working with feature metadata, training sets, model logging, and scoring. Review the API generation and current product documentation before copying older Workspace Feature Store code, because the legacy client and Unity Catalog feature APIs differ.

### Build a training set with `create_training_set`

The labeled DataFrame contains entity columns, the label, and any timestamps required by time-series features. `FeatureEngineeringClient.create_training_set` combines that dataset with declared features and returns a training-set object. Calling `load_df` produces the DataFrame used for training. Point-in-time logic uses only feature source data available before each label row’s timestamp. This avoids future leakage when the feature changes over time.

The input must contain the entity columns referenced by feature definitions. For time-aware feature views, it also needs the applicable time column. Request-source fields must be present and match their declared schema. Column name collisions and type mismatches should be resolved before building the training set. A clear schema check makes a broken contract visible before model fitting.

Use the feature client to log the trained model with the `TrainingSet`. The model metadata can capture feature lineage and support automatic feature lookup at inference. The model signature should match the request inputs that are still required at serving time. If a feature is derived from request values, callers may need to supply that value rather than expect an offline lookup to create it.

The same lineage supports batch scoring through `score_batch`. The client can use the feature metadata stored with the model to retrieve correct feature values for the input entities and timestamps. This helps keep training and batch inference aligned. It does not remove the need to check access permissions, feature freshness, source availability, or the input schema.

### Automate upstream feature pipelines

Feature computation can be part of a larger Lakeflow pipeline or scheduled job. The source pipeline ingests and cleans raw records, computes reusable features, and writes them to governed tables. A downstream training job creates a training set, fits a candidate, evaluates it, and records the model artifact. Define the dependencies so training starts after the feature update completes and uses a known feature snapshot or time range.

Incremental pipelines need an explicit policy for late or corrected source events. A streaming source may write an ingestion table that feeds feature computation. A backfill can update historical feature values, which may change a later training set. Record the source version or training period with the run. For online use, ensure the event time reflects when the data became available to the system, not merely when the underlying event occurred.

Feature pipelines also need data-quality checks. Validate required entities, null rates, timestamp ranges, uniqueness, and plausible value ranges before training. A pipeline that completes successfully can still create an invalid feature table if its inputs violate business assumptions. If a feature is missing, choose whether the training set should reject the data, represent null, or apply a documented fallback. Keep the same policy for inference where possible.

### Keep permissions and lifecycle boundaries clear

A feature definition may reference protected Unity Catalog tables. The person or service that runs a pipeline needs the appropriate privileges on the sources and destination. Model training and serving principals may differ. Test with the production identity before release, because a notebook owner can have more access than a job or endpoint identity.

Separate development, staging, and production feature assets where workflows require isolation. A staging pipeline can register temporary models and tables in a staging catalog, run tests, and discard them after validation. Production should use approved code and known source definitions. Do not copy production data into a personal path as a shortcut around catalog governance.

| Step | Feature Engineering responsibility | Validation evidence |
|---|---|---|
| Define feature | Specify entity, source, computation, and time semantics | Schema and key checks |
| Create training set | Join labels to registered feature definitions | Point-in-time behavior and row counts |
| Train and log model | Store the training set lineage with the model | Run parameters, metrics, and artifact URI |
| Score batch | Reuse feature metadata for lookups | Input keys, timestamps, and output counts |
| Refresh source pipeline | Publish current feature values | Freshness, null, and distribution checks |

## How it works in practice

The marketplace stores a labeled training DataFrame with `customer_id`, `label_time`, and `churned`. Its feature view defines a 30-day purchase count keyed by customer and event timestamp. The team creates a training set, loads it, fits the model, then logs the model with the same training-set object.

```python
from databricks.feature_engineering import FeatureEngineeringClient

fe = FeatureEngineeringClient()
training_set = fe.create_training_set(
    df=labels,
    features=[purchase_count_30d],
    label="churned",
    exclude_columns=["customer_id", "label_time"],
)
training_df = training_set.load_df()
model = fit_classifier(training_df)

fe.log_model(
    model=model,
    artifact_path="churn_model",
    flavor=mlflow.sklearn,
    training_set=training_set,
    registered_model_name="ml.churn.customer_churn",
)
```

Before a full run, the team checks that the label DataFrame has unique entity and time fields, the feature definition is registered, and the serving identity can read the required online values. It compares a small sample of joined feature values to known historical snapshots. The team records the data period and source pipeline version in MLflow so a later review can explain which feature state the model saw.

:::predict The training set uses a reusable feature definition, but an automated job writes a new feature table under a different key schema than the model lookup expects. Which contract should be checked before retraining?
Compare the feature definition's entity keys, output columns, types, and time semantics with the training-set and lookup contract. Resolve the mismatch in the governed definition or pipeline, then validate produced records before rebuilding a candidate.
:::

### Case review: follow a feature from definition to use

A feature pipeline can be healthy at the job level and still break the model contract. Trace the feature definition, upstream inputs, materialized output, and training-set lookup as one lineage. A successful task status says that the task completed; it does not prove that the output uses the key or schema expected by the consumer. Compare output columns and types with the feature definition and inspect a small set of entity records before starting a costly training run.

If an upstream definition changes, determine which downstream tables and models consume it. Update the reusable definition and its tests in the same reviewed change when that is the intended contract. Then run the feature pipeline into an approved target and inspect the resulting records. A training-set build should use the supported feature client and preserve feature metadata needed for lineage. Keep permissions scoped to teams and jobs that need to read or update the feature assets. If an older model still depends on the previous definition, preserve its compatible path until its lifecycle owner approves retirement. The release record should identify the definition, pipeline run, produced table, and consuming model version. This makes a feature change traceable without treating a notebook or a successful job badge as the whole data contract.

```oca-lab
{
  "id": "dbmlp-16b-feature-contract",
  "type": "branch",
  "title": "Trace the feature contract before retraining",
  "start": "contract",
  "nodes": {
    "contract": {
      "prompt": "The training-set definition uses key `customer_id` and produces a numeric `account_age_days`. The automated table now uses `account_key` and stores a string. What should the owner verify first?",
      "choices": [
        {
          "label": "Compare the registered definition, table schema, entity key, and model lookup contract, then identify the intended transformation.",
          "verdict": "best",
          "outcome": "The incompatible fields are isolated before a new training set is created.",
          "explain": "Key identity and type are part of the feature contract used by training and inference.",
          "next": "lineage"
        },
        {
          "label": "Retrain against the newest table so the model can infer the updated schema.",
          "verdict": "avoid",
          "outcome": "Retraining can encode the mismatch without resolving how serving will look up the value.",
          "explain": "A new model does not make different keys or types equivalent."
        }
      ]
    },
    "lineage": {
      "prompt": "The schema is corrected, but a downstream model still records the old feature definition. Which check gives the clearest evidence before publishing a new model?",
      "choices": [
        {
          "label": "Check only that the new table has a recent modification time.",
          "verdict": "avoid",
          "outcome": "Freshness is visible, but lineage and actual model dependency remain unknown.",
          "explain": "A recent table can still be the wrong source or contract."
        },
        {
          "label": "Trace the feature definition through the training-set creation and model metadata, then test a known entity key.",
          "verdict": "best",
          "outcome": "The team can verify both recorded dependency and lookup behavior for the corrected contract.",
          "explain": "Lineage and a representative lookup connect the governed definition to actual use."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Recomputing features differently in notebooks.** Put reusable definitions in governed feature assets.
- **Omitting the label timestamp for time-varying features.** Point-in-time joins need the observation time.
- **Logging a model without its training-set metadata.** Use the Feature Engineering model logging path where appropriate.
- **Forgetting required entity or request-source columns.** Validate schema before creating the training set.
- **Using a developer’s access as proof of production access.** Test pipeline and serving identities separately.
- **Ignoring backfills and late data.** Record the source period and assess how corrections affect training rows.
:::

:::exam-lens Exam focus
- Explain how Feature Views define reusable features and their dependencies.
- Use `FeatureEngineeringClient.create_training_set` for labeled data.
- Identify required entity and time columns for point-in-time joins.
- Preserve feature lineage when logging a model with its training set.
- Connect automated feature refresh, training, validation, and deployment in a controlled workflow.
:::

## Summary

- Registered feature definitions make computation and lineage reusable.
- A labeled DataFrame must include the entity and timestamp fields required by its features.
- `create_training_set` applies point-in-time logic before fitting.
- Logging a model with its TrainingSet preserves feature metadata for later scoring.
- Automate source refresh, validation, training, and evaluation as dependent workflow stages.
- Apply catalog permissions and data-quality checks to each environment.
