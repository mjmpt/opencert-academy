---
id: gdp-l-018
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-3.1
lang: en
title: Build a simple transformation plan from source to output
summary: Break a pipeline into explicit steps and choose a transformation product for each stage.
origin: ai-draft
sources:
- url: https://cloud.google.com/dataform/docs/quickstart-create-workflow
  title: Create and run a Dataform workflow (Google Cloud)
  checked: '2026-12-13'
  expect:
  - SQL-based framework to transform raw data into curated, tested, and documented data assets
  - create and run a Dataform workflow
- url: https://cloud.google.com/dataflow/docs/overview
  title: Dataflow overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Apache Beam
  - Dataflow is designed to support batch and streaming pipelines at large scale
- url: https://cloud.google.com/bigquery/docs/introduction
  title: BigQuery overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - data warehouse
  - analyze data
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
A medical equipment distributor receives a daily device shipment file and a weekly product catalog from separate vendors. The sales director needs a dashboard of units shipped by product family, and the data steward needs a reliable way to spot missing product identifiers before the dashboard refresh. The analytics lead must turn the request into a small, testable pipeline design.
:::

## What you need to know

### Translate a request into stages

A pipeline design starts with a business output and works backward to its source fields. For the shipment dashboard, define the output grain first: one row per shipment date and product family, for example. Then list the source tables, join keys, date interpretation, required filters, and expected refresh time. This prevents a vague requirement such as “combine the files” from hiding the actual transformation rules.

Separate ingestion from transformation. Ingestion transfers or loads source data. Transformation changes its representation or meaning. A file can be loaded to a raw BigQuery table with source file date and ingestion metadata, then transformed into a standardized table. An invalid identifier can be counted and quarantined rather than disappearing in a join. An aggregate should not be built until the team has defined duplicate behavior and how corrections are applied.

The transformation product follows the operation. If the inputs are in BigQuery and the work is relational, SQL is a natural expression. Dataform can organize SQL actions into a workflow, manage dependencies, and support testing and documentation as raw data becomes curated assets. If events need continuous code based processing or operations that do not fit a warehouse query, Apache Beam on Dataflow may fit better. Avoid selecting an orchestration layer before deciding which component performs each transformation.

### Make quality checks part of the design

A useful pipeline has explicit checks at boundaries. At ingestion, verify expected file presence, schema, and row count ranges. During standardization, check required keys, parseable dates, and allowed code values. After joining, compare unmatched rows with a threshold or review queue. At the output, check that the aggregate is complete for the reporting window and does not contain duplicate grain keys.

A check should have an owner and response. For example, if 2 percent of shipment rows have no product match, the pipeline may publish the valid records while flagging the unmatched population for correction. If the rate reaches 20 percent, publishing a misleading dashboard may be worse than failing the run. The business owner sets the threshold. The transformation code implements the agreed behavior and provides evidence for the operator.

### Handle dependencies and changes

A dependency graph clarifies order: raw shipment and product tables must exist before standardized models; standardized shipment and product models must exist before the family aggregate. Dataform workflows can represent relationships among SQL actions. Build and test upstream actions before publishing dependent outputs. A change to a product family mapping can affect historical totals, so version the mapping or record its effective dates if the business requires time accurate reporting.

Schema changes need a defined path. A new optional source column might not affect the model. A renamed key can break the join and reduce match rates. Keep source schemas and transformation assumptions visible. Test against representative data, including empty input, duplicates, unknown identifiers, and late files. A successful query proves the SQL executed, not that it answered the intended business question.

| Pipeline step | Example for shipment reporting | Review evidence |
|---|---|---|
| Land source data | Load shipment and catalog files to raw tables | File identity, load result, row count |
| Standardize | Normalize IDs and parse dates | Schema checks and invalid row count |
| Enrich | Join shipments to effective product mapping | Match rate and unmatched sample |
| Aggregate | Sum units by date and product family | Output grain and reconciliation totals |
| Publish | Grant dashboard access to curated output | Freshness and approved fields |

## How it works in practice

The lead proposes a daily batch workflow. The distributor lands each vendor file in a raw dataset and records a batch identifier. A standardized shipment model converts the source date to the agreed business date, trims whitespace from product codes, and casts units to a numeric type. A catalog model chooses the relevant product family mapping. A final model joins the standardized data and groups records at the dashboard grain.

The workflow is represented as dependent SQL actions. A simplified aggregate might be:

```sql
SELECT
  shipment_date,
  product_family,
  SUM(units_shipped) AS units_shipped
FROM `analytics_curated.shipments_enriched`
GROUP BY shipment_date, product_family
```

Before the aggregate runs, the team checks that each enriched row has one intended product family. If the catalog contains overlapping effective date ranges, a join may duplicate shipment units. The team tests that condition instead of assuming a unique mapping. It also checks that the sum of output units matches the sum of accepted input units for the same reporting period.

Dataform is appropriate for this SQL centered workflow because the destination is BigQuery and the models form a dependency chain. The team configures a development workspace for review, runs assertions on keys and required values, then schedules a production workflow after approval. If the sources later become a live event feed requiring transformation as each record arrives, they reassess the design. A Dataflow Beam pipeline may be appropriate for continuous processing, while the curated analytical output can still reside in BigQuery.

