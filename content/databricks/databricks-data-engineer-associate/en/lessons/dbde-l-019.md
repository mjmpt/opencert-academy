---
id: dbde-l-019
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-jobs-3
lang: en
title: Select a Lakeflow Jobs trigger for the data contract
summary: Match scheduled, file arrival and table update triggers to the way a data product becomes ready.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/jobs/triggers
  title: Automate jobs with schedules and triggers (Databricks)
  checked: '2026-12-13'
  expect:
  - On a time-based schedule
  - On the update of source tables
- url: https://docs.databricks.com/aws/en/jobs/trigger-table-update
  title: Trigger jobs when source tables are updated (Databricks)
  checked: '2026-12-13'
  expect:
  - when source tables are updated
  - All tables are updated
- url: https://docs.databricks.com/aws/en/jobs/file-arrival-triggers
  title: Trigger jobs when new files arrive (Databricks)
  checked: '2026-12-13'
  expect:
  - when new files arrive
  - best effort to check for new files every minute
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
A regional retailer receives inventory exports from stores at uneven times. The analytics team currently launches a refresh every ten minutes, often before the last store has uploaded its file. The data owner wants a job to start in response to a meaningful readiness signal while retaining a predictable fallback for the morning report.
:::

## What you need to know

### A trigger expresses readiness

Lakeflow Jobs can start work from a clock, a monitored storage location, or updates to one or more Unity Catalog tables. Pick the trigger based on the event that makes the input usable. A schedule is appropriate when the business contract is time based, such as a daily close process or a report that must be checked at 06:00 even when no new rows arrived. A data driven trigger is better when arrivals are irregular and starting an empty run wastes compute or creates confusing operational noise.

The trigger starts a job run. It does not prove that every upstream producer followed its contract, that records pass quality checks, or that a downstream consumer has read the result. Tasks still need validation and failure handling. A job that begins after an event can encounter a malformed file, a partial batch, an unavailable source, or a duplicate delivery. Treat the trigger as a wake-up signal and the task logic as the place to verify completeness and safely process the input.

### Scheduled, file arrival, and table update

A scheduled trigger follows a time pattern. Use it for time windows, periodic reconciliation, or a service level that is stated in wall-clock terms. It may also be useful as an intentional backstop when a data event is not guaranteed. Consider what happens if a prior run is still active: job concurrency and queue settings influence whether a new run waits or is skipped. Do not equate the schedule with exactly-once processing. Make the task idempotent or track processed batches so a retry does not duplicate business effects.

A file arrival trigger watches a Unity Catalog external location or volume path. It fits a delivery contract in which a producer writes files to a known governed path. Databricks checks for arrival on a best-effort basis, with checks typically every minute, subject to cloud storage behavior. This is not a hard real-time notification guarantee. If a producer writes multiple files as one logical batch, configure a wait after the last change so the job does not race the producer. Keep the monitored path narrow enough that unrelated files do not wake the job, and ensure the job identity can access the governed location.

A table update trigger watches supported Unity Catalog tables and can react to changes such as inserts, merges, and deletes. It is often the clearest choice when a job consumes a table maintained by another pipeline. With multiple monitored tables, specify whether any table update is sufficient or all monitored tables must update before a run. This distinction represents a data contract: any means independent inputs may be processed as they arrive, while all means the consumer expects a coordinated set. A trigger does not infer that a set of tables belongs to the same business batch.

### Timing controls and run behavior

Trigger controls can moderate how often a job starts. A minimum time between triggers provides a floor between runs, while a wait after last change can allow a burst of writes to settle. These controls trade freshness for fewer, more complete runs. They are not substitutes for a transaction boundary or a producer completion marker. If several files arrive while a run is active, review the job's concurrency and queuing behavior, then ensure the next run can discover all unprocessed inputs rather than assuming one event equals one file.

For table update triggers, a table can be changed by different writers and at different times. Monitoring several tables with an all condition may delay processing indefinitely if one table is quiet. Monitoring with any can start early while another required input is stale. Use a readiness table, a completion marker, or an explicit SQL condition when the business process needs a stronger definition of ready. Document the expected lag, late data policy, and whether reprocessing a period is supported.

| Trigger | Start signal | Useful when | Operational question |
|---|---|---|---|
| Scheduled | A configured time pattern | A fixed reporting or reconciliation window matters | What if upstream data is late? |
| File arrival | Files appear under a monitored governed path | Producers deliver files irregularly | How is a complete multi-file batch identified? |
| Table update | A monitored table changes | A downstream job should follow table writes | Must any input change, or must all inputs change? |

## How it works in practice

Suppose a retailer's store feeds land under `/Volumes/retail/landing/inventory/`. A validation job should run when a delivery appears, wait briefly for a burst of files to finish, then inspect a manifest and record the batch ID. In the workspace, open **Jobs & Pipelines**, select the job, and add a **File arrival** trigger. Set the storage location to the governed volume path, configure a wait after last change that reflects the producer's delivery behavior, test the connection, and save. In the task, reject a missing manifest and process only batch IDs absent from the completion ledger. This makes duplicate wake-ups safe.

For a downstream gold refresh, imagine that `retail.silver.inventory` and `retail.silver.store_status` are updated by separate pipelines. Add a **Table update** trigger and list both tables. Choose **All tables are updated** only if each new cycle is expected to update both inputs. If store status changes independently throughout the day and should cause a refresh on its own, **Any table is updated** may fit better. In either case, verify freshness in the task before publishing a snapshot. An event records that something changed, not that every value is current enough for the report.

A scheduled 05:30 reconciliation can remain as a deliberate safety net, but it should be designed to tolerate no new data. If multiple triggers are supported for the job configuration in use, make the fallback explicit and monitor which trigger caused each run. Avoid a tight schedule as a workaround for unclear source readiness. It creates repeated idle starts and obscures the actual arrival delay. For all three approaches, assign a service principal or job owner with only the permissions needed to read the monitored data and write the target.

:::predict A file arrival starts the inventory job before the last warehouse has delivered. What should the trigger and the workflow each do?
Use arrival to start a readiness check. Reconcile warehouse identifiers against the manifest before processing the complete batch. Repeated notifications should resolve to the same delivery window.
:::

:::warning Common pitfalls
- Choosing a schedule for highly irregular arrivals, then repeatedly launching empty work. Use an arrival or table event when the input event is the real readiness signal.
- Assuming file arrival fires at the instant a cloud object is written. Treat its polling behavior as eventual and design around a reasonable delay.
- Watching a broad storage root that includes temporary or unrelated files. Scope the path to the producer's contract and validate the manifest.
- Selecting all tables updated when one table changes rarely. Confirm the cadence of every monitored input first.
- Selecting any table updated when the consumer needs a consistent pair. Use a coordinated readiness condition or validate input versions.
- Treating a trigger as duplicate protection. Record processed batch or version identifiers and make task effects repeatable.
:::

:::exam-lens Exam focus
- Match time-based requirements to a schedule and irregular source delivery to an event trigger.
- Distinguish files arriving in a Unity Catalog location from updates to governed tables.
- Interpret any-table and all-table conditions according to the data contract.
- Recognize that trigger delay and job concurrency affect observed start time.
- Separate the trigger signal from task-level quality and completeness checks.
:::

## Summary

- Schedules express a time contract; file and table triggers express data events.
- File arrival triggers monitor a governed location and do not promise instantaneous starts.
- Table update triggers can monitor one or more supported tables.
- Any and all conditions encode different readiness assumptions.
- Use task validation and idempotent processing to handle incomplete or repeated events.
