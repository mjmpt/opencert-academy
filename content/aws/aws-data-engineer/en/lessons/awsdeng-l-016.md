---
id: awsdeng-l-016
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-store-4
lang: en
title: Evolve lake table schemas without rewriting assumptions
summary: Plan Iceberg schema changes and distinguish table metadata updates from file rewrites.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/athena/latest/ug/querying-iceberg-evolving-table-schema.html
  title: Evolving the Iceberg table schema
  checked: '2026-12-13'
  expect:
  - Iceberg schema updates are metadata-only changes.
  - The Iceberg format supports the following schema evolution changes
- url: https://docs.aws.amazon.com/athena/latest/ug/handling-schema-updates-chapter.html
  title: Handling schema updates in Athena
  checked: '2026-12-13'
  expect:
  - Supported schema update operations by data format
  - SerDe properties are not automatically propagated to each partition.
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
A utilities company stores hourly meter readings in an Apache Iceberg table queried through Amazon Athena. A new ingestion feed adds a quality indicator, and analysts also want the reading time renamed to match a shared data contract. The data engineer must stage the change while keeping historical records interpretable and avoiding the false assumption that a metadata change rewrites old files.
:::

## What you need to know

### A schema is more than a list of columns

A table schema defines names, types, and the intended meaning of fields. A storage system may keep a current table definition in metadata while data files were written at different times. Schema evolution describes how the table definition changes while readers continue to interpret records. It does not automatically make old values acquire a new meaning or populate new fields in historical records.

For Iceberg tables, Athena supports schema evolution operations such as adding, dropping, renaming, and changing columns. AWS documentation states that a schema update does not change data files. Readers use table metadata to resolve the current schema. This separation is useful because a metadata-only change can be fast, but it puts responsibility on the team to understand how historical files map to the updated definition.

A column addition can represent a value that was not previously captured. Older rows will not suddenly contain the newly ingested quality indicator. Decide whether those rows should be null, assigned a documented default during reads, or backfilled into new files. Do not silently treat missing historical data as a measured value.

### Classify the change before choosing a migration

An addition, removal, rename, type change, and semantic change have different risks. An optional field addition may allow older records to remain readable, while a new required field can leave old records incomplete. A rename can be interpreted as dropping one field and introducing another if the table format or transformation does not preserve the mapping. A type change can affect casts, precision, filtering, and downstream query plans. Changing a field's meaning while retaining its name and type is especially hard to detect mechanically.

Record the old and new names, types, units, null behavior, source, and consumers. For a semantic change, use a new field or an explicit transformation instead of reusing a stable name. Keep the contract version documented. Consumers that cache schemas or bind to catalog definitions need a deliberate refresh and test.

### Iceberg metadata and file layout are separate concerns

Schema evolution changes table metadata, but it does not reorganize data files. Partitioning and file sizing are separate physical optimization decisions. A correct schema can still have inefficient files or partitioning. Rewriting files does not resolve ambiguous business meaning.

Athena supports different schema update operations depending on the table format. Do not apply a DDL example for one storage format to another without checking its supported operations. For ordinary Hive-style tables, partition metadata can have behavior distinct from the table definition. AWS documents that some SerDe properties are not automatically propagated to every partition. That is a reminder to verify the catalog state and actual partition behavior rather than assume one table-level edit updates every partition.

### Make rollout order match data reality

A safe rollout starts with a compatibility matrix: old and new files, old and new producers, and old and new readers. Test queries that combine these combinations. For new optional columns, test both a historical file that lacks the field and a new file that contains null and non-null values. For renames, test whether the table format resolves old files through field identity and whether downstream tools preserve that behavior. If the migration depends on a specific table format feature, verify it in the chosen engine.

If existing records need a derived value, run a controlled backfill that writes new data according to a documented rule. Track the affected date or partition range and make the job restartable. Compare counts and representative values before and after the backfill. Keep the original data or a recoverable snapshot until stakeholders accept the result. A table schema change is not a substitute for a data correction plan.

## How it works in practice

The utility company currently has `meter_id`, `reading_time`, and `kilowatt_hours`. It wants to add `quality_code` and change the contract name to `observed_at`. The team uses a staged migration rather than editing the producer and every consumer in one change window:

```sql
ALTER TABLE telemetry.meter_readings
ADD COLUMNS (quality_code string);
```

This syntax is an Athena example for an Iceberg table. The team separately evaluates the rename through the supported Iceberg operation documented for the Athena engine in use. Before production, it runs this checklist:

