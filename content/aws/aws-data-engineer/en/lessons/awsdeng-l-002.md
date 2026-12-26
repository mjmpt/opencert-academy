---
id: awsdeng-l-002
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ingest-2
lang: en
title: Process incremental datasets with controlled state
summary: Use AWS Glue transformations and bookmarks carefully, including for retries and backfills.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/monitor-continuations.html
  title: Tracking processed data using job bookmarks (AWS)
  checked: '2026-12-13'
  expect:
  - AWS Glue tracks data that has already been processed
  - The job bookmark option is passed as a parameter when the job is started
- url: https://docs.aws.amazon.com/glue/latest/dg/programming-etl-connect-bookmarks.html
  title: Using job bookmarks (AWS)
  checked: '2026-12-13'
  expect:
  - Always call job.init in the beginning
  - job.commit in the end
- url: https://docs.aws.amazon.com/glue/latest/dg/author-job-glue.html
  title: Building visual ETL jobs (AWS)
  checked: '2026-12-13'
  expect:
  - business logic that performs extract, transform, and load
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
A regional utility receives hourly meter files in Amazon S3 and prepares a daily customer usage table. A new job currently scans every historical file each run, so processing time grows and reruns append duplicate rows. The team needs incremental processing, a safe way to correct a bad day, and evidence about what each run consumed.
:::

## What you need to know

### Separate source discovery, transformation, and publication

An ETL pipeline has at least three decisions: which source data belongs to this run, how records are validated and transformed, and how the output becomes visible to readers. A successful transformation should not automatically publish partial or invalid data. Use a staging or run-specific output location when downstream consumers need an atomic publication boundary. Validate schema, required identifiers, timestamp ranges, and expected volume before promoting output.

AWS Glue provides managed ETL jobs, including Spark jobs and visual job authoring. A job reads from supported sources, applies transformations, and writes to a target. The Glue Data Catalog can describe tables and partitions for discoverable data. A crawler can infer metadata, but inference does not replace a data contract. If a column changes meaning or type, review the impact and define whether the job rejects, maps, or quarantines the records.

Keep transformations deterministic where practical. Given the same input and reference data, a rerun should produce the same logical output. Normalize timestamps consistently, handle nulls deliberately, and preserve the source record key. If a transformation joins a reference table, record which version or effective date was used when that choice affects reproducibility. A job that silently reads mutable reference data can produce a different result during backfill.

### Understand Glue job bookmarks

Glue job bookmarks store state that helps a supported job identify data processed during earlier runs. For S3 sources, bookmarks use object modification information to determine which objects need processing. For JDBC sources, bookmark keys identify rows that are new or previously processed. Bookmark support depends on source and job configuration, so verify that the chosen source path and format are supported.

Bookmarks are not a complete transaction across source and target. They track source processing state, not cleanup of target data. If a job rewinds or resets its bookmark, Glue does not remove previously written output. The operator must choose a target strategy that avoids duplicate output, such as a separate backfill prefix, partition replacement, or a destination upsert keyed by business identity. Before replaying, inspect the target and decide how the corrected result will replace or coexist with the old one.

In a script, bookmark state is associated with job name and transformation contexts. AWS requires the script to initialize state with `job.init` and persist state at the end with `job.commit`. A changed source path reusing an old transformation context can cause the prior bookmark to be applied to a different source. Treat source and context changes as migrations: decide whether to create a new job or context and how to initialize its state.

### Choose the right incremental key

For JDBC sources, a bookmark key should move monotonically in the selected direction. A timestamp can fail if multiple rows share a timestamp and the bookmark logic does not include a stable tie-breaking field. A compound key can include multiple fields, but each must meet the documented ordering requirements. A business revision number that repeats across unrelated records is not a suitable monotonic key merely because it sounds sequential.

For S3, object-level tracking is not row-level change data capture. If an upstream process rewrites an old object, its modification time can cause it to be processed again. This may be correct for corrected source files, but the output must be idempotent. If files arrive late under old date partitions, a simple “new object only” approach may not satisfy a business rule that expects a fully corrected historical day. Define an explicit late-arrival and correction window.

| Processing need | Useful approach | Operator responsibility |
|---|---|---|
| Process newly arrived supported S3 objects | Enable a Glue bookmark | Confirm source support and idempotent target writes |
| Rebuild a known date range | Isolated backfill output or controlled partition replacement | Prevent old and corrected rows from being counted together |
| Ingest JDBC rows incrementally | Monotonic bookmark key or suitable compound key | Validate key behavior, ties, updates, and late changes |
| Reprocess all source data | Reset or disable bookmark with a planned target strategy | Manage existing output because bookmarks do not clean targets |
| Detect schema drift | Contract checks and quarantine or explicit mapping | Review catalog metadata and consumer compatibility |

### Treat reruns as a data operation

