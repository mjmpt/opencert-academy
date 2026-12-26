---
id: dbde-l-013
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-4
lang: en
title: Deduplicate records and aggregate at the right grain
summary: Deduplicate records and aggregate at the right grain.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/pyspark/reference/classes/dataframe/dropDuplicates
  title: DataFrame dropDuplicates reference
  checked: '2026-12-13'
  expect:
  - List of columns to use for duplicate comparison
- url: https://docs.databricks.com/aws/en/structured-streaming/deduplication
  title: Deduplicate streaming records
  checked: '2026-12-13'
  expect:
  - Drop exact duplicate records
  - The operator doesn’t evict state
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
A regional food distributor receives repeated point-of-sale events after store terminals reconnect. Finance also needs daily totals by store and product, while auditors require a reproducible explanation of how retries were handled. The data engineer must define the event identity before aggregation, preserve legitimate repeated sales, and make the output grain explicit.
:::

## What you need to know

### Start with the record identity
Deduplication is a business rule expressed as a key. Two rows are duplicates only when the chosen fields represent the same event under the source contract. A transaction ID alone may be sufficient if the source guarantees global uniqueness. If IDs are unique only inside a store, the key must include the store. Including mutable attributes such as amount or customer name can let a corrected copy survive as a second event. Leaving those attributes out means the retained row may be arbitrary when conflicting versions arrive. Identify whether the source is retrying identical events or sending revisions. Revisions need ordering and update logic, not blind duplicate removal.

For a batch DataFrame, `dropDuplicates()` compares every column by default. Supplying a subset compares only the listed fields. The operation returns a DataFrame, so assign the result and continue the transformation from it. It does not declare which conflicting row is newest. When a rule says “keep the latest version,” use a window ordered by a trustworthy event timestamp and stable tie-breaker, then filter to row number one. Document how ties and null identifiers are handled.

### Aggregations and grain
An aggregation groups rows by key columns and computes measures such as counts, sums, minima, and maxima. The grouping columns define the output grain. If the requirement is one row per business date, store, and item, group by exactly those values. Add fields like payment method only when the desired output should split totals by payment method. A common defect is to include a descriptive column in the group list, accidentally producing several rows where stakeholders expected one.

Aggregate after deduplication when duplicate source events would inflate measures. Validate both stages: compare input and distinct event counts, and reconcile sums against a trusted source report. A total that looks plausible can still be wrong if the key collapsed legitimate separate events. Use `countDistinct` only when the requested metric is distinct entities; it is not a substitute for defining event identity.

Nulls require a policy. Grouping collects rows with null grouping values into a group, but a null event key does not identify a retry safely. Quarantine or explicitly handle such rows before deduplication. Likewise, monetary data should use an appropriate fixed precision type from ingestion onward. Rounding each row before summing can differ from summing exact values and rounding once.

### Batch and streaming behavior
In streaming, deduplication keeps state across triggers. Without bounded state, a long-lived stream can retain keys indefinitely. A watermark tells the engine how late event-time data may be considered and allows old state to be removed. With `dropDuplicates`, the watermarked event-time column must be part of the key for state eviction. This means records with the same transaction ID but different timestamps are distinct keys. `dropDuplicatesWithinWatermark` can deduplicate by a key that excludes event time, but the event-time watermark is still required and late records outside the accepted horizon can be dropped. Choose the horizon from the source’s lateness contract and business tolerance, then monitor late data and dropped duplicates.

A watermark is not a guarantee that every late event is retained. It is a bound used for state management and late-data handling. If financial reconciliation requires unbounded correction, use a durable correction or backfill process. Do not select a short watermark solely to lower state size without confirming the impact on delayed store uploads.

## How it works in practice

The distributor receives a batch with transaction_id, store_id, event_time, item_id, quantity, unit_price, and retry metadata. The source contract says transaction IDs are unique only within a store. The engineer first removes exact retry copies by the composite event key, then aggregates at the agreed reporting grain. The following example assumes that unit_price is a decimal column and that invalid keys were quarantined upstream.

