---
id: dbde-l-008
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-ing-6
lang: en
title: Select an ingestion path by workload shape
summary: Match batch, streaming, connector, JDBC, and API ingestion to scale, cadence,
  data shape, and governance.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ingestion
  title: Ingest with SQL and Spark APIs (Databricks)
  checked: '2026-12-13'
  expect:
  - Databricks recommends starting with the most managed layer
- url: https://docs.databricks.com/aws/en/ingestion/cloud-object-storage
  title: Ingest data from cloud object storage (Databricks)
  checked: '2026-12-13'
  expect:
  - SQL users can idempotently and incrementally ingest data
- url: https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/file-connectors-overview
  title: File connectors (Databricks)
  checked: '2026-12-13'
  expect:
  - Managed file connectors handle authentication for each source
- url: https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/saas-overview
  title: Managed SaaS connectors (Databricks)
  checked: '2026-12-13'
  expect:
  - Each connector handles source-specific authentication, incremental reads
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
A retail analytics group has three new feeds. A supplier uploads a few thousand CSV files each month, point-of-sale events arrive continuously through Kafka, and finance wants a supported connector for a SaaS application. The team has one sprint to choose the first production design. It must balance freshness, operational ownership, schema change, and governance rather than selecting one ingestion tool for every source.
:::

## What you need to know

### Start with the source and service level

Ingestion is the movement of source data into a target where it can be governed and used. Start by writing down source type, arrival pattern, acceptable freshness, expected volume over time, schema stability, transformation needs, and access constraints. These factors narrow the choices more reliably than a generic preference for batch or streaming. A nightly feed with a four-hour reporting window does not need a continuously running pipeline. A payment event used for live fraud controls may need continuous processing and a different recovery design.

Databricks describes layers that range from highly customizable SQL and Spark APIs to more managed connectors. Its guidance is to begin with the most managed layer that satisfies the requirements, then move toward greater customization only when a source or behavior requires it. Managed connectors can handle operational details such as authentication and incremental reads. Custom APIs give the team control over parsing, transformations, and execution, while adding responsibility for monitoring, retries, and schema handling.

### Batch, triggered, and continuous work

A triggered pipeline processes available data on a schedule or when an operator starts it. This suits periodic extracts, controlled backfills, and workloads whose freshness target is measured in hours or days. Continuous streaming processes new data as it arrives and can reduce latency. It also brings checkpointing, recovery, state, and long-running compute considerations. The existence of a streaming API does not mean every feed should run continuously. Select cadence from the business need and the source's delivery model.

Files introduce a second choice: `COPY INTO` or Auto Loader. `COPY INTO` is idempotent and incrementally ingests files from cloud object storage into Delta tables. It can suit a modest file arrival pattern, especially when an operator needs to reload a selected subset of files. Auto Loader is designed for scalable file discovery and ingestion, and is preferable when file counts grow to millions or more, or when schema inference and evolution are important. A streaming-table or Lakeflow pipeline can add managed orchestration around that source.

### Data shape and change rate

Structured relational rows with a stable schema can be loaded through JDBC, a managed connector, or a supported federation capability depending on whether data must be copied. Semi-structured JSON may benefit from Auto Loader, schema inference, a typed parser, or a flexible VARIANT landing column. Unstructured files such as PDFs require a binary or file-oriented landing strategy, followed by processing suited to their contents. Choosing a table format does not erase the difference between structured rows, nested events, and opaque binary objects.

Frequent schema changes increase the value of managed evolution primitives, but evolution must be deliberate. In a Delta pipeline, the reader's schema and the destination table's schema are separate. If the source discovers a new column while the target rejects it, the write can fail. A team that accepts new fields automatically may preserve availability but must assess whether those fields are safe and meaningful. A team that requires approval can quarantine or rescue unexpected data and update the target through a reviewed change.

### Governance and ownership

A connector is a fit only if it meets the source, workspace, region, authentication, and governance needs. A Unity Catalog connection can centralize credentials for JDBC access. A managed Lakeflow Connect source may reduce custom code and operational tasks. SQL and Spark APIs remain appropriate when data source coverage or transformation control requires them. For read-only external data, federation may avoid copying, but it does not meet a requirement to physically land a bronze snapshot or retain an independent copy.

The ownership model is part of the decision. Identify who rotates credentials, operates the pipeline, handles source throttling, reviews schema changes, and responds to partial failures. A managed option shifts some implementation tasks to the service, but the data team still owns target permissions, quality checks, and downstream meaning. A custom job gives control but also makes the team responsible for retries, incremental state, and alerting. Avoid selecting on setup speed alone.

