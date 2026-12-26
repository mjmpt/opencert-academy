---
id: dbde-l-010
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-1
lang: en
title: Clean Bronze records into a standardized Silver DataFrame
summary: Normalize and validate bronze records with explicit types, filters, and a
  measurable exception path.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/pyspark/basics
  title: PySpark basics
  checked: '2026-12-13'
  expect:
  - perform basic transformations including row and column operations
- url: https://docs.databricks.com/aws/en/data-engineering/batch-vs-streaming
  title: Batch vs. streaming data processing in Databricks
  checked: '2026-12-13'
  expect:
  - Batch and streaming are two data processing semantics
  - typically involves both stateless processing
  - Materialized view flow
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
A regional food distributor receives nightly order exports from stores. Bronze records contain padded identifiers, inconsistent timestamp strings, invalid quantities, and a few test transactions. The operations team needs a Silver table with typed, validated rows that analysts can trust. The on-call engineer must clean the source without hiding rejected data or changing the meaning of legitimate orders.
:::

## What you need to know
### Bronze and Silver responsibilities
Bronze is the retained landing layer. It preserves source detail and supports replay or investigation. Silver applies row and column transformations that make data consistent for joins and downstream business rules. A clean Silver table is not simply a copy with prettier names. Its schema, null policy, filtering rules, and accepted values need to be explicit. Preserve source identifiers and ingestion metadata when they support lineage and troubleshooting.

Databricks DataFrames represent distributed tabular data. Transformations such as `select`, `withColumn`, `filter`, and `drop` describe a new result. They do not mutate the source DataFrame. Spark can optimize a chain before execution, and an action such as writing the result triggers work. This distinction helps when diagnosing a notebook that appears to run quickly until a display or write executes.

### Make types and null policy deliberate
Schema inference is convenient for exploration, but production transformations should not depend on accidental samples. A string quantity such as `"12"` may be cast to an integer, while a value such as `"twelve"` cannot be interpreted as one. A cast can produce null for an invalid input under the applicable behavior. Measure invalid values before deciding whether to reject, quarantine, or correct them. Do not silently fill every null with zero. Zero is a business value, while null can mean unknown or absent.

Filter conditions should express the business rule, not just make a count look plausible. For example, an order with quantity greater than zero may be valid, but a negative quantity could represent a return in another source. Confirm semantics with the data owner. Parenthesize multiple boolean conditions and use Spark column expressions. A Python `and` does not combine Spark column predicates as intended; use `&` and `|` with parentheses.

### Keep the transformation auditable
Select the required columns explicitly. This limits accidental propagation of personal or operational fields and makes schema changes visible in review. Rename source-specific names into the target convention. Add derived columns only when their meaning is documented. Retain rejected records in a controlled quarantine path when investigation or correction is required. If policy permits dropping invalid rows, publish counts and thresholds so a source-quality regression is visible.

A Silver write should be repeatable for the chosen processing model. A batch rebuild can replace a defined target if the pipeline owns that target and the operation is deliberate. Incremental processing needs an explicit strategy for new and corrected records. This lesson focuses on cleaning transformations, not on treating every write as an append. Confirm the target table, catalog, schema, and write mode before execution.

### Decision table
| Need | Transformation choice | Review question |
|---|---|---|
| Normalize a source field name | `withColumnRenamed` or explicit `select` alias | Will downstream consumers use the target name? |
| Convert a value to a stable type | `cast` with invalid-value checks | What happens when conversion fails? |
| Exclude records by rule | `filter` or `where` | Is the condition approved and measurable? |
| Remove sensitive or unused fields | Explicit `select` or `drop` | Is the output schema least necessary? |
| Preserve malformed source rows | Separate quarantine DataFrame | Can an operator trace a rejected row? |

## How it works in practice
The engineer first reads the governed Bronze table and inspects its schema and sample values. The code below produces a candidate DataFrame. It uses trim and cast expressions, then separates valid rows from rows that need review. The example assumes the source quantity is a string and that zero or negative quantities are invalid for this specific order feed. That is a documented source rule, not a universal rule for sales data.

```python
from pyspark.sql import functions as F

bronze = spark.table("ops.bronze.store_orders")
normalized = (bronze
    .select(
        F.trim("store_code").alias("store_id"),
        F.trim("order_id").alias("order_id"),
        F.to_timestamp("ordered_at").alias("ordered_at"),
        F.col("quantity").cast("int").alias("quantity"),
        F.col("unit_price").cast("decimal(12,2)").alias("unit_price"),
        "_rescued_data", "_ingested_at"))
valid = normalized.filter(
    F.col("store_id").isNotNull() &
    (F.length("store_id") > 0) &
    F.col("order_id").isNotNull() &
    F.col("ordered_at").isNotNull() &
    (F.col("quantity") > 0) &
    (F.col("unit_price") >= 0))
rejected = normalized.filter(~(
    F.col("store_id").isNotNull() &
    (F.length("store_id") > 0) &
    F.col("order_id").isNotNull() &
    F.col("ordered_at").isNotNull() &
    (F.col("quantity") > 0) &
    (F.col("unit_price") >= 0)))
```

