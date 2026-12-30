---
id: mla2-l-3.2b
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-3.2]
lang: en
title: "Building Amazon Bedrock Knowledge Bases, indexing, and retrieval pipelines"
summary: "Provision Amazon Bedrock Knowledge Bases, select vector stores and chunking strategies, tune hybrid search and reranking, and enforce metadata filtering and document-level access governance."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
    title: "Retrieve data and generate AI responses with Amazon Bedrock Knowledge Bases (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["amazon bedrock knowledge bases"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-create.html
    title: "Create a knowledge base by connecting to a data source in Amazon Bedrock Knowledge Bases (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["create a knowledge base"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief RAG hallucination and access leakage during a legal policy pilot
An enterprise legal operations team connected 120,000 HR and compliance PDFs in Amazon S3 to an internal assistant using fixed 200-token chunks and pure semantic vector search. Reviewers hit two blockers in UAT: exact clause numbers like "Section 14.3(b)" rarely rank in the top five retrieved chunks, and junior analysts querying the assistant receive excerpts from restricted executive compensation addenda stored in the same bucket.
:::

## Managed Knowledge Bases vs. custom vector stores

**Amazon Bedrock Knowledge Bases** automates the end-to-end Retrieval Augmented Generation (RAG) ingestion and retrieval pipeline: reading source documents from Amazon S3 (or connectors such as Confluence, SharePoint, Salesforce, or web crawlers), parsing text and multimodal elements, splitting content into chunks, calling an embedding model (such as Amazon Titan Text Embeddings or Cohere Embed), and indexing vectors for retrieval.

You choose between two architecture paths when provisioning a knowledge base:

1. **Amazon Bedrock Managed Knowledge Base**: Bedrock manages the underlying ingestion, indexing, storage auto-scaling, and retrieval infrastructure end to end, including multimodal document parsing and agentic multi-hop retrieval. This removes vector cluster capacity planning for most teams.
2. **Bring your own vector store**: Bedrock writes embeddings into a customer-managed vector database, including **Amazon OpenSearch Serverless**, **Amazon Aurora PostgreSQL (pgvector)**, **Amazon RDS for PostgreSQL**, **Amazon Nepture Analytics** (for GraphRAG), **Pinecone**, **Redis Enterprise Cloud**, or **MongoDB Atlas**. Teams choose this when existing data platforms already enforce custom index schemas, network peering, or cross-application SQL/vector joins.

| Vector store option | Management model | Hybrid search support | Best fit |
|---|---|---|---|
| **Bedrock Managed Knowledge Base** | Fully managed storage and auto-scaling | Managed retrieval optimization | Fast RAG rollout, multimodal ingestion, zero cluster ops |
| **OpenSearch Serverless** | Serverless collection with OCU scaling | Native vector + BM25 keyword search | Enterprise AWS RAG requiring hybrid search and fine-grained VPC/IAM controls |
| **Aurora PostgreSQL (`pgvector`)** | Managed relational + vector index | SQL filtering + `pgvector` similarity | Workloads joining relational customer tables with document embeddings |
| **Pinecone / Redis / MongoDB Atlas** | Third-party managed SaaS | Provider-specific hybrid filters | Existing SaaS vector estates standardized across multi-cloud apps |

:::exam-lens Know when GraphRAG or multimodal parsing applies
When a scenario describes scattered facts spread across dozens of interconnected documents where single-chunk similarity misses multi-hop relationships, consider **GraphRAG** (available with Neptune Analytics in Bedrock Knowledge Bases). When documents contain embedded charts, tables, or diagrams essential to answering queries, enable **Bedrock Data Automation** or **foundation model parsing** during ingestion rather than plain-text extraction.
:::

## Chunking strategies and document indexing pipelines

Chunking controls how source documents become retrievable units. Splitting too small drops surrounding context; splitting too large dilutes vector similarity across unrelated paragraphs. Amazon Bedrock Knowledge Bases supports five ingestion chunking options:

- **Fixed-size chunking**: Splits text at a target token count with a configurable overlap percentage (for example, 300 tokens with 20 percent overlap). Simple and predictable, though it can cut tables or clauses mid-sentence.
- **Hierarchical chunking**: Organizes text into parent chunks (larger context windows, such as 1,500 tokens) and child chunks (smaller search targets, such as 300 tokens). Retrieval matches on precise child chunks, then returns the broader parent chunk to the FM so reasoning keeps full surrounding context.
- **Semantic chunking**: Evaluates embedding similarity between adjacent sentences and creates chunk boundaries where topics shift, preserving coherent sections at slightly higher ingestion compute cost.
- **No chunking**: Treats each small file (such as a single FAQ record or JSON summary) as one whole vector chunk.
- **Custom transformation (AWS Lambda)**: Runs your own Lambda parser/chunker during ingestion (staged through an intermediate S3 bucket) to inject custom structural headers, strip boilerplate, or compute domain-specific metadata fields.