```python
from pyspark.sql import functions as F

unique_events = raw_sales.dropDuplicates(["store_id", "transaction_id"])
daily_item_sales = (
    unique_events
    .withColumn("business_date", F.to_date("event_time"))
    .groupBy("business_date", "store_id", "item_id")
    .agg(
        F.sum(F.col("quantity") * F.col("unit_price")).alias("gross_sales"),
        F.count("*").alias("sale_events"),
        F.sum("quantity").alias("units")
    )
)
```

The first operation expresses the retry identity. The aggregation then gives one row per date, store, and item. Before publishing, compare the number of unique events with the raw count and inspect examples where the same composite key has different amounts. `dropDuplicates` would select one such row without implementing a latest-version rule. If the source sends corrections, sort by a trusted update sequence and select the intended version before calculating totals. Write the output to a Silver or Gold table only after reconciliation.

| Requirement | Suitable operation | Important check |
|---|---|---|
| Remove identical retries in a batch | `dropDuplicates` with source key | Confirm key scope and conflicting payloads |
| Keep latest correction | Window ordered by source version | Define deterministic tie handling |
| Count events per reporting grain | `groupBy` and `count` | Ensure grouping columns match the requested grain |
| Deduplicate a stream with bounded lateness | Watermark and streaming deduplication | Understand late-row dropping and state horizon |

For a stream, define event time and watermark explicitly. If exact duplicates include the event timestamp, `dropDuplicates(["store_id", "transaction_id", "event_time"])` can use that timestamp in the key with a watermark. If the intended duplicate key excludes event time, use the documented within-watermark operator and validate its lateness behavior for the selected runtime. A batch that is replayed should also be idempotent at the output boundary, so rerunning it does not double-count already published data.

:::predict A distributor receives two identical copies of the same purchase order and a later revision with a new quantity. What does a distinct row count miss?
It can remove the exact duplicate while leaving both versions. Define the order and line key, the authoritative revision sequence and a tie rule. Select the applicable version before adding quantities.
:::

```oca-lab
{
  "id": "dbde-013-review",
  "type": "branch",
  "title": "Reconcile a revised purchase order",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The older revision arrived last. Which field should determine the current order?",
      "choices": [
        {
          "label": "Use the producer's verified revision sequence.",
          "verdict": "best",
          "outcome": "The correction remains current despite delayed delivery.",
          "explain": "Arrival time can differ from business order.",
          "next": "second"
        },
        {
          "label": "Keep the last file received.",
          "verdict": "avoid",
          "outcome": "The older quantity replaces the correction.",
          "explain": "Transport delays can reverse delivery order."
        }
      ]
    },
    "second": {
      "prompt": "Two rows share a revision number but disagree on quantity. Which total is defensible?",
      "choices": [
        {
          "label": "Use the larger quantity automatically.",
          "verdict": "avoid",
          "outcome": "The total includes an unsupported choice.",
          "explain": "Quantity is not a revision indicator."
        },
        {
          "label": "Hold the disputed line for source reconciliation.",
          "verdict": "best",
          "outcome": "The conflict remains visible before aggregation.",
          "explain": "The revision rule gives no winner in this tie."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a transaction ID as globally unique.** Confirm whether the source scopes it by tenant or store before deduplicating.
- **Collapsing corrections as retries.** Compare payload versions and use an ordered update rule when events can change.
- **Adding a descriptive field to the group list casually.** Check that every grouping column belongs in the requested reporting grain.
- **Using count when the metric means unique customers.** Choose the measure that matches the business definition.
- **Ignoring null keys.** Route unidentifiable records through an explicit quarantine or remediation policy.
- **Assuming the watermark preserves every late event.** Agree on lateness tolerance and reconcile events that fall outside it.
:::

:::exam-lens Exam focus
- Define a deduplication key from the source contract.
- Separate duplicate retries from changed records that require correction handling.
- Infer output grain from aggregation grouping columns.
- Distinguish batch deduplication from stateful stream deduplication with watermarks.
- Validate that deduplication does not remove legitimate events or inflate totals.
:::

## Summary

- Deduplication is only correct when its key reflects the event contract.
- Aggregation grain is determined by the grouping columns.
- Streaming deduplication uses state and watermark behavior that must match lateness needs.
- Spark tuning starts with a baseline, a measured bottleneck, and a controlled change.
- Dataset type selection follows persistence, freshness, consumers, and source update patterns.
