---
id: aip-l-1.4
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.4]
lang: en
title: "Vector stores for retrieval in Amazon Bedrock Knowledge Bases"
summary: "Selecting and configuring vector, relational, enterprise search, and graph backends for Amazon Bedrock Knowledge Bases."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
    title: "Retrieve data and generate AI responses with Amazon Bedrock Knowledge Bases"
    checked: 2026-12-06
    expect: ["Managed Knowledge Base", "Agentic Retrieval"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-it-works.html
    title: "How Amazon Bedrock knowledge bases work"
    checked: 2026-12-06
    expect: ["Vector embeddings", "floating-point vectors"]
  - url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
    title: "k-Nearest Neighbor (k-NN) search in Amazon OpenSearch Service"
    checked: 2026-12-06
    expect: ["knn_vector", "KNNGraphMemoryUsage"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/AuroraPostgreSQL.VectorDB.html
    title: "Using Aurora PostgreSQL as a Knowledge Base for Amazon Bedrock"
    checked: 2026-12-06
    expect: ["bedrock_integration", "vector_cosine_ops"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-structured.html
    title: "Build a knowledge base by connecting to a structured data store"
    checked: 2026-12-06
    expect: ["structured data stores", "GenerateQuery"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-kendra-genai-index.html
    title: "Build an Amazon Bedrock knowledge base with an Amazon Kendra GenAI index"
    checked: 2026-12-06
    expect: ["Amazon Kendra GenAI index", "re-ingesting data"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-graphs.html
    title: "Build a knowledge base with Amazon Neptune Analytics graphs"
    checked: 2026-12-06
    expect: ["GraphRAG", "Amazon Neptune Analytics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise architecture review covers a new company-wide Q&A assistant. Engineering teams hold policy PDFs in Amazon S3, customer metrics in a relational data warehouse, an existing Amazon Aurora PostgreSQL cluster, a mature Amazon Kendra search deployment, and thousands of incident post-mortems full of cross-referenced service names and root causes. Rather than forcing every dataset into one generic vector index, you need to pick the right Amazon Bedrock Knowledge Bases architecture and configure each backend cleanly.
:::

## What you need to know

### Managed vs customer-managed Knowledge Bases and vector basics

Amazon Bedrock Knowledge Bases implements Retrieval Augmented Generation (RAG) without forcing teams to build custom ingestion and retrieval orchestration. At ingestion time, unstructured files are converted to text, split into chunks, transformed into **vector embeddings**, and written to a vector index while preserving source mappings. Embeddings can use **floating-point vectors** (`float32`, 32 bits per dimension) for higher precision or **binary vectors** (1 bit per dimension) for lower storage cost when both the embedding model and vector store support binary vectors. At runtime, user queries are embedded by the same model, compared against stored vectors, and injected into the prompt with optional citations.

Bedrock offers two deployment models:

- **Amazon Bedrock Managed Knowledge Base.** AWS manages ingestion, indexing, storage auto-scaling, and retrieval infrastructure. It adds features exclusive to managed mode: built-in connectors for Amazon S3, SharePoint, Confluence, Google Drive, OneDrive, and Web Crawler; document-level Access Control Lists (except Web Crawler) enforced at retrieval time; Smart Parsing across PDFs, PPTX, DOCX, visuals, audio, and video; Agentic Retrieval for multi-hop query decomposition and iterative sufficiency checks; and native integration with AgentCore Gateway (exposing the knowledge base as an MCP tool) and AgentCore Observability.
- **Customer-managed Knowledge Base.** You provision and manage your own vector store (such as OpenSearch Serverless, Amazon Aurora, or Amazon Neptune) and control parsing, indexing, and storage settings directly. Third-party SaaS connectors, document-level permissions, and native AgentCore Gateway integration are unavailable in customer-managed mode.

### Amazon OpenSearch Service k-NN

When running managed or customer-managed OpenSearch vector search on Amazon OpenSearch Service, the k-Nearest Neighbor (`k-NN`) plugin finds nearest neighbors using Euclidean distance or cosine similarity. To enable k-NN on an index, set `"index.knn": true` and declare one or more fields with type `knn_vector` and a required `dimension` (supporting up to 10,000 floats per list).

At query time, pass a `knn` query specifying the `vector` and `k` (maximum 10,000), and always include a top-level `size` parameter; omitting `size` returns `k` hits per shard and segment instead of `k` hits total. Combining `knn` with a `post_filter` can yield fewer than `k` results. For high-throughput workloads, batch multiple vector queries in one request with `_msearch`.

Memory sizing is critical for OpenSearch k-NN performance. OpenSearch Service allocates half of an instance's RAM to the Java heap (capped at 32 GiB), and k-NN uses up to 50% of the remaining RAM by default. Thus, a 32 GiB node holds 8 GiB of k-NN graphs (`32 * 0.5 * 0.5`). Monitor the `KNNGraphMemoryUsage` CloudWatch metric against `knn.memory.circuit_breaker.limit` on each data node, because exceeding available graph memory degrades latency. On OpenSearch domains running version 2.17 or later, you can migrate k-NN indices created on version 2.x or later to UltraWarm or cold storage, where graphs load from S3 on first query and evict when TTL expires (clear cache and warmup APIs are blocked on warm indices).

### Amazon Aurora PostgreSQL with pgvector

Teams already operating relational databases often choose an Amazon Aurora PostgreSQL DB cluster to store vectors alongside transactional data. Prerequisites include an Aurora PostgreSQL cluster supporting `pgvector` 0.5.0 or higher (all Aurora PostgreSQL 16+ versions, 15.4+, 14.9+, and 13.12+), the **RDS Data API** enabled on the cluster, and database credentials stored in **AWS Secrets Manager**.

Inside PostgreSQL, install the `vector` extension (`CREATE EXTENSION IF NOT EXISTS vector;`), create a dedicated schema such as `bedrock_integration`, and grant privileges to a dedicated login role (`bedrock_user`). Create a table containing four required columns plus an optional fifth column:

- `id` (`uuid PRIMARY KEY`)
- `embedding` (`vector(n)`, sized to your embedding model such as `1024`, `512`, or `256` for Titan v2, `1536` for Titan v1.2, or `1024` for Cohere Embed)
- `chunks` (`text`)
- `metadata` (`json` for source attribution and ingestion)
- `custom_metadata` (`jsonb`, optional, populated automatically by Bedrock from metadata files without manual transform code)

Add an HNSW index using `vector_cosine_ops` (with `ef_construction=256` recommended on `pgvector` 0.6.0+ for parallel index building), a GIN full-text index on `to_tsvector('simple', chunks)`, and a GIN index on `custom_metadata`. Provide Bedrock with the cluster ARN, Secrets Manager ARN, database name, and schema-qualified table name.

### Structured data stores, Kendra GenAI index, and Neptune GraphRAG

Not every corporate knowledge source belongs in a flat vector table:

- **Structured data stores.** For tabular databases, Bedrock connects directly without converting rows into vector embeddings. At query time, `Retrieve` and `RetrieveAndGenerate` translate natural language questions into SQL queries against the schema, or you can invoke `GenerateQuery` independently to return SQL for custom workflows.
- **Amazon Kendra GenAI index.** Organizations already indexing content in Amazon Kendra can attach an Amazon Kendra GenAI index directly as a Bedrock Knowledge Base, reusing existing enterprise connectors and high-accuracy retrieval across multiple Bedrock applications without rebuilding indexes or re-ingesting documents.
- **Amazon Neptune Analytics (GraphRAG).** Standard vector search struggles when answers depend on multi-hop entity relationships spread across documents. Bedrock GraphRAG pairs vector search with an Amazon Neptune Analytics graph: an initial vector search locates relevant chunks, then graph traversal pulls connected entities and structural elements (such as section titles) across sources. GraphRAG currently supports Amazon S3 data sources only (1,000 files per data source by default, adjustable up to 10,000, or partitioned into S3 folders), runs in seven supported Regions, disables autoscaling and custom graph-build configuration on Neptune Analytics, and uses a selected foundation model for graph construction and contextual enrichment (avoid legacy models such as Claude 3 Haiku). If you use hierarchical chunking with GraphRAG, search returns child chunks directly without substituting parent chunks. Always delete the Knowledge Base before deleting the Neptune Analytics graph (or set the deletion policy to `RETAIN`) to prevent failures or lingering graph charges.

## How it works in practice

To prepare an existing Aurora PostgreSQL cluster for Amazon Bedrock Knowledge Bases, the database administrator runs the following SQL setup using the RDS query editor or `psql` before registering the cluster ARN and Secrets Manager secret ARN in Bedrock:

```sql
CREATE EXTENSION IF NOT EXISTS vector;
SELECT extversion FROM pg_extension WHERE extname = 'vector';

CREATE SCHEMA bedrock_integration;
CREATE ROLE bedrock_user WITH PASSWORD 'ReplaceWithStrongPassword' LOGIN;
GRANT ALL ON SCHEMA bedrock_integration TO bedrock_user;

CREATE TABLE bedrock_integration.bedrock_kb (
  id uuid PRIMARY KEY,
  embedding vector(1024),
  chunks text,
  metadata json,
  custom_metadata jsonb
);

CREATE INDEX ON bedrock_integration.bedrock_kb
  USING hnsw (embedding vector_cosine_ops) WITH (ef_construction = 256);

CREATE INDEX ON bedrock_integration.bedrock_kb
  USING gin (to_tsvector('simple', chunks));

CREATE INDEX ON bedrock_integration.bedrock_kb
  USING gin (custom_metadata);
```

Using `vector(1024)` matches Amazon Titan Text Embeddings V2's default dimension, while the three indexes accelerate HNSW cosine vector search, keyword text matching, and JSONB custom metadata filtering in a single Aurora cluster.

### Comparing Knowledge Base backend options

| Backend option | Best suited for | Core mechanism | Key operational requirement |
|---|---|---|---|
| Managed Knowledge Base | Fast delivery with enterprise connectors and ACLs | AWS-managed storage, Smart Parsing, Agentic Retrieval | Managed service limits custom vector infra control |
| OpenSearch Service k-NN | High-scale vector search with filters and `_msearch` | `knn_vector` index and HNSW graph in node RAM | Keep `KNNGraphMemoryUsage` below 50% of non-heap RAM |
| Aurora PostgreSQL (`pgvector`) | Teams standardizing on PostgreSQL and ACID metadata | `vector(n)` HNSW `vector_cosine_ops` + GIN indexes | Requires `pgvector` 0.5.0+, RDS Data API, Secrets Manager |
| Structured data store | Tabular databases queried via natural language | Converts natural language to SQL via `GenerateQuery` | Requires database schema and query engine permissions |
| Amazon Kendra GenAI index | Reusing existing Kendra enterprise search investments | Connects Bedrock directly to existing Kendra index | No document re-ingestion required |
| Neptune Analytics (GraphRAG) | Multi-hop reasoning across linked documents | Vector search followed by graph relationship traversal | S3 only, no autoscaling, delete KB before deleting graph |

:::predict Staff search finds current policy passages, but a user without access to a restricted HR document can retrieve its matching chunk. Is semantic relevance sufficient to return it?
No. Retrieval must respect the user authorization and configured data boundaries. Correct the access and filtering design, then verify both permitted and restricted queries before relying on the Knowledge Base response.
:::

Begin backend selection with access patterns and operational ownership. A vector store supports semantic retrieval through embeddings, but the application still needs appropriate document access, metadata filters, and a plan for updates. A relational store may suit structured records and queries that preserve explicit relationships. Enterprise search can be a better fit when existing search capabilities and indexed content meet the need. A graph store represents connected entities and relationships when those links are central to a question. The Knowledge Base configuration should follow the data and query requirements rather than a preference for a particular storage product.

Make the decision with a representative query set. Include questions that need a close passage match, questions that need structured constraints, and questions that need relationships across records. Review retrieved sources for relevance and confirm that permissions and metadata filters exclude material the requester should not see. Track ingestion freshness and retrieval quality separately: a healthy vector index can still contain stale documents, while current documents can still be split or indexed in ways that make useful passages hard to retrieve. Record the criteria and operational owner for the selected backend.

:::warning Common pitfalls
- **Omitting `size` in OpenSearch `knn` queries.** Without `size`, OpenSearch returns `k` neighbors per shard and segment rather than `k` total results.
- **Oversizing k-NN graphs relative to OpenSearch node RAM.** Exceeding half of the non-heap memory (8 GiB on a 32 GiB node) trips performance degradation or the `knn.memory.circuit_breaker.limit`.
- **Forgetting RDS Data API or `custom_metadata` on Aurora PostgreSQL.** Bedrock requires RDS Data API and Secrets Manager credentials, and omitting `custom_metadata jsonb` forces you to add individual columns for every metadata attribute before ingestion.
- **Deleting a Neptune Analytics graph before deleting its Knowledge Base.** Deleting the Knowledge Base does not remove the underlying graph, and deleting the graph first can fail unless the data source deletion policy is set to `RETAIN`.
- **Expecting parent chunks when combining hierarchical chunking with GraphRAG.** GraphRAG returns specific child chunks rather than replacing them with parent chunks.
:::

:::exam-lens Exam focus
- Distinguish Managed Knowledge Base capabilities (third-party connectors, ACL permissions, Smart Parsing, Agentic Retrieval, AgentCore Gateway/Observability) from customer-managed vector stores.
- Know Aurora PostgreSQL prerequisites (`pgvector` 0.5.0+, RDS Data API, Secrets Manager, `bedrock_integration.bedrock_kb` schema, HNSW `vector_cosine_ops` and GIN indexes).
- Know OpenSearch k-NN sizing (`KNNGraphMemoryUsage`, Java heap cap at 32 GiB, 50% of remaining RAM for graphs) and query rules (`size` with `k`, `post_filter` behavior).
- Match special backends to requirements: `GenerateQuery` for structured SQL tables, Kendra GenAI index for existing Kendra reuse, and Neptune Analytics GraphRAG for multi-hop cross-document relationships.
:::

## Summary

- Amazon Bedrock Knowledge Bases automates RAG ingestion and runtime retrieval, offering fully managed infrastructure or customer-managed vector stores.
- OpenSearch Service k-NN provides scalable vector search when graph memory stays within node RAM budgets and queries specify both `k` and `size`.
- Aurora PostgreSQL with `pgvector` 0.5.0+, RDS Data API, Secrets Manager, and HNSW plus GIN indexes lets relational teams host vector and metadata workloads in one database.
- Structured data stores (`GenerateQuery`), Amazon Kendra GenAI indexes, and Amazon Neptune Analytics GraphRAG address tabular SQL, existing enterprise search, and multi-hop entity reasoning without forcing all data into plain vectors.
