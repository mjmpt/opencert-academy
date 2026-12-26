---
id: gdp-l-016
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-3.1
lang: en
title: Match a transformation to the pipeline product
summary: Select a transformation product from data shape, execution needs, and the destination team's operating
  model.
origin: ai-draft
sources:
- url: https://cloud.google.com/dataform/docs/overview
  title: Dataform overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - complex workflows for data transformation in BigQuery
  - Extraction, Loading, and Transformation (ELT)
- url: https://cloud.google.com/dataflow/docs/overview
  title: Dataflow overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Apache Beam
  - unified stream and batch data processing
- url: https://cloud.google.com/bigquery/docs/introduction
  title: BigQuery overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - data warehouse
  - serverless data warehouse
  - SQL and Python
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
A regional grocery chain receives nightly inventory extracts, point of sale events, and supplier files. Analysts need a trusted daily stockout table, while the operations team also wants selected sales events available within minutes. A design review asks which Google Cloud products should transform each stream and batch without forcing every workload into one tool.
:::

## What you need to know

### Start with the transformation shape

A pipeline is a sequence that gets data from a source to a useful destination. Transformation can include parsing, filtering, joining, standardizing, aggregating, or enriching records. Product choice should follow the work the pipeline must perform. Ask whether data arrives in bounded batches or continuously, whether the transformation is naturally expressed as SQL or code, where the data should be stored, and who will own the resulting workflow.

BigQuery is a data warehouse and analytics service. When data is already available in BigQuery, SQL can filter, join, and aggregate it close to the data. This often suits analytical tables built from warehouse sources. Dataform manages SQL-based transformations in BigQuery, including dependencies between data assets, testing and documentation workflows. It is designed for data analysts and engineers to develop, test, version control, and schedule transformation workflows in BigQuery. It is a useful fit when the center of the problem is a set of related warehouse tables.

Dataflow runs Apache Beam pipelines. Apache Beam provides a programming model for defining batch and streaming pipelines. Use it when the transformation needs code-based processing, continuous event handling, or logic beyond a straightforward warehouse query. Dataflow can read from and write to multiple services. That flexibility also means the team must understand the pipeline's code, input connectors, output behavior, and operational signals.

### Distinguish transformation from orchestration

A transformation product changes records or materializes derived data. An orchestration service coordinates when tasks run and how dependencies are sequenced. A schedule is not itself a transformation. A Dataform workflow can define SQL actions and dependencies; a scheduler can start a production run on a cadence. A Dataflow job can execute transformation logic; an event trigger or schedule can determine when it starts. Keep those responsibilities visible in a design.

For the grocery chain, the daily stockout table is a warehouse transformation. Raw inventory and sales data land in BigQuery, then a Dataform workflow builds cleaned, joined, and aggregated tables. The event feed for near real time operations may call for streaming processing with Dataflow if the application requires continuous handling before warehouse reporting. Both pipelines can ultimately write to BigQuery, but sharing a destination does not make their transformation needs identical.

### Evaluate operational fit

Choose the simplest product that expresses the required behavior while meeting the data latency, transformation, and ownership needs. SQL transformations are accessible to analysts who already understand warehouse tables. Dataform provides a way to organize SQL dependencies and production workflows. Beam pipelines provide code level control and a model that supports batch and streaming work, but require development and operational expertise in that model.

The data's landing point matters. If an ingestion process has already loaded source records into BigQuery, moving them back out for a simple join adds a hop and another failure boundary. If the transformation must normalize an event as it arrives, waiting for a warehouse batch may violate the requirement. If the records require a complex, reusable code transform across inputs, a Beam pipeline can be a better fit than a long SQL statement. State the reason for the product choice in terms of actual requirements, not familiarity or product count.

| Need | Product pattern | Why it fits |
|---|---|---|
| Join and aggregate warehouse tables with SQL | BigQuery SQL managed in Dataform | Keeps analytical transformations with the warehouse data and records dependencies |
| Process bounded or unbounded records with code | Apache Beam executed by Dataflow | Provides a programming model for batch and streaming pipelines |
| Start work on a clock or after an event | Scheduler or event orchestration with a transformation product | Separates when work starts from what transforms records |

## How it works in practice

The chain's data team writes down two service level needs: the daily stockout report can be ready by 06:00, and the store operations feed should update continuously. They first land the nightly inventory file and source sales exports in BigQuery. The daily transformation is represented as a dependency graph: normalize source columns, join on product and location, then aggregate available quantity and sales by day. Dataform is a reasonable choice because the work is SQL oriented and depends on other BigQuery tables.

A simplified SQL action might look like this:

```sql
SELECT
  inventory.business_date,
  inventory.location_id,
  inventory.product_id,
  inventory.on_hand - COALESCE(sales.units_sold, 0) AS estimated_remaining
FROM `retail_raw.inventory` AS inventory
LEFT JOIN `retail_curated.daily_sales` AS sales
  USING (business_date, location_id, product_id)
```

This illustrates a warehouse transformation, not a complete production model. Before deployment, the team verifies unique keys, business date definitions, duplicate handling, and null semantics. They also decide whether a table should be rebuilt or incrementally updated based on the actual volume and correction behavior. Dataform can express dependencies so the sales model is built before the stockout model that uses it.

For operational events, the requirement is different. A stream arrives continuously and must be normalized before it reaches the dispatch dashboard. The architects evaluate a Beam pipeline on Dataflow because the work is continuous and code based. They define how malformed events are handled, where valid events are written, and what alert indicates lag or failed processing. If the business later accepts a 15 minute reporting delay, they should reassess whether a simpler scheduled warehouse transformation meets the revised requirement.

