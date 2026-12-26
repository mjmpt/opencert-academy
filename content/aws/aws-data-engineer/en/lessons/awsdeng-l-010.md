---
id: awsdeng-l-010
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-store-2
lang: en
title: Catalog data with AWS Glue metadata
summary: Use the AWS Glue Data Catalog and crawlers to discover and govern metadata.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/components-overview.html
  title: AWS Glue components
  checked: '2026-12-13'
  expect:
  - persistent technical metadata store
  - Each AWS account has one AWS Glue Data Catalog per AWS Region
- url: https://docs.aws.amazon.com/glue/latest/dg/define-crawler.html
  title: Configuring a crawler
  checked: '2026-12-13'
  expect:
  - identifies metadata
  - creates table definitions in the AWS Glue Data Catalog
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/granting-catalog-permissions.html
  title: Granting permissions on Data Catalog resources
  checked: '2026-12-13'
  expect:
  - grant Data permissions to principals
  - columns or rows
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
A media company has video event logs in Amazon S3, relational extracts from a licensing system, and a new dataset from a partner. Analysts cannot agree on table names, field meanings, or which files represent the approved production feed. The data platform lead asks you to provide a searchable metadata layer and a controlled way to discover schema without treating discovery as data validation.
:::

## What you need to know

### Metadata and the Data Catalog

Data has both content and description. Metadata describes where data is stored, how it is structured, what its columns mean, and how a consumer can find it. AWS Glue Data Catalog is a persistent metadata repository. Its tables describe data in underlying sources, including structured or semi-structured data. A catalog table is not itself a copy of the object data. It is a definition that query and transformation services can use to interpret that data.

In each AWS account, the Data Catalog is regional. Catalog tables are organized into databases. A database is a logical grouping, often aligned to a team, subject, or environment. A table records information such as its location, columns, and format. Consumers such as Athena, AWS Glue jobs, and Redshift Spectrum can use catalog metadata to find and interpret data. Because the catalog is regional, a deployment that uses multiple Regions must account for where metadata is created and how a consumer in another Region obtains its metadata.

### Crawlers and schema discovery

An AWS Glue crawler connects to configured data sources, classifies data, infers metadata, and creates or updates table definitions in the Data Catalog. This reduces manual schema entry for supported formats and can help discover partition structure. A crawler is useful when a team receives new files regularly and wants metadata discovery to be repeatable.

Crawler output depends on its targets, role permissions, classifiers, and schema-change behavior. A broad target can sweep in temporary exports or unrelated prefixes. Similar files with incompatible schemas can lead to confusing tables or partition groupings. Set a narrow include path, review the target role, and decide how schema changes should be handled. Inspect crawler output before exposing it as a stable interface.

Schema inference is not quality assurance. A crawler seeing a numeric field in every sampled file does not establish that later records cannot contain null or malformed values. It cannot determine whether a currency amount is in cents or dollars. Pair discovery with validation rules in the processing pipeline and document semantic definitions separately. Keep the raw data available so a corrected schema or transformation can be replayed.

### Catalog organization and permissions

A catalog is a shared service boundary, but teams still need ownership conventions. Separate databases by subject, environment, or producer when that supports clear permissions and lifecycle. Avoid creating a new database for every individual file. Too many tiny namespaces make discovery harder. A stable table name and clear versioning policy help downstream jobs depend on a supported interface instead of a transient crawler result.

AWS Glue Data Catalog metadata can be used with IAM and AWS Lake Formation. IAM controls access to AWS APIs and resources. Lake Formation permissions govern access to catalog resources and can be more granular, including table columns or rows when supported by the design. Access to the catalog entry and access to underlying data both matter. A consumer that can describe a table may still need data access, and a grant on metadata should not be assumed to provide every required permission.

Lake Formation permissions are not automatically effective in every legacy configuration. AWS documents IAM-based compatibility behavior and hybrid access considerations. Before changing authorization for an existing data lake, inventory current IAM policies, Glue resource policies, and Lake Formation grants. Test with a representative consumer role. Avoid broad grants as a shortcut when the requirement is a limited table or column set.

| Catalog approach | Useful when | Main review question |
|---|---|---|
| Manually defined tables | Schema and interface change through a controlled release | Who reviews and updates the definition? |
| Crawler-discovered tables | File structure is regular and discovery should repeat | Are targets narrow and schema changes reviewed? |
| Separate databases by domain | Ownership and access boundaries differ by subject | Can users locate related data consistently? |
| Lake Formation grants | Data access needs centralized, fine-grained governance | Do IAM and Lake Formation checks both allow the request? |

## How it works in practice

