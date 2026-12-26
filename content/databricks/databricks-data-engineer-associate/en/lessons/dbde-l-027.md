---
id: dbde-l-027
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-opt-3
lang: en
title: Diagnose skew, shuffle, and spill from stage metrics
summary: Read task and stage metrics to distinguish skew, data movement, spill, and low parallelism.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/optimizations/spark-ui-guide/long-spark-stage
  title: Diagnosing a long job in Spark
  checked: '2026-12-13'
  expect:
  - Shuffle Read
  - number of tasks
- url: https://docs.databricks.com/aws/en/optimizations/spark-ui-guide/long-spark-stage-page
  title: Skew and spill
  checked: '2026-12-13'
  expect:
  - Summary Metrics
  - Peak Execution Memory
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A subscription analytics job has doubled in duration after a customer migration. The longest Spark stage reports a small number of tasks taking far longer than the rest, substantial shuffle read, and nonzero disk spill. The data team needs to distinguish skew from broad resource pressure before changing the join or increasing the cluster.
:::

## What you need to know

### Start at the slowest stage

The Spark UI exposes jobs, stages, and task-level behavior. Begin with the job timeline, identify the job that dominates runtime, and open its longest stage. Review input, output, shuffle read, shuffle write, and task count. These values narrow the investigation. A long stage with one task has little parallelism. High shuffle points toward data movement such as joins or aggregations. Large input or output may indicate I/O pressure. A stage duration alone does not identify which pattern applies.

The task count is important because Spark distributes stage work among tasks. If a stage has only one task, other cores cannot divide that stage’s work. If it has many tasks but a few take much longer, compare task duration metrics. A median or 75th percentile near the minimum with a much larger maximum suggests an uneven tail. Inspect the distribution and data sizes rather than relying on one task’s wall time.

### Recognize skew and spill

Skew occurs when a small number of partitions contain much more work than the others. In stage Summary Metrics, compare maximum task duration with the 75th percentile. Databricks documentation says a maximum at least 50% higher than the 75th percentile may indicate skew. It is an investigative clue, not proof by itself. A few dominant keys, uneven file sizes, or a partitioning choice can create this shape. When applicable, Adaptive Query Execution can split skewed partitions for certain shuffle joins, subject to its size thresholds and join behavior. Confirm the physical plan and query details before changing thresholds. Salting keys or pre-aggregating can be appropriate when the key distribution is understood.

Spill occurs when execution memory is insufficient for work such as shuffles, joins, sorts, or aggregations, so Spark writes intermediate data to disk. Spill metrics and peak execution memory help determine whether it is present. Spill may make a stage slower, but it does not prove that simply adding memory is the best correction. The query might process unnecessary rows or columns, use too few shuffle partitions, or produce large intermediate data. Reduce the amount of data when possible and consider automatic shuffle partitioning where supported.

### Interpret shuffle as data movement

Shuffle transfers data between executors so rows can be regrouped for operations such as joins and aggregations. A high shuffle read or write measurement indicates substantial movement, not automatically a bug. Compare those values with the previous run and the input size. A new customer can change key distribution or volume. A join can also shuffle because its partitioning requires matching keys across workers. Inspect the query plan, join type, and stage boundaries to understand why that exchange exists.

If shuffle is excessive, filter earlier, project only needed columns, aggregate before joining when semantically valid, or address partition sizing. Databricks recommends setting `spark.sql.shuffle.partitions=auto` so Spark can choose partition counts based on the query plan and input size. Configuration changes should be evaluated with repeatable measurements. A lower task count can increase per-task memory pressure, while too many tiny partitions can add scheduling overhead.

### Test one hypothesis at a time

Use a controlled comparison. Keep the source window and code revision fixed while changing a single relevant parameter, or compare the before and after runs with the same input snapshot. Record stage duration, task distribution, shuffle bytes, spill, and output correctness. If skew is the signal, test key distribution and AQE behavior. If spill dominates, reduce intermediate data or test a suitable memory-to-core configuration. If shuffle dominates evenly across tasks, inspect the plan and partition strategy. Preserve correctness checks because a performance shortcut that changes join semantics is not an optimization.

Avoid tuning the whole cluster before locating the bottleneck. More workers may help a broadly parallel workload but may not fix a single oversized partition. More memory can help spill, but not a skewed key that funnels work to one task. Each intervention should correspond to observed metrics and be measured again.

## How it works in practice

The team opens the cluster’s Spark UI, selects Jobs, and finds the longest job. Its longest stage has 480 tasks. Most finish in about 40 seconds, while the maximum is 112 seconds. The 75th percentile is 43 seconds, making the tail materially larger. Shuffle read is 1.8 TB and the stage reports spill. The team checks the join key distribution and finds that a small number of migrated enterprise accounts own a disproportionate share of events.

They verify that the operation is a shuffle join and inspect the query plan. They test the existing AQE behavior on a representative, reproducible input, then compare stage metrics and row counts. If the heavy keys remain problematic, the team evaluates a documented skew-handling strategy such as salting, with a two-stage aggregation that preserves the intended result. They also reduce unused columns before the join. They avoid applying a blanket cluster increase because the evidence indicates a long tail concentrated in a few partitions.

| Metric pattern | Likely direction | Confirm with |
|---|---|---|
| Maximum task far above 75th percentile | Possible skew | Key distribution and partition sizes |
| Nonzero spill with large intermediate work | Memory pressure during execution | Spill statistics, peak memory, query plan |
| High shuffle across many tasks | Data exchange dominates | Join or aggregation plan and shuffle bytes |
| One task in a long stage | Limited parallelism | Stage task count and upstream partitioning |
| Large input with balanced tasks | Read throughput or expected volume growth | Input bytes, files, filtering and I/O |

:::predict Spark UI shows 480 tasks in the longest stage: most finish in about 40 seconds, the maximum is 112 seconds, p75 is 43 seconds, shuffle read is 1.8 TB, and spill is reported. A few migrated enterprise accounts own most events. Which hypothesis should be tested before increasing the whole cluster?
Test key skew in the shuffle join. Inspect key distribution and partition sizes, then compare a representative run with the existing AQE behavior and correctness checks. The long tail and concentrated account keys point to uneven partitions; a blanket worker increase may not help one oversized partition. Measure stage metrics and row counts before choosing a documented skew-handling change.
:::

:::warning Common pitfalls
- Treating a long stage as sufficient evidence of skew. Compare task duration distribution.
- Reading nonzero spill as an automatic instruction to add workers. Inspect memory and intermediate data.
- Changing shuffle partitions without a measured before-and-after run. Record task count, bytes, and duration.
- Assuming AQE repairs every skewed join. Check join type, plan, and skew thresholds.
- Ignoring input changes. Compare rows, files, and key distribution with the baseline.
- Optimizing runtime without validating row counts and join semantics. Keep correctness checks in the experiment.
:::

:::exam-lens Exam focus
- Locate the longest job and stage in the Spark UI.
- Interpret task count, task duration percentiles, input, output, and shuffle metrics.
- Recognize skew from a small task tail and spill from disk metrics.
- Match diagnostic actions to skew, memory pressure, shuffle, or limited parallelism.
- Change one factor and remeasure performance and output correctness.
:::

## Summary

- Stage duration needs task and I/O context before it points to a cause.
- A long maximum task relative to the 75th percentile can indicate skew.
- Spill records intermediate data written to disk under memory pressure.
- Shuffle metrics describe data movement, often for joins and aggregations.
- Select an intervention that matches the measured pattern.
- Repeat the run on comparable data and verify the result.
