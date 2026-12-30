---
id: mla2-l-1.1c
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-1.1]
lang: en
title: "Vector databases OpenSearch k-NN, RDS pgvector, S3 Vectors, and multimodal storage"
summary: "Select and configure scalable AWS vector stores and multimodal object layouts for Retrieval Augmented Generation, hybrid search, and semantic similarity workloads."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
    title: "k-Nearest Neighbor search in Amazon OpenSearch Service (AWS)"
    checked: 2026-12-30
    expect: ["k-Nearest Neighbor (k-NN) search in Amazon OpenSearch Service"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/PostgreSQL_Extensions.html
    title: "PostgreSQL extensions supported on Amazon RDS (AWS)"
    checked: 2026-12-30
    expect: ["Amazon Relational Database Service"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/s3-vectors.html
    title: "Working with S3 Vectors and vector buckets (AWS)"
    checked: 2026-12-30
    expect: ["Amazon S3 Vectors delivers purpose-built"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Enterprise RAG architecture review
An insurance carrier is launching three generative AI applications: an internal policy assistant serving 2,000 claims adjusters with sub-50 ms hybrid keyword-plus-semantic search, a customer support portal joining semantic ticket embeddings with live relational policy entitlements in PostgreSQL, and a cold archive of 90 million historical PDF embeddings queried only during quarterly compliance audits. Putting all three on one always-on OpenSearch cluster wastes budget or breaks transactional consistency.
:::

## Vector storage options across AWS

Vector search converts text, images, and audio into dense floating-point arrays (embeddings) and retrieves nearest neighbors by cosine similarity, Euclidean distance, or dot product. On MLA-C02, you match vector indexing engines to query latency, scale, transactional consistency, and operational overhead using three primary AWS services: **Amazon OpenSearch Service k-NN**, **Amazon RDS / Aurora PostgreSQL with `pgvector`**, and **Amazon S3 Vectors**.

**Amazon OpenSearch Service (and OpenSearch Serverless)** provides high-throughput **k-Nearest Neighbor (k-NN)** vector search alongside BM25 full-text inverted indexes. You can choose approximate nearest neighbor (ANN) algorithms such as **HNSW** (Hierarchical Navigable Small World) via Lucene or Faiss engines for low-latency queries over millions to billions of vectors, or exact k-NN scoring when strict recall over smaller filtered subsets is required. OpenSearch Serverless Vector Engine automatically scales OpenSearch Compute Units (OCUs) and decouples compute from S3-backed storage, making it a default managed vector store for Amazon Bedrock Knowledge Bases when teams want hybrid semantic-plus-keyword search and metadata filtering without managing cluster shards.

**Amazon RDS for PostgreSQL and Amazon Aurora PostgreSQL with `pgvector`** add vector columns and HNSW or IVFFlat indexes directly inside your relational database. Choosing `pgvector` keeps vector similarity queries transactional (ACID) and joinable in a single SQL query against normalized customer permissions, tenant IDs, or inventory statuses. This eliminates synchronization lag between an operational database and a separate search cluster, though very large multi-billion-vector workloads hit single-cluster memory and storage scaling limits sooner than distributed OpenSearch or S3 Vectors.

**Amazon S3 Vectors** introduces purpose-built **vector buckets** and **vector indexes** natively in Amazon S3 without provisioning database instances or search nodes. S3 Vectors stores dense embeddings and attachable metadata, supports similarity, full-text, and hybrid queries, and delivers sub-second query latency for infrequent lookups and around 100 ms for more frequent queries. For massive or sporadically queried archives (or cost-optimized Bedrock Knowledge Bases), S3 Vectors eliminates idle cluster compute charges while retaining S3 durability and elasticity.

| Vector store | Query model and algorithms | Typical latency profile | Best fit | Primary trade-off |
|---|---|---|---|---|
| **OpenSearch Service k-NN / Serverless** | HNSW, IVF (Lucene/Faiss), exact k-NN, BM25 hybrid | Low tens of milliseconds | High-QPS hybrid RAG, metadata filtering, Bedrock Knowledge Bases | Higher baseline compute cost (minimum OCU/instance footprint) |
| **RDS / Aurora PostgreSQL (`pgvector`)** | SQL `vector` type with HNSW and IVFFlat indexes | Tens of milliseconds | Transactional joins with relational ACLs and existing Postgres apps | Memory-bound HNSW performance at massive billion-vector scale |
| **Amazon S3 Vectors** | Native vector buckets and vector indexes; similarity and hybrid | ~100 ms frequent; sub-second infrequent | Massive low-frequency archives and zero-ops serverless RAG | Higher per-query latency than in-memory OpenSearch shards |

:::exam-lens Choosing between OpenSearch, pgvector, and S3 Vectors
Look for the decisive constraint in the scenario. Need **relational ACID joins** with live entitlement tables in an existing PostgreSQL app? Choose **RDS or Aurora with `pgvector`**. Need **low-latency high-QPS hybrid search** at scale? Choose **OpenSearch Service k-NN**. Need **cost-optimized storage for huge or infrequently queried vector sets** with zero provisioned compute? Choose **Amazon S3 Vectors**.
:::

## Designing OpenSearch k-NN indexes and S3 Vectors buckets

Index tuning directly controls memory consumption and recall. In OpenSearch Service, HNSW graphs live largely in off-heap JVM/native memory (`knn.memory.circuit_breaker.limit`). Oversized `dimension` counts (such as 3,072 floats instead of 1,024 or 512) or excessive `ef_construction` and `m` graph links increase RAM requirements linearly. Use binary or scalar quantization (`fp16` or `int8` byte vectors) when memory pressure climbs and recall drops remain within tolerance.

The OpenSearch mapping below creates a `knn_vector` index using the Lucene HNSW engine and cosine similarity alongside filterable text and keyword metadata:

```json
PUT /claims-policy-index
{
  "settings": {
    "index": {
      "knn": true,
      "knn.algo_param.ef_search": 100
    }
  },
  "mappings": {
    "properties": {
      "embedding": {
        "type": "knn_vector",
        "dimension": 1024,
        "space_type": "cosinesimil",
        "method": {
          "name": "hnsw",
          "engine": "lucene",
          "parameters": { "ef_construction": 128, "m": 24 }
        }
      },
      "policy_text": { "type": "text" },
      "region_code": { "type": "keyword" }
    }
  }
}
```

For **Amazon S3 Vectors**, you create a dedicated vector bucket and vector index via AWS CLI without sizing shards or nodes:

```bash
# Create an S3 vector bucket for cold compliance embeddings
aws s3vectors create-vector-bucket \
  --vector-bucket-name claims-compliance-vectors

# Create a cosine-distance vector index with 1024 dimensions
aws s3vectors create-index \
  --vector-bucket-name claims-compliance-vectors \
  --index-name historical-policies-v1 \
  --data-type float32 \
  --dimension 1024 \
  --distance-metric cosine
```

For **Amazon RDS PostgreSQL**, enable `pgvector` and build an HNSW index using the cosine distance operator class (`vector_cosine_ops`) so SQL joins and vector ranking run in one query plan:

```sql
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE ticket_embeddings (
  ticket_id BIGINT PRIMARY KEY,
  customer_id BIGINT NOT NULL,
  embedding VECTOR(1024),
  updated_at TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_ticket_hnsw
  ON ticket_embeddings
  USING hnsw (embedding vector_cosine_ops);
```

## Storing multimodal AI assets alongside embeddings

Multimodal ML and generative AI applications ingest PDFs, scanned claims images, call-center audio, and video clips alongside vector embeddings. Never stuff raw images, PDF binaries, or audio waveforms into vector index metadata fields. Store original multimodal files in standard **Amazon S3** buckets (with Intelligent-Tiering or Glacier Instant Retrieval for older assets), normalize extracted text or image captions, and store **only the embedding vector, chunk ID, source S3 URI, byte/page offsets, and ACL tags** inside OpenSearch, `pgvector`, or S3 Vectors.

When handling high-resolution images or audio for model training:

- **Audio**: Transcode heterogeneous phone recordings into uniform 16 kHz mono WAV or FLAC shards in S3 before batch transcription or audio-embedding extraction.
- **Images and PDFs**: Store source PDFs in S3, record page numbers and bounding-box references in vector metadata, and pack large training image sets into WebDataset tar archives or Parquet binary columns so SageMaker workers avoid millions of small S3 GET calls.

:::warning Metadata filtering vs post-filtering recall collapse
If you apply a strict filter (such as `region_code = "eu-west-1"`) **after** a top-k vector search (`k = 5`), the HNSW graph may return 5 global matches from `us-east-1` and discard all of them, leaving zero results. Use **pre-filtering** (efficient in Lucene HNSW in OpenSearch, iterative index scans in `pgvector`, or filterable metadata in S3 Vectors) so the index evaluates filter predicates during graph traversal.
:::

:::predict Predict before checking: an RDS PostgreSQL table with `pgvector` holds 4 million embeddings and uses an `IVFFlat` index built when the table only had 10,000 rows. After loading the remaining rows, search recall drops sharply. What happened?
`IVFFlat` clusters vectors into inverted lists **at index creation time**. Building `IVFFlat` on a nearly empty table creates poor centroids for the full 4 million row distribution. Either rebuild the `IVFFlat` index after loading representative data (tuning `lists`) or switch to an **HNSW** index, which adapts better to incremental inserts without fixed upfront clustering.
:::

## Interactive decision lab: matching vector stores to requirements

Walk through the architecture constraints below to select the right AWS vector storage service for each workload.

```oca-lab
{
  "id": "mla2-1-1c-vector-store-branch",
  "type": "branch",
  "title": "Choose the right AWS vector database",
  "prompt": "Evaluate the workload's query latency, relational join needs, and access frequency to select OpenSearch k-NN, RDS pgvector, or S3 Vectors.",
  "trademark": "Amazon Web Services, Amazon OpenSearch Service, Amazon RDS, and Amazon S3 are trademarks of Amazon.com, Inc. or its affiliates.",
  "start": "q1",
  "nodes": {
    "q1": {
      "prompt": "Does every vector query need transactional SQL joins against live relational tables (such as user entitlements or order status) stored in PostgreSQL?",
      "choices": [
        {
          "label": "Yes, require single-query ACID joins with PostgreSQL tables",
          "next": "q_pg"
        },
        {
          "label": "No, metadata tags on the vector record are sufficient",
          "next": "q2"
        }
      ]
    },
    "q_pg": {
      "prompt": "Expected dataset size is 8 million vectors with strict tenant authorization joins. Which service fits best?",
      "choices": [
        {
          "label": "Amazon RDS or Aurora PostgreSQL with pgvector and HNSW index",
          "verdict": "best",
          "outcome": "Correct: RDS or Aurora PostgreSQL with pgvector",
          "explain": "pgvector keeps vector similarity search inside the same ACID database as relational customer entitlements, avoiding sync lag."
        },
        {
          "label": "Amazon S3 Vectors with a separate RDS lookup",
          "verdict": "avoid",
          "outcome": "Suboptimal for transactional SQL joins",
          "explain": "Splitting vectors into S3 Vectors forces two-hop cross-service authorization filtering and introduces eventual consistency risk."
        }
      ]
    },
    "q2": {
      "prompt": "What are the query frequency and latency requirements?",
      "choices": [
        {
          "label": "Continuous high-QPS interactive RAG needing sub-50 ms hybrid BM25 and semantic search",
          "verdict": "best",
          "outcome": "Correct: Amazon OpenSearch Service k-NN (or Serverless Vector Engine)",
          "explain": "OpenSearch combines HNSW vector search with BM25 lexical scoring and low-latency shard execution for high-QPS interactive assistants."
        },
        {
          "label": "90 million archival vectors queried occasionally during audits, prioritizing lowest storage cost",
          "verdict": "best",
          "outcome": "Correct: Amazon S3 Vectors",
          "explain": "S3 Vectors stores vectors directly in purpose-built S3 vector buckets with zero idle cluster compute cost and ~100 ms to sub-second query latency."
        }
      ]
    }
  }
}
```

## Reviewing the insurance carrier architecture

Mapping the three insurance workloads back to the matrix prevents both over-provisioning and consistency bugs:

- **Internal claims adjuster assistant**: Deploy **Amazon OpenSearch Serverless (or OpenSearch Service k-NN)** combining HNSW embeddings with BM25 keyword search for policy codes and sub-50 ms responses.
- **Customer support portal**: Enable **`pgvector`** on the existing **Amazon Aurora PostgreSQL** database so ticket embeddings join transactionally against active customer policy entitlements.
- **90 million compliance PDF archive**: Store raw PDFs in S3 and index embeddings in **Amazon S3 Vectors**, paying only for S3 storage and on-demand audit queries rather than permanent search clusters.
