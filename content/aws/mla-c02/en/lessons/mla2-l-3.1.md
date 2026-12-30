---
id: mla2-l-3.1
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-3.1]
lang: en
title: "Choosing SageMaker AI hosting options for ML and AI inference"
summary: "Select between Amazon SageMaker AI real-time endpoints, Serverless Inference, Asynchronous Inference, and Batch Transform based on latency, payload size, traffic patterns, and execution duration."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/deploy-model.html
    title: "Deploy models for inference (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["deploy models for inference"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/realtime-endpoints.html
    title: "Real-time inference (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["real-time inference"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/serverless-endpoints.html
    title: "Deploy models with Amazon SageMaker Serverless Inference (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["serverless inference"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/async-inference.html
    title: "Asynchronous inference (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["asynchronous inference"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/batch-transform.html
    title: "Batch transform for inference with Amazon SageMaker AI (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["batch transform"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Four inference tickets in one release window
An insurance platform engineering team has four ML workloads moving from staging into production this week. A claims triage API requires sub-100 ms predictions continuously during business hours, an internal underwriting lookup runs only a few dozen times per week, a radiology document parser processes 250 MB PDF payloads that take four minutes per request, and a nightly actuarial scoring job runs predictions over 80 million policy rows stored in Amazon S3. Putting all four models on persistent GPU endpoints inflates monthly spend and triggers request timeouts on the document parser.
:::

## Matching SageMaker AI hosting modes to workload constraints

Amazon SageMaker AI separates model packaging from how compute serves predictions. After training or importing a model artifact and pairing it with a serving container image in a `CreateModel` definition, you choose one of four core hosting patterns: **real-time inference**, **Serverless Inference**, **Asynchronous Inference**, or **Batch Transform**. Each option trades persistent capacity, cold start behavior, payload ceilings, and invocation semantics to fit a specific operational profile.

| Hosting option | Latency profile | Max payload and timeout | Scale to zero | Typical use case |
|---|---|---|---|---|
| **Real-time inference** | Milliseconds, persistent endpoint | Standard real-time HTTP payload and 60 s invocation window | No (minimum 1 instance unless auto scaled to 0 with custom config) | Interactive APIs, fraud checks, low-latency chatbots |
| **Serverless Inference** | Milliseconds warm, cold starts when idle | Up to 4 MB payload, 60 s timeout, up to 6 GB memory | Yes (or warm via Provisioned Concurrency) | Intermittent traffic, dev/test, unpredictable bursts |
| **Asynchronous Inference** | Near real-time queued processing | Up to 1 GB S3 payload, up to 1 hour processing | Yes (scales down to 0 instances when queue is empty) | Large documents, audio/video frames, long model runs |
| **Batch Transform** | Offline batch throughput | Multi-GB or TB datasets read directly from Amazon S3 | Ephemeral job (instances terminate after job finishes) | Nightly scoring, dataset preprocessing, offline labeling |

:::exam-lens Read the payload size and timeout clues first
On MLA-C02 scenario questions, numbers quickly eliminate wrong hosting options. A single request larger than a few megabytes or taking several minutes rules out real-time and Serverless Inference. Those clues point directly to **Asynchronous Inference** (if clients submit individual queued requests via an endpoint) or **Batch Transform** (if all records already sit together in Amazon S3 for scheduled offline scoring without an endpoint).
:::

## Real-time endpoints for persistent low-latency APIs

**Real-time inference** provisions dedicated EC2 ML instances behind a fully managed HTTPS endpoint. Because the model container stays loaded in instance memory around the clock, incoming `InvokeEndpoint` calls avoid container startup delays and serve predictions with consistent millisecond latency. Real-time endpoints support CPU instances, GPU instances, AWS Inferentia accelerators, multiple production variants for traffic splitting, and OpenAI-compatible APIs for foundation models.

When deploying foundation models or custom PyTorch, TensorFlow, and XGBoost artifacts, real-time endpoints give you explicit control over instance storage volumes, health checks, and concurrency. You can also deploy models quickly from **Amazon SageMaker JumpStart** through Studio or code with the `ModelBuilder` class in the SageMaker AI Python SDK. The trade-off is billing continuity: you pay for provisioned instances whether traffic arrives or not, so idle overnight environments should either scale down or move to Serverless Inference.

## Serverless Inference and Provisioned Concurrency

**Amazon SageMaker Serverless Inference** runs model containers on managed compute without requiring you to select EC2 instance types or configure scaling policies. When requests stop arriving, Serverless Inference scales compute down to zero, so you pay only for the compute duration and data processed during active invocations. This fits internal dashboards, seasonal tools, and bursty APIs with long idle intervals.

