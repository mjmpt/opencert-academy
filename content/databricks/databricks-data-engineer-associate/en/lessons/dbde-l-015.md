---
id: dbde-l-015
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-6
lang: en
title: Choose the right Gold dataset type
summary: Choose the right Gold dataset type.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ldp/concepts
  title: Lakeflow pipeline concepts
  checked: '2026-12-13'
  expect:
  - A materialized view
- url: https://docs.databricks.com/aws/en/ldp/concepts/materialized-views
  title: Materialized views
  checked: '2026-12-13'
  expect:
  - materialized views cache the results and refresh them on a specified interval
  - Incremental refresh requires serverless compute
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
A retail operations team publishes a dashboard over cleaned sales and returns. Store managers need current hourly summaries, analysts use intermediate calculations during development, and several downstream reports repeatedly query the same joined aggregate. The pipeline owner must select dataset types based on freshness, persistence, and update semantics rather than treating every object as the same kind of table.
:::

## What you need to know

### Tables and views have different jobs
A table stores data as a managed or external object, with its own ownership and lifecycle. A regular view stores a query definition and evaluates it when queried. In a Lakeflow pipeline, a temporary view is pipeline-scoped and is not persisted as a dataset. It is useful for naming an intermediate transformation, checking logic, and avoiding storage for data that downstream users do not need independently.

A materialized view is query-defined but has stored results. It can be queried like a table, while Databricks maintains results as its pipeline updates. This is useful for repeated joins and aggregations consumed by multiple reports. It carries storage and refresh work, and freshness follows the update schedule and pipeline execution. It is not a millisecond-latency serving mechanism. Some changes can require a full recomputation. Incremental refresh requires serverless compute; on classic compute, materialized views are fully recomputed on each update, according to the cited product documentation.

A streaming table is a managed table that is a target for streaming flows. It suits continuously growing or append-oriented sources and incremental processing. Do not select it just because the word “streaming” sounds faster. If source rows can be updated or deleted and the output must reflect current source state, a materialized view or an appropriate CDC pattern may fit better. Lakeflow pipelines can also define AUTO CDC flows for change events, with semantics distinct from simply appending each incoming record.

### Selection follows freshness and consumers
Ask four questions. Does the output need to persist? Who consumes it, including consumers outside the pipeline? How fresh must it be? Can upstream data be corrected or deleted? An intermediate calculation with no separate readers is usually a view. An append-heavy event target that processes new records incrementally is a streaming table. A costly aggregate used by many readers is a materialized view if its refresh model meets the freshness need. A conventional table is appropriate when a process writes a durable result whose lifecycle and update method are managed directly.

A materialized view can be stored in Unity Catalog and queried by consumers beyond the pipeline that defines it. A pipeline view is not materialized and remains within that pipeline. This distinction affects both reuse and access design. Avoid creating a persistent object for every intermediate expression, because each materialized object brings refresh, storage, permissions, and ownership questions. Conversely, do not hide a shared contract in a temporary view when multiple jobs need a stable published result.

### Declarative pipeline behavior
Lakeflow pipelines define datasets and dependencies declaratively. The pipeline analyzes dependencies and orchestrates their execution order. You describe the query and the target type; the platform manages the flow that updates the dataset. This differs from manually scheduling a notebook that writes a table, where code and job configuration must explicitly control execution. The choice of dataset type still determines semantics; pipeline orchestration does not turn a view into persisted output or make an append-only streaming target handle arbitrary corrections automatically.

Materialized views track upstream changes and may process them incrementally. The system can choose a full recomputation when needed to preserve correctness. Therefore, estimate refresh cost from the query and source size, then inspect update history rather than assuming every run is incremental. A table and a materialized view may both be read with SQL, but that shared access pattern does not make their maintenance models identical. A view also may appear queryable in a notebook while still being unavailable as an independently published pipeline output.