1. Capture the table definition, metadata snapshot, partitioning, and reader versions. Record jobs that rely on `reading_time` and their query engines.
2. Add the optional quality field while leaving the old time field in place. Update the producer to emit both old and new time names during the compatibility period, with identical values and an explicit contract version.
3. Test old files that have no `quality_code`, new files with null values, and new files with valid values. Confirm queries handle all cases and that missing quality is not misreported as an acceptable reading.
4. Review the engine's documented column-change support. Apply the rename in a test table, then query files written before and after the metadata change. Verify the old field resolves as expected and downstream schemas expose the intended name.
5. Migrate consumers in a controlled order. Monitor query failures, cast errors, null rates, and discrepancies between the two time fields. Stop the rollout if values diverge.
6. Backfill quality only if the business has a valid derivation rule. Write the rule and source evidence, constrain the affected records, and compare output counts. Leave historical quality null when no reliable inference exists.
7. Remove the old name only after consumers have moved and owners have approved the end date. Preserve the migration notes and recovery procedure with the table's operational documentation.

| Change | Metadata effect | Historical data question | Validation |
| --- | --- | --- | --- |
| Add optional column | New schema exposes the column | Are older rows null or given a rule-based value? | Query files from before and after the change |
| Drop column | Current schema no longer exposes the field | Do jobs, retention rules, or exports still need it? | Search dependencies and test older snapshots |
| Rename column | Name changes in the table definition | Does the engine map old file values to the new name? | Test old and new files through each reader |
| Change type | Reader interprets the field differently | Can every historical value convert safely? | Test boundaries, precision, nulls, and malformed values |
| Change meaning | Schema may remain structurally identical | Can readers distinguish old semantics from new? | Use a new field or explicit transformation and reconcile |

Schema conversion during migration needs the same discipline. When converting a source schema to a target, inspect mappings for precision loss, unsupported types, nullability, and generated defaults. Run representative records through the conversion tool, compare source and target values, then retain rejected rows for investigation. A conversion that succeeds technically can still change business meaning.

:::predict The new meter column is visible in the table definition. Older rows still have no value for it. Does adding the column finish the historical correction?
Check how readers handle historical rows and whether the business requires a backfill. Test an old partition and a new one. A schema change can expose a field without reconstructing past measurements.
:::

```oca-lab
{
  "id": "awsdeng-016-review",
  "type": "branch",
  "title": "Review a table change",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "An old meter row has no calibration value. Zero means a measured offset of zero. How should the report handle missing history?",
      "choices": [
        {
          "label": "Substitute zero for every missing value.",
          "verdict": "avoid",
          "outcome": "The report implies a measurement was made.",
          "explain": "The historical source does not support that claim."
        },
        {
          "label": "Represent unknown calibration explicitly.",
          "verdict": "best",
          "outcome": "Users can distinguish absence from a measurement.",
          "explain": "Zero has a specific business meaning.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The owner supplies a dated calibration register. How should the backfill be tested?",
      "choices": [
        {
          "label": "Copy the latest setting to all dates.",
          "verdict": "avoid",
          "outcome": "Historical readings inherit today's setting.",
          "explain": "A current value may postdate the measurement."
        },
        {
          "label": "Match meter and effective period on a sample across changes.",
          "verdict": "best",
          "outcome": "The sample checks historical applicability.",
          "explain": "Calibration can change over the life of a meter."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming a metadata update edits existing files.** Determine whether historical records need a separate backfill and document how readers interpret the absent field.
- **Treating a rename as harmless.** Preserve both names during a transition and verify the actual table format and reader behavior with old files.
- **Changing meaning without changing the contract.** Use a new field or a documented conversion so old and new values cannot be confused.
- **Applying DDL across formats by analogy.** Check the Athena operations documented for the exact table format, and test in a nonproduction table.
- **Forgetting partition metadata.** For formats with per-partition catalog properties, verify affected partitions instead of assuming table-level changes propagate.
- **Backfilling without a defensible rule.** Preserve null or unknown values when the source evidence cannot establish a historical value.
:::

:::exam-lens Exam focus
- Identify the difference between schema metadata and the contents of existing data files.
- Choose an evolution path based on additions, removals, renames, type changes, and semantic changes.
- Validate old and new records through the intended query engines and catalog paths.
- Recognize that DDL support differs by storage format and partition representation.
- Plan schema conversion and historical backfills with explicit validation and recovery steps.
:::

## Summary

- Schema evolution changes how a table describes data, and may leave existing files unchanged.
- New columns need a defined interpretation for records written before the field existed.
- Renames, type changes, and semantic changes require tests across old and new data.
- Table format and query engine determine which DDL operations are supported.
- Backfills should use an evidenced rule and produce reconcilable output.
- A staged contract rollout reduces the chance of breaking producers and readers together.
