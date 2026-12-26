---
id: dbde-l-003
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-ing-1
lang: en
title: Ingest changing files without replaying the source blindly
summary: Choose between Auto Loader and COPY INTO for incremental cloud file ingestion, with checkpoints and schema
  controls.
origin: ai-draft
sources:
- url: https://docs.databricks.com/en/ingestion/cloud-object-storage/auto-loader/index.html
  title: What is Auto Loader?
  checked: '2026-12-13'
  expect:
  - What is Auto Loader?
- url: https://docs.databricks.com/en/ingestion/cloud-object-storage/copy-into/index.html
  title: Get started using COPY INTO to load data
  checked: '2026-12-13'
  expect:
  - COPY INTO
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
A logistics team receives carrier delivery files in cloud object storage throughout the day. The current notebook lists the full directory and reloads every file on each run, creating duplicate records and long runtimes. The operator must select an incremental ingestion pattern, preserve restart state, and decide how new columns should be handled before the data enters a governed Bronze table.
:::

## What you need to know

### Separate file discovery from table writes

An ingestion design must answer how new files are discovered, how processed files are remembered, how records are written, and what happens when the source schema changes. Reading a path repeatedly without state can cause a replay. A robust pipeline uses a supported incremental mechanism and an explicit destination. It also makes retries safe enough for the expected delivery behavior.

Databricks offers Auto Loader for incremental file ingestion and `COPY INTO` for idempotent file loading into Delta tables. They solve related needs with different operational models. Auto Loader is a Spark data source designed for scalable file discovery and streaming ingestion. `COPY INTO` is a SQL command that loads new files from a path into a Delta table and tracks files already loaded. The file volume, arrival rate, processing mode, schema behavior, and desired pipeline interface guide the choice.

### Auto Loader maintains discovery progress

Auto Loader uses the `cloudFiles` source format. A streaming query reads files from cloud storage and writes rows to a destination. Its checkpoint records progress and supports recovery after a restart. The checkpoint must be stored at a durable, unique location for that streaming query. Deleting or reusing it carelessly can cause files to be rediscovered or processing state to become inconsistent. Keep checkpoint paths separate across independent streams and protect them from ad hoc cleanup.

Auto Loader can use directory listing or file notification modes, with configuration and cloud-specific prerequisites. Listing is straightforward for many cases, while notifications can reduce repeated listing work at larger scale when properly configured. Do not select a mode based only on theoretical scale. Check permissions, event infrastructure, file arrival patterns, and operational ownership. A pipeline should be tested with late-arriving files, retries, and a controlled restart.

Schema inference and evolution are also explicit decisions. Auto Loader can infer an initial schema and can capture newly observed columns in a schema location. Depending on the configured evolution mode, an added column may update the schema and restart or otherwise affect the stream. Production pipelines should set the expected behavior and define what happens when a field type changes or malformed data arrives. Schema evolution is not a substitute for data quality validation.

### COPY INTO is a SQL-oriented incremental load

`COPY INTO` loads files from cloud storage into a Delta table and can avoid reloading files it has already processed. It is often convenient for a scheduled or manually initiated batch load. Because the command records load history with the target table, rerunning it against the same source location can process newly arrived files without a custom directory scan. The table and source access still require correct permissions and configuration.

A file selection can be constrained by source path, file format, options, and patterns. A production run should use a stable source convention and validate that the selected files match the intended batch. If source files are overwritten in place, moved, or represented by duplicate copies under new names, the expected idempotence behavior may not match the business meaning of a record. Ingestion deduplication by file identity does not automatically deduplicate repeated business events inside different files.

### Batch and streaming are operating modes, not data quality guarantees

Batch ingestion runs at chosen intervals and processes a bounded set of available files. Streaming ingestion continuously or incrementally processes arrivals using persisted state. Both can be designed to avoid rereading already handled files. A scheduled batch can be simpler when a source delivers one daily partition. A stream can reduce latency when arrivals are continuous and downstream consumers need fresh data.

In either mode, preserve raw source fields where practical and add ingestion metadata such as source file and processing time according to the data design. Write to a Bronze layer, then validate and standardize in downstream transformations. A successful file read does not prove that records meet business rules. Monitor row counts, corrupt records, schema changes, and source delays.

