---
id: mla2-l-1.1b
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-1.1]
lang: en
title: "Streaming ingestion with Kinesis, Flink, and Kafka and columnar data formats"
summary: "Design real-time ML ingestion pipelines with Amazon Kinesis Data Streams, Amazon Data Firehose, Managed Service for Apache Flink, and Amazon MSK, and choose Parquet, ORC, JSON, or CSV formats."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS)"
    checked: 2026-12-30
    expect: ["Amazon Kinesis Data Streams"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS)"
    checked: 2026-12-30
    expect: ["AWS Glue is a serverless data integration service"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Peak telemetry backlog alert
An industrial IoT predictive maintenance platform ingests sensor readings from 40,000 factory turbines at 10 events per second each. Initially, producers write uncompressed JSON rows directly to Amazon S3 via individual `PutObject` calls, generating billions of tiny files and driving Athena and SageMaker Processing query bills sharply upward. Moving ingestion onto streaming buffers and compact columnar files fixes both consumer lag and downstream query latency.
:::

## Selecting an AWS streaming ingestion engine

Streaming ML pipelines require durable ordered event buffers that decouple high-velocity producers from feature pipelines, real-time anomaly detectors, and data lake writers. On MLA-C02, you compare four primary AWS streaming services: **Amazon Kinesis Data Streams**, **Amazon Data Firehose**, **Amazon Managed Service for Apache Flink**, and **Amazon MSK (Managed Streaming for Apache Kafka)**.

**Amazon Kinesis Data Streams (KDS)** captures ordered records in shards for real-time custom consumers. Each shard supports up to 1 MB/sec or 1,000 records/sec on ingest and 2 MB/sec shared read throughput across standard consumers (or 2 MB/sec dedicated per consumer with **Enhanced Fan-Out** via HTTP/2). Choose **On-Demand** capacity mode when traffic fluctuates unpredictably (scales automatically up to 200 MB/sec ingest by default, and higher via quota increase) and **Provisioned** mode when steady throughput lets you tune exact shard counts. Use KDS when multiple independent consumers (for example, a real-time SageMaker feature writer and a fraud scoring Lambda) must replay records over a 24-hour to 365-day retention window.

**Amazon Data Firehose** is a zero-management delivery stream that buffers incoming events by size (for example, 64 MB to 128 MB) or time interval (60 to 900 seconds) and writes batches directly to Amazon S3, Redshift, OpenSearch Service, or Snowflake. Firehose handles dynamic partitioning by record keys and converts incoming JSON directly into Apache Parquet or ORC using an AWS Glue Data Catalog schema before writing to S3. Firehose has no persistent replay buffer after delivery; choose it when your primary goal is reliable buffered delivery to storage rather than multi-consumer stateful stream processing.

**Amazon Managed Service for Apache Flink** runs stateful stream analytics in SQL, Java, or Python directly over Kinesis Data Streams or Amazon MSK. Unlike stateless Lambda event triggers, Apache Flink maintains sliding and tumbling time windows (such as 5-minute rolling vibration averages or distinct device counts) with RocksDB checkpointing to S3 for exactly-once state recovery.

**Amazon MSK** provides managed Apache Kafka clusters (Provisioned or **MSK Serverless**) for teams already standardized on Kafka producer/consumer APIs, Kafka Connect connectors, or topic compaction patterns, or needing message sizes beyond Kinesis's 1 MB record limit.

| Streaming service | Primary role | Throughput unit and scaling | Retention and replay | Best ML fit |
|---|---|---|---|---|
| **Kinesis Data Streams** | Custom real-time stream buffer | 1 MB/s write per shard; On-Demand or Provisioned | 24 hours to 365 days | Multiple ML consumers and online feature ingestion |
| **Amazon Data Firehose** | Managed buffered delivery to sinks | Auto-scales dynamically; buffer size and interval | No consumer replay after delivery | Landing JSON converted to Parquet in S3 data lakes |
| **Managed Service for Apache Flink** | Stateful windowed stream processing | Kinesis Processing Units (KPUs) with autoscaling | Checkpointed operator state in S3 | Real-time rolling aggregations and session features |
| **Amazon MSK** | Managed Apache Kafka broker cluster | Broker storage/network or MSK Serverless | Configurable time or log compaction | Existing Kafka tooling, large messages, multi-AZ topics |

:::exam-lens Kinesis Data Streams vs Data Firehose
Exam questions frequently contrast **Kinesis Data Streams** and **Data Firehose**. Choose **Data Firehose** when you simply need buffered, partitioned Parquet files delivered to S3 with zero shard management and tolerance for 60-second delivery latency. Choose **Kinesis Data Streams** (often paired with Enhanced Fan-Out or Managed Flink) when multiple real-time ML consumers need sub-second reads, custom stateful processing, or replayability.
:::

## Choosing Parquet, ORC, JSON, and CSV formats

Once events land in Amazon S3, storage layout and file serialization govern both ETL cost and training speed. Row-oriented text formats (**CSV** and **JSON**) are human-readable and simple for lightweight API payloads, whereas columnar binary formats (**Apache Parquet** and **Apache ORC**) store values for each column contiguously with built-in min/max statistics, dictionary encoding, and block compression (Snappy, Zstd, or Gzip).

For analytical feature extraction with Amazon Athena, Amazon Redshift Spectrum, AWS Glue, and Amazon EMR, **Parquet** and **ORC** cut scanned bytes by 80% to 95% compared to raw JSON or CSV because query engines read only the requested columns (column projection) and skip row groups whose min/max metadata falls outside `WHERE` filters (predicate pushdown). Parquet integrates natively across Spark, Pandas, PyArrow, SageMaker Processing, and AWS Glue, while ORC offers slightly tighter compression and ACID support in Hive-centric Hadoop pipelines.

**JSON** (especially newline-delimited JSONL) remains the standard format for generative AI prompt-response fine-tuning datasets, Bedrock batch inference inputs, and nested semi-structured API payloads where schemas evolve rapidly. **CSV** works for small tabular exchanges and legacy SageMaker built-in algorithms (such as XGBoost or Linear Learner when headerless CSV is required), though it lacks embedded schema types, handles nulls inconsistently, and compresses poorly compared to Parquet.

| Format | Layout and schema | Compression and query pruning | Strengths in ML workflows | Weaknesses |
|---|---|---|---|---|
| **Apache Parquet** | Columnar binary with embedded schema | Snappy/Zstd; predicate pushdown and column projection | Default for Spark, Glue, Athena, and tabular feature lakes | Slow for single-row random appends; requires batching |
| **Apache ORC** | Columnar binary with light indexes | Zlib/Snappy; stripe-level min/max statistics | Hive/EMR heavy aggregations and high compression ratios | Less universal across lightweight Python ML libraries |
| **JSON / JSONL** | Row-oriented self-describing text | Larger footprint; full-file parse for queries | Bedrock fine-tuning pairs, RAG metadata, nested events | High Athena scan cost; slow serialization on huge tables |
| **CSV** | Row-oriented plain text | No embedded types or column pruning | Simple interoperability and headerless SageMaker tabular input | Fragile escaping on commas/newlines; no nested types |

:::warning Small files and Gzip splitting traps
Writing thousands of 50 KB Parquet files or compressing 20 GB CSV files with a single `.gz` archive hurts performance in opposite ways. Tiny Parquet files overload metadata listing and S3 GET calls, whereas a single huge `.csv.gz` file is **non-splittable**, forcing one Spark executor or Glue worker to decompress the entire archive sequentially. Target **64 MB to 256 MB** Snappy-compressed Parquet files per partition.
:::

## Merging multi-source streams and batch tables

Real ML features rarely live in one place. For example, predictive maintenance combines streaming turbine vibration readings with batch maintenance logs stored in RDS and asset specifications in S3. Two proven merge architectures handle this cleanly on AWS:

- **Stream-to-lakehouse compaction (Glue / Spark on EMR)**: Land raw streams via Firehose into a partitioned S3 bronze prefix (`year=2026/month=12/day=30/`), then run scheduled AWS Glue or EMR Spark jobs using `MERGE INTO` (Apache Iceberg, Delta Lake, or Apache Hudi) to deduplicate late-arriving turbine records and join them against dimensional asset tables before writing curated Parquet feature tables.
- **Stateful stream enrichment (Managed Flink)**: Load small slowly changing reference tables (turbine thresholds and plant metadata) as broadcast state or side inputs inside Apache Flink, join incoming Kinesis sensor streams in memory over a 5-minute sliding window, and emit enriched feature vectors directly to SageMaker Feature Store and S3.

:::predict Predict before checking: your Kinesis Data Stream has 4 shards and 3 independent consumer applications reading with standard `GetRecords` polling. Two consumers start hitting `ProvisionedThroughputExceededException`. Why, and what fixes it without adding shards?
Standard Kinesis consumers share a fixed **2 MB/sec per shard** total read limit across all consumers. Three consumers reading simultaneously split that 2 MB/sec cap. Enabling **Enhanced Fan-Out** registers each consumer with a dedicated **2 MB/sec per shard** HTTP/2 push pipe so consumers no longer compete for read throughput.
:::

## Configuring Firehose Parquet conversion and Kinesis scaling

In production, you inspect Kinesis shard metrics (`IncomingBytes`, `WriteProvisionedThroughputExceeded`, `GetRecords.IteratorAgeMilliseconds`) and configure Firehose format conversion against an AWS Glue Data Catalog table so incoming JSON lands directly as partitioned Parquet.

```bash
# Inspect Kinesis Data Stream summary and shard mode
aws kinesis describe-stream-summary \
  --stream-name turbine-telemetry-stream

# Switch a stream from Provisioned to On-Demand capacity mode during traffic spikes
aws kinesis update-stream-mode \
  --stream-arn arn:aws:kinesis:us-east-1:111122223333:stream/turbine-telemetry-stream \
  --stream-mode-details StreamMode=ON_DEMAND

# Check Glue table schema used by Firehose for JSON-to-Parquet conversion
aws glue get-table \
  --database-name ml_telemetry_db \
  --name turbine_events_parquet \
  --query 'Table.StorageDescriptor.Columns[*].[Name,Type]'
```

Below is a minimal Firehose `ExtendedS3DestinationConfiguration` snippet demonstrating 128 MB / 300-second buffering paired with Glue-backed Parquet conversion:

```json
{
  "BucketARN": "arn:aws:s3:::ml-telemetry-curated-us-east-1",
  "Prefix": "turbine/year=!{timestamp:yyyy}/month=!{timestamp:MM}/day=!{timestamp:dd}/",
  "ErrorOutputPrefix": "errors/turbine/!{firehose:error-output-type}/",
  "BufferingHints": {
    "SizeInMBs": 128,
    "IntervalInSeconds": 300
  },
  "DataFormatConversionConfiguration": {
    "Enabled": true,
    "OutputFormatConfiguration": {
      "Serializer": {
        "ParquetSerDe": { "Compression": "SNAPPY" }
      }
    },
    "SchemaConfiguration": {
      "DatabaseName": "ml_telemetry_db",
      "TableName": "turbine_events_parquet",
      "RoleARN": "arn:aws:iam::111122223333:role/FirehoseGlueParquetRole"
    }
  }
}
```

## Resolving the turbine ingestion bottleneck

Returning to the IoT telemetry backlog, replacing direct single-event S3 `PutObject` writes with **Kinesis Data Streams** (or **Data Firehose** when replay is not needed) immediately absorbs burst traffic and removes client throttling. Buffering events to **128 MB Snappy Parquet** files partitioned by date cuts S3 object counts by orders of magnitude, enables column pruning in Athena and Glue, and gives downstream SageMaker training jobs fast sequential reads.