A retry after a transient worker failure is not the same as a correction backfill. A retry should usually resume safely without duplicating output. A backfill intentionally processes a historical range and may need a different destination, parameters, or approval. Label runs with a purpose, input range, source version, and output location. Keep a run manifest with counts and validation outcomes so an operator can compare expected and actual effects.

Bookmarks can help avoid scanning previously processed inputs, but they do not prove data quality. A job can commit its bookmark after processing a batch whose business validation was too permissive. Conversely, if failure occurs before state is committed, rerunning may read some input again. Both cases require a deliberate publication design. Keep the bookmark update tied to a successful job completion, and verify the output independently before exposing it to reporting users.

## How it works in practice

The utility stores daily meter files under an S3 prefix partitioned by date. A Glue Spark job reads the catalog table, filters records with missing meter IDs, normalizes units, and writes a run-specific output. The team enables bookmarks for normal scheduled runs, then validates record counts and key uniqueness before publishing the day’s partition.

The control flow in a script includes initialization and commit calls:

```python
job.init(args["JOB_NAME"], args)

source = glueContext.create_dynamic_frame.from_catalog(
    database="meter_raw",
    table_name="hourly_readings",
    transformation_ctx="meter_source_v1",
)

# Apply schema checks and transformations before writing to a controlled target.
# Publish only after validation confirms the expected range and quality rules.

job.commit()
```

The omitted transformation code is specific to the utility’s schema. The key operational details are that the source has a stable transformation context and the job commits bookmark state only after its work reaches the intended success point. Production code also needs explicit error handling, logging, metrics, and destination semantics.

For a one-day correction, the data owner records the affected date and expected source files. The operator writes the backfill to an isolated prefix, compares counts and usage totals with the current partition, and verifies that the target key is unique. The team then replaces the affected partition using its established publication mechanism. It does not merely reset a bookmark and append into the live table. If the backfill must be rerunnable, use the same isolated destination or deterministic partition replacement so a repeated attempt does not accumulate duplicate rows.

When a source path changes, the team reviews the bookmark context before deploying. It can assign a new context or a new job identity and explicitly define the initial input boundary. The release record captures the old and new paths, bookmark behavior, and rollback plan. This prevents a stored state for one source from being accidentally reused against another source.

:::predict A utility resets its read checkpoint and runs the same hourly file again. The customer total doubles. Which state did the reset fail to undo?
The destination retained the first write. Reconcile meter and interval keys at the sink before replaying. Restoring the reader's position leaves committed output in place.
:::

```oca-lab
{
  "id": "awsdeng-002-review",
  "type": "branch",
  "title": "Repair the meter totals",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The raw hour has one row per meter. The target has two rows with identical readings and interval keys. What should the operator scope?",
      "choices": [
        {
          "label": "Isolate the affected hour and compare complete meter keys.",
          "verdict": "best",
          "outcome": "The duplicate set can be measured.",
          "explain": "The same meter legitimately reports in other hours.",
          "next": "second"
        },
        {
          "label": "Keep only one row per meter for the day.",
          "verdict": "avoid",
          "outcome": "Valid hours disappear.",
          "explain": "A meter identifier alone omits the reading interval."
        }
      ]
    },
    "second": {
      "prompt": "A corrected hour is staged. How should the operator publish it?",
      "choices": [
        {
          "label": "Replace the affected slice after checking counts and totals.",
          "verdict": "best",
          "outcome": "The corrected hour takes the place of the duplicate output.",
          "explain": "A scoped replacement preserves neighboring intervals."
        },
        {
          "label": "Append the corrected rows to the same target.",
          "verdict": "avoid",
          "outcome": "The total increases again.",
          "explain": "An append leaves both earlier copies in place."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming bookmarks delete or replace target rows.** They track supported source state; design output cleanup or replacement separately.
- **Reusing a context after changing its source.** Old state can affect the new source; treat the change as a state migration.
- **Selecting a non-monotonic JDBC key.** Repeated or decreasing key values can make incremental boundaries unreliable.
- **Treating object bookmarks as row-level change capture.** Rewritten files can be processed again, so target writes must handle repeats.
- **Resetting state during an incident without a replay plan.** First isolate output and define how corrected records become authoritative.
- **Using job success as the only quality check.** Validate counts, key uniqueness, schema, and business totals before publishing.
:::

:::exam-lens Exam focus
- Explain what Glue bookmarks track and which source patterns they support.
- Distinguish source progress state from target cleanup or transaction guarantees.
- Choose monotonic bookmark keys for JDBC inputs.
- Plan a replay or backfill without duplicating live output.
- Identify when source path or transformation-context changes require state handling.
:::

## Summary

- Glue bookmarks help identify previously processed source data for supported inputs.
- S3 bookmarks track objects, while JDBC bookmarks use key columns.
- Scripts initialize bookmark state and commit it after successful processing.
- Bookmark reset or rewind does not remove target output.
- Reruns and backfills need an explicit idempotent publication strategy.
- Validate data quality independently from job execution status.