In production, avoid duplicating a long predicate if it can become inconsistent. One option is to compute a named validation flag once, then split on it. Check how nulls behave in the predicate: SQL comparisons with null are unknown, not true. The accepted condition therefore needs explicit non-null checks for required fields. Compare valid and rejected counts with the source count and investigate unexpected changes before writing.

```python
checked = normalized.withColumn(
    "is_valid",
    F.col("store_id").isNotNull() & (F.length("store_id") > 0) &
    F.col("order_id").isNotNull() & F.col("ordered_at").isNotNull() &
    F.col("quantity").isNotNull() & (F.col("quantity") > 0) &
    F.col("unit_price").isNotNull() & (F.col("unit_price") >= 0))
valid = checked.filter("is_valid").drop("is_valid")
rejected = checked.filter("NOT is_valid").drop("is_valid")
```

The team records the count of source, valid, and rejected rows for each run. It samples rejected records without exposing sensitive data in notebook output. A sudden rise in cast failures can indicate a changed upstream format rather than bad business activity. The operator pauses the publish step and contacts the source owner. Only after the schema and exception policy are understood does the job write the Silver output.

For an intentional full refresh, the pipeline owner can use a controlled overwrite strategy appropriate to the target table and runtime. For ongoing updates, choose a merge or append pattern based on source change semantics. Do not switch write modes to make a failed job pass without understanding table ownership and downstream expectations. A transformation notebook should be reviewed together with its table contract, quality metrics, and job configuration.

:::predict A Silver transformation converts an invalid amount to null. The final daily total still looks plausible. Which evidence would show whether the conversion lost money from the report?
Keep the source row identifier and raw amount beside the parsing result. Reconcile all input rows against accepted and rejected rows, then compare amounts for the valid subset. A null can disappear from a sum without making the query fail. For example, an unexpected currency separator can affect an entire supplier while leaving other suppliers unchanged. Group failures by source and format. Ask the owner to confirm the intended decimal convention before applying a correction. Replay the affected keys and verify that each appears once in the accepted data.
:::

```oca-lab
{
  "id": "dbde-010-review",
  "type": "branch",
  "title": "Resolve an amount conversion",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "One supplier sends a comma where the parser expects a decimal point. What should the engineer preserve?",
      "choices": [
        {
          "label": "Keep the original value and supplier key in the rejected set.",
          "verdict": "best",
          "outcome": "The correction can be traced to the source.",
          "explain": "A separator can have different meanings across formats.",
          "next": "second"
        },
        {
          "label": "Replace every failed conversion with zero.",
          "verdict": "avoid",
          "outcome": "The report records an invented amount.",
          "explain": "A parsing failure does not establish a zero balance."
        }
      ]
    },
    "second": {
      "prompt": "The supplier confirms its format. How should the repair be checked?",
      "choices": [
        {
          "label": "Reconcile known amounts and row IDs after a scoped replay.",
          "verdict": "best",
          "outcome": "The check covers value accuracy and duplicate writes.",
          "explain": "A retry can correct a value while duplicating the row."
        },
        {
          "label": "Check only that no field is null.",
          "verdict": "avoid",
          "outcome": "Incorrect amounts can still pass.",
          "explain": "Completeness does not establish numeric accuracy."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Casting without measuring failures.** Count null results after conversion and retain rejected source data for review.
- **Filling nulls with convenient constants.** Use a default only when the business meaning supports it.
- **Filtering records based on assumptions.** Confirm return, cancellation, and correction semantics with the data owner.
- **Using `and` between Spark columns.** Use parenthesized column expressions joined with `&` or `|`.
- **Selecting every source column.** Define the Silver contract and keep only fields needed by its consumers.
- **Writing before inspecting counts.** Compare input, accepted, and rejected totals before publishing.
:::

:::exam-lens Exam focus
- Explain how filters, column expressions, casts, and projections create a standardized DataFrame.
- Recognize that transformations are evaluated when an action requires results.
- Choose an explicit response for malformed values and nulls.
- Preserve the difference between source retention and curated Silver output.
:::

## Summary
- Use Bronze as the traceable source and define the Silver contract explicitly.
- Cast and normalize fields only with a known invalid-value policy.
- Keep accepted and rejected rows observable.
- Use DataFrame transformations to select, derive, and filter records.
- Verify counts and target semantics before writing curated data.
