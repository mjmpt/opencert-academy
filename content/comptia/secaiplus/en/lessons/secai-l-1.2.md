---
id: secai-l-1.2
exam: secaiplus
exam_version: "exam objectives document version 4.0 (another copy on the same file host is version 1.1); exam launched February 17, 2026"
objective_ids: [secai-1.2]
lang: en
title: "Data security, provenance, watermarking, and RAG data pipelines"
summary: "Protect AI training and retrieval pipelines through data cleansing, verification, lineage, provenance, balancing, watermarking, and secure RAG vector stores."
origin: ai-draft
sources:
  - url: https://www.cisa.gov/ai
    title: "Artificial Intelligence (CISA)"
    checked: 2026-12-08
    expect: ["cisa", "ai"]
  - url: https://genai.owasp.org/llmrisk/llm082025-vector-and-embedding-weaknesses/
    title: "LLM08:2025 Vector and Embedding Weaknesses (OWASP)"
    checked: 2026-12-08
    expect: ["vector", "embedding", "rag"]
  - url: https://learn.microsoft.com/en-us/azure/architecture/ai-ml/guide/secure-multitenant-rag
    title: "Design a secure multitenant RAG inferencing solution (Microsoft Learn)"
    checked: 2026-12-08
    expect: ["retrieval-augmented generation", "rag"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
    title: "Retrieve data and generate AI responses with Amazon Bedrock Knowledge Bases (AWS)"
    checked: 2026-12-08
    expect: ["knowledge base", "vector"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An internal security assistant answers analyst questions by pulling runbooks, incident post-mortems, and HR policy PDFs from a shared document repository into a retrieval-augmented generation (RAG) knowledge base. During a pilot test, a junior analyst asks about onboarding checklists and receives fragments of an executive disciplinary memo that was never meant for general staff. Two weeks later, the data team discovers that a scraped public dataset imported for classifier fine-tuning contained corrupted labels and duplicate rows. You are assigned to audit the data pipeline, trace where the unauthorized records originated, and establish data security controls across both training and RAG workflows.

## What you need to know

### Why data security governs AI trustworthiness

An AI model reflects the quality, integrity, and permissions of the data fed into it. Unlike deterministic software where logic lives solely in source code, machine learning systems encode patterns from training sets and runtime retrieval stores. Compromising data integrity shifts model behavior without touching application binaries, and weak access boundaries in a retrieval index leak confidential documents through natural-language queries.

### Data processing and integrity controls

Before data reaches a training run or a vector index, engineering and security teams apply seven core processing controls:

- **Data cleansing**: removing corrupt records, malformed encodings, duplicate entries, hidden HTML scripts, and sensitive credentials before ingestion. Cleansing prevents stray artifacts from distorting embeddings or triggering unintended model outputs.
- **Data verification**: checking schema conformance, value ranges, cryptographic checksums, and label consistency against expected standards prior to model training.
- **Data lineage**: tracking the full lifecycle path of a dataset from initial ingestion through every transformation, filter, split, and model version that consumed it. When an incident exposes tainted outputs, lineage lets responders identify every affected model artifact.
- **Data integrity**: protecting datasets against unauthorized alteration at rest and in transit through cryptographic hashes, digital signatures, immutable storage locks, and strict write permissions.
- **Data provenance**: documenting the origin, authorship, licensing, and chain of custody of each data source. Provenance answers where a file came from and whether the organization holds the right to use it for training or inference.
- **Data augmentation**: generating controlled variations of existing samples (such as paraphrased phishing lures or rotated threat images) to expand limited training pools without copying raw external files blindly.
- **Data balancing**: adjusting class proportions through oversampling, undersampling, or weighted loss so rare security events (such as lateral movement or privilege escalation) are not drowned out by millions of benign logs.

### Structured, semi-structured, and unstructured data

AI pipelines ingest three data formats, each carrying distinct security and sanitization requirements.

| Data type | Examples in security | Primary security concern | Typical preparation step |
|---|---|---|---|
| Structured data | SQL tables, IAM role matrices, firewall CSV logs | Sensitive PII columns, class imbalance | Column masking, schema validation, sampling |
| Semi-structured data | JSON alerts, YAML policies, XML event logs, STIX feeds | Nested injection payloads, schema drift | Strict JSON schema validation, field allowlisting |
| Unstructured data | PDFs, incident emails, chat transcripts, audio, images | Embedded secrets, hidden text, cross-tenant leakage | OCR inspection, metadata stripping, ACL tagging |

Structured data fits fixed schemas and is easiest to mask field by field. Semi-structured formats carry self-describing tags where attackers may hide unexpected keys or oversized nested objects. Unstructured files such as PDFs and web pages present the highest risk because hidden white-on-white text, document comments, or embedded metadata can pass unnoticed into an embedding pipeline and carry indirect prompt injections.

### Watermarking

**Watermarking** embeds a detectable signal into datasets or AI-generated outputs to prove provenance or detect unauthorized reuse.

- **Dataset watermarking**: inserts subtle, verifiable patterns or canary records into proprietary training sets so owners can test whether an external model was trained on stolen data.
- **Output watermarking**: embeds statistical token-selection patterns into generated text or imperceptible pixel or frequency markers into synthetic images and audio. Output watermarks help defenders trace synthetic media provenance and distinguish approved organizational assets from spoofed content, though transformations such as heavy paraphrasing or re-encoding can weaken fragile watermarks.

### Retrieval-augmented generation (RAG), embeddings, and vector storage

**Retrieval-augmented generation (RAG)** connects a language model to external, updatable knowledge sources at query time so responses stay grounded in current internal facts without retraining model weights.

The RAG pipeline relies on two specialized components:

- **Embeddings**: dense numerical vectors produced by an embedding model that map text, code, or images into a high-dimensional semantic space where similar concepts sit close together. Note that embeddings are mathematical representations, not one-way cryptographic hashes; researchers have demonstrated embedding inversion techniques that reconstruct sensitive source text from raw vectors.
- **Vector storage**: specialized databases or search indexes that store embeddings alongside document chunks and metadata filters to perform fast similarity searches (such as cosine similarity or approximate nearest neighbors).

OWASP LLM08 (Vector and Embedding Weaknesses) highlights critical security gaps in RAG pipelines. If a vector store lacks document-level access control metadata, a query from an unprivileged user retrieves chunks from restricted memos solely because they are semantically similar to the prompt. Furthermore, multi-tenant RAG systems require strict tenant isolation (separate indexes or enforced metadata filters evaluated before generation) so one team's context never leaks into another team's prompt window. Finally, poisoning a shared wiki page or ticket comment injects malicious instructions into the vector index that fire whenever any user asks a related question.

## How it works in practice

To fix the RAG authorization leak and dataset integrity gap from the scenario, you enforce SHA-256 provenance verification on training batches and add mandatory ACL metadata filtering to vector indexing and retrieval.

First, record cryptographic provenance and integrity metadata when preparing a dataset snapshot:

```python
import hashlib, json
from datetime import datetime, timezone

def build_manifest(file_path: str, source_uri: str, owner: str) -> dict:
    h = hashlib.sha256()
    with open(file_path, "rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return {
        "artifact": file_path,
        "sha256": h.hexdigest(),
        "provenance": {"source_uri": source_uri, "owner": owner},
        "verified_utc": datetime.now(timezone.utc).isoformat(),
    }

manifest = build_manifest("phish_train_v3.parquet", "s3://sec-curated/phish/", "soc-ml-eng")
print(json.dumps(manifest, indent=2))
```

Second, require every ingested RAG chunk to carry an `allowed_groups` metadata array derived from the source document's ACL, and pass the authenticated caller's groups into the vector query filter before sending context to the LLM:

```python
def query_vector_store(index_client, query_embedding, user_groups: list[str], top_k: int = 5):
    if not user_groups:
        raise ValueError("Authenticated user groups are required for RAG retrieval")
    return index_client.search(
        vector=query_embedding,
        top_k=top_k,
        metadata_filter={"allowed_groups": {"$in": user_groups}},
    )
```

Notice why filtering happens inside the vector query rather than asking the LLM to "ignore unauthorized documents." Relying on prompt instructions for authorization fails whenever a prompt injection convinces the model to reveal its full context window. Filtering at the vector database guarantees restricted chunks never enter the model context.

## Common pitfalls

- **Treating embeddings as harmless anonymous numbers.** Embeddings encode semantic meaning and can leak sensitive text if stolen or inverted. Protect vector stores with encryption at rest, network isolation, and RBAC just like relational databases.
- **Indexing shared folders without preserving source ACLs.** Flattening SharePoint, Confluence, or S3 permissions into a single public vector index is the fastest way to leak executive or HR files to every employee.
- **Skipping provenance and lineage tracking for third-party datasets.** Training on unverified public archives risks hidden label poisoning, malware strings, and license violations that are impossible to untangle later without lineage logs.
- **Letting the LLM enforce document permissions in the system prompt.** Access checks belong in deterministic database filters before retrieval, never in natural-language instructions.
- **Neglecting unstructured document sanitization.** Hidden text layers in PDFs or unescaped markup in ingested tickets can smuggle indirect prompt injections straight into every future RAG response.

## Exam focus

- Differentiate **data lineage** (tracking transformations and usage paths across the pipeline), **data provenance** (origin and chain of custody), **data integrity** (verifying no unauthorized modification), and **data verification** (validating schema, quality, and labels).
- Distinguish **structured**, **semi-structured**, and **unstructured** data formats and match each to appropriate cleansing, balancing, and augmentation steps.
- Explain **watermarking** as a mechanism for tracing ownership and provenance of training datasets or AI-generated outputs.
- Describe how **RAG** retrieves **embeddings** from **vector storage** and identify key risks: cross-tenant leakage, missing ACL metadata filters, vector inversion, and poisoned knowledge-base documents.

## Summary

- AI accuracy and security depend directly on cleansed, verified, balanced, and integrity-checked input data.
- Data provenance records where data originated, while data lineage traces every transformation and model version that consumed it.
- Unstructured and semi-structured inputs carry higher risks of hidden instructions, sensitive leftovers, and schema anomalies.
- Watermarking supports provenance verification for both proprietary datasets and synthetic outputs.
- Secure RAG architectures bind source ACL metadata to every chunk in vector storage and enforce access filters before retrieved text reaches the model prompt.
