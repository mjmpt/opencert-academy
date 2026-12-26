---
id: genl-l-1.4
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-1.4]
lang: en
title: "Curating and embedding content datasets for RAG"
summary: "RAG quality starts with a curated corpus: current, permitted, deduplicated documents with owners and dates. Chunking balances relevance against context, keeping titles and section paths attached to each passage. One embedding model serves both corpus and queries, chosen by measured retrieval recall on real questions. Metadata and lifecycle rules govern filtering, expiry, deletion, and re-embedding. Dataset failures masquerade as model failures; measure retrieval before touching the prompt."
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/nim/nemo-retriever/embedding/2.4/overview.html
    title: "NeMo Retriever Embedding NIM 2.4 overview (NVIDIA)"
    checked: 2026-12-23
    expect: ["embedding model", "dense vector"]
  - url: https://docs.nvidia.com/cuvs/getting-started/introduction/vector-database
    title: "What Is a Vector Database? NVIDIA cuVS (NVIDIA)"
    checked: 2026-12-10
    expect: ["vector database", "vector search"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A support RAG system answers refund questions from a document folder that nobody has curated for two years. Retrieval returns an expired policy page ranked above the current one, and engineers blame the LLM. The senior engineer asks you to own the dataset side: decide what belongs in the corpus, how documents are chunked, and which embedding model and metadata the pipeline uses.
:::

## What you need to know

### Curating the corpus

Curation decides what the system is allowed to know. Start with an inventory: every document, its owner, its effective date, and its permission scope. Remove expired, duplicated, and contradictory versions, or keep them under metadata filters that exclude them from general queries. Remove content the model must never quote, such as internal pricing notes or personal data beyond the permitted purpose. Curated corpora are smaller than convenient corpora, and that is the point. Retrieval quality rises when every chunk in the index is current and quotable. Keep a curation log so the next maintainer can see why a document entered or left the corpus. When a policy changes, the corpus changes in the same change window. A RAG system with a stale corpus is a confident quoting machine for old rules.

### Chunking strategy

Chunking cuts documents into passages the retriever can rank. Chunks that are too large dilute relevance and waste prompt budget. Chunks that are too small lose the context that makes a passage understandable. A common starting point keeps chunks near a few hundred tokens, breaks at paragraph or heading boundaries, and carries the document title and section path into each chunk. Overlap between adjacent chunks preserves sentences that would otherwise be split. Tables and lists need special care because rows and headers separate easily. Chunking is a quality decision, not a storage detail: retrieval evaluation on sample questions should drive chunk size choices. If answers need two facts from distant paragraphs, the chunk design or the retrieval depth must change.

### Embedding the corpus

An embedding model converts each chunk into a vector that captures semantic meaning. The same model must embed the user query at runtime, so the model choice is a corpus commitment. Compare candidate embedding models on the team own question set: domain language, multilingual needs, vector dimension, latency, and licence. NVIDIA embedding NIMs package such models as inference microservices for offline corpus encoding and online query encoding. Store each vector with its chunk text and metadata in a vector database. Distance measures such as cosine similarity or dot product then rank chunks for a query. Embedding quality shows up as retrieval recall: the fraction of test questions whose needed chunk appears in the top results. Measure recall before blaming generation.

### Metadata and lifecycle

Metadata turns a vector pile into a governable dataset. Minimum fields are source document, title, section, effective date, owner, permission group, and chunk position. Filters on permission and date run before or during vector search so users never retrieve context they cannot see. Lifecycle rules matter as much as creation rules. Documents expire, owners change, and permissions tighten. The pipeline needs re-embedding when the embedding model changes, because vectors from different models are not comparable. It needs deletion that actually deletes, for takedown and privacy requests. Version the corpus like code: immutable chunks, a changelog, and a rebuild path. Teams that treat the corpus as a one time upload discover its absence during the first audit or the first embarrassing answer.

### Corpus ownership after launch day

A retrieval corpus is a living dataset, and launching it creates duties rather than finishing them. Assign an owner for each source collection who approves additions, replacements, and removals, and route changes through the same change window as software releases. Sample live retrieval results weekly against a fixed question set so drift in documents, embeddings, or permissions shows up as numbers instead of complaints. Watch for duplicate growth over time, because teams keep adding near identical pages until retrieval ranking becomes a lottery among copies. Expire documents on schedule and test that expired chunks stop surfacing, including in caches and rebuilt indexes. Keep a rollback path: a snapshot or rebuild recipe that restores yesterday corpus when a bad ingestion lands. Version the corpus with a changelog that links each version to its sources and embedding model. Organisations that treat the corpus as owned infrastructure get answers they can defend. Organisations that treat it as a one time upload get a support burden with a chat interface.

## How it works in practice

Rebuild the refund corpus step by step. First, inventory the folder and mark each document as current, expired, duplicate, or restricted. Second, remove expired and duplicate policy pages from the indexable set and record the decision in the curation log. Third, chunk the current policy at paragraph boundaries, prepend the title to each chunk, and keep effective date and owner as metadata. Fourth, choose the embedding model by testing thirty real refund questions: for each question, check whether the needed chunk ranks in the top five. Fifth, set filters so restricted documents never enter general retrieval. Finally, write the lifecycle rule on one page: who approves corpus changes, how deletions propagate, and when re-embedding is required. The LLM did not fail in the original incident. The dataset did, and dataset fixes are measurable, unlike prompt tweaks guessed in the dark.

```python
# Chunk a document with metadata preserved (illustrative)
document = {
    "title": "Refund Policy",
    "owner": "Support Ops",
    "effective": "2026-11-01",
    "paragraphs": [
        "Refunds are available within 30 days of purchase.",
        "Damaged items follow the same window with photo evidence.",
    ],
}

for i, para in enumerate(document["paragraphs"]):
    chunk = {
        "text": document["title"] + ": " + para,
        "source": document["title"],
        "effective": document["effective"],
        "position": i,
    }
    print(chunk)
```

### Comparison

| Curation decision | Good practice | Failure it prevents |
| --- | --- | --- |
| Duplicates and expired versions | Keep one current version, filter the rest | Confident answers from old policy |
| Chunk size | Paragraph aware chunks with title context | Irrelevant or context free retrieval |
| Embedding model | Same model for corpus and queries, tested on own questions | Vectors that cannot be compared |
| Metadata | Date, owner, permission, source on every chunk | Retrieval of forbidden or stale content |
| Lifecycle | Re-embed on model change, delete on request | Ghost content answering after takedown |

:::warning Common pitfalls
- Indexing everything in the folder: Uncurated corpora retrieve expired and restricted text with the same confidence as current policy. Curate before embedding.
- Mixing embedding models: Vectors from different models live in different spaces. Corpus and queries must use one model, and a model change means re-embedding.
- Chunks without context: A lone sentence may be meaningless without its heading or product name. Prepend title and section to every chunk.
- No metadata filters: Permission and date filters protect users from seeing content they must not see. Similarity alone is not access control.
- Forgetting deletion: Content removed from the source folder must also leave the index. Test takedown end to end, including cached vectors.
:::

:::exam-lens Exam focus
- List curation steps: inventory, owner and date checks, removal of expired or restricted content, and a change log.
- Explain chunking trade-offs: too large dilutes relevance, too small loses context, headings and titles preserve meaning.
- State the embedding rule: one model encodes corpus and queries, and changing models requires re-embedding the corpus.
- Describe metadata and lifecycle duties: permission filters, expiry, deletion, and corpus versioning.
:::

:::predict A RAG query retrieves an expired installation guide ahead of the current guide. Both chunks have similar text, but only the old record lacks an owner and review date. What dataset correction should happen before changing the prompt?

Repair corpus governance first: assign an owner and review date, mark the expired guide as superseded or remove it according to retention rules, and ensure the current guide carries version and effective-date metadata. Re-run retrieval with a freshness-aware filter before adjusting generation.
:::

## Summary

- RAG quality starts with a curated corpus: current, permitted, deduplicated documents with owners and dates.
- Chunking balances relevance against context, keeping titles and section paths attached to each passage.
- One embedding model serves both corpus and queries, chosen by measured retrieval recall on real questions.
- Metadata and lifecycle rules govern filtering, expiry, deletion, and re-embedding.
- Dataset failures masquerade as model failures; measure retrieval before touching the prompt.
