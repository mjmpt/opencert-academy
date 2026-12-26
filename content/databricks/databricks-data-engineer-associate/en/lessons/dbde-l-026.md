---
id: dbde-l-026
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-opt-2
lang: en
title: Find blockers and failures in Lakeflow Jobs runs
summary: Use job status, task graphs, timelines, and run history to trace execution
  problems.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/jobs/monitor
  title: Monitor Lakeflow Jobs
  checked: '2026-12-13'
  expect:
  - browse a history of runs for each job, and inspect the details of individual job
    runs
- url: https://docs.databricks.com/aws/en/jobs/repair-job-failures
  title: Troubleshoot and repair job failures
  checked: '2026-12-13'
  expect:
  - failed task
  - matrix view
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
A finance team’s weekday close job reports “Succeeded with failures,” but the ledger extract is missing. The run contains several parallel validation tasks and a final publish task. An alert includes only the job name, so the responder must find the failed task, determine what was blocked, and decide whether a repair is safe.
:::

## What you need to know

### Read job outcome and task outcome separately

A job run is an orchestration result over a task graph. Databricks determines overall success based on its leaf tasks, which are tasks with no downstream dependencies. A job can therefore show “Succeeded with failures” when some intermediate task failed but all leaf tasks succeeded. A failed task can also cause dependent tasks to be skipped. The job-level label is a useful summary, but it does not tell you which data product was produced or which task failed.

Open the run details and inspect the graph or matrix. The Graph view shows dependencies and lets you select a task for its status, duration, source, cluster, metrics, and logs. Timeline shows task ordering and overlap, which helps find blockers and long-running branches. List view supports filtering and sorting by status or duration. These views support different investigations. Use the graph to understand dependency structure, timeline to see elapsed flow, and task details for error output.

Statuses matter. A downstream task skipped because a predecessor failed is not the same as a task that ran and returned an error. A canceled or timed-out job also differs from a failed task. Check the termination details, error code, and run parameters. When investigating a partial failure, begin at the first failing task in dependency order, then inspect downstream tasks and leaf outcomes. A downstream missing output may be a consequence rather than the original fault.

### Use task history to find patterns

One failed attempt may reflect a transient source outage, an invalid parameter, a permission change, or a code defect. The task’s run history lets the responder compare successful and unsuccessful attempts. Check whether the task has failed repeatedly, whether the same upstream dependency was late, and whether the failure began after a revision. The run history provides context, but it does not replace reading the error and verifying the affected data.

The Runs interface retains recent history for a limited period, so export records or logs when the team needs a longer operational record. For longer-term failure analysis, system tables can support trends by job, task, and termination condition. Ensure the reporting identity has the needed permissions and that the table fields match the workload type. Never infer a root cause from a failure-rate chart alone.

### Repair only after understanding effects

Lakeflow Jobs provides repair workflows for failed runs. Before repairing, identify which tasks will rerun, whether upstream outputs are durable, and whether writes are idempotent. A task that appends without deduplication may create duplicate rows if repeated. A downstream publish task may safely rerun if it overwrites a partition or uses a transactionally safe merge, but that behavior must be confirmed from the implementation. A repair operation is not a substitute for validating output correctness.

When a failed task depends on an external system, verify that the source is available and the input is stable. If the underlying issue is a bad parameter or revoked permission, a repair with identical settings will likely fail again. Correct the cause through the normal change process, then repair or rerun according to the job’s data semantics. Preserve the original run ID and the repaired attempt for the incident record.

### Establish what “blocked” means

A task can wait because a dependency has not completed, because compute is not ready, or because it has not been scheduled. Timeline and task details help distinguish these conditions. A long blank interval between a predecessor and a task may point to a dependency or scheduling delay. A task that starts quickly and then runs slowly points elsewhere. Compare the affected task’s start time, duration, state, and cluster details with prior successful runs. Do not equate an idle interval with a slow Spark stage.

## How it works in practice

The responder opens Jobs & Pipelines, selects the finance close job, and opens the failed run from the Runs tab. In the Graph view, two validation branches completed, one reconciliation task failed, and the final publish node is skipped. The failed task’s log shows an access error for the governed source table. Its run history shows that the previous day’s execution used the same code and succeeded, while today’s run uses a changed run-as identity.