The production handoff specifies who owns source delivery, who receives a failed check, how far back a correction can be replayed, and what dashboard freshness is promised. The team also records the exact source batch used for each published date, so a later catalog correction can be compared with the earlier result. A rerun should replace or reconcile the affected partition according to the agreed rule, rather than blindly adding the same shipment rows again. This simple decision prevents a recovery from doubling reported units. The operator can distinguish a missing input file from a failed transformation and from a quality threshold breach. That is more useful than one generic “pipeline failed” status. The small design also leaves room to add volume or latency needs later without mixing every responsibility into one SQL statement.

:::warning Common pitfalls
- **Starting with a product instead of the output grain.** Define what one output row represents before designing joins or aggregation.
- **Assuming successful execution proves correctness.** Validate row counts, join rates, duplicates, and reconciliation totals.
- **Ignoring join cardinality.** Test uniqueness and effective date rules because duplicate matches can inflate measures.
- **Mixing schedule and transformation logic.** Document the execution trigger separately from the SQL or code that changes records.
- **Publishing raw records to dashboard users.** Expose a curated output with fields and access suited to its audience.
:::

:::exam-lens Exam focus
- Convert a business request into source, transform, quality, and output stages.
- Select SQL workflow management for dependent transformations in BigQuery.
- Select Beam on Dataflow when batch or streaming code based processing is required.
- Recognize validation and dependency handling as part of a simple pipeline design.
:::


### Use tests as publication controls

A transformation test is most useful when it protects a specific consumer expectation. A marketing audience table may require one row per customer and a non-null consent state. A broad test that merely checks whether a query ran does not protect those conditions. Write down the grain of each table, the key that represents that grain, and which invalid states should block publication.

Suppose a campaign audience doubles after a Dataform change. One explanation is that more customers became eligible. Another is that a new join to contact preferences has multiple records per customer. Compare distinct customer identifiers before and after the join, inspect the number of preference rows per key, and examine the eligibility rule against a controlled sample. If the count expands only after the join, investigate whether the model needs a current-record filter or an explicit aggregation. Do not fix the symptom by arbitrarily selecting a row unless the business rule defines which record is current.

Assertions can make important assumptions executable. A uniqueness assertion on the final customer key can catch fan-out. A non-null assertion can catch missing identifiers. A relationship check can reveal orphan references when the model expects a matching dimension. Tests should be narrow enough that failures identify a useful condition. A failing test should stop or flag publication according to the agreed workflow, and the alert should identify the action and affected partition.

Documentation and dependencies are operational aids. A description should explain what a model represents, its grain, and its intended use. A dependency graph helps a reviewer see which models may be affected by a source change. Before a production change, run the relevant workflow in a controlled environment and inspect both successful outputs and assertion results. After deployment, verify the target partition and a consumer-facing measure. A passing test suite cannot confirm every business interpretation, so pair automated checks with a review of representative records and owner sign-off for changed definitions.

A safe rollback restores a known transformation and reruns the affected outputs using a defined write strategy. Preserve the failed invocation and test evidence for diagnosis. If the change altered source assumptions, simply reverting SQL may not restore a clean state because data already written could remain. Identify which partitions or tables need rebuilding, and validate them before downstream refresh.

:::predict A campaign audience doubles immediately after a model adds a preferences join. Which evidence most directly tests whether the join caused fan-out?
Compare distinct customer keys and preference rows per key before and after the join, then inspect the join condition. If one customer matches multiple preference records and the audience expands at that boundary, the join introduced fan-out. Confirm whether the business rule specifies a current preference or an aggregation before changing the model. A larger eligible population remains a competing explanation, but it does not explain an expansion that first appears at the join boundary.
:::

```oca-lab
{"id":"gdp018-audience-tests","type":"branch","title":"Protect a campaign audience model","start":"count","nodes":{"count":{"prompt":"The campaign audience doubled after a preferences join. What should the analyst compare first?","choices":[{"label":"Compare distinct customer keys and preference rows per key before and after the join","verdict":"best","outcome":"The comparison locates whether the join multiplied customer rows.","explain":"Inspect the join boundary and per-key match counts. A multiple-match pattern supports fan-out, while stable counts would keep changed eligibility rules in consideration.","next":"rule"},{"label":"Raise the campaign delivery limit to fit the larger count","verdict":"avoid","outcome":"A larger delivery limit accepts the symptom without validating audience grain.","explain":"The intended table grain is one row per customer. Increasing delivery capacity can send duplicate or ineligible contacts."}]},"rule":{"prompt":"Multiple preference records match some customers. What determines the safe model fix?","choices":[{"label":"Select the newest record by timestamp in every case without checking semantics","verdict":"avoid","outcome":"A timestamp rule may choose a record that is not authoritative or effective.","explain":"A technical ordering is not automatically a valid business definition. Confirm how current preference is represented and handle ties or effective dates."},{"label":"Confirm the preference business rule, then encode its current-record or aggregation logic and test uniqueness","verdict":"best","outcome":"The fix follows the source meaning and restores one row per customer.","explain":"Use an owner-confirmed rule for current preferences, encode it explicitly, and retain a uniqueness assertion to catch future fan-out."}]}}}
```

## Summary

- Begin with the business output grain, inputs, keys, and freshness target.
- Separate loading, transformation, validation, and publication.
- Use Dataform for SQL centered BigQuery workflows with dependent actions.
- Consider Dataflow and Beam for coded batch or streaming processing needs.
- Define failure response and reconciliation evidence before production scheduling.
