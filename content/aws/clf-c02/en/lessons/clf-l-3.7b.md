---
id: clf-l-3.7b
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: en
title: "Analytics services on AWS: Kinesis, Glue, Athena, Redshift, EMR and AWS Quick"
summary: "The analytics chain from collecting streaming data to cataloging, querying, warehousing and dashboards, and how to pick between Athena, Redshift, EMR and OpenSearch."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon athena, amazon kinesis, aws glue, amazon quick", "Amazon Quick"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SQL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS documentation)"
    checked: 2026-12-24
    expect: ["ETL"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS documentation)"
    checked: 2026-12-24
    expect: ["real time"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Quick Sight", "business intelligence", "QuickSight APIs"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/athena/get-query-execution.html
    title: "get-query-execution (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["query-execution-id"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Insurance Data Lake & Telematics Pipeline
The insurance company holds six years of CSV and Parquet claim files in Amazon S3 that business managers cannot query without waiting a week for developers. Meanwhile, 40,000 insured cars stream driving telemetry every few seconds requiring sub-minute safety alerts, and finance needs a monthly regional cost dashboard. Connecting AWS's five-stage analytics chain solves both real-time streaming and serverless SQL reporting cleanly.
:::

## How the AWS analytics chain flows from raw events to dashboards

```oca-walkthrough
{
  "id": "clf-l-3-7b-analytics-flow",
  "mode": "flow",
  "platform": "AWS Serverless Analytics & Streaming Pipeline",
  "title": "From real-time car telemetry and S3 data lakes to SQL queries and AWS Quick Sight dashboards",
  "caption": "Kinesis & Data Firehose ingest real-time streams into S3, AWS Glue crawls and transforms CSV to Parquet, Amazon Athena runs serverless SQL on S3, and AWS Quick Sight renders executive dashboards.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "kin", "role": "Real-Time Stream", "label": "Kinesis & Data Firehose" },
    { "id": "s3", "role": "Data Lake", "label": "Amazon S3" },
    { "id": "glue", "role": "Catalog & ETL", "label": "AWS Glue" },
    { "id": "ath", "role": "Serverless SQL", "label": "Amazon Athena" },
    { "id": "qs", "role": "BI Dashboards", "label": "AWS Quick Sight" }
  ],
  "edges": [
    { "from": "kin", "to": "s3", "label": "deliver stream" },
    { "from": "s3", "to": "glue", "label": "crawl & convert Parquet" },
    { "from": "glue", "to": "ath", "label": "Data Catalog tables" },
    { "from": "ath", "to": "qs", "label": "visual reports" }
  ],
  "steps": [
    {
      "label": "1. Collect and react to real-time streams (Kinesis + Data Firehose)",
      "note": "Amazon Kinesis Data Streams ingests live readings from 40,000 cars so Lambda flags harsh braking within seconds, while Amazon Data Firehose delivers raw streams continuously into Amazon S3.",
      "activeNodes": ["kin", "s3"],
      "activeEdge": "kin->s3",
      "states": { "kin": "Sub-minute alerts", "s3": "Raw lake stored" },
      "badge": "Use Kinesis when data must be processed in real time as it arrives"
    },
    {
      "label": "2. Discover schemas and convert to Parquet (AWS Glue)",
      "note": "Serverless AWS Glue Crawlers infer schemas into the Glue Data Catalog, and nightly Glue ETL jobs convert bulky CSV files into compressed, partitioned Parquet files.",
      "activeNodes": ["s3", "glue"],
      "activeEdge": "s3->glue",
      "states": { "glue": "CSV -> Partitioned Parquet" },
      "badge": "Parquet + partitioning dramatically cuts downstream SQL scan cost"
    },
    {
      "label": "3. Run pay-per-query SQL directly on S3 (Amazon Athena)",
      "note": "Amazon Athena runs standard SQL straight against S3 using the Glue Data Catalog with zero servers to manage or data to load, charging strictly per TB scanned.",
      "activeNodes": ["glue", "ath"],
      "activeEdge": "glue->ath",
      "states": { "ath": "Pay-per-query SQL" },
      "badge": "Move to Amazon Redshift when heavy concurrent BI warehousing justifies clusters"
    },
    {
      "label": "4. Share browser BI dashboards (AWS Quick Sight)",
      "note": "AWS Quick Sight connects directly to Athena, Redshift, or S3 so finance managers browse regional cost maps without writing SQL or accessing raw buckets.",
      "activeNodes": ["ath", "qs"],
      "activeEdge": "ath->qs",
      "states": { "qs": "Finance dashboard live" },
      "badge": "Visualize answers without moving raw data into spreadsheets"
    }
  ]
}
```

## Choosing between AWS analytics and query services

| Analytics requirement | AWS Service | Key exam differentiator |
|---|---|---|
| **Real-time streaming ingestion & processing** | **Amazon Kinesis Data Streams** / **Amazon Data Firehose** | Sub-second streaming alerts (Kinesis) and managed stream delivery to S3/Redshift/OpenSearch (Firehose) |
| **Serverless ETL & metadata Data Catalog** | **AWS Glue** | Crawlers infer schemas into the **Data Catalog**; serverless **ETL** transforms CSV -> Parquet |
| **Ad-hoc serverless SQL directly on S3** | **Amazon Athena** | Zero servers, zero data loading; **pay per query (data scanned)** |
| **Petabyte-scale columnar Data Warehouse** | **Amazon Redshift** (and Redshift Serverless) | High-concurrency complex analytical SQL reports across large structured datasets |
| **Managed Apache Spark / Hadoop big data** | **Amazon EMR** | Open-source big-data processing frameworks (Spark, Hadoop, Hive) |
| **Full-text search & application log analytics** | **Amazon OpenSearch Service** | Search engines and interactive operational log dashboards |
| **Business Intelligence (BI) dashboards** | **AWS Quick Sight** | Serverless browser dashboards and AI-assisted BI analysis |

```sql
-- Serverless Amazon Athena query reading only the 2026 Parquet partition in S3
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

:::predict Predict before checking: an analyst needs to run ten ad-hoc SQL queries per week against Parquet files already sitting in Amazon S3 with zero servers to manage, while another team runs heavy, concurrent daily BI reports across 50 TB of structured warehouse tables. Match each team to the right AWS service.
**1. Amazon Athena** for occasional serverless pay-per-query SQL directly on S3. **2. Amazon Redshift** for heavy, high-concurrency structured data warehousing.
:::

:::warning Common analytics exam traps
- **Using Amazon Athena for real-time sub-second telemetry alerts**: Athena queries stored S3 objects; use **Amazon Kinesis Data Streams** for real-time streaming events.
- **Confusing Amazon Quick with a database**: **AWS Quick Sight** is a **BI visualization and dashboard service** sitting on top of Athena, Redshift, or S3.
- **Skipping Glue ETL / Parquet conversion**: scanning raw uncompressed CSV files in Athena drives up both latency and per-TB query charges.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.7 Analytics) checkpoints
- Match all seven services cleanly: **Kinesis / Firehose** (real-time streaming), **AWS Glue** (serverless ETL + Data Catalog), **Athena** (serverless SQL on S3, pay per scan), **Redshift** (petabyte columnar data warehouse), **EMR** (managed Spark/Hadoop), **OpenSearch Service** (search & log analytics), and **AWS Quick Sight** (BI dashboards within AWS Quick).
:::


## Inspect an Athena execution without launching a query

A finance analyst reports that a monthly Athena report scanned 18 GiB instead of the expected 2 GiB. The operator should inspect the completed query’s execution metadata before changing a table or rerunning SQL. The query execution ID is a fictional example from a training record. `get-query-execution` reads that saved execution; it does not submit or execute another query, read the query result rows, or alter the table. The account, Region, workgroup permissions, and query ID still matter because the API only returns an execution visible to the caller.

```bash
# Read metadata for an existing, completed training query. This does not execute SQL.
aws athena get-query-execution \
  --region us-east-1 \
  --query-execution-id 11111111-2222-3333-4444-555555555555 \
  --query 'QueryExecution.{State:Status.State,ScannedBytes:Statistics.DataScannedInBytes,OutputLocation:ResultConfiguration.OutputLocation,WorkGroup:WorkGroup}' \
  --output json
```

A training fixture might return `SUCCEEDED`, `19327352832` scanned bytes (18 GiB), and an output path under a fictional `s3://training-results/` prefix. The operator compares bytes scanned, not only elapsed time, with the ticket’s expected partition and date range. If the result is 2 GiB and the query completed successfully, record the scan result and investigate whether the unexpected bill used another query or workgroup. If the saved query shows 18 GiB, check table partitions, filters, and file formats before approving another run. This command is a read of execution metadata. It neither charges Athena for scanning the table again nor proves that the underlying query was inexpensive when it originally ran. Athena charges for executed queries according to the applicable pricing and workgroup configuration; this lesson does not run one.

## Keep the analytics chain responsibilities distinct

Kinesis Data Streams accepts streaming records that an application can process as they arrive. Amazon Data Firehose is a managed delivery path that can buffer and deliver streaming data to supported destinations. They are complementary options, not interchangeable names for one operation. For the insurance telemetry case, use a stream-processing path when the requirement is a rapid application reaction, and a delivery service when the primary requirement is managed delivery into a destination such as an S3 data lake. A nightly Athena query over landed objects is not a sub-second event response.

AWS Glue provides data integration and catalog capabilities. A crawler can infer a schema and update catalog metadata, while an ETL job can transform data. A crawler does not automatically repair malformed source records or guarantee that a partition layout is efficient. Athena runs SQL against supported data sources, commonly data in S3, and bills for query execution according to scanned data and pricing rules. Redshift is a data warehouse for repeat analytical workloads and concurrency needs. EMR runs managed big-data frameworks such as Spark. OpenSearch Service supports search and operational analytics patterns. The data owner should record which system is the source of truth, where query results are written, and who can read them.

The business intelligence service is **AWS Quick Sight**, which is a feature of the broader **AWS Quick** platform. AWS Quick is the umbrella product for capabilities that now extend beyond dashboarding. Quick Sight remains the analytics and visualization feature: it connects to data, supports analyses and dashboards, and retains the established `quicksight` namespace in existing APIs and integrations. A ticket asking for a regional finance dashboard maps to AWS Quick Sight. A ticket asking for the broader AWS Quick platform should not be answered with “just a dashboard service.”

A safe acceptance check for the dashboard pilot is to verify that the report shows the agreed account, month, currency, and cost dimension, and that its refresh or data source matches the intended Athena or warehouse dataset. A failed check is a dashboard that loads successfully but groups all regions together or uses a stale date range. The visual can be correct while its input data is wrong. Retain the report name, filter settings, source, and refresh timestamp so finance can reproduce the result.

:::predict A monthly dashboard is slow, and the engineer is asked to prove whether a prior Athena query completed and how much source data it scanned. Which command is a read-only check, and what would actually incur query-scan charges?
Use `aws athena get-query-execution` with the known execution ID to inspect saved state and scan statistics. It does not execute SQL. Submitting or rerunning a query is the operation that processes data and can incur Athena query charges. If the metadata shows a large scan, investigate partitions and filters before rerunning.
:::

:::warning Do not mistake metadata inspection for a query test
A successful `get-query-execution` call proves the caller can inspect that execution record. It does not rerun SQL, validate the table’s current contents, or prove that a new report will scan the same number of bytes. Record the workgroup and execution ID and inspect the saved state before choosing a separate test query.
:::

:::exam-lens Analytics recognition for objective clf-3.7
Kinesis Data Streams supports real-time stream ingestion and processing. Data Firehose delivers streaming records to supported destinations. Glue catalogs and transforms. Athena is serverless SQL commonly used on data in S3. Redshift is a data warehouse, EMR runs big-data frameworks, and OpenSearch supports search and operational analytics. AWS Quick is the broad platform, while AWS Quick Sight is its BI and dashboard feature. A metadata read with Athena `GetQueryExecution` inspects an existing execution and does not run SQL.
:::