The responder verifies the identity change in the approved audit trail and confirms the principal lacks the needed table privilege. The team restores the intended job identity through its reviewed configuration. Before repair, they confirm that reconciliation writes with a merge keyed by source transaction ID, so repeating it will not duplicate the target rows. They repair the failed portion, inspect the task outcomes and output count, and then confirm that the publish leaf task succeeded. The incident note records both the initial failure and repaired run, rather than overwriting the original diagnosis.

| Signal | Interpretation to test | Useful next view |
|---|---|---|
| Failed task, downstream skipped | Dependency consequence may exist | Graph and first failing task logs |
| “Succeeded with failures” | Some tasks failed but leaf tasks succeeded | Graph plus required output validation |
| Long wait before task starts | Dependency, queue, or scheduling delay | Timeline and task start details |
| Task starts then runs long | Workload or compute performance issue | Task details and Spark UI |
| Repeated failure after repair | Cause may remain or inputs may be unstable | Error details, parameters, task history |

Capture the run’s trigger and parameters with the task error. Identical code may behave differently when a source date, identity, or optional branch parameter changes.

:::predict In the finance close run, two validation branches succeeded, reconciliation failed with a source-table access error, and publish was skipped. The prior run used the same code but a different run-as identity. What should the responder verify before repairing or rerunning the job?
Check the approved audit trail for the identity change and inspect that principal's source-table privileges. Restore the intended identity through reviewed configuration, then verify the reconciliation write semantics and whether repeating it is safe. Preserve the failed run ID, repair only the affected portion, and confirm the publish task and output before reporting recovery.
:::

```oca-lab
{
  "id": "dbde-026-failed-task-branch",
  "type": "branch",
  "title": "Repair the failed finance close task",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "Reconciliation failed with a source-table access error; validations succeeded and publish was skipped. The run-as identity changed since yesterday. What should the responder inspect first?",
      "choices": [
        {
          "label": "Verify the identity change in the audit trail and check that principal's required table privilege.",
          "verdict": "best",
          "outcome": "The diagnosis follows the failing operation and changed identity",
          "explain": "The source access error and changed run-as identity provide a specific hypothesis. Confirm both through approved audit and grant evidence.",
          "next": "repair"
        },
        {
          "label": "Increase the cluster size and rerun the entire job to clear the failed state.",
          "verdict": "avoid",
          "outcome": "The access denial remains unexplained",
          "explain": "The first failing operation is an authorization error, not evidence of insufficient compute. Scaling and repeating every task can add risk without restoring the missing privilege."
        }
      ]
    },
    "repair": {
      "prompt": "The intended identity is restored. Reconciliation uses a merge keyed by source transaction ID. How should the recovery be verified?",
      "choices": [
        {
          "label": "Repair the failed portion, inspect task outcomes and output count, and confirm the publish leaf succeeded.",
          "verdict": "best",
          "outcome": "Recovery evidence covers the repaired data path",
          "explain": "The merge key supports a safe repeat only after its semantics are confirmed. Keep the original run ID and verify downstream publication rather than inferring success from a repair command."
        },
        {
          "label": "Overwrite the original incident details with the new successful run status.",
          "verdict": "avoid",
          "outcome": "The initial failure and repair trail are lost",
          "explain": "The incident record should preserve both the failed run and repaired attempt so operators can review the cause and outcome."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating the job status as proof that every task succeeded. Inspect task states and required outputs.
- Starting diagnosis at the final skipped task. Find the earliest failure in dependency order.
- Repairing without checking write idempotency. Confirm duplicate and overwrite behavior first.
- Repeating a failed run with unchanged permissions or parameters. Correct the underlying condition.
- Confusing a waiting task with a slow-running task. Compare start time and execution duration.
- Losing the original run context. Preserve run IDs, logs, parameters, and repair history.
:::

:::exam-lens Exam focus
- Locate failed and skipped tasks through the job graph and run details.
- Explain that overall job outcome depends on leaf task outcomes.
- Use task history, logs, parameters, and dependencies to find the first failure.
- Distinguish a blocker or startup delay from a task with long execution time.
- Consider write semantics before repairing or rerunning a job.
:::

## Summary

- A job-level outcome summarizes a task graph, not every task’s state.
- Graph, Timeline, and List views reveal different run details.
- Start with the first failing task and follow its dependents.
- Repair only after correcting the cause and checking data safety.
- Preserve the original run and repair context for auditability.
- Validate required outputs independently of the job label.
