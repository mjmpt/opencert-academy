---
id: awsdeng-l-012
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-store-2
lang: en
title: Operate a governed data catalog
summary: Manage Glue discovery, stable metadata interfaces, and catalog access across Regions.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/add-crawler.html
  title: Using crawlers to populate the Data Catalog
  checked: '2026-12-13'
  expect:
  - populate the AWS Glue Data Catalog with databases and tables
  - determines the root of a table
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/lf-permissions-overview.html
  title: Overview of Lake Formation permissions
  checked: '2026-12-13'
  expect:
  - pass permission checks by both IAM and Lake Formation
  - apply only in the Region in which they were granted
- url: https://docs.aws.amazon.com/glue/latest/dg/components-overview.html
  title: AWS Glue components
  checked: '2026-12-13'
  expect:
  - one AWS Glue Data Catalog per AWS Region
  - Amazon Athena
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
A national retailer has several analytics teams using AWS Glue, Athena, and Amazon Redshift Spectrum. A seasonal crawler created duplicate tables after a directory naming change, and a new analyst can see a table name but cannot query its data. The platform team needs a catalog operating model that keeps metadata stable, scopes discovery, and makes authorization failures diagnosable.
:::

## What you need to know

### Treat catalog metadata as an interface

AWS Glue Data Catalog gives data consumers a shared way to find technical descriptions of datasets. A table points to data in a source such as Amazon S3 and describes its structure. Query and processing services can use the definition without every consumer maintaining a separate copy of the schema. This shared interface creates a dependency: changing a table location, columns, or partition structure can affect several jobs and reports.

Plan metadata changes like other production interface changes. Identify table owners and consumers. Establish naming and description conventions, separate raw and curated assets, and state which schema is supported. Preserve an approved table name when the underlying files are reorganized, or publish a deliberate replacement and migrate consumers. A crawler can automate discovery, but unrestricted crawler output should not automatically become the enterprise contract.

The catalog is regional. AWS Glue provides one Data Catalog per account per Region, with databases and tables in that regional collection. Consumers need to connect to the correct Region or use a designed sharing or replication approach. Lake Formation permissions also apply in the Region where they are granted. A multi-Region system therefore needs both a metadata placement plan and region-aware permission operations.

### Make discovery repeatable and bounded

A crawler has a target data source, security role, classifier behavior, and output configuration. Scope the target to a prefix or data source with a clear owner. Avoid scanning buckets that contain temporary uploads, personal work areas, and unrelated feeds. Separate crawler schedules when sources have different schemas or change rates. Use a staging database for newly discovered datasets so the team can inspect results before consumers depend on them.

Folder structure matters. For S3 sources, a crawler can infer tables and partitions from paths and schema similarities. A directory can be interpreted as a table root or partition according to its layout and contents. Keep partition keys and folder names consistent. A layout that introduces a new directory level or changes capitalization can alter how data is grouped. Review the resulting table location, partition keys, and row counts after a representative run.

Choose a schema-change policy based on the source contract. Additive changes may be compatible with some readers, while a changed type or renamed column can break them. Do not rely on crawler success as approval. Compare the inferred result with a producer-owned schema, then test affected jobs and queries. Keep raw source objects and a rollback path if a catalog update points consumers to malformed or incomplete data.

### Govern visibility and data use

Catalog access has multiple layers. IAM policies control calls to AWS Glue and other service APIs. Lake Formation can control permissions on catalog resources and underlying data, including database, table, column, and row scopes where the access pattern supports them. A request can be allowed at one layer and denied at another. Seeing a table in a catalog does not prove that the principal can read its records.

Map user groups or workload roles to data domains and least-privilege grants. Use named resources or tag-based policies according to how the organization manages access. Keep the grant scope aligned with classification. A broad database grant can be reasonable for a curated public dataset but inappropriate for a mixed database that contains sensitive fields. Where Lake Formation governs resources, verify the existing compatibility and hybrid access configuration before changing IAM-only behavior.

Also check access to the underlying data location and encryption keys when relevant. A catalog permission does not automatically make every S3 or KMS operation succeed. Conversely, direct S3 permissions may expose data through a path that bypasses the intended table-level controls. Review every available route to the objects, and test with the actual consumer role rather than an administrator session.

| Catalog task | AWS Glue role | Governance check |
|---|---|---|
| Discover a new S3 prefix | Crawler infers metadata and creates table definitions | Target scope, role access, and schema review |
| Query a catalog table | Consumer service reads the table definition | IAM API access and catalog permissions |
| Read source objects | Query or processing service retrieves data | Lake Formation data access, S3, and encryption permissions |
| Share data across Regions or accounts | Catalog and integration design exposes metadata | Region, resource sharing, and grant scope |

