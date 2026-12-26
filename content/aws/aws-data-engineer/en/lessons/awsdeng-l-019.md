---
id: awsdeng-l-019
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ops-2
lang: en
title: Analyze data in S3 with Athena workgroups
summary: Use Athena workgroups, query results, and scoped SQL to analyze data in S3 with operational controls.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/athena/latest/ug/workgroups-manage-queries-control-costs.html
  title: Use workgroups to control query access and costs
  checked: '2026-12-13'
  expect:
  - query results location in Amazon S3
  - per-query and per-workgroup data usage controls
- url: https://docs.aws.amazon.com/athena/latest/ug/specify-wkgroup-to-athena-in-which-to-run-queries.html
  title: Specify a workgroup for queries
  checked: '2026-12-13'
  expect:
  - you must have permissions to the workgroup
  - specify the workgroup name in the API action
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
A retail analytics team needs a one-time analysis of late deliveries stored as partitioned files in S3. Analysts share the default Athena workgroup, so results land in an unexpected bucket and the platform team cannot attribute query activity. The team needs repeatable analysis with clear workgroup selection and bounded operational scope.
:::

## What you need to know

### Athena analyzes data where it resides

Amazon Athena is a serverless query service for data sources such as S3. The analyst writes SQL against tables represented in a catalog, while Athena reads the underlying objects. The table definition and its partition layout determine which data a query can find. A query returning no rows may reflect filters or data quality, but it may also indicate a table location or partition-registration problem. Confirm the database, table, and workgroup before diagnosing the SQL alone.

### A workgroup is an operational boundary

A workgroup groups queries and can apply settings for result location, encryption, expected bucket owner, and data usage controls. It also provides a way to control query access. A user must have permission to use the intended workgroup. Selecting the wrong workgroup can therefore change both authorization and result handling. The console lets a user switch workgroups; API clients pass the name in StartQueryExecution. Make the selected workgroup visible in notebooks and runbooks.

### Query results are separate from source data

Athena writes query output to an S3 result location. This output is distinct from the source table files. Teams should manage the result bucket with suitable access, retention, and encryption controls. A query can succeed while producing sensitive results that are more broadly accessible than the source. Workgroup settings can enforce result configuration for queries in that group. Review who can retrieve output objects and who can inspect query history.

### Control scan scope and interpretation

An analyst should select only required columns, filter partition columns, and aggregate before exporting. Partition pruning can reduce unnecessary reads when the table and predicates align. Avoid using a broad SELECT * for an exploratory question if the table contains large nested fields or private attributes. Validate whether a metric counts rows, distinct entities, or events. Compare aggregates against a known sample period and inspect null or late-arriving records before presenting a trend as operational fact.

### Use query safeguards thoughtfully

Athena workgroup settings include data usage controls at query or workgroup scope. They help constrain unexpected scans but do not replace sensible SQL and access control. A limit on returned rows is not the same as a limit on data scanned. Result limits affect what is displayed or returned; they may not reduce source bytes read. Use workgroup-level policy for shared guardrails and query design for efficient analysis. Record the query text, database, table version assumptions, and date range for reproducibility.

## How it works in practice

### Worked sequence

For late deliveries, confirm the analytics database and the workgroup assigned to the operations team. The table should expose the event date as a partition column. Query the relevant date range and select only shipment identifier, event date, and delay minutes. Start with a grouped count and average, then inspect representative records for missing timestamps or duplicated events. Set the intended workgroup in the console or the StartQueryExecution request. Verify the output location and permissions before sharing exports. If the query returns an implausibly low count, check partition registration and source location before widening the date filter. If it scans more data than expected, inspect the plan and partition predicate, then compare the scanned scope with the table layout. Save the query with its assumptions and note the workgroup, because a saved SQL statement alone does not capture every setting that influenced execution.

### Query example

Assume the catalog table has `event_date` and `ingest_date` partitions and a `delay_minutes` measure. Use a partition predicate to narrow the files, then use the business event date for the metric. Confirm the schema and date semantics before adapting this SQL.

```sql
SELECT event_date, COUNT(DISTINCT shipment_id) AS shipments,
       AVG(delay_minutes) AS average_delay_minutes
FROM logistics.delivery_events
WHERE ingest_date BETWEEN DATE '2026-12-01' AND DATE '2026-12-07'
  AND event_date BETWEEN DATE '2026-12-01' AND DATE '2026-12-07'
GROUP BY event_date
ORDER BY event_date;
```

### Compare analysis controls

| Control | What it governs | Check during review |
| --- | --- | --- |
| Workgroup settings | Query results and usage guardrails | Correct group, output location, and limits |
| SQL predicates | Rows and partitions analyzed | Date semantics and partition pruning |
| IAM and data policies | Who can run and read data | Workgroup, catalog, source, and result access |

### Reproducible analysis checklist

A useful analysis records its time zone, date boundary, and late-arrival policy. A timestamp stored in UTC can fall on a different local business date, so the analyst should state which clock defines “late.” If the source is partitioned by ingestion date but the question concerns event date, filtering only the partition may exclude records that arrived late. Use partition predicates to constrain files, then use the event timestamp to calculate the business measure. Check both fields when the source contract allows delayed arrival.

Inspect a small sample before trusting a large aggregate. Confirm that identifiers are stable, that event timestamps parse as expected, and that duplicated deliveries have not inflated the count. Use explicit aliases for calculated columns and state the unit of any duration, such as minutes. When a result will be exported, ensure the export contains the same date filter and aggregation that the reviewed SQL uses. Keep a saved query name that includes the data product and purpose, and annotate assumptions in a notebook or adjacent runbook.

Workgroup controls are most useful when they align to teams or workloads with distinct ownership. Separate analyst exploration from scheduled reporting if they need different result retention, access, or usage limits. Avoid using workgroups as a substitute for table permissions; query authorization and underlying data access still need deliberate policy. Before moving a query to a production workgroup, validate that the principal can access the database, catalog metadata, source objects, and result location. A failure at any one of these layers can look like a generic query problem to the analyst.

:::predict A one-day Athena report scans nearly as much data as the monthly version. The query filters a timestamp, and the table is partitioned by a separate delivery date. What should the analyst test?
Add a compatible partition predicate for the required reporting window. Compare scanned bytes and delivery IDs with the original query under the same workgroup settings. Account for deliveries crossing the date boundary.
:::

:::warning Common pitfalls
- **Assuming the primary workgroup is always selected.** Verify workgroup and database before running.
- **Treating LIMIT as a scan-cost control.** Filter partitions and columns to reduce input.
- **Sharing results without checking the S3 output location permissions.** Protect result objects separately from source files.
- **Ignoring partition registration when recent data is missing.** Confirm catalog metadata and partition layout.
- **Comparing aggregates that use different definitions of a delivery or reporting period.** State metric semantics and time boundaries.
:::

:::exam-lens Exam focus
- Explain how a workgroup controls query access and settings.
- Select the intended workgroup through the console or API request.
- Distinguish source data from query result output in S3.
- Use partitions and selective projections to analyze the required data scope.
:::

## Summary
- Athena queries data in S3 through catalog tables; verify the database, table, workgroup, location, and partition registration.
- A workgroup can control query access, result settings, encryption, and usage limits, while IAM and data policies still govern access.
- Query output is separate from source data, so protect the result bucket and check its location and permissions before sharing results.
- Reduce scans with partition predicates and selective columns, and validate date semantics, late arrivals, duplicates, and metric definitions.
- A row limit is not a scan-cost limit; record the SQL, workgroup, date assumptions, and relevant settings for reproducibility.
