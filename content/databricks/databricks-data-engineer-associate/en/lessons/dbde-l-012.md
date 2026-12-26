---
id: dbde-l-012
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-3
lang: en
title: Reshape rows and columns while preserving data meaning
summary: Use projections, filters, casts, and array expansion while documenting the
  resulting row grain.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/pyspark/basics
  title: PySpark basics
  checked: '2026-12-13'
  expect:
  - perform basic transformations including row and column operations
- url: https://docs.databricks.com/aws/en/sql/language-manual/sql-ref-syntax-qry-select-join
  title: JOIN
  checked: '2026-12-13'
  expect:
  - Returns the rows that have matching values
  - Returns all values from the left table reference
  - If you omit the join_criteria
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
A device manufacturer receives telemetry events with an array of sensor readings and a nested location object. Analysts need one row per reading, with selected fields renamed and out-of-scope test devices removed. A prior transformation flattened the array but multiplied event-level fields and made it hard to trace each reading back to its source. The engineer must reshape the data while keeping its grain and lineage clear.
:::

## What you need to know
### Columns, rows, and schemas
Column operations change the fields represented in each row. Use `select` to define the output contract, `withColumn` to derive a value, `withColumnRenamed` to change a name, `cast` to convert a type, and `drop` to remove fields. Each returns a DataFrame. Explicit projections are easier to audit than carrying every source field through several steps. When expressions reference overlapping names after a join, qualify them with the source alias.

Row operations decide which records remain or how rows are arranged. `filter` and `where` keep rows satisfying a predicate. `union` appends rows from another DataFrame. `distinct` removes identical complete rows, not duplicates under an arbitrary business key. Sorting is an explicit operation and can be costly at scale. A stored DataFrame does not promise that later reads preserve its displayed order, so consumers should apply their own ordering when they need it.

### Explode changes the row grain
An array is a collection stored in one input row. `explode` emits a row for each array element. If an event contains four readings, exploding its readings produces four rows. Event-level values such as device ID and event timestamp are repeated across those output rows. This is appropriate when the target grain is one row per reading, but it changes counts and requires a stable reading identifier or an index if individual elements must be distinguished.

The ordinary explode behavior produces no output row for a null or empty array. `explode_outer` preserves the parent row with a null element in those cases. Choose based on the target contract. If the target means “one row per actual reading,” omitting events with no readings may be correct. If the target also tracks events that reported no readings, an outer form or a separate event table may be needed. Do not use an outer explode and then filter away null elements without understanding why it was chosen.

Nested structures can be selected by field path. Project only the elements needed for the target table. If arrays contain structs, exploding the array gives a struct column whose fields can then be selected. Keep an event identifier and ingestion metadata where they support traceability. Avoid duplicating large raw payloads into every exploded row unless consumers need them, because this can increase storage and shuffle volume.

### Filters and structural changes
A filter before explode can remove entire parent events efficiently when the predicate uses only event-level fields. A filter after explode can evaluate each reading. The two are not interchangeable. Filtering parent events for valid device type and then filtering reading values expresses separate rules. If the logic combines both, name each step so reviewers can understand which level is being evaluated.

Use `withColumn` for a derived value such as a normalized unit or validity flag. Use `select` for a final schema rather than repeatedly adding then dropping temporary fields. A cast should be paired with validation when malformed values matter. Renaming a field is not the same as changing its physical type. Treat table schema changes as consumer-facing changes and coordinate them with downstream readers.

### Operation comparison
| Requirement | Operation | Effect on output |
|---|---|---|
| Keep approved device events | `filter` | Removes parent rows that fail a condition |
| Rename or derive a field | `select` or `withColumn` | Changes columns while retaining row count unless expression changes it |
| Expand array elements | `explode` | Can create multiple rows from one parent |
| Preserve parents with empty arrays | `explode_outer` | Can emit a row with a null element |
| Remove exact duplicate records | `distinct` | Compares the complete selected row |
| Set a consumer-facing shape | `select` | Keeps only named output columns and expressions |

