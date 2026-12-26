---
id: dbde-l-004
exam: databricks-data-engineer-associate
objective_ids:
- dbde-ing-2
lang: en
title: Load object storage files incrementally with COPY INTO
summary: Use stable source paths and an explicit file selection so retries do not
  reload previously processed files.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ingestion/cloud-object-storage/copy-into
  title: Get started using COPY INTO to load data
  checked: '2026-12-13'
  expect:
  - retriable and idempotent
  - files in the source location that have already been loaded are skipped
- url: https://docs.databricks.com/aws/en/ingestion/cloud-object-storage/copy-into/examples
  title: Common data loading patterns using COPY INTO
  checked: '2026-12-13'
  expect:
  - If any data was already loaded from one of the files, the data isn't reloaded
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
---

:::brief Scenario
A retail analytics team receives a daily folder of point-of-sale JSON exports in a Unity Catalog volume. A prior retry loaded the same filenames twice through a homegrown append job, inflating the daily sales total. The data engineer must make the scheduled load repeatable, identify how corrected files are handled, and give the on-call analyst a safe validation path.
:::

## What you need to know

### File tracking and idempotence
`COPY INTO` loads files from a location into a Delta table. Databricks tracks which files from that source have already been loaded, and repeated execution skips those files. That behavior makes the command suitable for a modest landing feed where files arrive in batches and a job may be retried after a timeout. It does not mean every business-level duplicate is removed. If a partner republishes the same records under a new filename, the new file is a new input from the loader's perspective. Stable naming and an upstream delivery contract remain important.

The operation is retriable and idempotent for files already tracked as loaded. Operators should still inspect the command result and table history after an uncertain run. A network timeout can occur after the table commit. Reissuing the same source operation is safer than inventing a renamed copy. Renaming a file to force another load changes the loader's identity boundary and can append the same records again. If a vendor corrects a prior delivery, define a correction process explicitly, such as a controlled reload into a staging table followed by a key-based merge. Do not expect a changed object at an already loaded path to be read again automatically.

### Source, format, and target
The command needs a target Delta table, a readable source location, and a declared file format. Supported source patterns include cloud object storage and Unity Catalog volumes. A catalog, schema, volume, and table provide governed names that are easier to audit than an unmanaged path. Before running ingestion, an administrator must configure access to the cloud location. The identity running the job needs the relevant privileges on both source and target. A successful SQL statement is not proof that the data belongs in the intended environment, so confirm catalog, schema, and target name from the ticket.

File selection can be controlled with a list of files or a pattern. This is useful when a producer has a shared prefix but only a particular feed belongs in the target. Filters are operational controls, not a substitute for validating the producer's directory layout. Test a pattern against representative names and examine the reported file count before scheduling it. Keep raw source files for a retention period defined by the data owner so a malformed delivery can be investigated.

### Schema behavior and operational fit
`COPY INTO` can infer and evolve target schema when configured for it. Inference is useful for a first load, but an inferred field type may not match the analytical contract. For important tables, define expected types and validate nulls, ranges, and keys after ingestion. The command can be used from Databricks SQL, notebooks, and Lakeflow Jobs. Databricks recommends streaming tables for a more scalable and robust file ingestion experience. For workloads expecting millions of files over time, Auto Loader reduces file-discovery operations and is the better fit. `COPY INTO` remains useful for controlled batch drops, selective file reloads, and feeds whose volume remains manageable.

| Decision | `COPY INTO` fit | Operational reason |
|---|---|---|
| A few thousand files arrive over time | Strong | Repeated batch SQL is straightforward to schedule and retry |
| Millions of files accumulate | Weak | File discovery overhead favors Auto Loader |
| One subset of files needs reprocessing | Strong | Explicit file selection can isolate the correction |
| Schema changes frequently | Consider Auto Loader | Its schema evolution controls are designed for ongoing discovery |

## How it works in practice

A finance team receives JSON batches in a governed volume. The table already exists and has a known business schema. The engineer verifies the target and runs one command for the delivered folder:

```sql
COPY INTO main.finance.pos_events
FROM '/Volumes/main/landing/pos/daily'
FILEFORMAT = JSON
FILES = ('store-2026-12-12.json', 'store-2026-12-13.json')
FORMAT_OPTIONS ('multiLine' = 'true');
```

