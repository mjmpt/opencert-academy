---
id: awsdeng-l-006
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ingest-3
lang: en
title: Managing dependencies and recovery in ETL workflows
summary: Use workflow triggers and run metadata to control dependent ETL tasks and recover failed batches.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/data-engineer-associate-01/data-engineer-associate-01-domain1.html
  title: 'DEA-C01 Domain 1: Data Ingestion and Transformation'
  checked: '2026-12-13'
  expect:
  - Use orchestration services to build workflows for data ETL pipelines
- url: https://docs.aws.amazon.com/glue/latest/dg/workflows_overview.html
  title: AWS Glue workflows overview
  checked: '2026-12-13'
  expect:
  - The dynamic view is a runtime view that includes the latest run information
  - Upon successful completion of both jobs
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
A payroll processor ingests two source extracts each morning: employee changes and time entries. A final payroll dataset is valid only after both transformations finish successfully. Last week, an operator restarted the time-entry job alone, then accidentally published a mixed batch containing yesterday's employee file. The team needs dependency rules and a recovery procedure that keeps every run tied to one business date.
:::

## What you need to know

### Express dependencies as conditions

An ETL workflow should express which upstream tasks must finish before another task starts. In AWS Glue workflows, triggers can start jobs or crawlers on a schedule or after specified job events. A conditional trigger can wait for conditions on upstream jobs. For this case, the final assembly stage should require successful completion of both employee and time-entry jobs for the same batch, not merely that both jobs have succeeded at some time.

Names alone do not guarantee that tasks use the same input. Pass a batch date and source identifiers through job arguments or another controlled run context. Write outputs to a batch-specific location. Then the assembly step can validate that both required outputs share that batch identifier before writing a publishable result. This prevents a retry or late source from silently joining data from different days.

### Understand trigger behavior and workflow visibility

A schedule trigger is useful for predictable arrivals, while an event-based trigger can start work after a prerequisite completes. A conditional trigger models dependencies within the workflow. The trigger definition is part of the design, but operators also need run-level evidence. AWS Glue exposes a static view of workflow structure and a dynamic view with latest run information for jobs and crawlers. Use the dynamic view and job run details to locate the failed node, identify the batch, and decide whether to retry or replay from an earlier stage.

A rerun is not always equivalent to a replay. Retrying a failed job with the same arguments may be safe if the job writes to an isolated batch path and replaces or deduplicates its output. Re-running a workflow from the beginning can repeat notifications, append duplicate records, or overwrite a valid partition. Decide which stages have side effects and make those operations idempotent where possible. If a stage cannot safely run twice, add a completion check or a controlled publication boundary.

### Recover without mixing batches

Keep raw input immutable for the retention period required by the organization. A recovery can then reuse the original source objects while writing corrected outputs to a new attempt path or replacing the exact batch partition after validation. Record the workflow run, source keys, job run identifiers, and output locations. Do not rely on a human remembering which source was used.

For late arrivals, define whether the batch waits, fails with an actionable status, or proceeds with an explicitly incomplete state. That is a business rule. The workflow should enforce it consistently. Do not let a timeout create an apparently complete dataset if a required source is missing. Alert on the incomplete condition and keep the affected partition unavailable to downstream consumers until the required inputs arrive or an authorized exception is recorded.

| Pattern | Appropriate use | Recovery concern |
|---|---|---|
| Scheduled trigger | Inputs arrive on a known cadence | Confirm all required files exist before processing |
| Job event trigger | A stage should follow a successful upstream task | Carry the same batch identity into downstream arguments |
| Conditional trigger | Several prerequisites must meet completion conditions | Verify all conditions refer to the current run context |
| Manual replay | An operator corrects a failed batch | Prevent duplicate writes and record the replay decision |

## How it works in practice

The payroll workflow starts with a scheduled validation job. It checks for exactly one employee extract and one time-entry extract under the expected date prefix. If either is absent, it writes a missing-input status and stops. When both exist, two transformation jobs can run independently. A dependent assembly job starts only when both report success, and it receives `--batch_date` and the two output prefixes. The final validation verifies matching dates, expected columns, and reasonable record counts before a publication step exposes the partition.

