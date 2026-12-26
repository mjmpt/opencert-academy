---
id: dbde-l-030
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-gov-1
lang: en
title: Choose managed or external tables deliberately
summary: Choose managed or external tables deliberately.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/managed-versus-external
  title: Managed versus external assets in Unity Catalog
  checked: '2026-12-13'
  expect:
  - Unity Catalog determines where within your account
  - underlying data files remain in place
  - drop behavior
- url: https://docs.databricks.com/aws/en/tables/tables-concepts
  title: Databricks tables concepts
  checked: '2026-12-13'
  expect:
  - catalog.schema.table
  - Use external tables when
  - managed tables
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
A healthcare analytics group is moving a shared event dataset into Unity Catalog. One source is already stored in a cloud bucket and is read by a separate compliance platform. A second dataset is created and maintained entirely by Databricks pipelines. During a proposed cleanup, an operator notices that dropping the first table may leave files behind while dropping the second can eventually remove them. The data engineer must explain the difference and choose table types that preserve ownership and lifecycle expectations.
:::

## What you need to know

### Governance applies to both types

Unity Catalog registers and governs both managed and external tables. It holds metadata used for access control, auditing, and lineage. The word “external” does not mean ungoverned inside Databricks, and “managed” does not mean Databricks owns the customer's cloud data. The distinction concerns who chooses the underlying storage location and who manages the file lifecycle and layout.

A Unity Catalog managed table uses a managed storage location selected by the catalog, schema, or metastore configuration. The data remains in the organization's cloud account. Unity Catalog manages the table's storage lifecycle and can apply managed-table optimizations. Managed tables use Delta Lake or Apache Iceberg formats. For most new tabular data managed in Databricks, Databricks recommends managed tables because the platform can coordinate governance and storage maintenance.

An external table points to a path in cloud object storage that the organization specifies through a Unity Catalog external location. Unity Catalog governs the registered table metadata, but the organization or another system controls the data file lifecycle and layout. External tables can cover formats beyond Delta and Iceberg, including Parquet, JSON, CSV, Avro, and ORC. They are useful when existing files must be registered without moving them, when a non-Databricks process must manage file lifecycle, or when a required format is not supported for managed tables.

### Drop behavior and responsibility

Dropping the Unity Catalog registration for an external table removes the metadata. The underlying data files remain in storage. This protects files from deletion by that metadata operation, but it does not automatically clean up obsolete files. Someone must own retention, compaction, schema coordination, and cleanup. If multiple systems write to the same path, define which system owns changes and how the catalog is refreshed.

When a managed table is dropped, Unity Catalog deletes its underlying files after the recovery period. The current documentation describes a default recovery period of seven days, after which an asynchronous purge deletes files. This is a material lifecycle difference. Before deleting a managed table, confirm that the table is not the authoritative copy and that recovery and retention requirements are understood. Do not equate dropping a table with immediately deleting every byte at that moment, and do not rely on a recovery window as a backup strategy.

Managed and external tables also differ in operational features and constraints. Managed tables support platform-managed optimization and lifecycle behavior. External tables leave file organization and lifecycle to the data owner. External tables are not automatically safer simply because files remain after a drop: direct cloud access can bypass Unity Catalog controls, auditing, and lineage. Limit direct access and define a single write path where possible.

| Decision | Managed table | External table |
|---|---|---|
| Storage location | Selected by Unity Catalog managed storage configuration | Specified by the table owner within a registered external location |
| File layout and lifecycle | Managed by Unity Catalog and Databricks features | Managed by the organization or external system |
| Drop registration | Files deleted after recovery period | Metadata removed; files remain |
| Typical format fit | Delta Lake or Apache Iceberg | Delta, CSV, JSON, Avro, Parquet, ORC, and other supported formats |
| Typical reason to choose | New data managed within Databricks | Existing path, external lifecycle owner, or unsupported managed format |

### Privileges and safe operations

The table type does not replace Unity Catalog privileges. A user still needs appropriate catalog and schema usage privileges and operation-specific rights. Creating a table requires `USE CATALOG`, `USE SCHEMA`, and `CREATE TABLE` on the schema. Querying requires `SELECT`, and writes need the required table modification privileges. For external tables, cloud identity and external location permissions also matter. A successful `CREATE TABLE` does not prove that every later reader has direct cloud path access.

