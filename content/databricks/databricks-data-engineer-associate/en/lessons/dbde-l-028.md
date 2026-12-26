---
id: dbde-l-028
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-opt-4
lang: en
title: Choose table layout from changing query patterns
summary: Choose table layout from changing query patterns.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/tables/clustering
  title: Use liquid clustering for tables
  checked: '2026-12-13'
  expect:
  - Liquid clustering is a data layout optimization technique
  - CLUSTER BY phrase
  - not compatible with partitioning or ZORDER
- url: https://docs.databricks.com/aws/en/optimizations/predictive-optimization
  title: Predictive optimization for Unity Catalog managed tables
  checked: '2026-12-13'
  expect:
  - Predictive optimization automatically runs
  - Unity Catalog managed tables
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
A regional delivery company has a Delta table containing several years of parcel events. Analysts now filter by depot, service class, and event date, while the original table is partitioned only by month. A weekly maintenance window is spent changing partitions and adjusting Z-order columns, yet new dashboards still scan too many files. The data platform engineer must choose a layout strategy that can adapt without rebuilding a partition scheme for every new access pattern.
:::

## What you need to know

### Liquid clustering

Liquid clustering organizes table data around selected clustering keys so file skipping can reduce the data read by selective queries. It replaces the older choice between partitioning and Z-ordering for supported tables. Unlike a fixed partition layout, clustering keys can be changed as query patterns change without requiring a rewrite of all existing data at the moment the keys are altered. Clustering itself is performed by maintenance operations, so changing a definition and physically reorganizing files are separate events.

For Delta Lake tables, the current documentation identifies Databricks Runtime 15.4 LTS and above for general availability. Managed Apache Iceberg tables have a separate runtime threshold. The exam objective asks you to explain the feature, not memorize every runtime boundary, but operational decisions must still check the workload's table format and runtime. Liquid clustering cannot be combined with partitioning or `ZORDER` on the same table. A design that retains old partition clauses while adding clustering is not a valid hybrid.

Choose keys from the columns that appear often in selective filters, and reconsider them when real workload evidence changes. A high-cardinality value such as `depot_id` can be useful when queries consistently isolate a depot. A date column may matter when analysts repeatedly request recent windows. A key is not a command to partition one directory per distinct value; clustering allows the data layout to evolve without that fixed directory model. Avoid selecting every column. More keys can dilute the usefulness of the layout and obscure which filters drive the largest workload.

### Predictive optimization

Predictive optimization automates maintenance for Unity Catalog managed tables. Databricks documents operations including `OPTIMIZE`, `VACUUM`, and `ANALYZE`. It can select work from observed usage and reduce the need for an administrator to schedule table maintenance manually. It is not a generic switch for every table in a workspace: it supports Unity Catalog managed tables, and there are workspace, plan, region, compute, and privilege prerequisites.

The setting can be inherited through account, catalog, schema, and table levels, with lower-level choices able to override inherited settings. That matters during an incident. Seeing an account setting enabled does not prove that a particular table is eligible or has not been explicitly disabled farther down the hierarchy. A managed table may also need a Databricks compute commit before maintenance begins. A newly enabled flag should not be treated as evidence that a maintenance operation completed immediately.

Automatic liquid clustering and predictive optimization are related but distinct. Predictive optimization schedules maintenance for eligible managed tables. Automatic clustering can select and adjust clustering keys for supported managed tables based on query patterns and depends on predictive optimization. A manually selected key list and automatic key choice are different operational policies. If an application requires a stable, explicitly reviewed layout, the engineer should decide whether automatic selection is suitable rather than assuming it always honors a manual design unchanged.

### Reading evidence before changing layout

Use query history and workload evidence to identify filters that matter. A table used by one dashboard may not need the same layout as a shared table used by dozens of teams. Record representative query patterns, table size, write frequency, and existing maintenance costs. Then compare a controlled before-and-after run using similar data volume and query conditions. A faster single query does not prove that a layout improves the whole workload if writes or competing queries become more expensive.

| Choice | Layout responsibility | Suitable signal |
|---|---|---|
| Liquid clustering | Databricks organizes files using clustering keys during maintenance | Filters vary or evolve over time |
| Static partitioning | Table designer fixes directory partition columns | A small, stable set of coarse filters drives reads |
| Z-order on a nonclustered table | Operator schedules ordering work for selected columns | Existing compatible layout needs a targeted adjustment |
| Predictive optimization | Databricks schedules maintenance on eligible managed tables | Team wants automated maintenance based on table usage |

## How it works in practice

The engineer first confirms that the parcel table is an unpartitioned Unity Catalog managed Delta table and that the runtime supports clustering. The team chooses `depot_id` and `event_date` after reviewing dashboard filters. A small representative table is used to validate the syntax and measure query behavior before a production change window.

```sql
CREATE TABLE logistics.analytics.parcel_events_clustered
CLUSTER BY (depot_id, event_date)
AS SELECT * FROM logistics.staging.parcel_events;
```

For an existing table, the team can define keys and then trigger incremental clustering:

