---
id: dbde-l-005
exam: databricks-data-engineer-associate
objective_ids:
- dbde-ing-3
lang: en
title: Manage Auto Loader schema enforcement and evolution
summary: Separate schema inference, schema evolution, rescued values, and checkpoint progress when operating
  Auto Loader.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ingestion/cloud-object-storage/auto-loader/schema
  title: Configure schema inference and evolution in Auto Loader
  checked: '2026-12-13'
  expect:
  - cloudFiles.schemaEvolutionMode
  - schemaLocation
- url: https://docs.databricks.com/aws/en/ingestion/cloud-object-storage/auto-loader/type-widening
  title: Automatic type widening with Auto Loader
  expect:
  - addNewColumnsWithTypeWidening
  - Public Preview in Databricks Runtime 16.4
  checked: '2026-12-13'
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
A logistics company ingests carrier event files with Auto Loader. One carrier adds `dock_code` to its JSON records, while another sends a string where the agreed schema says integer. The pipeline stops during the morning delivery window. The engineer needs to understand the inference location, choose an evolution mode, and restart without discarding unexpected data.
:::

## What you need to know

### Schema inference is a durable input contract
Auto Loader discovers files incrementally and can infer a schema rather than requiring a manually maintained schema before the first run. Inference is not the same as a data quality guarantee. For JSON, CSV, and XML, whose files do not encode types in a standard way, Auto Loader infers columns as strings by default. This avoids silently choosing a narrow type from an early sample, but downstream logic must parse and validate values. Parquet and Avro carry type information; Auto Loader samples files and merges observed schemas. A pipeline should therefore make its expected types explicit at the layer where the business contract is enforced.

Schema information is stored separately from the stream checkpoint under the configured `cloudFiles.schemaLocation`, in a `_schemas` directory. The schema location records the evolving input shape. The checkpoint tracks stream progress. These locations have different jobs and both must persist across restarts. Recreating them casually can cause reprocessing, loss of schema history, or a stream that behaves like a new ingestion. Give each independent source workload its own checkpoint and schema location. Do not share them across unrelated prefixes or tables.

### Evolution modes control what happens when fields change
With `addNewColumns`, Auto Loader detects added columns, updates the schema location, and then stops with `UnknownFieldException`. The stream must restart to process data with the new schema. This deliberate stop gives pipeline orchestration an opportunity to restart while preserving a visible schema change. It does not widen existing fields by default. A column that changes from integer to string is not simply accepted as a compatible addition.

With `rescue`, the stream does not evolve the declared schema for new columns. Unexpected fields are retained in the rescued data column, allowing operators to inspect them without stopping the stream. This trades immediate structured access for continuity. `failOnNewColumns` stops on a new field and does not update the schema automatically, so an operator must change the supplied schema or address the offending input. `none` ignores new fields unless a rescued data column is configured. These choices express different risk tolerances, not just convenience.

If a schema is supplied directly, the default evolution behavior differs from the no-schema case. A provided schema defaults to `none`, while inference without a provided schema defaults to `addNewColumns`. Also, `addNewColumns` is not allowed when the schema is explicitly provided; schema hints can guide inference while retaining the evolution pattern. Confirm the mode and schema inputs together during review. A mode name alone does not tell you what happens if a field changes type.

### Batch and streaming are separate execution choices
Auto Loader is commonly used through Structured Streaming, where the source is processed incrementally and checkpoints track progress. It also supports batch-style execution patterns. In either case, schema evolution behavior must be planned with orchestration. Databricks recommends configuring streams with Lakeflow Jobs so they restart after the schema change exception. An operator should know whether a scheduled run is a one-shot batch, a continuously running stream, or a pipeline-managed update. A restart policy that retries indefinitely without alerts can hide a repeated bad schema change.

