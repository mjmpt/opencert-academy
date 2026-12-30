---
id: mla2-l-1.1
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-1.1]
lang: en
title: "Extracting, storing, and scaling ML data sources on S3, RDS, DynamoDB, EFS, and EBS"
summary: "Match AWS object, block, file, relational, and NoSQL storage services to ML training, feature lookup, and pipeline capacity patterns while resolving throughput bottlenecks."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/machine-learning-engineer-associate-02/machine-learning-engineer-associate-02.html
    title: "AWS Certified Machine Learning Engineer Associate Exam Guide (MLA-C02)"
    checked: 2026-12-30
    expect: ["traditional ml models and foundation models"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS)"
    checked: 2026-12-30
    expect: ["Amazon SageMaker AI is a fully managed machine learning"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/populate-data-catalog.html
    title: "Populating the AWS Glue Data Catalog (AWS)"
    checked: 2026-12-30
    expect: ["AWS Glue crawler"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Monday morning training stall
A fraud modeling team moves 1.4 TB of labeled transaction records and customer profile tables into a multi-node Amazon SageMaker AI training job. Halfway through the first epoch, the job fails with `No space left on device` on the training instances, while a parallel SQL extraction query against the production Amazon RDS PostgreSQL primary database triggers read latency alerts for checkout APIs. Splitting extraction paths and picking the right storage tier eliminates both failures.
:::

## Matching ML workloads to AWS storage primitives

Machine learning pipelines touch storage at three distinct points: raw data landing, training input feeding, and low-latency state lookup. Treating every dataset as a local disk mount or querying live operational primaries directly creates cost overruns and stability incidents. On MLA-C02, you select between **Amazon S3**, **Amazon EBS**, **Amazon EFS**, **Amazon RDS**, and **Amazon DynamoDB** based on access pattern, concurrency, latency, and cost.

**Amazon S3** serves as the durable object backbone for ML data lakes. It scales capacity automatically without pre-provisioning volumes and supports parallel range reads from distributed training workers. SageMaker AI reads from S3 in three primary modes: **File mode** (downloads the entire dataset onto attached EBS storage before training starts), **Fast File mode** (streams files directly from S3 on demand with POSIX file semantics and minimal local disk usage), and **Pipe mode** (streams protobuf or recordIO shards directly into the algorithm container without waiting for a full download). When training datasets exceed local EBS volume capacity, switching from File mode to Fast File mode or Pipe mode prevents disk exhaustion and removes startup copy delays.

**Amazon EBS** provides block storage attached to a single compute instance or SageMaker training instance. In SageMaker AI, EBS volumes back the `/opt/ml` scratch space during File mode downloads and model checkpoint writes. EBS cannot be mounted across multiple concurrent training nodes for shared write access unless configured with specialized Multi-Attach volumes that still require cluster-aware file systems. Size EBS carefully when using File mode or checkpointing large neural network weights, and keep long-term datasets in S3 rather than leaving idle EBS snapshots attached to notebooks.

**Amazon EFS** provides a managed NFSv4 shared file system that mounts concurrently across hundreds of compute instances, SageMaker Studio spaces, or training nodes. EFS supports Elastic Throughput and Provisioned Throughput modes, making it effective when researchers share Python virtual environments, reusable preprocessing scripts, or medium-sized shared datasets without duplicating files across nodes. However, for multi-terabyte sequential deep learning reads across GPU clusters, S3 Fast File mode or Amazon FSx for Lustre delivers higher aggregate throughput at lower per-gigabyte cost than general EFS storage.

| Storage service | Data model and protocol | Multi-node concurrency | Typical ML pipeline role | Primary bottleneck or limit |
|---|---|---|---|---|
| **Amazon S3** | Object storage via HTTP APIs | Thousands of parallel workers | Raw data lake, training shards, model artifacts | First-byte latency on tiny unbatched objects |
| **Amazon EBS** | Block device attached to one instance | Single instance per volume | Local `/opt/ml` scratch space and File mode staging | Fixed provisioned size; causes disk full errors |
| **Amazon EFS** | Shared POSIX file system via NFSv4 | Concurrent read/write across instances | Shared Studio home directories and script repositories | Metadata latency across millions of tiny files |
| **Amazon RDS** | Managed relational SQL engine | Connection-pooled client queries | Structured transaction history and metadata extraction | Read/write contention on primary during bulk scans |
| **Amazon DynamoDB** | Managed key-value and document NoSQL | High-concurrency single-digit ms lookups | Real-time inference context, session state, metadata index | Hot partition keys and provisioned RCU/WCU throttling |

## Extracting relational and NoSQL data without starving production

Operational teams often store ground-truth business events in **Amazon RDS** (PostgreSQL, MySQL, MariaDB, Oracle, or SQL Server) and high-velocity user state in **Amazon DynamoDB**. Running full-table ML extractions directly against a transactional RDS primary locks buffers and degrades customer-facing queries.

To extract relational data safely at scale, isolate ML reads from production traffic:

1. **Read replicas**: Point extraction jobs (such as AWS Glue JDBC connectors or scheduled Python unload scripts) at an RDS read replica instead of the primary writer instance.
2. **S3 snapshot exports**: For large historical backfills, export an automated RDS or Aurora DB snapshot directly to Amazon S3 in Apache Parquet format. Snapshot exports run on dedicated AWS export compute without consuming IOPS or CPU on your live database cluster.
3. **Incremental change capture**: Use AWS Database Migration Service (DMS) or PostgreSQL logical replication to stream inserts and updates continuously to S3 so training tables stay fresh without repeated full-table `SELECT` scans.

For **DynamoDB**, full-table `Scan` operations consume read capacity units (RCUs) across every partition and throttle live application requests. When you need an entire DynamoDB table for offline training, use **DynamoDB Export to S3** (which reads point-in-time recovery backups directly to S3 without consuming table RCUs) or enable **DynamoDB Streams** to forward item-level mutations downstream to Kinesis Data Streams or Lambda. For real-time inference enrichment, query DynamoDB by exact partition key and sort key (`GetItem` or `Query`) so lookups stay in single-digit milliseconds.

:::exam-lens Recognizing storage failure modes on MLA-C02
When an exam question describes a training job failing during startup because the dataset outgrows instance disk, look for **S3 Fast File mode** or **Pipe mode** rather than blindly inflating EBS volumes. When a question describes DynamoDB throttling during daily feature extraction, prefer **DynamoDB Export to S3** or **DynamoDB Streams** over increasing parallel `Scan` workers.
:::

## Scaling storage throughput and resolving ingestion issues

Storage problems in ML pipelines rarely stem from raw capacity alone; they usually surface as request-rate throttling, small-file overhead, or single-partition hot spots.

In **Amazon S3**, prefix partitioning scales automatically to at least 3,500 PUT/COPY/POST/DELETE and 5,500 GET/HEAD requests per second per partitioned prefix. Yet storing 5 million tiny 4 KB JSON records forces training workers to spend more time on HTTP TLS handshakes and S3 GET requests than on matrix math. Compacting small files into 64 MB to 256 MB Parquet or TFRecord shards eliminates request-rate bottlenecks and accelerates training throughput. Also check S3 VPC Gateway Endpoints: routing S3 traffic through a NAT Gateway instead of a free S3 Gateway Endpoint throttles bandwidth and adds per-gigabyte NAT data processing charges.

In **Amazon EFS**, running thousands of tiny random reads in Bursting Throughput mode drains burst credits quickly, dropping throughput down to the baseline tied to stored gigabytes. Switch EFS to **Elastic Throughput** for unpredictable ML workloads or **Provisioned Throughput** when sustained read bandwidth is required regardless of stored volume size. Enable EFS Lifecycle Management to transition older experiment outputs to Infrequent Access storage classes after 7 to 30 days.

:::warning Avoid storing unindexed raw files in RDS or DynamoDB
Do not store multi-megabyte audio clips, medical scans, or video frames as BLOB columns in RDS or inside DynamoDB items (which have a hard 400 KB item size limit). Store large binary payloads in Amazon S3 and store only the S3 URI (`s3://bucket/prefix/object`), checksum, and filterable metadata inside RDS, DynamoDB, or the AWS Glue Data Catalog.
:::

## Inspecting and configuring data extraction with the AWS CLI

Before launching a SageMaker training job, verify that your S3 prefix layout, DynamoDB export configuration, and Glue Data Catalog table definitions reflect the partitioned dataset. The commands below register a catalog database, run a crawler over S3 training partitions, and trigger a zero-RCU DynamoDB export to S3.

```bash
# Create an AWS Glue Data Catalog database for curated ML datasets
aws glue create-database \
  --database-input '{"Name":"ml_fraud_curated","Description":"Curated training tables in S3"}'

# Start an AWS Glue crawler to infer schema and partition keys from S3
aws glue start-crawler --name fraud-transactions-parquet-crawler

# Export a DynamoDB table to S3 without consuming table read capacity units
aws dynamodb export-table-to-s3 \
  --table-arn arn:aws:dynamodb:us-east-1:111122223333:table/user-session-risk \
  --s3-bucket ml-fraud-raw-us-east-1 \
  --s3-prefix exports/user-session-risk/ \
  --export-format DYNAMODB_JSON
```

When configuring the SageMaker Python SDK `TrainingInput` for that exported prefix, explicitly set `input_mode="FastFile"` on the channel so training containers stream S3 objects directly without copying 1.4 TB onto EBS:

```python
from sagemaker.inputs import TrainingInput

train_input = TrainingInput(
    s3_data="s3://ml-fraud-curated-us-east-1/transactions/year=2026/",
    content_type="application/x-parquet",
    input_mode="FastFile",
    distribution="ShardedByS3Key",
)
```

Notice `distribution="ShardedByS3Key"` alongside `input_mode="FastFile"`. In a multi-node distributed training job, `ShardedByS3Key` splits S3 objects evenly across nodes instead of copying every object to every worker (`FullyReplicated`), cutting both network traffic and duplicate memory pressure.

:::predict Predict before checking: your distributed training cluster uses 4 instances, and your S3 prefix contains only 2 large 500 GB Parquet files with `distribution="ShardedByS3Key"`. What happens to the 4 training instances?
Two instances receive one 500 GB file each, while the other two instances receive **zero** files and stay idle (or fail input validation). `ShardedByS3Key` distributes whole S3 objects rather than splitting inside a single file, so the number of S3 objects in the prefix must be at least a multiple of the instance count.
:::

## Putting the Monday ticket together

To resolve both failures from the Monday training stall, separate extraction from serving and align each stage to the right storage primitive:

- **Transaction history from RDS PostgreSQL**: Export an RDS snapshot to Amazon S3 in Apache Parquet format (or query an isolated read replica via AWS Glue) so production checkout queries see zero CPU or IOPS contention.
- **Session risk records from DynamoDB**: Use `export-table-to-s3` for daily batch backfills and DynamoDB Streams for incremental updates, reserving `GetItem` lookups for low-latency online inference.
- **Training input delivery**: Compact small records into dozens of partitioned Parquet shards in S3, configure `input_mode="FastFile"` with `ShardedByS3Key`, and keep EBS sized strictly for model checkpoints and container scratch files.
