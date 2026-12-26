---
id: dbde-l-020
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-jobs-4
lang: en
title: Coordinate dependent jobs with time and data signals
summary: Choose between clock-based orchestration and data-driven starts when pipeline stages depend on upstream
  readiness.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/jobs/triggers
  title: Automate jobs with schedules and triggers (Databricks)
  checked: '2026-12-13'
  expect:
  - On the update of source tables
  - On a time-based schedule
- url: https://docs.databricks.com/aws/en/jobs/trigger-table-update
  title: Trigger jobs when source tables are updated (Databricks)
  checked: '2026-12-13'
  expect:
  - when all tables being monitored by the trigger are updated
  - when new data is ready
- url: https://docs.databricks.com/aws/en/jobs/file-arrival-triggers
  title: Trigger jobs when new files arrive (Databricks)
  checked: '2026-12-13'
  expect:
  - useful when a scheduled job's efficiency is compromised by irregular new data arrivals
  - Wait after last change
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
A healthcare analytics team has three upstream feeds for a daily quality dashboard: encounter records, provider assignments, and facility status. Each feed has its own delivery schedule, and the dashboard has occasionally refreshed after only two sources arrived. The operations lead needs a dependency strategy that balances freshness with a coherent reporting snapshot.
:::

## What you need to know

### Time-based coordination

A time-based schedule is useful when the business defines a clock deadline or when source readiness cannot be observed through a supported event. It can start a reconciliation at a known time, support a daily close, or provide a regular check for delayed data. Its weakness is that time passing does not prove upstream work succeeded. If providers usually finish by 04:00 but sometimes run late, a 04:05 schedule can begin against stale tables. The downstream task must inspect freshness or completion metadata and decide whether to proceed, wait, or alert.

Schedules are also useful when a job must run even when no data changes. For example, a daily completeness audit may need to record that there were zero new records. A data driven trigger would not necessarily create that daily audit event. The decision is therefore about the requirement: does the consumer need work at a regular time regardless of changes, or only when a source has changed? In many operations, a scheduled check is a practical fallback, but it should be intentionally designed and observable.

### Data-driven coordination

Table update triggers can launch a job when monitored tables change. They reduce dependence on guessing when producers finish and can avoid polling a downstream job on a short schedule. If a job requires several tables, an all-table condition can express that each monitored table should update before the downstream run. An any-table condition starts when any input changes. The first is appropriate for coordinated batches where every source should refresh; the second fits independent updates where each change can be consumed separately.

Neither condition guarantees business-level consistency by itself. A source may update with partial data, or one table may not change even though its data is still valid for the current reporting cycle. Conversely, an any-table trigger can run several times during a batch. Consider using a control table with a batch identifier, completion flag, and source versions when the workflow needs a single coherent snapshot. The job can then validate that the expected inputs belong to the same cycle before publishing output.

File arrival triggers fit when the dependency is a file delivery rather than a table write. Use them for a path where an upstream process places files in cloud storage through a Unity Catalog external location or volume. If the producer writes a set of objects, wait-after-last-change behavior may help consolidate a burst, but it is not equivalent to a formal commit marker. A manifest or completion record is a stronger signal when producers can provide one. The consumer should check it before loading.

### Direct orchestration and independent triggers

When one Lakeflow job owns a sequence of tasks, task dependencies in the job graph can express order directly. If a separate upstream job must finish before another job starts, a job-completion trigger can model that relationship where supported. This avoids inferring completion from a clock or a side effect. For cross-system orchestration, an external orchestrator may be the right owner. Avoid duplicating the same dependency in multiple places without a clear authority, because operators then have to identify which system initiated a run.

Multiple triggers can be useful for different entry paths, such as a table update plus a planned scheduled recovery run. Each trigger should have a named purpose and independent monitoring. Be mindful of concurrency: if a job is already running, a new trigger can queue, wait, or be skipped depending on job settings. A trigger condition is not a promise that a new concurrent run will immediately begin. Build the workflow to discover all ready batches after it starts, not just the specific event that woke it.

