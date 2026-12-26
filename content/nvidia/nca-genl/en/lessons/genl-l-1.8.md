---
id: genl-l-1.8
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-1.8]
lang: en
title: "Selecting and using models for text embeddings"
summary: "Embeddings turn meaning into comparable vectors; distance becomes a relevance ranking. Selection is measured, not shopped: internal questions, fixed chunks, recall at k, latency, and cost. Language coverage and context limits bind real deployments before benchmark rank does. Changing the model means re-embedding the whole corpus and rebuilding the index. The deliverable is an auditable comparison report plus the reusable test set."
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
A search feature needs embeddings for English support articles today and German and Spanish manuals next quarter. Vendor benchmarks promise excellent scores, but every candidate was tested on different data. The senior engineer asks you to design the selection test, run it on the team own questions, and recommend a model with numbers the team can defend.
:::

:::predict The search team tested two embedding models on 40 handpicked questions. Model A ranks 31 expected documents in its top five and Model B ranks 29, but the questions all come from one product area and the relevance labels were written by the model vendor. What evidence should you request before selecting a model?
Build a representative, independently judged query set across the product areas and failure types, then compare both models with identical chunking, filters, and retrieval settings. Report per-query results and the cost and latency tradeoffs. The two-document gap on a narrow, vendor-labeled sample is not a defensible selection.
:::

## What you need to know

### What an embedding model does

An embedding model converts text into a dense vector of numbers that captures semantic meaning. Texts with similar meaning land near each other in vector space, so distance becomes a relevance signal. The model is usually a transformer encoder trained on large text corpora with objectives that pull related texts together and push unrelated texts apart. Embeddings power semantic search, clustering, duplicate detection, and retrieval in RAG systems. Quality depends on the match between training data and the application domain. A model trained mostly on web text may rank legal or medical passages poorly. Dimension, the length of the vector, trades expressiveness against storage and search cost. The same model must encode documents and queries, because vectors from different models cannot be compared meaningfully.

### Selection criteria

Language coverage comes first when the corpus is multilingual: check which languages were trained and tested, not only claimed. Domain fit comes second and must be measured on internal text, because public benchmarks rarely match a company corpus. Dimension and context length bound cost: longer vectors cost more storage and compute, and inputs beyond the context limit truncate silently. Latency matters for online query encoding, while throughput matters for offline corpus encoding. Licence and hosting decide whether the model runs locally, through an API, or as a NIM microservice on company GPUs. Output quality metrics for selection are retrieval measures: recall at k, meaning how often the needed passage appears in the top k results, and ranking quality measures that reward placing the best passage first. Vendor numbers are a starting hint, never the decision.

### Using embeddings correctly

Correct use is mostly consistency. Encode the corpus once per model version and store vectors with chunk text and metadata in a vector database. Encode each query with the identical model and settings at request time. Normalise vectors when the similarity measure expects it, and keep the distance metric consistent between indexing and searching. Watch input limits: long documents must be chunked before encoding, and the chunk design belongs to the corpus pipeline. Monitor drift when the corpus domain shifts, for example when a new product line adds vocabulary the model handles poorly. Re-embedding is the migration path when the model changes: encode the whole corpus with the new model, rebuild the index, and cut over after evaluation. Partial re-embedding produces mixed vector spaces that return nonsense rankings with complete confidence.

### Comparing candidates fairly

A defensible comparison uses the team own question set with known relevant passages. Run each candidate model on identical chunks and compare recall at fixed k values, latency, and cost per thousand encodings. Include a simple baseline, such as keyword search, because embeddings must beat the cheap option to justify their complexity. Repeat measurements, since index and hardware variance can reorder close candidates. Record model version, dimension, chunking, and hardware beside every result, because later questions will ask why the winner won. Hybrid search, combining keyword and vector results, often beats either alone and is a legitimate outcome of the test. The selection deliverable is a short report a senior engineer can audit: criteria, test set, numbers, winner, and known limits.

### Judging embeddings on your own questions

Embedding model selection should be settled on the questions your users actually ask, not on vendor benchmark tables. Build a test set of thirty to one hundred real questions with known relevant passages, including hard cases where several chunks sound similar but only one contains the answer. Score each candidate model by recall at a small depth, such as whether the needed chunk appears in the top five results, and inspect failures by hand to learn whether the cause is vocabulary, language, chunking, or ranking depth. Test multilingual needs explicitly if users write in more than one language, since aggregate scores hide weak languages. Include latency and index size in the comparison, because a model that doubles memory for a marginal recall gain may fail the serving budget. Once chosen, freeze the model for corpus and queries together, and treat any later change as a corpus rebuild project with its own evaluation. Retrieval quality is measurable before users ever see it. Measure it.

## How it works in practice

