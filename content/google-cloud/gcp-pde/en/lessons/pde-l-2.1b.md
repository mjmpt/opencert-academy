---
id: pde-l-2.1b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-2.1]
lang: en
title: "Pipeline planning: schemas, contracts, partitioning and incremental loads"
summary: "Incremental loads stand or fall on the watermark design. Overlap windows absorb late commits that strict watermarks miss. Schema contracts turn source changes into managed migrations. Event date partitioning enables pruning, expiry, and slice reruns. Backfill is a designed capability, not an improvised reload."
origin: ai-draft
sources:
  - url: https://cloud.google.com/bigquery/docs/schemas
    title: "Specifying a schema in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["schema"]
  - url: https://cloud.google.com/datastream/docs/overview
    title: "Datastream overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Datastream"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An orders pipeline reloads the full table every night because nobody trusts incremental loads. At half a terabyte and growing, the nightly window no longer fits, and finance keeps asking why yesterday numbers change when history is rewritten. The engineer must design an incremental pattern with a reliable watermark column, a schema contract that survives source changes, and a backfill procedure that can repair a bad week without reloading three years. The plan has to convince both the source team and the warehouse team.
:::

## What you need to know

### Incremental loads need a trustworthy watermark

Incremental processing reads only what changed since the last successful run. The watermark column records progress, commonly an updated timestamp, a monotonically increasing sequence, or a change capture position. Timestamps alone are treacherous because a transaction can commit late with an earlier timestamp, so the safe pattern pairs a watermark with an overlap window: read a slice slightly wider than the last position, then deduplicate or merge by key in the target. Change data capture from Datastream removes the watermark guesswork for supported databases by streaming committed changes directly. The planning decision is per source: timestamp plus overlap where capture is unavailable, CDC where it is available, and full reload only for small reference data. Exam stems that punish full reloads mention growing windows and unchanged history. The fix they expect is a watermark design with overlap, or CDC, never a bigger nightly window.

### Schema contracts for evolving sources

Sources evolve. Columns arrive, types widen, and values gain new codes. A pipeline plan states how each change is handled before it happens in production. Compatible additions such as a new nullable column can flow through with a schema update. Breaking changes such as a renamed field or a narrowed type need a versioned contract, a dual write or a view that preserves the old shape during transition, and a communicated cutover date. BigQuery table schemas can be updated to add columns, and load jobs can autodetect with caution, but autodetect on production feeds turns surprises into silent structure changes. The plan names the schema owner, the validation step on ingest, and the rejection path for records that violate the contract. Stems that show downstream jobs breaking on a source change are asking for contract enforcement at the boundary, with versioning where the change is breaking.

### Partitioning follows access and retention

Warehouse tables should be partitioned by the dimension jobs filter and expire on, most often event date. Partitioning lets an incremental load overwrite one day slice instead of rewriting history, lets queries prune to the needed days, and lets retention drop old partitions without a delete scan. The partition column must be present and reliable in every record, including late arrivals that belong to earlier partitions. Integer or date partitioning suits event time. Ingestion time partitioning suits appends where event time is unreliable, at the cost of late records landing in the arrival day partition. Planning chooses event time where business queries think in event time, and states how late data rewrites old partitions within the allowed lateness window. Exam options that partition by an ingestion accident while queries filter by event date sell the wrong pruning benefit.

### Backfills are a designed capability

Backfill means rerunning history through the corrected pipeline. A well planned pipeline makes backfill routine: runs are parameterized by date range, writes are idempotent per partition, and outputs land in a scratch partition until validation passes. The repair procedure then reads the bad week, transforms with fixed logic, reconciles counts, and swaps partitions. Without those properties, a backfill becomes a risky full reload with a manual merge. Planning also sets the backfill horizon. Late data beyond the horizon lands in a correction flow with manual review instead of silently rewriting closed periods that finance already reported. The exam pattern is steady: options that support ranged, idempotent reruns with validation beat options that treat the pipeline as a one way nightly ritual. Reliability includes the ability to fix history safely.

### Schema validation at the boundary

