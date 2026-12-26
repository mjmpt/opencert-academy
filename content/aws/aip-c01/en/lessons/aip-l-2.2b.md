---
id: aip-l-2.2b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-2.2]
lang: en
title: "Batch, serverless, and asynchronous inference patterns"
summary: "Selecting Amazon Bedrock batch inference, Amazon SageMaker Serverless Inference, and SageMaker Asynchronous Inference by payload size, latency tolerance, and traffic pattern."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
    title: "Process multiple prompts with batch inference"
    checked: 2026-12-06
    expect: ["generate responses asynchronously", "Amazon S3 bucket"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/serverless-endpoints.html
    title: "Deploy models with Amazon SageMaker Serverless Inference"
    checked: 2026-12-06
    expect: ["Serverless Inference", "Provisioned Concurrency"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/async-inference.html
    title: "Asynchronous inference"
    checked: 2026-12-06
    expect: ["Asynchronous inference", "AsyncInferenceConfig object"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-eventbridge.html
    title: "Monitor Amazon Bedrock job state changes using Amazon EventBridge"
    checked: 2026-12-06
    expect: ["GetModelInvocationJob", "Batch inference jobs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A legal analytics team runs three non-interactive workloads every week: overnight extraction across 1.5 million contract clauses using a foundation model, a custom PyTorch document-classifier container that sits idle for hours between brief bursts, and a multimodal document parser that receives 450 MB PDF bundles taking up to 25 minutes per job. Running real-time instances around the clock wastes money during idle hours, while synchronous API gateways time out on 25-minute jobs. You must select among Amazon Bedrock batch inference, Amazon SageMaker Serverless Inference, and Amazon SageMaker Asynchronous Inference.
:::

## What you need to know

### Amazon Bedrock batch inference

Amazon Bedrock batch inference lets you submit a large collection of prompts in files stored in an **Amazon S3 bucket** and **generate responses asynchronously** back to S3. Instead of issuing millions of online calls and managing client-side rate limits, you package records using either the `InvokeModel` or `Converse` API format, submit a single batch job, and retrieve output files from S3 when complete.

Pay close attention to three documented rules for Bedrock batch inference:

- **No provisioned models.** Batch inference is not supported on Provisioned Throughput models.
- **Tool calling restriction on Converse format.** Batch jobs configured with the `Converse` invocation type do not support tool calling; any record containing `toolConfig` fails with a 400 error. When you need tool calling inside a batch job, create the job with the `InvokeModel` invocation type and supply each `modelInput` in the model's native format. Structured outputs work with both invocation types.
- **Event-driven monitoring.** Rather than polling `GetModelInvocationJob` in a loop (which wastes compute and risks API rate limits), use Amazon EventBridge rules to react to **Batch inference jobs** state changes in near real time.

(Lesson `aip-l-4.1` covers batch inference pricing discounts in detail.)

### Amazon SageMaker Serverless Inference and cold starts

**Amazon SageMaker Serverless Inference** hosts custom ML models without requiring you to choose EC2 instance types or write scaling policies. When traffic stops, the endpoint scales down to 0 so you pay only for compute duration and data processed, making it cost-effective for infrequent or unpredictable traffic bursts.

Key architectural specs and limits determine whether a model fits Serverless Inference:

- **Memory, CPU, and storage.** Choose RAM from 1024 MB (1 GB), 2048 MB, 3072 MB, 4096 MB, 5120 MB, or 6144 MB (6 GB), generally at least as large as your model size; vCPUs scale proportionally with RAM, and every serverless endpoint gets 5 GB of ephemeral disk storage.
- **Container design.** Container images are capped at 10 GB. Unlike real-time endpoints (which may spawn one worker per vCPU), AWS recommends running only one worker and loading one copy of the model per serverless container. SageMaker encrypts an escrowed copy of your image with a SageMaker-owned AWS KMS key until all endpoints referencing it are deleted.
- **Concurrency quotas.** You can host up to 50 serverless endpoints per Region and cap an individual endpoint up to 200 concurrent invocations (calls above that cap are throttled). Account-wide shared serverless concurrency is 1,000 in major Regions (such as US East N. Virginia, US East Ohio, US West Oregon, Europe Ireland, Europe Frankfurt, Asia Pacific Tokyo, Singapore, and Sydney) and 500 in other supported Regions.
- **Cold starts and Provisioned Concurrency.** When an idle endpoint receives traffic or concurrent requests jump above warm capacity, spinning up compute creates cold-start latency depending on model size, download time, and container startup. Monitor cold-start duration using the CloudWatch `OverheadLatency` metric. To eliminate cold starts for predictable traffic bursts, enable **Provisioned Concurrency** (always less than or equal to the endpoint's maximum concurrency), keeping resources initialized to respond in milliseconds. You can scale Provisioned Concurrency with Application Auto Scaling, though AWS notes that Application Auto Scaling for Serverless Inference with Provisioned Concurrency is not supported in AWS CloudFormation.
- **Feature exclusions and migration rules.** Serverless Inference does not support GPUs, AWS Marketplace model packages, private Docker registries, Multi-Model Endpoints, VPC configuration, network isolation, data capture, multiple production variants, Model Monitor, or inference pipelines. You can update a serverless endpoint to a real-time endpoint, but once converted you cannot roll back to serverless; converting a real-time endpoint to serverless fails with `ValidationError`.

### Amazon SageMaker Asynchronous Inference

**Amazon SageMaker Asynchronous Inference** queues incoming requests and processes them asynchronously, making it the right choice for **large payloads (up to 1 GB)**, **long processing times (up to 1 hour)**, and near real-time latency tolerances. Unlike Serverless Inference, it runs on SageMaker endpoint instances (supporting GPU instances and VPC configurations unless restricted by documented exclusions) while still allowing autoscaling down to zero instances when the request queue is empty.

You enable asynchronous mode by adding an **`AsyncInferenceConfig` object** inside `EndpointConfig` when calling `CreateEndpointConfig`. Once `AsyncInferenceConfig` is attached, that endpoint can accept only asynchronous calls. To invoke it, upload the request payload to Amazon S3 and pass the S3 pointer to **`InvokeEndpointAsync`**. SageMaker immediately returns a request identifier and output S3 location, queues the work, writes the prediction result to S3, and optionally publishes success or error notifications to Amazon SNS.

### Selecting by latency, payload, and volume

Match the workload characteristics directly to the service boundary:

- Choose **Bedrock batch inference** when you have a large offline dataset of prompts for a managed Bedrock FM, do not need interactive responses, and want S3-in/S3-out execution with zero endpoint management.
- Choose **SageMaker Serverless Inference** for custom CPU models under 6 GB RAM and 10 GB container size with idle periods and short inference times, adding Provisioned Concurrency only if predictable bursts cannot tolerate `OverheadLatency` cold starts.
- Choose **SageMaker Asynchronous Inference** when payloads exceed real-time or serverless limits (up to 1 GB), processing takes minutes up to 1 hour, or the model needs GPU compute while still scaling to zero between jobs.

## How it works in practice

For the overnight contract-extraction batch job on Amazon Bedrock, each line in the S3 input file supplies a `modelInput` JSON object. Because the extraction pipeline also passes tool definitions, the team configures the batch job with the `InvokeModel` invocation type (since `Converse` batch jobs reject `toolConfig` with a 400 error):

```json
{
  "modelInput": {
    "messages": [
      {
        "role": "user",
        "content": "Extract the governing law and termination notice days from clause 14."
      }
    ],
    "max_tokens": 1024
  }
}
```

The legal analytics team executes its three workloads with this architecture:

1. **Overnight 1.5M clause extraction:** Upload JSONL input files using `modelInput` to Amazon S3, start a Bedrock batch inference job, and attach an Amazon EventBridge rule to capture job completion events rather than polling `GetModelInvocationJob`.
2. **Intermittent PyTorch classifier:** Deploy a single-worker CPU container (under 10 GB image and up to 6144 MB RAM) on SageMaker Serverless Inference, track cold starts with CloudWatch `OverheadLatency`, and add Provisioned Concurrency only if morning bursts breach latency targets.
3. **450 MB multimodal parser (25-minute runtime):** Upload each bundle to Amazon S3, configure a SageMaker endpoint with `AsyncInferenceConfig` in `CreateEndpointConfig`, call `InvokeEndpointAsync`, subscribe to Amazon SNS for completion alerts, and autoscale instances to 0 when the queue drains.

### Batch, serverless, and asynchronous inference compared

| Pattern | Max payload / runtime | Cold start / idle scaling | Compute and hosting | Key limitation |
|---|---|---|---|---|
| Bedrock Batch Inference | Large S3 prompt files; offline async jobs | Serverless managed jobs; no idle instances | Managed Bedrock foundation models | Not supported on Provisioned Throughput; no `toolConfig` on Converse batch |
| SageMaker Serverless Inference | Sync request; up to 6144 MB RAM | Scales to 0; cold starts (`OverheadLatency`) unless Provisioned Concurrency | CPU-only managed containers (max 10 GB image) | No GPUs, no VPC config, no private registries, no rollback from real-time |
| SageMaker Asynchronous Inference | Up to 1 GB S3 payload; up to 1 hour runtime | Queued requests; instance count can autoscale to 0 | Full SageMaker instances (CPU or GPU) | Endpoint accepts only `InvokeEndpointAsync` once `AsyncInferenceConfig` is set |

:::predict A claims team submits a large archive each evening, and analysts need results by the next morning. A separate customer chat feature must respond during each interaction. Which inference pattern fits each workload?
Use batch inference for the queued archive when its completion window is acceptable, and use a synchronous real-time path for chat. If an interactive request can take longer and tolerate a queued response, evaluate asynchronous inference against its payload and latency requirements. The workload schedule and response contract determine the choice, not a single preference for one endpoint.
:::

:::warning Common pitfalls
- **Using `Converse` format with `toolConfig` in Bedrock batch inference.** Records containing `toolConfig` fail with a 400 error under `Converse` batch mode; switch to `InvokeModel` invocation type when batch jobs require tool definitions.
- **Trying to convert a SageMaker real-time endpoint to serverless.** Updating an instance-based real-time endpoint to serverless throws a `ValidationError`, and converting serverless to real-time is one-way.
- **Deploying GPU or VPC-isolated models on SageMaker Serverless Inference.** Both GPUs and VPC configurations are excluded on Serverless Inference; use real-time or asynchronous endpoints instead.
- **Spawning multiple workers inside a serverless container.** Unlike real-time containers, serverless containers should run one worker and load one copy of the model to stay within the 6 GB RAM ceiling.
- **Polling `GetModelInvocationJob` continuously for batch completion.** Frequent polling consumes compute and risks API throttling; trigger downstream steps from Amazon EventBridge events.
:::

:::exam-lens Exam focus
- Know that Bedrock batch inference reads and writes Amazon S3, rejects `toolConfig` on `Converse` jobs (requiring `InvokeModel` instead), does not run on provisioned models, and integrates with EventBridge for state changes.
- Know SageMaker Serverless Inference limits (1024 to 6144 MB RAM, 5 GB ephemeral storage, 10 GB container max, 200 max concurrency per endpoint, 500 or 1,000 Regional account concurrency, `OverheadLatency`, Provisioned Concurrency, and excluded features like GPUs and VPCs).
- Know SageMaker Asynchronous Inference specs (up to 1 GB payload via S3, up to 1 hour processing time, `AsyncInferenceConfig` in `CreateEndpointConfig`, `InvokeEndpointAsync`, SNS notifications, and autoscaling to zero).
:::

## Summary

- Bedrock batch inference processes huge prompt datasets asynchronously from S3 to S3 without endpoint management, and pairs with EventBridge to eliminate polling.
- SageMaker Serverless Inference scales CPU models down to zero during idle periods, using `OverheadLatency` to measure cold starts and Provisioned Concurrency to warm predictable bursts.
- SageMaker Asynchronous Inference handles up to 1 GB payloads and 1-hour runtimes on queued instances that can still scale to zero when idle.
- Matching payload size, execution time, GPU/VPC requirements, and latency tolerance prevents both real-time timeouts and wasted idle compute.
