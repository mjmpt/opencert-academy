---
id: aip-l-1.3b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.3]
lang: en
title: "Processing multimodal input and formatting requests for Bedrock models"
summary: "Extracting structured signals with Bedrock Data Automation, Amazon Transcribe, and Amazon Comprehend, and formatting inference calls with Converse, InvokeModel, inference parameters, and structured outputs."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/bda.html
    title: "Transform unstructured data into meaningful insights using Amazon Bedrock Data Automation"
    checked: 2026-12-06
    expect: ["Bedrock Data Automation", "visual grounding"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/bda-how-it-works.html
    title: "How Bedrock Data Automation works"
    checked: 2026-12-06
    expect: ["InvokeDataAutomationAsync", "Custom output"]
  - url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
    title: "What is Amazon Transcribe?"
    checked: 2026-12-06
    expect: ["automatic speech recognition", "PII content redaction"]
  - url: https://docs.aws.amazon.com/comprehend/latest/dg/how-entities.html
    title: "Entities"
    checked: 2026-12-06
    expect: ["DetectEntities", "StartEntitiesDetectionJob"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
    title: "Inference using Converse API"
    checked: 2026-12-06
    expect: ["ConverseStream", "additionalModelRequestFields"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-api.html
    title: "Inference using Invoke API"
    checked: 2026-12-06
    expect: ["InvokeModelWithResponseStream", "StartAsyncInvoke"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
    title: "Influence response generation with inference parameters"
    checked: 2026-12-06
    expect: ["probability distribution", "Stop sequences"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/structured-output.html
    title: "Get validated JSON results from models"
    checked: 2026-12-06
    expect: ["outputConfig.textFormat", "additionalProperties"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An insurance claims platform ingests scanned PDF claim forms, damage photos, recorded customer phone calls, and free-text adjuster notes. Previously, the engineering team chained separate OCR scripts, custom regex parsers, and model-specific JSON wrappers, causing frequent parsing exceptions whenever they switched foundation models. A new architecture review mandates managed multimodal extraction before inference, a single conversation API that works across model providers, tuned generation controls, and strict JSON schema guarantees for downstream claims databases.
:::

## What you need to know

### Multimodal extraction with Bedrock Data Automation, Transcribe, and Comprehend

Unstructured enterprise inputs often require preprocessing before an FM request is assembled. Three AWS services handle distinct parts of this pipeline:

- **Amazon Bedrock Data Automation (BDA).** BDA transforms unstructured documents, images, video, and audio into structured data through one API-driven interface, removing the need to orchestrate separate extraction models. It provides built-in visual grounding and confidence scores to improve trustworthiness. BDA supports **standard output** (default summaries, audio transcriptions, and video scene summaries tuned via projects) and **custom output** (for documents, audio, and images only, using predefined catalog blueprints or custom blueprints that define exact fields to extract). You organize configurations in a BDA **project** and reference it in the `InvokeDataAutomationAsync` API call.
- **Amazon Transcribe.** When a workload centers on automatic speech recognition, Amazon Transcribe converts audio to text in real time (streaming) or from Amazon S3 (batch). It supports custom language models, multi-channel audio, speaker partitioning, and PII content redaction (with additional charges for redaction and custom models). It bills in 1-second increments with no minimum duration, and supports HIPAA eligibility with automatic PHI identification at no extra cost in all operating Regions, though batch and streaming availability varies by Region.
- **Amazon Comprehend entities.** To enrich text or transcripts with structured metadata before prompting, Amazon Comprehend detects predefined entities (`COMMERCIAL_ITEM`, `DATE`, `EVENT`, `LOCATION`, `ORGANIZATION`, `OTHER`, `PERSON`, `QUANTITY`, `TITLE`) using `DetectEntities`, `BatchDetectEntities`, or asynchronous `StartEntitiesDetectionJob`. Each entity includes a confidence `Score`, `Type`, `BeginOffset`, and `EndOffset`, allowing your pipeline to filter out low-confidence matches. Predefined entity calls require all documents in a batch to share the same primary language.

### Formatting requests with Converse vs InvokeModel

All single-turn and conversational runtime inference runs on the `bedrock-runtime` endpoint. You inspect model input/output modalities and streaming support via `GetFoundationModel` (`inputModalities`, `outputModalities`, `responseStreamingSupported`), and pass a base model ID, inference profile ID/ARN, Prompt management ARN, or Provisioned Throughput ARN in `modelId`.

The **Converse API** (`Converse` and `ConverseStream`, requiring `bedrock:InvokeModel` and `bedrock:InvokeModelWithResponseStream` IAM permissions) provides a consistent schema across all message-supporting Bedrock models, letting you switch providers without rewriting payload structures. A Converse request includes:

- **`messages` and `system`.** `messages` holds an array of `Message` objects alternating `role` (`user` or `assistant`) and an array of `ContentBlock` items: `text`, `image`, `document`, `video`, `cachePoint`, `guardContent`, `reasoningContent`, `toolUse`, and `toolResult`. `system` sets task instructions or persona. Note that Amazon Nova models accept an Amazon S3 URI (`s3Location` with optional `bucketOwner` for cross-account buckets) in image, document, and video blocks, whereas other models require raw `bytes` (automatically base64-encoded by AWS SDKs) and reject `s3Location` with a validation error. For `document` blocks, always include an accompanying `text` block and specify `format` (otherwise Bedrock throws `ValidationException`), and choose a neutral `name` because the `name` field is vulnerable to prompt injection.
- **Common and model-specific fields.** Base parameters sit in `inferenceConfig` (`maxTokens`, `stopSequences`, `temperature`, `topP`), while provider-specific options such as `top_k` go in `additionalModelRequestFields`. You can also attach `guardrailConfig`, `toolConfig`, `serviceTier`, `requestMetadata` for invocation log filtering, `additionalModelResponseFieldPaths` as JSON pointers, and `promptVariables` (when `modelId` references a Prompt management prompt, in which case `system`, `inferenceConfig`, `toolConfig`, and `additionalModelRequestFields` cannot be passed in the request).

The **Invoke API** (`InvokeModel`, `InvokeModelWithResponseStream`, and `StartAsyncInvoke` for asynchronous video generation) requires you to build the native `body` for each model family: for example, `inputText` and `textGenerationConfig` (`maxTokenCount`, `temperature`) for Amazon Titan Text Premier, `messages` and `max_tokens` for OpenAI GPT models, `taskType` and `imageGenerationConfig` for Amazon Titan Image Generator, or `inputText` and `embeddingTypes` for Amazon Titan Text Embeddings V2. Choose Converse for portable multi-turn and multimodal chat applications, and InvokeModel when targeting non-conversational modalities such as image generation, embeddings, or async video.

### Controlling generation with inference parameters

Inference parameters shape the next-token probability distribution or bound output length:

- **Temperature.** Modulates the probability distribution. Lower values steepen the distribution for more deterministic answers; higher values flatten it, increasing lower-probability token choices.
- **Top K.** Fixes the candidate pool size to the `K` most likely tokens regardless of probability spread (supported on select models via `additionalModelRequestFields` or native `body`).
- **Top P.** Selects dynamically from the smallest set of top tokens whose cumulative probability reaches `P`% (for example, `0.8` covers the top 80%).
- **Length controls.** Response length (`maxTokens` in Converse or `max_tokens`/`maxTokenCount` in native payloads), token penalties, and **Stop sequences**, which halt generation immediately after matching characters appear.

### Enforcing valid JSON with structured outputs

Prompt-based JSON formatting often causes retry loops when models add prose or omit required keys. Bedrock **structured outputs** constrain decoding to guarantee schema compliance across `Converse`, `ConverseStream`, `InvokeModel`, `InvokeModelWithResponseStream`, cross-Region inference, batch inference, and the Anthropic Messages API on `bedrock-mantle`. You enable it through JSON Schema output (`outputConfig.textFormat` on Converse, `output_config.format` for Anthropic Claude on InvokeModel since `output_format` is deprecated, or `response_format` for open-weight models) or strict tool use (`strict: true` inside tool definitions).

Bedrock validates schemas against a JSON Schema Draft 2020-12 subset and immediately rejects unsupported features with HTTP 400. Key rules and limits apply:

- **Mandatory object constraints.** Every object in the schema must set `"additionalProperties": false`, or Bedrock returns a 400 `ValidationException`. Recursive schemas, external `$ref` links, numerical bounds (`minimum`, `maximum`), string length bounds (`minLength`, `maxLength`), and regex lookarounds/backreferences are unsupported.
- **Complexity limits.** A schema allows at most **12 optional properties** total (properties omitted from `required`) and at most **16 union-typed properties** (such as `["string", "null"]` or `anyOf`). If you need more than 12 potentially absent fields, mark them `required` and make up to 16 nullable.
- **Grammar compilation and token budget.** The first request with a new schema takes up to approximately 90 seconds to compile a constrained grammar, so set your client read timeout to at least 120 seconds. Compiled grammars are cached encrypted for 24 hours. Always set `maxTokens` or `max_tokens` high enough for the full payload, because hitting the token cap produces truncated JSON even with structured outputs active. Structured outputs are also incompatible with citations on Anthropic models.

## How it works in practice

The claims team uses BDA projects for scanned claim packets and Amazon Transcribe plus Comprehend for recorded calls, then calls the Bedrock Converse API with `outputConfig.textFormat` to produce a guaranteed JSON claim record:

```json
{
  "system": [
    {
      "text": "Extract structured claim details from the adjuster note and attached PDF."
    }
  ],
  "messages": [
    {
      "role": "user",
      "content": [
        {
          "text": "Extract the claim summary and next action from this document."
        },
        {
          "document": {
            "format": "pdf",
            "name": "claim_packet_01",
            "source": {
              "s3Location": {
                "uri": "s3://amzn-s3-demo-bucket/claim.pdf",
                "bucketOwner": "111122223333"
              }
            }
          }
        }
      ]
    }
  ],
  "inferenceConfig": {
    "temperature": 0.2,
    "topP": 0.9,
    "maxTokens": 1500
  },
  "outputConfig": {
    "textFormat": {
      "type": "json_schema",
      "structure": {
        "jsonSchema": {
          "name": "claim_extraction",
          "description": "Extract validated claim fields",
          "schema": "{\"type\":\"object\",\"properties\":{\"claim_id\":{\"type\":\"string\"},\"summary\":{\"type\":\"string\"},\"next_steps\":{\"type\":\"string\"}},\"required\":[\"claim_id\",\"summary\",\"next_steps\"],\"additionalProperties\":false}"
        }
      }
    }
  }
}
```

Note that `s3Location` in `document` works with Amazon Nova models; if targeting other models, pass raw `bytes` instead.

### Comparing multimodal and inference options

| Capability | Primary API or field | Best use case | Key constraint |
|---|---|---|---|
| Bedrock Data Automation | `InvokeDataAutomationAsync` with projects | Multimodal documents, images, video, audio extraction | Custom blueprints apply to documents, audio, and images only |
| Amazon Transcribe + Comprehend | Streaming/batch ASR + `DetectEntities` | Dedicated speech transcripts, PII redaction, entity offsets | Comprehend batch calls require one language per batch |
| Converse API | `Converse`, `ConverseStream` | Portable multi-turn and multimodal chat across FMs | Drops native fields unless listed in `additionalModelResponseFieldPaths` |
| Invoke API | `InvokeModel`, `StartAsyncInvoke` | Embeddings, image generation, async video, native payloads | Request `body` schema differs per model provider |

:::predict An invoice extraction returns valid JSON, but the total field conflicts with the amount visible in the source page. Can the workflow mark it paid?
No. Valid JSON only confirms the response shape. Hold the payment action, retain the source reference, and route the discrepancy for verification before any financial state changes.
:::

Select processing steps from the information the next stage needs. For a recorded customer call, Transcribe can produce text that later analysis can inspect. Comprehend can identify supported language signals in text, while Bedrock Data Automation can extract structured information from supported multimodal documents. Keep the original source reference and transformation status alongside the extracted result so reviewers can return to the source when a field is unclear. Extraction confidence or a well-formed response does not guarantee that the value is correct for a business decision.

At inference time, use Converse when a consistent conversation interface across supported models is useful, and use InvokeModel when the provider-specific request shape is required. Validate inputs before sending them and validate structured outputs before storing or acting on them. A schema check catches missing or wrongly typed fields; it does not establish factual accuracy. Treat malformed output as a reviewable failure, preserve a safe retry policy, and avoid triggering downstream changes until the application has applied its business validation. Keep model parameters tied to the task and compare changes with the same representative input set.

```oca-lab
{
  "id": "aip13b-branch-01",
  "type": "branch",
  "title": "Review the operational decision",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A document extraction gives a schema-valid amount that differs from the source image. What should the application do?",
      "choices": [
        {
          "label": "Hold the downstream action and route the discrepancy for source review.",
          "verdict": "best",
          "outcome": "The source remains authoritative until verified.",
          "explain": "A valid structure does not prove the extracted value.",
          "next": "second"
        },
        {
          "label": "Accept the field because JSON validation passed.",
          "verdict": "avoid",
          "outcome": "An incorrect value could drive a business action.",
          "explain": "Schema checks validate shape, not factual accuracy."
        }
      ]
    },
    "second": {
      "prompt": "A corrected extraction is ready for inference. Which request path fits a common cross-model conversation interface?",
      "choices": [
        {
          "label": "Skip response checks because the model returned successfully.",
          "verdict": "avoid",
          "outcome": "Malformed or incomplete content can pass unnoticed.",
          "explain": "Successful invocation does not guarantee valid business data."
        },
        {
          "label": "Use Converse and validate the structured response before storage.",
          "verdict": "best",
          "outcome": "The application keeps a consistent request path and checks the result.",
          "explain": "Converse provides a unified interface across supported providers."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Passing `s3Location` to non-Nova models in Converse.** Only Amazon Nova models accept S3 URIs in `image`, `document`, and `video` content blocks; other models reject them with a validation error.
- **Omitting `format` or using untrusted filenames in `document` blocks.** Bedrock does not infer format from `name` or S3 extensions, and models can treat the `name` string as prompt instructions.
- **Forgetting `"additionalProperties": false` in structured outputs.** Omitting it on any nested object triggers a 400 `ValidationException`, and exceeding 12 optional properties fails during grammar compilation.
- **Leaving default SDK read timeouts on first structured output calls.** First-time grammar compilation can take about 90 seconds; set client read timeouts to at least 120 seconds.
- **Using custom BDA blueprints on video.** Standard output supports documents, images, video, and audio, whereas custom output blueprints support only documents, audio, and images.
:::

:::exam-lens Exam focus
- Know BDA standard versus custom output (blueprints, projects, `InvokeDataAutomationAsync`, visual grounding), Amazon Transcribe batch versus streaming and PII/PHI features, and Amazon Comprehend entity detection APIs and confidence scores.
- Know the structural differences between `Converse`/`ConverseStream` (uniform `messages`, `ContentBlock`, `inferenceConfig`, `additionalModelRequestFields`) and `InvokeModel`/`StartAsyncInvoke`.
- Know how `temperature`, `Top K`, `Top P`, and `stopSequences` alter token selection and output length.
- Know structured outputs configuration (`outputConfig.textFormat`, `output_config.format`, `response_format`, `strict: true`), Draft 2020-12 rules (`additionalProperties: false`, 12 optional / 16 union limits), and the 90-second compilation / 24-hour cache behavior.
:::

## Summary

- Bedrock Data Automation extracts structured standard or blueprint-driven custom outputs across multimodal files via `InvokeDataAutomationAsync`, while Transcribe and Comprehend handle specialized ASR, redaction, and entity offset extraction.
- The Converse API standardizes conversational and multimodal requests across Bedrock models, whereas `InvokeModel` targets model-native payloads, embeddings, images, and async video (`StartAsyncInvoke`).
- Inference parameters (`temperature`, `Top K`, `Top P`, `maxTokens`, `stopSequences`) balance determinism against diversity and control output boundaries.
- Structured outputs guarantee schema-compliant JSON and strict tool arguments when schemas enforce `additionalProperties: false`, stay within complexity limits, and allow sufficient compilation timeout and `maxTokens`.
