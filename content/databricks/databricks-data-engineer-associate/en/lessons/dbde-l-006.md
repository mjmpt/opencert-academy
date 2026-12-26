---
id: dbde-l-006
exam: databricks-data-engineer-associate
objective_ids:
- dbde-ing-4
lang: en
title: Configure Lakeflow Connect for enterprise ingestion
summary: Use governed connections and ingestion pipelines while checking each connector’s source requirements
  and operational model.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ingestion/lakeflow-connect
  title: Lakeflow Connect connector concepts
  checked: '2026-12-13'
  expect:
  - Managed connectors produce ingestion pipelines that are governed by Unity Catalog
- url: https://docs.databricks.com/aws/en/connect/managed-ingestion
  title: Connect to managed ingestion sources
  expect:
  - USE CONNECTION privilege
  - An admin user must create the connection
  checked: '2026-12-13'
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
---

:::brief Scenario
A healthcare provider needs to bring a subset of its SaaS support cases and operational database changes into a governed analytics catalog. Security requires source credentials to stay out of notebooks, while the platform team wants incremental refreshes and clear ownership of pipeline failures. The engineer must decide what Lakeflow Connect manages and which setup remains an administrator responsibility.
:::

## What you need to know

### Connections separate credentials from pipeline authorship
Lakeflow Connect provides managed ingestion connectors for supported enterprise applications and databases. A Unity Catalog connection stores authentication information for a source. A pipeline uses that connection to extract data and write destination tables. This separation lets a platform administrator provision credentials while granting pipeline authors `USE CONNECTION` rather than exposing the source secret. The privilege does not mean the user can administer the source account or read arbitrary credentials. Access should follow the least privilege required for pipeline creation and operation.

A connection is a governed securable object, so naming and ownership matter. Use a connection name that identifies the source system and environment without embedding credentials or sensitive customer data. Development and production should not accidentally share a connection if their source endpoints or access boundaries differ. An administrator may need to create the connection before a non-admin user can create a pipeline through programmatic interfaces. For some UI flows, an administrator can create the connection and pipeline together. Verify the supported workflow for the chosen connector and workspace.

### Pipelines handle incremental movement
A managed connector pipeline reads from the source and writes to destination tables in Unity Catalog. Many managed connectors ingest incrementally, avoiding repeated full copies for each update. The connector type determines its components and behavior. SaaS, file, query-based, and streaming connectors do not all use identical architecture. Standard database CDC connectors can include an ingestion gateway on classic compute, while managed pipeline processing commonly uses serverless compute by default. Do not generalize one connector's network or compute requirements to every other connector.

Incremental ingestion is not the same as a guarantee that every source change is available immediately. Source API limits, permissions, retention, network access, and connector support affect freshness. The pipeline owner needs a service expectation for update cadence, a failure alert, and a reconciliation process. When a source is unavailable, the job can lag even though its configuration is unchanged. Check the connector's source-specific documentation for supported objects, required permissions, and refresh semantics before promising a latency target.

### Governance and connector choice
Unity Catalog governs the connection and destination tables. The destination schema should reflect data classification and ownership. Limit access to the source connection, pipeline, and landed data independently. Someone permitted to build a pipeline should not automatically receive broad read access to all resulting tables. Likewise, a reader of a curated destination does not need source credentials. This separation supports audits and reduces accidental exposure through notebook code.

Lakeflow Connect is appropriate when a supported managed connector meets the source, incrementality, and governance needs. A custom API integration may be required when a connector is unavailable or the source behavior is unusual. Lakehouse Federation is a different choice: it enables queries against external systems without moving all data into destination tables. For a managed ingestion connector, data is moved into the lakehouse. Compare freshness, transformation needs, source load, and governance before choosing.

| Pattern | Moves data into destination tables | Typical control point |
|---|---|---|
| Lakeflow Connect managed ingestion | Yes, incrementally for supported sources | Unity Catalog connection and pipeline |
| Lakehouse Federation | No full ingestion is required for querying | Foreign connection or catalog and query access |
| Custom API or Spark ingestion | Usually yes, with user-managed logic | Code, secret handling, retries, and checkpoints |

## How it works in practice

For a supported SaaS source, the administrator first creates a Unity Catalog connection with credentials kept in the connection object. The administrator grants the designated ingestion group permission to use it and the required catalog privileges for pipeline and destination operations. The team creates a pipeline, selects only approved source objects, maps them to a destination catalog and schema, and reviews the generated configuration before the first run. The data steward confirms that selected fields are permitted for the target classification.

A pipeline definition should be kept reviewable. The exact connector fields vary, so the following is a conceptual checklist rather than a universal configuration block:

