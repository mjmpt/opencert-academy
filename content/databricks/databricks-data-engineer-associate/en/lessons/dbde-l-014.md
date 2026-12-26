---
id: dbde-l-014
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-5
lang: en
title: Tune Spark with measured evidence
summary: Tune Spark with measured evidence.
origin: ai-draft
sources:
- url: https://docs.databricks.com/gcp/en/optimizations/aqe
  title: Adaptive query execution
  checked: '2026-12-13'
  expect:
  - Most workloads don’t need to change the defaults
  - compare the current or final plan with the initial plan
- url: https://docs.databricks.com/aws/en/lakehouse-architecture/performance-efficiency/best-practices
  title: Performance efficiency best practices
  checked: '2026-12-13'
  expect:
  - Use adaptive query execution
  - Dynamically coalesces partitions after shuffle exchange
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
A subscription analytics team sees a 42-minute nightly customer rollup. A recent code change added a join and made the run slower, but the engineer is asked to tune Spark settings before the reporting deadline. The useful response is to locate the expensive stage, test one defensible change, and compare the same workload under controlled conditions.
:::

## What you need to know

### Diagnose before changing configuration
A Spark application is a graph of transformations and actions. Narrow transformations can be pipelined within a stage. Joins, aggregations, and repartitioning often require a shuffle, where data moves across executors. The Spark UI and query profile expose stage duration, input and shuffle bytes, task counts, spill, and task duration distribution. Start with the slowest stage and compare task durations. A few much slower tasks suggest skew; many tiny tasks can indicate excessive partition overhead; large shuffle and spill may indicate a large intermediate data set or insufficient memory for the chosen plan.

Do not infer a cause from total wall time alone. Startup, queueing, file listing, source reads, and writes can dominate. Compare the same job definition, input range, compute configuration, and concurrency. Keep a baseline with run duration and stage metrics. Change one variable at a time, repeat enough runs to distinguish a stable improvement from ordinary variation, and record both runtime and cost-relevant compute time. An optimization that reduces one stage but increases total time is not a win.

### Adaptive Query Execution
Adaptive Query Execution (AQE) can revise parts of a physical plan using runtime statistics. Databricks documents adaptive join changes, partition coalescing, skew handling, and empty relation propagation. AQE is enabled by default for the documented configuration. It can reduce excess shuffle partitions after data size becomes known and can handle some skewed shuffle joins. Inspect the final plan to see whether it changed the join strategy or contains a coalesced shuffle reader. AQE does not make every poor query efficient, and the documentation notes that it does not reorder joins at runtime.

`spark.sql.shuffle.partitions` controls the default number of partitions for shuffle operations. The documented default is 200, and setting it to `auto` enables auto-optimized shuffle for the supported workloads. Avoid copying a value from a different cluster or dataset. A high count can create many small tasks; a low count can produce large tasks and poor parallelism. AQE may coalesce partitions, so examine the final plan and task sizes before forcing a static count. Structured Streaming has checkpoint-related constraints on changing this setting between restarts, so do not transfer a batch tuning recipe to a stateful stream without checking the relevant documentation.

### Query shape matters
Filter early when the filter can reduce data read or shuffled. Project only needed columns before wide joins. Confirm join keys have compatible types and that the join does not multiply rows due to duplicate keys on the dimension side. A broadcast hint can avoid shuffling a small relation when appropriate, but broadcasting a relation that is not actually small can exhaust executor memory. Statistics and actual row counts help distinguish a bad join strategy from a slow source.

Partitioning is a storage layout choice as well as a processing choice. Excessive table partitions create small files and metadata overhead. Databricks performance guidance cautions against partitioning smaller tables and recommends considering expected data volume per partition. Do not repartition every DataFrame by habit. Use repartitioning when it improves a measured downstream operation or output distribution, and remember it itself can trigger a shuffle.

Caching is useful when the same expensive DataFrame is reused. It consumes memory and can evict useful data, so persist only after identifying repeated computation and unpersist when finished. Photon and compute sizing can matter, but first compare plans and stage metrics so a larger cluster does not merely mask a query defect. A larger cluster can increase parallelism while leaving serial work, skew, or excess data movement unchanged.

## How it works in practice

Capture a baseline run for the same date range and record total duration, input rows, shuffle bytes, spill, and the slowest stage. In the analytics case, the query profile shows that a join stage accounts for most elapsed time and several tasks process far more rows than the median. That evidence points to skew or join shape rather than a need to increase every Spark setting. Check duplicate keys in the joined dimension, filter columns that are not needed, and confirm the join condition is selective.

```python
# Inspect the planned operations before executing the action.
rollup.explain("formatted")

# Record the configuration used for a controlled comparison.
print(spark.conf.get("spark.sql.shuffle.partitions"))
print(spark.conf.get("spark.databricks.optimizer.adaptive.enabled"))
```

Run the same input with the baseline configuration, then test one change such as `spark.sql.shuffle.partitions=auto` where supported. Compare the final physical plan and stage metrics. The AQE documentation describes looking for a `CustomShuffleReader` with `Coalesced` to confirm partition coalescing. A final plan with a skew-aware sort merge join can show that adaptive skew handling applied. Preserve the plan and run identifiers in the change record so another engineer can repeat the comparison.

| Symptom in metrics | Possible cause to investigate | Evidence to compare |
|---|---|---|
| Few very long tasks | Skewed keys or uneven input | Task duration and partition sizes |
| Many short tasks | Excessive partitions or tiny files | Task count, bytes per task, scheduler overhead |
| High shuffle and spill | Wide join or aggregation | Shuffle read/write, spill, physical plan |
| Runtime grows with source scan | Too much input or poor pruning | Input files, bytes read, filter placement |

Do not disable AQE as a first response. The documented defaults enable several adaptive features, and Databricks says most workloads do not need configuration changes. If a static setting is justified, record the reason, runtime scope, and rollback value. Rerun after the change under comparable cluster load. Confirm output row counts and checksums as well as speed; a faster query with altered join semantics is a failed optimization. Where compute type, Photon, or autoscaling changes, treat those as separate experiments so results remain attributable.

:::predict One task reads far more records than its peers and ends long after the rest. Would doubling every executor be the first experiment?
Compare key frequencies, shuffle bytes and spill for the slow partition. Test a targeted distribution change on the same input and compare the longest task as well as total runtime.
:::

:::warning Common pitfalls
- **Tuning from total runtime alone.** Inspect stage and task evidence to locate the bottleneck.
- **Changing several variables together.** Keep experiments attributable by changing one setting at a time.
- **Assuming AQE reorders joins.** Collect useful statistics and inspect the chosen plan when join order matters.
- **Forcing a shuffle count before checking AQE.** Review the final plan and actual partition sizes first.
- **Broadcasting an oversized relation.** Verify its size and join type before applying a hint.
- **Calling a faster run successful without checking results.** Compare row counts and correctness alongside performance.
:::

:::exam-lens Exam focus
- Read stage metrics to distinguish skew, excess tasks, shuffle pressure, and input volume.
- Explain what AQE can adapt at runtime and what requires statistics or query changes.
- Select a controlled measurement approach for a Spark configuration change.
- Recognize the role of shuffle partitions and adaptive coalescing.
- Recheck output correctness after optimizing runtime.
:::

## Summary

- Establish a repeatable baseline before changing Spark configuration.
- Use the query plan and stage metrics to locate the bottleneck.
- Treat shuffle partitions as a workload setting and inspect adaptive query execution behavior.
- Change one factor at a time and compare equivalent runs.
- Verify result correctness and resource use after tuning.
