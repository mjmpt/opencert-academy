---
id: aip-l-2.2
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-2.2]
lang: en
title: "Foundation model deployment options and Bedrock service tiers"
summary: "Choosing between Amazon Bedrock endpoints, on-demand inference, Provisioned Throughput, custom model deployments, service tiers, and SageMaker AI real-time endpoints."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/endpoints.html
    title: "Inference endpoints supported by Amazon Bedrock"
    checked: 2026-12-06
    expect: ["underlying Mantle inference engine", "Cross-region inference"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
    title: "Increase model invocation capacity with Provisioned Throughput in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["Model Units", "commitment term"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/deploy-custom-model-on-demand.html
    title: "Deploy a custom model for on-demand inference"
    checked: 2026-12-06
    expect: ["CreateCustomModelDeployment API operation", "custom model deployment"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/realtime-endpoints.html
    title: "Real-time inference"
    checked: 2026-12-06
    expect: ["interactive, low latency requirements", "enhanced metrics for inference endpoints"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/service-tiers-inference.html
    title: "Service tiers for optimizing performance and cost"
    checked: 2026-12-06
    expect: ["Reserved, Priority, Standard, and Flex", "Priority tier requests"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise engineering group is launching three generative AI workloads in the same quarter: a customer-facing support assistant with strict latency targets, an internal ticket-routing system powered by a fine-tuned Amazon Nova Pro model with bursty daytime usage, and a proprietary open-weights model requiring custom GPU partitioning and container-level monitoring. Putting every workload on standard on-demand calls causes throttling during morning peaks, while buying fixed capacity for intermittent workloads wastes budget. The architect must choose the right Bedrock endpoint, capacity model, service tier, or SageMaker AI hosting option for each workload.
:::

## What you need to know

### Choosing between bedrock-runtime and bedrock-mantle endpoints

Amazon Bedrock exposes two inference endpoints: `bedrock-runtime.{region}.amazonaws.com` and `bedrock-mantle.{region}.api.aws`. Both run on the **underlying Mantle inference engine** and carry identical per-token pricing for the same model, so you choose based on required APIs and operational features rather than cost. You can even call both endpoints from the same application for different use cases.

Use **`bedrock-runtime`** (the recommended default for most new workloads) when you need:

- Bedrock-native `InvokeModel`, `Converse`, and `ConverseStream` APIs, as well as OpenAI-compatible Chat Completions and Responses APIs (via `/openai/v1` paths) and the Anthropic Messages API.
- Amazon Bedrock features available only on this endpoint, such as Guardrails, intelligent prompt routing, and **cross-region inference** (geographic and global profiles).
- Fixed per-account RPM and TPM quotas with usage attribution via IAM principal, per-request metadata tagging, and application inference profiles.

Note three key `bedrock-runtime` caveats for the OpenAI-compatible Responses API: calls are strictly synchronous (`background=true` fails with a 400 error), server-side and pre-configured tools are unavailable except web search for supported models, and naming an application inference profile as the target returns a 400 error (system-defined geographic and global cross-Region profiles still work normally).

Use **`bedrock-mantle`** (authorized via `bedrock-mantle:CreateInference`) when you need server-side or pre-configured tools, asynchronous long-running Responses requests (`background=true`), Projects and Workspaces for isolating workloads and attributing cost at the application level, or models available exclusively on `bedrock-mantle`. Instead of fixed per-account quotas, `bedrock-mantle` uses advanced scheduling and work-queueing for higher initial throughput limits, though requests may briefly queue while in-flight workloads finish. Both endpoints support AWS SigV4 and Bedrock API keys, and calling either from inside a VPC via PrivateLink interface endpoints avoids NAT gateway and internet gateway data egress charges.

### On-demand inference and custom model deployments

Standard on-demand inference charges per input and output token with no reserved compute. Previously, fine-tuned or imported custom models required Provisioned Throughput before you could invoke them. Amazon Bedrock now also supports **custom model deployment** for on-demand inference when the custom model was customized on or after 7/16/2025 or is an imported SageMaker AI-trained custom Amazon Nova model.

Current documented regional and base-model support is specific:

- **US East (N. Virginia):** Amazon Nova Lite, Amazon Nova 2 Lite, Amazon Nova Micro, and Amazon Nova Pro.
- **US West (Oregon):** Meta Llama 3.3 70B Instruct.

You deploy a custom model using the **`CreateCustomModelDeployment` API operation** (or CLI `aws bedrock create-custom-model-deployment`), passing a unique deployment name, the custom model ARN, optional description and tags, and an idempotency `clientRequestToken`. Once status reaches `Active`, pass the returned `customModelDeploymentArn` as the `modelId` parameter in inference calls. Deleting a deployment (`DeleteCustomModelDeployment`) is irreversible and stops on-demand inference for that endpoint without deleting the underlying custom model.

### Provisioned Throughput with Model Units

When a workload needs guaranteed throughput at a fixed hourly rate, or uses a custom model outside on-demand deployment eligibility, you purchase **Provisioned Throughput**. Pricing depends on three factors:

1. **The chosen model.** Custom model hourly pricing matches the base model it was customized from.
2. **The number of Model Units (MUs).** Each MU delivers a fixed capacity of input tokens processed per minute and output tokens generated per minute for that model.
3. **The commitment term.** You choose no commitment (deletable at any time), 1 month, or 6 months. Longer terms provide deeper hourly discounts, and you cannot delete a Provisioned Throughput before its commitment term expires. Billing continues until you delete the Provisioned Throughput.

### Bedrock service tiers: Reserved, Priority, Standard, and Flex

For base-model inference on Amazon Bedrock, four service tiers optimize cost, latency, and availability. You select a tier per request with the optional `"service_tier"` parameter (`"reserved"`, `"priority"`, `"default"`, or `"flex"`):

- **Reserved tier (`"reserved"`).** Targets 99.5% uptime for mission-critical applications using 1-month or 3-month commitments billed monthly per 1K TPM. You allocate separate input TPM (minimum 100,000) and output TPM (minimum 10,000), and excess traffic automatically overflows to the Standard tier. Reserved capacity is separate from your on-demand quota. When using prompt caching, TPM sizing must sum `InputTokenCount` and `CacheWriteInputTokens` in CloudWatch. Access requires working with your AWS account team, and billing continues until deleted with account manager assistance.
- **Priority tier (`"priority"`).** Delivers the fastest response times at a price premium over Standard without requiring prior reservation. **Priority tier requests** are prioritized ahead of Standard and Flex requests, making them well suited for customer-facing workflows that do not warrant 24/7 capacity reservations.
- **Standard tier (`"default"`, or omitted).** The default tier providing consistent performance for everyday generation, analysis, and document processing.
- **Flex tier (`"flex"`).** Offers discounted pricing for workloads that tolerate longer processing times, such as model evaluations, summarization, and agentic background tasks.

Priority, Standard, and Flex share your on-demand model quota. You can audit which tier served a request in the API response, AWS CloudTrail events, and CloudWatch metrics under `ModelId`, `ServiceTier`, and `ResolvedServiceTier` (which records the actual tier that handled the request, such as Standard overflow from Reserved).

### SageMaker AI real-time endpoints for custom hosting

When you need full infrastructure and container control beyond managed Bedrock hosting, **Amazon SageMaker AI real-time endpoints** serve workloads with **interactive, low latency requirements**. You deploy models to fully managed hosting instances that support automatic scaling, multi-instance pools, GPU partitioning, adapter inference components, online explainability with SageMaker Clarify, OpenAI-compatible APIs, and **enhanced metrics for inference endpoints** per instance and container.

## How it works in practice

For the fine-tuned Amazon Nova Pro ticket-routing model in `us-east-1`, the team deploys it on demand with `CreateCustomModelDeployment` instead of paying 24/7 Provisioned Throughput, and sets `"service_tier": "priority"` or `"flex"` on standard runtime requests depending on caller urgency. The following Python `boto3` example deploys a custom model for on-demand inference and invokes it with `bedrock-runtime`:

```python
import uuid
import boto3

REGION = "us-east-1"
CUSTOM_MODEL_ARN = "arn:aws:bedrock:us-east-1:111122223333:custom-model/nova-pro-tickets"

control_client = boto3.client("bedrock", region_name=REGION)
runtime_client = boto3.client("bedrock-runtime", region_name=REGION)

deployment = control_client.create_custom_model_deployment(
    modelDeploymentName="ticket-router-prod",
    modelArn=CUSTOM_MODEL_ARN,
    description="On-demand deployment for ticket classification",
    tags=[
        {"key": "Environment", "value": "Production"},
        {"key": "Project", "value": "TicketRouter"},
    ],
    clientRequestToken=f"deployment-{uuid.uuid4()}",
)

deployment_arn = deployment["customModelDeploymentArn"]
print(f"Created deployment: {deployment_arn}")

# Once status becomes Active, pass deployment_arn as modelId
response = runtime_client.converse(
    modelId=deployment_arn,
    messages=[
        {
            "role": "user",
            "content": [{"text": "Classify ticket: VPN drops every 10 minutes."}],
        }
    ],
)
print(response["output"]["message"]["content"][0]["text"])
```

The architect maps all three workloads as follows:

1. **Customer-facing support chat:** Use `bedrock-runtime` for Guardrails and cross-Region inference, choosing Priority tier (`"service_tier": "priority"`) for low-latency peaks or Reserved tier if 99.5% availability targets and consistent high TPM justify a 1-month or 3-month reservation.
2. **Fine-tuned Nova Pro ticket classifier:** Deploy with `CreateCustomModelDeployment` in `us-east-1` so you pay only per token during daytime spikes, avoiding idle hourly Model Unit charges.
3. **Proprietary open-weights model with GPU tuning:** Deploy on SageMaker AI real-time endpoints with instance autoscaling, GPU partitions, and enhanced container metrics.

### Model deployment options compared

| Option | Billing unit | Best fit | Key constraint or caveat |
|---|---|---|---|
| Bedrock On-Demand + Service Tiers | Per token (Standard, Priority premium, Flex discount) | Variable traffic and mixed latency SLAs | Priority, Standard, and Flex share on-demand quota |
| Bedrock Reserved Tier | Monthly per 1K TPM (1 or 3 months) | Mission-critical apps targeting 99.5% uptime | Min 100K input TPM and 10K output TPM; overflows to Standard |
| Custom Model On-Demand Deployment | Per token (no compute reservation) | Bursty custom Nova or Llama 3.3 70B workloads | Limited to `us-east-1` and `us-west-2` and eligible models |
| Bedrock Provisioned Throughput | Hourly per Model Unit (0, 1, or 6 months) | Steady high volume or ineligible custom models | Cannot delete before commitment ends; bills until deleted |
| SageMaker AI Real-Time Endpoint | Instance hours | Custom containers, GPU partitions, Clarify, adapters | You manage instance selection and scaling policies |

:::predict A nightly document job completes in a few minutes, but the development endpoint remains allocated all day and the team expects occasional spikes during business hours. Which deployment comparison should the architect make?
Compare on-demand billing with Provisioned Throughput using the expected utilization, required capacity, latency target, and service tier. An always-on allocation can cost more when idle, while on-demand can be a poor fit if the workload needs predictable capacity at a sustained rate. Validate the decision against the actual request pattern and the required endpoint behavior before moving production traffic.
:::
```oca-lab
{
  "id": "aip22-capacity-choice-v1",
  "type": "branch",
  "title": "Select an inference capacity plan",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A support classifier runs in short bursts, with long quiet periods and no fixed throughput commitment. Which initial plan matches that pattern?",
      "choices": [
        {
          "label": "Buy a fixed allocation before measuring demand.",
          "verdict": "avoid",
          "outcome": "The team may pay for capacity that sits unused.",
          "explain": "No sustained demand or throughput target has been established."
        },
        {
          "label": "Start with on-demand inference and measure the request pattern.",
          "verdict": "best",
          "outcome": "The team gets a baseline without reserving idle capacity.",
          "explain": "The workload is intermittent, so measured usage informs the next capacity decision.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Measurements now show steady high usage and a requirement for predictable capacity. What should the team evaluate next?",
      "choices": [
        {
          "label": "Keep the original plan without comparing capacity options.",
          "verdict": "avoid",
          "outcome": "The plan may miss the new predictability requirement.",
          "explain": "The measured workload and service objective have changed."
        },
        {
          "label": "Compare Provisioned Throughput and applicable service tiers against measured demand.",
          "verdict": "best",
          "outcome": "The decision uses observed load and the required service behavior.",
          "explain": "Capacity commitments and tiers should be assessed against sustained usage and latency needs."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Choosing `bedrock-mantle` expecting lower token rates.** Per-token pricing is identical on `bedrock-runtime` and `bedrock-mantle`; choose based on features such as Guardrails versus server-side tools and `background=true`.
- **Ignoring `CacheWriteInputTokens` when sizing Reserved tier.** Prompt caching write tokens count against your Reserved TPM reservation alongside `InputTokenCount`, causing unexpected Standard-tier overflow if omitted.
- **Sending application inference profile ARNs to the Responses API on `bedrock-runtime`.** That endpoint rejects application inference profiles with a 400 error on Responses API calls.
- **Deploying custom models on demand in unsupported Regions.** Custom model on-demand deployment is restricted to `us-east-1` (Nova models) and `us-west-2` (Llama 3.3 70B Instruct).
- **Purchasing committed Provisioned Throughput before measuring traffic.** A 1-month or 6-month commitment cannot be deleted early, and billing continues until deletion.
- **Overlooking `ResolvedServiceTier` in CloudWatch.** Monitoring only `ServiceTier` hides when Reserved traffic overflows to the Standard tier.
:::

:::exam-lens Exam focus
- Distinguish `bedrock-runtime` (InvokeModel, Converse, Guardrails, intelligent prompt routing, cross-Region profiles) from `bedrock-mantle` (server-side tools, `background=true` async Responses, Projects and Workspaces, work-queueing).
- Know the four Bedrock service tiers (`reserved`, `priority`, `default`, `flex`), Reserved minimums (100K input TPM, 10K output TPM, 99.5% uptime target, Standard overflow), and shared vs separate quotas.
- Know when custom models qualify for on-demand deployment (`CreateCustomModelDeployment`, `customModelDeploymentArn` as `modelId`) versus Provisioned Throughput (Model Units, 0/1/6-month commitments).
- Know when SageMaker AI real-time endpoints beat Bedrock managed hosting (GPU partitions, custom containers, adapter inference components, Clarify explainability, instance-level autoscaling).
:::

## Summary

- Both `bedrock-runtime` and `bedrock-mantle` share the Mantle engine and token pricing; pick the endpoint by API, Guardrails, cross-Region routing, or async/server-side tool requirements.
- Service tiers let you tune cost and latency per request (`priority` for speed, `default` for everyday work, `flex` for discounted batch-like tolerance) or reserve dedicated TPM (`reserved`).
- Custom model on-demand deployments remove fixed hourly charges for eligible Nova and Llama 3.3 70B models in `us-east-1` and `us-west-2`.
- Provisioned Throughput guarantees Model Unit capacity at hourly rates with optional 1-month or 6-month commitments.
- SageMaker AI real-time endpoints remain the right choice when you require custom containers, GPU partitioning, or instance-level autoscaling control.
