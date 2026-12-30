---
id: mla2-l-1.2c
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-1.2]
lang: en
title: "Embeddings, tokenization, RAG chunking, redaction, and FM training data prep"
summary: "Prepare text and multimodal datasets for foundation models and RAG pipelines using embedding models, chunking strategies, metadata extraction, PII masking, and JSONL formatting."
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

:::brief RAG hallucination and PII audit finding
An internal engineering assistant built on Amazon Bedrock Knowledge Bases fails two pre-launch audits. First, queries about multi-page Kubernetes runbooks return cut-off YAML blocks because documents are split rigidly every 150 tokens without overlap or section headers. Second, raw customer support transcripts pushed into an S3 customization bucket still contain credit card numbers and customer SSNs. Fixing chunking, metadata filtering, PII redaction, and JSONL preparation resolves both issues before model customization begins.
:::

## Generating embeddings and applying tokenization

Foundation models (FMs) and retrieval pipelines do not operate directly on raw characters. They convert input text and media into **tokens** and dense **embedding vectors**.

**Tokenization** breaks text into subword units (Byte-Pair Encoding, WordPiece, or SentencePiece) mapped to integer vocabulary IDs. English prose typically averages roughly 3.5 to 4 characters per token, whereas dense JSON, code, or non-Latin scripts consume more tokens per word. Counting tokens rather than characters prevents silent truncation against model context windows (both in prompt input and when chunking documents for embeddings). Domain-specific text pre-processing (normalizing Unicode whitespace, stripping boilerplate navigation HTML, preserving domain acronyms, and expanding abbreviations or domain-specific augmentation pairs) ensures rare technical terms tokenize consistently instead of fragmenting into noisy byte tokens.

**Embedding models** (such as Amazon Titan Text Embeddings, Amazon Titan Multimodal Embeddings, Amazon Nova Multimodal Embeddings, or Cohere Embed on Amazon Bedrock) project text chunks or images into fixed-length numerical vectors (for example, 512 or 1,024 dimensions). A critical rule on AWS is **embedding space alignment**: every document chunk indexed into your vector store and every user query at retrieval time MUST be embedded with the **exact same embedding model version and dimension**. Mixing Titan v1 and v2 vectors, or embedding text with one model and images with an incompatible text-only model, destroys cosine similarity ordering.

When indexing both product screenshots and technical descriptions, use a **multimodal embedding model** that projects text and images into a shared vector space so a text query retrieves matching diagrams directly.

## RAG chunking strategies and metadata extraction

Chunk size directly governs retrieval precision versus surrounding context. Tiny chunks (100 tokens) match crisp phrases but strip away surrounding caveats, prerequisites, and multi-line code blocks. Huge chunks (2,000+ tokens) dilute semantic vector similarity across unrelated paragraphs and waste prompt context budget.

Amazon Bedrock Knowledge Bases supports four main chunking strategies alongside metadata attachment:

| Chunking strategy | How boundaries are determined | Best document profile | Key configuration consideration |
|---|---|---|---|
| **Fixed-size chunking** | Splits strictly at token count with overlap (e.g., 300 tokens, 20% overlap) | Uniform articles, flat FAQs, call transcripts | Include 10% to 20% overlap so boundary sentences stay intact |
| **Hierarchical chunking** | Builds parent (large) and child (small) chunk trees | Long manuals, policy handbooks, legal contracts | Matches crisp child chunks while returning full parent context |
| **Semantic chunking** | Splits when embedding cosine similarity drops between consecutive sentences | Narrative reports with unmarked topic shifts | Higher ingestion compute cost; avoids arbitrary mid-thought cuts |
| **No chunking / Custom Lambda** | Keeps each file as one chunk or invokes custom parser Lambda | Pre-chunked JSON records, CSV tables, code/Markdown ASTs | Lets you split cleanly on Markdown H2 headers or YAML blocks |

Always attach **structured metadata** (`document_id`, `department`, `effective_date`, `access_group`, `source_uri`) in companion `.metadata.json` files alongside S3 source objects. Metadata filtering narrows vector retrieval *before* ranking top-k chunks, preventing stale 2022 policies or restricted HR documents from entering the FM prompt.

:::exam-lens Choosing the right chunking strategy
When an MLA-C02 scenario describes an assistant retrieving precise facts from dense policy manuals yet missing surrounding exceptions or table context, look for **hierarchical chunking** (search on small child chunks, return large parent chunks) or **custom chunking** that respects structural Markdown/HTML headings. For pre-formatted short FAQ files where each file is one answer, choose **no chunking**.
:::

## Masking, redacting, and anonymizing training data

Before embedding documents into a RAG Knowledge Base or exporting support logs for FM fine-tuning, scrub sensitive Personally Identifiable Information (PII), Protected Health Information (PHI), and secrets. Memorized PII inside fine-tuned model weights cannot be selectively deleted later without retraining, and unredacted RAG chunks leak secrets across authorization boundaries.