Serverless endpoints carry strict resource boundaries. You configure memory between 1,024 MB and 6,144 MB (6 GB), and SageMaker AI allocates vCPUs proportionally to that memory setting. Serverless endpoints do not currently attach GPUs and incur a **cold start** latency penalty while downloading the model artifact and initializing the container after an idle period.

When a bursty workload cannot tolerate cold starts during predictable morning peaks, enable **Provisioned Concurrency** on the serverless endpoint configuration. Provisioned Concurrency keeps a specified number of concurrent execution environments initialized and warm, while still allowing automatic serverless scaling beyond that baseline when demand spikes.

:::warning Memory limits and container size in Serverless Inference
Before choosing Serverless Inference for a transformer model, verify both the model weight footprint and the uncompressed container image size. Because serverless endpoints cap memory at 6,144 MB and run on CPU-backed serverless compute, large multi-billion-parameter LLMs exceed memory limits and belong on GPU real-time endpoints or Amazon Bedrock instead.
:::

## Asynchronous Inference for large payloads and long runs

**Amazon SageMaker Asynchronous Inference** bridges interactive endpoints and offline batch jobs. Instead of holding an HTTP connection open while a model processes a 250 MB medical scan or a 10-minute audio file, the client uploads the input payload to Amazon S3 and calls `InvokeEndpointAsync` with the S3 URI. SageMaker AI places a pointer in an internal request queue, returns a tracking identifier and target S3 output location immediately, and schedules worker instances to process items from the queue.

Key operational capabilities make Asynchronous Inference distinct from real-time hosting:

- **Large payloads and long timeouts**: Supports input payloads up to **1 GB** and processing durations up to **1 hour** per request.
- **Scale to zero**: Integrates with Application Auto Scaling so `DesiredCapacity` drops to zero when the `ApproximateBacklogSizePerInstance` queue metric stays empty, eliminating idle instance charges.
- **Amazon SNS notifications**: Emits success or failure notifications to configured SNS topics so downstream microservices react as soon as results land in Amazon S3 without polling.

:::predict Predict before checking: what happens if a client sends a 50 MB image directly inside the request body to an Asynchronous Inference endpoint instead of staging it in Amazon S3?
The invocation fails. `InvokeEndpointAsync` requires the caller to store the input payload in Amazon S3 first and pass the `InputLocation` S3 URI in the API request. SageMaker AI reads the payload from S3 and writes the prediction output back to S3.
:::

## Batch Transform for offline datasets and preprocessing

**Batch Transform** runs inference over an entire dataset stored in Amazon S3 without creating a persistent endpoint. SageMaker AI launches the requested ML instances, splits S3 input files into mini-batches using `SplitType` (`Line`, `RecordIO`, `TFRecord`) and `BatchStrategy` (`MultiRecord` or `SingleRecord`), streams records to the container, writes predictions back to Amazon S3, and terminates all compute instances as soon as the job finishes.

Beyond nightly scoring of millions of records, Batch Transform handles two workflows that endpoint modes do not serve cleanly:

1. **Data preprocessing before training**: You can reuse a trained preprocessing container (such as a scikit-learn transformer) to clean noise or impute missing fields across raw S3 datasets.
2. **Joining inputs with predictions (`DataProcessing`)**: Using `InputFilter`, `OutputFilter`, and `JoinSource: Input`, Batch Transform can strip a customer ID column before sending features to the model, then join that customer ID back onto the prediction output file so analysts can trace every row without altering the model container.

The interactive decision tree below lets you walk through the four inference questions from the release ticket.

