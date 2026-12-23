---
id: saa-l-3.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: en
title: "Batch, big data and event-driven compute: Lambda sizing, AWS Batch, EMR and Fargate"
summary: "Choose an AWS compute model for event processing, batch scheduling or distributed analytics, and measure its deadline and throughput."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-managed-instances-best-practices.html
    title: "Best practices for Lambda Managed Instances"
    checked: 2026-12-23
    expect: ["90 minutes", "synchronous invocations"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
    title: "Configuring Lambda function memory"
    checked: 2026-12-23
    expect: ["10,240", "128 mb"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html
    title: "Lambda examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-function-configuration", "get-function-concurrency"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/what-is-batch.html
    title: "What is AWS Batch?"
    checked: 2026-12-23
    expect: ["batch", "fully managed"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/compute_environments.html
    title: "Compute environments for AWS Batch"
    checked: 2026-12-23
    expect: ["job queues", "compute environments"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html
    title: "AWS Batch job timeouts"
    checked: 2026-12-23
    expect: ["timeout", "fargate"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task definition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Three media workloads share a deadline
A media company receives clips all day and publishes a quality report each morning. Each new clip needs a lightweight metadata check. Full transcoding can take more than an hour per input and must finish before publication. The reporting team aggregates several days of event records with Spark. The team wants to minimize infrastructure work, report which file failed and reproduce the capacity assumptions behind its delivery promise.
:::

## Measure job shape before choosing compute

| Requirement | Compute option | Main sizing consideration |
|---|---|---|
| Validate individual upload metadata when events arrive | AWS Lambda Event Functions | Invocation duration, memory, concurrency and the event source behavior |
| Schedule many related container jobs with retry and queue policies | AWS Batch | Queue order, compute environment capacity, vCPU and memory per job, and deadline |
| Run a standalone long container task | Amazon ECS on AWS Fargate | Task CPU, memory, startup time, application-level status and need for an external scheduler |
| Execute an existing distributed Spark aggregation | Amazon EMR Serverless | Workers, parallel tasks, data placement and the cost of startup and spill |

For the metadata check, use a small Lambda function with an event source suitable for the workload. Record the input object key and version as an identifier so the consumer can recognize a previous result. If one file is malformed, the job status should identify it. A sudden wave of uploads can still create an event backlog. For an asynchronous flow, monitor age and errors from the queue or event path instead of using the number of successfully acknowledged uploads as the processing metric.

An on-demand Lambda Event Function allows up to 30 minutes per invocation. Lambda Managed Instances allows up to 30 minutes for synchronous calls and up to 90 minutes for eligible asynchronous and event source mapping calls. The Lambda Managed Instances guidance documents exceptions for Amazon MQ and Amazon DocumentDB event source mappings. The synchronous caller can have a shorter wait limit, so the function timeout does not determine the complete request's timeout. For a sustained transcoding task that takes 100 uninterrupted minutes, choose a container-based route. For eligible work below 90 minutes, compare the cost and operating model of Managed Instances with the requirements for task duration, runtime and event handling.

## Inspect a deployed version before tuning memory

The [AWS CLI example for get-function-configuration](https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html) inspects a published version by appending its version number to its function name. This read-only version adapts that example to the media metadata function and selects only runtime, memory and timeout settings. Use a configured sandbox profile and substitute a published training function version and Region. The projection avoids showing the function's environment settings in the output.

```bash
aws lambda get-function-configuration --region eu-west-1 \
  --function-name 'clip-metadata-training:2' \
  --query '{Version:Version,Runtime:Runtime,MemoryMB:MemorySize,TimeoutSeconds:Timeout}' \
  --output json
```

The version matters because the candidate configuration may be in a new published version while the production event source still invokes the previous version or targets an alias. Record the event source target and the version that actually ran in the exercise. A configured timeout is an upper bound. Use observed duration to evaluate the effect of memory sizing.

For on-demand Lambda, CPU is allocated proportionally to memory. Suppose a training run on the same input set takes 1.2 seconds at 512 MB and 0.5 seconds at 1,024 MB. In simplified memory-duration units, the first configuration uses about 0.6 GB-seconds and the second uses about 0.5 GB-seconds. Actual charges can include additional factors. Compare the configured memory and billed duration for representative files. Include test cases for the largest input and errors from slow dependencies. Tuning memory for a workload waiting on a downstream API can yield a smaller speedup than tuning a CPU-bound transformation.

Use concurrency to calculate a starting estimate. If the function receives 200 requests per second and each runs for half a second on average, the steady workload needs about 100 concurrent executions under these assumptions. Add headroom for variance and verify that the downstream metadata store can handle the traffic. If reserved concurrency limits the function to 80, some work may be throttled or buffered depending on invocation and queue configuration. Measure queue age and completion rate as well as concurrency.

## Define the batch queue and its completion evidence

AWS Batch schedules jobs. A job definition describes requirements such as the container image and its resources. A job queue carries submitted jobs to its associated compute environment. Select compatible capacity such as EC2 or Fargate according to the job type, operating budget and need for control of instance options. Use separate queues when scheduling priorities for publication and lower-priority reprocessing differ. Check the maximum capacity and make sure narrowly sized jobs fit the available compute resources.

Measure time spent waiting for capacity separately from processing time. A job can miss its deadline with a healthy compute function if startup or queueing consumes most of the window. Suppose the last upload arrives at 03:00 and publication is at 06:00. A 15-minute wait, 100 minutes of processing and 20 minutes of verification consume 135 minutes, leaving 45 minutes for recovery. A full rerun may miss the deadline. Store recoverable checkpoints or partition the work if the encoder supports it. A successful retry must avoid publishing a partial or duplicate asset.

If each encoder needs four vCPUs and the queue must run twelve encoders concurrently, the compute plan needs at least 48 vCPUs available for those jobs. That estimate also assumes the selected workers can satisfy the per-job memory requirement and that output storage can absorb concurrent writes. Monitor the count of queued and running encoders and the oldest job's wait time. Use those observations to distinguish a capacity limit from a single slow, unusually large input.

Configure the job timeout and retries from documented behavior. The [AWS Batch timeout guide](https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html) distinguishes an attempt that fails and can be retried under policy from a job AWS Batch ends for exceeding the timeout, which is not retried. Jobs running on Fargate should not be expected to run longer than 14 days. The media jobs are shorter, but the team still needs explicit measurements for cancellation, retry and cleanup of intermediate outputs.

## Prove the Spark result independently of compute readiness

EMR Serverless provides a runtime for supported frameworks such as Spark and Hive without a cluster the team has to operate. For the quality report, map the Spark application to the inputs in S3, execution permissions and output format. Partitioning the input by date can limit work when the job reads only the last few days. Performance can still depend on the layout and skew of the data. A successful job status shows that the query exited successfully. Check the row counts and a reference aggregation from a small controlled dataset to verify the result.

The team can then record the duration distribution of the metadata checks, the longest and oldest Batch jobs, and the Spark job's output and finish time. Run one exercise with late inputs and capacity pressure. Confirm whether the design can still meet publication or should apply an agreed cutoff. Discuss the compute option against the limiting factor measured for each workload.

:::exam-lens Match execution duration, packaging and scheduling
Lambda suits event-driven processing that fits the invocation and caller limits. Fargate supplies compute for containers, and Batch adds job scheduling and queues. EMR Serverless fits supported distributed analytics frameworks. Verify the deadline using queue wait, startup, processing and validation times.
:::
