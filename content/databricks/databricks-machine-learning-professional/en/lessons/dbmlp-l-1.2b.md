---
id: dbmlp-l-1.2b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.2]
lang: en
title: Select a pandas Function API for distributed Python work
summary: Compare map and grouped pandas functions, manage Arrow batches and schemas, and bound the local work performed by each Spark task.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/pandas/pandas-function-apis
    title: pandas function APIs
    checked: '2026-12-19'
    expect: [Grouped map, Map, Cogrouped map]
  - url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
    title: MLOps workflows on Databricks
    checked: '2026-12-19'
    expect: [feature engineering pipelines, integration tests]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A logistics company has a custom Python transformation that creates rolling demand features. It can run on partitions independently, but the current notebook collects the source table to one driver and converts it to pandas. The driver runs out of memory when a new region is onboarded. The ML engineer must keep Python code while allowing Spark to distribute bounded work.
:::

## What you need to know

### A pandas Function API keeps Spark in control of the data plan

Pandas Function APIs apply Python functions that receive and return pandas objects to a PySpark DataFrame. Apache Arrow transfers data between Spark and Python. Spark still plans and distributes the input work; a pandas function executes on a local batch or group assigned to a task. This differs from converting the complete Spark DataFrame to a local pandas DataFrame, which places the full input on one process.

Choose an API according to the shape of the computation. A map function processes batches without grouping records by a key. A grouped map uses `groupBy(...).applyInPandas()` and receives all rows for one group. A cogrouped map aligns matching groups from two DataFrames. These shapes express different data dependencies. If a function only normalizes each row independently, grouping adds an unnecessary shuffle. If it needs a complete entity history to fit one local model, a grouped function may be appropriate, but the full entity group must fit in worker memory.

### Decide whether the function is row, batch, or group logic

A row-wise Python UDF is suitable for a scalar computation that produces a value per row. A pandas UDF can process vectors with Arrow, reducing the per-row Python call overhead. A pandas Function API supports functions that accept pandas DataFrames and return pandas DataFrames. Use these interfaces when existing Python libraries or algorithms do not fit a Spark SQL expression or built-in estimator.

Do not use a Python function just because the implementation is familiar. Built-in Spark SQL expressions and Spark ML stages can be optimized by the execution engine and are often simpler to distribute. A Python boundary can add serialization and memory costs. Check whether the task can be expressed in native transformations before introducing a UDF. If Python is needed, keep the function deterministic and narrow its input columns to those it actually reads.

The API choice also defines how many rows the function sees at a time. Map functions receive batches. Grouped map functions receive the whole group. Do not assume the Arrow batch size setting divides a group into safe chunks. Databricks documents that all rows for a group are loaded in memory before the grouped function runs. Group skew can therefore cause out-of-memory errors even when the average group is small.

### Make the schema and serialization contract explicit

Grouped map functions require an output schema. The pandas result must match the declared field names and types. When output fields are named, return columns with those names. When they are not named, their order and types must still agree with the schema. A column that is an integer for most groups but a string for one group is not a harmless variation. Spark must be able to combine outputs from all tasks into one DataFrame.

Use only serializable objects in closures sent to executors. Avoid closing over a large local DataFrame, database connection, open file handle, or notebook state. Load small immutable configuration where needed and pass the data as DataFrame columns. A function may run more than once if Spark retries a failed task. Avoid uncontrolled external side effects such as writing to the same file path from multiple tasks or calling an API once per row.

Input validation belongs near the boundary. Confirm required columns exist and have types the pandas function can handle. Define behavior for null values, empty groups, and unexpected categories. A `groupBy` does not create an output row for a key that has no input. If downstream consumers expect a result for every key, construct that requirement separately rather than relying on the function to invent missing groups.

### Measure distribution and local memory

Map functions can scale across partitions when each batch fits the worker memory available to its task. Grouped functions have a stricter bound because a complete group is materialized together. Before fitting group-specific models, profile key counts, the largest group, and skew. Repartitioning on the same grouping key can move the group, but it does not split that group into independent model fits.

When a group is too large, change the problem deliberately. Possible choices include splitting it by a meaningful time window, using a model that supports incremental updates, using a distributed estimator, or defining a hierarchical model with a shared component. Sampling may be valid for some estimates but changes the training data and needs evaluation. Do not silently drop records to make a task fit.

| API form | Input presented to Python | Suitable logic | Main resource concern |
|---|---|---|---|
| Scalar Python UDF | Individual scalar values | One output value per row | Python call overhead |
| pandas UDF | Arrow-backed pandas batches | Vectorized column calculations | Batch memory and conversions |
| Map pandas Function API | DataFrame batches | Independent partition transformations | Batch memory and closure size |
| Grouped `applyInPandas` | All rows for one key group | Per-entity fit or group-wide transformation | Largest group must fit in memory |
| Cogrouped map | Matching groups from two DataFrames | Paired group logic | Shuffle and both group sizes |

## How it works in practice

