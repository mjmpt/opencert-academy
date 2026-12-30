---
id: mla2-l-2.1b
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-2.1]
lang: en
title: "RAG architecture patterns, fine-tuning strategies, and latency/cost tradeoffs"
summary: "Decide between prompt engineering, Retrieval Augmented Generation patterns, continued pre-training, and supervised fine-tuning while balancing token cost, throughput, and response latency."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
    title: "Retrieve data and generate AI responses with Amazon Bedrock Knowledge Bases (AWS)"
    checked: 2026-12-30
    expect: ["Amazon Bedrock Knowledge Bases"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
    title: "Customize your model in Amazon Bedrock (AWS)"
    checked: 2026-12-30
    expect: ["Customize your model to improve its performance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Stale knowledge and ballooning token bills
A global software vendor builds an internal support assistant by pasting 30 pages of release notes into every user prompt on a flagship foundation model. Answer quality degrades as release notes update hourly, time-to-first-token exceeds 4.5 seconds, and input token costs spike. Moving volatile facts into Retrieval Augmented Generation (RAG) and deciding carefully when fine-tuning is actually warranted fixes accuracy, latency, and unit economics together.
:::

## Choosing between prompting, RAG, and fine-tuning

The single most common generative AI design mistake is using fine-tuning to memorize rapidly changing facts, or using massive prompt stuffing instead of retrieval. Always progress up the customization ladder from lowest effort to highest complexity only when evidence shows the simpler tier falls short:

1. **Prompt engineering (zero-shot, few-shot, chain-of-thought, structured outputs)**: Adjust system instructions, add 3 to 5 representative input-output examples (few-shot), and enforce JSON/tool schemas. Costs zero training compute and updates instantly. Use **Amazon Bedrock Prompt Management** and **Prompt Caching** when a large static system prompt or shared reference block repeats across thousands of requests, cutting both input token cost and latency.
2. **Retrieval Augmented Generation (RAG)**: Connects an FM at query time to external, up-to-date, access-controlled proprietary knowledge (Amazon Bedrock Knowledge Bases over OpenSearch Serverless, Aurora `pgvector`, S3 Vectors, or Amazon Kendra). Use RAG whenever answers depend on **dynamic, auditable, or permission-scoped facts** (product manuals, HR policies, ticket histories, live inventory) where citations matter.
3. **Supervised fine-tuning (SFT)**: Updates model weights using curated labeled prompt-completion pairs. Fine-tuning excels at teaching **consistent output format, terse domain style, classification accuracy, or specific API calling habits**, and enables a smaller, faster model to match a larger model's domain quality. Fine-tuning does **not** keep volatile facts current and does not prevent hallucinations on unseen data.
4. **Continued pre-training (CPT)**: Trains on large volumes of unlabeled domain text so the model learns specialized terminology (for example, genomics, legal codes, or proprietary telco telemetry) before downstream SFT or RAG.

| Approach | Best solved problem | Handles daily data updates | Citation and ACL support | Relative cost and effort |
|---|---|---|---|---|
| **Prompt engineering + caching** | Task framing, tone, few-shot format | Instant for small rules | N/A (prompt context only) | Lowest effort; ongoing token cost |
| **RAG (Bedrock Knowledge Bases)** | Grounded Q&A over private/volatile docs | Yes (incremental vector sync) | Yes (source URIs and metadata ACLs) | Low-moderate setup; retrieval + token cost |
| **Supervised fine-tuning** | Strict formatting, domain style, smaller student accuracy | No (requires retraining cycle) | No | Moderate-high labeling and training cost |
| **Continued pre-training** | Deep specialized vocabulary/domain syntax | No | No | Highest data volume and compute cost |

:::exam-lens Facts belong in RAG; behavior and format belong in fine-tuning
On MLA-C02, if a scenario requires **frequently updated product docs, source citations, or per-department access filtering**, choose **RAG (Amazon Bedrock Knowledge Bases)** rather than fine-tuning. Choose **fine-tuning** when prompt examples cannot fit all edge cases or when you want a smaller, cheaper model to adopt a strict response schema or domain tone reliably.
:::

## Selecting RAG architecture patterns

Not every RAG workflow fits a single vector-only top-k lookup. Match the retrieval architecture to the user query pattern:

- **Standard naive / vector RAG**: Embeds user query, fetches top-k chunks via cosine similarity, and inserts chunks into the FM prompt. Works well for general prose Q&A, but misses exact part numbers, error codes (`ERR_4092`), or rare acronyms.
- **Hybrid RAG (semantic + BM25 lexical search)**: Combines dense vector similarity with keyword/BM25 scoring (supported natively in Amazon OpenSearch Service and S3 Vectors). Essential for technical support, legal citations, and SKUs where exact token matches matter alongside meaning.
- **Metadata-filtered and ACL-scoped RAG**: Applies pre-filters (`effective_year >= 2026`, `region == "eu"`, `group_id IN user_groups`) before returning chunks so unauthorized or obsolete documents never reach the prompt context.
- **Query reformulation and reranking (Advanced RAG)**: Rewrites conversational follow-up queries using conversation history, generates multiple sub-queries (HyDE or query decomposition), retrieves a wider candidate pool (for example, `k = 25`), and passes candidates through a cross-encoder **reranker** (such as Cohere Rerank or Amazon Bedrock Rerank) to pass only the top 5 highest-precision chunks into the FM prompt.
- **Structured / GraphRAG and SQL-augmented RAG**: Combines vector retrieval over unstructured text with **Amazon Neptune Analytics** (GraphRAG linking entities across multi-hop relationships) or text-to-SQL over **Amazon Redshift / Athena** when questions ask for exact aggregations (`COUNT`, `SUM`, `AVG`) that chunked text retrieval cannot compute accurately.

:::warning Why chunked RAG fails "how many" aggregation questions
Vector similarity retrieves the top-k *most relevant paragraphs*, not an entire database table. Asking a vector RAG assistant "How many open P1 tickets did team Alpha close in Q4?" returns only 5 sample tickets and leads the FM to guess or miscount. Route quantitative queries via tool use to **Athena, Redshift, or RDS SQL** (or structured data retrieval), reserving vector RAG for qualitative text lookup.
:::

## Balancing performance, latency, and cost

Engineering production AI systems means optimizing three competing variables simultaneously: output quality, user-perceived latency (time-to-first-token and total generation duration), and cost per 1,000 requests.

Key levers to reduce latency and cost without sacrificing accuracy include:

1. **Streaming responses (`converse_stream`)**: Stream tokens immediately to the UI so users read the first words in ~300 ms even if a full 400-token explanation takes 3 seconds.
2. **Model routing (cascading)**: Route simple classification, greeting, and FAQ lookups to a fast lightweight model (such as Nova Micro or Claude Haiku), escalating only multi-step reasoning or low-confidence cases to a larger frontier model.
3. **Prompt Caching and concise context**: Enable **Bedrock Prompt Caching** on long static system prompts or shared document prefixes, and keep retrieved RAG chunks crisp (top 5 reranked chunks of 300 tokens rather than 20 unranked 1,000-token chunks).
4. **Semantic caching**: Cache verified answers for frequent identical or near-identical user questions in **Amazon ElastiCache (Valkey / Redis)** or OpenSearch so repeated hits bypass FM inference entirely.
5. **Provisioned Throughput vs On-Demand vs Batch Inference**: Use **On-Demand** for variable interactive traffic, **Batch Inference** (`CreateModelInvocationJob`) at 50% lower cost for asynchronous overnight document summarization or bulk enrichment, and **Provisioned Throughput** only when sustained high steady-state token rates require guaranteed reserved throughput (or when hosting custom fine-tuned Bedrock models).

```bash
# Retrieve-and-generate directly against an Amazon Bedrock Knowledge Base with metadata filter
aws bedrock-agent-runtime retrieve-and-generate \
  --input '{"text":"How do we rotate the ingress TLS secret in v3.4?"}' \
  --retrieve-and-generate-configuration '{
    "type":"KNOWLEDGE_BASE",
    "knowledgeBaseConfiguration":{
      "knowledgeBaseId":"KB12345678",
      "modelArn":"arn:aws:bedrock:us-east-1::foundation-model/amazon.nova-pro-v1:0",
      "retrievalConfiguration":{
        "vectorSearchConfiguration":{
          "numberOfResults":5,
          "overrideSearchType":"HYBRID",
          "filter":{"equals":{"key":"release","value":"v3.4"}}
        }
      }
    }
  }'
```

Notice `"overrideSearchType":"HYBRID"` and `"filter":{"equals":{"key":"release","value":"v3.4"}}`. Combining hybrid search with strict version metadata filtering guarantees release-specific error codes are found without dragging deprecated v2 instructions into the prompt.

:::predict Predict before checking: an e-commerce analytics team needs to classify and tag 2 million historical product reviews every Sunday night with a 6-hour deadline, using an Amazon Bedrock foundation model. Should they buy Provisioned Throughput, call real-time `converse` loops, or submit a Bedrock Batch Inference job?
Submit an **Amazon Bedrock Batch Inference** job (`CreateModelInvocationJob`) reading a JSONL input manifest from S3. Batch inference handles massive asynchronous throughput automatically without provisioning idle 24/7 throughput units or hitting per-minute real-time throttling limits, at lower per-token cost.
:::

## Fixing the software vendor assistant

Replacing the 30-page prompt-stuffing design fixes quality, latency, and spend simultaneously:

- **Live release notes**: Index release notes and runbooks in an **Amazon Bedrock Knowledge Base** backed by OpenSearch Serverless using **hybrid search** and `product_version` metadata filters.
- **Latency and token spend**: Retrieve the top 5 reranked chunks (plus **Prompt Caching** on static system guidelines), stream responses via `converse_stream`, and switch routine Q&A to a fast compact tier while reserving larger models for escalated multi-log triage.