```oca-lab
{
  "id": "mla2-l-3-1-hosting-tree",
  "type": "branch",
  "title": "Select the right SageMaker AI inference mode",
  "prompt": "Evaluate latency, payload size, and traffic patterns to route each workload to the right SageMaker AI hosting option.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services, Amazon SageMaker, and AWS are trademarks of Amazon Web Services, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "start": "pattern",
  "nodes": {
    "pattern": {
      "prompt": "Ticket 1: A claims triage model scores incoming claims in under 80 ms continuously from 07:00 to 21:00, and needs GPU acceleration. How should you host it?",
      "choices": [
        {
          "label": "Deploy a SageMaker AI real-time inference endpoint on GPU instances",
          "next": "document_parser",
          "verdict": "best",
          "outcome": "Consistent low-latency GPU serving",
          "explain": "Real-time endpoints keep the model loaded in GPU memory for sub-100 ms responses without cold starts."
        },
        {
          "label": "Deploy SageMaker Serverless Inference with 6 GB memory",
          "verdict": "avoid",
          "outcome": "No GPU support and potential cold starts",
          "explain": "Serverless Inference runs CPU-only compute capped at 6 GB memory and introduces cold starts after idle gaps."
        }
      ]
    },
    "document_parser": {
      "prompt": "Ticket 2: A radiology parser receives 250 MB PDF payloads asynchronously from an API gateway and needs 4 minutes per document, with zero traffic overnight.",
      "choices": [
        {
          "label": "Configure Asynchronous Inference with S3 InputLocation and scale-to-zero auto scaling",
          "next": "batch_job",
          "verdict": "best",
          "outcome": "Handles 1 GB payloads and 1-hour runs",
          "explain": "Asynchronous Inference accepts S3 payloads up to 1 GB, allows up to 1 hour per request, notifies via SNS, and scales to zero when idle."
        },
        {
          "label": "Increase the real-time endpoint timeout to 5 minutes",
          "verdict": "avoid",
          "outcome": "Exceeds real-time limits",
          "explain": "Real-time endpoints enforce a 60-second invocation timeout and smaller synchronous payload limits."
        }
      ]
    },
    "batch_job": {
      "prompt": "Ticket 3: An actuarial job scores 80 million S3 rows overnight and must attach policy_id to every output row without modifying the XGBoost container.",
      "choices": [
        {
          "label": "Run a Batch Transform job with InputFilter, OutputFilter, and JoinSource set to Input",
          "verdict": "best",
          "outcome": "Ephemeral S3 scoring with joined keys",
          "explain": "Batch Transform processes multi-GB S3 datasets, joins input IDs back to predictions via DataProcessing, and shuts down compute after completion."
        },
        {
          "label": "Loop 80 million InvokeEndpointAsync calls from an EC2 instance",
          "verdict": "avoid",
          "outcome": "Unnecessary orchestration overhead",
          "explain": "Submitting millions of individual S3 pointers and async calls adds queue overhead when Batch Transform reads S3 splits natively."
        }
      ]
    }
  }
}
```

## Creating endpoints and batch jobs with the AWS CLI

The AWS CLI commands below illustrate the two-step distinction between configuring an Asynchronous Inference endpoint (`AsyncInferenceConfig`) and launching an ephemeral Batch Transform job (`create-transform-job`). Placeholder bucket names and account IDs are adapted from AWS SageMaker AI documentation.

```bash
# 1. Asynchronous Inference endpoint config with SNS notifications
aws sagemaker create-endpoint-config \
  --endpoint-config-name radiology-async-cfg-v1 \
  --production-variants '[{"VariantName":"primary","ModelName":"radiology-parser-v3","InitialInstanceCount":1,"InstanceType":"ml.g5.xlarge"}]' \
  --async-inference-config '{"OutputConfig":{"S3OutputPath":"s3://acme-ml-inference-out/radiology/","NotificationConfig":{"SuccessTopic":"arn:aws:sns:us-east-1:111122223333:radiology-success","ErrorTopic":"arn:aws:sns:us-east-1:111122223333:radiology-error"}},"ClientConfig":{"MaxConcurrentInvocationsPerInstance":2}}'

# 2. Batch Transform job joining policy_id from CSV input to predictions
aws sagemaker create-transform-job \
  --transform-job-name actuarial-nightly-20261230 \
  --model-name actuarial-xgb-v5 \
  --max-payload-in-mb 10 \
  --batch-strategy MultiRecord \
  --transform-input '{"DataSource":{"S3DataSource":{"S3DataType":"S3Prefix","S3Uri":"s3://acme-ml-batch/input/"}},"ContentType":"text/csv","SplitType":"Line"}' \
  --transform-output '{"S3OutputPath":"s3://acme-ml-batch/output/","AssembleWith":"Line"}' \
  --data-processing '{"InputFilter":"$[1:]","OutputFilter":"$[0,-1]","JoinSource":"Input"}' \
  --transform-resources '{"InstanceType":"ml.m5.2xlarge","InstanceCount":4}'
```

Notice how `--data-processing` in the Batch Transform job drops column zero (`policy_id`) before inference (`$[1:]`) and rejoins the input record with the output prediction (`$[0,-1]`, `JoinSource: Input`). Meanwhile, the Asynchronous Inference config sets `MaxConcurrentInvocationsPerInstance` to prevent memory exhaustion when large PDFs run concurrently on one `ml.g5.xlarge` node. Returning to the release tickets, assigning real-time GPU hosting to claims triage, Serverless Inference to the weekly lookup, Asynchronous Inference to radiology PDFs, and Batch Transform to nightly scoring resolves both timeouts and idle spend.
