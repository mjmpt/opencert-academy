---
id: saa-l-3.5b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: en
title: "Data lakes, transformation and analytics: S3, Glue, Lake Formation, Athena, EMR and QuickSight"
summary: "Build and secure a data lake, transform data between formats, and choose the query and visualization services."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
    title: "What is AWS Lake Formation?"
    checked: 2026-11-23
    expect: ["data lake"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena?"
    checked: 2026-11-23
    expect: ["athena", "sql"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue?"
    checked: 2026-11-23
    expect: ["etl", "data catalog"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-11-23
    expect: ["data warehouse"]
  - url: https://docs.aws.amazon.com/emr/latest/ManagementGuide/emr-what-is-emr.html
    title: "What is Amazon EMR?"
    checked: 2026-11-23
    expect: ["emr"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A retail chain wants one place for sales data from stores, the website and its CRM. Today analysts copy CSV exports to their laptops. Queries over a year of CSV in S3 take minutes and cost a lot. The compliance team wants the finance data visible only to the finance group, and marketing must not see customer emails. You need to design a data lake with transformation, query and visualization layers.

## What you need to know

### Data lake building blocks

A **data lake** stores raw and processed data in its native form at any scale, usually in Amazon S3, and uses separate services for cataloging, transformation, governance, querying and visualization. Typical zones: raw (landing), cleaned or curated (conformed formats), and consumption (aggregates for reporting). S3 gives durability, low cost, storage classes and event notifications. Partition data by columns such as date, for example `s3://lake/sales/year=2026/month=11/`, so queries scan only what they need.

### Data formats

The format changes cost and speed. **CSV** and **JSON** are row oriented, readable and slow to scan. **Apache Parquet** and **ORC** are **columnar**, compressed formats that let a query read only the needed columns, which cuts scanned bytes and cost. Converting CSV to Parquet with compression and partitioning is the standard optimization. Avro suits row-based streaming and schema evolution. Table formats such as Apache Iceberg add ACID transactions, schema evolution and time travel over S3.

### AWS Glue

Glue is a serverless data integration service. Components:

- **Glue Data Catalog**: a central metadata repository (databases, tables, schemas, partitions) used by Athena, Redshift Spectrum, EMR and Lake Formation.
- **Crawlers**: scan data in S3 or databases, infer schemas and create or update catalog tables.
- **ETL jobs**: Spark (Python or Scala) or Python shell jobs that extract, transform and load. Glue Studio and Glue DataBrew offer visual and no-code preparation. Job bookmarks track processed data so a job only reads new data.
- **Workflows and triggers**, and **Glue Data Quality** rules.

Use Glue for serverless ETL and cataloging. Use EMR for more control of Spark, Hive and Presto frameworks and custom clusters.

### Amazon Athena

Athena runs standard SQL directly on data in S3 with no servers, using the Glue Data Catalog. You pay per data scanned, so Parquet, compression and partitions reduce cost dramatically. It supports federated queries to other sources, workgroups for cost control and CTAS (create table as select) to convert formats. Choose Athena for ad hoc and occasional queries over a lake.

### Amazon Redshift

Redshift is a columnar, massively parallel data warehouse for fast complex SQL and many concurrent users, with Redshift Serverless, **Spectrum** to query S3 data and materialized views. Choose it for repeated, performance-critical analytics and BI. Athena suits ad hoc and infrequent queries, Redshift suits heavy, frequent, high-concurrency reporting.

### AWS Lake Formation

Lake Formation builds and secures data lakes. It registers S3 locations, and gives **fine-grained permissions** (database, table, column, row and cell level) through a central grant model rather than writing S3 and IAM policies per team. It supports tag-based access control and cross-account sharing, and it enforces permissions for Athena, Redshift Spectrum, EMR and Glue. Data filters hide sensitive columns, such as customer email, from marketing.

### Amazon EMR

EMR runs Spark, Hive, Presto and others at scale on clusters or serverless. Choose it for large custom processing, machine learning preparation and when you must tune the framework. Transient clusters save cost.

### Visualization: Amazon Quick Suite and QuickSight

Amazon Quick (the exam guide name; its business intelligence capability grew out of Amazon QuickSight) provides dashboards, embedded analytics and natural language queries, with data from Athena, Redshift, S3, RDS and others. **SPICE** is the in-memory engine for fast dashboards. Row-level security restricts what each viewer sees. Check the current name and features in the documentation when preparing.

### Choosing

| Need | Service |
|---|---|
| Catalog and serverless ETL | Glue |
| Ad hoc SQL on S3 | Athena |
| Heavy repeated BI queries, joins, many users | Redshift |
| Large custom Spark, Hive, Presto | EMR |
| Central permissions on a data lake | Lake Formation |
| Dashboards and reports | Quick (QuickSight) |
| Search and log analytics | OpenSearch Service |

## How it works in practice

Design for the retail chain:

1. Land raw CSV in `s3://retail-lake/raw/sales/` through Firehose, DMS and DataSync, with SSE-KMS encryption and Block Public Access.
2. Run a Glue crawler to register the raw table, then a Glue ETL job that converts CSV to partitioned Parquet in `curated/sales/`.
3. Register the S3 location in Lake Formation. Grant the finance group access to the finance tables, and give marketing a data filter that excludes the `email` column.
4. Analysts query with Athena through a workgroup with a per-query scan limit. Executive dashboards connect to Athena or Redshift Spectrum through Quick.
5. Use S3 lifecycle rules to move raw data to cheaper classes after 90 days.

CTAS to convert format with Athena:

```sql
CREATE TABLE curated.sales
WITH (format = 'PARQUET', external_location = 's3://retail-lake/curated/sales/',
      partitioned_by = ARRAY['year','month'], write_compression = 'SNAPPY') AS
SELECT order_id, store_id, amount, email, year, month
FROM raw.sales_csv;
```

Cost check: a query over 1 TB of CSV scans 1 TB. After converting to Parquet and selecting three of twenty columns for one month of twelve, it may scan well under 1 percent of that.

```bash
aws lakeformation grant-permissions --principal DataLakePrincipalIdentifier=arn:aws:iam::111122223333:role/finance \
  --permissions SELECT --resource '{"Table":{"DatabaseName":"curated","Name":"sales"}}'
```

## Common pitfalls

- **Leaving data in CSV.** Convert to compressed, partitioned Parquet.
- **Over-partitioning.** Millions of tiny partitions slow queries. Partition by columns that queries filter on.
- **Managing access with a bucket policy per team.** Use Lake Formation for column and row control.
- **Running a crawler on a huge bucket on every query.** Schedule it and use partition projection where suitable.
- **Using Redshift for rare queries.** Athena costs nothing when idle.
- **Forgetting to secure the lake.** Encrypt, block public access, log access and apply least privilege.

## Exam focus

- Build a data lake with S3, Glue Data Catalog, Lake Formation and Athena.
- Transform data between formats, such as CSV to Parquet, with Glue or Athena CTAS.
- Choose Athena, Redshift, EMR or Glue for the job.
- Secure the lake with column and row level permissions.
- Choose a visualization approach and secure it with row-level security.

## Summary

- A data lake keeps raw and curated data in S3 with separate services for each task.
- Columnar compressed formats and partitions cut query cost and time.
- Glue catalogs and transforms. Athena queries S3 serverlessly. Redshift serves heavy BI.
- Lake Formation centralizes fine-grained permissions.
- EMR serves large custom processing.
- Quick (QuickSight) provides dashboards, with row-level security for viewers.
