---
id: dbde-l-001
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-plat-1
lang: en
title: Trace a governed Delta table from storage to SQL
summary: Relate lakehouse storage, Delta Lake transactions, and Unity Catalog permissions during a production access
  change.
origin: ai-draft
sources:
- url: https://docs.databricks.com/en/lakehouse/index.html
  title: What is a data lakehouse?
  checked: '2026-12-13'
  expect:
  - combines the benefits of data lakes
- url: https://docs.databricks.com/en/delta/index.html
  title: What is Delta Lake in Databricks?
  checked: '2026-12-13'
  expect:
  - optimized storage layer
- url: https://docs.databricks.com/en/data-governance/unity-catalog/index.html
  title: What is Unity Catalog?
  checked: '2026-12-13'
  expect:
  - unified governance layer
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
A regional health analytics team has moved encounter extracts from a collection of notebooks into a shared lakehouse. A reporting analyst can query one table but receives an access error on another table in the same catalog. The platform operator must explain which layer stores the records, which layer governs table access, and what to inspect before changing grants.
:::

## What you need to know

### The lakehouse combines storage and analytical access

A data lakehouse supports data stored in open file formats while adding capabilities expected from analytical databases. In Databricks, files in cloud object storage remain the durable data layer. Tables, notebooks, SQL warehouses, and data engineering jobs provide different ways to work with those data. Separating storage from compute means a SQL query engine can read governed tables without turning a notebook cluster into the permanent home of the records.

This distinction is operationally useful. If a scheduled job cluster terminates after writing a table, the table data can remain in storage. A different authorized compute resource can query it later. The table's lifecycle is therefore not the same as the lifecycle of the cluster that processed it. Operators should avoid treating a stopped cluster as evidence that data was deleted, or treating a notebook path as the data's only identity.

### Delta Lake supplies table transactions

Delta Lake is the storage layer used for Databricks tables. It adds a transaction log alongside data files. The log records table changes and lets readers identify a consistent table version while writes occur. This is different from placing arbitrary Parquet files in a folder and assuming the folder alone provides table transaction semantics. Delta tables still store data files in cloud storage, but the log coordinates their table state.

A table write can create a new version, and supported operations can expose prior versions for time travel or recovery. Those capabilities have retention and configuration limits. Do not promise that every historical version remains queryable forever. Treat retention settings, vacuum behavior, and backup requirements as separate operational decisions. The key architecture point is that Delta Lake manages table state and transactions over files, while Unity Catalog manages governed object identity and permissions.

### Unity Catalog provides a governance namespace

Unity Catalog is Databricks' unified governance layer for data and AI assets. A common table name has the three-part form `catalog.schema.table`. The catalog and schema provide the namespace; the table is the object. A user typically needs privileges at relevant levels and `USE CATALOG` and `USE SCHEMA` to resolve and use an object, in addition to a permission such as `SELECT` on the table. Having compute access alone does not grant data access.

Privileges can be granted to users, groups, or service principals. Teams generally manage access through groups so that staff changes do not require editing every object grant. The effective result also depends on workspace assignment, identity, object ownership, and applicable policies. When a query fails, inspect the exact principal and fully qualified name, then trace namespace use privileges and object privileges. Do not solve an access error by granting broad access at the metastore or catalog level without determining the missing privilege.

### Keep the layers separate during diagnosis

The layers answer different questions. Cloud storage answers where the bytes live. Delta Lake answers how a table's versions and transactions are represented. Unity Catalog answers how a governed object is named and who may operate on it. Compute answers which resources execute a query or transformation. Troubleshooting becomes faster when each layer is checked independently.

| Layer | Main responsibility | Example diagnostic question |
|---|---|---|
| Cloud object storage | Durable files and transaction-log files | Does the configured storage location exist and remain reachable? |
| Delta Lake | Table versions and transactional reads and writes | Is the object a Delta table, and is its transaction history healthy? |
| Unity Catalog | Names, ownership, grants, and governance | Can this principal use the catalog, schema, and table? |
| Compute | Executes SQL, notebooks, or jobs | Is the chosen warehouse or cluster available for this workload? |

## How it works in practice

The operator receives a ticket stating that group `claims_readers` needs read access to `main.clinical.encounters`. First confirm the query's fully qualified table name and the identity used by the SQL session. Then inspect the catalog and schema use privileges and the table's select grant. A narrowly scoped grant could look like this, when the operator has authority and the names match the workspace:

```sql
GRANT USE CATALOG ON CATALOG main TO `claims_readers`;
GRANT USE SCHEMA ON SCHEMA main.clinical TO `claims_readers`;
GRANT SELECT ON TABLE main.clinical.encounters TO `claims_readers`;
```

The order of these statements is not a substitute for change control. The operator should first establish whether the group is the intended principal, whether the table is managed by Unity Catalog, and whether access is approved for the sensitive dataset. The grant should be recorded against the ticket. Validate the outcome by using an authorized test identity and querying a limited, approved sample. A successful `SHOW GRANTS` inspection can help confirm configuration, but it does not demonstrate that every downstream query is permitted under row filters or column masks.

For a table investigation, identify the catalog object and storage representation separately. A Unity Catalog table can be managed or external, which affects the relationship between the table lifecycle and underlying files. Do not manually edit a Delta transaction log or delete files to fix a permission error. Permissions are resolved through the governance layer, while file deletion can corrupt table state or remove data. If a table is missing, verify the namespace and object existence before inspecting storage paths.

A useful review record includes the principal, full object name, requested action, relevant grants, and compute resource used for the test. Avoid copying patient or customer rows into a ticket. A metadata query or a redacted error is usually enough to show whether the failure occurs during name resolution, authorization, or execution. This gives platform and data owners a shared evidence trail without exposing the underlying records.

:::predict A storage listing includes files from an earlier correction. The current SQL result omits the superseded rows. Which evidence should settle the discrepancy?
Identify the registered table and the Delta snapshot used by the query. Compare the active files for that version with the correction history. A directory can contain files outside the current snapshot.
:::

:::warning Common pitfalls
- **Confusing compute permission with table permission.** A user may be allowed to start a warehouse yet lack `SELECT` on a table.
- **Assuming the cluster owns the data.** Clusters execute work; durable table data is stored separately.
- **Treating a folder of Parquet files as equivalent to a governed Delta table.** Verify the table format and catalog registration.
- **Granting at a broader scope than needed.** Identify the missing privilege and use the smallest approved object scope.
- **Deleting storage files to repair an access problem.** Resolve catalog grants and object identity before touching data.
- **Promising unlimited historical recovery.** Check retention and operational recovery requirements before relying on old versions.
:::

:::exam-lens Exam focus
- Distinguish the lakehouse storage layer, Delta Lake table capabilities, Unity Catalog governance, and compute.
- Interpret a three-part table name and identify the catalog, schema, and table.
- Recognize why namespace use privileges and object privileges both matter.
- Choose an appropriate troubleshooting layer from the observed failure.
:::

## Summary

- The lakehouse combines cloud object storage with analytical services.
- Delta Lake adds transactional table state over stored files.
- Unity Catalog governs names, ownership, and access to data objects.
- Compute executes work but does not itself grant table privileges.
- Diagnose the principal, namespace, object grants, storage, and compute separately.
- Limit grants and recovery claims to what the approved design supports.
