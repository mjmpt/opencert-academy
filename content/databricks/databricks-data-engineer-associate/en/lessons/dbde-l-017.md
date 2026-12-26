---
id: dbde-l-017
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-jobs-1
lang: en
title: Coordinate retries, branches, and loops in Lakeflow Jobs
summary: Handle transient failures and route work according to task values without
  confusing retries with business control flow.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/jobs/control-flow
  title: Control the flow of tasks within Lakeflow Jobs
  checked: '2026-12-13'
  expect:
  - Retries specify how many times a particular task should be re-run
  - Run if conditional tasks
- url: https://docs.databricks.com/gcp/en/jobs/tasks/if-else
  title: Add branching logic to a job with the If/else task
  checked: '2026-12-13'
  expect:
  - Use the If/else condition task to add boolean conditional logic to task graphs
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
A food distributor receives files from several depots each morning. A temporary warehouse API timeout sometimes interrupts ingestion, while a validation task determines whether the daily batch is complete enough to publish. The operations team wants transient errors retried, invalid batches routed to a quarantine process, and each depot handled with the same transformation logic.
:::

## What you need to know

### Retries address transient task failures

A retry policy controls how many times a task can be run again after an error. It is useful when a failure may clear without changing code or input, such as a transient service interruption. Retrying is not a substitute for diagnosing deterministic errors. A malformed SQL statement will usually fail again, and repeated attempts consume time and compute without improving the result.

For most job configurations, task retries are not enabled by default. Configure the policy deliberately on tasks where recovery is appropriate. A timeout applies to each retry when both a timeout and retries are configured. This means the total elapsed time can exceed one timeout interval. Include retries in the operational budget and notifications, especially when downstream publication has a delivery deadline.

Retry safety depends on task behavior. If a task appends records before failing, another attempt may duplicate those rows. Use idempotent writes, such as a controlled overwrite or merge keyed by stable identifiers, where repeated execution is possible. Lakeflow Jobs does not make arbitrary task code idempotent for you. For a task with external side effects, determine whether the target system supports an idempotency key or a safe reconciliation step.

### Branch on a value, not just a failure state

An If/else task evaluates a condition based on a task value, job parameter, or dynamic value. The condition routes execution along a true or false dependency. Use this when a task completes successfully but its result determines the appropriate next action. For example, a validation notebook can publish a `valid_row_count` value, and a branch can decide whether to promote the batch or send it for review.

An If/else condition is distinct from a Run if dependency. A condition task compares a value using supported operators such as equality or greater-than. Run if dependencies instead select downstream execution based on upstream task outcomes, such as all succeeded or at least one failed. Choose based on what drives the decision: data or parameter value, versus task completion status.

The upstream task must produce the value in the form expected by the condition. Task values are represented in the job environment as strings, including booleans serialized as `true` or `false`. A mismatch in type or formatting can make a condition fail to evaluate. Inspect the expression evaluation details in the run UI when a branch behaves unexpectedly. An upstream value task that is disabled can cause the If/else task to fail.

### Use For each for repeated parameterized work

A For each task runs a nested task for a series of input values. This is useful when independent depots, partitions, or tenant identifiers share the same transformation. The outer task defines the collection; the nested task receives a different parameter for each iteration. This avoids copying nearly identical task configurations and makes a consistent fix easier to apply.

Looping does not remove the need to reason about concurrency, shared outputs, and failures. If iterations write to the same target without isolation, parallel execution can introduce conflicts or duplicate output. Ensure each iteration has a clear input and output boundary, or serialize the work when ordering matters. The loop input must be available to the job, and an upstream task that supplies it cannot be disabled.

## How it works in practice

The distributor’s workflow has a `discover_depots` task that returns a collection of depot codes. A For each task invokes a parameterized notebook for each code. The notebook reads the depot partition and writes an idempotent result keyed by source record ID. A separate quality task sets a task value called `batch_valid`. The branch sends valid data to publication and invalid data to quarantine.

In the Jobs editor, configure retries on the ingestion task for a small, bounded number of attempts that matches the API’s transient failure pattern. Keep retries off the deterministic validation branch unless rerunning it is safe and useful. Configure the If/else task to read the validation task value and test its expected string value. Add one downstream task to the true branch and one to false. Verify the dependencies visually before saving.

An illustrative workflow shape is:

```text
discover_depots
  -> for_each_depot
       -> ingest_depot (retry policy)
  -> validate_batch (sets batch_valid)
       -> if_else_batch_valid
            true  -> publish_daily
            false -> quarantine_and_alert
```

The actual task graph must express all required dependencies. If validation needs every depot ingestion result, make that dependency explicit so it does not start after only one iteration or unrelated task. Confirm how the selected task types and For each nesting are represented in the workspace version before deploying. The diagram describes intent, not a JSON or YAML job definition.

For incident response, inspect the run details and identify whether the failure is transient, deterministic, or caused by bad input. A retry may recover a timeout. It should not be used to hide a validation failure. When a branch routes a batch to quarantine, retain enough run metadata to correlate the rejected batch with its input and downstream notification. Do not retry publication blindly if the publish task can produce duplicate external reports.

| Mechanism | Decision input | Main purpose | Example |
|---|---|---|---|
| Retry policy | Task error | Recover from transient task failure | Retry an interrupted API read |
| If/else task | Boolean or compared value | Select a business path | Publish only when validation is true |
| Run if dependency | Upstream task outcome | Run cleanup or failure handling | Notify when any parent failed |
| For each task | Collection of parameters | Repeat one nested task | Process each depot code |

:::predict One depot fails after other branches have written their results. Can the operator repeat the entire loop safely?
Inspect the write boundary and completed depot keys first. Retry the failed unit when dependencies allow, or use repeatable writes that recognize completed units. Reconcile all required depots before publication.
:::

:::warning Common pitfalls
- Retrying every failure without classification. Restrict retries to failures likely to clear and alert on persistent failure.
- Assuming retry settings are enabled by default. Inspect and configure the task policy explicitly.
- Ignoring duplicate side effects. Design writes to be safe when a task starts again from the beginning.
- Using an If/else task to inspect task success. Use a Run if dependency when the decision is based on task outcomes.
- Comparing a task value using the wrong representation. Verify the value and expression evaluation in run details.
- Looping over inputs that write to a shared target concurrently. Partition outputs or control concurrency and ordering deliberately.
:::

:::exam-lens Exam focus
- Decide when bounded retries help with transient errors and recognize that they do not make a task idempotent.
- Distinguish value-based If/else conditions from outcome-based Run if dependencies.
- Use task values or job parameters to direct a branch.
- Apply For each to repeated work with different parameters for a nested task.
- Trace dependencies so validation and recovery tasks run after the work they require.
:::

## Summary

- Retries repeat failed tasks according to an explicit policy.
- Task code must handle repeated execution safely.
- If/else chooses a path using a value, while Run if uses upstream outcomes.
- For each applies one nested task to multiple parameter values.
- Inspect the task graph and run evaluation details during change review and troubleshooting.
