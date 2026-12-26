---
id: dbx-l-2.6
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-2.6]
lang: en
title: "Evaluating retrieval performance with tools and metrics"
summary: "Retrieval failures and generation failures need separate measurements. Labelled questions with acceptable passage identifiers make ranking measurable. Miss classes point at chunking, embedding, filters, or metadata fixes. Aggregate metrics must be paired with inspection of individual rankings. A fluent answer from wrong evidence is a retrieval fault, not a model triumph."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/ai-search/retrieval-quality
    title: "AI Search retrieval quality guide (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Search retrieval quality guide", "metadata filtering"]
  - url: https://docs.databricks.com/aws/en/ai-search/ai-search
    title: "Databricks AI Search (Databricks docs)"
    checked: 2026-12-10
    expect: ["Databricks AI Search", "Delta Sync Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Users report that answers ignore the right manual section even though generation looks fluent. The team suspects retrieval, but opinions differ and every experiment changes something. The engineer sets up a labelled question set where each question names the passages that should be retrieved, then measures how often acceptable passages appear near the top of the ranking before touching the model.
:::

## What you need to know

### Measure retrieval separately from generation

A RAG answer can fail because retrieval never supplied the covering passage, or because generation misused a passage that was present. Measuring end to end satisfaction mixes the two faults into one number and one argument. Retrieval measurement isolates the first fault with a labelled set: questions plus the passage identifiers that would answer them. Run retrieval alone, inspect the top ranked chunks, and score them before any model call happens. Exam stems signal this objective when the symptom is right evidence missing from answers, or when correct evidence is described as present but misused, which points away from retrieval and toward generation. Naming the layer from the symptom is half the skill.

### Ranking metrics reward acceptable passages near the top

Common retrieval measures ask where acceptable passages rank. Recall at k asks what fraction of the known relevant passages appear in the first k results. Precision at k asks what fraction of the first k results are relevant at all. Reciprocal rank style measures reward placing the first relevant passage as high as possible. You do not need formula worship to use these ideas well. Compute recall style counts on your labelled set, watch how they move when chunking or embedding choices change, and always inspect a few individual rankings by eye. A metric that rises while eye inspection shows junk entering the top results is telling you the labels or the metric need attention.

### Inspect misses by class, not by anecdote

Group retrieval misses into classes such as no chunk contains the answer, the right chunk exists but ranks low, the right chunk ranks high but a filter removes it, and metadata routes the query to the wrong subset. Each class has a different fix: chunking and source coverage, embedding or chunk size, filter design, and metadata design. One angry user example belongs to some class, and finding the class matters more than the example itself. Keep miss examples with their class labels in the evaluation set, so a fix can be checked against the class it claims to repair. Stems that describe one vivid failure and offer a global model upgrade are testing this classification habit.

### Use the platform retrieval quality tooling where it fits

Databricks AI Search retrieval quality guidance covers practices such as metadata filtering and inspecting retrieval behaviour, and the same labelled set discipline applies whether you measure through a notebook calculation or through platform tooling. The tool matters less than the labelled set and the miss inspection loop. Fix the questions and acceptable passages while experiments run, record the chunking and embedding configuration beside each measurement, and compare like with like. When a stem names a retrieval quality guide or asks how to prove a chunking change helped, the expected answer is a labelled retrieval measurement with miss inspection, not an answer fluency score.

## How it works in practice

The example computes simple recall and precision style counts at a fixed cutoff from a labelled set. The numbers are less important than the habit of measuring ranking before generation.

```python
def recall_at_k(ranked_ids, relevant_ids, k):
    found = set(ranked_ids[:k]).intersection(relevant_ids)
    return len(found) / len(relevant_ids) if relevant_ids else 0.0

def precision_at_k(ranked_ids, relevant_ids, k):
    found = set(ranked_ids[:k]).intersection(relevant_ids)
    return len(found) / k if k else 0.0

ranked = ["p7", "p2", "p9", "p4"]
relevant = {"p2", "p9"}
print(recall_at_k(ranked, relevant, 3), precision_at_k(ranked, relevant, 3))
```

The sample ranking places one relevant passage second and the other third, so recall at three is complete while precision at three is two thirds. That combination tells a precise story: everything needed was found inside the cutoff, at the cost of one irrelevant passage occupying prompt space. A generation only evaluation could never tell you that story. Run the same calculation after each chunking or metadata change, and read the top ranked chunks for the worst labelled questions. In the exam, an option that reports only answer satisfaction for a retrieval suspicion has measured the wrong layer, and an option that adjusts generation for a recall failure has fixed the wrong stage.

### Comparison

| Miss class | What inspection shows | First fix to try |
| --- | --- | --- |
| No chunk contains the answer | Source or chunking gap | Admission review and structural chunking |
| Right chunk ranks low | Embedding or chunk size mismatch | Adjust chunks or embedding choice and remeasure |
| Right chunk filtered out | Metadata filter too strict | Inspect filter fields and values |
| Right chunk in prompt, answer still wrong | Generation layer fault | Move diagnosis to prompt and model stage |

The fourth row is the boundary case that proves why retrieval must be measured on its own.

For ten support questions, reviewers record one required passage per question. Eight queries retrieve that passage in the first five results, but only three place it first. Report both counts with the cutoff. The five-result set gives the generator more opportunities to find the answer, while the poor first position matters if the caller sends only one result. Inspect the two complete misses before tuning ranking. A missing passage may require an ingestion correction that a change in ordering cannot provide.

:::predict On a labelled set, the correct passage appears in the retrieved candidates for most questions but is often ranked below irrelevant passages. The team changes the generation prompt and fluency improves, while retrieval positions stay the same. What should the next experiment measure?
Measure retrieval on the fixed labelled questions before changing generation: whether a relevant passage is present and how highly it ranks. Inspect misses by source, chunk, and filter. Keep the question set stable so retrieval changes can be compared independently of answer wording.
:::

```oca-lab
{
  "id": "dbx-genai-2-6-retrieval-evaluation",
  "type": "branch",
  "title": "Diagnose retrieval before generation",
  "start": "labelled-set",
  "nodes": {
    "labelled-set": {
      "prompt": "Users say the answers ignore the right manual section. The labelled set records expected passages, and a change to the generation prompt made prose smoother without changing retrieval positions. What should the engineer measure next?",
      "choices": [
        {
          "label": "Measure passage presence and rank on the fixed labelled questions, then inspect misses by chunk, source, and filter.",
          "verdict": "best",
          "outcome": "Retrieval quality is isolated from answer fluency",
          "explain": "The expected passage labels show whether retrieval found and ranked the evidence. A stable question set makes retrieval experiments comparable.",
          "next": "miss"
        },
        {
          "label": "Keep rewriting the answer prompt until users like the wording.",
          "verdict": "avoid",
          "outcome": "The missing or low-ranked evidence remains unmeasured",
          "explain": "Better wording cannot establish that the correct passage entered the prompt. It changes generation while leaving the suspected retrieval failure unresolved."
        }
      ]
    },
    "miss": {
      "prompt": "Inspection shows that the expected passage is absent from the retrieved candidates because a metadata filter excludes its document. What is the next experiment?",
      "choices": [
        {
          "label": "Change the model temperature and leave the filter unchanged.",
          "verdict": "avoid",
          "outcome": "The expected passage stays unavailable to generation",
          "explain": "Temperature affects generation, not whether retrieval returns a filtered passage. The observed miss is upstream of the model call."
        },
        {
          "label": "Inspect the filter fields and values, correct the admission or filter rule, and remeasure the same labelled set.",
          "verdict": "best",
          "outcome": "The experiment addresses the identified retrieval miss",
          "explain": "The expected chunk is filtered out, so the first fix is in filter logic or metadata. Keep the evaluation set fixed to measure whether recall improves."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Judging retrieval by answer fluency, which mixes two fault layers into one score.
- Changing the question set between experiments, making comparisons meaningless.
- Quoting a single aggregate metric without inspecting individual misses by class.
- Upgrading the generation model when recall shows the evidence never arrived.
- Tuning chunk size by feeling instead of by labelled ranking results.
:::

:::exam-lens Exam focus
- Measure retrieval on a labelled set before any generation call is scored.
- Use recall and precision style counts at a fixed cutoff to compare experiments.
- Classify misses and fix the class you actually found.
- Keep labelled questions fixed while chunking and embedding choices vary.
:::

## Summary

- Retrieval failures and generation failures need separate measurements.
- Labelled questions with acceptable passage identifiers make ranking measurable.
- Miss classes point at chunking, embedding, filters, or metadata fixes.
- Aggregate metrics must be paired with inspection of individual rankings.
- A fluent answer from wrong evidence is a retrieval fault, not a model triumph.
