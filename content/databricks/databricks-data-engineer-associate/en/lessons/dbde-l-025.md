---
id: dbde-l-025
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-opt-1
lang: en
title: Compare job durations with a useful historical baseline
summary: Separate a regression from changes in input volume, queueing, and startup.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/jobs/monitor
  title: Monitor Lakeflow Jobs
  checked: '2026-12-13'
  expect:
  - browse a history of runs for each job, and inspect the details of individual job
    runs
- url: https://docs.databricks.com/aws/en/admin/system-tables/jobs
  title: Jobs system table reference
  checked: '2026-12-13'
  expect:
  - job_task_run_timeline
  - full history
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
A regional retailer’s nightly order pipeline finishes late. The on-call engineer sees twice the normal source volume and an unusual queue delay. The change ticket asks whether a deployment caused a regression or whether operating conditions explain the run. The team needs a comparison that can be reproduced next week.
:::

## What you need to know

### Build a comparison set

A baseline is a group of comparable executions, not a remembered best time. One fast run may have processed less data, run on a different revision, or avoided a busy period. Compare the same job and task graph, equivalent source window, similar input volume, and comparable compute configuration. Separate scheduled increments from manual backfills because they perform different work. Record the sample size and time range alongside any median or percentile. A percentile estimated from very few runs is unstable and should be labeled accordingly.

The question is not only whether today’s run is slower. Determine whether the job did equivalent work under equivalent conditions. Record file count, bytes or rows, parameters, trigger type, deployed revision, and task durations. Where those values differ, segment the comparison or explain the difference. A central statistic such as median is less sensitive to a rare slow run than a minimum. A high percentile can support an alert threshold when there are enough observations, but it does not explain the cause.

### Choose the duration that answers the question

The Lakeflow Jobs Runs tab displays recent runs and their states. Its matrix view places task outcomes across run history. The run details page has Graph, Timeline, and List views. Graph displays task dependencies and details. Timeline helps identify task overlap and where time accumulated. A total run duration can rise because a task got slower, dependencies became more serial, a run waited in a queue, or compute took longer to start. Follow the evidence from the job total to the task and phase that changed.

For longer-term analysis, system tables can expose run and task activity timelines. Multi-task work should be analyzed at task granularity. Databricks documents that some duration columns in `job_run_timeline` only apply to single-task jobs created with legacy Jobs APIs. For non-legacy or multi-task runs, use `job_task_run_timeline`. A zero in a field that is not populated for that job shape does not mean that no time elapsed. Check the current table reference and available permissions before building a report.

Timeline data may contain multiple active periods per run or task. Aggregate those periods by identifiers before comparing. Parallel tasks overlap, so adding every task’s duration does not yield job wall-clock time. Keep end-to-end job duration and task effort as separate measures.

### Separate elapsed phases

Elapsed time can include queueing, cluster setup, task execution, and cleanup. The available breakdown depends on job type and API generation. Consult the current run UI and applicable schema rather than assuming every field has the same meaning. A report that labels all elapsed time as Spark runtime can direct an engineer to tune SQL when the job had not started executing.

Look for the pattern across several runs. If every task begins late, inspect scheduling, queueing, and workspace capacity. If setup expanded but task execution stayed steady, investigate compute startup and configuration. If one task’s execution duration rose, inspect that task’s input, logs, query profile, and code revision. If a downstream task is longer, check whether its upstream output volume or shape changed. A diagnosis should name the observed component before proposing a cause.

### Preserve a defensible conclusion

A useful incident note says what was measured and how the comparison was selected. For example: “The transform task’s median increased from 11 to 19 minutes across 12 comparable daily runs after revision abc123; input volume stayed within 5%.” This statement can be checked. “Spark is slow” cannot. Keep the run IDs, source window, query, and revision so another operator can reproduce the result. Mark deployment boundaries rather than silently mixing old and new behavior.

## How it works in practice

The engineer opens Jobs & Pipelines, selects the order job, and compares the delayed run in the Runs matrix. The run Timeline shows that ingestion started late, while transformation and publication durations are near their usual range. The input file count is 1.9 times the median. That evidence supports a larger-load explanation for part of the delay, but the queue interval remains abnormal and deserves a separate investigation.

When system tables are available, a task rollup can provide comparable evidence. Confirm the schema and permissions in the workspace before operationalizing this example.

```sql
SELECT workspace_id, job_id, run_id, task_key,
       SUM(period_end_time - period_start_time) AS active_seconds
FROM system.lakeflow.job_task_run_timeline
WHERE period_start_time >= current_timestamp() - INTERVAL 14 DAYS
  AND job_id = 123456789
GROUP BY workspace_id, job_id, run_id, task_key
ORDER BY run_id DESC, task_key;
```

The team exports the task durations with run parameters and input counts. It calculates median and p90 for daily incremental runs, displaying the number of observations and the time range. It does not combine these with manual backfills. When source volume returns to normal, the next run finishes near its baseline. The incident record therefore distinguishes a volume effect from the independently measured queue delay.

| Observation | Next evidence | Do not assume yet |
|---|---|---|
| Total rises, task times stable | Queue, setup, trigger, dependencies | Spark regression |
| One task rises at steady volume | Query profile, logs, revision, stage metrics | Whole job needs larger workers |
| Task and input volume rise together | Rows, files, bytes, source window | Code became less efficient |
| One run is a slow outlier | More comparable observations | Baseline should be reset |

The baseline should also preserve operational context such as a backfill flag, source watermark, and any maintenance window. These labels help prevent a report from comparing a normal day with a recovery event. If the team has few comparable runs, show the raw run list and describe the limitation instead of presenting a precise-looking threshold.

:::predict A job's total duration rose from 18 to 41 minutes on a day when input rows nearly doubled. Its task durations stayed near their 14-day median, while queue delay rose from 1 to 17 minutes. Should the team reset the runtime baseline or diagnose a Spark regression?
Neither conclusion follows from total duration alone. Separate queue delay from active task time and compare runs with similar input volume and trigger context. The evidence points to both increased volume and queueing, while stable task durations argue against a demonstrated Spark regression. Preserve the comparable-run count and source window in the incident record.
:::

:::warning Common pitfalls
- Comparing a backfill with a daily incremental run. Segment them by work type.
- Selecting the fastest prior run. Use a distribution and disclose its sample count.
- Adding parallel task durations to estimate wall-clock time. Use job duration for end-to-end timing.
- Treating an inapplicable zero duration field as evidence of no work. Check the job shape and schema.
- Calling all elapsed time execution time. Inspect queue and setup phases.
- Ignoring input size. Retain the workload volume and source window with each comparison.
:::

:::exam-lens Exam focus
- Compare current run duration with a baseline of similar executions.
- Distinguish job wall-clock duration from task-level activity in a multi-task run.
- Recognize queue, setup, execution, and cleanup as separate possible contributors.
- Select task timeline data for multi-task historical analysis where available.
- Support a regression finding with input, revision, configuration, and sample details.
:::

## Summary

- A useful baseline is a documented set of comparable runs.
- Job and task durations answer different operational questions.
- Multi-task analysis should use task-level timelines.
- Queueing and startup can extend elapsed time without slowing Spark execution.
- Record sample size, period, input volume, and revision.
- Use the changed component to choose the next diagnostic surface.