| Mode | New column outcome | Best operational use |
|---|---|---|
| `addNewColumns` | Schema updates, stream stops, restart required | Accept additive fields with reviewed automatic restart |
| `rescue` | Unexpected field is stored in rescued data | Keep ingestion running while triaging changes |
| `failOnNewColumns` | Stream stops without auto schema update | Require explicit schema approval before continuation |
| `none` | New fields ignored unless rescued column is enabled | Stable contract where unmodeled fields are intentionally excluded |

## How it works in practice

The logistics team configures a streaming read for JSON. Its schema directory and checkpoint live in durable, workload-specific storage. The table write is illustrative; the key control is the source options and restart-aware job configuration:

```python
from pyspark.sql import functions as F

source = (spark.readStream
    .format("cloudFiles")
    .option("cloudFiles.format", "json")
    .option("cloudFiles.schemaLocation", "/Volumes/main/ops/schema/carrier_events")
    .option("cloudFiles.schemaEvolutionMode", "addNewColumns")
    .option("cloudFiles.rescuedDataColumn", "_rescued_data")
    .load("/Volumes/main/landing/carrier_events"))

(source.writeStream
    .option("checkpointLocation", "/Volumes/main/ops/checkpoints/carrier_events")
    .toTable("main.bronze.carrier_events"))
```

The platform team tests the first batch with representative historical files. They inspect inferred column names, data types, and the rescued column. They verify the job can restart using the same checkpoint and schema location. In production, the new `dock_code` field triggers an `UnknownFieldException` in `addNewColumns` mode after the schema is updated. The Lakeflow Job restarts the task, after which the new field is available. The first restart failure is observable and should be included in monitoring expectations rather than treated as a mysterious outage.

The integer-to-string mismatch deserves separate treatment. Adding columns does not change the type of an existing field. Depending on the format and configured behavior, incompatible data can be rescued rather than silently coerced. The engineer should inspect `_rescued_data`, identify the source records, and decide whether the producer violated its contract. A parsing cast in the silver transformation should handle valid numeric strings only after a quality rule reports malformed values. Blindly casting and dropping invalid rows would turn an upstream change into silent loss.

Schema evolution should have an owner. The data producer owns the contract and should communicate planned field additions or type changes. The ingestion owner decides whether a new field belongs in bronze and how to expose it downstream. The table consumer decides when a change is safe for dashboards and models. For breaking changes, version the source feed or stage the altered schema separately. These practices keep an automatic additive update from becoming an unreviewed downstream breaking change.

Use the rescued data field as evidence, not as a permanent substitute for schema management. Build a review query that samples rescued values, groups them by source file, and reports unexpected keys to the owner. After the contract is updated, promote fields into typed columns and retain a regression fixture. That gives the next pipeline change a concrete input example. Keep the fixture representative but free of customer secrets or unnecessary personal data.

:::predict A producer adds a field and the stream stops at the change. A teammate wants to delete the checkpoint. Which information should the operator obtain first?
Inspect the detected schema, configured evolution behavior and actual error. Decide whether the field is approved for the target. Preserve processing state while resolving the schema change.
:::

:::warning Common pitfalls
- **Treating schema inference as type enforcement.** Validate data types and business constraints downstream.
- **Sharing schema or checkpoint locations.** Isolate state for every independent source workload.
- **Expecting an additive mode to change existing types.** Handle type changes as a contract event.
- **Ignoring the expected restart.** Configure job recovery and alert on repeated failures.
- **Choosing `none` without considering data loss.** New fields can be ignored unless rescue is configured.
:::

:::exam-lens Exam focus
- Identify where Auto Loader persists schema and streaming progress.
- Predict behavior when a new field appears under each evolution mode.
- Distinguish additive column evolution from a type change.
- Select a restart and rescue strategy that preserves evidence and controls downstream impact.
:::

## Summary

- Auto Loader stores schema history at `schemaLocation` and progress at a checkpoint.
- JSON fields infer as strings by default; inference does not validate business meaning.
- `addNewColumns` updates schema and stops the stream for restart on new columns.
- Rescue mode preserves unexpected fields without evolving the declared schema.
- Schema and checkpoint paths must be durable and isolated by workload.