## Retrieval pipelines, hybrid search, and reranking

Once indexed, a retrieval pipeline executes at query time through either `Retrieve` (returns ranked chunks with scores and source URIs for custom orchestration) or `RetrieveAndGenerate` (performs retrieval, injects context into a prompt, and invokes the FM with citations).

Four retrieval levers fix exact-match failures like the legal team's `"Section 14.3(b)"` miss:

1. **Hybrid search (`overrideSearchType: "HYBRID"`)**: Combines dense vector similarity (semantic meaning) with sparse BM25 keyword matching (exact clause IDs, error codes, SKUs, and proper nouns) on supported vector stores such as OpenSearch Serverless.
2. **Query reformulation / decomposition**: Rewrites ambiguous user follow-ups into standalone search queries or decomposes multi-part questions into sub-queries before searching the index.
3. **Reranking models (`rerankingConfiguration`)**: Fetches a broader initial candidate set (for example, `numberOfResults: 25` from vector/hybrid search) and passes those candidates through a cross-encoder **reranker** (such as **Cohere Rerank** or **Amazon Rerank**) to re-score true query-passage relevance and return only the top 5 chunks to the FM.
4. **Metadata filtering (`filter`)**: Evaluates structured JSON sidecar files (`document.pdf.metadata.json`) stored alongside S3 source files to pre-filter candidates by `department`, `effective_year`, or `jurisdiction` before similarity scoring.

:::warning Sidecar metadata format and filter limits
In Amazon Bedrock Knowledge Bases, document metadata lives in a companion file named `<original-filename>.metadata.json` in the same S3 location (for example, `policy.pdf.metadata.json`). Attributes omitted from the sidecar file cannot be filtered at query time, and changing chunking strategy or embedding model later requires creating a new knowledge base index rather than mutating the existing vector dimensions in place.
:::

## RAG data governance and document-level access control

Returning executive compensation excerpts to junior analysts violates least privilege even if the IAM role of the web application has permission to call `RetrieveAndGenerate`. Application-level authorization must travel into the retrieval layer:

- **Metadata filtering with verified identity claims**: Extract the authenticated user's department or clearance group from Amazon Cognito or OIDC tokens on the backend, and inject a mandatory `andAll` or `equals` filter into `vectorSearchConfiguration` so unauthorized chunks never enter the FM prompt.
- **Document-level ACLs (RAG data governance)**: For enterprise connectors such as SharePoint or Confluence, or custom S3 ingestion with ACL metadata, Bedrock Knowledge Bases supports **access-control-aware retrieval** that enforces per-document group permissions at query time.
- **Citation transparency**: Return `retrievedReferences` metadata and S3 presigned URLs only for documents the caller is authorized to inspect.

:::predict Predict before checking: your application passes `numberOfResults: 5` directly to `Retrieve` without a reranker, and a crucial clause ranks 12th in raw vector similarity. Will adding a reranker with `numberOfResults: 5` find that clause?
No, unless you also increase the **initial retrieval pool** (`numberOfResults` in `vectorSearchConfiguration` to 20 or 30) while setting the reranker's `numberOfResults` to 5. A reranker can only reorder candidates that the first-stage retriever actually fetches.
:::

## Querying with hybrid search and metadata filters in Python

The Boto3 snippet below demonstrates calling `retrieve` against a Bedrock Knowledge Base with explicit `HYBRID` search, a mandatory `department` metadata filter, and a reranking stage.

```python
import boto3

agent_runtime = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

response = agent_runtime.retrieve(
    knowledgeBaseId="KB12345678",
    retrievalQuery={"text": "Notice period under Section 14.3(b) for vendor termination"},
    retrievalConfiguration={
        "vectorSearchConfiguration": {
            "numberOfResults": 20,
            "overrideSearchType": "HYBRID",
            "filter": {
                "andAll": [
                    {"equals": {"key": "department", "value": "legal"}},
                    {"equals": {"key": "classification", "value": "standard"}},
                ]
            },
            "rerankingConfiguration": {
                "type": "BEDROCK_RERANKING_MODEL",
                "bedrockRerankingConfiguration": {
                    "modelConfiguration": {
                        "modelArn": "arn:aws:bedrock:us-east-1::foundation-model/amazon.rerank-v1:0"
                    },
                    "numberOfRerankedResults": 5,
                },
            },
        }
    },
)

for ref in response["retrievalResults"]:
    print(ref["score"], ref["location"]["s3Location"]["uri"])
```

By pairing **hierarchical chunking** (child chunks for search, parent chunks for context), **hybrid search plus reranking** (for exact clause numbers), and **server-enforced metadata filters** (`classification: standard`), the legal assistant returns exact clause context while isolating restricted executive documents.