```sql
ALTER TABLE logistics.analytics.parcel_events
CLUSTER BY (depot_id, event_date);
OPTIMIZE logistics.analytics.parcel_events;
```

The `ALTER TABLE` declaration sets the layout keys. `OPTIMIZE` performs clustering work incrementally for files that need it. The team measures scan bytes and runtime for a fixed set of representative queries, then checks write latency and maintenance duration. If the access pattern changes materially, an authorized owner reviews a revised key choice. Where predictive optimization is enabled and appropriate, the team avoids adding a duplicate scheduled maintenance job without first understanding which operations the platform already performs.

For an eligible managed table, an owner can inspect or set predictive optimization at the table level:

```sql
ALTER TABLE logistics.analytics.parcel_events ENABLE PREDICTIVE OPTIMIZATION;
```

This statement changes the setting, not a promise that an operation has just run. The operator verifies the effective setting, required eligibility, subsequent table commits, and operation history. The runbook records the table, setting level, selected keys, representative query set, and observed outcomes so later administrators can distinguish an intentional design from a forgotten one.

A workload with highly skewed depot sizes needs extra care. If one depot produces most events, clustering by depot alone may not give each query balanced work. The engineer examines the query's predicates and data distribution rather than trying to solve a skewed Spark stage by blindly adding more layout keys. Liquid clustering affects storage organization and file skipping. It does not repair an inefficient join, a bad filter expression, or a compute bottleneck by itself.

:::predict After setting `CLUSTER BY (depot_id, event_date)`, the team ran `OPTIMIZE` and saw fewer scan bytes on its fixed query set, but write latency rose and one depot still dominates event volume. Should it add more clustering keys immediately?
No. Keep the observed scan improvement and write cost separate, then examine query predicates and depot distribution. The remaining skew may reflect workload shape rather than missing keys, and liquid clustering does not fix a Spark join bottleneck by itself. Have an authorized owner review representative query and maintenance measurements before revising the layout.
:::

```oca-lab
{
  "id": "dbde-028-layout-branch",
  "type": "branch",
  "title": "Review table layout evidence",
  "start": "measure",
  "nodes": {
    "measure": {
      "prompt": "After `CLUSTER BY (depot_id, event_date)` and `OPTIMIZE`, scan bytes fell for the fixed query set, while write latency rose and one depot dominates volume. What should the owner do next?",
      "choices": [
        {
          "label": "Compare query predicates, depot distribution, scan bytes, write latency, and maintenance duration before changing keys.",
          "verdict": "best",
          "outcome": "The next decision uses workload and operational measurements",
          "explain": "Liquid clustering affects file organization and skipping. Representative query and write evidence helps distinguish layout benefits from a skewed compute stage.",
          "next": "predictive"
        },
        {
          "label": "Add every frequently selected column as another clustering key immediately.",
          "verdict": "avoid",
          "outcome": "The layout changes without evidence that keys address the remaining cost",
          "explain": "The measured tradeoff includes lower scan bytes and higher write latency. More keys may add maintenance cost and do not by themselves balance a skewed workload."
        }
      ]
    },
    "predictive": {
      "prompt": "Predictive optimization is enabled for the eligible managed table. A scheduled `OPTIMIZE` job is also present. What should the operator verify?",
      "choices": [
        {
          "label": "Assume enabling the setting performed an optimization and delete the job without checking history.",
          "verdict": "avoid",
          "outcome": "The table may lack the expected maintenance",
          "explain": "Changing the setting is not evidence that a specific operation completed. Review effective state and operation history first."
        },
        {
          "label": "Inspect the effective setting, table eligibility, commits, and operation history before deciding whether the scheduled job duplicates work.",
          "verdict": "best",
          "outcome": "Maintenance ownership is based on observed platform behavior",
          "explain": "The setting does not prove an operation just ran. The operator should understand existing behavior before adding or removing scheduled maintenance."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Combining clustering with partitioning or Z-order.** Check the table's existing layout and use a supported strategy rather than layering incompatible mechanisms.
- **Treating a key change as a completed rewrite.** Schedule or verify the maintenance operation that physically clusters eligible data.
- **Choosing keys from intuition alone.** Confirm them against actual filter patterns and representative query measurements.
- **Assuming predictive optimization applies to external tables.** Confirm that the table is a supported Unity Catalog managed table.
- **Expecting immediate maintenance after enabling a setting.** Validate prerequisites and allow the documented asynchronous process to evaluate the table.
:::

:::exam-lens Exam focus
- Explain how liquid clustering differs from fixed partitioning and Z-ordering.
- Recognize that clustering keys can evolve as access patterns change.
- Distinguish table layout configuration from the operation that clusters files.
- Identify predictive optimization as automated maintenance for eligible managed tables.
- Match a table's governance type and workload evidence to the appropriate maintenance approach.
:::

## Summary

- Liquid clustering uses keys to organize data and improve skipping for relevant filters.
- It replaces partitioning and Z-ordering for supported clustered tables and cannot be combined with them.
- Updating keys and clustering files are separate steps.
- Predictive optimization automates documented maintenance operations on eligible managed tables.
- Check the table type, effective settings, workload, and measured results before changing production layout.
