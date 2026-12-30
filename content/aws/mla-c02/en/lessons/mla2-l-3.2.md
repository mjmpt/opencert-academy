---
id: mla2-l-3.2
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-3.2]
lang: en
title: "Scaling SageMaker AI endpoints, GPU workloads, and VPC networking"
summary: "Configure Application Auto Scaling target tracking, GPU-aware scaling and inference components, custom ECR inference containers, programmatic deployments, and VPC-isolated SageMaker AI endpoints."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/endpoint-auto-scaling.html
    title: "Automatic scaling of Amazon SageMaker AI models (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["automatic scaling"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/host-vpc.html
    title: "Give SageMaker AI Hosted Endpoints Access to Resources in Your Amazon VPC (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["vpcconfig"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/realtime-endpoints-deploy-models.html
    title: "Deploy models for real-time inference (Amazon SageMaker AI)"
    checked: 2026-12-30
    expect: ["deploy models for real-time inference"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Monday scaling outage on a GPU recommendation endpoint
A media streaming team runs a PyTorch video embedding model on an `ml.g5.2xlarge` real-time endpoint inside a private VPC. Monday morning traffic triples within four minutes, causing request queues to saturate GPU memory before new instances finish launching. Meanwhile, an attempt to enable VPC isolation on a second endpoint fails during deployment with an IP exhaustion error in one subnet, and a third team needs to deploy a custom Rust/ONNX runtime container built in CI.
:::

## Application Auto Scaling and target tracking metrics

SageMaker AI integrates with **AWS Application Auto Scaling** to dynamically adjust the instance count (`DesiredCapacity`) of a production variant or inference component. Configuring auto scaling requires two explicit API steps: registering the endpoint variant as a **scalable target** (`register-scalable-target` with `MinCapacity` and `MaxCapacity`), and attaching a **scaling policy** (`put-scaling-policy`).

Most production endpoints use a **target tracking scaling policy**, which works like a thermostat: Application Auto Scaling monitors a CloudWatch metric and adds or removes instances to keep the metric near `TargetValue`. Selecting the right metric determines whether scaling reacts fast enough without thrashing:

| Scaling metric | Namespace / source | Best workload fit | Watch out for |
|---|---|---|---|
| `SageMakerVariantInvocationsPerInstance` | Standard SageMaker AI metric | Uniform request latency (tabular, lightweight NLP) | Does not capture GPU saturation when payload complexity varies |
| `GPUUtilization` / `GPUMemoryUtilization` | SageMaker AI enhanced metrics | LLMs, vision models, multi-adapter GPU serving | Enable enhanced metrics and set target below saturation (for example, 65% to 75%) |
| `ApproximateBacklogSizePerInstance` | Asynchronous Inference metric | Queued async jobs with 0 minimum capacity | Pair with scale-to-zero policy (`MinCapacity: 0`) |
| `ConcurrentRequestsPerModel` / copy metrics | Inference components / MME | Multi-model or multi-component endpoints | Scale individual components rather than whole instances |

To handle rapid morning ramps while avoiding premature scale-in, tune two cooldown timers independently:

- **`ScaleOutCooldown`**: Keep short (for example, 60 to 120 seconds) so the endpoint can react quickly to sustained spikes, remembering that container startup and model download from Amazon S3 already add boot latency.
- **`ScaleInCooldown`**: Keep longer (for example, 300 to 900 seconds) to prevent flapping when traffic dips briefly between batches.
- **Step scaling**: When traffic jumps in predictable waves or requires aggressive multi-instance jumps on a sharp queue spike, attach a step scaling policy triggered by a CloudWatch alarm instead of relying solely on gradual target tracking.

:::exam-lens Load test before setting TargetValue
Never guess `SageMakerVariantInvocationsPerInstance` in production. Run a load test (or **SageMaker Inference Recommender**) against a single instance to find the maximum requests per minute before p99 latency degrades, then set `TargetValue` to roughly 60 to 70 percent of that saturation point so headroom covers the instance launch window.
:::

## Scaling GPU workloads and inference components

Scaling GPU-backed LLMs and multimodal models differs from scaling CPU microservices because model weights are large (often tens of gigabytes) and downloading them from S3 on every scale-out can take minutes. Three architectural practices stabilize GPU scaling:

1. **Inference components**: Instead of binding one model strictly to one instance type, SageMaker AI **inference components** let you deploy multiple models onto a shared pool of instances and assign explicit CPU, GPU, and accelerator allocations (`ComputeResourceRequirements`) per component. You can scale individual model copies independently (even down to zero copies for idle models) while keeping underlying GPU instances packed tightly.
2. **GPU partitioning and multi-adapter serving**: When smaller foundation models or LoRA adapters do not fill an entire GPU, partition GPUs or load lightweight adapter inference components dynamically on shared base weights so one GPU serves multiple tenants without duplicating the base model in VRAM.
3. **Pre-warming and scheduled scaling**: If traffic triples sharply at 08:00 every weekday, combine target tracking with an Application Auto Scaling **scheduled action** that raises `MinCapacity` 15 minutes earlier so GPU weights are loaded into VRAM before users arrive.

## Building custom containers and programmatic deployment

When your inference stack requires custom system libraries, specialized C++ runtimes, or an unsupported ML engine, you package a **Bring Your Own Container (BYOC)** image in **Amazon ECR**. SageMaker AI expects your container image to obey a strict HTTP contract:

- Listen on port **8080**.
- Respond `HTTP 200` on `GET /ping` for health checks (returning 200 only once the model is loaded and ready for traffic).
- Accept inference payloads on `POST /invocations` and return predictions within the invocation timeout.
- Read model artifacts mounted by SageMaker AI at `/opt/ml/model/` inside the container.

For teams using standard PyTorch, TensorFlow, or Hugging Face runtimes, extend the AWS Deep Learning Containers (DLC) or use the **SageMaker AI Python SDK (`ModelBuilder`)** or **Boto3** in CI/CD instead of writing raw web servers from scratch.

```python
import boto3

sm = boto3.client("sagemaker", region_name="us-east-1")
aas = boto3.client("application-autoscaling", region_name="us-east-1")

resource_id = "endpoint/video-embedder-prod/variant/primary"

# Register scalable target for the production variant
aas.register_scalable_target(
    ServiceNamespace="sagemaker",
    ResourceId=resource_id,
    ScalableDimension="sagemaker:variant:DesiredInstanceCount",
    MinCapacity=2,
    MaxCapacity=12,
)
```

In the CloudFormation workbench below, complete the target tracking scaling policy so the `video-embedder-prod` endpoint scales on `SageMakerVariantInvocationsPerInstance` with asymmetric cooldowns.

```oca-lab
{
  "id": "mla2-l-3-2-autoscaling-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "sagemaker-autoscaling.yaml",
  "title": "Configure a SageMaker AI target tracking scaling policy",
  "prompt": "Update sagemaker-autoscaling.yaml to set PredefinedMetricType to SageMakerVariantInvocationsPerInstance, TargetValue to 120, ScaleOutCooldown to 60, and ScaleInCooldown to 300.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services, Amazon SageMaker, and AWS are trademarks of Amazon Web Services, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "starter": "EndpointScalingPolicy:\n  Type: AWS::ApplicationAutoScaling::ScalingPolicy\n  Properties:\n    PolicyName: VideoEmbedderTargetTracking\n    PolicyType: TargetTrackingScaling\n    ScalingTargetId: !Ref EndpointScalableTarget\n    TargetTrackingScalingPolicyConfiguration:\n      TargetValue: TODO\n      ScaleInCooldown: TODO\n      ScaleOutCooldown: TODO\n      PredefinedMetricSpecification:\n        PredefinedMetricType: TODO\n",
  "hint": "Replace the four TODO placeholders with 120, 300, 60, and SageMakerVariantInvocationsPerInstance.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Replace every TODO placeholder with the required numeric target, cooldown seconds, or predefined metric name."
    }
  ],
  "tests": [
    {
      "name": "Sets TargetValue to 120",
      "mustMatch": "^ {6}TargetValue: +120(?: +#.*)? *\\r?$",
      "okMsg": "TargetValue set to 120 invocations per instance.",
      "failMsg": "Set TargetValue: 120 under TargetTrackingScalingPolicyConfiguration."
    },
    {
      "name": "Sets ScaleInCooldown to 300 and ScaleOutCooldown to 60",
      "mustMatch": "(?s)ScaleInCooldown: +300.*ScaleOutCooldown: +60|ScaleOutCooldown: +60.*ScaleInCooldown: +300",
      "okMsg": "Asymmetric cooldowns configured (fast scale-out, conservative scale-in).",
      "failMsg": "Set ScaleInCooldown: 300 and ScaleOutCooldown: 60."
    },
    {
      "name": "Uses SageMakerVariantInvocationsPerInstance predefined metric",
      "mustMatch": "^ {8}PredefinedMetricType: +SageMakerVariantInvocationsPerInstance(?: +#.*)? *\\r?$",
      "okMsg": "Predefined SageMaker invocations metric selected.",
      "failMsg": "Set PredefinedMetricType: SageMakerVariantInvocationsPerInstance."
    }
  ]
}
```

## Configuring SageMaker AI endpoints inside a private VPC

To prevent model containers from reaching the public internet while allowing them to query private databases, Redis caches, or internal feature stores, specify `VpcConfig` (`Subnets` and `SecurityGroupIds`) on `CreateModel` (or `EnableNetworkIsolation: true` when containers need zero outbound network access). SageMaker AI attaches Elastic Network Interfaces (ENIs) inside your VPC subnets to each model container.

Three VPC requirements catch teams during rollout:

1. **Multi-AZ subnet requirement**: AWS documentation mandates specifying **at least two subnets in different Availability Zones** in `VpcConfig`, even if your endpoint runs only a single hosting instance.
2. **Subnet IP address sizing**: Reserve enough private IPv4 addresses for maximum auto-scaled instance counts **plus** concurrent blue/green replacement fleets during deployments, plus ENIs for VPC endpoints.
3. **Private access to S3 and ECR**: Containers in isolated private subnets without a NAT gateway still need access to pull model artifacts from S3 and images from ECR, plus push metrics to CloudWatch. Create an **S3 Gateway VPC Endpoint** (and **Interface VPC Endpoints** for `com.amazonaws.<region>.ecr.api`, `ecr.dkr`, `logs`, and `sagemaker.runtime`) and attach restrictive endpoint policies.

:::warning Why a VPC-isolated endpoint fails to pull S3 model artifacts
Attaching `VpcConfig` to a SageMaker AI model strips default public internet routing from the model container. If your private subnets lack a NAT gateway and you have not associated an **Amazon S3 Gateway Endpoint** with those subnets' route tables, container startup fails when downloading `model.tar.gz` from S3.
:::

Returning to the Monday outage, the media streaming team fixes all three issues by adding a scheduled scale-out action ahead of the 08:00 traffic surge alongside a `TargetValue` set at 65 percent GPU utilization, expanding the private subnets to `/22` blocks across three AZs with an S3 Gateway Endpoint attached, and packaging the Rust/ONNX server with `/ping` and `/invocations` on port 8080.
