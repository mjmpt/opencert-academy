---
id: dbx-l-2.5
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-2.5]
lang: en
title: "Identifying source documents that provide necessary knowledge and quality"
summary: "['Source selection starts from required questions, not from available files.', 'Authority, currency, and completeness are separate admission tests.', 'Contradicting sources must be resolved before ingestion, not by the model.', 'The source register records owners, dates, coverage, and exclusion reasons.', 'Coverage gaps found at selection time are cheap ones.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/tutorials/ai-cookbook/quality-data-pipeline-rag
    title: "Build an unstructured data pipeline for RAG (Databricks docs)"
    checked: 2026-12-10
    expect: ["unstructured data pipeline for RAG"]
  - url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
    title: "RAG on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["retrieval-augmented generation", "Delta Lake"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A support assistant project starts by ingesting every document on a shared drive. It retrieves blog posts, old release notes, and personal working files alongside current manuals, and answers mix promotional claims with normative policy. The sponsor asks which documents the application actually needs. The engineer must define source selection criteria based on the questions the assistant must answer and the quality bar each document must clear.

## What you need to know

### Start from the questions the system must answer

Source selection begins with the question set, not with the file share. List the topics users will ask about, the decisions those answers support, and the evidence each answer needs. A document earns admission if it covers a required topic at the required depth. Marketing material may cover a topic superficially while failing the depth test for a policy question. Personal working files fail the authority test even when their content happens to be right. Writing the question driven admission list first gives every later accept or reject decision a reason that can be stated in one sentence during review.

### Quality means authority, currency, and completeness

Three quality tests cover most admission decisions. Authority asks who owns the document and whether that owner can make the claim it contains. Currency asks whether the document still describes the current product, policy, or process. Completeness asks whether the document covers its topic without depending on unstated context. A document can pass one test and fail another, which is why all three are asked out loud. Exam stems plant failures in a clause each, such as a draft from two years ago or a post written by an unnamed author. Match the clause to the failed test and the admission decision follows.

### Exclude contradicting and duplicate sources deliberately

Two admitted sources that contradict each other are worse than one admitted source, because retrieval will happily surface both and generation must then invent a reconciliation. Duplicate copies with different edit dates create the same hazard in subtler form. Source selection therefore includes a contradiction and duplication pass, where near duplicates are collapsed to a single authoritative copy and contradictions are resolved by ownership or currency before ingestion. The decision and its reason belong in a source register that reviewers can audit. When a stem describes answers citing both an old and a new policy, the missing step is this reconciliation pass.

### Cover the question set and prove coverage

Admission ends with a coverage check: for each required question type, at least one admitted authoritative source must exist, and deliberately uncovered types must be named so the assistant can refuse them. Coverage gaps discovered here are cheap, because no pipeline has been built yet. Coverage gaps discovered by users are expensive and public. Keep the register of admitted sources with owner, currency date, topics covered, and exclusion reasons for rejected candidates. That register becomes the design input for chunking, filtering, and evaluation, which is why this objective sits upstream of them in the domain order.

## How it works in practice

The example encodes admission tests as a register entry per document. Each candidate is judged by the same three questions, so inclusion and exclusion decisions stay comparable.

```python
CANDIDATES = [
    {"path": "manuals/current-policy.md", "owner": "policy team", "current": True, "covers": "returns"},
    {"path": "blog/tagged-post.md", "owner": "marketing", "current": True, "covers": "returns"},
    {"path": "shared/old-notes.md", "owner": "unknown", "current": False, "covers": "returns"},
]

def admit(doc, needed_topic):
    return doc["covers"] == needed_topic and doc["current"] and doc["owner"] != "unknown"
```

The blog post passes currency but its owner cannot make normative policy claims, so the authority test rejects it for a policy question even though the topic matches. The old notes fail currency and ownership together. Only the current policy manual passes all three tests for the returns topic. Extend the register with exclusion reasons and the design review becomes a short conversation. Notice that no pipeline code appears in this lesson, because source selection is a decision discipline that precedes tooling. Exam options that jump to ingestion mechanics for a question about which documents belong have skipped the assessed step. Measure retrieval before you tune generation. A small labelled set of questions with known source passages lets you tell whether a change helped finding or only changed the wording of a wrong answer. Fix the evaluation questions while you experiment, or every comparison becomes an argument about which test was harder. When a metric moves, check a few individual retrievals by eye, because aggregates can hide a systematic miss on one document type. Freshness discipline deserves a calendar as well as a pipeline. Sources change on different rhythms, and a corpus refreshed as one lump teaches operators to ignore staleness until users notice. Stagger checks by source volatility, record last verified dates in the source register, and alert when a volatile source passes its expected refresh window. Deletion and correction flows need the same rehearsal as ingestion flows, because removing evidence safely is harder than adding it. A team that drills document withdrawal quarterly will execute a takedown calmly. A team that has never tried it will improvise during the incident that matters most. Coverage review improves when the question set is written by audience rather than by topic alone. Staff, customers, and auditors ask differently worded questions about the same policy, and a source that satisfies expert phrasing may still miss the customer phrasing retrieval must match. Listing required topics per audience exposes both gaps and deliberate refusals, such as topics only staff may ask about. The source register then shows which document covers which audience question, making admission debates concrete. Exam stems often encode audience in one clause, such as customer facing answers, and the correct source decision follows from matching authority and depth to that audience rather than to the topic label alone.

### Comparison

| Admission test | Question asked | Typical failure |
| --- | --- | --- |
| Authority | Can this owner make this claim | Promotional post used as policy evidence |
| Currency | Does this still describe the present | Old release notes answering current questions |
| Completeness | Does it cover the topic standalone | Fragment that needs unstated context |
| Coverage | Does every required topic have a source | A topic with no admitted document at all |

A document that fails any single test is excluded, however convenient its location on the share may be.

## Common pitfalls

- Ingesting the whole share because access was easy, then debugging answers built on junk sources.
- Admitting a document for topic match while ignoring authority and currency failures.
- Letting contradicting documents both enter and forcing the model to reconcile them.
- Skipping the coverage check, so required topics have no source and the assistant invents answers.
- Keeping no source register, which makes admission decisions unauditable later.

## Exam focus

- Derive admission criteria from the questions the assistant must answer.
- Test authority, currency, and completeness for every candidate document.
- Collapse duplicates and resolve contradictions before ingestion.
- Prove coverage per required topic and name deliberate refusal topics.

## Summary

- Source selection starts from required questions, not from available files.
- Authority, currency, and completeness are separate admission tests.
- Contradicting sources must be resolved before ingestion, not by the model.
- The source register records owners, dates, coverage, and exclusion reasons.
- Coverage gaps found at selection time are cheap ones.
