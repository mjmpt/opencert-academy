---
id: clf-l-3.7b
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: en
title: "Analytics services on AWS: Kinesis, Glue, Athena, Redshift, EMR and Amazon Quick"
summary: "The analytics chain from collecting streaming data to cataloging, querying, warehousing and dashboards, and how to pick between Athena, Redshift, EMR and OpenSearch."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-11-24
    expect: ["amazon athena, amazon kinesis, aws glue, amazon quick"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena? (AWS documentation)"
    checked: 2026-11-24
    expect: ["SQL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS documentation)"
    checked: 2026-11-24
    expect: ["ETL"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS documentation)"
    checked: 2026-11-24
    expect: ["real time"]
  - url: https://docs.aws.amazon.com/quicksight/latest/user/welcome.html
    title: "What is Amazon Quick? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Amazon Quick"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The same insurance company has years of claims data stored as CSV and Parquet files in Amazon S3. Nobody outside the development team can query it, so managers wait a week for each report. The telematics team also collects driving data from devices in 40,000 insured cars, about one reading per car every few seconds, and wants to spot dangerous driving within a minute. The finance team wants a monthly dashboard of claims cost by region. The analytics lead gets a ticket: "Make the S3 data queryable with SQL, handle the car data in real time, and give finance a dashboard, without buying a data center."

## What you need to know

### The analytics chain

Most analytics designs follow the same steps. Each AWS service covers one or two of them.

| Step | Question | Services |
|---|---|---|
| **Collect** | How does data arrive, in batches or as a stream? | Amazon Kinesis, Amazon Data Firehose, AWS DataSync |
| **Store** | Where does it live? | Amazon S3 (data lake), Amazon Redshift |
| **Catalog and transform** | What is in the data, and how do we clean it? | AWS Glue |
| **Query and process** | How do we ask questions of it? | Amazon Athena, Amazon Redshift, Amazon EMR, Amazon OpenSearch Service |
| **Visualize** | How do people see the answers? | Amazon Quick |

### Amazon Kinesis

**Amazon Kinesis Data Streams** collects and processes large streams of data records in real time. Producers, such as the car devices, write records to a stream. Consumers, such as a Lambda function or an analytics application, read and act on them within seconds. **Amazon Data Firehose** (formerly Kinesis Data Firehose) loads streaming data into destinations such as S3, Redshift or OpenSearch with little setup. Use Kinesis when data must be handled as it arrives, not hours later.

### AWS Glue

**AWS Glue** is a serverless data integration service. Its parts:

- **Crawlers** scan data in S3 and other stores and infer the schema.
- The **AWS Glue Data Catalog** stores table definitions so other services, such as Athena and Redshift, know what the files contain.
- **ETL jobs** extract, transform and load data, for example converting CSV to Parquet or joining two sources.

Glue is often the first step that makes a data lake usable.

### Amazon Athena

**Amazon Athena** is a serverless, interactive query service that runs standard SQL directly on data in Amazon S3. There is nothing to load and no servers to manage. You pay for the data each query scans, so compressed columnar formats such as Parquet and partitioned data lower the cost. Athena fits ad hoc questions on a data lake.

### Amazon Redshift

**Amazon Redshift** is a managed, petabyte-scale data warehouse. It stores data in a columnar format optimized for complex analytical queries across large data sets, and many users can run reports at once. **Redshift Serverless** removes the need to size clusters. Choose Redshift for frequent, complex reporting on structured data where performance matters.

### Amazon EMR and Amazon OpenSearch Service

- **Amazon EMR** runs big data frameworks such as Apache Spark and Apache Hadoop as a managed service, for large-scale processing and machine learning preparation.
- **Amazon OpenSearch Service** provides search and log analytics, often used for application logs and full-text search.

### Amazon Quick

**Amazon Quick** (formerly Amazon QuickSight) provides business intelligence dashboards and AI-powered analysis. Users connect to sources such as Athena, Redshift or S3, build visuals and share dashboards in the browser. It is how finance sees the claims cost without writing SQL.

### Choosing a query service

| Need | Choose | Why |
|---|---|---|
| Occasional SQL on files in S3 | Athena | Serverless, pay per query, no loading |
| Frequent complex reports on large structured data | Redshift | Data warehouse built for analytical performance |
| Custom Spark or Hadoop processing | EMR | Managed open-source frameworks |
| Search and log analytics | OpenSearch Service | Full-text search and log dashboards |
| React to data within seconds | Kinesis Data Streams | Real-time streaming |

## How it works in practice

The analytics lead draws the design.

```text
Batch path (claims files)
  S3 bucket claims-lake/raw/        CSV and Parquet, 6 years
  Glue crawler                      creates tables in the Data Catalog
  Glue ETL job (nightly)            CSV to Parquet, partitioned by year/month
  Athena                            SQL for analysts and managers
  Amazon Quick                      finance dashboard, refreshed daily

Streaming path (car telematics)
  Devices                           write readings to Kinesis Data Streams
  Lambda consumer                   flags harsh braking within seconds
  Amazon Data Firehose              delivers all readings to S3 for history
```

### First query in Athena

After the crawler runs, the table `claims` appears in the Data Catalog. An analyst opens the Athena console and runs:

```text
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

Athena reads only the 2026 partition, so the query scans a small part of the data and costs little. Managers now get answers the same day.

### Why not Redshift on day one

Redshift would serve heavy, daily reporting by many users well. Today the company runs a few dozen queries a day, so Athena's pay-per-query model is cheaper and needs no capacity planning. The lead writes down a trigger to revisit: if query volume or complexity grows enough that performance suffers, load the curated data into Redshift Serverless.

### The finance dashboard

In Amazon Quick, the finance analyst connects to Athena as a data source, picks the curated claims table and builds a map of cost by region and a monthly trend line. The dashboard is shared with finance managers, who see it in the browser without access to the raw data.

## Common pitfalls

- **Using Redshift for a few ad hoc queries on S3 files.** Athena is simpler and cheaper for that.
- **Using Athena for real-time alerts.** Athena queries stored data; Kinesis handles streams as they arrive.
- **Forgetting the Data Catalog.** Athena needs table definitions, which Glue crawlers create.
- **Scanning raw CSV every time.** Convert to Parquet and partition to cut query cost and time.
- **Confusing Amazon Quick with a database.** It visualizes data from sources; it does not replace the warehouse.

## Exam focus

- Match a need to Kinesis, Glue, Athena, Redshift, EMR, OpenSearch Service or Amazon Quick.
- Know that Athena runs SQL directly on S3 data and charges per query.
- Recognize Glue as the serverless ETL and data catalog service.
- Tell real-time streaming (Kinesis) from batch analytics (Athena, Redshift).
- Identify Amazon Quick, formerly QuickSight, as the business intelligence and dashboard service.

## Summary

- Analytics on AWS follows collect, store, catalog, query and visualize.
- Kinesis collects and processes streaming data in real time; Firehose delivers streams to storage.
- Glue crawls, catalogs and transforms data; Athena queries S3 with SQL without loading.
- Redshift is the data warehouse for heavy analytical reporting; EMR runs Spark and Hadoop.
- Amazon Quick turns query results into shared dashboards.
