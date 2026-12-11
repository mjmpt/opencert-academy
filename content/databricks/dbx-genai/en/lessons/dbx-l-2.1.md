---
id: dbx-l-2.1
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-2.1]
lang: en
title: "Applying a chunking strategy for document structure and model constraints"
summary: "['Chunk boundaries decide which evidence can be retrieved together.', 'Document structure creates boundaries and size limits refine them.', 'Metadata restores heading context and supports filtering and citations.', 'Sample sizes in examples are starting points to test, not vendor defaults.', 'Read boundary chunks before trusting any splitting rule.']"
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

A manuals corpus mixes long policy PDFs, short notices, and HTML pages with clear headings. The first ingestion job splits every document into fixed length pieces, cutting sentences in half and separating a heading from the paragraph it introduces. Retrieval returns fragments that almost answer questions, and the model fills the gaps with guesses. The engineer must choose a chunking strategy that respects document structure and fits downstream model constraints.

## What you need to know

### Chunking decides what retrieval can find

Retrieval can only return whole chunks, so chunk boundaries decide which evidence can stand together in one prompt. A chunk that starts mid sentence and ends before the condition that governs it forces the model to guess the missing context. Document structure is the first guide to boundaries. Headings, sections, paragraphs, list items, and table captions exist because authors judged those units meaningful. Respecting them keeps a definition with its heading and a procedure step with its neighbours. Fixed length splitting ignores that authorship and is defensible mainly for flat text with no reliable structure, a case the scenario explicitly is not.

### Model constraints bound chunk size from above

The embedding model defines how much text one chunk can represent, and the generation model defines how much evidence the prompt can carry alongside the question. Oversized chunks dilute the embedding with unrelated material and consume context that later evidence needs. Undersized chunks lose governing context and multiply the number of near duplicate retrievals. The practical method is to start from structural units, then adjust length by testing retrieval on labelled questions. Treat any sample size in a worked example as a starting point for your own corpus, not as a vendor default. The exam expects structure first and size as a tested constraint, not the reverse order.

### Carry metadata that restores context at retrieval time

A chunk should carry its document identity, heading path, and page or location so the prompt can present evidence coherently and citations can point somewhere exact. Parent heading text is especially valuable for short sections, because a heading such as exceptions governs the paragraph beneath it. Metadata also supports filtering, so a question about one product version does not retrieve chunks from another. When you design chunks, list the metadata beside the text and decide which fields a retriever may filter on. Stems that mention wrong version answers or citations that point at whole documents usually indicate missing chunk metadata, not a weak model.

### Validate chunking with retrieval queries, not impressions

Read a sample of generated chunks and ask a blunt question of each one: could a person answer a likely question from this chunk alone. Test the boundary cases that fixed splitting breaks, such as a heading separated from its paragraph and a table split between header and rows. Then run labelled questions through retrieval and inspect whether the covering chunk ranks near the top. Chunking choices that look tidy in a folder listing can still fail this test. The disciplined habit is to print chunks with metadata, eyeball boundary quality, and only then measure ranking on the labelled set.

## How it works in practice

The example splits text on heading lines first and only then applies a length guard, illustrating structure before size. The numeric guard is an example starting point for testing, not a prescribed default.

```python
def split_on_headings(text, max_chars=1200):
    chunks, current = [], []
    for line in text.splitlines():
        if line.startswith('#') and current:
            chunks.append('\n'.join(current).strip())
            current = [line]
        else:
            current.append(line)
    if current:
        chunks.append('\n'.join(current).strip())
    return [c for c in chunks if len(c) <= max_chars]
```

Notice the order of operations. Headings create boundaries first, because they carry meaning. The length guard exists to respect downstream constraints, and chunks that exceed it need a secondary split on paragraphs or sentences rather than a blind cut. In the manuals scenario, a policy clause stays under its heading, a procedure stays in sequence, and a short notice remains whole. If a stem describes sentences cut in half or headings orphaned from their sections, the corrective choice is structural splitting with metadata, followed by measurement. Fixed length as a first resort is the signature of the faulty prototype. Keep ingestion idempotent in your head while you read any pipeline description. Ask what happens when the same document arrives twice, when a document is withdrawn, and when a correction replaces an earlier version. A pipeline that appends without a stable document key will eventually retrieve both the old and the new wording and present the contradiction to the model as if both were current. Stable keys, source metadata, and a deletion path are retrieval features, not housekeeping details. Freshness discipline deserves a calendar as well as a pipeline. Sources change on different rhythms, and a corpus refreshed as one lump teaches operators to ignore staleness until users notice. Stagger checks by source volatility, record last verified dates in the source register, and alert when a volatile source passes its expected refresh window. Deletion and correction flows need the same rehearsal as ingestion flows, because removing evidence safely is harder than adding it. A team that drills document withdrawal quarterly will execute a takedown calmly. A team that has never tried it will improvise during the incident that matters most. Boundary inspection deserves one concrete drill. Print ten consecutive chunks from one long document with their heading metadata and read them as a stranger would, asking at each boundary what context was lost or carried. Pay special attention to the first chunk of a section, the chunk containing a table, and any chunk shorter than its neighbours, because those three positions concentrate boundary defects. Mark each problem chunk with the missing context it needs, such as a governing heading or a preceding condition, and convert those marks into splitter rules. A splitter tuned on printed boundaries behaves better than one tuned on average lengths, because retrieval failures happen at boundaries first and in averages never.

### Comparison

| Splitting basis | Keeps together | Risk if ignored |
| --- | --- | --- |
| Headings and sections | A rule with the heading that governs it | Orphaned paragraphs retrieved without their heading |
| Paragraphs and lists | Steps and conditions in sequence | A step retrieved without its prerequisite |
| Tables with captions | Header row with its data rows | Numbers retrieved with no column meaning |
| Length guard applied second | Chunks sized for embedding and prompt limits | Diluted embeddings or overflowed context |

Structure creates the boundaries and size limits refine them. Reversing that order is the defect the scenario describes.

## Common pitfalls

- Splitting every document at a fixed character count regardless of headings or tables.
- Retrieving chunks without heading or document metadata, so context and citations suffer.
- Choosing chunk size without testing against the embedding and prompt constraints in use.
- Judging chunk quality by folder listings instead of reading boundary chunks.
- Treating sample sizes from an example as vendor defaults for a different corpus.

## Exam focus

- Choose boundaries from headings, sections, paragraphs, lists, and tables first.
- Apply embedding and prompt size constraints as a second refinement step.
- Attach document, heading, and location metadata to every chunk.
- Validate by reading boundary chunks and testing labelled retrieval questions.

## Summary

- Chunk boundaries decide which evidence can be retrieved together.
- Document structure creates boundaries and size limits refine them.
- Metadata restores heading context and supports filtering and citations.
- Sample sizes in examples are starting points to test, not vendor defaults.
- Read boundary chunks before trusting any splitting rule.
