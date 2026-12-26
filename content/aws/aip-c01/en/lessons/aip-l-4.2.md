---
id: aip-l-4.2
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-4.2]
lang: en
title: "Application performance: latency optimization, streaming, caching, and scaling throughput"
summary: "Lowering response latency and scaling throughput on Amazon Bedrock using latency-optimized inference, ConverseStream, prompt caching, cross-Region inference, and token-aware retry handling."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/latency-optimized-inference.html
    title: "Optimize model inference for latency"
    checked: 2026-12-06
    expect: ["Latency-optimized inference for foundation models", "Standard latency rates"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
    title: "Inference using Converse API"
    checked: 2026-12-06
    expect: ["ConverseStream response", "ContentBlockDeltaEvent events"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
    title: "Prompt caching for faster model inference"
    checked: 2026-12-06
    expect: ["Time To Live", "cache checkpoints"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/scaling-throughput-best-practices.html
    title: "Scaling and throughput best practices"
    checked: 2026-12-06
    expect: ["bedrock-mantle endpoint", "exponential backoff with random jitter"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
    title: "Route model inference requests across AWS Regions with cross-Region inference"
    checked: 2026-12-06
    expect: ["Geographic Cross-Region Inference", "Global Cross-Region Inference"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A real-time agent-assist copilot on Amazon Bedrock exhibits two production bottlenecks during morning peak hours. First, agents wait several seconds before any text appears on screen because the backend blocks on synchronous responses and reprocesses a 3,000-token policy prompt every turn. Second, single-Region traffic bursts trigger HTTP 429 and 503 errors, while an overly aggressive retry loop and oversized `max_tokens` values on `bedrock-mantle` exhaust available throughput capacity even faster. You must reduce time to first token and scale throughput cleanly using latency-optimized inference, `ConverseStream`, prompt caching, cross-Region inference, and token-aware concurrency controls.
:::

## What you need to know

### Latency-optimized inference

Amazon Bedrock offers latency-optimized inference (in preview) for selected models to deliver faster response times without fine-tuning or sacrificing accuracy. You opt in per request by passing `"performanceConfig": {"latency": "optimized"}` (`"standard"` is the default). Currently, latency-optimized inference is supported through cross-Region inference profiles for Amazon Nova Pro (`us-east-1`, `us-east-2`, and `us-west-2`), Anthropic Claude 3.5 Haiku (`us-east-2` and `us-west-2`), Meta Llama 3.1 70B Instruct (`us-east-2` and `us-west-2`), and Meta Llama 3.1 405B Instruct (`us-east-2`).

Two automatic fallback rules protect availability: once your account reaches its latency-optimization usage quota for a model, Bedrock attempts to serve requests at standard latency and bills them at Standard latency rates; and for Meta Llama 3.1 405B, requests exceeding 11K total input plus output tokens automatically fall back to standard mode. You can audit served latency configurations in API responses, AWS CloudTrail logs, and CloudWatch under `"model-id+latency-optimized"`.

### Streaming responses with ConverseStream

Blocking on complete generations degrades user-perceived responsiveness on long answers. Calling `ConverseStream` (requiring `bedrock:InvokeModelWithResponseStream` permission) streams output progressively through the `stream` field, cutting time to first visible token. Events arrive in a deterministic sequence:

1. `messageStart` once with the assistant `role`.
2. For each content block keyed by `contentBlockIndex`: `contentBlockStart` (for tool use), one or more `contentBlockDelta` events carrying incremental `text`, `reasoningContent` (with a `signature` you must preserve unmodified across turns), or partial `toolUse` JSON, followed by `contentBlockStop`.
3. `messageStop` once with `stopReason`.
4. `metadata` once at the end carrying `metrics` (`latencyMs`) and final `usage` (`inputTokens`, `outputTokens`, `totalTokens`, plus `cacheReadInputTokens` and `cacheWriteInputTokens` when prompt caching is active).

### Prompt caching for lower latency

Beyond lowering input token cost, prompt caching eliminates redundant prefix computation so models start generating faster on long repeated contexts (such as system instructions, tool catalogs, and reference documents). To maximize latency gains, avoid subtle cache misses:

- **Server affinity and cross-Region inference.** Cache entries are stored on the server that handled the write request. When you combine prompt caching with cross-Region inference during high demand, routing to a different Region or server creates cache writes instead of reads, reducing latency savings.
- **Concurrency races.** Identical requests sent before the first request begins generating its response each write a new cache entry instead of reading one.
- **TTL alignment.** Each cache hit resets the Time To Live (5 minutes default on Claude/Nova, optional `"1h"` on supported Claude models, 30 minutes on GPT-5.6+ and Amazon Ergo-1.0). Selecting `"1h"` preserves warm prefixes for latency-sensitive follow-ups spaced more than 5 minutes apart, and keeping stable `tools` and `system` blocks ahead of `messages` prevents prefix invalidation.

### Scaling throughput across Bedrock endpoints and handling errors

Throughput management differs fundamentally between Amazon Bedrock's two inference endpoints:

- **`bedrock-runtime`.** Uses combined per-model, per-Region input and output token quotas (with model-specific output token burndown rates) plus RPM quotas on some models. Only `bedrock-runtime` supports batch inference, Provisioned Throughput, and custom inference profiles.
- **`bedrock-mantle`.** Enforces no RPM quotas and uses separate input-TPM and output-TPM quotas for models with published limits. Crucially, on admission, `bedrock-mantle` counts actual input tokens plus the entire requested `max_tokens` value against input capacity, replenishing unused tokens only after completion. Leaving `max_tokens` artificially high needlessly throttles concurrency.

Treat quotas as upper bounds rather than guaranteed capacity. When errors occur, distinguish HTTP status codes and API error types carefully:

- **HTTP 429.** Inspect the API error type (`ThrottlingException`, rate-limit errors, or `ModelNotReadyException`). On `bedrock-mantle`, check separate input/output TPM and `max_tokens`; on `bedrock-runtime`, check combined token quotas and RPM.
- **HTTP 503.** Temporary high demand or capacity constraint (not an account quota breach). Retry with exponential backoff and jitter; if persistent, halt traffic ramps, reduce concurrency, and evaluate cross-Region inference.
- **HTTP 529 (`overloaded_error`).** Temporary serving capacity constraint. Honor any `Retry-After` header and add random jitter so workers do not synchronize retries.

Configure bounded retries (for example, 6 total attempts: `Config(retries={"total_max_attempts": 6, "mode": "standard"})` in Boto3, or `max_retries=5` in the OpenAI and Anthropic SDKs), size read timeouts above the model's maximum inference duration to avoid duplicate retries, ramp traffic one step at a time using token-aware client rate limiters and bounded queues (never RPM alone), and offload asynchronous or non-urgent traffic to batch inference or the `flex` service tier.

### Cross-Region inference for throughput and resilience

Cross-Region inference routes requests across multiple Regions over AWS's encrypted network (never the public internet), expanding effective capacity beyond a single Region without requiring manual Region enablement or incurring routing surcharges (billing uses the caller Region's rate). Choose between two profile types based on compliance and cost:

- **Geographic Cross-Region Inference.** Keeps processing inside defined boundaries (such as US, EU, or APAC) at standard pricing, requiring SCPs to allow all destination Regions in the profile.
- **Global Cross-Region Inference.** Routes across all supported commercial Regions worldwide for maximum capacity and approximately 10% cost savings, requiring SCPs to allow `"aws:RequestedRegion": "unspecified"`.

CloudTrail logs all cross-Region requests in your source Region with `additionalEventData.inferenceRegion` identifying where inference ran. Remember that inference profiles do not support Provisioned Throughput.

## How it works in practice

The following Python example configures a `bedrock-runtime` client with a bounded 6-attempt retry budget and an explicit read timeout, targets a cross-Region inference profile `MODEL_ID`, enables `performanceConfig={"latency": "optimized"}`, and streams `contentBlockDelta` text events via `converse_stream` while capturing final `latencyMs`:

```python
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"

client_config = Config(
    read_timeout=120,
    retries={"total_max_attempts": 6, "mode": "standard"},
)
bedrock_runtime = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    config=client_config,
)

system_prompts = [
    {"text": "You are a concise customer support copilot."},
]
messages = [
    {
        "role": "user",
        "content": [{"text": "List three steps to reset multi-factor authentication."}],
    }
]

try:
    response = bedrock_runtime.converse_stream(
        modelId=MODEL_ID,
        system=system_prompts,
        messages=messages,
        inferenceConfig={"maxTokens": 300, "temperature": 0.2},
        performanceConfig={"latency": "optimized"},
    )
    for event in response["stream"]:
        if "contentBlockDelta" in event:
            text_chunk = event["contentBlockDelta"]["delta"].get("text", "")
            print(text_chunk, end="", flush=True)
        elif "metadata" in event:
            latency_ms = event["metadata"]["metrics"]["latencyMs"]
            print(f"\nLatency ms: {latency_ms}")
except ClientError as err:
    print("Stream error:", err.response["Error"]["Message"])
```

Setting `maxTokens` to `300` instead of an oversized ceiling keeps token reservations tight, while `converse_stream` renders the first delta immediately rather than blocking for the full completion.

### Choosing the right performance optimization technique

| Technique | Primary metric improved | Scope or requirement | Key trade-off |
|---|---|---|---|
| `performanceConfig` (`optimized`) | End-to-end response latency | Preview; select CRIS models and Regions | Falls back to Standard on quota or >11K tokens (Llama 405B) |
| `ConverseStream` | Time to first token | Requires `InvokeModelWithResponseStream` | Client must assemble deltas and handle `metadata` at end |
| Prompt caching | Prefix processing latency and input cost | Static prefix before dynamic input | High-demand CRIS routing or parallel bursts can miss cache |
| Geographic CRIS | Multi-Region throughput within boundary | US, EU, or APAC profiles; SCP allows destinations | Standard Regional pricing; no Provisioned Throughput |
| Global CRIS | Global capacity plus ~10% savings | Commercial Regions; SCP allows `unspecified` | Data processed in any commercial Region worldwide |

:::predict A request queue is below its requests-per-minute limit, yet large prompts and high `max_tokens` settings are causing admission failures on `bedrock-mantle`. Which limit should the team investigate first?
Investigate token admission and concurrency, including the combined reservation of input tokens plus `max_tokens`. Apply a realistic output ceiling, track token volume, and use bounded backoff with jitter for transient capacity responses instead of increasing an RPM-only limit.
:::

```oca-lab
{
  "id": "aip-l-4-2-token-capacity-review",
  "type": "branch",
  "title": "Review inference capacity signals",
  "prompt": "Choose a capacity response using the documented token reservation and request evidence.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A bedrock-mantle queue is under its RPM ceiling, but long prompts and oversized max_tokens values coincide with admission failures. What should the operator check?",
      "choices": [
        {
          "label": "Raise the RPM ceiling while keeping the maximum output reservation unchanged.",
          "verdict": "avoid",
          "outcome": "The change does not address the observed constraint",
          "explain": "The recorded failure is consistent with token reservation pressure even though request rate is below its limit."
        },
        {
          "label": "Measure token volume and reserved input tokens plus max_tokens, then set a realistic output ceiling.",
          "verdict": "best",
          "next": "second",
          "outcome": "The investigation matches the admission signal",
          "explain": "RPM alone does not capture token admission, and inflated output ceilings reserve capacity before generation."
        }
      ]
    },
    "second": {
      "prompt": "The output ceiling is now realistic, but a short burst still receives transient 503 responses. What is a controlled follow-up?",
      "choices": [
        {
          "label": "Retry each failure immediately until the request succeeds.",
          "verdict": "avoid",
          "outcome": "The retry pattern can amplify the capacity pressure",
          "explain": "Immediate repeated retries can synchronize callers and add load during a transient service constraint."
        },
        {
          "label": "Use bounded retries with backoff and jitter, honor Retry-After when present, and observe token-aware queue depth.",
          "verdict": "best",
          "outcome": "Retries are paced and capacity evidence remains visible",
          "explain": "Bounded jittered retries avoid synchronized bursts while token-aware queue monitoring tracks the relevant workload."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Setting `max_tokens` to the model maximum on `bedrock-mantle`.** Because admission checks reserve `input tokens + max_tokens`, inflated limits starve concurrent capacity before unused tokens replenish.
- **Using RPM-only rate limiters.** Workloads with identical requests per minute can differ dramatically in token volume; always enforce token-aware concurrency and queue bounds.
- **Retrying 503 or 529 errors aggressively without backoff or jitter.** Synchronized retry storms amplify capacity constraints; honor `Retry-After` headers, add random jitter, and cap total attempts.
- **Assuming Global CRIS works under strict Region-locked SCPs.** Global cross-Region inference requires permitting `"aws:RequestedRegion": "unspecified"` in SCPs, whereas Geographic CRIS requires allowing each destination Region in the profile.
- **Expecting Provisioned Throughput on an inference profile.** Cross-Region inference profiles and Provisioned Throughput are separate mechanisms; inference profiles do not support Provisioned Throughput.
:::

:::exam-lens Exam focus
- Know how `performanceConfig: {"latency": "optimized"}` behaves on quota exhaustion (falls back to Standard and bills at Standard rates) and the 11K token limit on Meta Llama 3.1 405B.
- Understand `ConverseStream` event ordering (`messageStart`, `contentBlockStart`, `contentBlockDelta`, `contentBlockStop`, `messageStop`, `metadata`) and where `latencyMs` and cache token metrics appear.
- Contrast `bedrock-runtime` quotas (combined tokens plus optional RPM) with `bedrock-mantle` quotas (separate input/output TPM, `max_tokens` admission reservation, no RPM).
- Compare Geographic CRIS (data residency, standard cost) versus Global CRIS (worldwide routing, ~10% savings, `unspecified` SCP rule, `additionalEventData.inferenceRegion` in CloudTrail).
:::

## Summary

- Latency-optimized inference reduces response times via `performanceConfig` on supported CRIS models, falling back to Standard mode when quotas or token thresholds are exceeded.
- `ConverseStream` cuts perceived latency by streaming `contentBlockDelta` events immediately and reporting `usage` and `latencyMs` in the closing `metadata` event.
- Prompt caching accelerates repeated long prefixes when static `tools` and `system` blocks precede dynamic messages and server affinity is preserved.
- Resilient throughput scaling combines token-aware rate limiting, tight `max_tokens` bounds, exponential backoff with jitter on 429/503/529 responses, and gradual traffic ramps.
- Geographic and Global cross-Region inference profiles expand capacity over AWS's private network while balancing data-residency compliance against cost savings.
