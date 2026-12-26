---
id: dbde-l-011
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-2
lang: en
title: Combine DataFrames without changing the intended grain
summary: Align feed schemas, select join semantics, and validate key cardinality before
  publishing a combined dataset.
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
A healthcare billing group combines claim lines from two acquired clinics. The feeds have matching concepts but different column order, and a provider dimension contains multiple historical rows per provider. The first combined result unexpectedly doubles some claim amounts. The data engineer must choose a union strategy and join condition that preserve the intended grain and expose unmatched records.
:::

## What you need to know
### Union appends rows, it does not match records
A union combines rows from compatible DataFrames. It is not a relational join and does not deduplicate records. In PySpark, `union` resolves columns by position, so equal schemas in different orders can put values under the wrong names. `unionByName` is safer when the input layouts vary, provided the column names and types have been checked. Align types and define a canonical projection before combining sources. Adding missing columns as null is a deliberate schema decision, not a substitute for validating the feed.

A union also preserves duplicate rows. If the same claim arrives in both clinic feeds, the result can contain two copies. Deduplication requires a business key and a rule for choosing the authoritative record. Blind `distinct` removes only rows identical across every selected column. If duplicate claim IDs differ in a timestamp or status, `distinct` will keep both. Establish the target grain first, such as one row per clinic and claim line, then apply deterministic conflict handling.

### Joins depend on keys and cardinality
A join combines columns from rows that satisfy a condition. An inner join retains matching pairs. A left join keeps every left-side row and supplies nulls for missing right-side values. If the right side has multiple matches for a key, a left row appears multiple times. That is often the cause of inflated totals. Before joining, count rows per key on each side and decide whether the right side must be reduced to one row per key.

Use explicit join conditions. A join with no criteria can behave as a cross join, producing every possible pair. A natural join infers its condition from all same-named columns, which can change when a schema gains a field. In production modeling, explicit keys make the intended relationship reviewable. If both inputs contain a column called `status`, qualify it with aliases or project the desired value before selecting the result.

A semi join returns left-side rows with a match, without adding right-side columns. An anti join returns left-side rows without a match. These are useful for existence checks and exception reports. They can avoid creating duplicate output columns when the right table is only a membership test. Choose based on whether the output needs right-side attributes or only match status.

### Validate grain before aggregating
Write down what one row represents before and after each operation. For claim lines, the grain could be clinic, claim ID, and line number. For a provider dimension, the desired join may require a current-record filter or an effective-date condition. Joining only on provider ID can match historical versions as well as current values. A syntactically valid join can still be semantically wrong.

Inspect counts at useful boundaries: source rows, union rows, matched rows, unmatched rows, and output rows. Compare sums of stable measures before and after operations that should preserve those measures. If a join is supposed to enrich rows one-to-one, output row count should not rise. If it does, inspect duplicate keys and the exact predicate. This is data-quality validation, not a guarantee provided by Spark.

### Comparison table
| Operation | Row behavior | Use it when |
|---|---|---|
| `unionByName` | Appends rows, matching named columns | Combining equivalent feeds with aligned contracts |
| Inner join | Keeps matching pairs | Only matched entities belong in the output |
| Left join | Keeps every left row, adds matching right values | Left side defines the output population |
| Semi join | Keeps matching left rows only | Right side is an existence filter |
| Anti join | Keeps left rows with no match | Finding missing dimension or reference records |

## How it works in practice
The clinics deliver claim lines with different column order. Normalize each feed to the same named columns and compatible types, then append. The dimension is filtered to one approved current row per provider before enrichment. Here, `effective_to` being null is the agreed representation of a current row. Validate that assumption against the source contract.

```python
from pyspark.sql import functions as F

north = (spark.table("billing.bronze.north_claims")
    .select(
        F.col("claim_id").cast("string").alias("claim_id"),
        F.col("line_no").cast("int").alias("line_no"),
        F.col("provider_id").cast("string").alias("provider_id"),
        F.col("amount").cast("decimal(12,2)").alias("amount"),
        F.lit("north").alias("clinic")))
south = (spark.table("billing.bronze.south_claims")
    .select(
        F.col("provider").cast("string").alias("provider_id"),
        F.col("amount_paid").cast("decimal(12,2)").alias("amount"),
        F.col("claim").cast("string").alias("claim_id"),
        F.col("line").cast("int").alias("line_no"),
        F.lit("south").alias("clinic")))
claims = north.unionByName(south)
current_provider = (spark.table("billing.silver.providers")
    .filter(F.col("effective_to").isNull())
    .select("provider_id", "display_name", "network"))
result = (claims.alias("c")
    .join(current_provider.alias("p"), on="provider_id", how="left")
    .select("clinic", "claim_id", "line_no", "provider_id",
            "display_name", "network", "amount"))
```

Before publication, check if current provider IDs are unique. A count grouped by `provider_id` should show no key with more than one row. If it does, stop and resolve the dimension rule. Do not add `dropDuplicates` as a quick fix because Spark may keep an arbitrary row when no deterministic ordering is specified. If the source has effective dates, choose the correct record based on the claim date, or use a maintained current dimension according to the agreed model.

The engineer also creates an unmatched report by anti joining the claims to valid providers. That report preserves claim fields for remediation without assigning an invented provider name. A separate matched count and output count prove whether the left join changed the claim grain. These checks should be run on representative data and monitored in the production job.

```python
unmatched = claims.join(current_provider, on="provider_id", how="left_anti")
key_check = (current_provider.groupBy("provider_id")
    .count().filter(F.col("count") > 1))
print("claims", claims.count())
print("enriched", result.count())
print("unmatched", unmatched.count())
print("duplicate dimension keys", key_check.count())
```

The code uses `count()` for clarity, but repeated actions may trigger repeated scans. In a production pipeline, design metrics or persisted intermediate results according to volume and cost. The decision to cache, checkpoint, or materialize is separate from the correctness of the join. Keep the validation logic tied to the job run so a reviewer can see which data was assessed.

For a second feed with an optional new attribute, align the target schema deliberately. With `unionByName` and missing columns enabled, missing fields can be filled with null, but the output contract must define that behavior. If a new column is unexpected, rejecting or quarantining the feed may be safer than silently expanding the model. Schema evolution should follow the table's governance and consumer change process.

:::predict A claim has three lines and two status events. Joining both sets on the claim identifier produces six rows. Can those rows be summed as claim lines?
Each line now appears once per status event. Select the applicable status or aggregate events to one row per claim before joining. Compare the line keys and total with the original three lines.
:::

:::warning Common pitfalls
- **Using positional union on reordered columns.** Project both sources and use `unionByName` for named alignment.
- **Expecting union to remove duplicates.** Define the business key and deterministic conflict rule.
- **Joining a non-unique dimension.** Check right-side key cardinality before enrichment.
- **Leaving the join condition implicit.** State the intended keys explicitly and qualify overlapping names.
- **Aggregating before confirming grain.** Measure row counts and stable totals around the join.
- **Dropping unmatched rows without review.** Preserve them in an exception path when the left population matters.
:::

:::exam-lens Exam focus
- Distinguish row appending with union from row matching with joins.
- Select inner, left, semi, or anti behavior from the desired output population.
- Diagnose row multiplication by examining duplicate keys and join cardinality.
- Align schemas and use explicit conditions for predictable results.
:::

## Summary
- Normalize column names and types before unioning related feeds.
- Union appends rows and does not deduplicate them.
- Join output cardinality depends on key uniqueness and join type.
- Use semi and anti joins for presence checks and unmatched records.
- Validate grain, counts, and measures before publishing.