The exact file names make the first production run easy to reconcile to the delivery manifest. If the feed uses one file per delivery and names are stable, the job can instead read a controlled folder without maintaining a large literal list. Use a table with a deliberate schema when downstream reports depend on stable types. Do not enable schema merging merely to avoid reviewing unexpected fields. A new field may represent a harmless optional attribute, a vendor contract change, or a typo in the feed. Those cases have different consequences.

The job records the run identifier, source manifest, target table, command result, and row count in its normal operational log. After a successful load, the engineer compares the reported number of files and rows with the manifest and checks the newest Delta history entry. The table is then eligible for a downstream transformation only after basic quality checks pass. An alert should distinguish a command failure from a successful command that loaded zero new files. Zero can be normal on a retry, but it can also mean the producer did not deliver the expected batch.

For an uncertain timeout, first query the destination and inspect the operation history. If the commit succeeded, rerunning the same paths should skip already loaded files. If the data is absent, retry the same paths after confirming source availability. Never upload an identical payload with a suffix such as `-retry` just to make a client upload appear successful. That creates a distinct file and weakens idempotence. If a correction must replace data, quarantine the affected delivery, preserve evidence, and follow an approved reload procedure that avoids double counting.

Before enabling the job, perform a dry operational review: the run identity can read only the required landing location, the destination is in the expected catalog, and the task's retry policy will not mutate filenames. Use a nonproduction table for syntax and permissions checks. Keep secrets out of notebook source and SQL text. Store credentials through the supported governed access mechanism. This reduces the chance that troubleshooting creates an untracked copy or exposes a storage credential in a notebook history.

### Reading outcomes
Treat `COPY INTO` output as a batch record. Record whether files were loaded, skipped, or rejected by validation. If data quality is a concern, load to a staging target and compare counts and required columns before publishing. A small row count may be valid for a holiday or store closure; it may also indicate an incomplete upload. Set thresholds from the data contract rather than copying yesterday's expected value blindly. A check that compares file count with the manifest is often more actionable than a generic nonzero-row assertion.

:::predict A second incremental load adds no rows. The supplier says it sent another file. What should the operator verify before forcing a reload?
Compare the exact source path, file identity, arrival time and prior load record. Confirm the new object matches the selected path and file pattern. Check the target for the supplier's keys.
:::

```oca-lab
{
  "id": "dbde-004-review",
  "type": "branch",
  "title": "Reconcile a supplier delivery",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The supplier placed a new object outside the approved input prefix. What should happen?",
      "choices": [
        {
          "label": "Force a reload of the original prefix.",
          "verdict": "avoid",
          "outcome": "Previously handled files are read again.",
          "explain": "The missing object remains outside the selection."
        },
        {
          "label": "Arrange delivery to the agreed prefix and check its identity.",
          "verdict": "best",
          "outcome": "The object can enter the normal load path.",
          "explain": "The active selection did not include that location.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The object now loads. Some order IDs also occurred in yesterday's file. Which check matters?",
      "choices": [
        {
          "label": "Assume each new file contains new orders.",
          "verdict": "avoid",
          "outcome": "Duplicate business records can survive.",
          "explain": "File identity is different from order identity."
        },
        {
          "label": "Reconcile business keys and revision rules in the destination.",
          "verdict": "best",
          "outcome": "The team can separate corrections from duplicates.",
          "explain": "Different files can carry the same order."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Renaming a file to retry it.** Keep the same source path so the loader can recognize an already processed file.
- **Assuming idempotence removes duplicate records.** It skips previously loaded files, not repeated business rows under new names.
- **Pointing at a broad shared prefix.** Restrict selection to the feed and verify the matched files.
- **Allowing inferred schema to define a contract.** Validate fields and types before downstream use.
- **Using this pattern for an unbounded file lake.** Reassess at large scale and use Auto Loader or streaming tables where appropriate.
:::

:::exam-lens Exam focus
- Explain how repeated runs treat files already loaded.
- Select a source path, format, and target for an incremental batch.
- Recognize why a renamed duplicate delivery can create duplicate rows.
- Choose another ingestion primitive when file discovery scale or schema churn changes the workload.
:::

## Summary

- `COPY INTO` loads selected files from cloud storage or a volume into Delta.
- Repeated runs skip files already loaded, which supports safe retries with stable paths.
- A new filename can still carry duplicate business records.
- Define schema and correction behavior as part of the ingestion contract.
- Use Auto Loader or streaming tables when file scale and continuous discovery warrant them.
