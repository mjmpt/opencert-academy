---
id: aif-l-3.1b
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-3.1]
lang: en
title: "Retrieval Augmented Generation and vector stores on AWS"
summary: "How RAG grounds a foundation model in your own documents, how Amazon Bedrock Knowledge Bases runs the pipeline, and which AWS databases store embeddings (OpenSearch Service, Aurora and RDS for PostgreSQL with pgvector, Neptune Analytics, S3 Vectors)."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
    title: "Amazon Bedrock Knowledge Bases"
    checked: 2026-11-24
    expect: ["knowledge bases", "retrieval augmented generation"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-setup.html
    title: "Prerequisites for using a vector store you created for a knowledge base (Amazon Bedrock)"
    checked: 2026-11-24
    expect: ["neptune analytics", "amazon s3 vectors", "aurora"]
  - url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
    title: "k-NN search (Amazon OpenSearch Service)"
    checked: 2026-11-24
    expect: ["vector"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/AuroraPostgreSQL.VectorDB.html
    title: "Aurora PostgreSQL as a vector database (pgvector)"
    checked: 2026-11-24
    expect: ["pgvector"]
  - url: https://docs.aws.amazon.com/neptune-analytics/latest/userguide/vector-index.html
    title: "Vector indexing in Neptune Analytics"
    checked: 2026-11-24
    expect: ["vector search index"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
    title: "How content chunking works for knowledge bases (Amazon Bedrock)"
    checked: 2026-11-24
    expect: ["chunking", "semantic chunking", "hierarchical chunking"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A manufacturing company's field engineers phone the help desk dozens of times a day with questions such as "what torque setting for the M12 bolts on pump model P-400?". The answers are in 9,000 PDF service manuals, bulletins and spreadsheets stored in Amazon S3. A pilot chatbot that used a foundation model on its own gave confident but wrong torque values, because the model had never seen the manuals. The service director opens a project ticket: "Answers must come from our documents, show which document they came from, and stay current when engineering publishes a new bulletin."
:::

## What you need to know

### What RAG is

**Retrieval Augmented Generation (RAG)** combines search with generation. When a user asks a question, the system first **retrieves** the most relevant passages from your own data, then **augments** the prompt with those passages, and the model **generates** an answer based on them. The model's weights do not change. Its knowledge comes from the retrieved text at request time.

RAG solves three problems at once:

- **Private knowledge**: the model can answer from documents it was never trained on.
- **Freshness**: update the documents and the next answer reflects the change, with no retraining.
- **Traceability**: the answer can cite the source passages, so users can check.

It also reduces hallucinations, because the model is told to answer from the supplied text, though it does not remove them completely.

### The RAG pipeline

**Ingestion (done ahead of time, repeated on change):**

1. Read documents from a data source, such as an S3 bucket.
2. **Parse** them into text (PDF, Word, HTML, tables).
3. **Chunk** the text into passages.
4. Create an **embedding** for each chunk with an embeddings model.
5. Store the vectors, the chunk text and metadata in a **vector store**.

**Query (every request):**

1. Embed the user's question with the same embeddings model.
2. Search the vector store for the chunks nearest to the question vector (often combined with keyword search, called hybrid search).
3. Optionally filter by metadata, such as product model or document date.
4. Put the top chunks into the prompt with instructions to answer only from them.
5. The FM generates the answer, with citations to the chunks.

### Amazon Bedrock Knowledge Bases

**Amazon Bedrock Knowledge Bases** is a managed RAG service. You point it at a data source, choose an embeddings model and a vector store, and it handles parsing, chunking, embedding, storage and retrieval. Applications call it to retrieve chunks only, or to retrieve and generate an answer with citations in one call. Chunking strategies include fixed-size, hierarchical and semantic chunking, or no chunking when each file is already one passage. Business applications include internal help desks, policy and HR assistants, customer self-service, and contract or research search.

### Vector stores on AWS

| Store | What it is | Typical reason to choose |
|---|---|---|
| Amazon OpenSearch Service and OpenSearch Serverless | Search engine with k-NN vector search plus full-text search | Hybrid keyword and vector search at scale; Knowledge Bases can create the index for you |
| Amazon Aurora PostgreSQL | Relational database with the pgvector extension | Keep vectors next to relational data and SQL; team already runs PostgreSQL |
| Amazon RDS for PostgreSQL | Managed PostgreSQL that also supports pgvector | Same idea as Aurora on standard RDS |
| Amazon Neptune Analytics | Graph analytics engine with a vector search index | Relationships matter (GraphRAG): parts, assemblies, suppliers |
| Amazon S3 Vectors | Vector buckets and indexes in Amazon S3 | Large vector sets with infrequent queries at low cost |

Bedrock Knowledge Bases also supports some third-party stores such as Pinecone, Redis Enterprise Cloud and MongoDB Atlas.

A few facts worth knowing from the AWS docs: the vector dimension of the store must match the embeddings model (for example 1,024 for some text embeddings models), a Neptune Analytics graph can have only one vector index and it must be created with the graph, and S3 Vectors is aimed at cost-effective storage where queries are not constant.

### RAG compared with fine-tuning

| Question | RAG | Fine-tuning |
|---|---|---|
| Does the model change? | No | Yes, weights are updated |
| Knowledge updates | Re-sync documents | Retrain |
| Citations to sources | Natural | Not available |
| Main cost | Embeddings, vector store, longer prompts | Training jobs, model storage, hosting |
| Best for | Facts that change, private documents | Style, format, task behavior |

## How it works in practice

The cloud team builds the service manual assistant with Bedrock Knowledge Bases.

```text
Knowledge base: field-service-kb (change CHG-6120)

Data source     s3://svc-manuals-prod/ (PDF manuals, bulletins, spec sheets)
Metadata files  one per document: product_model, doc_type, published_date
Parsing         foundation model parser for tables in spec sheets
Chunking        hierarchical (parent sections with smaller child chunks)
Embeddings      text embeddings model, 1,024 dimensions
Vector store    OpenSearch Serverless vector collection (quick create)
Sync            nightly, plus on demand when engineering publishes a bulletin
Retrieval       hybrid search, top 6 chunks, filter product_model = user's selection
Generation      FM with instruction: answer only from the sources, cite document and page,
                say "not found in the manuals" if the sources do not contain the answer
Access          IAM role for the app; S3 bucket private; KMS encryption
```

### A sample request

```text
Question: torque setting for M12 bolts on pump P-400?
Filter:   product_model = P-400
Retrieved: P-400 Service Manual rev 7, section 5.3 (table 5-2)
           Bulletin SB-2026-14 (supersedes table 5-2 for serial >= 40000)
Answer:   For serial numbers below 40000, use the value in table 5-2 of the
          P-400 Service Manual rev 7. For serial 40000 and later, bulletin SB-2026-14
          gives an updated value. Which serial number is the pump?
Sources:  [manual rev 7 p.88] [SB-2026-14 p.1]
```

The model found both the manual and the newer bulletin, and asked for the serial number instead of guessing. That is the behavior the director wanted.

### Choosing the vector store

The team picked OpenSearch Serverless because hybrid search helps with part numbers like "M12" that embeddings alone may not match well, and because Knowledge Bases can create the vector index automatically. The reliability team later wants to ask "which pumps share this seal with the failing model?" For that relationship question, they plan a second knowledge base on Neptune Analytics.

:::predict Which evidence should the help desk trust when the manual and a newer bulletin conflict for a P-400?
The retrieved passages identify the product model, the manual revision, the bulletin identifier, and the serial-number range where the bulletin applies. Ask for the pump serial number before stating a torque value. If it is below 40000, cite the manual table; if it is 40000 or higher, cite the bulletin. If retrieval omits either source or cannot establish the range, say that the answer is not established by the available passages and route the ticket for a source check. This decision uses the retrieved metadata and text, rather than a model's general memory. A citation is useful only when it supports the stated value and applies to this exact equipment variant. The operator should also confirm the document is current in the knowledge base sync record before relying on it for field work.
:::

:::warning Common pitfalls
- **Expecting RAG to change the model.** RAG adds context at request time; the model weights stay the same.
- **Mismatched embedding dimensions.** The vector index dimension must match the embeddings model; otherwise ingestion fails.
- **Chunks too large or too small.** Huge chunks dilute relevance and cost tokens; tiny chunks lose context. Test the strategy.
- **No "I don't know" instruction.** Without it, the model may fill gaps with guesses when retrieval finds nothing.
- **Forgetting access control.** A knowledge base can expose every document it indexed. Index only what the users may see, or filter by metadata.
:::

:::exam-lens Exam focus
- Define RAG and explain how it grounds answers in company data.
- Describe Amazon Bedrock Knowledge Bases and its business uses.
- Identify AWS vector stores: OpenSearch Service, Aurora and RDS for PostgreSQL (pgvector), Neptune Analytics, and others Knowledge Bases supports.
- Compare RAG with fine-tuning on freshness, citations and cost.
:::

## Summary

- RAG retrieves relevant passages, adds them to the prompt, and the model answers from them.
- Ingestion parses, chunks, embeds and stores documents; queries embed the question and search by similarity.
- Bedrock Knowledge Bases manages the whole RAG pipeline and returns citations.
- OpenSearch, Aurora or RDS with pgvector, Neptune Analytics and S3 Vectors can store embeddings.
- Use RAG for changing or private knowledge; fine-tune for behavior.
