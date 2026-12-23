---
id: saa-l-3.5b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: en
title: "Data lakes, transformation and analytics: S3, Glue, Lake Formation, Athena, EMR and AWS Quick Sight"
summary: "Transform a test data set in Athena, compare query results and verify what different analytics users can read."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
    title: "What is AWS Lake Formation?"
    checked: 2026-12-23
    expect: ["fine-grained access", "data catalog"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena?"
    checked: 2026-12-23
    expect: ["standard sql", "amazon s3"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html
    title: "Examples of Athena CTAS queries"
    checked: 2026-12-23
    expect: ["parquet", "write_compression"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-considerations-limitations.html
    title: "Considerations and limitations for Athena CTAS queries"
    checked: 2026-12-23
    expect: ["external_location", "workgroup"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
    title: "Data discovery and cataloging in AWS Glue"
    checked: 2026-12-23
    expect: ["data catalog", "metadata"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick?"
    checked: 2026-12-23
    expect: ["aws quick sight", "business intelligence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Marketing needs sales totals without customer email addresses
A retailer lands store and web transactions in S3. Analysts scan a year of CSV files to produce a daily dashboard. Marketing needs totals by store. Finance needs transaction details for reconciliation. The change ticket asks the team to reduce scanned data, preserve the original imports and prove that marketing cannot read unnecessary customer details from the shared data paths.
:::

## Define the retained input and the analytical output

Use a raw S3 location for files as received. Add a curated location for standardized records and a separate consumption layer for aggregates or restricted views. The raw copy lets the team reprocess data after a schema issue or failed transformation. Restrict its use to the appropriate people and jobs. Register the source schema, location and partitions in the AWS Glue Data Catalog. A crawler can infer definitions, but the team should test schema changes against expected types. For example, an identifier containing leading zeros can be accidentally inferred as numeric. Verify that representative values survive a conversion.

A columnar format such as Parquet groups values by column. Queries using a subset of columns can read less data than row-oriented CSV, depending on the format and storage layout. Partitioning by the day can let a query skip data for other days if the query filters on the partition key. Someone asking for the entire year still needs to read a larger footprint. Avoid creating a separate file for every transaction. Large numbers of very small objects can add planning and file access overhead. Measure performance with realistic file sizes and common query predicates.

| Analytics job | AWS option | Check |
|---|---|---|
| Catalog S3 files and create repeatable transformations | AWS Glue Data Catalog and AWS Glue jobs | Schema, partition registration, job results and output validation |
| Run occasional SQL directly against S3 data | Amazon Athena | Scanned bytes, partition filters, workgroup and query results |
| Run repeated concurrent analytical reporting | Amazon Redshift or Redshift Serverless | Query performance, workload concurrency and cost for the chosen configuration |
| Apply a customized Spark or Hive transformation | Amazon EMR or EMR Serverless | Supported runtime, resource usage and output correctness |
| Control access to cataloged lake data | AWS Lake Formation where supported | Access for each identity, columns, rows and the underlying S3 locations |
| Present an analytics dashboard | AWS Quick Sight | Dataset permissions, viewer access and refresh timing |

## Adapt the vendor's Athena CTAS format example

The Athena guide's [CTAS format and compression example](https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html) writes a derived table as Parquet with Snappy compression. This adaptation selects one day from a hypothetical raw sales table and projects a subset of data for a training export. The source schema uses `sale_day` as a string partition column and `gross_amount` as a decimal. The training database `curated` and raw table `raw.sales_csv` must exist before running the query. Use an Athena workgroup and test identity with appropriate permissions in a real sandbox. The command creates a new catalog table and writes derived data to S3.

```sql
CREATE TABLE curated.sales_day_training
WITH (
  format = 'PARQUET',
  write_compression = 'SNAPPY'
) AS
SELECT order_id, store_id, gross_amount, sale_day
FROM raw.sales_csv
WHERE sale_day = '2026-12-22';
```

The example leaves out `external_location` to fit a workgroup with an enforced query result location. Athena derives the location of the new table from the configured query results location. When the workgroup allows a caller-specified CTAS destination, use an empty prefix. Athena will not overwrite data at an existing nonempty `external_location`. A failed operation can leave files behind, so review the destination or start a retry with a dedicated table and clean path. Keep output separate from raw files and ensure the result location itself follows the team's access and retention rules.

Compare counts and gross totals using the same filter. Use a known input fixture with an order that has a zero amount and a corrected transaction. Verify decimal values exactly in the comparison. The following SELECT statements are read-only and can be adapted after CTAS succeeds.

```sql
SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM raw.sales_csv WHERE sale_day = '2026-12-22';

SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM curated.sales_day_training;
```

Record Athena's scanned bytes and elapsed time for equivalent queries before and after the conversion. Do not compare a full-year raw scan with a single-day curated query as the only evidence for a format improvement. First compare equivalent data filters and projected columns, then measure the additional effect of partition elimination. A dashboard could read pre-aggregated sales totals, which changes both the query work and the freshness of the reported data. Record when the aggregate refreshes and what happens if an input arrives after the processing cutoff.

Suppose a training fixture has two transactions for store S-05 that total 125.00, a third that was corrected to 0.00 and one transaction for store S-09. A total across both stores can look right even when one transaction is in the wrong store. Compare counts and decimal sums grouped by store, check one known order ID and inspect the schema change record. If one file is missing from the source, record that discrepancy separately from a transformation error. This gives the analyst a reproducible way to decide whether to publish a report or wait for the missing data.

## Apply access controls where the data can be read

Lake Formation can apply fine-grained permissions for supported services and access paths using Glue Data Catalog metadata. Register sources as required and grant only the needed table, column or data filter access. Check hybrid access mode if the team is transitioning an existing IAM-based setup. Permissions on the raw S3 location and the Athena query result bucket still need review because a user may otherwise read files outside the intended governed query path.

For the finance and marketing check, use distinct test identities with the roles the teams actually have. The finance identity can query the transaction data it requires. The marketing identity can query the curated totals and should receive a denied result when it attempts an operation outside its approved access. Verify that a denied raw query has no newly written output accessible to the test identity. Use synthetic customer records and keep protected columns out of the training export. Document what the test identity can query at the semantic layer and what S3 prefixes it can access directly.

AWS Quick Sight is the business intelligence capability of AWS Quick. Earlier material uses the name Amazon QuickSight. For a dashboard, set the dataset and viewer permissions and verify the access controls supported by the chosen sharing and data configuration. Check rows shown to an authorized finance viewer and to a marketing viewer, and confirm the dashboard's sources follow the same data boundaries. When using an imported dataset, measure refresh delay separately from the query performance of the source.

Keep the analyst's intended read operation in the acceptance record. For example, finance may confirm one order ID and compare the gross daily total, while marketing compares sales counts by store. Capture the dashboard refresh time next to the Athena execution time. Consumers can then tie the number to a specific approved data snapshot.

:::exam-lens Match the service to its role in the lake
Use Glue to catalog and transform data, Athena for SQL over supported data sources, and Redshift when the analytics workload warrants a warehouse. Lake Formation can apply permissions for the supported cataloged data paths. Compare both query cost and access results before considering the data-lake change complete.
:::