During review, the team records input formats, expected volume, freshness target, output tables, transformation ownership, and replay approach. They avoid choosing Dataflow just because it can do batch work, and avoid choosing Dataform for a stream processing requirement that needs event by event handling. The product decision can change when facts change. A pilot with representative data can expose an incorrect assumption about event ordering, duplicates, SQL complexity, or destination constraints before production scheduling is enabled.

:::warning Common pitfalls
- **Choosing from a product name alone.** Describe the data shape and transformation first, then map them to a service.
- **Treating a scheduler as a transformation engine.** Scheduling determines when work runs; the selected product still needs logic to change data.
- **Sending warehouse data through an unnecessary service.** Keep SQL work near BigQuery when no other requirement justifies another processing hop.
- **Assuming every pipeline is batch.** Confirm freshness and whether new records must be processed continuously.
- **Ignoring the owning team's skills.** Include code maintenance, SQL ownership, deployment, and incident response in the design.
:::

:::exam-lens Exam focus
- Choose a product based on data shape, transformation style, and execution requirements.
- Recognize Dataform as a way to manage SQL transformation workflows in BigQuery.
- Recognize Dataflow and Apache Beam as a fit for coded batch or streaming pipelines.
- Separate the component that transforms records from the component that starts or schedules work.
:::


### Diagnose a workflow that stopped publishing

A Dataform workflow can finish some actions while downstream tables remain stale. Start with the failed invocation and identify the first action that did not complete. A compilation issue, an assertion failure, an access denial, and a successful run that targeted the wrong date require different remedies. “The dashboard is old” is not enough evidence to rerun everything.

Consider a daily finance mart whose source table contains yesterday’s rows, but whose curated partition is missing. The run log shows the staging action succeeded, while a downstream assertion reports duplicate invoice identifiers. One explanation is a defective transformation join. Another is that the source delivered overlapping files and the staging action appended both. Inspect source batch identifiers, row counts before and after each action, and the assertion’s failing records in an approved environment. Do not remove the assertion simply to make the workflow green. If staging contains duplicate source rows, correct the ingestion or deduplication rule. If staging is clean but the transformation duplicates rows, inspect join cardinality and keys.

Dataform dependencies describe action order, but they do not prove source completeness or business correctness. A dependency can succeed against incomplete input. Use a readiness check or an explicit source watermark when the producer’s arrival timing is variable. Assertions should express meaningful expectations such as uniqueness or non-null keys. Their failure is operational evidence that a publishing condition was not met.

Before retrying, determine whether the action replaces a partition, appends rows, or writes an intermediate table. A retry of an idempotent replacement can be safe after the input is corrected. Repeating an append can compound duplicates. Record the invocation identifier, affected date, failed action, source batch, and recovery decision. After recovery, verify the output partition and compare counts with the upstream control total. A green workflow status is useful, but a fresh timestamp alone does not establish that the right records were published.

:::predict A finance workflow’s staging action succeeds, then a uniqueness assertion fails and the published partition remains yesterday’s date. Should the operator disable the assertion or inspect the failing key path first?
Inspect the failing key path and source batch evidence first. The assertion is blocking publication because duplicate invoice identifiers violate an expected property. Compare staging keys and source batch identifiers, then determine whether overlap entered during ingestion or a join multiplied rows in the transformation. Correct that cause and retry only after confirming the write behavior is safe. Disabling the assertion would hide the condition while allowing an unreliable finance partition to publish.
:::

```oca-lab
{"id":"gdp016-workflow-triage","type":"branch","title":"Trace a stale finance partition","start":"first","nodes":{"first":{"prompt":"The staging action succeeded, the uniqueness assertion failed, and the finance partition is stale. What is the next check?","choices":[{"label":"Inspect duplicate keys in staging and compare source batch identifiers","verdict":"best","outcome":"The duplicate evidence points to either overlapping input or a later join issue.","explain":"Check keys before changing the workflow. Compare staging duplicates with batch identifiers to locate whether the duplication arrived at ingestion or was introduced downstream.","next":"second"},{"label":"Disable the assertion and rerun the full workflow","verdict":"avoid","outcome":"The workflow may publish duplicate invoices while hiding the violated expectation.","explain":"A failed assertion is evidence. Removing it does not identify whether the source batches overlap or the transformation multiplies rows."}]},"second":{"prompt":"Staging has unique invoice keys, but the curated action duplicates them. Which evidence should guide the correction?","choices":[{"label":"Check the dashboard refresh time and rerun until it changes","verdict":"avoid","outcome":"A new timestamp does not prove that the correct invoice rows were written.","explain":"Repeated retries can repeat an unsafe write and do not explain why unique staging rows multiply in the curated action."},{"label":"Inspect join keys and row counts at each transformation boundary","verdict":"best","outcome":"The duplication is introduced after staging, so the join path is the leading cause.","explain":"Unique staging keys narrow the fault to downstream transformation logic. Compare join cardinality and intermediate counts, then correct the key relationship and validate the partition."}]}}}
```

## Summary

- BigQuery SQL suits transformations over warehouse data.
- Dataform organizes SQL based BigQuery transformation workflows and dependencies.
- Dataflow executes Apache Beam pipelines for batch and streaming work.
- A common destination does not mean two pipelines have the same transformation needs.
- Make freshness, data shape, transformation complexity, and ownership explicit before selecting a product.
