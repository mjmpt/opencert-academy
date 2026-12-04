---
id: saa-l-3.5
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: en
title: "Data ingestion and streaming: Kinesis, Firehose, MSK and ingestion patterns"
summary: "Select streaming and ingestion services based on frequency, volume, ordering and consumers, and secure the ingestion points."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams?"
    checked: 2026-11-23
    expect: ["kinesis data streams"]
  - url: https://docs.aws.amazon.com/firehose/latest/dev/what-is-this-service.html
    title: "What is Amazon Data Firehose?"
    checked: 2026-11-23
    expect: ["firehose"]
  - url: https://docs.aws.amazon.com/msk/latest/developerguide/what-is-msk.html
    title: "What is Amazon MSK?"
    checked: 2026-11-23
    expect: ["kafka"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue?"
    checked: 2026-11-23
    expect: ["etl", "data catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A smart-metering company collects readings from two million devices every minute. The analytics team wants dashboards within seconds, a copy of every record in S3 for later analysis, and an alert when a reading is out of range. The current design writes each reading directly into a relational database, which struggles under peak load. You are asked to design the ingestion layer.

## What you need to know

### Ingestion patterns

Choose the pattern from the frequency and volume of data and how fast it is needed:

| Pattern | Frequency | Examples | Services |
|---|---|---|---|
| Batch | Periodic (hourly, daily) | Database exports, logs, file drops | DataSync, Transfer Family, S3 uploads, Glue, DMS |
| Micro-batch or near real-time | Seconds to minutes | Clickstream to a data lake | Data Firehose |
| Streaming (real-time) | Continuous, sub-second | IoT telemetry, fraud detection, logs | Kinesis Data Streams, MSK |
| Change data capture | Continuous | Database replication | DMS, DynamoDB Streams |

Security of ingestion: authenticate producers (IAM, Cognito, X.509 for IoT), encrypt in transit and at rest with KMS, restrict endpoints with VPC endpoints and resource policies and apply least privilege to producers and consumers.

### Amazon Kinesis Data Streams

Kinesis Data Streams ingests and stores ordered records for replay. A stream is made of **shards** (in provisioned mode), where each shard accepts up to 1 MB per second or 1,000 records per second for writes and supports up to 2 MB per second for reads. On-demand mode scales shards automatically. The **partition key** decides the shard, and records with the same key stay in order. Retention is 24 hours by default and can be extended to 365 days. Consumers read with the Kinesis Client Library, Lambda event source mappings, or **enhanced fan-out**, which gives each consumer dedicated read throughput. Use it when you need real-time processing, replay, multiple independent consumers and custom logic.

### Amazon Data Firehose

Firehose (formerly Kinesis Data Firehose) is a fully managed delivery service. It buffers incoming data by size or time, optionally transforms it with Lambda, converts formats (JSON to Parquet or ORC), compresses it and delivers to S3, Redshift, OpenSearch Service, Splunk, Apache Iceberg tables and HTTP endpoints. There are no shards to manage, and delivery is near real-time with a buffer of seconds to minutes. Use it to land streaming data into a data lake. It does not offer replay or custom consumers.

### Amazon Managed Streaming for Apache Kafka

Amazon MSK runs Apache Kafka clusters (provisioned or serverless). Choose it when you already use Kafka APIs, connectors and tools, or need a very high number of topics and consumer groups with Kafka semantics. MSK Connect runs Kafka Connect connectors. Kinesis is simpler to operate, MSK gives compatibility.

### Amazon Managed Service for Apache Flink

Flink processes streams with SQL or Java and Python to compute windowed aggregations, joins and anomaly detection. It reads from Kinesis or MSK and writes to S3, Kinesis, OpenSearch or databases.

### Comparing the services

| Requirement | Choice |
|---|---|
| Real-time custom processing, replay, several consumers | Kinesis Data Streams |
| Load streaming data into S3 or Redshift with no code | Data Firehose |
| Existing Kafka applications | Amazon MSK |
| Windowed analytics on streams | Managed Service for Apache Flink |
| Decoupled work queue, no ordering across consumers | SQS |
| IoT devices with protocol support and rules | AWS IoT Core |

### Sizing and capacity

Estimate throughput: records per second times record size. For the meter fleet, 2 million devices each sending a 500-byte reading per minute is about 33,333 records per second and about 16.7 MB per second. With provisioned shards at 1 MB per second per shard, you need at least 17 shards, with headroom for peaks and uneven partition keys. On-demand mode handles this without planning, at a higher unit price. Use device IDs as partition keys (high cardinality) to avoid hot shards. Watch `WriteProvisionedThroughputExceeded` and `GetRecords.IteratorAgeMilliseconds` for lag.

## How it works in practice

Design for the metering company:

1. Devices publish through AWS IoT Core. An IoT rule writes each reading to a Kinesis data stream (on-demand mode), keyed by device ID.
2. A Lambda consumer (or Flink application) evaluates thresholds and publishes alerts to SNS.
3. Data Firehose reads from the same stream (as a consumer) and delivers Parquet files into S3, partitioned by date, with a 5-minute buffer.
4. A dashboard reads aggregates that Flink writes to OpenSearch Service or DynamoDB.
5. All producers and consumers use IAM roles with least privilege. The stream is encrypted with a customer managed KMS key. Interface VPC endpoints keep consumer traffic private.

```bash
aws kinesis create-stream --stream-name meter-readings --stream-mode-details StreamMode=ON_DEMAND
aws kinesis put-record --stream-name meter-readings --partition-key device-4417 --data "$(echo -n '{"kwh":1.82}' | base64)"
```

Firehose delivery stream configuration summary: source Kinesis stream, record format conversion to Parquet using a Glue table schema, destination S3 prefix `readings/year=!{timestamp:yyyy}/month=!{timestamp:MM}/`, buffer 128 MB or 300 seconds, compression Snappy.

When you choose an ingestion service, also estimate the cost at the expected volume: Kinesis Data Streams charges by shard or on-demand throughput, Firehose by data ingested and processed, and MSK by broker instance and storage. A small proof of concept with realistic data gives better numbers than guessing.

## Common pitfalls

- **Writing every event straight to a database.** Use a stream or queue to absorb peaks.
- **Poor partition keys.** Low-cardinality keys create hot shards and throttling.
- **Using Firehose when you need replay or custom consumers.** Use Data Streams.
- **Under-sizing provisioned shards.** Account for peaks and uneven keys, or use on-demand mode.
- **Ignoring consumer lag.** Watch iterator age. A slow consumer loses data when retention expires.
- **Leaving ingestion endpoints open.** Require authentication and encryption.

## Exam focus

- Choose Kinesis Data Streams, Firehose, MSK or SQS for ingestion based on latency, replay and consumers.
- Size streams from throughput and pick a good partition key.
- Pick the ingestion pattern: batch, micro-batch, streaming.
- Secure ingestion with IAM, KMS and VPC endpoints.
- Design a streaming architecture that lands data in a data lake and supports real-time alerts.

## Summary

- Pick the ingestion pattern from frequency and volume.
- Kinesis Data Streams stores ordered records for replay with several consumers.
- Firehose delivers streaming data to S3, Redshift and others with transformation and format conversion.
- MSK offers managed Kafka. Flink processes streams.
- Size shards from records per second and record size, and use high-cardinality keys.
- Secure producers, consumers and endpoints.
