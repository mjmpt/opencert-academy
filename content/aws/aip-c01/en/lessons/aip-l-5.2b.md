---
id: aip-l-5.2b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-5.2]
lang: en
title: "Troubleshooting knowledge base retrieval, guardrails, and invocation logs"
summary: "Diagnosing retrieval chunking anomalies, testing knowledge base queries, inspecting guardrail trace violations, and auditing prompts with model invocation logs."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-test.html
    title: "Test your knowledge base with queries and responses"
    checked: 2026-12-06
    expect: ["AgenticRetrieveStream operation", "optional metadata filters"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
    title: "How content chunking works for knowledge bases"
    checked: 2026-12-06
    expect: ["child and parent chunks", "Breakpoint percentile threshold"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-test.html
    title: "Test your guardrail"
    checked: 2026-12-06
    expect: ["X-Amzn-Bedrock-Trace to ENABLED", "returned only for the last chunk"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
    title: "Monitor model invocation using CloudWatch Logs and Amazon S3"
    checked: 2026-12-06
    expect: ["CloudWatch Logs Insights", "up to 100 KB in size"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
After deploying a customer-facing knowledge base assistant on Amazon Bedrock, three quality bugs surface in production. First, queries targeting pricing tables return fewer chunks than the requested `numberOfResults`, and several PDF citations lack page numbers. Second, benign customer questions about billing disputes are unexpectedly blocked before reaching the model. Third, a subset of user requests triggers off-topic answers, and developers cannot see the exact prompt bodies sent to the model. You need to explain why chunking alters retrieved passages, test knowledge base retrieval independently, inspect guardrail traces to eliminate false positives, and enable model invocation logging to audit problematic prompts.
:::

## What you need to know

### Diagnosing wrong, merged, or missing retrieval chunks

Chunking and parsing rules directly shape what `Retrieve` returns. Default chunking splits text into roughly 300 tokens while preserving sentence boundaries, whereas fixed-size chunking lets you specify the maximum token limit and overlap percentage. Choosing no chunking treats each entire document as a single chunk, which requires pre-splitting files yourself and removes the ability to see page numbers in citations or filter by the `x-amz-bedrock-kb-document-page-number` metadata field.

Two documented behaviors often surprise teams when debugging missing or merged chunks:

- **Logical boundaries and table or figure expansion.** When a document is processed as markdown (a `.md` file, output from an advanced or foundation model parser, or converted HTML), the chunker honors logical boundaries such as pages and sections and will not merge across them even if you increase the token limit. If a parsed page contains a table or figure and the full page or table is 10,000 characters or fewer, Amazon Bedrock Knowledge Bases attaches that broader context to every chunk on the page. During retrieval, each matching chunk is replaced with the broader context, and chunks sharing that context collapse into a single result, returning fewer results than `numberOfResults`. Above 10,000 characters, no broader context is attached and only the matched chunk returns. To obtain chunk-level results for tables, choose no chunking and split the content in a custom transformation Lambda function.
- **Hierarchical, semantic, and multimodal chunking.** Hierarchical chunking nests child and parent chunks with defined overlap tokens; it retrieves precise child chunks and replaces them with broader parent chunks, which can also return fewer results than requested. Avoid hierarchical chunking with more than 8,000 combined tokens when using an S3 vector bucket, because broader context and parent chunks count against vector metadata size limits; define `AMAZON_BEDROCK_TEXT` and `AMAZON_BEDROCK_METADATA` as non-filterable metadata keys. Semantic chunking incurs extra foundation model cost and is tuned with maximum tokens, buffer size (neighboring sentences embedded together), and **Breakpoint percentile threshold** (higher thresholds require greater dissimilarity to split, creating fewer, larger chunks). For multimodal files, Nova multimodal embeddings chunk at the model level from 1 to 30 seconds (default 5 seconds, with video duration governing video files even when audio exists), while the Bedrock Data Automation (BDA) parser converts media to transcripts and scene summaries before applying standard text chunking.

### Testing knowledge base retrieval and query behavior

Isolate retrieval quality from model generation before rewriting system prompts. You can test a knowledge base by calling the `Retrieve` operation directly to inspect returned chunks, or by running query-and-generate tests to verify final answers built from those retrieved passages. During testing, attach optional metadata filters to restrict which source documents participate, and test a reranking model to push more relevant chunks to the top.

Testing options also depend on whether you run a customer-managed or an Amazon Bedrock Managed Knowledge Base. Managed knowledge bases support agentic retrieval through the `AgenticRetrieveStream` operation, which decomposes complex queries into sub-queries and iteratively retrieves relevant passages across your data sources.

### Investigating guardrail false positives with test windows and traces

When a guardrail blocks legitimate traffic, iterate on the working draft (`DRAFT`) before publishing a new immutable version. Changes to `DRAFT` or a newly created version never affect production applications until the application explicitly references that version identifier. In the console, open the Guardrails test window (or Text playground), choose `Working draft` or a saved version, select a model, run the prompt, review the violation count under **Guardrail check**, and select **View trace** to inspect the **Prompt** and **Model response** tabs.

For automated API tests on `InvokeModel`, `InvokeModelWithResponseStream`, or `Converse`, set `X-Amzn-Bedrock-Trace` to `ENABLED` alongside `X-Amzn-Bedrock-GuardrailIdentifier` and `X-Amzn-Bedrock-GuardrailVersion`, and include `"amazon-bedrock-guardrailConfig"` in the JSON request body. That object accepts `tagSuffix` for input tagging and `streamProcessingMode` (`SYNCHRONOUS` or `ASYNCHRONOUS`) for `InvokeModelWithResponseStream`. Amazon Bedrock rejects requests that enable a guardrail without `amazon-bedrock-guardrailConfig`, disable a guardrail while still sending `amazon-bedrock-guardrailConfig`, or use a `Content-Type` other than `application/json`. Note also that Cohere Command models allow only `num_generations` equal to 1 with a guardrail.

In the response, `amazon-bedrock-guardrailAction` reports `INTERVENED` or `NONE`, and `amazon-bedrock-trace.guardrail` details `modelOutput`, `input`, and `outputs`. Each assessment breaks down `topicPolicy.topics`, `contentPolicy.filters` (`type`, `confidence`, `filterStrength`, `action`), `wordPolicy` (`customWords` and `managedWordLists` such as `PROFANITY`), `sensitiveInformationPolicy` (`piiEntities` and `regexes` showing `BLOCKED` or `ANONYMIZED`), and `invocationMetrics` (`guardrailProcessingLatency`, `usage`, and `guardrailCoverage`). In `InvokeModelWithResponseStream`, the guardrail trace is returned only for the last chunk.

### Auditing prompts and responses with model invocation logging

Model invocation logging is disabled by default. Once enabled via the console or `PutModelInvocationLoggingConfiguration` (managed alongside `GetModelInvocationLoggingConfiguration` and `DeleteModelInvocationLoggingConfiguration`), it captures full requests, responses, and metadata for `Converse`, `ConverseStream`, `InvokeModel`, and `InvokeModelWithResponseStream` on the `bedrock-runtime` endpoint. Calls sent to `bedrock-mantle` are not captured by invocation logging. You can log any combination of Text, Image, Embedding, and Video modalities.

Logs can publish to CloudWatch Logs, Amazon S3, or both, provided the destinations reside in the same account and Region. CloudWatch Logs events and S3 gzipped JSON batches store JSON bodies up to 100 KB inline; binary payloads such as images or JSON bodies over 100 KB are uploaded as separate objects under the S3 data prefix with a reference in the log entry. S3 buckets require ACLs disabled so the bucket policy for `bedrock.amazonaws.com` (`s3:PutObject`, plus `kms:GenerateDataKey` when using SSE-KMS) takes effect, while CloudWatch Logs requires a service role granting `logs:CreateLogStream` and `logs:PutLogEvents`.

Every `ModelInvocationLog` record (`schemaVersion` `"1.0"`) includes `timestamp`, `requestId`, `operation`, `modelId`, `identity.arn`, optional caller-supplied `requestMetadata`, `input.inputBodyJson`, `input.inputTokenCount`, `output.outputBodyJson`, and `output.outputTokenCount`. Querying CloudWatch Logs Insights (grouping by `identity.arn` or filtering on token counts) or analyzing S3 objects with Amazon Athena exposes malformed prompts, missing context, or unexpected caller traffic.

## How it works in practice

To reproduce a guardrail false positive via `InvokeModel` and inspect a captured invocation log payload, send a JSON request body containing `amazon-bedrock-guardrailConfig` with `X-Amzn-Bedrock-Trace: ENABLED`, then parse the trace and log fields in Python:

```json
{
  "prompt": "Explain why my billing invoice shows two charges.",
  "amazon-bedrock-guardrailConfig": {
    "tagSuffix": "support-turn",
    "streamProcessingMode": "SYNCHRONOUS"
  }
}
```

Once the trace or `ModelInvocationLog` record arrives, a lightweight diagnostic script pinpoints which guardrail policy intervened and extracts the exact prompt body and caller identity from the log record:

```python
import json

trace_payload = {
    "amazon-bedrock-guardrailAction": "INTERVENED",
    "amazon-bedrock-trace": {
        "guardrail": {
            "input": {
                "gr-111122223333": {
                    "topicPolicy": {
                        "topics": [{"name": "billing-disputes", "type": "DENY", "action": "BLOCKED"}]
                    },
                    "contentPolicy": {"filters": []},
                    "invocationMetrics": {"guardrailProcessingLatency": 42},
                }
            }
        }
    },
}

log_entry = {
    "schemaType": "ModelInvocationLog",
    "schemaVersion": "1.0",
    "operation": "Converse",
    "modelId": "MODEL_ID",
    "identity": {"arn": "arn:aws:sts::111122223333:assumed-role/SupportApp/session-1"},
    "requestMetadata": {"environment": "production"},
    "input": {"inputContentType": "application/json", "inputBodyJson": {"messages": []}, "inputTokenCount": 25},
    "output": {"outputContentType": "application/json", "outputBodyJson": {}, "outputTokenCount": 150},
}

if trace_payload["amazon-bedrock-guardrailAction"] == "INTERVENED":
    guardrail_data = trace_payload["amazon-bedrock-trace"]["guardrail"]["input"]["gr-111122223333"]
    print("Blocked topics:", guardrail_data["topicPolicy"]["topics"])
    print("Latency ms:", guardrail_data["invocationMetrics"]["guardrailProcessingLatency"])

print("Caller:", log_entry["identity"]["arn"], "Input tokens:", log_entry["input"]["inputTokenCount"])
```

### Troubleshooting retrieval, guardrail, and logging symptoms

| Observed symptom | Likely cause | How to confirm | Recommended fix |
|---|---|---|---|
| Fewer chunks returned than `numberOfResults` | Broader context for parsed tables or parent replacement in hierarchical chunking | Inspect chunk lengths and markdown or parser settings | Use no chunking plus a custom transformation Lambda for chunk-level tables |
| Missing page numbers in citations | No chunking selected, disabling `x-amz-bedrock-kb-document-page-number` | Check data source chunking configuration | Switch to default, fixed-size, hierarchical, or semantic chunking |
| False positive guardrail block | Overly broad denied topic, content filter strength, or managed word list | Set `X-Amzn-Bedrock-Trace` to `ENABLED` and inspect `amazon-bedrock-trace` | Refine topic definitions, lower filter strength, and test in `DRAFT` |
| Missing `ModelInvocationLog` payloads | Calls hit `bedrock-mantle` or bodies exceed 100 KB without S3 delivery | Check endpoint name and `GetModelInvocationLoggingConfiguration` | Log `bedrock-runtime` calls and add an S3 destination in the same Region |

:::predict A knowledge base query requests ten results but returns fewer, and the returned chunks include broader context from parsed tables. What should the operator check before treating this as a retrieval failure?
Inspect the chunk contents and parsing behavior for shared broader context. Parsed tables or figures can return context that combines overlapping material, reducing the count of distinct results even when the requested result limit is higher.
:::

:::warning Common pitfalls
- **Assuming `Retrieve` always returns `numberOfResults` items.** Shared broader context on parsed tables or figures and parent-chunk replacement in hierarchical chunking merge duplicate contexts into single results.
- **Using hierarchical chunking with high token counts on S3 vector buckets.** Combined chunks over 8,000 tokens can hit vector metadata limits unless you keep sizes down and set `AMAZON_BEDROCK_TEXT` and `AMAZON_BEDROCK_METADATA` as non-filterable keys.
- **Sending `amazon-bedrock-guardrailConfig` when the guardrail is disabled.** Passing the config field without an active guardrail, omitting it when enabled, or using non-JSON `Content-Type` triggers request errors.
- **Expecting streaming guardrail traces on early chunks.** For `InvokeModelWithResponseStream`, `amazon-bedrock-trace` appears only on the final chunk.
- **Querying CloudWatch Logs for calls sent to `bedrock-mantle` or images over 100 KB.** Invocation logging only captures `bedrock-runtime` operations, and payloads above 100 KB or binary images require an S3 destination.
:::

:::exam-lens Exam focus
- Know why parsed markdown tables or figures (up to 10,000 characters) and hierarchical child-to-parent replacement reduce returned result counts, and why no chunking removes `x-amz-bedrock-kb-document-page-number`.
- Know how to test retrieval separately with `Retrieve`, reranking, metadata filters, and `AgenticRetrieveStream` for managed knowledge bases.
- Know the guardrail trace headers (`X-Amzn-Bedrock-Trace: ENABLED`), `amazon-bedrock-guardrailConfig` rules, and `amazon-bedrock-trace` structure (`topicPolicy`, `contentPolicy`, `wordPolicy`, `sensitiveInformationPolicy`, `invocationMetrics`).
- Know the `bedrock-runtime` scope, 100 KB CloudWatch Logs inline cap, S3 ACL and KMS requirements, and `ModelInvocationLog` fields (`identity.arn`, `requestMetadata`, `inputBodyJson`, `inputTokenCount`).
:::

## Summary

- Test retrieval directly with `Retrieve`, metadata filters, and rerankers, or `AgenticRetrieveStream` on managed knowledge bases, before tuning generation prompts.
- Account for markdown table context attachment (up to 10,000 characters), hierarchical parent replacement, and `no chunking` metadata trade-offs when chunks seem missing.
- Test guardrail changes in `DRAFT` using `X-Amzn-Bedrock-Trace: ENABLED` and inspect `amazon-bedrock-trace` policies and `invocationMetrics` to resolve false positives.
- Enable `bedrock-runtime` model invocation logging to CloudWatch Logs and same-Region S3, then query `ModelInvocationLog` records to audit prompts and token usage.