For the retail dashboard, the team can retain a streaming table for incoming append-only sales events, define a materialized view for joined daily summaries, and use temporary views for reusable pipeline-local expressions. Returns that revise prior transactions need correction-aware processing, not a naive append. The dashboard owner should state the acceptable freshness interval and validate that the materialized view refresh meets it. Analysts can test intermediate outputs in development without persisting every step. Publish only the dataset whose contract downstream consumers actually need.

## How it works in practice

For the retail workload, map each dataset to a consumer contract. A pipeline-local cleaned expression can be a view. Incoming append-only sale events can land in a streaming table. A daily joined summary shared by dashboard queries can be a materialized view when its refresh interval meets the business freshness target. A directly managed snapshot table remains appropriate when an upstream task intentionally writes a fixed extract and owns its replacement policy.

```sql
CREATE OR REFRESH MATERIALIZED VIEW gold.daily_store_sales AS
SELECT business_date, store_id,
       SUM(quantity * unit_price) AS gross_sales,
       COUNT(*) AS sale_events
FROM silver.unique_sales
GROUP BY business_date, store_id;
```

The exact pipeline declaration and supported syntax depend on the authoring interface and runtime, so validate the chosen definition with the current pipeline reference. The operational decision is independent of syntax: the result is persisted and refreshed as a materialized view. Test a late correction to a source transaction and verify the resulting Gold value after a pipeline update. Also confirm the view is queryable by intended downstream identities and that its refresh resource requirements fit the workspace design.

| Dataset type | Stored result | Typical use | Main operational consideration |
|---|---|---|---|
| View | No, evaluated on demand | Intermediate pipeline logic | Pipeline scope and repeated computation |
| Materialized view | Yes, refreshed from query | Shared aggregates and joins | Refresh latency, recompute cost, storage |
| Streaming table | Yes, streaming target | Incremental append or CDC flows | Source and update semantics |
| Table | Yes, directly managed data | Durable output with explicit write lifecycle | Writer owns replacement and consistency |

Measure freshness from source arrival through successful pipeline update, not merely from the dashboard query duration. Materialized view maintenance can take seconds or minutes, while a regular view reflects its sources when queried. If a business process requires immediate event visibility, a materialized aggregate may not satisfy it. If a result is consumed by many queries, recomputing a complex join on every query may be wasteful. Write these tradeoffs into the dataset contract and review them when source behavior changes.

:::predict The dashboard reads a costly aggregation hundreds of times a day. It can tolerate results refreshed hourly. What should the owner compare with a live query?
Evaluate a maintained aggregate at the dashboard's reporting grain. Include refresh time, storage, repeated query costs and the oldest data users may see. Check how a late correction reaches the next refresh.
:::

:::warning Common pitfalls
- **Using a streaming table for mutable source data without a correction plan.** Match the target semantics to source updates and deletes.
- **Assuming a materialized view is always incrementally refreshed.** Check compute requirements and update history.
- **Publishing a pipeline view to an external consumer.** Confirm whether the output is persisted and visible outside its defining pipeline.
- **Materializing every intermediate expression.** Persist only datasets with a consumer or lifecycle need.
- **Expecting a materialized view to serve millisecond freshness.** Compare update cadence and latency with the consumer contract.
- **Treating SQL read access as proof of identical maintenance behavior.** A table, view, streaming table, and materialized view have distinct write semantics.
:::

:::exam-lens Exam focus
- Compare storage and evaluation behavior for views and persisted datasets.
- Select a streaming table for suitable incremental sources and a materialized view for maintained query results.
- Account for downstream consumers inside and outside a pipeline.
- Recognize that materialized view refresh can be incremental or require recomputation.
- Match dataset semantics to source mutations and the promised freshness interval.
:::

## Summary

- A view is evaluated when queried, while persisted dataset types retain managed results.
- Streaming tables support incremental processing for appropriate streaming sources.
- Materialized views maintain query results and can refresh incrementally or recompute.
- Choose based on freshness, mutation patterns, and who consumes the data.
- Confirm pipeline boundaries and refresh behavior before publishing a Gold dataset.