| Need | Auto Loader | COPY INTO |
|---|---|---|
| Pipeline interface | Spark streaming or available batch modes | SQL command, commonly scheduled batch |
| Progress state | Streaming checkpoint and schema location as configured | Load tracking associated with the target table |
| File discovery | Listing or supported notification modes | Scans the specified source path and selects unprocessed files |
| Schema handling | Inference and configurable evolution behavior | Explicit schema and SQL options govern load interpretation |
| Good fit | Ongoing scalable arrival stream with checkpointed processing | Repeatable SQL-based file ingestion into Delta |

## How it works in practice

The logistics team receives newline-delimited JSON files continuously. It decides to use Auto Loader because arrival latency matters and the pipeline already runs as a Lakeflow pipeline. The target is a Bronze Delta table. The schema location and checkpoint are durable paths dedicated to this pipeline. A simplified PySpark pattern is:

```python
from pyspark.sql.functions import current_timestamp, input_file_name

source = (spark.readStream
    .format("cloudFiles")
    .option("cloudFiles.format", "json")
    .option("cloudFiles.schemaLocation", "s3://company-state/bronze/carrier/schema")
    .load("s3://company-landing/carrier/"))

bronze = (source
    .withColumn("_ingested_at", current_timestamp())
    .withColumn("_source_file", input_file_name()))

(bronze.writeStream
    .option("checkpointLocation", "s3://company-state/bronze/carrier/checkpoint")
    .toTable("main.logistics.bronze_carrier_events"))
```

The paths illustrate object storage locations. In a real workspace, use the approved storage access pattern and verify that the pipeline identity has the needed privileges. The team validates the format, schema location, checkpoint uniqueness, and target table before enabling the production schedule. It tests a new file, a restart, a late file, and a file with an additional optional field in a nonproduction target. It then confirms counts and schema behavior.

If the same team instead receives a daily partner export and only needs a scheduled load, a SQL task can use `COPY INTO`:

```sql
COPY INTO main.logistics.bronze_carrier_events
FROM 's3://company-landing/carrier/daily/'
FILEFORMAT = JSON
FORMAT_OPTIONS ('multiLine' = 'false');
```

The operator should confirm that the platform accepts the chosen format options for the specific data, and that the table's column structure matches the incoming records. Test repeat execution and an additional file so the team understands how the load history behaves. If a partner reissues a corrected file under a new name, the job may ingest it as a new file. That correction policy belongs in the downstream data model, not in an assumption about file tracking.

:::predict The source publishes a corrected file under its old name. Yesterday's records already reached the target. What must a recovery plan identify before resetting ingestion state?
Identify the corrected delivery, affected business keys and earlier writes. Decide how corrected rows replace those versions. Replaying a directory can repeat unrelated history.
:::

:::warning Common pitfalls
- **Rereading the entire source path on every run.** Use an incremental mechanism with durable progress state.
- **Reusing or deleting a checkpoint casually.** Treat checkpoint and schema locations as pipeline state with clear ownership.
- **Assuming file idempotence equals business-event deduplication.** Different files can contain the same logical event.
- **Allowing schema changes without a defined response.** Set evolution behavior and validate type changes.
- **Choosing notifications without owning their cloud prerequisites.** Verify permissions, setup, and maintenance responsibilities.
- **Assuming successful ingestion means valid data.** Monitor counts, malformed records, freshness, and downstream quality checks.
:::

:::exam-lens Exam focus
- Select Auto Loader or `COPY INTO` based on arrival pattern and pipeline interface.
- Explain how checkpoints or load tracking support incremental processing.
- Identify schema inference and evolution as explicit configuration choices.
- Distinguish file-level tracking from business-level deduplication.
:::

## Summary

- Incremental ingestion needs explicit discovery, progress, schema, and retry behavior.
- Auto Loader uses `cloudFiles` and checkpointed processing for file arrivals.
- `COPY INTO` is a SQL-oriented incremental load into a Delta table.
- Checkpoint and schema locations are durable state and should be unique to a stream.
- Schema evolution needs a defined operational response.
- Validate file contents and business semantics after transport succeeds.
