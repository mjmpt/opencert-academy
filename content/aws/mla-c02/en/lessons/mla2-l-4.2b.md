---
id: mla2-l-4.2b
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-4.2]
lang: en
title: "Reducing FM inference, token, prompt caching, and vector storage costs"
summary: "Optimize foundation model production costs across On-Demand, Provisioned Throughput, and batch inference, apply Amazon Bedrock Prompt Caching, and control token, embedding, and vector database expenses."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
    title: "Prompt caching for faster model inference (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["prompt caching"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
    title: "Process multiple prompts with batch inference (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["batch inference"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
    title: "Retrieve data and generate AI responses with Amazon Bedrock Knowledge Bases (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["amazon bedrock knowledge bases"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/mlops-checklist/introduction.html
    title: "Evaluating your ML project with the MLOps checklist (AWS Prescriptive Guidance)"
    checked: 2026-12-30
    expect: ["mlops checklist"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Token and vector bills outpace model accuracy gains
A B2B contract-review SaaS routes every incoming support message and 30-page contract PDF to a flagship frontier model on Amazon Bedrock On-Demand. Because each turn re-sends the 18,000-token contract and a 2,500-token system prompt uncached, monthly input token spend skyrocketed while response latency crept upward. Simultaneously, an OpenSearch Serverless vector collection backing a 10-million-chunk archive scales to high OCU capacity solely from oversized raw 1536-dimensional embeddings and redundant re-indexing.
:::

## Choosing FM billing and capacity modes

Foundation model economics differ sharply from traditional tabular ML because billing depends on **token counts** (on-demand/batch) or **model units per hour** (Provisioned Throughput), and output tokens typically cost several times more per token than input tokens. Check current rates on the vendor pricing page and align each workload to the right Bedrock consumption mode:

| FM deployment option | Billing driver | Best traffic profile | Cost risk to avoid |
|---|---|---|---|
| **Bedrock On-Demand** | Per input and output token processed | Variable, bursty, or low-to-moderate volume | Re-sending huge uncached system prompts on every turn |
| **Bedrock Batch Inference** | Discounted per-token bulk S3 job | Asynchronous document labeling, nightly summaries | Formatting `toolConfig` with `Converse` (must use `InvokeModel`) |
| **Bedrock Provisioned Throughput** | Hourly commitment per Model Unit (MU) | High, steady baseline throughput or custom fine-tuned FMs | Committing Model Units for spiky workloads idle overnight |
| **Self-hosted FM on SageMaker AI** | Hourly ML GPU/Inferentia instances | Full container control, quantized open-weight FMs, high sustained utilization | Low GPU utilization on under-used dedicated endpoints |

## Slashing latency and input cost with Prompt Caching

When applications repeatedly send the same long instructions, tool definitions, few-shot examples, or uploaded reference documents across multiple queries, **Amazon Bedrock Prompt Caching** stores the pre-computed KV-cache prefix so subsequent turns reuse it instead of reprocessing those tokens from scratch.

Bedrock supports two prompt caching modes depending on model and API:

- **Implicit Prompt Caching**: Bedrock and supported models automatically detect and reuse matching prompt prefixes without requiring extra cache control markers in the API payload.
- **Explicit Prompt Caching**: You insert model-specific cache breakpoints (`cachePoint`) at the end of static prefix blocks (system prompt, tool schemas, or shared document context) when calling supported models via `Converse` or `InvokeModel`.

Three design rules maximize cache hit rates:

1. **Put static content first, dynamic content last**: Cache matching requires an **exact byte-for-byte prefix match**. Placing a current timestamp, `sessionId`, or user question *before* the 18,000-token contract breaks the prefix match on every request. Put system instructions and shared documents at the top, followed by `cachePoint`, and place the user's dynamic query at the very end.
2. **Meet minimum cacheable token thresholds**: Models enforce a minimum prefix length (commonly 1,024 or 2,048 tokens depending on the model) before caching activates; short 200-token prompts stay uncached.
3. **Reuse within the cache TTL window**: Cache entries persist for a short active window (typically 5 minutes, extended on hits for supported configurations), making prompt caching ideal for multi-turn document Q&A, coding assistants, and agent loops that issue multiple rapid turns over the same context.

:::exam-lens Spot prefix ordering mistakes in Prompt Caching scenarios
If a question states that an engineering team added `cachePoint` markers to a 10,000-token prompt yet sees 0 percent cache hits in CloudWatch, look at **prompt ordering**. Injecting per-request variables (timestamps, user names, or retrieved RAG chunks) *above* the static system prompt or `cachePoint` invalidates the entire prefix hash on every call.
:::

## Controlling token usage, model routing, and agent consumption

Beyond prompt caching, three runtime optimizations curb token inflation across chatbots and multi-step agents:

- **Model routing (cascading)**: Route simple intent classification, FAQ lookups, and structured extraction to fast, lightweight models (such as Amazon Nova Micro or Claude Haiku tiers) and escalate only complex multi-step reasoning to larger frontier models.
- **Prompt and tool response compression**: Trim verbose JSON boilerplate from action group Lambda outputs before returning observations to an agent loop, set explicit `maxTokens` limits, and use structured output schemas so models do not emit chatty prose around JSON fields.
- **Agent step budgets and observability**: Monitor **CloudWatch** and **AgentCore Observability** token metrics per `sessionId`. Cap maximum orchestration turns (`max_iterations`) so a confused agent stuck retrying a broken API does not burn hundreds of thousands of tokens in an unattended loop.

## Optimizing embedding computation and vector storage costs

RAG systems generate hidden infrastructure bills in two places: re-embedding unchanged documents and holding inflated vector indices in memory.

1. **Incremental ingestion only**: Never wipe and re-embed an entire Knowledge Base bucket on every update. Use Bedrock Knowledge Base incremental syncs (`StartIngestionJob`) so unchanged S3 objects keep existing embeddings via content hashing.
2. **Right-size chunking and embedding dimensions**: Splitting 1,000-page manuals into tiny 100-token chunks multiplies vector counts (and RAM/OCU demand) by 5x compared to well-tuned 400 to 500 token chunks. Where supported by models like Amazon Titan Text Embeddings V2 or Cohere Embed, test reduced embedding dimensions (for example, 512 or 256 instead of 1024/1536) or **binary/int8 vector quantization** in OpenSearch Serverless, which cuts vector RAM footprint dramatically with minimal recall loss.
3. **Lifecycle archiving and metadata partitioning**: Move obsolete document revisions out of active Knowledge Base prefixes so vector indices hold only current, searchable knowledge rather than multi-year cold archives.
4. **Semantic caching for repetitive queries**: When many end users ask identical high-frequency questions (such as common policy lookups or standard onboarding prompts), cache validated responses in **Amazon ElastiCache (Valkey/Redis)** or **DynamoDB** keyed by normalized query or semantic similarity above a strict threshold, avoiding repeated FM and Knowledge Base invocations altogether.

## Troubleshooting agent and FM cost anomalies

When monthly Bedrock or SageMaker AI inference costs jump unexpectedly, inspect three metrics before cutting model capability:

- **`InputTokenCount` vs. `CacheReadInputTokenCount`**: Confirms whether prompt caching prefixes are hitting as intended or busting on dynamic headers.
- **Tokens per `sessionId` in AgentCore Observability**: Identifies chatty agents entering multi-turn retry loops or pulling huge un-summarized API payloads into context.
- **Batch-eligible synchronous traffic**: Separates latency-sensitive interactive requests from bulk offline scoring jobs that should migrate to **Amazon Bedrock batch inference** or **SageMaker Batch Transform**.

```python
# Prompt ordering for high cache hit rate with Bedrock Converse API
messages = [
    {
        "role": "user",
        "content": [
            {"text": contract_document_text},     # Static 18k-token prefix FIRST
            {"cachePoint": {"type": "default"}},  # Breakpoint after static context
            {"text": user_question},              # Dynamic turn query LAST
        ],
    }
]
```

:::predict Predict before checking: an agent loop queries a customer history API that returns 120 raw audit log lines per turn and loops 6 times per ticket. How do you cut token usage by over 70 percent without changing the underlying foundation model?
Filter and aggregate the API response inside the Lambda/Gateway adapter so it returns only the 3 relevant summary fields instead of 120 raw log lines, and place the static tool schema and system prompt behind a `cachePoint` so turns 2 through 6 hit cached input tokens.
:::

Returning to the B2B contract-review SaaS, reordering prompts so static contract text precedes `cachePoint` slashes redundant prefill compute, routing simple triage to a lightweight model tier, shifting overnight bulk reviews to Bedrock Batch Inference, and adopting 512-dimensional quantized vectors with incremental Knowledge Base syncs brings token and OpenSearch Serverless costs back under budget.
