---
id: mla2-l-1.2
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-1.2]
lang: en
title: "Transforming data with AWS Glue, DataBrew, EMR, SageMaker Data Wrangler, and Lambda"
summary: "Select and configure AWS batch, visual, serverless, and stream transformation services to clean, join, and prepare ML training datasets at scale."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS)"
    checked: 2026-12-30
    expect: ["AWS Glue is a serverless data integration service"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/data-wrangler.html
    title: "Prepare ML Data with Amazon SageMaker Data Wrangler (AWS)"
    checked: 2026-12-30
    expect: ["Amazon SageMaker Data Wrangler"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/processing-job.html
    title: "Data transformation workloads with SageMaker Processing (AWS)"
    checked: 2026-12-30
    expect: ["Data transformation workloads with SageMaker Processing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Multi-team data transformation dispute
Three teams inside a logistics company need to transform raw datasets before model training. Business analysts want to normalize and de-duplicate a 4 GB CSV shipment export without writing Spark code, platform engineers need an automated nightly PySpark job joining 6 TB of clickstream and order Parquet files, and a real-time ETA service needs lightweight JSON enrichment on individual Kinesis events in under 50 ms. Picking one transformation engine for all three teams either blocks analysts or overwhelms compute budgets.
:::

## Comparing AWS transformation services

AWS offers distinct data transformation tools spanning visual no-code preparation, serverless Spark ETL, managed Hadoop clusters, and event-driven functions. On MLA-C02, you match each tool to data volume, team skillset, cluster customization needs, and execution latency.

**AWS Glue** is a serverless data integration and ETL service centered on the Glue Data Catalog. Glue jobs run Python Shell scripts (for lightweight tasks under a single DPU) or managed Apache Spark / Ray workloads (using Data Processing Units, DPUs) that scale without provisioning EC2 clusters. Glue Studio adds a visual graph editor that generates PySpark code, while **AWS Glue Interactive Sessions** let engineers explore Spark transformations directly from SageMaker Studio notebooks with pay-per-use serverless billing.

**AWS Glue DataBrew** is a visual data preparation tool with more than 250 pre-built transformations (splitting columns, removing anomalies, masking PII, date parsing, and one-hot encoding) designed for data analysts and data scientists who do not write Spark or SQL. DataBrew profiles datasets, highlights missing values and skew visually, and exports repeatable recipes that run on schedules over S3, Redshift, or RDS data.

**Amazon EMR** (EC2, EKS, or **EMR Serverless**) runs Apache Spark, Hive, Presto, Trino, and Flink when you need deep control over Spark configurations, custom JVM libraries, specific open-source versions, spot-instance fleet mixing, or massive multi-terabyte batch joins. EMR Serverless removes cluster sizing and idle master-node costs while preserving custom Spark tuning, whereas EMR on EC2 fits persistent or heavily customized Hadoop/Spark clusters.

**Amazon SageMaker Data Wrangler** (now integrated directly into **Amazon SageMaker Canvas** alongside Studio workflows) connects to S3, Athena, Redshift, Snowflake, and Databricks to inspect distributions, generate automated data quality and target leakage reports, apply 300+ built-in transforms or custom PySpark/Pandas snippets, and export transformations straight into SageMaker Processing jobs, SageMaker Pipelines, or Feature Store.

**AWS Lambda** handles stateless per-record or micro-batch stream transformations (such as enriching Kinesis Data Streams or Firehose records, dropping malformed telemetry fields, or masking email addresses in flight) where execution finishes within seconds and memory stays under 10 GB.

| Service | Programming model | Scale sweet spot | Primary ML use case | When to avoid |
|---|---|---|---|---|
| **AWS Glue** | PySpark, Spark SQL, Ray, Python Shell | Tens of GB to tens of TB | Scheduled serverless lakehouse joins and Glue Catalog ETL | Custom OS binaries or sub-second stream triggers |
| **AWS Glue DataBrew** | No-code visual recipes (250+ transforms) | Megabytes to tens of GB | Analyst-led cleaning, PII redaction, and profiling | Complex multi-table joins or custom ML libraries |
| **Amazon EMR / EMR Serverless** | Full Spark, Flink, Hive, Trino stack | Multi-TB to PB batch ETL | Heavy custom Spark tuning, custom JARs, cost-tuned spot fleets | Small jobs where cluster startup slows iteration |
| **SageMaker Data Wrangler** | Visual flow, natural language in Canvas, custom Python | Exploratory GBs exported to Processing jobs | ML-specific EDA, leakage checks, Feature Store export | Non-ML enterprise warehouse replication |
| **AWS Lambda** | Python/Node/Go event handlers (up to 15 min) | Individual events or small batches (10 GB RAM max) | Inline Kinesis/Firehose JSON normalization and filtering | Large joins, big DataFrames, or multi-hour Spark shuffles |

:::exam-lens Choosing between Glue, DataBrew, Data Wrangler, and EMR
Look closely at **who builds the transform** and **what comes next**. No-code analyst cleanup for general BI and data lakes points to **Glue DataBrew**. Visual ML feature exploration with target leakage checks and direct export to a **SageMaker Pipeline** points to **SageMaker Data Wrangler**. Serverless PySpark ETL tied to the Glue Data Catalog points to **AWS Glue**. Custom Spark version control or multi-terabyte cost optimization on Spot fleets points to **Amazon EMR**.
:::

## Transforming streaming data with Lambda and Spark

Streaming transformations follow two patterns depending on whether calculations depend only on the current event (**stateless**) or across time windows (**stateful**).

For **stateless** streaming transformations, attach an **AWS Lambda** function as a transformation processor on Amazon Data Firehose or as an event-source mapping consumer on Kinesis Data Streams. Lambda receives base64-encoded JSON records, parses fields, drops debug attributes, normalizes timestamps to ISO-8601 UTC, or masks sensitive identifiers, and returns transformed records (`Ok`, `Dropped`, or `ProcessingFailed`) back to Firehose before S3 Parquet conversion. Keep batch sizes tuned (`MaximumBatchingWindowInSeconds` and `BatchSize`) so Lambda invocations neither time out (maximum 15 minutes, ideally under 60 seconds for Firehose) nor exceed the 6 MB synchronous Lambda response payload cap.

For **stateful** streaming transformations (for example, computing a 10-minute rolling average delivery delay per warehouse or joining two streams), use **Spark Structured Streaming** on AWS Glue Streaming / EMR or **Managed Service for Apache Flink**. Spark Structured Streaming and Flink maintain watermarked state checkpoints in S3 so late-arriving mobile telemetry updates window aggregates without duplicating rows.

:::warning Firehose Lambda 6 MB response limit
When using AWS Lambda to enrich Firehose batches, the transformed response payload returned by Lambda cannot exceed **6 MB**. If your Lambda expands compact input events into verbose JSON structures, set the Firehose Lambda buffer hint lower (for example, 1 MB to 3 MB instead of 3 MB+) so output expansion never triggers `PayloadTooLargeException` retries.
:::

## Running reproducible transformations in SageMaker Processing

Exploratory notebooks rarely survive production unaltered. Once you finalize transformations in Data Wrangler or Pandas/PySpark, execute them inside **Amazon SageMaker Processing** jobs (`SKLearnProcessor`, `PySparkProcessor`, or `ScriptProcessor`). SageMaker Processing spins up ephemeral managed compute instances, mounts S3 inputs (using `File` or `FastFile` mode), runs your deterministic transformation script, writes train/validation/test splits back to S3, and terminates all compute automatically when complete. Because Processing jobs take versioned scripts and container images as inputs, SageMaker Pipelines can trigger the exact same feature logic on every retraining cycle.

```python
from sagemaker.sklearn.processing import SKLearnProcessor
from sagemaker.processing import ProcessingInput, ProcessingOutput

processor = SKLearnProcessor(
    framework_version="1.4-2",
    role="arn:aws:iam::111122223333:role/SageMakerProcessingRole",
    instance_type="ml.m5.2xlarge",
    instance_count=2,
)

processor.run(
    code="scripts/preprocess_shipments.py",
    inputs=[
        ProcessingInput(
            source="s3://logistics-curated-us-east-1/shipments/",
            destination="/opt/ml/processing/input",
            s3_data_distribution_type="ShardedByS3Key",
        )
    ],
    outputs=[
        ProcessingOutput(output_name="train", source="/opt/ml/processing/train"),
        ProcessingOutput(output_name="val", source="/opt/ml/processing/val"),
    ],
)
```

You can also inspect Glue job runs and DataBrew recipe jobs directly from the AWS CLI during automated pipeline checks:

```bash
# Start a parameterized AWS Glue Spark ETL job with Glue 4.0 and Flex execution
aws glue start-job-run \
  --job-name join-clickstream-orders-nightly \
  --arguments '{"--SOURCE_DATE":"2026-12-30","--OUTPUT_BUCKET":"s3://logistics-ml-features/"}'

# Trigger a DataBrew recipe job on the analyst shipment dataset
aws databrew start-job-run \
  --name normalize-shipment-csv-recipe-job
```

Notice **AWS Glue Flex** execution for non-urgent nightly jobs: Glue Flex runs batch ETL workloads on spare compute capacity at lower cost than standard on-demand DPUs, making it useful for non-time-critical ML training prep.

:::predict Predict before checking: your SageMaker Processing job uses `instance_count=4` with `s3_data_distribution_type="FullyReplicated"`, and your script outputs `train.parquet` to `/opt/ml/processing/train` on every container. What happens in S3?
Every one of the 4 instances processes the **entire** dataset redundantly and overwrites or collides on `/opt/ml/processing/train/train.parquet` in S3 (or creates 4 identical outputs). For multi-instance Processing jobs, set `s3_data_distribution_type="ShardedByS3Key"` so each instance receives a disjoint shard and writes unique shard filenames (such as `train_host_0.parquet`).
:::

## Resolving the logistics transformation dispute

Giving each team the right engine keeps all three workflows fast and maintainable:

- **Business analysts (4 GB shipment CSV)**: Use **AWS Glue DataBrew** (or SageMaker Data Wrangler in Canvas) to visually clean nulls, deduplicate shipment IDs, and save a versioned recipe.
- **Platform engineers (6 TB nightly PySpark join)**: Run **AWS Glue** (with Glue Flex for flexible overnight windows) or **EMR Serverless** reading partitioned Parquet through the Glue Data Catalog.
- **Real-time ETA service (< 50 ms JSON enrichment)**: Attach an **AWS Lambda** function on Kinesis Data Streams or Data Firehose with tuned batch sizes for stateless per-event normalization, stepping up to Managed Flink only if rolling time-window joins are needed.