| Requirement | Better starting point | Validation still needed |
|---|---|---|
| Refresh at 06:00 even with no changes | Scheduled trigger | Confirm inputs are complete or report their lag |
| Run after one source table changes | Table update with any condition | Decide whether repeated runs are acceptable |
| Wait for several tables in a coordinated cycle | Table update with all condition or readiness logic | Verify the tables represent one batch |
| Consume files from irregular deliveries | File arrival trigger | Validate a manifest or completion marker |
| Enforce a direct upstream-job dependency | Job task dependency or completion trigger | Handle upstream failure and retry policy |

## How it works in practice

For the dashboard, suppose the three upstream pipelines write to `care.silver.encounters`, `care.silver.providers`, and `care.silver.facilities`. If each pipeline writes once per daily batch, configure a table update trigger on all three tables with an all-table condition. This makes the event selection align with the expected cadence. Then have the downstream job read a batch-control table and require the same `batch_id` for all three inputs. If one pipeline fails, the job should not publish partial results; it should alert and leave the prior certified dashboard output available.

If the facility table changes independently for urgent status corrections, a simple all-table rule may delay an operational update until another daily source changes. In that case, separate the urgent status workflow from the daily dashboard, or use an any-table trigger with task logic that identifies which source changed and which output is safe to refresh. This is a design choice about consumer semantics, not just a trigger setting. A dashboard used for current safety operations may favor freshness, while a monthly compliance extract may require an immutable aligned snapshot.

For a fixed morning service level, keep a scheduled reconciliation at 06:00 only if the team needs a run record even when data is unchanged or if it is an explicit recovery mechanism. The task can compare the current batch watermark against the expected date, then either publish, defer, or raise an alert. Log the selected action with input table versions. That record helps explain why a report stayed on yesterday's snapshot without relying on an operator remembering which trigger fired.

Before enabling either trigger, open the job's **Schedules & Triggers** settings and verify the monitored object names, trigger condition, minimum interval, and wait-after-change value. Check job concurrency and queue behavior in advanced settings. In a controlled workspace, simulate a late source and confirm that the output is not published prematurely. Review run history after the simulation and capture the run's source watermark, decision, and output version in operational logs.

:::predict Three upstream feeds have separate refresh schedules. The slowest feed missed its deadline while the other two completed. What should the orchestrator report?
Name the missing feed, the reporting date and the last confirmed state. Keep the dependent report on hold and notify the responsible owner. Recheck all three input versions when the late feed arrives.
:::

:::warning Common pitfalls
- Assuming a scheduled start implies upstream completion. Validate the source watermark or completion state in the job.
- Using all-table behavior when a monitored input updates on a different cadence. Revisit whether the data product needs separate workflows.
- Using any-table behavior for a report that requires a same-cycle snapshot. Validate shared batch identifiers or use readiness logic.
- Treating a quiet table as missing data. Establish whether no change is valid for that input before requiring an update event.
- Adding a backup schedule without idempotency. Ensure both trigger paths can safely process the same batch.
- Ignoring job concurrency. A ready event can arrive while a run is active, so confirm queue and catch-up behavior.
:::

:::exam-lens Exam focus
- Distinguish predictable clock deadlines from event-based readiness.
- Choose any versus all monitored-table behavior based on source dependencies.
- Recognize when file events, table events, or job completion represent the dependency.
- Account for concurrency and repeated events in the design.
- Add task-level validation when event timing alone cannot establish data consistency.
:::

## Summary

- A schedule tracks time, while a data trigger tracks a change or arrival.
- All-table and any-table conditions encode different dependency contracts.
- A trigger does not certify that inputs belong to one business batch.
- Completion markers and watermarks can provide stronger readiness evidence.
- Direct task or job dependencies are preferable when they express the actual upstream relationship.
