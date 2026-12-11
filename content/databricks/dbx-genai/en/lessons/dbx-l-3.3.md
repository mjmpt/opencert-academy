---
id: dbx-l-3.3
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.3]
lang: en
title: "Selecting chunking strategy from model and retrieval evaluation"
summary: "['Chunking selection is an empirical comparison on labelled retrieval.', 'Model bounds eliminate designs before metrics are compared.', 'Miss profiles point at the matching corrective strategy.', 'Parent child repair suits context starvation from small chunks.', 'The decision record preserves evidence for later corpus changes.']"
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
## Scenario

Two chunking designs are on the table for contracts. Design A uses small paragraph chunks and retrieves sharply but loses clause context. Design B uses larger section chunks and answers with context but ranks neighbouring clauses above the covering one. The team must select between them using model constraints and retrieval evaluation evidence, not by debating document aesthetics.

## What you need to know

### Evaluation evidence decides between chunking designs

Chunking selection is an empirical question once structural candidates exist. Run both designs against the labelled retrieval set and compare recall and top position quality, miss classes, and the context completeness of retrieved chunks. Then run the generation side on the same questions and check whether retrieved evidence actually supports the answers. The winning design is the one whose failure class is cheaper to repair. Small chunks with context loss often yield to parent child retrieval. Large chunks with ranking dilution often yield to metadata or re-ranking. Exam stems that offer aesthetic arguments for chunk size are testing whether you demand the labelled comparison instead.

### Model constraints enter as hard limits

The embedding model bounds useful chunk length, because text beyond its effective capacity is represented poorly however it ranks. The generation model bounds total evidence, because prompt budget spent on one oversized chunk displaces other evidence and instructions. A design that violates either bound needs structural repair, such as recursive splitting inside sections or parent child separation. These bounds are properties of the specific models in the stack, so the lesson teaches the selection method rather than universal numbers. When a stem names a model context constraint, treat it as a filter that eliminates designs before ranking metrics are even compared.

### Match the strategy to the miss class profile

Read the miss profile of each candidate. Context starvation means answers lack governing definitions, which points at parent child designs or heading metadata. Ranking dilution means covering chunks lose to neighbours, which points at smaller structural units, better metadata filtering, or a re-ranker. Boundary damage means sentences and tables are cut, which points at recursive structural splitting. Selecting the strategy from the profile prevents the common error of applying one favourite technique to every profile. The exam encodes profiles in symptom clauses, such as right step without its definition or right clause ranked fifth, and expects the matching strategy.

### Record the decision with its evidence

The selection artefact is a short record: designs compared, labelled set version, retrieval metrics per miss class, model constraints applied, prompt cost, and the chosen design with its repair plan for the losing profile. That record lets a later corpus change trigger re-evaluation instead of rediscovery. It also protects the team during review, because the choice is traceable to measurements rather than to seniority. Keep the losing design reproducible for one regression run after launch. Decision records of this kind are what a senior engineer produces, and exam options that describe the record are usually the correct ones in this objective.

## How it works in practice

The example compares two designs on labelled retrieval outcomes and selects by failure profile. Numbers are illustrative measurements a team would replace with its own labelled results.

```python
DESIGNS = {
    'small paragraphs': {'recall': 0.91, 'context_complete': 0.62, 'miss': 'context'},
    'large sections': {'recall': 0.84, 'context_complete': 0.93, 'miss': 'ranking'},
}

def choose(designs):
    return max(designs, key=lambda name: designs[name]['recall'])
```

The recall winner is small paragraphs, but the decision is not finished. Its miss class is context, which the team can repair with parent child retrieval using the same small chunks for matching. The large section design misses on ranking, which is harder to repair without shrinking the chunks it was built around. So the measured choice is small chunks plus a parent context mechanism, recorded with both profiles. Notice how model constraints still apply: parent sections returned to the prompt must fit the generation budget treated as a measured design input. Evaluation, constraints, and miss profile together make the selection. Preference for tidy documents appears nowhere. Treat every prompt change during development as an experiment with one variable at a time. Change the instruction, or the retrieved context, or the model, then rerun the same small labelled set. Changing three things at once produces a score and no explanation, and the explanation is the part you need when the score falls in production. A short run log that names the single changed variable beside the outcome is enough discipline for most teams. Development speed in this area hides a trap: it is easy to change prompts, models, and chunking in the same afternoon and attribute the result to whichever change felt most promising. Resist that attribution until a controlled run isolates the variable. A shared evaluation notebook where one variable changes per run, with results logged beside dataset and scorer versions, pays for itself within the first confusing regression. Skilled teams treat that notebook as infrastructure, not as a personal scratchpad, and they protect its labelled sets from casual edits. The discipline feels slow for a day and then makes every later decision faster, because evidence replaces debate in design reviews. Cost belongs inside the chunking comparison table beside ranking metrics. Larger chunks and parent returns spend prompt tokens on every query, so a design that wins recall by a point while doubling evidence tokens may lose the deployment decision to a cheaper near equivalent. Record prompt token distributions for each design on the labelled set, using realistic retrieval depths. Finance questions later focus on the design that nobody measured for cost during selection. The exam plants budget clauses in chunking stems for this reason. A complete selection record shows quality, miss profile, model bound compliance, and token cost together, so approvers trade consciously instead of discovering spend after praise for accuracy.

### Comparison

| Criterion | Small paragraph design | Large section design |
| --- | --- | --- |
| Retrieval recall | Higher on the labelled set | Lower, neighbours outrank clauses |
| Context completeness | Weak without governed definitions | Strong governing context included |
| Dominant miss class | Context starvation | Ranking dilution |
| Repair path | Parent child context return | Shrink units or add re-ranking |

Select by measured miss profile and repair cost, with model limits applied as hard constraints.

## Common pitfalls

- Choosing chunk size by document aesthetics instead of labelled retrieval evidence.
- Ignoring embedding and prompt bounds until the winning design overflows them.
- Treating both miss classes with one favourite strategy regardless of profile.
- Recording only the winner metric and losing the repair plan for its miss class.
- Reusing a prior corpus decision without remeasuring on the new document types.

## Exam focus

- Compare chunking designs on a fixed labelled retrieval set per miss class.
- Apply embedding and generation context bounds as hard design constraints.
- Match the corrective strategy to the dominant miss profile.
- Record the selection evidence and the repair plan for remaining misses.

## Summary

- Chunking selection is an empirical comparison on labelled retrieval.
- Model bounds eliminate designs before metrics are compared.
- Miss profiles point at the matching corrective strategy.
- Parent child repair suits context starvation from small chunks.
- The decision record preserves evidence for later corpus changes.
