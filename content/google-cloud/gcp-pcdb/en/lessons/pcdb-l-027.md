---
id: pcdb-l-027
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.3
lang: en
title: Use Cloud SQL exports and imports deliberately
summary: Choose SQL dump exports for portability, secure the Cloud Storage path, and validate imported data.
origin: ai-draft
sources:
- url: https://cloud.google.com/sql/docs/mysql/import-export/import-export-sql
  title: Export and import using SQL dump files
  checked: '2026-12-13'
  expect:
  - exporting and importing data into Cloud SQL instances using SQL dump files
  - After completing an import operation, verify the results
- url: https://cloud.google.com/sql/docs/mysql/import-export
  title: Best practices for importing and exporting data
  checked: '2026-12-13'
  expect:
  - This page provides best practices for importing and exporting data with Cloud SQL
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
A media company is moving a reporting database from a self-managed MySQL server into Cloud SQL. The source system must remain available during the rehearsal, and the migration team needs a portable dataset for a test import. A previous export failed because the Cloud SQL instance service account could not write to the destination bucket. The team must choose an export path, grant only the needed access, and validate the target before cutover.
:::

## What you need to know

### An export file is a transfer artifact

Cloud SQL can export data into SQL dump files stored in Cloud Storage. A dump can be imported into another Cloud SQL database or downloaded for local use. It is useful for data movement, selective transfer, testing, and portability. It does not behave exactly like a native Cloud SQL backup. Backups have Cloud SQL restore workflows and retention controls; a dump must be stored, protected, imported, and validated as a file-based process.

For a full database migration from a supported database server, Google points to Database Migration Service as an alternative to exporting and importing files. That may be more appropriate when continuous replication and a controlled cutover are needed. A SQL dump remains useful for a rehearsal, a smaller transfer, or a data subset. Choosing the mechanism depends on size, downtime tolerance, schema conversion, source availability, and fallback requirements.

Cloud SQL export operations use database resources. Google advises ensuring at least 25 percent of the database size is free on the instance before a large export, to reduce issues from aggressive autogrowth. Under-provisioned instances can experience effects on normal operations. Schedule large work during an appropriate window and review whether export offloading is available for the database engine and workflow.

### Access spans the caller and the instance service account

An export to Cloud Storage has two permission paths. The user or automation initiating the export needs Cloud SQL permissions, such as the Cloud SQL Editor role or a custom role with the documented instance-get and export permissions. Separately, the Cloud SQL instance service account needs permission to write objects into the bucket. Granting the caller access to the bucket does not automatically grant the database service account that access.

Prefer a dedicated bucket or prefix with narrow access and an appropriate location. The export can contain sensitive data, so use the organization's encryption, retention, and audit controls. Grant the instance service account only the bucket permissions required for the chosen export mode. Some parallel export workflows need additional list and delete permissions; do not assume they are always necessary. Remove temporary permissions after the operation if the runbook requires that cleanup.

Imports need their own permissions and compatibility checks. The dump may include database creation and use statements. If the destination database has a different name, those statements and references may need adjustment. Objects such as views, triggers, and stored procedures can include DEFINER clauses that cause import failures depending on execution order and target privileges. Review the dump format and target engine before production use.

### A successful operation is not proof of correct data

An export job completing only establishes that the service wrote an artifact. Confirm the object path, expected file size or manifest, encryption posture, and access controls. For an import, Google explicitly advises verifying the results. Check schema objects, row counts, representative records, constraints, application queries, and any engine-specific behavior. Reconcile source and target totals for a known snapshot or documented extraction time.

A dump can represent a consistent point for some workflows, but the team must understand the engine and export method in use. A long-running export while writes continue may not represent the exact cutover state the application expects. Plan a write freeze, replication catch-up, or other consistency mechanism if the migration requires a precise handoff. Preserve a clear record of the source state represented by the file.

| Method | Strength | Limitation to plan for |
|---|---|---|
| Native Cloud SQL backup | Managed recovery points and restore workflow | Not a portable SQL file for arbitrary tools |
| SQL dump export/import | Portable artifact suitable for transfer and rehearsal | Requires bucket permissions, compatibility review, and import validation |
| Database Migration Service | Managed migration workflow for supported sources | Requires migration setup, connectivity, and a cutover plan |
| Manual client dump | Direct control over dump process | Operator owns consistency, transfer, permissions, and recovery steps |

## How it works in practice

For the rehearsal, the engineer records the source database name, target engine and version, desired data scope, and timestamp represented by the dump. The Cloud SQL administrator checks the instance's free disk capacity and selects a quiet period. The bucket is dedicated to this transfer and located according to data residency policy. The team identifies the Cloud SQL instance service account using the instance description and grants it the narrow object access needed for the export.

The caller then starts the export through the console or the documented `gcloud sql export sql` workflow. A simplified command pattern is:

