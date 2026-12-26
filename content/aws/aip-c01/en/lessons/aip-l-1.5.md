---
id: aip-l-1.5
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.5]
lang: en
title: "Chunking strategies, parsing options, and Titan Text Embeddings V2"
summary: "Choosing document parsing and chunking strategies in Amazon Bedrock Knowledge Bases and sizing Amazon Titan Text Embeddings V2 dimensions."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
    title: "How content chunking works for knowledge bases"
    checked: 2026-12-06
    expect: ["Hierarchical chunking", "Semantic chunking"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-advanced-parsing.html
    title: "Parsing options for your data source"
    checked: 2026-12-06
    expect: ["default parser", "Bedrock Data Automation"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/titan-embedding-models.html
    title: "Amazon Titan Text Embeddings models"
    checked: 2026-12-06
    expect: ["amazon.titan-embed-text-v2:0", "Requests Per Minute"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An engineering team built an Amazon Bedrock Knowledge Base over 40,000 financial filings, technical manuals containing complex diagrams, and product specification tables. Users noticed two retrieval failures: table rows were cut in half across chunks so models missed key figures, and vector storage consumption grew rapidly as millions of passages were indexed. Before scaling to production, you need to pick the right parser, select a chunking strategy that preserves tables and context, and choose Amazon Titan Text Embeddings V2 dimensions that balance retrieval accuracy against storage cost.
:::

## What you need to know

### Parsing options and cost trade-offs

Parsing extracts raw content from source files before chunking runs. Amazon Bedrock Knowledge Bases offers three parsers:

- **Amazon Bedrock default parser.** Extracts text only from `.txt`, `.md`, `.html`, `.doc`/`.docx`, `.xls`/`.xlsx`, and `.pdf` files and incurs no usage charges. However, it misses visual elements such as charts, figures, and diagrams.
- **Amazon Bedrock Data Automation (BDA) parser.** A fully managed multimodal parser that extracts figures, charts, tables, and images from `.pdf`, `.jpeg`, and `.png` files and stores extracted visuals in an S3 destination for response generation or source attribution. It requires no custom prompt engineering and bills per document page or image processed.
- **Foundation models parser.** Uses a foundation model to extract multimodal content and allows you to customize the extraction prompt. It bills by input and output tokens processed and enforces a **100 GB total file size limit** across all files in the data source.

A critical cost rule applies to PDFs: if you select Bedrock Data Automation or a foundation model as your parser, that parser processes **all `.pdf` files** in the data source, including purely text-based PDFs, so your account incurs BDA page charges or FM token charges across the entire PDF corpus.

### Standard, hierarchical, and semantic chunking

Once parsed, text documents are segmented into chunks before embedding (whereas multimodal audio, video, and image files handled by Nova multimodal embeddings are chunked at the model level in 1 to 30 second intervals with a 5-second default, or converted first to transcripts and scene summaries when using BDA). Bedrock provides five text chunking options:

- **Default chunking.** Splits text into chunks of roughly **300 tokens** while honoring sentence boundaries.
- **Fixed-size chunking.** Lets you configure a maximum token count per chunk and an overlap percentage between consecutive chunks. On parsed content (from advanced parsers or HTML), Bedrock respects logical boundaries such as pages or sections and does not merge across them even if the token limit is larger.
- **No chunking.** Treats each entire file as one chunk (requiring pre-split documents for large corpora). Choosing no chunking disables page numbers in citations and prevents filtering on `x-amz-bedrock-kb-document-page-number`.
- **Hierarchical chunking.** Organizes text into a two-level parent and child structure, setting maximum parent chunk tokens, maximum child chunk tokens, and absolute overlap tokens between consecutive parents and consecutive children. Retrieval searches precise, small child chunks and replaces matched child chunks with broader parent chunks. Because multiple child matches can collapse into one parent chunk, fewer results than `numberOfResults` may return. Hierarchical chunking is not recommended with an S3 vector bucket because combined configurations above 8,000 tokens can hit vector metadata size limits.
- **Semantic chunking.** Groups sentences by meaning using a foundation model (which adds FM usage cost based on data volume). You tune three hyperparameters: **Maximum tokens** (upper bound per chunk while honoring sentence boundaries), **Buffer size** (surrounding sentences combined for embedding comparison, where `1` evaluates 3 sentences; larger buffers capture context but risk noise), and **Breakpoint percentile threshold** (higher thresholds require greater dissimilarity before splitting, yielding fewer, larger chunks).

For markdown-parsed documents (`.md`, advanced/FM parsers, or converted HTML) containing tables or figures under any max-token chunking strategy (default, fixed-size, hierarchical, or semantic), Bedrock can attach the **full page text or full table** as broader context if it is **10,000 characters or fewer**, deduplicating shared-context hits (which can again return fewer items than `numberOfResults`). With an S3 vector bucket, configure `AMAZON_BEDROCK_TEXT` and `AMAZON_BEDROCK_METADATA` as non-filterable metadata keys to accommodate this context. If you need strict chunk-level matches inside tables instead of full-table replacement, choose no chunking and split tables in a custom transformation Lambda function.

### Amazon Titan Text Embeddings V2 and dimension sizing

`amazon.titan-embed-text-v2:0` converts text into `(1 x n)` vectors optimized for RAG, document search, reranking, and classification. It accepts non-empty strings up to **8,192 tokens** or **50,000 characters** (averaging 4.7 characters per token in English) and supports English plus more than 100 languages in preview, though cross-language queries (for example, indexing in Korean and querying in German) return sub-optimal results. Even with an 8,192-token window, AWS recommends segmenting documents into logical paragraphs or sections for retrieval. Note that Titan Text Embeddings V2 does not accept text-generation inference parameters such as `maxTokenCount` or `topP`.

Two operational choices govern cost, capacity, and latency:

- **Dimensions (`1,024`, `512`, or `256`).** `1,024` is the default output vector size, while `512` and `256` produce smaller vectors. Choosing 512 or 256 dimensions cuts vector storage and memory footprints in stores such as OpenSearch k-NN or Aurora `pgvector` (`vector(512)` or `vector(256)`), reducing infrastructure cost when benchmarked retrieval quality stays within target thresholds.
- **Invocation mode and throttling.** Titan Text Embeddings supports On-Demand and Provisioned Throughput, offering **latency-optimized endpoint invocation** (recommended for real-time retrieval queries) and **throughput-optimized batch jobs** (for faster bulk indexing). Importantly, Bedrock embedding models are throttled by **Requests Per Minute (RPM)** rather than Tokens Per Minute (TPM), so capacity planning and quota increase requests must target RPM.

## How it works in practice

During ingestion benchmarking, the team invokes `amazon.titan-embed-text-v2:0` directly through `bedrock-runtime` to measure token counts and validate vector responses before locking the Knowledge Base embedding configuration:

```python
import json
import boto3
from botocore.exceptions import ClientError

client = boto3.client("bedrock-runtime", region_name="us-east-1")
model_id = "amazon.titan-embed-text-v2:0"

payload = {
    "inputText": "Quarterly revenue increased across cloud infrastructure segments."
}

try:
    response = client.invoke_model(
        modelId=model_id,
        body=json.dumps(payload),
        accept="application/json",
        contentType="application/json",
    )
    result = json.loads(response["body"].read())
    print("Input tokens:", result.get("inputTextTokenCount"))
    print("Embedding length:", len(result.get("embedding", [])))
except ClientError as err:
    print("Invocation failed:", err.response["Error"]["Message"])
```

Using `invoke_model` against `amazon.titan-embed-text-v2:0` lets the team inspect `inputTextTokenCount` and verify embedding dimensions before running a full batch indexing job and setting the matching `vector(n)` column or `knn_vector` `dimension` in the target vector store.

### Comparing chunking strategies

| Chunking strategy | Granularity and behavior | Extra cost or limits | Best use case |
|---|---|---|---|
| Default chunking | ~300 tokens honoring sentence boundaries | No extra FM cost | General unstructured text corpora |
| Fixed-size chunking | Custom max tokens and overlap percentage; honors parsed boundaries | No extra FM cost | Predictable chunk budgets with boundary overlap |
| Hierarchical chunking | Child chunks searched, parent chunks returned | Two levels; avoid > 8,000 tokens on S3 vector buckets | Balancing tight vector match precision with wide context |
| Semantic chunking | FM groups sentences via buffer size and breakpoint percentile | Additional FM cost scaling with corpus size | Narrative documents where topic shifts matter |
| No chunking | One document equals one chunk | Disables page citations and page-number filter | Pre-split files or custom Lambda chunking |

:::predict Search tests show 512 dimensions meet the agreed retrieval score and use less vector storage than 1,024. What should the team verify before reindexing all documents?
Confirm the same query set and acceptance threshold support that result, check the target store’s configured vector dimension, and validate a representative ingestion and retrieval sample. Then estimate RPM capacity for the batch before scheduling the full reindex.
:::

Chunking decisions should be made with the retrieval task and the source layout in view. For a policy manual, a useful chunk may need a section heading and the nearby qualifications that define a rule. For financial filings, table rows and their labels must remain understandable together. A smaller chunk can improve the specificity of a match, while a larger or parent chunk can retain context. Test both retrieval relevance and whether a reviewer can interpret the returned passage without guessing what was omitted.

Embedding dimension is also a measured trade-off. Smaller vectors reduce storage and memory requirements, but the team should compare retrieval quality on the same representative query set before changing dimensions. For a large indexing run, estimate request volume and validate RPM capacity because the service throttles embedding requests by requests per minute. Batch indexing and real-time retrieval have different latency needs, so select the invocation mode for each path. Keep the chosen vector dimension consistent between the embedding response and the target store, then verify a small ingestion and retrieval sample before processing the full corpus.

:::warning Common pitfalls
- **Enabling BDA or FM parsing on mixed PDF buckets without checking cost.** Advanced parsers run on every `.pdf` in the data source, including plain-text PDFs that the free default parser could handle.
- **Requesting a TPM quota increase for Titan Text Embeddings.** Embedding models on Bedrock are throttled by Requests Per Minute (RPM), not Tokens Per Minute (TPM).
- **Combining hierarchical chunking with S3 vector buckets above 8,000 tokens.** Large parent chunks and attached 10,000-character table context can exceed S3 vector bucket metadata size limits.
- **Using no chunking when page-level citations are required.** Selecting no chunking removes page numbers from citations and disables filtering by `x-amz-bedrock-kb-document-page-number`.
- **Relying on cross-language retrieval with Titan Text Embeddings V2.** Indexing documents in one language and querying in another yields sub-optimal results.
:::

:::exam-lens Exam focus
- Compare the three parsers: default (free, text-only), Bedrock Data Automation (per-page/image pricing, no prompt customization), and foundation models (token pricing, customizable prompt, 100 GB total file limit), noting that advanced parsers process all PDFs.
- Know chunking trade-offs: default (~300 tokens), fixed-size, hierarchical (child search to parent return, absolute overlap tokens), semantic (`Maximum tokens`, `Buffer size`, `Breakpoint percentile threshold`, extra FM cost), and no chunking limitations.
- Know markdown table/figure broader-context attachment (up to 10,000 characters, fewer results than `numberOfResults`, `AMAZON_BEDROCK_TEXT` and `AMAZON_BEDROCK_METADATA` keys for S3 vector buckets).
- Know `amazon.titan-embed-text-v2:0` specifications: 8,192 tokens / 50,000 chars, output sizes `1,024` (default), `512`, `256`, latency-optimized endpoints vs batch jobs, and RPM throttling.
:::

## Summary

- Choose the default parser for free text-only extraction, Bedrock Data Automation for zero-prompt multimodal parsing billed per page/image, and foundation models for custom extraction prompts under the 100 GB total limit.
- Select default or fixed-size chunking for predictable token sizing, hierarchical chunking to pair small search units with large parent context, semantic chunking for meaning-based boundaries, or no chunking for pre-split or custom Lambda pipelines.
- Under max-token strategies on markdown-parsed files, Bedrock preserves tables and figures up to 10,000 characters by attaching full-page or full-table context.
- Amazon Titan Text Embeddings V2 (`amazon.titan-embed-text-v2:0`) supports 1,024, 512, and 256 dimensions, ingests up to 8,192 tokens, and is throttled by Requests Per Minute (RPM).
