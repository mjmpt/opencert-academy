---
id: aip-l-2.4
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-2.4]
lang: en
title: "Calling foundation model APIs: InvokeModel, Converse, streaming, and token counting"
summary: "Choosing between InvokeModel and Converse, streaming responses, tuning inference parameters, enforcing structured outputs, and counting tokens on Amazon Bedrock."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-api.html
    title: "Inference using Invoke API"
    checked: 2026-12-06
    expect: ["bedrock-runtime endpoint only", "InvokeModel or InvokeModelWithResponseStream"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
    title: "Inference using Converse API"
    checked: 2026-12-06
    expect: ["Using the Converse API", "JSON Pointer paths"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
    title: "Influence response generation with inference parameters"
    checked: 2026-12-06
    expect: ["Randomness and diversity", "cumulative probability distribution"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/structured-output.html
    title: "Get validated JSON results from models"
    checked: 2026-12-06
    expect: ["JSON Schema output format", "12 optional properties"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/count-tokens.html
    title: "Monitor your token usage by counting tokens before running inference"
    checked: 2026-12-06
    expect: ["bedrock-mantle endpoint", "CountTokens API"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Your platform team is building an order triage service on Amazon Bedrock. An early prototype called `InvokeModel` directly with provider-specific payloads, hardcoded `temperature` settings, and regex parsing to pull JSON fields out of free-form model replies. Two problems surfaced in staging: switching to a second model family broke the request serializer and response parser, and malformed JSON forced expensive retries that ate into the team's tokens per minute quota. Product stakeholders also want live token streaming in the web console and a preflight token check so oversized tickets fail fast before billing occurs. You need to redesign the inference layer using Bedrock Runtime APIs that standardize multi-model calls, stream deltas cleanly, enforce schema-valid JSON, and count input tokens in advance.
:::

## What you need to know

### InvokeModel versus Converse

Both the Invoke API and the Converse API run exclusively on the `bedrock-runtime` endpoint. The Invoke API offers `InvokeModel` for synchronous single-prompt calls, `InvokeModelWithResponseStream` for streaming responses, and `StartAsyncInvoke` for asynchronous video generation. With `InvokeModel`, you pass a `modelId` (a base model ID, an inference profile ID or ARN, a Prompt management ARN, a Provisioned Throughput ARN, or a custom model's Provisioned Throughput ID) and a `body` string formatted in the target model's native JSON structure. Because every provider defines different payload keys for prompts, images, and parameters, changing models requires rewriting your serializer and response parser. Note that if you supply a Prompt management ARN in `modelId` on `InvokeModel`, any `body` field you pass is ignored.

The Converse API (`Converse` and `ConverseStream`) provides one consistent interface across all Amazon Bedrock models that support messages, allowing you to write application code once and switch models without changing payload schemas. Calling `Converse` requires `bedrock:InvokeModel` IAM permission, and calling `ConverseStream` requires `bedrock:InvokeModelWithResponseStream`. A Converse request takes `modelId`, `messages`, optional `system` instructions (`SystemContentBlock`), `inferenceConfig`, `additionalModelRequestFields`, `guardrailConfig`, `toolConfig`, `additionalModelResponseFieldPaths`, `requestMetadata` (key-value tags recorded in invocation logs), and `serviceTier` (`reserved`, `priority`, `default`, or `flex`). Each item in `messages` has a `role` (`user` or `assistant`) and a `content` array of `ContentBlock` objects supporting `text`, `image`, `document`, `video`, `cachePoint`, `guardContent`, `reasoningContent`, `toolUse`, and `toolResult`.

For multimodal `Converse` requests, AWS SDKs handle base64 encoding for raw `bytes` automatically, whereas Amazon Nova models also accept an `s3Location` URI (requiring `s3:GetObject` permission, plus `bucketOwner` for cross-account buckets). When sending a `document` block, you must specify `format` explicitly because Bedrock never infers format from `name` or an S3 URI extension, and you must include an accompanying `text` block. To defend against prompt injection through filenames, keep the document `name` neutral. Notice also that `Converse` normalizes responses into `output`, `stopReason`, `usage`, and `metrics`. If you still need provider-specific native fields such as Anthropic Claude's `stop_sequence`, pass JSON Pointer paths (RFC 6901) in `additionalModelResponseFieldPaths`, and Bedrock surfaces them in `additionalModelResponseFields`.

### Streaming with ConverseStream and InvokeModelWithResponseStream

Interactive chat and copilot interfaces should stream tokens rather than block until the full completion finishes. On the Python SDK (Boto3), `invoke_model_with_response_stream` yields raw JSON chunks whose internal schema varies by provider, whereas `converse_stream` emits a uniform sequence of typed events. Note that the AWS CLI does not support streaming operations.

In `ConverseStream`, the `stream` field emits events in a predictable order:

1. `messageStart` arrives once at the start with the assistant `role`.
2. For each content block, grouped by `contentBlockIndex`, the stream emits `contentBlockStart` (used for tool use), one or more `contentBlockDelta` events carrying incremental `text`, `reasoningContent`, or partial `toolUse` JSON, and a closing `contentBlockStop`.
3. `messageStop` arrives once with the `stopReason` (for example, `end_turn` or `max_tokens`).
4. `metadata` arrives last with final `usage` (`inputTokens`, `outputTokens`, `totalTokens`, and cache read/write counts when prompt caching is active) and `metrics` (`latencyMs`).

When streaming `reasoningContent`, remember to preserve the returned `signature` and send it back alongside all unmodified prior messages in multi-turn conversations, because changing earlier messages causes the subsequent `Converse` call to error.

### Inference parameters and model-specific fields

Inference parameters shape the probability distribution of the next token and bound output length. In `Converse`, common parameters sit in `inferenceConfig`: `temperature`, `topP`, `maxTokens`, and `stopSequences`. Lowering `temperature` steepens the probability mass function so the model favors higher-probability, more deterministic tokens; raising `temperature` flattens the distribution and increases diversity. `topP` restricts sampling to the smallest set of top candidates whose cumulative probability distribution reaches P percent (for example, `0.8` keeps the top 80%), so the candidate pool size shifts at every step.

Some models expose extra parameters not included in `inferenceConfig`, such as `top_k` (which fixes the candidate pool to the top K tokens regardless of probability distribution), length or repetition penalties, or minimum token counts. Pass those model-specific settings through `additionalModelRequestFields` in `Converse` (for example, `{"top_k": 200}`), or inside the native `body` when using `InvokeModel`. If you reference a Prompt management ARN in `Converse` or `ConverseStream`, you cannot pass `inferenceConfig`, `additionalModelRequestFields`, `system`, or `toolConfig` in the call because those settings belong to the stored prompt version; instead, pass `promptVariables` to fill placeholders.

### Structured outputs for validated JSON

Structured outputs guarantee that model responses conform to a JSON Schema Draft 2020-12 subset or a strict tool definition, eliminating fragile regex post-processing and retry loops. You enable JSON Schema output format with `outputConfig.textFormat` on `Converse` and `ConverseStream`, `output_config.format` on `InvokeModel` for Anthropic Claude (replacing the deprecated `output_format` field), or `response_format` on `InvokeModel` for open-weight models. For function calling, add `strict: true` to each tool specification so tool names and input arguments follow your schema. Structured outputs also work directly across Cross-Region inference and Batch inference, and with Anthropic Claude on the `bedrock-mantle` endpoint.

Production implementations must respect four documented constraints on structured outputs:

- **Strict object closure.** Every object in the schema must set `"additionalProperties": false`. Omitting it or setting any other value triggers an immediate HTTP 400 `ValidationException`.
- **Supported subset and regex rules.** Basic types (`object`, `array`, `string`, `integer`, `number`, `boolean`, `null`), `enum`, `const`, `anyOf`, `allOf` (with limits), internal `$ref`/`$defs`, string formats (`date-time`, `email`, `uuid`, and others), `minItems` (0 or 1), and `pattern` (without lookaround or backreferences) are supported. Recursive schemas, external `$ref`, `minimum`/`maximum`, `minLength`/`maxLength`, and enforced `default` values are not supported.
- **Complexity limits and compilation latency.** Schemas allow at most 12 optional properties (properties not listed in `required`, counted across all nested objects) and at most 16 union-typed properties (`type` arrays like `["string", "null"]` or `anyOf`). To model more than 12 nullable fields, put them in `required` with a nullable type array (up to 16). The first request using a new schema compiles a constrained-decoding grammar, which can take up to approximately 90 seconds before caching for 24 hours (encrypted with AWS-managed keys). Set your SDK client read timeout to at least 120 seconds so initial compilation does not time out.
- **Token budget and feature conflicts.** Set `maxTokens` (or `max_tokens`) high enough for the entire JSON payload; if generation stops with `max_tokens`, the JSON will be truncated. For Anthropic models, do not combine structured outputs with citations, which returns a 400 error.

### Token counting before inference

`CountTokens` on `bedrock-runtime` calculates the exact number of input tokens an `InvokeModel` or `Converse` request would consume before you send it, without incurring charges. Because tokenization strategies differ by model family, always pass the target `modelId` along with an `input` payload formatted either as `invokeModel.body` (a JSON string) or `converse` (a JSON object containing `messages` and optional `system` blocks). Callers need both `bedrock:CountTokens` and `bedrock:InvokeModel` IAM permissions. Use `CountTokens` to estimate request costs, trim prompts that approach context or quota ceilings, and plan TPM capacity.

One important edge case applies to Anthropic Claude models offered on `bedrock-runtime` exclusively through cross-Region inference (CRIS). Because those models have no Region-specific endpoint on `bedrock-runtime` for `CountTokens`, AWS SDK calls to `count_tokens` return a validation error. Instead, send a SigV4-signed HTTP POST or an API-key request (`x-api-key` header) to `https://bedrock-mantle.<region>.api.aws/anthropic/v1/messages/count_tokens`, which requires the `bedrock-mantle:CountTokens` IAM action scoped to an Amazon Bedrock Project resource (`arn:aws:bedrock-mantle:<region>:<account-id>:project/<project-name>`).

## How it works in practice

To standardize the order triage service, configure a `bedrock-runtime` Boto3 client with a 120-second read timeout to survive first-time grammar compilation. Before invoking the model, pass the `Converse` messages and system prompt to `count_tokens` to verify the ticket fits your token budget. Then call `converse` with `inferenceConfig` set for deterministic extraction and `outputConfig` enforcing `additionalProperties: false`:

```python
import json
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"

client_config = Config(read_timeout=120)
bedrock_runtime = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    config=client_config,
)

schema = {
    "type": "object",
    "properties": {
        "order_id": {"type": "string"},
        "priority": {"type": "string", "enum": ["low", "normal", "urgent"]},
        "summary": {"type": "string"},
    },
    "required": ["order_id", "priority", "summary"],
    "additionalProperties": False,
}

system_prompts = [
    {"text": "Extract structured triage fields from customer order tickets."}
]
messages = [
    {
        "role": "user",
        "content": [{"text": "Order ORD-4821 arrived damaged. Need replacement today."}],
    }
]

token_count = bedrock_runtime.count_tokens(
    modelId=MODEL_ID,
    input={"converse": {"messages": messages, "system": system_prompts}},
)
print(f"Estimated input tokens: {token_count['inputTokens']}")

try:
    response = bedrock_runtime.converse(
        modelId=MODEL_ID,
        system=system_prompts,
        messages=messages,
        inferenceConfig={"temperature": 0.0, "maxTokens": 512},
        outputConfig={
            "textFormat": {
                "type": "json_schema",
                "structure": {
                    "jsonSchema": {
                        "name": "order_triage",
                        "description": "Order triage extraction payload",
                        "schema": json.dumps(schema),
                    }
                },
            }
        },
    )
    print(response["output"]["message"]["content"][0]["text"])
    print("Stop reason:", response["stopReason"])
except ClientError as err:
    print("Bedrock error:", err.response["Error"]["Message"])
```

If the team later switches `MODEL_ID` to another supported model, no request or response parsing code needs to change. For interactive UI responses, swap `converse` for `converse_stream` and render `contentBlockDelta` text chunks as they arrive.

### Choosing the right Bedrock inference API

| Operation | Endpoint | Payload format | Best suited for |
|---|---|---|---|
| `InvokeModel` | `bedrock-runtime` | Model-native JSON `body` | Embeddings, image generation, or model-specific features |
| `InvokeModelWithResponseStream` | `bedrock-runtime` | Model-native JSON `body` | Streaming with provider-native chunk structures |
| `Converse` | `bedrock-runtime` | Unified `messages` and `system` | Portable multi-turn text, multimodal, tool use, and JSON schemas |
| `ConverseStream` | `bedrock-runtime` | Unified `messages` and `system` | Real-time streaming UIs across multiple model providers |
| `StartAsyncInvoke` | `bedrock-runtime` | Model-native async payload | Asynchronous video generation retrieved later |
| `CountTokens` | `bedrock-runtime` or `bedrock-mantle` | `invokeModel.body` or `converse` | Free preflight input token counting and prompt sizing |

:::predict During a staging change, the team switches from one supported model family to another and sees its response parser fail. The same service also needs live text in its console and machine-readable triage fields. Which API and output choices address these needs?
Use Converse for a shared message interface across supported models, and ConverseStream when the console needs incremental events. Request structured JSON with a schema that closes objects using additionalProperties set to false, and allow enough maxTokens for the complete payload. Count input tokens before inference when a preflight budget check is needed.
:::

:::warning Common pitfalls
- **Omitting `additionalProperties: false` in structured outputs.** Every JSON object in `outputConfig.textFormat` or `output_config.format` must explicitly set `additionalProperties` to `false`, or Bedrock rejects the request with a 400 `ValidationException`.
- **Using default SDK read timeouts for new schemas.** First-time grammar compilation can take up to about 90 seconds before caching for 24 hours, so short HTTP read timeouts fail initial requests.
- **Setting `maxTokens` too low on schema-constrained calls.** When generation hits `maxTokens` first, the response stops with `max_tokens` and returns truncated, unparseable JSON despite structured outputs being enabled.
- **Passing `inferenceConfig` with a Prompt management ARN.** When `modelId` points to a stored prompt in `Converse` or `ConverseStream`, `inferenceConfig`, `system`, `toolConfig`, and `additionalModelRequestFields` are disallowed.
- **Calling `bedrock-runtime` `CountTokens` on CRIS-only Claude models.** Models offered solely through cross-Region inference on `bedrock-runtime` fail validation on `count_tokens`; target the `bedrock-mantle` count tokens endpoint instead.
- **Mutating conversation history when using reasoning models.** Altering earlier messages invalidates the `reasoningText.signature` hash and causes subsequent `Converse` requests to fail.
:::

:::exam-lens Exam focus
- Know when to prefer `Converse` and `ConverseStream` over `InvokeModel` for multi-model portability, unified `usage` and `metrics`, and `additionalModelResponseFieldPaths` JSON Pointers.
- Know the `ConverseStream` event sequence (`messageStart`, `contentBlockStart`, `contentBlockDelta`, `contentBlockStop`, `messageStop`, `metadata`) and that AWS CLI does not support streaming.
- Know how `temperature`, `topP`, `topK` (via `additionalModelRequestFields`), `maxTokens`, and `stopSequences` alter next-token sampling and output length.
- Know structured outputs parameters (`outputConfig.textFormat`, `output_config.format`, `response_format`, `strict: true`), schema limits (12 optional, 16 union-typed, `additionalProperties: false`), and the 90-second initial compilation window.
- Know that `CountTokens` is free, requires both `bedrock:CountTokens` and `bedrock:InvokeModel`, and falls back to `bedrock-mantle` for CRIS-only Claude models.
:::

## Summary

- `InvokeModel` uses model-specific payloads, while `Converse` and `ConverseStream` standardize messages, system prompts, inference parameters, tools, and guardrails across providers.
- `ConverseStream` emits ordered events ending with `messageStop` and `metadata` carrying token usage and `latencyMs`.
- Use `inferenceConfig` for cross-model parameters (`temperature`, `topP`, `maxTokens`, `stopSequences`) and `additionalModelRequestFields` for provider-specific controls like `top_k`.
- Structured outputs guarantee JSON Schema Draft 2020-12 compliance and strict tool arguments when schemas stay within 12 optional properties, 16 union-typed fields, and `additionalProperties: false`.
- `CountTokens` estimates exact input token counts at zero inference cost on `bedrock-runtime`, or on `bedrock-mantle` for CRIS-only Anthropic Claude models.
