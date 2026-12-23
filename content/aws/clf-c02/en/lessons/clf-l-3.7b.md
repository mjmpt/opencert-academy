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

:::brief Insurance Data Lake & Telematics Pipeline
The insurance company holds six years of CSV and Parquet claim files in Amazon S3 that business managers cannot query without waiting a week for developers. Meanwhile, 40,000 insured cars stream driving telemetry every few seconds requiring sub-minute safety alerts, and finance needs a monthly regional cost dashboard. Connecting AWS's five-stage analytics chain solves both real-time streaming and serverless SQL reporting cleanly.
:::

## How the AWS analytics chain flows from raw events to dashboards

```oca-walkthrough
{
  "id": "clf-l-3-7b-analytics-flow",
  "mode": "flow",
  "platform": "AWS Serverless Analytics & Streaming Pipeline",
  "title": "From real-time car telemetry and S3 data lakes to SQL queries and Amazon Quick dashboards",
  "caption": "Kinesis & Data Firehose ingest real-time streams into S3, AWS Glue crawls and transforms CSV to Parquet, Amazon Athena runs serverless SQL on S3, and Amazon Quick renders executive dashboards.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "kin", "role": "Real-Time Stream", "label": "Kinesis & Data Firehose" },
    { "id": "s3", "role": "Data Lake", "label": "Amazon S3" },
    { "id": "glue", "role": "Catalog & ETL", "label": "AWS Glue" },
    { "id": "ath", "role": "Serverless SQL", "label": "Amazon Athena" },
    { "id": "qs", "role": "BI Dashboards", "label": "Amazon Quick" }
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
      "label": "4. Share browser BI dashboards (Amazon Quick)",
      "note": "Amazon Quick (formerly Amazon QuickSight) connects directly to Athena, Redshift, or S3 so finance managers browse regional cost maps without writing SQL or accessing raw buckets.",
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
| **Business Intelligence (BI) dashboards** | **Amazon Quick** (formerly Amazon QuickSight) | Serverless browser dashboards and AI-assisted BI analysis |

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
- **Confusing Amazon Quick with a database**: **Amazon Quick** (formerly QuickSight) is a **BI visualization and dashboard service** sitting on top of Athena, Redshift, or S3.
- **Skipping Glue ETL / Parquet conversion**: scanning raw uncompressed CSV files in Athena drives up both latency and per-TB query charges.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.7 Analytics) checkpoints
- Match all seven services cleanly: **Kinesis / Firehose** (real-time streaming), **AWS Glue** (serverless ETL + Data Catalog), **Athena** (serverless SQL on S3, pay per scan), **Redshift** (petabyte columnar data warehouse), **EMR** (managed Spark/Hadoop), **OpenSearch Service** (search & log analytics), and **Amazon Quick** (BI dashboards, formerly QuickSight).
:::