Run the selection like an engineer, not a shopper. First, build a question set from real support traffic: fifty questions with the known correct passages marked. Second, freeze the chunking so every candidate encodes identical passages. Third, encode the corpus and queries with each candidate, index the vectors, and measure recall at five and at ten, plus query latency. Fourth, run the keyword baseline on the same questions. Fifth, tabulate results with model versions, dimensions, and cost, and recommend a winner with its limits stated. If the German manuals arrive next quarter, the test set should already include German questions so the choice survives the expansion the product manager announced. The deliverable is the table plus the test set, which the senior engineer can rerun when a new model appears.

```python
# Retrieval recall sketch for candidate models (illustrative)
results = {
    "model_a": [True, True, False, True],
    "model_b": [True, False, False, True],
}

for name, hits in results.items():
    recall = sum(hits) / len(hits)
    print(name, "recall at k:", recall)
```

### Comparison

| Criterion | What to check | Why it binds |
| --- | --- | --- |
| Language coverage | Trained and tested languages | Missing language means missing relevance |
| Domain fit | Recall on internal passages | Public benchmarks do not match your corpus |
| Dimension and context | Vector size and maximum input | Storage, latency, silent truncation |
| Latency and throughput | Query speed and corpus encoding rate | Online feel and rebuild cost |
| Licence and hosting | Local, API, or NIM deployment rights | Legal and data residency constraints |


```oca-lab
{
  "id": "genl-1-8-embedding-evidence-branch",
  "type": "branch",
  "title": "Choose an embedding evaluation",
  "prompt": "Follow the evidence from the retrieval ticket to a defensible model comparison.",
  "start": "sample",
  "nodes": {
    "sample": {
      "prompt": "The pilot has 40 questions from one product area. Model A places 31 expected documents in the top five and Model B places 29. Vendor staff supplied all relevance labels. What should happen next?",
      "choices": [
        {
          "label": "Select Model A because it leads by two documents and has the higher pilot score.",
          "verdict": "avoid",
          "outcome": "A narrow score is mistaken for reliable evidence",
          "explain": "The sample covers one area and its labels come from an interested party. A two-document difference may reflect selection or labeling choices rather than a useful general advantage."
        },
        {
          "label": "Create a representative query set and obtain independent relevance judgments before comparing the models under matched settings.",
          "next": "comparison",
          "verdict": "best",
          "outcome": "The evaluation becomes representative and reviewable",
          "explain": "Independent labels and broader query coverage reduce two specific sources of bias. Holding chunking, filters, and retrieval settings constant makes model differences interpretable."
        }
      ]
    },
    "comparison": {
      "prompt": "The expanded set includes billing, setup, and troubleshooting queries. Model A leads on setup, while Model B retrieves more relevant results for billing and troubleshooting. Both use the same chunking and filters. How should the team decide?",
      "choices": [
        {
          "label": "Review per-area retrieval quality with latency and cost, then select against the service team's stated priorities and thresholds.",
          "verdict": "best",
          "outcome": "The choice reflects user needs and operating limits",
          "explain": "Per-area results show where each model helps. Cost and latency complete the tradeoff, so the decision follows the team's actual query mix and service constraints."
        },
        {
          "label": "Average all queries into one score and choose the model with the largest aggregate, without examining cost or latency.",
          "verdict": "avoid",
          "outcome": "Important product-area differences disappear",
          "explain": "An aggregate can hide a regression in a high-value area, and a retrieval gain may be unusable if latency or operating cost exceeds the service target."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Choosing by vendor benchmark: Public benchmarks measure other people data. Internal recall on real questions decides.
- Mixing models in one index: Vectors from different models are incomparable. One index holds one model version, fully re-embedded on change.
- Ignoring the context limit: Inputs beyond the limit truncate silently and lose the answer bearing tail. Chunk first, then encode.
- Skipping the keyword baseline: Embeddings that cannot beat keyword search on your questions add cost without value. Measure both.
- No multilingual test: A model chosen on English only may fail the announced German expansion. Test every launch language now.
:::

:::exam-lens Exam focus
- Define embeddings as semantic vectors where distance signals relevance, produced by one consistent model for corpus and queries.
- List selection criteria: language coverage, domain fit measured internally, dimension, context limit, latency, licence, and hosting.
- Explain re-embedding as the only migration path when the embedding model changes.
- Use recall at k on a known question set, against a keyword baseline, as the selection evidence.
:::

## Summary

- Embeddings turn meaning into comparable vectors; distance becomes a relevance ranking.
- Selection is measured, not shopped: internal questions, fixed chunks, recall at k, latency, and cost.
- Language coverage and context limits bind real deployments before benchmark rank does.
- Changing the model means re-embedding the whole corpus and rebuilding the index.
- The deliverable is an auditable comparison report plus the reusable test set.
