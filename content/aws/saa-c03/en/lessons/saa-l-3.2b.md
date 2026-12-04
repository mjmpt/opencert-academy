---
id: saa-l-3.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: en
title: "Batch, big data and event-driven compute: Lambda sizing, AWS Batch, EMR and Fargate"
summary: "Choose managed compute for batch, analytics and event workloads, and size Lambda and containers to meet performance goals."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
    title: "Configuring Lambda function memory"
    checked: 2026-11-23
    expect: ["10,240", "128 mb"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/what-is-batch.html
    title: "What is AWS Batch?"
    checked: 2026-11-23
    expect: ["batch"]
  - url: https://docs.aws.amazon.com/emr/latest/ManagementGuide/emr-what-is-emr.html
    title: "What is Amazon EMR?"
    checked: 2026-11-23
    expect: ["emr"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-11-23
    expect: ["fargate"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
    title: "Understanding Lambda function scaling"
    checked: 2026-11-23
    expect: ["provisioned concurrency"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A marketing analytics firm has four workloads: nightly processing of 40,000 image files with a custom container, a Spark job over several terabytes of clickstream data, a function that resizes images on upload in under a second, and a long-running API service. The team currently runs one big EC2 cluster 24 hours a day for all of it and pays for idle time. You must match each workload to the right managed compute service and size it.

## What you need to know

### Choosing the compute model

| Workload shape | Service | Why |
|---|---|---|
| Short, event-triggered, spiky, under 15 minutes | AWS Lambda | No servers, scales per request |
| Long-running container services | ECS or EKS on Fargate | No node management, no time limit |
| Queue of many independent jobs, containers or scripts, batch schedulers | AWS Batch | Job queues, scheduling and capacity management |
| Big data frameworks (Spark, Hive, Presto, Hadoop) | Amazon EMR | Managed clusters, EMR Serverless, EMR on EKS |
| Steady, full control, special hardware | EC2 | Maximum flexibility |
| Orchestration of steps across services | Step Functions | State machines with retries |

### Sizing AWS Lambda

Lambda has one main performance dial: **memory**, from 128 MB to 10,240 MB. CPU power, network bandwidth and (above a threshold) the number of vCPUs scale with memory. A function that is CPU-bound often runs faster at higher memory, and because billing is memory times duration, the total cost can stay flat or fall. Find the best point by testing several settings or by using AWS Lambda Power Tuning or Compute Optimizer for Lambda. Other levers:

- **Provisioned concurrency** keeps initialized environments ready, removing cold starts for latency-sensitive paths.
- **Reserved concurrency** reserves capacity for a function and caps it, protecting downstream systems.
- **SnapStart** speeds up cold starts for supported runtimes by resuming from a snapshot.
- **Architecture**: arm64 (Graviton) is often cheaper and faster.
- **Initialization outside the handler**: create SDK clients and database connections once per environment.
- **Timeout and retries**: set the timeout slightly above the expected duration. For asynchronous invocations, configure retry attempts and a DLQ or on-failure destination.
- **Event source mapping batch size**: for SQS and Kinesis, larger batches improve throughput.

### Fargate and containers for performance

Fargate task sizes pair vCPU and memory (for example 1 vCPU with 2 to 8 GB). Pick the smallest size that meets the measured need. Use service auto scaling on CPU, memory or ALB request count. Fargate Spot gives lower prices for interruptible tasks. For GPUs or specific instance types, use ECS on EC2 capacity.

### AWS Batch

Batch runs batch computing jobs as containers on managed EC2, Spot or Fargate capacity. You define a **job definition** (container image, vCPU, memory, command), **job queues** with priorities and **compute environments**. Batch launches the right number of instances to work through the queue, and scales back to zero. **Array jobs** run thousands of copies of a job with an index. Job dependencies and Step Functions integration build pipelines. It fits the nightly image processing: submit 40,000 items as an array job and use Spot for savings.

### Amazon EMR

EMR provides managed big data frameworks such as Apache Spark, Hive, Presto/Trino, Flink and HBase. Deployment options: EMR on EC2 clusters (long-running or transient), **EMR Serverless** (submit a job, no clusters to manage) and EMR on EKS. Data usually lives in S3 (the EMR File System, EMRFS), so clusters can be transient: start, process, write results and terminate. Use Spot instances for task nodes. Compared with AWS Glue: Glue is serverless ETL with a data catalog, EMR gives more control over the framework and cluster.

### Distributed computing at the edge

CloudFront Functions and Lambda@Edge run code at edge locations for header rewriting, redirects and authorization with minimal latency. **AWS Local Zones**, **Wavelength** and **Outposts** place compute closer to users or on-premises data. AWS IoT Greengrass runs functions on devices. Choose them when latency to the user or data locality is the driving requirement.

### Decoupling for independent scaling

Place queues between the producer and these compute services so each side scales alone. An SQS queue with Lambda as the consumer scales functions to match backlog. An SQS queue with an Auto Scaling group scales EC2 on the backlog per instance.

## How it works in practice

For the analytics firm:

1. Image batch: build the image processor as a container, register a Batch job definition (2 vCPU, 4 GB), create a Spot-based compute environment and submit an array job of 40,000 children.
2. Clickstream: run a transient EMR cluster (or EMR Serverless) that reads from S3, runs Spark and writes Parquet to S3.
3. Image resize on upload: S3 event to Lambda at 1,024 MB on arm64, with reserved concurrency to protect the downstream API.
4. API service: ECS service on Fargate with ALB and target tracking on request count.

```bash
aws batch submit-job --job-name resize-nightly --job-queue spot-queue \
  --job-definition resize:3 --array-properties size=40000
aws lambda update-function-configuration --function-name resizer --memory-size 1024 --architectures arm64
aws emr-serverless start-job-run --application-id 00abc123 --execution-role-arn arn:aws:iam::111122223333:role/emr-job \
  --job-driver '{"sparkSubmit":{"entryPoint":"s3://jobs/clicks.py"}}'
```

Measure the Lambda function at 512, 1,024, 2,048 and 3,008 MB. If the duration at 2,048 MB is less than half of the duration at 1,024 MB, the higher setting is cheaper as well as faster.

## Common pitfalls

- **Running long jobs on Lambda.** The limit is 15 minutes. Use Batch, Fargate or EMR.
- **Leaving the default 128 MB memory.** It also limits CPU. Test larger sizes.
- **Persistent EMR clusters for nightly jobs.** Use transient clusters or EMR Serverless.
- **Forgetting concurrency limits.** A burst of events can exhaust the account concurrency and throttle other functions.
- **Ignoring Spot interruption handling.** Batch retries, but jobs should be idempotent.
- **Opening a database connection per invocation.** Reuse connections or use RDS Proxy.

## Exam focus

- Choose between Lambda, Fargate, Batch, EMR and EC2 for a described workload.
- Size Lambda memory to meet performance goals and explain the CPU relationship.
- Use provisioned and reserved concurrency correctly.
- Select EMR for Spark and Hadoop, Glue for serverless ETL.
- Decouple producers and consumers with queues so each scales independently.

## Summary

- Lambda is for short event-driven work. Memory sets CPU, and more memory can be cheaper per job.
- Fargate runs long-lived containers without servers.
- Batch queues and runs containerized jobs on managed or Spot capacity.
- EMR runs big data frameworks, ideally as transient clusters or serverless.
- Edge compute lowers latency for users and local data.
- Queues let producers and compute scale independently.
