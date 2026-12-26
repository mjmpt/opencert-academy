---
id: dbmlp-l-1.2
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.2]
lang: en
title: Scale training across rows and groups
summary: Choose Spark ML or pandas Function APIs for distributed training, and control memory and skew when each group needs its own model.
origin: ai-draft
sources:
  - url: https://www.databricks.com/learn/certification/machine-learning-professional
    title: Databricks Certified Machine Learning Professional
    checked: '2026-12-19'
    expect: ["Databricks Certified Machine Learning Professional"]
  - url: https://docs.databricks.com/aws/en/pandas/pandas-function-apis
    title: pandas function APIs
    checked: '2026-12-19'
    expect: ["pandas function APIs", "Grouped map"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A retailer trains one demand model for each store and product family. A single pandas process runs out of memory, while a single global model misses local patterns. The data team must parallelize the group work without sending a large group to a worker that cannot hold it.
:::

## What you need to know

### Match the API to the shape of the work

Spark ML is designed for transformations and estimators that operate on Spark DataFrames. Its stages can process a large dataset across the cluster without first collecting the full dataset into one Python process. Use a Spark ML estimator when its algorithm and feature contract fit the problem. A distributed algorithm still has driver work, shuffles, and model-specific limits, so measure the full job rather than assuming every stage scales linearly.

Pandas Function APIs let a Python function consume and return pandas objects while Spark distributes the surrounding work. They are useful when the modeling library expects pandas or NumPy inputs, or when each entity needs an independent estimator. The Spark plan partitions and routes rows, Arrow transfers batches between the JVM and Python, and the function performs the local computation. This approach distributes many local fits. It does not turn one pandas fit into a distributed algorithm.

Use the grouped map pattern when each group can be trained independently. A `groupBy(...).applyInPandas(...)` function receives a pandas DataFrame for a group and returns a pandas DataFrame with a declared Spark schema. That can suit per-store forecasts, per-customer calibration models, or per-region anomaly thresholds. It is not the right tool when the intended model is one global model trained from all rows. In that case, grouping changes the statistical problem.

### Treat grouping keys as a modeling decision

The grouping key defines which observations share model parameters. A model per store may capture local behavior, but it can be unstable for stores with little history. A model per product family may have more examples, but it can blur differences between stores. Check the count distribution by key before selecting the grouping. Consider minimum sample rules, a shared fallback model, or a hierarchy where a local model is used only when evidence supports it.

The key must also be present in the returned rows if downstream consumers need to associate predictions with the entity. The declared output schema is part of the function contract. Names and types returned by pandas must match that schema. Keep identifiers as identifiers, and avoid changing a numeric value to a string in one branch of the function.

### Understand shuffle and memory costs

Grouped map execution shuffles rows so that each group can be processed together. That shuffle costs network and disk I/O. More importantly, all rows for one group must fit in memory when the function runs. Spark's usual Arrow batch limit does not split a group into safe independent chunks for `applyInPandas`. A few oversized groups can cause executor memory failures even when the average group is small.

Inspect group sizes and skew before launching training. If one entity has millions of rows, repartitioning by the same key does not make that group smaller. It still must be delivered to one group function invocation. Possible responses include changing the model design, splitting the entity into meaningful independent subgroups, sampling or windowing with an explicit modeling justification, or using an algorithm that can train incrementally or distribute within a group. Do not silently truncate the large group.

### Keep Python work bounded and repeatable

The function can be retried if a task fails. It should therefore avoid untracked side effects such as writing to a shared path with a fixed filename or sending notifications. Return fitted parameters or predictions as rows, or write durable outputs in a separately designed job stage. Keep random seeds explicit when the estimator supports them, and log the library and configuration used for reproducibility.

Do not create a cluster-wide model registry client or a remote experiment run for every row. The unit of work should be the group or a model training job, not an individual record. Capture errors with the entity key and a clear reason. Decide whether one invalid group should fail the full job, be quarantined for review, or use a defined fallback. The policy must preserve coverage and make the exceptions visible.

| Approach | Work distributed by Spark | Local function memory | Suitable case |
|---|---|---|---|
| Spark ML estimator | Rows and algorithm stages, as supported by estimator | Depends on algorithm and partition work | One model over a large DataFrame |
| `applyInPandas` grouped map | Groups assigned to tasks after a shuffle | Full current group must fit | Many independent group models |
| Single-node pandas | None unless the caller adds parallel work | Entire input commonly resides on one process | Small data or a local prototype |

## How it works in practice

The retailer has `store_id`, `family`, `week`, and `units`. The team first measures group sizes, then fits a small scikit-learn estimator for each adequately sized store and family pair. The example uses a deterministic local function and explicit output schema. It omits production model selection details because those depend on the target and scoring horizon.

```python
from pyspark.sql.types import StructType, StructField, StringType, DoubleType, LongType

output_schema = StructType([
    StructField("store_id", StringType(), False),
    StructField("family", StringType(), False),
    StructField("rows_used", LongType(), False),
    StructField("mean_units", DoubleType(), False),
])

def fit_group(pdf):
    # pandas receives one complete store and family group.
    if len(pdf) < 20:
        return pdf.iloc[0:0][["store_id", "family"]].assign(
            rows_used=[], mean_units=[]
        )
    return pdf.iloc[0:1][["store_id", "family"]].assign(
        rows_used=[len(pdf)], mean_units=[float(pdf["units"].mean())]
    )

group_results = weekly.groupBy("store_id", "family").applyInPandas(
    fit_group, schema=output_schema
)
```

This example records a simple group statistic to show the input and output contract. A real forecast function would fit the chosen estimator, define how it forecasts future weeks, and return model outputs in a stable schema. Before fitting, the team checks the distribution of group counts and identifies outliers. After the run, it reconciles the number of eligible groups, trained models, skipped groups, and failures. It does not assume that a completed Spark action means every expected group produced a model.

For a single global model, the team instead assembles a distributed feature DataFrame and fits a supported Spark ML estimator. It compares training time, metric quality, and scoring constraints on representative data. If a Python-only algorithm is required, the team checks whether it supports distributed execution or whether the training data can safely fit on each worker. The API choice follows the algorithm's execution model, not just the language used in the notebook.

:::predict Most store-family groups contain fewer than 20 rows, but one group is far larger than the rest and a single pandas process runs out of memory. What should the team verify before using grouped Python fitting?
Measure the group-size distribution and define a bound for worker memory. Handle, split, or exclude oversized groups under an approved data rule, then reconcile eligible, trained, skipped, and failed groups. A completed Spark action does not prove every group produced a model.
:::

:::warning Common pitfalls
- **Using grouped map for a global model.** Grouping creates separate local inputs. Keep one dataset when the intended model is global.
- **Assuming Arrow batch settings bound group memory.** Measure maximum group size because a group is materialized together.
- **Looking only at average rows per group.** Inspect percentiles and the largest keys for skew.
- **Ignoring small groups.** Define a minimum-data rule and a visible fallback or exception path.
- **Writing side effects from retriable task code.** Return results and persist them through a controlled output stage.
- **Returning columns that disagree with the schema.** Validate names, order where relevant, nullability, and data types.
:::

:::exam-lens Exam focus
- Select Spark ML when a distributed estimator and DataFrame pipeline match the workload.
- Select pandas Function APIs when a Python function can run on bounded partitions or independent groups.
- Explain why group-specific fitting shuffles data and requires one group to fit in memory.
- Identify skew and insufficient samples as risks of per-group training.
- Compare a global distributed model with many independent local models by their statistical goal as well as runtime.
:::

## Summary

- Spark ML distributes supported transformations and model algorithms over DataFrames.
- Pandas Function APIs execute Python pandas functions within distributed Spark plans.
- Grouped `applyInPandas` is useful for independent models, but each complete group must fit in worker memory.
- Group keys determine model boundaries and should reflect a defensible business and statistical choice.
- Measure skew, define small-group handling, and reconcile trained, skipped, and failed groups.
- Keep task functions deterministic and free of uncontrolled external side effects.