```text
Source system: approved production tenant
Connection: uc_conn_support_prod
Pipeline owner: data-ingestion group
Destination: main.bronze.support_cases
Selected objects: cases, case_comments
Refresh: connector-supported incremental mode
Monitoring: failure alert and freshness check
```

The connection name shown here is illustrative. Do not treat it as a valid CLI command or assume every connector exposes the same settings. In practice, use the connector's supported UI, API, or Declarative Automation Bundle interface. Some connectors support pipeline creation through APIs and bundles; available entry points vary by connector. If a bundle references a connection that does not exist, arrange a pre-deploy step or have an administrator provision it first. Keep the credential itself outside the bundle file.

For a database source using change data capture, the team confirms that the source configuration, log retention, and network path meet the connector requirements. The ingestion gateway extracts snapshots and change information for supported database connectors; destination tables are maintained by the pipeline. The platform operator monitors both gateway health where applicable and pipeline status. A successful initial snapshot does not prove that ongoing change capture is healthy. Compare source update timestamps with destination freshness, and alert when the observed lag exceeds the data product's agreed threshold.

During rollout, start with a narrow set of non-sensitive objects in a development environment. Validate row counts, update behavior, deletions, and field mapping against the source system. Then request a change review for the production connection and pipeline. Avoid copying production credentials into a development workspace for convenience. Promote configuration separately from credentials so a tested pipeline definition can be deployed while the appropriate environment-specific connection is supplied by administrators.

When a connector fails, identify which layer failed before changing settings. Authentication errors point to connection credentials or source grants. Permission errors can arise from source access or Unity Catalog destination privileges. A pipeline update failure may result from unsupported connector configuration. A freshness gap can reflect source throttling or a stopped incremental process. Preserve run logs and connector error details, then use the source-specific troubleshooting guidance. Avoid repeatedly recreating pipelines because that can obscure lineage and make ownership unclear.

Finally, document the operational boundary. Record the source owner, connection owner, pipeline owner, table steward, expected refresh, and escalation route. State what happens when a source object is renamed or removed. A source schema change may require connector-specific handling; do not assume the same Auto Loader evolution modes apply to every managed connector. The contract should say whether new columns are accepted, quarantined, or require approval. This clarity lets downstream teams distinguish a valid empty result from an interrupted feed.

:::predict The connection test succeeds but the connector cannot read one required source table. Has the ingestion account passed acceptance?
Verify that the configured identity can read each approved object and that the pipeline can deliver a sample to the intended destination. A connection test covers only one part of that path.
:::

```oca-lab
{
  "id": "dbde-006-review",
  "type": "branch",
  "title": "Accept an ingestion connection",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Two tables load. The third returns an object permission error. Where should the owner start?",
      "choices": [
        {
          "label": "Review the source grant for the named table and connector identity.",
          "verdict": "best",
          "outcome": "The investigation targets the denied operation.",
          "explain": "Successful reads elsewhere narrow the failure.",
          "next": "second"
        },
        {
          "label": "Replace the destination warehouse.",
          "verdict": "avoid",
          "outcome": "The source denial remains.",
          "explain": "The failed operation occurred before delivery."
        }
      ]
    },
    "second": {
      "prompt": "The initial snapshot completes. A later source update is absent after the expected interval. What should be tested?",
      "choices": [
        {
          "label": "Trace that update through synchronization history and the target key.",
          "verdict": "best",
          "outcome": "The test covers ongoing ingestion.",
          "explain": "Initial loading and later changes exercise different stages."
        },
        {
          "label": "Accept the initial row count.",
          "verdict": "avoid",
          "outcome": "The update remains unverified.",
          "explain": "An update can leave the row count unchanged."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Putting source credentials in notebook or bundle text.** Use a governed Unity Catalog connection.
- **Granting broad source access to every pipeline author.** Grant connection usage and destination privileges to named roles.
- **Assuming all connectors have identical compute and refresh behavior.** Check the connector-specific requirements.
- **Confusing ingestion with federation.** Decide whether the workload needs persisted destination tables or remote queries.
- **Promising freshness without validating source limits.** Measure lag and document a realistic service expectation.
:::

:::exam-lens Exam focus
- Explain the roles of a Unity Catalog connection, ingestion pipeline, and destination table.
- Determine how connection privileges let pipeline authors work without seeing credentials.
- Distinguish managed ingestion from Lakehouse Federation and custom code.
- Identify source-specific availability, permissions, and operational responsibilities.
:::

## Summary

- Connections store source authentication as governed Unity Catalog objects.
- Pipelines use connections to move supported source data to destination tables.
- Connector types differ in components, compute, interfaces, and incremental behavior.
- Separate connection use, pipeline operation, and destination data access.
- Verify connector-specific source requirements and freshness before production rollout.
