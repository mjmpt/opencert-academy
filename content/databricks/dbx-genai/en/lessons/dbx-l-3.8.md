---
id: dbx-l-3.8
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.8]
lang: en
title: "Selecting embedding model context length from documents, queries, and optimisation"
summary: "['Embedding context limits bound the chunk text a vector can represent faithfully.', 'Source structure suggests units and queries suggest matching granularity.', 'Parent child designs reconcile short queries with wider context needs.', 'Optimisation strategy changes which context choice is affordable.', 'Limits are model specific facts to read and then verify by measurement.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/ai-search/ai-search
    title: "Databricks AI Search (Databricks docs)"
    checked: 2026-12-10
    expect: ["Databricks AI Search", "Delta Sync Index"]
  - url: https://docs.databricks.com/aws/en/ai-search/retrieval-quality
    title: "AI Search retrieval quality guide (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Search retrieval quality guide", "metadata filtering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A corpus of short notices and long contracts shares one embedding setup. Notices embed well, while contract clauses rank poorly when chunks exceed what the embedding model represents effectively. Query lengths are short, optimisation budget is modest, and the team debates context length as if bigger were automatically safer. The engineer must select embedding context handling from source documents, expected queries, and the optimisation strategy.

## What you need to know

### Embedding context bounds representable chunk meaning

An embedding model compresses chunk text into a vector the index can compare with query vectors. Text beyond the models effective context cannot influence that vector faithfully, so oversized chunks produce blurry representations of their most important passages. Undersized contexts force splitting that may sever governing context. The selection therefore joins chunk design from domain two with model limits from the embedding candidate. Source documents supply the natural unit sizes, expected queries supply the matching granularity, and the model supplies the hard bound. Exam stems plant all three facts and expect the design that respects each one, rather than a round number chosen in isolation.

### Query shape argues for chunk granularity

Short factual questions match best against focused chunks that closely resemble the question. Broad synthesis questions need wider sections to answer completely. A corpus serving mostly short questions should not embed book length segments and hope the vector averages well. Conversely, splitting long contracts into sentence fragments starves synthesis queries. Read the expected query distribution in the stem as a granularity requirement. When queries mix both shapes, parent child designs from domain two resolve the tension by matching on small units and returning larger context. The embedding context choice and the chunking strategy are one decision viewed from two sides, which is why the exam places them in adjacent domains.

### Optimisation strategy changes the affordable context

Teams can optimise by changing chunks, changing the embedding model, adding metadata filters, or adding a re-ranker. Each path has a different cost and a different effect on useful context length. Spending on a long context embedding model is wasteful when metadata filters would route queries to the right subset with short chunks. Spending on elaborate chunk engineering is wasteful when the embedding bound is the binding constraint. State the optimisation strategy in the selection record, because the same corpus justifies different context choices under different strategies. Stems mentioning a limited tuning budget or a planned re-ranker are giving you this strategy fact to reason with.

### Measure embedding fit on labelled retrieval again

The empirical loop is unchanged: labelled questions, acceptable passages, ranking metrics per miss class, and eye inspection of top results. Embedding context changes reveal themselves as ranking dilution or context starvation in that measurement, not as vendor claims. Test at the chunk sizes your pipeline will actually produce, with real document types from the corpus, including the long contracts in the scenario. Record embedding model, chunk strategy, and measured recall together, so a later model swap can be compared fairly. Exam options that select context length by a slogan such as largest available fail this measurement habit every time.

## How it works in practice

The example checks candidate chunk lengths against an illustrative embedding bound supplied by the team for its chosen model. In practice the bound comes from the model documentation and is then confirmed by labelled retrieval measurement.

```python
def fits_embedding(chunk_text, model_limit_chars):
    # model_limit_chars is read from the chosen embedding model documentation.
    return len(chunk_text) <= model_limit_chars

def needs_smaller_chunks(chunks, model_limit_chars):
    return [c[:40] for c in chunks if not fits_embedding(c, model_limit_chars)]
```

The helper takes the limit as an explicit input because embedding limits are model specific facts, not universal constants to memorise. A pipeline that hard codes a limit from a previous model will silently misrepresent chunks after a model swap. The needs_smaller list is also a diagnostic: when many chunks exceed the bound, the fix is structural splitting from domain two, not hope. When few chunks exceed it, parent child retrieval may preserve context without violating the bound. Present the bound, the chunk size distribution, and the labelled ranking results together, and the context length selection becomes an evidence based design record. Keep the boundary between application code and model behaviour explicit. Put validation, formatting, and safety checks in code you control, and reserve the model call for the language task itself. When a requirement is deterministic, such as a date range or a required identifier, code should enforce it rather than hoping a prompt instruction does. Exam options that move a hard rule into prose instructions are usually the trap in this section. Edge case hunting should be scheduled, not left to inspiration. Maintain a list of awkward inputs known to break language systems, such as instructions embedded in evidence, missing fields, conflicting sources, very long inputs, and requests in each supported language. Run that list after every material change to prompts, models, retrieval, or guardrails, even when headline metrics improve. Headline metrics average over the traffic you already handle well. Edge lists probe the traffic you handle badly. Exam scenarios are built from edge lists in prose form, which is why candidates who practise with awkward inputs recognise the planted defect in a stem before reading the options. A practical context audit prevents embedding surprises when corpora evolve. Periodically sample chunk lengths from the live table and compare their distribution with the bound of the embedding model in use, reporting the share of chunks near or beyond the effective limit. Distribution drift after a chunking change or a new document type shows up in that audit before ranking metrics collapse. Pair the audit with labelled retrieval checks on the longest chunk classes, since those chunks carry the dilution risk. Exam stems sometimes describe a corpus shift toward longer documents after a context choice was made. The audit habit catches the mismatch while the fix is still a chunking adjustment rather than an emergency rebuild.

### Comparison

| Selection input | What it contributes | Design consequence |
| --- | --- | --- |
| Source documents | Natural unit sizes and structures | Structural chunk boundaries to embed |
| Expected queries | Granularity questions actually ask at | Focused chunks for factual matching |
| Embedding model bound | Text the vector can represent faithfully | Hard maximum per embedded chunk |
| Optimisation strategy | Where effort is spent instead | Filters or re-ranker may relax chunk pressure |

Embedding context, chunking, queries, and optimisation strategy form one measured decision.

## Common pitfalls

- Choosing the largest available context without checking labelled ranking outcomes.
- Embedding oversized chunks whose key passages the vector barely represents.
- Splitting to fragments for short queries and starving synthesis questions of context.
- Hard coding one models context limit into a pipeline that later swaps models.
- Ignoring cheaper optimisation paths such as metadata filters or re-ranking.

## Exam focus

- Bound embedded chunk length by the chosen embedding model documentation.
- Match chunk granularity to the expected query distribution in the scenario.
- State the optimisation strategy that justifies the context choice.
- Confirm the choice with labelled retrieval ranking measurement.

## Summary

- Embedding context limits bound the chunk text a vector can represent faithfully.
- Source structure suggests units and queries suggest matching granularity.
- Parent child designs reconcile short queries with wider context needs.
- Optimisation strategy changes which context choice is affordable.
- Limits are model specific facts to read and then verify by measurement.