Use a three-part name such as `catalog.schema.table` for governed access. Avoid teaching consumers to read managed table files by raw path. Databricks warns that path-based access to managed tables is unsupported because it can bypass controls and interfere with managed-table features. When a separate engine needs access, evaluate supported open APIs or sharing mechanisms, instead of granting broad bucket access by habit.

## How it works in practice

For the pipeline-owned event data, the team creates a managed table in the intended catalog and schema. The platform selects its managed storage location. Analysts receive table privileges through Unity Catalog groups, while the pipeline identity receives the needed write privileges. The table name, owner, retention policy, and recovery process are documented before production data is loaded.

For the existing compliance dataset, the storage owner confirms the exact path and creates or uses a Unity Catalog external location backed by a storage credential. The table is registered against that governed location:

```sql
CREATE TABLE compliance.audit.device_events
USING DELTA
LOCATION 's3://org-compliance-prod/device-events';
```

The path must be covered by an external location and the creator needs the applicable Unity Catalog access. The team verifies that the external system's writes are compatible with the table format and transaction log behavior. It records who owns schema changes, file retention, compaction, and incident restoration. A separate process is not allowed to delete or rewrite files without coordination with Databricks readers.

Before cleanup, the administrator checks table type and location rather than infer behavior from a name. A controlled metadata inspection can be used to see table properties, while the catalog record and external location configuration establish the governed path. The operator confirms backups, downstream dependencies, and owner approval before issuing `DROP TABLE`. For a managed table, the owner explains the recovery period and eventual file purge. For an external table, the owner explains that dropping the registration will not clean up storage and opens a separate storage lifecycle task if cleanup is intended.

A short change record captures the decision:

```text
object: compliance.audit.device_events
kind: external Delta table
path_owner: Compliance Storage Operations
catalog_owner: Data Governance
write_owner: Compliance ingestion service
retention: managed by source storage policy
cleanup_on_drop: no, metadata removal only
```

The entry prevents a future administrator from treating the Unity Catalog object as the sole owner of the data. The same discipline applies when converting tables: verify format support, storage path, readers, writer coordination, and rollback plan before migration. Conversion changes lifecycle responsibility, not just a label in a catalog. If the external platform needs continued direct path access, assess whether the managed-table approach still satisfies that requirement through a supported integration.

:::predict A catalog entry is an external Delta table at a path owned by Compliance Storage Operations. The data owner requests `DROP TABLE` and assumes the files will be removed. What must the administrator confirm and communicate before acting?
Confirm the table type, governed path, external-location access, storage owner, downstream readers, and approved retention or cleanup plan. Dropping the external table removes its catalog registration, not the externally managed files. Explain that storage deletion needs a separate authorized lifecycle action, and record ownership and recovery responsibility before issuing the command.
:::

:::warning Common pitfalls
- **Assuming external means outside governance.** Unity Catalog governs registered metadata and access for both types.
- **Assuming managed means Databricks owns the data.** The files remain in the customer's cloud account.
- **Expecting an external table drop to delete files.** Treat metadata cleanup and storage cleanup as separate operations.
- **Treating a managed-table recovery window as a backup.** Maintain a separate recovery design for required data.
- **Allowing uncontrolled direct cloud writes.** Coordinate external writers because they can undermine governance visibility and table consistency.
:::

:::exam-lens Exam focus
- Identify who chooses storage location and controls file lifecycle for each table type.
- Predict what happens to files when a managed or external registration is dropped.
- Select external tables for existing paths, externally managed lifecycles, or supported non-managed formats.
- Select managed tables when Databricks should coordinate storage lifecycle and optimization.
- Distinguish Unity Catalog governance from the managed-table storage meaning of “managed.”
:::

## Summary

- Unity Catalog governs both managed and external tables.
- Managed tables place location and lifecycle responsibilities with Unity Catalog while data remains in the customer's cloud account.
- External tables register a specified path and leave file lifecycle with the owner or external system.
- Dropping external metadata leaves files; dropping a managed table leads to file deletion after the recovery period.
- Check access paths, writer ownership, retention, and supported formats before creating or dropping a table.