| Workload characteristic | Candidate approach | Why it fits | Key review point |
|---|---|---|---|
| Periodic, modest cloud file arrivals | `COPY INTO` in a triggered job | Incremental and idempotent file loading | Reprocessing a selected subset and source file retention |
| Very large or growing file populations | Auto Loader with streaming or pipeline orchestration | Scalable file discovery and schema handling | Checkpoint and schema state ownership |
| Continuous event source | Structured Streaming or managed pipeline connector | Processes events as they arrive | Recovery, late data, and freshness target |
| Supported enterprise SaaS source | Managed Lakeflow Connect connector | Reduces custom authentication and incremental logic | Connector support and governance fit |
| External relational database requiring a landed copy | JDBC or a managed database connector | Reads source data into Delta for independent use | Source load, credentials, and incremental boundaries |
| Read-only external data that should stay in place | Lakehouse Federation where supported | Query without a copy step | Source availability and query performance |

## How it works in practice

For the supplier CSV feed, the team estimates a few thousand files monthly and needs a nightly report. It chooses a scheduled `COPY INTO` job because the volume is bounded and replaying a selected group matters. The team defines a stable destination table, tests idempotent behavior with the same files twice, and records the object storage location and service identity. It sets an alert for failed runs and compares source-file counts with processed-file counts.

For point-of-sale events, the business asks for new records within minutes. The team uses a streaming design, chooses an appropriate Kafka or managed pipeline integration, and tests restart behavior with a controlled interruption. It checks whether the downstream consumer accepts late or duplicate events and designs the table key and merge logic accordingly. The stream checkpoint is stored where the pipeline can access it consistently. It does not schedule a new independent full-history read each minute because that would repeatedly scan old source data and complicate duplicate handling.

For the SaaS feed, the team first checks whether Lakeflow Connect provides a managed connector for the application and whether the workspace meets the connector prerequisites. If it does, the team uses the managed path and validates the destination tables. If it does not, it uses an approved API or SDK and implements pagination, backoff, cursor persistence, and secret handling explicitly. It documents the point at which the source cursor advances so a retry cannot silently skip a page.

A lightweight decision record can be captured in a review ticket:

```text
Source: supplier object storage
Arrival: nightly, a few thousand files per month
Freshness target: next business morning
Schema: mostly stable, new optional columns reviewed
Choice: triggered COPY INTO job
Replay: retry the same file set, test idempotency
Owner: data platform on-call
```

The team validates its choice with a representative month of data, not a tiny sample alone. It records file counts, row counts, malformed records, task duration, and the effect on the source. A production rollout begins with one feed partition or a restricted time range. After the run meets its agreed freshness and completeness checks, the schedule can expand. If the volume changes materially, the documented thresholds trigger a design review rather than silently increasing cluster size.

### Revisit the choice as conditions change

An ingestion approach is not a permanent answer. A file feed that grows from thousands to tens of millions can outgrow the operational characteristics that made `COPY INTO` convenient. A nightly business requirement can become a near-real-time requirement. A SaaS service can add an official connector. Establish observable signals: backlog age, source API quota, file discovery time, failed record count, and schema-change frequency. Use those signals to decide whether to move to a more scalable or managed layer.

Do not equate higher customization with higher quality. Custom code is justified when requirements demand it, such as a special API cursor or source-specific transformation. Otherwise, each custom component adds a place to handle secret rotation, partial runs, retries, and alerts. Conversely, a managed connector is not automatically suitable if it cannot meet the governance or latency requirement. The correct selection is the simplest supported method that satisfies the measured workload and has a clear operating owner.

:::predict A supplier sends one nightly delivery and accepts a morning report. A proposed streaming service would run all day. Which requirement would justify the extra operating time?
Ask whether files arrive throughout the day and must be processed before the next batch. Compare the cost and recovery behavior of a scheduled incremental load against that actual freshness requirement.
:::

:::warning Common pitfalls
- **Using continuous streaming for a daily report without a freshness need.** Match compute behavior to the service target.
- **Using `COPY INTO` for an enormous, continually growing file population without evaluating discovery scale.** Consider Auto Loader for millions of files.
- **Choosing a managed connector before checking source and workspace support.** Verify prerequisites and target semantics.
- **Assuming schema inference changes the Delta table automatically in every path.** Configure each pipeline component's evolution behavior.
- **Copying data when a governed read-only federation query meets the need.** Decide whether independent retention or transformation requires a landing copy.
- **Treating ingestion success as data quality success.** Compare expected source coverage, malformed rows, duplicates, and destination grants.
:::

:::exam-lens Exam focus
- Choose a batch, triggered, or continuous pattern from freshness and arrival behavior.
- Compare `COPY INTO` and Auto Loader using file scale and replay needs.
- Select managed versus custom ingestion based on source coverage and operational ownership.
- Include schema change, data shape, and governance in the method decision.
:::

## Summary

- Start with source type, cadence, volume, schema change, freshness, and governance.
- Prefer the most managed supported approach that satisfies the requirements.
- Use `COPY INTO` for incremental object storage files and evaluate Auto Loader at large scale.
- Streaming is appropriate when continuous arrival and low latency justify its operating model.
- Assign ownership for credentials, retries, schema decisions, quality checks, and alerts.
