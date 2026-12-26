---
id: gail-l-1.2
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-1.2]
lang: en
title: "Data for generative AI: quality, types, embeddings, and retrieval"
summary: "How data quality dimensions, structured and unstructured formats, labeled and unlabeled datasets, and vector embeddings shape generative AI accuracy and cost on Google Cloud."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/embeddings
    title: "Embeddings APIs overview"
    checked: 2026-12-13
    expect: ["capture the meaning", "Semantic search", "Outlier Detection", "text and multimodal embedding models"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/vector-search/overview
    title: "Vector Search"
    checked: 2026-12-13
    expect: ["Dense embeddings", "Sparse embeddings", "Hybrid search", "Dataset size and restricts"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tuning/supervised-tuning
    title: "About supervised fine-tuning for Gemini models"
    checked: 2026-12-13
    expect: ["Extractive question answering", "1GB for JSONL", "us and eu multi-region endpoints"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/rag-engine/use-feature-store-with-rag
    title: "Use Agent Platform Feature Store in RAG Engine"
    checked: 2026-12-13
    expect: ["approximate nearest neighbors", "BigQuery table or view", "CreateRagCorpus API"]
  - url: https://cloud.google.com/products/gemini-enterprise-agent-platform/pricing
    title: "Google Cloud pricing for Gemini Enterprise Agent Platform"
    checked: 2026-12-13
    expect: ["Vector Search"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An online apparel retailer presents its first generative AI pilot to leadership after three weeks of testing, and the results are disappointing. Shoppers who search for "Black summer dress" miss relevant sleeveless products whose titles only list brand codes. Meanwhile, a separate catalog classification fine-tuning test produces erratic labels because merchandising teams formatted spreadsheets differently across regions. Security reviewers also raise concerns about customer-managed encryption keys and data residency for fine-tuning and retrieval. Before scaling spend, the retail leadership team needs a clear understanding of how data quality, data types, labeled versus unlabeled records, and embeddings govern generative AI outcomes.
:::

## What you need to know

### Data quality and accessibility dimensions

Foundation models cannot compensate for missing, inconsistent, or inaccessible data. On Google Cloud, business leaders evaluate enterprise datasets across six data quality and accessibility dimensions:

- **Completeness.** Missing attributes degrade both retrieval and tuning. In the Embeddings API book chatbot example, indexing only book titles places two books with similar titles close together even if their plots differ; adding summaries and genres makes semantic distances accurate. Similarly, Feature Store RAG schemas require `corpus_id`, `file_id`, and `chunk_id` to be non-null.
- **Consistency.** Uniform formatting prevents noisy behavior. When preparing labeled data for supervised fine-tuning, outputs must follow consistent conventions, such as replacing speaker names with `#Person1` and `#Person2` to strip personally identifiable information (PII) in chat summaries.
- **Relevance.** Retrieval pipelines fail when indexes contain stale or off-topic files. Vector Search uses ground truth datasets to measure recall (the percentage of true nearest neighbors returned, such as 19 out of 20 equaling 95% recall) and supports Streaming Update for real-time ingestion.
- **Availability.** Teams must verify where data can be processed and stored. On Gemini Enterprise Agent Platform, supervised fine-tuning jobs run only on `us` and `eu` multi-region endpoints, and the global region does not support Customer-Managed Encryption Keys (CMEK) or Data Residency Zones (DRZ). RAG Engine supports VPC-SC and CMEK, though data residency and AXT security controls are not supported.
- **Cost.** Dataset size and filtering shape infrastructure spend. Vector Search pricing covers VM hosting plus index building and updates. Actual cost depends on configuration, so estimate the intended setup using the [current Google Cloud pricing page](https://cloud.google.com/products/gemini-enterprise-agent-platform/pricing). Dataset size and restricts (filtering rules) affect memory usage and shard count. Supervised fine-tuning bills training tokens by multiplying dataset tokens by epochs.
- **Format.** Google Cloud services enforce strict format limits. Supervised fine-tuning uses JSONL files up to 1GB (up to 10M text-only or 300K multimodal examples, and 131,072 input/output tokens per training example), while RAG Engine with Feature Store reads chunks and `ARRAY<FLOAT64>` embeddings from a BigQuery table or view.

### Structured versus unstructured data, and labeled versus unlabeled data

Enterprise AI initiatives combine two orthogonal distinctions: data structure and supervision labels.

- **Structured data** follows a defined schema with typed fields, rows, and columns, such as a BigQuery table containing `corpus_id`, `file_id`, `chunk_id`, `chunk_data_type`, `chunk_data`, `file_original_uri`, and `embeddings`, or a JSONL file of formatted classification records.
- **Unstructured data** lacks a fixed tabular schema and accounts for most customer and operational content: product descriptions, customer reviews, support chats, PDFs, product photographs, audio recordings, and video files.
- **Labeled data** pairs inputs with verified target outputs. Supervised fine-tuning on Gemini Enterprise Agent Platform requires labeled datasets to teach Gemini specific output formats, classification labels, summarization rules, extractive question answering (returning exact substrings from context), or chat personas across text, image, audio, video, and document data types.
- **Unlabeled data** has no human-assigned target answer. Organizations feed unlabeled text, images, and videos into embedding models to power semantic search, clustering, outlier detection, and retrieval-augmented generation (RAG) without building manual training labels first.

### Using embeddings to turn unstructured data into searchable vectors

Embeddings are numerical representations of text, images, or videos that capture semantic meaning and relationships as arrays of floating-point numbers called vectors. The length of the array is the vector's dimensionality. By measuring the numerical distance between two vectors (such as dot product distance in Feature Store), applications quantify how similar two items are even when they share no exact keywords.

Gemini Enterprise Agent Platform supports both text and multimodal embedding models:

- **Text embeddings** power semantic search (ranking passages by meaning), classification, clustering, Outlier Detection (finding records least related to a set), and conversational interfaces.
- **Multimodal embeddings** convert images, text, and video into vectors so applications can perform image classification, visual similarity search, product recommendations, and video content search (matching text queries to ranked video frames or matching an image to similar videos).

In online retail, multimodal embeddings process product photos into image vectors (capturing style, color palette, and cut) while converting product descriptions and reviews into text vectors. Merging them lets a customer search "Black summer dress" in plain English and retrieve visually matching sleeveless black dresses, driving engagement and conversions.

### Storing and retrieving embeddings with Vector Search, Feature Store, and RAG Engine

Generating vectors is only half the workflow; applications must index and filter them at low latency. Vector Search on Gemini Enterprise Agent Platform is built on Google Research's ScaNN algorithm (and SOAR for controlled redundancy), the same technology behind Google Search, YouTube, and Google Play. Customers such as eBay and Mercari use Vector Search for large-scale catalog recommendations.

Vector Search supports three retrieval modes: dense embeddings (mostly non-zero arrays capturing semantic meaning), sparse embeddings (high-dimensional arrays with few non-zero values representing syntax for keyword matching), and hybrid search (combining dense and sparse embeddings so both semantic intent and exact product codes or niche terms match). Indexes also support restricts (Boolean numeric and text attribute filtering) and can be automated through Agent Platform Pipelines.

For enterprise RAG at scale, teams can use Agent Platform Feature Store as the vector database inside RAG Engine. By creating a BigQuery table schema, provisioning an optimized `FeatureOnlineStore`, linking a `FeatureView` (using `DOT_PRODUCT_DISTANCE` for approximate nearest neighbors), and calling the `CreateRagCorpus` API, developers connect Gemini's `generateContent` API directly to low-latency enterprise retrieval.

| Data category | Concrete enterprise example | Google Cloud mechanism | Primary business use |
|---|---|---|---|
| Structured data | BigQuery table with typed IDs and metadata columns | BigQuery, Feature Store, Vector Search restricts | Filtering, feature serving, exact metadata joins |
| Unstructured data | Product photos, PDFs, reviews, audio, video | Embeddings API, RAG Engine, Vector Search | Semantic discovery, multimodal search, grounded Q&A |
| Labeled data | JSONL pairs mapping support tickets to category tags | Supervised fine-tuning on Agent Platform | Classification, PII-safe summarization, extractive QA |
| Unlabeled data | Raw catalog descriptions and historical help docs | Text/multimodal embeddings, clustering, RAG corpora | Zero-label retrieval, clustering, outlier detection |

## How it works in practice

To fix the online retailer's failing pilot, the data lead separates the retrieval problem from the tuning problem and standardizes the underlying data formats before rerunning evaluations.

```text
Retail Data Remediation Plan (Agent Platform)

1. Fix "Black summer dress" search (Unstructured + Unlabeled data)
   * Generate text embeddings for descriptions/reviews and image embeddings for photos.
   * Store chunk text, metadata, and FLOAT64 embeddings in BigQuery -> FeatureOnlineStore.
   * Enable Hybrid search (dense + sparse embeddings) + restricts (in_stock = true, price).
   * Connect FeatureView to RAG Engine via CreateRagCorpus API for grounded chat.

2. Fix regional classification errors (Structured + Labeled data)
   * Standardize category labels across regions into one schema (up to 1GB JSONL).
   * Verify <= 131,072 tokens per example and reserve a validation split (max 5,000 rows).
   * Run supervised fine-tuning on us or eu multi-region endpoint with thinking set low.

3. Governance check
   * Keep tuned artifacts in us or eu multi-region (avoid global if CMEK/DRZ required).
   * Enable VPC-SC and CMEK on RAG Engine; exclude sensitive PII from training JSONL.
```

By combining multimodal embeddings with hybrid search and cleaning the labeled JSONL dataset, the retailer improves search relevance for natural-language queries while cutting classification errors.

:::predict A search for a blue jacket returns a nearly identical discontinued item. The old description is accurate, and the two items have similar embeddings. Where should the retailer intervene?
Filter candidates using current availability and product identifiers before composing the reply. Test with lookalike items that differ in stock status. Semantic similarity measures relevance and cannot certify that an item is for sale.
:::

:::warning Common pitfalls
- **Fine-tuning when retrieval is the real gap.** Adding labeled training examples will not index changing product catalogs; use embeddings, Vector Search, and RAG Engine for dynamic inventory.
- **Indexing sparse fields without context.** Generating embeddings from short titles alone blurs distinct items; include descriptions, summaries, and attributes to separate meanings in vector space.
- **Overloading Vector Search with unrestricted filters.** Excessive restricts increase memory consumption and shard counts, raising hosting costs unexpectedly.
- **Ignoring regional encryption limits.** Running supervised fine-tuning on the global endpoint bypasses CMEK and DRZ support, and global tuned adapters are stored in the US region.
- **Leaving controlled generation enabled on tuned models.** Applying controlled generation constraints at inference time on a supervised fine-tuned Gemini model causes data misalignment and reduces quality.
:::

:::exam-lens Exam focus
- Know the six data quality and accessibility dimensions (completeness, consistency, relevance, availability, cost, format) and how they affect RAG and tuning outcomes.
- Distinguish structured data (BigQuery tables, JSONL records) from unstructured data (documents, reviews, images, audio, video) and labeled from unlabeled data.
- Understand what embeddings are (numerical vector arrays capturing semantic distance) and when to use text versus multimodal embeddings.
- Contrast dense embeddings (semantic similarity), sparse embeddings (keyword syntax), and hybrid search in Vector Search, along with ScaNN, recall, and restricts.
- Recognize when supervised fine-tuning fits (well-defined tasks with labeled JSONL data) versus when RAG Engine with Feature Store fits (large, changing enterprise corpora).
:::

## Summary

- Data quality across completeness, consistency, relevance, availability, cost, and format directly determines whether generative AI outputs are accurate and affordable.
- Structured data follows typed schemas like BigQuery tables, while unstructured data encompasses free-form text, images, audio, and video.
- Labeled data trains supervised fine-tuning jobs for classification, summarization, and extractive QA, whereas unlabeled data powers embeddings, clustering, and RAG corpora.
- Text and multimodal embeddings convert unstructured content into vectors so Vector Search (powered by ScaNN) and Feature Store can run semantic and hybrid search at scale.
- Teams must verify endpoint region rules, CMEK, VPC-SC, and JSONL format limits before launching production tuning or RAG pipelines.