Schema contracts fail politely only when validation sits at ingest. The landing stage checks field presence, types, code lists, and key uniqueness against the registered contract, routing violations to quarantine with reasons instead of letting them poison curated tables. Validation rules derive from producer agreements, including which fields may arrive null and which measurements must fall in plausible ranges. Breaking changes rejected at the boundary trigger contract renegotiation, while compatible additions pass with a schema version bump and downstream notice. Without boundary validation, schema drift surfaces as wrong numbers weeks later in consumer reports. Exam stems describing downstream breaks after source changes expect enforcement at ingest, version handling for breaks, and quarantine for violators. The pattern mirrors API design: strict at the edge, forgiving inside. Landing raw evidence remains immutable, so rejected records stay available for producer fixes and replay after the contract is honoured.

## How it works in practice

The incremental job reads orders updated since a watermark, overlaps by two days for late commits, and merges by order identifier into a date partitioned table. The merge statement below applies one day slice with its late correction companions.

```sql
MERGE `data-prod-01.curated.orders` AS target
USING (
  SELECT * EXCEPT (ingest_seq),
    ROW_NUMBER() OVER (PARTITION BY order_id ORDER BY ingest_seq DESC) AS rn
  FROM `data-prod-01.raw.orders_incremental`
  WHERE DATE(updated_at) BETWEEN DATE '2026-12-07' AND DATE '2026-12-09'
) AS source
ON target.order_id = source.order_id
WHEN MATCHED AND source.rn = 1 THEN UPDATE SET target.status = source.status, target.total = source.total
WHEN NOT MATCHED AND source.rn = 1 THEN INSERT (order_id, status, total) VALUES (source.order_id, source.status, source.total)
```

The overlap window absorbs late commits, the row number keeps the newest version per order, and the merge updates in place instead of doubling rows. Nightly runtime falls from hours to minutes because only three days of changes move. When a pricing bug is found, the same job reruns a defined week into the merge with corrected logic, and finance confirms closed periods before the horizon stay untouched. History repair becomes a procedure instead of an emergency.

Adding boundary checks to the orders feed, the landing job quarantines records missing order identifiers and a batch whose status codes left the agreed list. The producer fixes its mapping the same day, and replay of the quarantined slice restores completeness before finance close. A later compatible addition of a coupon code column passes validation with a version note, and downstream marts absorb it in the next sprint without incident. Schema governance becomes a same day conversation instead of a monthly forensic exercise.

### Comparison

| Planning choice | Sound option | Trap option |
| --- | --- | --- |
| Change detection | CDC or watermark plus overlap | Full reload every night forever |
| Schema change | Versioned contract with validation | Autodetect and hope downstream survives |
| Partition key | Event date used by queries | Ingestion accident unrelated to queries |
| Backfill | Ranged idempotent rerun with checks | One way job that cannot repair history |

Planning questions reward designs that stay correct as data grows and sources change. Static one night designs decay.

:::warning Common pitfalls
- Using a timestamp watermark with no overlap for late commits.
- Letting autodetect redefine production schemas silently.
- Partitioning by ingestion time while queries filter by event date.
- Building a pipeline that cannot rerun a date range idempotently.
- Rewriting closed finance periods during a routine backfill.
:::

:::exam-lens Exam focus
- Choose CDC or watermark plus overlap for incremental detection.
- Version schema contracts and validate at the ingest boundary.
- Partition by the date queries filter and retention expires on.
- Design ranged, idempotent backfills with a correction horizon.
:::

:::predict The source transaction log shows a commit at 02:14 with updated_at 01:58, earlier than the pipeline’s saved 02:00 watermark; the nightly run omitted that row, while its key is stable. What change prevents this late commit from being lost on future runs?
Read an overlapping window behind the saved timestamp and merge or deduplicate by the stable key. The commit arrived after the strict cutoff despite carrying an earlier update timestamp, so a strict greater-than watermark repeats the omission. A bounded overlap catches it, and key-based merge makes the replay safe.
:::

## Summary

- Incremental loads stand or fall on the watermark design.
- Overlap windows absorb late commits that strict watermarks miss.
- Schema contracts turn source changes into managed migrations.
- Event date partitioning enables pruning, expiry, and slice reruns.
- Backfill is a designed capability, not an improvised reload.