For the media company, begin by identifying the authoritative prefixes and their owners. The video platform owns playback events under a dedicated S3 prefix. The licensing team owns its export. The partner feed arrives in a separate landing area. Do not point one crawler at the entire bucket simply to make every file appear in a catalog.

Create a database for the approved production domain and define a crawler for the playback prefix. Assign a role that can list and read only the intended source path and write the necessary catalog metadata. Configure the output database and review table prefixes. If the event files use date partitions, verify that the crawler interprets the folder structure as intended. A staging run should confirm that newly arriving dates update the expected table instead of creating one table per date.

After the run, review the table location, columns, types, and partition keys. Compare them with representative source files and the event contract. If a column is inferred as a string because one malformed record contains text, do not silently accept the result as the new production contract. Determine whether the record is invalid, the source schema changed, or the classifier needs adjustment. Record the decision and add an automated data-quality check where appropriate.

Next, make the asset discoverable to analysts. Add a useful description, owner contact, classification, and refresh expectation through the team's metadata process. Use consistent names and preserve a distinction between staging and curated tables. If a pipeline produces a curated copy, catalog it separately and describe how it differs from raw source data. Consumers should know whether a table contains late events, deduplicated records, or only a retention window.

For access, define the analyst role and the intended table scope. Confirm that its IAM policy permits the relevant service APIs. Then verify Lake Formation grants for the catalog database or table and any data location access required by the design. If using a column filter, test both a permitted query and an excluded column. A query failure can occur at the metadata, service API, or underlying object layer, so inspect the complete authorization path before expanding permissions.

Finally, establish the update process. A crawler can run on a schedule or as part of a workflow, but a successful run does not mean every inferred change is safe. Route schema changes to an owner. Alert on crawler failures and unexpected table-count changes. Keep the previous interface stable when downstream consumers depend on it. If the source format changes, publish the new contract deliberately and test affected ETL jobs and queries before directing production consumers to it.


:::predict The crawler finds a new video prefix, but an analyst's query returns null for the duration field. Is discovery enough to accept the new partition?
Compare the physical record, inferred column type and expected unit for that partition. Query a known event and reconcile its duration with the source before opening the partition to reports.
:::

```oca-lab
{
  "id": "awsdeng-010-review",
  "type": "branch",
  "title": "Check a catalog entry",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The source changed duration from an integer to a string with a unit. What needs review?",
      "choices": [
        {
          "label": "Run the same query more often.",
          "verdict": "avoid",
          "outcome": "The parsed value remains unreliable.",
          "explain": "Query frequency cannot reconcile the types."
        },
        {
          "label": "Compare the producer contract with the catalog type.",
          "verdict": "best",
          "outcome": "The team can identify the incompatible change.",
          "explain": "The stored representation now includes text.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The team normalizes the new files to seconds. What should the acceptance test include?",
      "choices": [
        {
          "label": "Count the new files only.",
          "verdict": "avoid",
          "outcome": "The units remain unverified.",
          "explain": "A file count contains no duration evidence."
        },
        {
          "label": "Check known events from old and new partitions.",
          "verdict": "best",
          "outcome": "The test covers the transition in representation.",
          "explain": "Both periods feed one report."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a catalog table as the data itself.** It describes a source. Confirm the location and access path separately.
- **Assuming inferred schema is a business contract.** Validate types, meaning, null behavior, and units with the producer.
- **Pointing a crawler at an entire bucket.** Scope targets to stable prefixes and review role permissions.
- **Publishing every crawler change automatically.** Add review for unexpected schema or table changes.
- **Granting IAM access and assuming Lake Formation is irrelevant.** Check both authorization layers when Lake Formation governs the resource.
- **Ignoring Region placement.** A Data Catalog is regional, so confirm that consumers use the intended Region.
:::

:::exam-lens Exam focus
- Explain how Glue Data Catalog databases and tables represent metadata for underlying datasets.
- Select crawlers for repeatable schema discovery while recognizing their limits.
- Distinguish metadata discovery from data quality and business definition.
- Identify the role of IAM and Lake Formation in catalog and data access.
- Apply naming, ownership, and schema-change practices to make assets discoverable and dependable.
:::

## Summary

- The Data Catalog stores technical metadata, while the actual records remain in their source stores.
- Databases group catalog tables, and catalog scope is regional.
- Crawlers infer structure and can populate or update table definitions, but they do not prove data quality.
- Narrow crawler targets and review schema changes before downstream use.
- IAM and Lake Formation may both participate in authorization, and metadata visibility is distinct from data access.
- Ownership, descriptions, classification, and refresh expectations make catalog entries useful to other teams.
