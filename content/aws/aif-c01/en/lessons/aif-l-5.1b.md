---
id: aif-l-5.1b
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-5.1]
lang: en
title: "Secure data engineering, data lineage and grounding: provenance, privacy and hallucination control"
summary: "How to document where AI data comes from (lineage, cataloging, source citation, model cards), the best practices for secure data engineering (quality, privacy-enhancing technologies, access control, integrity), and how to detect hallucinations and ground outputs with RAG, validation and confidence scores."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
    title: "AWS Glue Data Catalog"
    checked: 2026-11-24
    expect: ["data catalog"]
  - url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
    title: "What is AWS Lake Formation?"
    checked: 2026-11-24
    expect: ["lake formation"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
    title: "Amazon SageMaker Model Cards"
    checked: 2026-11-24
    expect: ["model cards"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html
    title: "Contextual grounding check (Amazon Bedrock Guardrails)"
    checked: 2026-11-24
    expect: ["contextual grounding", "grounding score"]
  - url: https://docs.aws.amazon.com/comprehend/latest/dg/how-pii.html
    title: "Detecting PII entities (Amazon Comprehend)"
    checked: 2026-11-24
    expect: ["pii"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain5.html
    title: "AIF-C01 exam guide, Domain 5 (AWS)"
    checked: 2026-11-24
    expect: ["data lineage", "confidence scoring"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A pharmaceutical company's internal research assistant answers scientists' questions from study reports and published papers. An auditor preparing for a regulatory inspection asks three questions the team cannot answer: "Which documents was this model's knowledge base built from, and who approved them? How do you know nobody altered a study report after approval? And when the assistant gives a dosage figure, how do you know it is not made up?" The data platform lead has a month to put provenance, data protection and grounding controls in place.

## What you need to know

### Source citation and documenting data origins

- **Data lineage** records where data came from, every transformation applied, and where it went: raw study report -> parsed text -> chunks -> embeddings -> knowledge base. Lineage lets you trace an answer back to its source and find everything affected if a source turns out to be wrong.
- **Data cataloging** keeps an inventory of datasets with their schema, owner, classification and location. The **AWS Glue Data Catalog** stores metadata about data in Amazon S3 and other stores; **AWS Lake Formation** adds centralized, fine-grained permissions on top.
- **Source citation** in RAG answers shows which documents and passages support each claim, so users can check them. Amazon Bedrock Knowledge Bases returns citations with generated responses.
- **Amazon SageMaker Model Cards** document a model's training data sources, intended use and evaluation, which links the model to its data lineage.

### Best practices for secure data engineering

- **Assess data quality**: check completeness, accuracy, duplicates and freshness before data is used for training or retrieval. Poor data produces poor and sometimes harmful output.
- **Privacy-enhancing technologies**: reduce exposure of personal data while keeping data useful. Examples include masking or redacting PII (Amazon Comprehend can detect PII entities; Amazon Macie finds sensitive data in S3), tokenization or pseudonymization, aggregation, and differential privacy.
- **Data access control**: least privilege on buckets, catalogs and vector stores; separate roles for ingestion, training and querying; fine-grained permissions with Lake Formation.
- **Data integrity**: make sure data is not altered without detection. Use versioning, checksums or hashes recorded at approval, write-once storage where required (such as S3 Object Lock), and audit logs of changes.

### Hallucination detection and grounding

A **hallucination** is a fluent output that is not supported by facts or sources. Techniques to reduce and detect them:

| Technique | How it works |
|---|---|
| RAG grounding | Retrieve trusted passages and instruct the model to answer only from them, with citations |
| Contextual grounding check (Bedrock Guardrails) | Scores each response for grounding (supported by the source) and relevance (answers the query); responses below your thresholds are blocked or flagged |
| Automated Reasoning checks (Bedrock Guardrails) | Validates responses against a set of logical rules and highlights unsupported claims |
| Output validation | Code checks the answer: numbers match the source, required fields exist, format is valid |
| Confidence scoring | Use scores (grounding scores, retrieval similarity scores) to decide whether to answer, add a warning, or route to a human |
| Human review | Experts check high-risk answers before use |

Contextual grounding thresholds range from 0 to 0.99. A higher threshold blocks more ungrounded content but may also block some acceptable answers, so tune it on real examples.

### Who owns each control

Provenance and grounding controls fail when nobody owns them. Name an owner for each one: the QA team owns document approval and the approval record, the data platform team owns the catalog, Object Lock settings and hash checks, the security team owns Macie findings and access reviews, and the application team owns guardrail thresholds and the output validator. Each owner reports exceptions on a fixed schedule, for example a weekly summary of quarantined files, hash mismatches and blocked answers. Blocked answers are worth reading: a spike can mean a missing document, a bad chunking setting or a new kind of question the corpus does not cover.

## How it works in practice

The data platform lead implements the controls.

```text
Research assistant: provenance and grounding controls (AUD-512)

Lineage and catalog
  s3://rd-approved-docs/ : only documents with QA approval
  Each document: metadata file (doc_id, study_id, version, approver, approved_date, sha256)
  Glue Data Catalog table "approved_docs" lists all files with owner and classification
  Lake Formation: scientists read catalog; only QA role can write to the approved prefix
  Model card for the assistant lists the knowledge base, data sources and sync schedule

Integrity
  S3 Versioning + Object Lock (compliance mode) on the approved prefix
  Nightly job recomputes sha256 and compares with the approval record -> alert on mismatch

Privacy
  Patient-level data excluded from the corpus; Macie scan on each new upload
  Comprehend PII detection on parsed text; any hit -> quarantine for review

Grounding
  Bedrock Knowledge Base with citations (doc_id, version, page)
  Guardrail contextual grounding: grounding threshold 0.85, relevance 0.7
  Output validator: every number in the answer must appear in a cited chunk
  If grounding fails or no source found -> "No approved source answers this question."
```

### What the auditor sees for one answer

```text
Question: maximum daily dose tested in study RX-221 phase II?
Answer:   The highest daily dose tested was the value in table 4 of the RX-221
          phase II report (version 3), page 37. [doc RX221-P2-CSR v3, p.37]
Grounding score 0.94, relevance 0.91 -> passed
Validator: number found in cited chunk -> passed
Lineage: RX221-P2-CSR v3, approved by QA on 2026-05-02, sha256 matches approval record
```

The auditor's three questions now have evidence: the catalog and model card show which documents were used and who approved them; Object Lock and hash checks show the documents were not altered; citations, grounding scores and the validator show the figure came from the approved source.

## Common pitfalls

- **No lineage from answer back to source.** Without it you cannot prove where a fact came from or fix all affected outputs.
- **Assuming RAG removes hallucinations.** It reduces them; add grounding checks and validation.
- **Setting grounding thresholds without testing.** Too low lets errors through; too high blocks good answers.
- **Copying sensitive data into training sets "temporarily".** Apply masking and access control before data leaves its governed store.
- **Mutable source documents.** If approved documents can change silently, every answer built on them is in doubt.

## Exam focus

- Describe data lineage, data cataloging, source citation and model cards for documenting data origins.
- Apply secure data engineering practices: quality checks, privacy-enhancing technologies, access control and integrity.
- Explain hallucination detection and grounding: RAG grounding, contextual grounding checks, output validation and confidence scoring.

## Summary

- Lineage and catalogs show where AI data came from and how it was transformed.
- Citations and model cards let users and auditors trace answers and models to sources.
- Secure data engineering covers quality, privacy-enhancing technologies, least-privilege access and integrity.
- RAG grounding, grounding scores, validation and human review reduce and catch hallucinations.
- Tune grounding thresholds on real examples and route low-confidence answers to people.
