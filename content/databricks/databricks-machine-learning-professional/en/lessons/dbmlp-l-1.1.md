---
id: dbmlp-l-1.1
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.1]
lang: en
title: Choose and build a Spark ML pipeline for the scoring path
summary: Select Spark ML when distributed data and pipeline execution fit the workload, then connect estimators, transformers, evaluation, and scoring.
origin: ai-draft
sources:
  - url: https://www.databricks.com/learn/certification/machine-learning-professional
    title: Databricks Certified Machine Learning Professional
    checked: '2026-12-19'
    expect: ["Databricks Certified Machine Learning Professional"]
  - url: https://docs.databricks.com/aws/en/machine-learning/train-model/distributed-training/distributed-ml-for-spark-connect
    title: Train Spark ML models on Databricks Connect with pyspark.ml.connect
    checked: '2026-12-19'
    expect: ["pyspark.ml.connect", "Pipeline"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A regional insurer scores claims each night and also needs a low-latency decision for selected claims during business hours. Its training data no longer fits comfortably on one worker, and the current notebook duplicates preprocessing logic between training and scoring. The ML engineer must decide whether Spark ML fits both paths and build a pipeline whose transformations remain consistent.
:::

## What you need to know

### Choose the execution model from the workload

Spark ML is a reasonable fit when the input data and feature preparation benefit from distributed DataFrame processing, or when the model training algorithm is implemented for Spark. The decision is not simply “large data means Spark.” A single-node library can be a better fit for a modest dataset, specialized estimator, or latency-sensitive service when the data can be handled efficiently on one machine. Distributed execution introduces scheduling, serialization, and cluster coordination costs. For a small dataset, these costs can exceed the work itself.

Start with the complete path, not only the training step. Ask how data arrives, whether preprocessing is compatible with the selected estimator, where the model will run, and whether scoring must support batch, streaming, or individual requests. Training on Spark and serving with a single-node runtime can be valid, but the boundary must be deliberate. Feature logic, dependency versions, data types, and model serialization all need to be compatible. A model that trains successfully is not useful if its production scoring path cannot reproduce the required inputs.

### Estimators learn parameters; transformers apply them

A Spark ML `Transformer` accepts a DataFrame and returns a transformed DataFrame. It may add, rename, or modify columns. A fitted model is also a transformer: it applies learned parameters to new rows. An `Estimator` is an algorithm that learns from a DataFrame when `fit` is called. It returns a transformer, often a model. A `Pipeline` sequences stages, and fitting the pipeline fits its estimators in order. The result is a `PipelineModel` that can transform later data using the fitted stages.

This distinction prevents a common lifecycle mistake. An indexer configured to learn category mappings is an estimator before fitting. The fitted indexer model is a transformer that reuses the learned mapping. Re-fitting preprocessing independently during inference can change category assignments or fail when an unfamiliar value appears. Persist and load the fitted pipeline model so training and inference use the same learned transformations.

The order of stages matters. A typical tabular classifier may index a string label, index categorical feature columns, one-hot encode those indexed values, assemble the numeric and encoded values into a feature vector, and fit a classifier. Each stage reads named columns and writes named columns. Give intermediate columns distinct names, inspect the schema, and remove temporary columns only after confirming that later stages do not use them.

### Keep the data contract explicit

The training and inference DataFrames should have an explicit schema. Features need stable names and compatible types. Null handling and category handling should be part of the pipeline or the surrounding validated data contract. If a batch source changes a decimal field to a string, a transformation may fail or produce an unintended result. Schema checks close to ingestion make the failure visible before model evaluation.

Categorical encoding deserves special attention. An indexer maps categories to numeric indices; the numeric index does not imply an ordering between categories. One-hot encoding creates indicator features when the model should not interpret category codes as ranked values. `handleInvalid` behavior is a modeling and operational choice: rejecting unexpected values makes data quality failures visible, while keeping an invalid bucket may allow scoring to continue with a distinct representation. Choose based on the business meaning and monitor its occurrence.

`VectorAssembler` places selected columns into one feature vector. The order and types of input columns are part of the model contract. Avoid building a feature list from arbitrary filesystem or map iteration, since ordering changes can silently alter model inputs. A named, reviewed feature list makes the pipeline reproducible. Feature selection should also avoid identifiers or fields that reveal the target after the outcome, because such leakage can create impressive offline metrics and poor future predictions.

### Evaluate the model with the decision the business makes

An evaluator calculates a metric from a label column and prediction output. The metric should match the task and the cost of errors. For classification, accuracy can hide a poor minority-class result when positive cases are rare. Precision and recall expose different tradeoffs, while area under a curve summarizes ranking behavior across thresholds. A fraud team may care about missed fraud and review capacity differently from a loan team. Select an evaluation measure before comparing models, and document the threshold used for a decision.

The held-out evaluation data should represent the intended scoring population. Randomly splitting rows can leak information when several rows belong to one person or when future records are used to predict the past. Time-dependent prediction often requires a temporal split. Grouped data may require keeping a group entirely in one split. Evaluation should be performed after fitting, on data not used to learn model parameters. Preprocessing estimators belong inside the pipeline so they fit only on the training portion during a properly constructed validation workflow.

### Batch, streaming, and real-time scoring have different boundaries

Batch scoring transforms a bounded DataFrame and writes predictions for later consumers. It supports large scheduled workloads and is often easier to retry and audit. Streaming scoring applies a model as rows arrive through a streaming query. The transformation must work with the streaming DataFrame and the surrounding query must follow the engine's streaming constraints. State, late data, checkpointing, and delivery semantics are properties of the streaming pipeline, not automatically solved by the model itself.

Real-time scoring serves a request and response interaction. It places tighter constraints on latency, availability, payload validation, and dependency startup. A distributed Spark training pipeline does not mean that each online request should start a Spark job. The serving design may load a compatible model into a serving endpoint or use another runtime suited to individual requests. Verify feature availability and consistency at request time. If training uses features computed with data unavailable during inference, the system will either fail or behave differently.

| Workload | Typical input shape | Main design concern | Useful validation |
|---|---|---|---|
| Batch | Bounded table or file set | Reproducible reruns and output quality | Compare row counts, nulls, and prediction distribution |
| Streaming | Unbounded rows over time | Schema evolution, checkpoints, late events | Test restart behavior and monitor lag and invalid rows |
| Real time | Individual request or small payload | Latency, availability, and feature parity | Exercise endpoint contract and representative request cases |

## How it works in practice

Suppose the insurer predicts whether a claim needs manual review. Training rows contain numeric `claim_amount`, categorical `region`, and a boolean-like `review_required` label. The engineer first validates the schema and removes fields that are only known after the review decision. Then the engineer creates preprocessing and model stages. The following illustrates the structure in PySpark; exact estimator choice and invalid-value policy should follow the data contract and installed runtime.

```python
from pyspark.ml import Pipeline
from pyspark.ml.feature import StringIndexer, OneHotEncoder, VectorAssembler
from pyspark.ml.classification import LogisticRegression

region_indexer = StringIndexer(
    inputCol="region", outputCol="region_index", handleInvalid="keep"
)
encoder = OneHotEncoder(
    inputCols=["region_index"], outputCols=["region_vector"]
)
assembler = VectorAssembler(
    inputCols=["claim_amount", "region_vector"], outputCol="features"
)
classifier = LogisticRegression(
    featuresCol="features", labelCol="review_required", probabilityCol="probability"
)
pipeline = Pipeline(stages=[region_indexer, encoder, assembler, classifier])
```

Split the labeled data before fitting. Fit the pipeline on training rows, transform the validation rows, and calculate the chosen metric. Inspect false positives and false negatives by relevant slices, subject to privacy and fairness review. After selection, refit on the approved training set and log the model, parameters, metric definitions, data reference, and code version in the team's experiment process. Do not select a model solely because one aggregate number improved.

For nightly inference, load the approved fitted model and transform the validated batch DataFrame. Write predictions to a new governed output table with a run identifier and model version. Keep input identifiers only where approved for traceability. For streaming use, test the fitted model with a representative streaming DataFrame and the actual checkpoint and sink design. For online use, separately test the model's serving format, payload schema, feature source, and latency under representative request volume. These are three deployment paths sharing a model contract, not one identical runtime.

When a new category appears, inspect whether the indexer and encoder policy represents it as intended. When a feature is missing, fail with a clear contract error instead of silently substituting a value unless the business has approved and documented an imputation rule. Record the transformation version alongside predictions so an investigation can reconstruct which preprocessing and model were used.

:::predict The insurer’s training rows exceed one worker, but selected business-hour claims need an immediate response. The nightly batch can load a fitted `PipelineModel`; online requests cannot wait for a Spark job. Should both paths use Spark execution?
Use Spark ML for the distributed training and nightly batch path if the estimator and data contract fit. Keep online scoring on a serving runtime suited to individual requests, and verify feature parity, model format, schema, and latency separately.
:::

:::warning Common pitfalls
- **Choosing Spark only because the dataset sounds large.** Benchmark the end-to-end workload, including data movement and cluster startup.
- **Treating a numeric category index as a meaningful rank.** Use an encoding appropriate to the model and category semantics.
- **Fitting preprocessing on all rows before validation.** Fit it inside the training pipeline to avoid leaking validation information.
- **Using a random split for time-dependent outcomes.** Match the split method to how future predictions will be made.
- **Assuming the training pipeline is an online serving architecture.** Design and validate request-time features and latency separately.
- **Ignoring unseen categories or schema changes.** Set an explicit policy and monitor invalid values in every scoring path.
:::

:::exam-lens Exam focus
- Decide when Spark ML is appropriate based on data, algorithm, and inference requirements.
- Distinguish an estimator from a transformer and explain what fitting a pipeline returns.
- Order preprocessing stages so the model receives a stable feature vector.
- Match batch, streaming, and real-time inference to their distinct execution constraints.
- Choose evaluation data and metrics that reflect the prediction task and its operational costs.
:::

## Summary

- Spark ML is useful when distributed DataFrame processing and supported algorithms suit the whole workflow.
- Estimators learn from data; transformers apply learned or configured behavior.
- A fitted `PipelineModel` preserves preprocessing and model stages for later scoring.
- Feature schemas, category behavior, and column ordering form a production contract.
- Evaluation needs a representative split and metrics tied to the decision being made.
- Batch, streaming, and real-time scoring require separate operational validation.