AWS offers three complementary redaction patterns depending on pipeline stage:

1. **Streaming and structured tabular masking**: Use **AWS Glue DataBrew** masking transforms (deterministic hashing, cryptographic substitution, or character masking on SSN/email/credit-card columns), **AWS Glue Sensitive Data Detection** in PySpark jobs, or inline **AWS Lambda** scrubbers on Firehose/Kinesis streams.
2. **Unstructured NLP PII detection**: Call **Amazon Comprehend** (`DetectPiiEntities` / `ContainsPiiEntities` or asynchronous `StartPiiEntitiesDetectionJob`) over S3 text prefixes to locate names, bank accounts, addresses, and passport numbers, replacing spans with typed placeholders such as `[PII_NAME]` or `[ACCOUNT_ID]`.
3. **Runtime guardrail redaction**: Enable **Amazon Bedrock Guardrails** PII filters to mask or block sensitive entities in user prompts and model responses at inference time as defense in depth (never as a substitute for cleaning stored training data).

:::warning Hashing vs irreversible redaction for ML features
When masking customer IDs used to join tables or group sessions in traditional ML, use **salted deterministic hashing** (HMAC-SHA256) rather than random replacement so identical customers still correlate across datasets. Conversely, for free-text FM fine-tuning corpora, replace personal names, phone numbers, and account IDs with **generic typed tokens** (`[CUSTOMER]`, `[PHONE]`) so the foundation model never memorizes real PII strings.
:::

## Preparing JSONL datasets for fine-tuning, continued pre-training, and distillation

Customizing an FM on Amazon Bedrock or SageMaker JumpStart requires distinct dataset structures depending on the customization method:

- **Supervised fine-tuning (instruction / chat tuning)**: Expects **JSONL** files where each line contains structured prompt-completion or conversation turns (such as `schemaVersion: "bedrock-conversation-2024"` with `system`, `messages` roles `user` and `assistant`, or `prompt`/`completion` pairs depending on model family). Every example teaches the model desired formatting, tone, or domain classification. Maintain strict validation splits (`validation.jsonl`) separate from `training.jsonl`.
- **Continued pre-training (domain adaptation)**: Expects **unlabeled** domain corpus text in JSONL (`{"input": "<domain document text>"}`) so the model absorbs domain vocabulary, internal acronyms, and writing patterns without supervised Q&A pairs.
- **Model distillation (teacher-student compression)**: Generates synthetic prompt-response pairs using a large teacher model on Amazon Bedrock (or pairs your own labeled historical prompts) to fine-tune a smaller, faster student model. Ensure prompts cover real production edge cases and pass safety and deduplication filters before training the student.

The AWS Bedrock conversation JSONL structure below illustrates a clean fine-tuning record after PII redaction:

```json
{"schemaVersion": "bedrock-conversation-2024", "system": [{"text": "Summarize Kubernetes cluster incidents concisely using runbook codes."}], "messages": [{"role": "user", "content": [{"text": "Pod api-gateway in namespace [NAMESPACE] shows CrashLoopBackOff with OOMKilled exit 137."}]}, {"role": "assistant", "content": [{"text": "Classification: Memory Limit Exceeded (RB-K8S-137). Increase container memory limits in deployment spec and inspect heap profile."}]}]}
```

And here is a Bedrock Knowledge Base chunking configuration snippet using hierarchical chunking via AWS CLI / JSON payload:

```json
{
  "chunkingStrategy": "HIERARCHICAL",
  "hierarchicalChunkingConfiguration": {
    "levelConfigurations": [
      { "maxTokens": 1500 },
      { "maxTokens": 300 }
    ],
    "overlapTokens": 60
  }
}
```

:::predict Predict before checking: your engineering team switches a Bedrock Knowledge Base from `amazon.titan-embed-text-v1` (1,536 dimensions) to `amazon.titan-embed-text-v2:0` configured at 1,024 dimensions, and runs incremental ingestion for new PDFs only. What happens to queries against older documents?
Ingestion fails on dimension mismatch if the vector index enforces 1,536 dimensions, or queries degrade catastrophically because vectors from different embedding spaces are incomparable. Changing the embedding model or vector dimension requires **creating a new vector index and re-embedding the entire corpus**.
:::

## Fixing the engineering assistant audits

Applying the right pre-processing controls solves both pre-launch findings cleanly:

- **Runbook truncation**: Switch the Knowledge Base from 150-token fixed chunks to **hierarchical chunking** (1,500-token parent, 300-token child, 60-token overlap) or a custom Markdown-aware Lambda parser, and attach `cluster_version` and `team` `.metadata.json` files for pre-filtering.
- **PII exposure**: Run an **Amazon Comprehend** PII detection batch job (or Glue Sensitive Data Detection) across raw support transcripts before copying scrubbed JSONL training records into the Bedrock customization S3 bucket.