A lightweight job argument set might look like this:

```text
--batch_date=2026-12-13
--employee_source=s3://payroll-raw/2026-12-13/employees.csv
--time_source=s3://payroll-raw/2026-12-13/time.csv
--output_prefix=s3://payroll-stage/run-date=2026-12-13/
```

The exact workflow configuration depends on the selected trigger and job definitions. Keep credentials out of arguments. Use the job's execution role to access the required buckets, and restrict each stage to its needed prefixes. The orchestration role should have permission to start and inspect only the workflow resources in scope.

For a failed time-entry transform, an operator checks the failed run's date, input object, and error details. If the source was malformed, the operator obtains a corrected source through the approved intake process and records the replacement. If the error was transient, retry the same job with the same batch identity. The assembly and publication stages remain blocked until both transformations and validation pass. Before publishing, compare the output manifest to the run record. After publication, query a small sample or a defined quality metric from the consumer path. A green orchestration run is evidence of workflow completion, not a substitute for checking the delivered data.

When the team must rebuild a historical date, it uses an explicit replay parameter and isolated output location. It verifies downstream retention and consumer behavior before replacing a production partition. A backfill can overlap the normal daily schedule, so limit concurrency or use disjoint date partitions. Keep the regular run visible and alert if it is delayed by the backfill. These controls turn a one-off repair into a repeatable operational procedure.

:::predict The employee extract succeeded. The time file arrived later with a revised pay date. Should the payroll join resume using the latest file from each folder?
Check the business period and approved revision of both inputs. Bind the run to a matching pair and keep the previous published result available until validation passes.
:::

```oca-lab
{
  "id": "awsdeng-006-review",
  "type": "branch",
  "title": "Recover a payroll join",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Employee changes cover Friday. Time entries are still for Thursday. What should happen?",
      "choices": [
        {
          "label": "Join on employee ID alone.",
          "verdict": "avoid",
          "outcome": "Rows match across different periods.",
          "explain": "An employee can appear on both days."
        },
        {
          "label": "Wait for the matching extract and notify the input owner.",
          "verdict": "best",
          "outcome": "The join remains unpublished.",
          "explain": "Both inputs must describe the approved payroll period.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The Friday file arrives after a failed attempt wrote partial output. What should the retry use?",
      "choices": [
        {
          "label": "Stage a clean result for the Friday run and reconcile it.",
          "verdict": "best",
          "outcome": "Partial rows stay out of publication.",
          "explain": "A complete result can be checked before replacement."
        },
        {
          "label": "Append the retry to the partial file.",
          "verdict": "avoid",
          "outcome": "Some employees may appear twice.",
          "explain": "The first attempt already produced rows."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Triggering on any prior success.** Correlate upstream results with the current batch identifier.
- **Publishing partial input silently.** Define the late-source policy and hold the partition until it is met.
- **Replaying every stage automatically.** Identify non-idempotent side effects and isolate their outputs.
- **Using a mutable shared output path for concurrent dates.** Partition output by batch and control overlapping writes.
- **Treating a schedule as proof that files arrived.** Validate required objects before starting expensive transforms.
- **Relying only on a workflow-level success alarm.** Monitor deadline, data quality, and consumer readiness too.
:::

:::exam-lens Exam focus
- Choose triggers that represent schedules, upstream events, and prerequisite conditions.
- Preserve run context across independent and dependent tasks.
- Distinguish retrying one safe task from replaying a workflow with side effects.
- Use workflow run and job details to diagnose the failed stage.
- Keep incomplete or mixed batches from reaching consumers.
:::

## Summary

- Model dependencies around the current batch, not historical task success.
- Carry batch dates and source identifiers into every job.
- Separate transformation completion from validation and publication.
- Make replays deliberate, isolated, and observable.
- Use static workflow design and dynamic run evidence for operations.