## How it works in practice

For the retailer, inventory the duplicate tables and identify the S3 prefixes that produced them. Compare each table's location, columns, partition keys, and last update. Determine whether the duplicates are accidental, represent separate seasons, or reflect legitimate schema versions. Do not delete catalog entries until downstream jobs have been searched and owners confirm they no longer depend on them.

Create a controlled staging database for crawler output. Give each source a narrow target and an execution role with read access to that source and permission to update only the intended catalog resources. For a seasonal sales prefix, inspect the path pattern and sample files. Run the crawler against representative data, then verify that one logical table includes the intended date partitions. Confirm the table is not merging a separate return feed with a different schema.

After the metadata review, publish or update the curated table. Add a description that identifies the dataset owner, refresh frequency, event-time field, and known omissions. A catalog consumer should understand whether late-arriving records are included and whether the table is raw or cleaned. Link the table to a versioned data contract in the team's documentation system. Keep the contract in source control so a change can be reviewed and reproduced.

For the analyst's access issue, test the exact role used by the query. First confirm that IAM permits the Glue and query service operations. Then inspect Lake Formation grants on the catalog, database, and table. If the role should see only a subset of columns, confirm the grant or data filter is attached to the correct resource. Finally check access to the S3 location and any encryption key. Do not add broad S3 access merely because a query failed; that could bypass the intended governance path.

Set an operational alert for crawler failures and unexpected output changes. Track table counts, schema differences, and partition discovery. Have the data owner approve breaking changes and notify consumers before modifying a shared interface. When data is copied into another Region, define how metadata and grants are created there. A successful crawler in one Region does not create a globally visible table or grant permissions elsewhere.


:::predict Two teams publish tables named daily sales. One excludes returns and the other includes them. Which catalog evidence should precede a recommendation to finance?
Compare definitions, owners, source lineage, refresh dates and treatment of returns with the requested measure. Confirm a known refund in the selected table and publish the distinction in both descriptions.
:::

```oca-lab
{
  "id": "awsdeng-012-review",
  "type": "branch",
  "title": "Resolve a sales definition",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Finance wants net sales. One table is marked popular and one has a reviewed refund rule. What should the steward test?",
      "choices": [
        {
          "label": "Reconcile a refunded order under the reviewed rule.",
          "verdict": "best",
          "outcome": "The example tests the requested measure.",
          "explain": "Popularity reflects use across many purposes.",
          "next": "second"
        },
        {
          "label": "Select the most frequently queried table.",
          "verdict": "avoid",
          "outcome": "The treatment of refunds stays uncertain.",
          "explain": "Query counts cannot specify a business definition."
        }
      ]
    },
    "second": {
      "prompt": "Both tables are needed for existing reports. How should the steward prevent further confusion?",
      "choices": [
        {
          "label": "Delete the gross table immediately.",
          "verdict": "avoid",
          "outcome": "Existing reports may fail.",
          "explain": "Consumers need a dependency review before retirement."
        },
        {
          "label": "Document gross and net definitions with owners and lineage.",
          "verdict": "best",
          "outcome": "Readers can choose the measure they need.",
          "explain": "The two products serve distinct reporting requirements."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a crawler as a publishing authority.** Use it to discover metadata, then validate contract and consumers.
- **Using an overbroad target.** Limit crawler scope and execution permissions to the intended source.
- **Assuming the catalog is global.** Plan metadata and grants per Region.
- **Equating table visibility with data access.** Check service IAM, Lake Formation, S3, and encryption paths.
- **Granting broad direct S3 access to fix a query.** Preserve the table governance model and find the denied layer.
- **Deleting duplicate tables without impact analysis.** Search consumers and establish ownership before cleanup.
:::

:::exam-lens Exam focus
- Explain how Glue databases, tables, crawlers, and partitions fit together.
- Recognize crawler boundaries and the need to review inferred metadata.
- Diagnose the difference between catalog visibility and underlying data access.
- Apply IAM and Lake Formation responsibilities to data discovery and querying.
- Account for regional scope when planning catalogs and grants.
:::

## Summary

- Data Catalog tables form shared technical interfaces to data in underlying stores.
- Crawlers make discovery repeatable, but target scope and schema review remain important.
- Table and partition organization should follow stable source contracts and consumer queries.
- IAM controls AWS service API access, while Lake Formation can govern catalog and data permissions.
- Table visibility does not prove that data access, S3, and encryption permissions are all correct.
- Catalogs and Lake Formation grants have regional scope that must be designed explicitly.
