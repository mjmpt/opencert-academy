---
id: aip-l-4.1
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-4.1]
lang: en
title: "Cost optimization on Amazon Bedrock: token counting, caching, routing, batch, and distillation"
summary: "Reducing inference spend on Amazon Bedrock by counting input tokens before calling models, caching repeated prompt prefixes, routing prompts dynamically, running batch jobs, and distilling models."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/count-tokens.html
    title: "Monitor your token usage by counting tokens before running inference"
    checked: 2026-12-06
    expect: ["CountTokens API", "bedrock-mantle endpoint"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
    title: "Prompt caching for faster model inference"
    checked: 2026-12-06
    expect: ["Implicit Prompt Caching", "Explicit Prompt Caching"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
    title: "Process multiple prompts with batch inference"
    checked: 2026-12-06
    expect: ["InvokeModel or Converse API format", "provisioned models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-routing.html
    title: "Understanding intelligent prompt routing in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["default prompt routers", "response quality difference"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
    title: "Customize a model with distillation in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["teacher model", "invocation logs"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-management.html
    title: "Track usage and costs in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["Per-request metadata tagging", "CUR 2.0"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A SaaS customer-operations team runs three Amazon Bedrock workloads: an interactive support copilot that attaches a 3,500-token system prompt and tool catalog to every user turn, an overnight pipeline classifying 200,000 support tickets, and a query router that sends every English FAQ and complex troubleshooting question to the most expensive model in a family. Finance flags a sharp monthly cost increase driven by uncounted oversized inputs, full-rate reprocessing of identical prompt prefixes, synchronous real-time calls for overnight batch jobs, and over-provisioned model selection. You must apply Bedrock token counting, prompt caching, intelligent prompt routing, batch inference, and model distillation to cut inference costs while keeping per-prompt cost attribution intact.
:::

## What you need to know

### Estimating and attributing token costs before inference

Both input and output tokens drive inference charges and count against your per-minute and per-day quotas. The `CountTokens` API on `bedrock-runtime` computes the exact input token count a request would consume before you run inference, without incurring charges. Because tokenization differs across model families, always pass the target `modelId` alongside either an `invokeModel.body` JSON string or a `converse` object (`messages` and `system`). Callers require both `bedrock:CountTokens` and `bedrock:InvokeModel` IAM permissions.

One crucial boundary applies to Anthropic Claude models available on `bedrock-runtime` only through cross-Region inference (CRIS). Because those models have no Region-specific endpoint on `bedrock-runtime` for `CountTokens`, SDK calls to `count_tokens` fail with a validation error. Instead, send a SigV4-signed HTTP POST (`bedrock-mantle:CountTokens` scoped to a Project ARN) or an `x-api-key` request to `https://bedrock-mantle.<region>.api.aws/anthropic/v1/messages/count_tokens`. Note that the `bedrock-mantle` count endpoint validates request schemas strictly and rejects unsupported model fields with HTTP 400.

To verify whether cost optimizations actually lower per-call spend, pair token counting with Amazon Bedrock cost tracking. Native methods (IAM principal attribution, Application inference profiles, Projects, and Workspaces) report aggregated billed dollars per usage type per day in AWS Cost Explorer and CUR 2.0, while per-request metadata tagging records key-value tags per call in model invocation logs for granular token analysis.

### Reducing input token costs with prompt caching

Prompt caching lets supported models reuse long, repeated prompt prefixes rather than reprocessing them on every turn, cutting input token costs and response latency. Amazon Bedrock supports two modes:

- **Implicit Prompt Caching.** Bedrock and the model automatically attempt to reuse matching prompt prefixes without cache markers in your request. It is best effort, meaning identical prefixes do not guarantee a cache hit. Amazon Nova models offer implicit caching for text prompts without reporting cache usage fields or billing cache reads; OpenAI GPT-5.5 and earlier models automatically attempt to cache prefixes of 1,024 tokens or longer with no cache-write fee and discounted cache reads.
- **Explicit Prompt Caching.** You place cache checkpoints (`cachePoint` in `Converse`, `cache_control` on content blocks or top-level automatic caching for supported Claude models, or `prompt_cache_breakpoint` with `prompt_cache_options.mode` on OpenAI GPT-5.6 and later) to mark exact reusable boundaries.

For billed caching, tokens written to cache are charged at the model's cache-write rate (which can exceed the standard rate, such as 1.25x uncached input on OpenAI GPT-5.6+), cache hits are billed at the discounted cache-read rate, and remaining tokens pay standard input rates. In `Converse`, `inputTokens` reports only non-cached tokens, so total input tokens equal `inputTokens + cacheReadInputTokens + cacheWriteInputTokens`. In OpenAI Responses API responses, `input_tokens` already includes `cached_tokens` and `cache_write_tokens`. Cached tokens read from cache do not count against rate limits for Anthropic and OpenAI caching models.

Follow exact placement and TTL rules to avoid silent misses or errors:

- **Prefix order.** Checkpoints evaluate in the order `tools`, then `system`, then `messages`, and minimum token thresholds (512 to 4,096 tokens depending on model; maximum 20K tokens on Nova) apply cumulatively before each checkpoint. Changing `tools` invalidates cached `system` and `messages`. Up to 4 checkpoints (or 4 writes) are allowed per request, and Claude's lookback checks roughly 20 content blocks before a checkpoint.
- **TTL behavior.** Default TTL is 5 minutes (resetting on each hit) for Claude and Nova, and 30 minutes for GPT-5.6+ (`prompt_cache_options.ttl` set to `"30m"`) and Amazon Ergo-1.0. Supported Claude models accept `"ttl": "1h"`, which is ideal when follow-up turns arrive between 5 minutes and 1 hour apart; longer-TTL entries must always precede shorter-TTL entries, and sending `ttl` to a 5-minute-only model triggers `ValidationException`.
- **Endpoint restriction.** Prompt caching works only on on-demand endpoints, never with the batch inference API, and cache entries reside on the processing server (high-demand cross-Region routing can cause cache writes instead of reads).

### Intelligent prompt routing

Amazon Bedrock intelligent prompt routing exposes a single serverless endpoint that predicts response quality per incoming prompt and dynamically routes between two models in the same family (supported models in Amazon Nova and Meta Llama families, depending on Region). You can start immediately with Amazon Bedrock default prompt routers or create configured routers via `CreatePromptRouter` (`create-prompt-router` CLI) specifying `--models`, `--fallback-model`, and `--routing-criteria` (`responseQualityDifference`).

For example, if you set Amazon Nova Lite as the fallback model with a 10% response quality difference alongside Amazon Nova Pro, the router forwards a request to Nova Pro only when Nova Pro's predicted response quality exceeds Nova Lite's by more than 10%; otherwise, Nova Lite answers at lower cost. Keep three documented limitations in mind: intelligent prompt routing is optimized only for English prompts, cannot adapt dynamically to your application-specific performance data, and depends on initial training data for specialized domains.

### Batch inference for high-volume asynchronous workloads

When thousands of prompts do not need an immediate reply, batch inference processes JSONL input files stored in Amazon S3 asynchronously and writes output files back to S3 (with EventBridge notifications to avoid polling). You format records using either `InvokeModel` or `Converse`, and structured outputs work with both invocation types. Two constraints matter for design: batch inference is not supported for provisioned models, and batch jobs using the `Converse` invocation type do not support tool calling (`toolConfig` fails with HTTP 400; use the `InvokeModel` invocation type with model-native payloads if your batch job needs tool calling).

### Model distillation for smaller, faster, cheaper models

Model distillation transfers task-specific capability from a larger, higher-capability teacher model to a smaller, faster, more cost-efficient student model. Amazon Bedrock Model Distillation automates generating responses from the teacher model, optionally applying proprietary data synthesis techniques (which can expand the training dataset up to 15k prompt-response pairs, with synthetic teacher calls billed at the teacher model's on-demand rates), splitting into training and validation sets, and fine-tuning a private student model accessible only to your account.

You can supply `.jsonl` input prompts (optionally including golden prompt-response pairs) or reuse production CloudWatch Logs / S3 invocation logs filtered by `requestMetadata`. If you pull prompt-response pairs directly from invocation logs, Bedrock skips regenerating teacher responses (saving teacher inference cost), provided the teacher model specified in the distillation job matches the model recorded in the logs.

## How it works in practice

Before sending a support copilot request, the application checks input token volume with `count_tokens` (so oversized prompts are trimmed before billing), places a `cachePoint` immediately after the long static system instructions, and attaches `requestMetadata` so invocation logs capture per-workload token usage:

```python
import boto3
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"
TOKEN_BUDGET = 8000
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")

system_blocks = [
    {"text": "You are a support operations assistant. " * 250},
    {"cachePoint": {"type": "default"}},
]
messages = [
    {
        "role": "user",
        "content": [{"text": "Summarize refund eligibility for annual enterprise plans."}],
    }
]

count_resp = bedrock_runtime.count_tokens(
    modelId=MODEL_ID,
    input={"converse": {"system": system_blocks[:1], "messages": messages}},
)
if count_resp["inputTokens"] > TOKEN_BUDGET:
    raise ValueError(f"Prompt exceeds budget: {count_resp['inputTokens']} tokens")

try:
    response = bedrock_runtime.converse(
        modelId=MODEL_ID,
        system=system_blocks,
        messages=messages,
        requestMetadata={"workload": "support-copilot", "tier": "cached"},
    )
    usage = response["usage"]
    total_input = (
        usage["inputTokens"]
        + usage.get("cacheReadInputTokens", 0)
        + usage.get("cacheWriteInputTokens", 0)
    )
    print(f"Total input tokens: {total_input}, cached read: {usage.get('cacheReadInputTokens', 0)}")
except ClientError as err:
    print("Bedrock error:", err.response["Error"]["Message"])
```

Note that `count_tokens` receives the text block without `cachePoint`, and `total_input` sums uncached, cache-read, and cache-write counts because `Converse` reports only uncached tokens in `inputTokens`.

### Choosing the right Bedrock cost optimization lever

| Optimization lever | Cost reduction mechanism | Best workload fit | Key constraint |
|---|---|---|---|
| `CountTokens` | Prevents oversized inputs at zero API fee | Preflight prompt trimming and cost estimation | CRIS-only Claude models require `bedrock-mantle` endpoint |
| Prompt caching | Discounts repeated prefix reads and saves quota | Multi-turn chat, agents, repeated system/tools | On-demand only; minimum 512 to 4,096 prefix tokens |
| Intelligent prompt routing | Routes easy queries to cheaper in-family model | Mixed-complexity English prompts (Nova/Llama) | English only; selects between two models in one family |
| Batch inference | Asynchronous S3 processing for large datasets | Overnight classification and offline enrichment | No provisioned models; no `toolConfig` in `Converse` batch |
| Model distillation | Replaces large teacher with fine-tuned student | High-volume specialized tasks with narrow scope | Synthetic teacher data incurs on-demand teacher charges |

:::predict A support assistant has a repeated system prompt and tool definitions, but its latest `Converse` metrics show `inputTokens` falling while `cacheReadInputTokens` rises. Is the lower `inputTokens` value the full input volume?
No. For `Converse`, add `inputTokens`, `cacheReadInputTokens`, and `cacheWriteInputTokens` to account for the full input volume. Compare those values with latency and cost before changing the prompt layout, and keep stable content before request-specific messages so the reusable prefix remains cacheable.
:::

```oca-lab
{
  "id": "aip-l-4-1-prompt-cache-review",
  "type": "branch",
  "title": "Review prompt cache evidence",
  "prompt": "Use the request metrics and prompt layout to choose a measured caching response.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A support request repeats the same system instructions and tools, while metrics show cache reads. What should the administrator verify before estimating input volume?",
      "choices": [
        {
          "label": "Add inputTokens, cacheReadInputTokens, and cacheWriteInputTokens, then confirm stable content precedes variable messages.",
          "verdict": "best",
          "next": "second",
          "outcome": "The estimate includes cached input and preserves a reusable prefix",
          "explain": "Converse inputTokens excludes cached tokens, and changing earlier content can invalidate later cached content."
        },
        {
          "label": "Treat inputTokens as the complete request total and move user content to the front of the prompt.",
          "verdict": "avoid",
          "outcome": "The estimate omits cached tokens and weakens prefix reuse",
          "explain": "The metric excludes cache token counts, and variable content ahead of stable content can reduce cache reuse."
        }
      ]
    },
    "second": {
      "prompt": "After correcting the accounting, cache reads remain stable but a new deployment changed the tools block. What is the next check?",
      "choices": [
        {
          "label": "Assume the earlier cache hit rate applies because the request count is unchanged.",
          "verdict": "avoid",
          "outcome": "The conclusion ignores a prompt layout change",
          "explain": "Equal request counts do not show that the same content remained cacheable after tools changed."
        },
        {
          "label": "Review downstream system and message cache behavior after the tools change, then compare fresh metrics.",
          "verdict": "best",
          "outcome": "The review tests the affected cache sequence",
          "explain": "Changing tools can invalidate system and messages caches downstream, so the new layout needs fresh evidence."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Misreading `inputTokens` when prompt caching is active on `Converse`.** On `Converse`, `inputTokens` excludes cached tokens; always add `cacheReadInputTokens` and `cacheWriteInputTokens` to compute total input volume, whereas OpenAI Responses API `input_tokens` already includes both.
- **Putting variable content before static content or ordering TTLs backwards.** Modifying `tools` invalidates `system` and `messages` caches downstream, and placing a 5-minute TTL checkpoint before a 1-hour TTL checkpoint violates ordering rules.
- **Calling `count_tokens` on `bedrock-runtime` for CRIS-only Claude models.** Those models require an HTTP POST to `/anthropic/v1/messages/count_tokens` on `bedrock-mantle` using SigV4 or an API key.
- **Submitting `Converse` batch jobs that include `toolConfig`.** Batch jobs using the `Converse` invocation type reject `toolConfig` with HTTP 400; format tool-calling batch records using `InvokeModel` instead.
- **Expecting intelligent prompt routing to learn from live feedback.** Prompt routers rely on pre-trained quality prediction for English prompts and do not adjust routing decisions from your application-specific metrics.
:::

:::exam-lens Exam focus
- Know when to use `CountTokens` on `bedrock-runtime` versus `/anthropic/v1/messages/count_tokens` on `bedrock-mantle`, and remember `CountTokens` incurs no inference charge.
- Master Explicit Prompt Caching mechanics: `tools -> system -> messages` evaluation order, cumulative minimum token thresholds, 4-checkpoint maximum, TTL rules (`5m`, `1h`, `30m`), and why batch inference cannot use prompt caching.
- Understand how `responseQualityDifference` and fallback models work in intelligent prompt routing, plus its English-only and two-model single-family constraints.
- Recognize when Model Distillation can reuse existing prompt-response pairs from invocation logs (filtered by `requestMetadata`, matching teacher model) versus synthesizing new teacher outputs up to 15k pairs.
:::

## Summary

- `CountTokens` measures exact model-specific input tokens before inference without charge, using `bedrock-runtime` for standard models or `bedrock-mantle` for CRIS-only Claude models.
- Prompt caching lowers repeated prefix costs across `tools`, `system`, and `messages`, with careful attention to checkpoint minimums, TTL ordering, and API-specific token accounting.
- Intelligent prompt routing dynamically selects between two models in the same family using predicted response quality difference relative to a fallback model.
- Batch inference processes large S3 JSONL datasets asynchronously, while model distillation fine-tunes a smaller, cheaper private student model from teacher outputs or invocation logs.
- Combining preflight counting, caching, and `requestMetadata` lets teams verify savings in invocation logs alongside Cost Explorer and CUR 2.0.