The logistics team uses a map function because the demand feature is computed independently for each input partition. The output schema is set before execution. In this example, the function receives a pandas DataFrame batch and preserves the existing columns while adding a bounded calculation. A real feature implementation should define null and zero-demand behavior explicitly.

```python
from pyspark.sql.types import StructType, StructField, StringType, DoubleType

schema = StructType([
    StructField("region", StringType(), False),
    StructField("sku", StringType(), False),
    StructField("units", DoubleType(), True),
    StructField("units_centered", DoubleType(), True),
])

def center_batch(pdf):
    pdf = pdf.copy()
    mean_units = pdf["units"].mean()
    pdf["units_centered"] = pdf["units"] - mean_units
    return pdf[["region", "sku", "units", "units_centered"]]

features = demand.mapInPandas(center_batch, schema=schema)
```

The team tests the function with small pandas DataFrames, including nulls and empty inputs, then runs an integration test on representative Spark data. It compares row counts and schema before and after the transformation. If it changes the function or dependencies, it reruns the integration test in the staging ML pipeline. A local unit test can verify arithmetic but cannot detect a serialization failure or a schema mismatch between executor outputs.

For group-specific model fitting, the team uses a grouped map only when each group is bounded. It checks group size distribution before launch and writes a result record with the group key and status. If the function fails for a few oversized groups, it captures those keys and investigates the data skew instead of raising the batch limit and assuming the problem is solved.

:::predict A rolling-feature function is independent across Spark partitions, but the notebook collects the full demand table to the driver and the driver runs out of memory. Which API path fits the described operation?
Use a partition-oriented pandas function such as `mapInPandas` with an explicit output schema, after testing empty and null inputs and executor serialization on representative Spark data. Avoid collecting the table to the driver; grouped fitting is for bounded groups, not this partition-wise transformation.
:::

```oca-lab
{
  "id": "dbmlp-1-2b-pandas-api-branch",
  "type": "branch",
  "title": "Distribute the rolling feature transformation",
  "start": "partition",
  "nodes": {
    "partition": {
      "prompt": "The rolling-feature function operates independently on Spark partitions, but collecting the full table to pandas exhausts driver memory. Which implementation should be tested?",
      "choices": [
        {
          "label": "Use `mapInPandas` with an explicit output schema and test null, empty, and representative executor batches.",
          "verdict": "best",
          "outcome": "Python work runs on distributed partition batches with a checked contract",
          "explain": "The transformation is partition-wise, so a distributed pandas function avoids gathering the complete table on the driver. Schema and executor integration checks catch issues a local arithmetic test cannot.",
          "next": "groups"
        },
        {
          "label": "Call `toPandas()` first so the function can process the whole table in one DataFrame.",
          "verdict": "avoid",
          "outcome": "The original driver memory limit remains",
          "explain": "Collecting the full source to one process recreates the failure condition. A larger table can exceed driver memory even if the transformation itself is correct."
        }
      ]
    },
    "groups": {
      "prompt": "A separate fitting step trains one model per store and family. Group sizes vary widely and a few groups exceed worker memory. What should happen before that step runs?",
      "choices": [
        {
          "label": "Measure group sizes, define an approved bound or split strategy, then reconcile trained, skipped, and failed groups.",
          "verdict": "best",
          "outcome": "Group-level completion is checked explicitly",
          "explain": "Grouped fitting receives a complete group on a worker. Its memory requirement and output coverage must be verified separately from partition-wise feature transformation."
        },
        {
          "label": "Raise the batch limit and assume every group will finish.",
          "verdict": "avoid",
          "outcome": "Oversized groups and incomplete model coverage may remain hidden",
          "explain": "Increasing a limit does not establish that each group fits or that every expected group produced a model. Inspect the distribution and define an approved handling rule."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Collecting a full Spark table to pandas.** Let Spark distribute work and limit local conversion to task batches.
- **Using a grouped map for independent row work.** Avoid the shuffle and full-group memory requirement when there is no group dependency.
- **Treating `maxRecordsPerBatch` as a group-size limit.** Grouped data must be measured and controlled separately.
- **Returning inconsistent column names or types.** Validate the output against the declared schema.
- **Capturing large objects in a function closure.** Keep task inputs explicit and serializable.
- **Writing unguarded external side effects from retriable tasks.** Make writes idempotent and avoid per-row remote calls.
:::

:::exam-lens Exam focus
- Choose map, grouped map, or cogrouped map based on the input relationship.
- Compare Spark-native functions, pandas UDFs, and pandas Function APIs.
- Explain why Arrow improves transfer efficiency but does not remove local memory limits.
- Identify grouped-data skew and the requirement to declare an output schema.
- Verify custom functions at unit and pipeline integration levels.
:::

## Summary

- pandas Function APIs preserve Spark distribution while executing Python on pandas batches or groups.
- Select the API form that matches row, batch, group, or paired-group logic.
- A grouped function loads its full group into memory and can fail on skew.
- The returned DataFrame must conform to its declared schema.
- Keep closures serializable, functions deterministic, and side effects safe under task retries.
- Test function behavior locally and integration with representative Spark pipelines.
