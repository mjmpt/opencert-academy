---
id: genl-l-1.6
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-1.6]
lang: en
title: "Python NLP packages: spaCy, NumPy, and vector databases"
summary: "spaCy structures language with tokens, entities, and parses for extraction and routing. NumPy supplies fast array maths for similarities and evaluation statistics. Vector databases index embeddings for filtered, approximate nearest neighbour search at scale. One embedding model must encode both corpus and queries. Clear component boundaries make failures diagnosable stage by stage."
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/nim/nemo-retriever/embedding/2.4/overview.html
    title: "NeMo Retriever Embedding NIM 2.4 overview (NVIDIA)"
    checked: 2026-12-23
    expect: ["embedding model", "dense vector"]
  - url: https://www.nvidia.com/en-us/learn/certification/generative-ai-llm-associate/
    title: "NVIDIA Generative AI LLM Certification Exam (NCA-GENL) (NVIDIA)"
    checked: 2026-12-10
    expect: ["generative ai llm", "core machine learning and ai knowledge"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A legal team wants contract clauses grouped by topic before they reach an LLM pipeline. The proposed stack mentions spaCy for language tasks, NumPy for array maths, and a vector database for search. Your senior engineer asks you to explain what each component does well, where each one stops, and how they fit together without overlapping.
:::

## What you need to know

### spaCy for structured language tasks

spaCy is a Python library for natural language processing that turns raw text into structured annotations. It tokenises text into words and punctuation, assigns parts of speech, finds noun phrases and named entities such as organisations and dates, and parses sentence structure. Pipelines in spaCy chain these components so each document receives consistent annotations. For LLM applications, spaCy handles the deterministic language work around the model: extracting dates and party names from contracts, splitting text into sentences, removing boilerplate, and routing documents by language or type. Its models are statistical, so domain text may need custom training or rules. spaCy does not generate text and does not reason. It prepares and labels language so that retrieval, evaluation, and routing code can act on structure instead of raw strings.

### NumPy for numeric foundations

NumPy provides fast arrays and mathematical operations implemented in compiled code. Embeddings arrive as arrays of numbers, and NumPy computes similarity, normalises vectors, and checks dimensions. Cosine similarity divides the dot product of two vectors by their lengths, which compares direction rather than magnitude. NumPy also supports the statistics used in evaluation: means, percentiles, and standard deviations over score lists. In LLM code, NumPy rarely appears alone in production paths, because vector databases and model frameworks handle large scale search. It remains essential in notebooks and tests, where engineers verify that embeddings have the expected shape, that scores are finite, and that a candidate model beats a baseline on a sample. Knowing NumPy lets you debug the maths under the API instead of treating every score as opaque.

### Vector databases for similarity search

A vector database stores embeddings with their source documents and metadata, then answers similarity queries at scale. Instead of comparing a query vector against every stored vector, production systems use approximate nearest neighbour indexes that trade a small amount of recall for large speed gains. The database supports filters on metadata, so permission, date, and product version constraints apply during search rather than after it. Embedding NIMs from NVIDIA produce the vectors, and databases such as Milvus store and serve them inside RAG pipelines. The database also owns lifecycle duties: updates, deletions, and re-indexing when the embedding model changes. Choosing a vector database involves index type, recall and latency targets, filtering support, operational burden, and licence. The exam expects the division of labour: the embedding model creates meaning as numbers, the database finds neighbours fast.

### How the pieces compose

A realistic pipeline uses each tool for its strength. spaCy extracts entities and sentences from incoming documents and routes them by type. An embedding model encodes chunks into vectors. NumPy verifies shapes and similarities during development and evaluation. The vector database indexes vectors with metadata and serves filtered nearest neighbour search at runtime. The LLM then receives retrieved chunks and generates an answer. Failures localise cleanly in this design: poor entity extraction is a spaCy configuration issue, poor ranking is an embedding or index issue, and poor phrasing is a generation issue. Teams that ask one component to do every job lose that diagnostic clarity. Familiarity at associate level means naming each capability, its limits, and its neighbours in the pipeline.

### Matching the tool to the shape of the work

Tool choice in Python NLP work should follow data shape and question shape rather than habit or fashion. spaCy earns its place when text needs structure: token boundaries, sentence segmentation, part of speech tags, and named entities that downstream rules can consume. NumPy earns its place when arrays need fast arithmetic: embedding stores, similarity calculations, distributions, and evaluation statistics computed over many records at once. A vector database earns its place when numbers of vectors and query rates make hand rolled search impractical, or when metadata filtering and durability become requirements. None of these tools replaces the others, and forcing one tool across all jobs produces awkward code and slow pipelines. Sketch the pipeline stages first, with the data type entering and leaving each stage, then assign tools to stages. That sketch also reveals where an LLM call belongs, usually after cheap deterministic preparation has reduced the material to what genuinely needs model judgement.

## How it works in practice

Compose the contract pipeline step by step. First, run spaCy over sample contracts to extract parties, dates, and clause sentences, and inspect the annotations by eye. Second, chunk the clauses with their headings, encode them with one embedding model, and store vectors plus metadata in the vector database. Third, verify with NumPy on a small sample that vectors have consistent dimensions and finite values, and that a known similar pair scores higher than a known dissimilar pair. Fourth, query the database with a natural language question and check that metadata filters exclude clauses from other contract types. Fifth, hand the retrieved clauses to the LLM only after retrieval passes sample tests. Each stage has its own test, so a failure points at one component instead of triggering a vague suspicion about the model.

```python
# Cosine similarity with NumPy on toy embeddings (illustrative)
import numpy as np

refund = np.array([0.9, 0.1, 0.2])
shipping = np.array([0.85, 0.15, 0.25])
warranty = np.array([0.1, 0.95, 0.05])

def cosine(a, b):
    return float(a @ b / (np.linalg.norm(a) * np.linalg.norm(b)))

print("refund vs shipping:", round(cosine(refund, shipping), 3))
print("refund vs warranty:", round(cosine(refund, warranty), 3))
```

### Comparison

| Component | Strength | Not its job |
| --- | --- | --- |
| spaCy | Tokenisation, entities, sentence structure, language routing | Generating answers or reasoning over content |
| NumPy | Fast array maths, similarity checks, evaluation statistics | Large scale indexed search in production |
| Vector database | Indexed nearest neighbour search with metadata filters | Creating embeddings or writing answers |
| Embedding model | Encoding text and queries into comparable vectors | Storing or governing the corpus |

:::warning Common pitfalls
- Asking spaCy to generate: spaCy annotates language; it does not write answers. Generation belongs to the LLM, informed by retrieved and annotated content.
- Comparing vectors from different models: Embeddings from different models are not comparable. One model encodes corpus and queries, and changes require re-embedding.
- Exact search at production scale: Brute force comparison against every vector collapses latency as the corpus grows. Indexed approximate search is the production answer.
- Skipping NumPy sanity checks: Shape mismatches and invalid values surface late without cheap numeric checks. Verify dimensions and finiteness in tests.
- Forgetting metadata in the index: Vectors without dates, owners, and permissions cannot be filtered safely. Store metadata beside every vector from day one.
:::

:::exam-lens Exam focus
- State what spaCy contributes: tokenisation, parts of speech, entities, and sentence structure for preparation and routing.
- Explain NumPy roles in LLM work: embedding arrays, cosine similarity, and evaluation statistics.
- Describe vector database duties: indexed nearest neighbour search, metadata filtering, and lifecycle management.
- Compose the pipeline so each component handles its own failure class: annotation, encoding, search, generation.
:::

:::predict A retrieval test suddenly ranks unrelated clauses as close matches after an index refresh. Stored vectors have 768 values, while query vectors have 1024, and the query encoder was upgraded last week. What should the engineer verify first?

Stop mixing vector spaces. Confirm the corpus and query use the same embedding model and compatible dimensions. If the encoder changed, re-embed the corpus with the selected model and rebuild or validate the index before interpreting similarity scores.
:::

## Summary

- spaCy structures language with tokens, entities, and parses for extraction and routing.
- NumPy supplies fast array maths for similarities and evaluation statistics.
- Vector databases index embeddings for filtered, approximate nearest neighbour search at scale.
- One embedding model must encode both corpus and queries.
- Clear component boundaries make failures diagnosable stage by stage.
