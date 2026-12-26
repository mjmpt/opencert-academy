---
id: pde-l-3.2b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-3.2]
lang: en
title: "BigQuery table design: partitioning, clustering and query cost control"
summary: "Partitioning prunes whole segments by the range filter column. Clustering skips blocks for selective keys inside partitions. Required partition filters stop accidental full history scans. Columnar projection means star selects bill for unread data. Job history turns cost surprises into a fixable list."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/bigquery/docs/partitioned-tables
    title: "Introduction to partitioned tables (Google Cloud)"
    checked: 2026-12-10
    expect: ["partitioned"]
  - url: https://cloud.google.com/bigquery/docs/best-practices-costs
    title: "Estimate and control costs in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["cost"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
The finance warehouse grows past a petabyte. Month end reports scan the entire journal history because queries filter by account in one place and by date in another, and the bill triples while nobody can explain which queries waste bytes. The engineer must redesign the core tables with partitioning and clustering matched to real filters, teach query writers to prune, and instrument cost reporting so wasteful patterns get fixed instead of merely paid for every month.
:::

## What you need to know

### Partitioning prunes by the filter column

Partitioning divides a table into segments by a partition column, most often a date or integer key. Queries that filter on that column read only matching partitions, which reduces bytes scanned and cost directly. Queries that ignore the partition column gain nothing, which is why the partition key must match the dominant filter in real workloads. Date partitioning on posting date suits finance queries that think in periods. Ingestion time partitioning suits append logs queried by arrival. Partition expiration deletes old segments automatically, aligning storage cost with retention. Limits exist per table on partition counts, so a high cardinality key such as customer identifier is usually a clustering choice rather than a partitioning choice. Exam options that partition by a column nobody filters on add operational shape with zero pruning benefit. Match the key to the workload phrase in the stem.

### Clustering orders inside partitions

Clustering sorts rows within each partition by one or more clustering keys, improving filter performance on those columns without the strict segment boundaries of partitioning. A journal table partitioned by posting date and clustered by account code lets a query for one account scan a narrow slice of each relevant partition. Clustering suits high cardinality filters such as customer or account, where partitioning would explode partition counts. Automatic reclustering maintains order as data arrives, with behaviour that improves over time rather than instantly. Partitioning and clustering compose: prune by date first, then skip blocks by account. Exam stems that combine a date range with a selective customer filter describe exactly this composition. Choosing only one mechanism leaves the other filter to scan. The table design lesson is to name both dominant filters and assign each its mechanism.

### Require filters that make pruning possible

Table design alone does not save money when queries omit the partition filter. BigQuery can require partition filters on partitioned tables, which forces query writers to state a date range and prevents accidental full scans. Query review then checks two habits: filter on the partition column with a bounded range, and project only needed columns because columnar storage reads selected columns. SELECT star habits and missing date bounds are the daily waste patterns behind surprise bills. The cost controls page emphasises estimating bytes before running large queries, which the dry run capability supports. Exam options that only enlarge capacity to absorb wasteful queries treat the symptom. Options that require partition filters, fix the worst queries, and report bytes per job attack the cause. Both capacity and discipline matter, in that order of preference for permanent fixes.

### Measure bytes, slots, and results

Cost control needs measurement before optimisation theatre. Job history in INFORMATION_SCHEMA shows bytes billed, slots consumed, user, and query text per job. Reports group spend by user, by scheduled job, and by dashboard to find the twenty percent of queries causing eighty percent of bytes. Slot based editions add reservation management, where commitments and assignments shape capacity for peak periods, a topic the resource optimisation lessons revisit. The engineer fixes drivers in order: missing partition filters, star selects over wide tables, repeated dashboard queries that could use aggregated serving tables, and finally capacity sizing. Each fix gets before and after bytes recorded. Exam stems that ask why the bill tripled expect this measurement habit before any new hardware. Unmeasured optimisation is guessing with a budget.

### Materialized logic for repeated finance questions

Some queries repeat so predictably that recomputing them nightly is waste wearing a correctness costume. Finance close packs, auditor samples, and board packs re aggregate the same partitions with the same definitions on schedules everyone knows. Materialising those answers during the pipeline replaces repeated scans with small serving tables whose lineage still traces to curated sources. Incremental materialized views maintain aggregates as partitions arrive, with refresh lag stated honestly. The optimisation preserves trust because the serving table carries run identifiers and definition versions from the pipeline. Exam cost stems combine repeated questions with volume growth to invite exactly this fix. The judgement call is grain selection: materialise at the grain questions actually group by, keep detail available for drill investigations, and retire materialisations nobody reads after quarterly usage reviews. Repeated computation is a design smell when the question schedule is known in advance.

## How it works in practice

The journal table is rebuilt partitioned by posting date and clustered by account code, and partition filters become required. The statement below creates the redesigned table shape for new partitions, with a note in the runbook to copy history by partition.

```sql
CREATE TABLE `finance-prod-01.curated.journal_lines_v2`
(
  journal_id STRING NOT NULL,
  account_code STRING NOT NULL,
  amount NUMERIC NOT NULL,
  posting_date DATE NOT NULL
)
PARTITION BY posting_date
CLUSTER BY account_code
OPTIONS (require_partition_filter = true)
```

Month end queries now state a posting date range, prune to roughly a month of partitions, and skip to account slices inside them. Bytes billed per report fall by more than ninety percent in the first measured week, and the cost report names the remaining star select offenders for fixing. Capacity stays unchanged, because the waste was query shape rather than warehouse size. The redesign succeeded because partitioning, clustering, and required filters were deployed together with measurement.

Profiling finance usage, the engineer finds the close pack recomputing the same monthly aggregates forty times per close week. A pipeline built serving table at account and month grain refreshes once nightly with definition version stamps. Close pack queries drop from hours of cumulative scanning to seconds, and auditors trace each figure to the run that produced it. Quarterly usage reports later retire two materialisations nobody opened, keeping the serving layer lean.

### Comparison

| Mechanism | Best filter shape | Cost effect |
| --- | --- | --- |
| Partitioning | Date or integer range on most queries | Skips whole partitions before reading |
| Clustering | Selective high cardinality key | Skips blocks inside relevant partitions |
| Required partition filter | All production queries bounded by date | Prevents accidental full history scans |
| Column projection | Only needed columns selected | Reads fewer columns per row |

Ask which two filters dominate real queries. Assign one mechanism to each, then require the partition filter so the design holds.

:::warning Common pitfalls
- Partitioning by a column no query filters on.
- Using a high cardinality identifier as the partition key.
- Selecting star over wide tables in scheduled jobs.
- Buying more slots to pay for preventable full scans.
- Optimising without job history evidence of bytes per query.
:::

:::exam-lens Exam focus
- Partition by the dominant range filter and cluster by the selective key.
- Require partition filters on production partitioned tables.
- Fix query habits: bounded filters and explicit column lists.
- Measure bytes and slots per job before changing capacity.
:::

:::predict A monthly query bills 9 TB although it returns one account for 30 days; job text has an account predicate but no posting_date predicate, and the table is date partitioned and account clustered. What table/query control addresses the main waste?
Add a bounded posting_date predicate and require partition filters on the table; clustering can then narrow account blocks inside the selected dates. The account filter alone cannot prune date partitions, so resizing capacity would leave the root cause intact.
:::

## Summary

- Partitioning prunes whole segments by the range filter column.
- Clustering skips blocks for selective keys inside partitions.
- Required partition filters stop accidental full history scans.
- Columnar projection means star selects bill for unread data.
- Job history turns cost surprises into a fixable list.