## How it works in practice
The source table contains `event_id`, `device_id`, `event_time`, `device_type`, and `readings`, where each reading is a struct with `sensor`, `value`, and `unit`. The target is one row per valid sensor reading. First filter the parent events to the approved device type. Then expand the array, select fields from the struct, normalize names, and validate the reading value.

```python
from pyspark.sql import functions as F

bronze = spark.table("factory.bronze.device_events")
scoped = bronze.filter(F.col("device_type") == "production")
expanded = scoped.select(
    "event_id", "device_id", "event_time",
    F.explode("readings").alias("reading"))
readings = (expanded
    .select(
        "event_id", "device_id", "event_time",
        F.col("reading.sensor").alias("sensor_name"),
        F.col("reading.value").cast("double").alias("reading_value"),
        F.lower(F.trim(F.col("reading.unit"))).alias("unit"))
    .filter(F.col("sensor_name").isNotNull())
    .filter(F.col("reading_value").isNotNull()))
```

The intended grain has changed from one row per event to one row per reading. Thus, output row count may exceed the number of source events. Validate it by counting array elements in the scoped source or by comparing per-event counts before and after. If malformed readings are filtered, record their count separately instead of letting the output count conceal them. The filter for null cast output catches values that did not become a usable numeric measurement, but a production rule may also need range checks by sensor type.

Suppose analysts also need events with no readings for coverage reporting. Keep that information in a separate event-level dataset or use an outer expansion and label the missing-reading case. Mixing null placeholder rows with valid measurement rows in one table can confuse aggregations. The schema should state whether a null `sensor_name` means “no reading,” “bad source record,” or “unknown sensor.” A field with several meanings is difficult to interpret reliably.

Array position can matter when a source sends repeated sensor names. If order is meaningful, preserve an index with the appropriate posexplode function and include it in the target key. Do not assume sensor name alone identifies a reading. Conversely, if order has no business meaning, avoid adding a positional field merely because it exists. Record the chosen target grain in the table description and use a uniqueness check for the resulting key.

Before writing, inspect the output schema and a small sample. Verify that timestamps retain the expected type, numeric values use an appropriate precision, and unit normalization does not merge semantically different units. For example, lowercasing `mW` would change capitalization but not convert milliwatts to watts. Normalization of spelling and conversion of quantities are distinct operations. Unit conversion requires an explicit mapping and formula with domain review.

The pipeline should also plan for schema drift. A newly added field in the nested struct may be safely ignored if it is outside the target contract. A changed field type or renamed array can break the transformation and should trigger a visible failure or quarantine path. Avoid broad exception handling that turns a broken schema into an empty output. A successful job status should mean that the expected records were processed according to the declared rules.

:::predict A pivot produces one column per device type. A new sensor type is absent from the published columns even though its events are present. What should the owner inspect?
Compare the observed categories with the approved pivot list and downstream schema. Decide how to handle new categories explicitly and reconcile counts before and after the reshape.
:::

:::warning Common pitfalls
- **Forgetting explode changes row count.** Define and validate the output grain before comparing totals.
- **Losing the event key.** Carry a source identifier through the transformation for lineage.
- **Using `distinct` as key-based deduplication.** Define the key and tie-breaking policy explicitly.
- **Filtering at the wrong level.** Separate parent-event conditions from element-level conditions.
- **Discarding empty arrays without considering reporting needs.** Choose ordinary or outer expansion from the target contract.
- **Confusing text cleanup with unit conversion.** Apply conversion logic only with an explicit mapping.
:::

:::exam-lens Exam focus
- Predict how row filters, projections, casts, and renames affect a DataFrame.
- Explain why exploding an array changes row count and grain.
- Choose an outer expansion when parent rows with empty or null arrays must remain represented.
- Preserve keys and define the target schema before writing.
:::

## Summary
- Column operations define names, types, and derived values.
- Row operations filter, append, or remove records according to explicit rules.
- Explode turns array elements into rows and changes the data grain.
- Keep parent identifiers and validate malformed or empty elements.
- A clear output contract makes structural changes safer for consumers.
