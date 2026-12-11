---
id: dbx-l-2.7
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-2.7]
lang: en
title: "Designing advanced chunking strategies for retrieval systems"
summary: "['Advanced chunking strategies each repair a named structural failure.', 'Parent child designs match on small text and answer from larger context.', 'Headings, clauses, and steps are splitter signals to use first.', 'Semantic grouping is a fallback for text without usable structure.', 'No strategy ships without beating the baseline on the labelled set.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/ai-search/retrieval-quality
    title: "AI Search retrieval quality guide (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Search retrieval quality guide", "metadata filtering"]
  - url: https://docs.databricks.com/aws/en/agents/tutorials/ai-cookbook/quality-data-pipeline-rag
    title: "Build an unstructured data pipeline for RAG (Databricks docs)"
    checked: 2026-12-10
    expect: ["unstructured data pipeline for RAG"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Baseline structural chunking works for manuals, but the corpus expands to contracts with nested clauses, long reports with repeated summaries, and procedure documents where a step depends on a definition pages earlier. Simple paragraph chunks retrieve steps without their governing definitions. The engineer must design advanced chunking strategies and state the retrieval problem each one solves.

## What you need to know

### Advanced strategies fix specific structural failures

Advanced chunking is not a synonym for smaller chunks. Each strategy answers a named failure. Recursive splitting that respects headings, paragraphs, sentences, and words in that order prevents mid sentence cuts while still bounding size. Parent child designs store small chunks for matching and return their larger parent section for context, so ranking uses precise text while the prompt receives governing definitions. Hierarchical designs attach summary and heading context to fine grained chunks. Semantic splitting groups sentences by meaning where no reliable markup exists. Selecting among them starts from the failure class in the labelled retrieval set, exactly as the previous lesson drilled. An option that applies a fashionable strategy without naming its failure class has skipped the design step.

### Parent child designs separate matching from context

The matching problem and the answering problem want different chunk sizes. Ranking sharpens with focused text that closely resembles the query. Answering needs enough surrounding context to interpret conditions, exceptions, and definitions. Parent child chunking serves both by embedding the small child and returning the parent section when the child ranks highly. The contract must state child size logic, parent boundaries from document structure, and how citations point back to exact locations. Cost enters the design too, because larger parents consume prompt budget. Exam stems describing precise ranking starved of context, or rich context with vague ranking, are pointing at this separation of concerns.

### Structure aware splitting uses markup before statistics

Contracts carry clause numbers, reports carry headings and captions, and procedures carry ordered steps. Splitting software that reads those signals first produces chunks that respect authorship, with statistical methods reserved for long unstructured runs. Heading paths attached as metadata restore governing context for short chunks. Table aware handling keeps captions and header rows with their data. The order is the same discipline as baseline structural chunking, extended to messier documents. Where markup is absent or unreliable, sentence grouping by similarity is the fallback, and its cost and instability must be accepted knowingly. A stem that supplies clause numbering or heading paths is handing you the splitter design in its facts.

### Evaluate advanced strategies against the baseline

Every advanced strategy must beat the structural baseline on the labelled retrieval set, per miss class, or it is complexity without benefit. Parent child designs should raise context completeness at the same recall. Semantic designs should reduce boundary damage on unmarked text. Record prompt token cost alongside ranking gains, because a strategy that retrieves perfectly and overflows the prompt has moved the failure downstream. Keep the baseline configuration in the experiment log so regressions are visible. The exam rewards this comparison discipline and punishes strategy selection by novelty, which is the trap in options that name a technique without a measured failure it repairs.

## How it works in practice

The example implements recursive splitting in simplified form: try heading boundaries, then paragraph boundaries, then a hard length guard. A production version adds metadata and parent linking around the same skeleton.

```python
def split_recursive(text, max_chars):
    if len(text) <= max_chars:
        return [text]
    parts = text.split('\n\n')
    if len(parts) == 1:
        return [text[:max_chars], text[max_chars:]]
    chunks = []
    current = ''
    for part in parts:
        if len(current) + len(part) + 2 <= max_chars:
            current = (current + '\n\n' + part).strip()
        else:
            if current:
                chunks.append(current)
            chunks.extend(split_recursive(part, max_chars))
            current = ''
    if current:
        chunks.append(current)
    return chunks
```

Trace a long section through the function. Paragraph boundaries are tried before any hard cut, the length guard is respected, and oversized single paragraphs fall through to the final guard. That cascade is the design pattern to internalise, whatever the library. Parent child linking would wrap this splitter by recording, for each small chunk, the identifier of the structural section it came from. Evaluation then compares this cascade against flat splitting on the labelled set, miss class by miss class. If the advanced design does not win on the class it was built for, revert to the baseline and keep the simpler system. Keep ingestion idempotent in your head while you read any pipeline description. Ask what happens when the same document arrives twice, when a document is withdrawn, and when a correction replaces an earlier version. A pipeline that appends without a stable document key will eventually retrieve both the old and the new wording and present the contradiction to the model as if both were current. Stable keys, source metadata, and a deletion path are retrieval features, not housekeeping details. Freshness discipline deserves a calendar as well as a pipeline. Sources change on different rhythms, and a corpus refreshed as one lump teaches operators to ignore staleness until users notice. Stagger checks by source volatility, record last verified dates in the source register, and alert when a volatile source passes its expected refresh window. Deletion and correction flows need the same rehearsal as ingestion flows, because removing evidence safely is harder than adding it. A team that drills document withdrawal quarterly will execute a takedown calmly. A team that has never tried it will improvise during the incident that matters most. Parent child designs need one extra contract clause that teams often omit: the citation target. When a small child chunk wins the ranking and its parent section enters the prompt, citations must still point to the precise location inside the parent that supports the claim. Record child identifiers, parent identifiers, and offsets or section paths at chunk creation so the answer stage can cite exact locations. Without that clause, parent child retrieval improves answer context while degrading citation precision, trading one measured gain for an unmeasured loss. Add citation precision checks to the labelled evaluation whenever parent returns are introduced, and the trade remains honest.

### Comparison

| Strategy | Failure it repairs | Main cost to watch |
| --- | --- | --- |
| Recursive structural splitting | Mid sentence and mid table cuts | Implementation care at boundaries |
| Parent child retrieval | Precise ranking with starved context | Prompt budget spent on parent sections |
| Heading aware metadata | Short chunks losing governing context | Metadata design and filter correctness |
| Semantic sentence grouping | No usable markup in the source | Compute cost and unstable boundaries |

Choose the strategy from the miss class, then prove the gain against the structural baseline.

## Common pitfalls

- Adopting a named advanced strategy without identifying the failure it must repair.
- Shrinking chunks uniformly and calling the result advanced, while context starvation worsens.
- Returning parent sections with no prompt budget accounting.
- Using semantic grouping where reliable headings and clauses already exist.
- Shipping the complex splitter without a baseline comparison on labelled questions.

## Exam focus

- Name the structural failure class before selecting an advanced strategy.
- Use parent child designs to separate ranking precision from prompt context.
- Prefer markup aware boundaries and reserve similarity grouping for unmarked text.
- Beat the structural baseline on labelled retrieval, with prompt cost recorded.

## Summary

- Advanced chunking strategies each repair a named structural failure.
- Parent child designs match on small text and answer from larger context.
- Headings, clauses, and steps are splitter signals to use first.
- Semantic grouping is a fallback for text without usable structure.
- No strategy ships without beating the baseline on the labelled set.