```bash
gcloud sql export sql reporting-prod \
  gs://db-transfer-stage/rehearsal/reporting.sql.gz \
  --database=reporting
```

Exact flags depend on the chosen service behavior and whether an offloaded export is required. The engineer watches the operation to completion and confirms the object exists at the expected path. The ticket captures the source identity, database, start and completion times, destination object, and the permissions used.

Before importing, the migration team reviews database-name statements, object definitions, and target compatibility. They create or select a nonproduction target and grant the importer access to the object. If a target database name differs, they adjust references in a controlled copy of the dump. They run the import, wait for the operation to finish, and inspect object counts and representative data. A smoke test exercises the reporting queries that matter to users.

For the final migration, a rehearsal is not enough. The team decides how to capture changes after the rehearsal dump. If the application writes continuously, they choose a migration mechanism that can keep the target current or define a short write pause and a final export. They compare source and target counts after the final load, check application credentials and network access, and obtain owner approval before switching readers. The old database remains available for rollback according to the agreed plan until the new service is accepted.

Afterward, temporary bucket permissions are revoked, and the artifact is retained or deleted according to the approved data policy. The team records any import warnings and required transformations. Those records let the next operator tell the difference between a verified migration artifact and an arbitrary SQL file left in object storage.

```oca-lab
{
  "id": "gcp-pcdb-2-3-mysql-export-rehearsal",
  "type": "branch",
  "title": "Repair a Cloud SQL export rehearsal",
  "prompt": "Use rehearsal evidence to choose a portable, controlled export path.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A MySQL export fails because the Cloud SQL instance service account cannot write to the destination bucket. The source must stay available. What should the administrator do?",
      "choices": [
        {
          "label": "Verify the bucket path and grant the instance service account minimum required write access, then rerun in a suitable window.",
          "verdict": "best",
          "outcome": "The export identity receives scoped access",
          "explain": "The error names the service identity and destination write path. Fixing that permission preserves the online source for rehearsal.",
          "next": "second"
        },
        {
          "label": "Grant broad project-wide storage permissions to all database operators and rerun during peak traffic.",
          "verdict": "avoid",
          "outcome": "Access scope and timing are poor",
          "explain": "Broad human access does not address the instance identity cleanly, and peak export can affect normal operations."
        }
      ]
    },
    "second": {
      "prompt": "The dump imports into a test Cloud SQL instance. What evidence should be required before accepting the rehearsal?",
      "choices": [
        {
          "label": "Check import completion, representative row counts and application queries, then document artifact location and access controls.",
          "verdict": "best",
          "outcome": "The transfer is validated as usable data",
          "explain": "A successful operation message does not prove expected records and queries are present."
        },
        {
          "label": "Accept the export because the object exists in Cloud Storage, with no import or data checks.",
          "verdict": "avoid",
          "outcome": "The destination data remains unproven",
          "explain": "Object existence confirms file creation only, not a successful import or usable records."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Granting the human caller bucket access only.** The instance service account also needs the documented object permissions for a Cloud SQL export.
- **Treating a dump as a managed backup.** Use the correct restore mechanism for the recovery objective and protect dumps as sensitive files.
- **Ignoring instance capacity during a large export.** Check free space and schedule the operation to limit performance risk.
- **Importing without reviewing database names and DEFINER clauses.** Inspect the dump and target compatibility before the production load.
- **Calling an import successful without data checks.** Verify schema, counts, sample records, and application behavior.
- **Using a rehearsal file as a final cutover snapshot.** Account for writes that happened after the file was created.
:::

:::predict A MySQL migration rehearsal needs a portable dataset, and the destination import fails with a permission error naming the Cloud SQL instance service account. The source must stay online. What should the administrator verify before repeating the export, and why is a native backup not automatically the right artifact?
Verify the destination bucket and object path, then grant the Cloud SQL instance service account the minimum required write access and confirm the export operation can use that location. Retry during an appropriate window and validate the resulting dump and imported data. A SQL dump is a portable transfer artifact suited to this rehearsal. A native backup follows a Cloud SQL restore workflow and does not replace the required file-based transfer.
:::

:::exam-lens Exam focus
- Select exports for portable transfer and distinguish them from backup restore.
- Identify the separate IAM requirements of the caller and instance service account.
- Recognize capacity, consistency, and target compatibility as migration concerns.
- Explain why import verification is required after the operation reports success.
- Consider Database Migration Service for supported full-database migrations with cutover needs.
:::

## Summary

- SQL dumps are file-based transfer artifacts, not interchangeable with native backups.
- Cloud SQL exports to Cloud Storage require permissions for both the initiator and instance service account.
- Large exports consume resources, so check available capacity and schedule deliberately.
- Review database names, object definitions, and target compatibility before importing.
- Verify imported data and plan how to handle writes created after the export snapshot.
