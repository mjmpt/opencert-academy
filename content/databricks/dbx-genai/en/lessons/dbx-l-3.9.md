---
id: dbx-l-3.9
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.9]
lang: en
title: "Selecting models from a hub or marketplace using metadata and model cards"
summary: "['Model cards supply licence, limits, language, and task facts for filtering.', 'Rights failures eliminate entries before accuracy is considered.', 'Limits and intended tasks must match the application job.', 'Version and provenance are selection risk inputs to record.', 'Evaluation budget is spent only on card survivors.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/foundation-model-apis
    title: "Databricks Foundation Model APIs (Databricks docs)"
    checked: 2026-12-10
    expect: ["Foundation Model APIs"]
  - url: https://docs.databricks.com/aws/en/mlflow/
    title: "MLflow on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["MLflow", "Unity Catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A team must pick a model for document classification from a hub listing. Several entries claim high accuracy, but cards differ on licence terms, input limits, languages, training data notes, and maintenance status. The cheapest entry forbids the intended commercial use according to its card, and another was superseded last year. The engineer must shortlist from metadata before any evaluation run.

## What you need to know

### Model cards are selection evidence, not decoration

A model card or hub listing records the facts a responsible selection needs: intended tasks, input and output shapes, context or size limits, languages, licence terms, training data summaries, evaluation notes, and version or maintenance status. Reading cards before running benchmarks prevents expensive evaluation of models that fail a hard condition such as licence or language. The exam encodes card facts in scenario clauses, such as a licence that forbids commercial redistribution or a card that limits inputs below the document size. Treat each clause as a filter. Options that skip card reading and jump to accuracy claims have ignored the assessed first step.

### Licence and usage terms are hard filters

A technically excellent model whose licence forbids the intended use is not a candidate at all. Usage restrictions, redistribution limits, and attribution duties vary by entry and belong in the selection record beside the model name. Governance domain five returns to licensing, but selection time is where the filter first bites. Stems mentioning commercial deployment, public redistribution, or modified derivatives are pointing at card terms. The disciplined habit is to copy the relevant licence statement into the shortlist rationale, so a later reviewer can see why a strong entry was rejected. Accuracy measured later cannot cure a rights problem discovered earlier.

### Limits and intended tasks must match the job

Cards state input limits, supported languages, and the tasks the model was built and tested for. A classification model with a small input limit cannot classify the long documents in the scenario without a chunking or truncation design the team must state explicitly. A model tuned for one language should not be assumed bilingual because a demo answer looked plausible. Intended task mismatches, such as using a generation tuned entry for strict extraction, fail in production shaped ways. Match card facts to application attributes from the previous lesson, and let mismatches eliminate entries before probes are scheduled.

### Version, provenance, and maintenance affect risk

Hub entries differ in who published them, which version is current, and whether the entry is maintained. A superseded entry may still run while missing fixes the current version carries. Provenance affects trust in reported evaluations and in downloadable artefacts. The selection record should name the exact entry and version chosen, the publisher, and the card version read. When a stem mentions a newer release or an abandoned listing, that fact is a risk input, not trivia. Model selection is an act of procurement as much as engineering, and cards are the procurement documents the exam expects you to read first.

## How it works in practice

The example filters hub entries by card facts before any scoring. Each filter corresponds to a clause type exam stems plant in selection scenarios.

```python
ENTRIES = [
    {'name': 'entry-a', 'commercial_ok': True, 'max_input': 8000, 'languages': ['en', 'pt']},
    {'name': 'entry-b', 'commercial_ok': False, 'max_input': 8000, 'languages': ['en', 'pt']},
    {'name': 'entry-c', 'commercial_ok': True, 'max_input': 1000, 'languages': ['en']},
]

def shortlist(entries, needed_input, needed_languages):
    return [
        e['name'] for e in entries
        if e['commercial_ok']
        and e['max_input'] >= needed_input
        and set(needed_languages).issubset(e['languages'])
    ]
```

Entry B is eliminated by licence before its accuracy is even considered, and entry C fails both the input limit and the language requirement for this application. Only entries that survive card filters deserve evaluation budget. Note that the numbers here are illustrative card facts for the exercise. In real selection they are read from the actual listing and copied into the record with the card version. The exam pattern is identical: a clause about licence, limits, or languages eliminates an otherwise attractive option, and candidates who rank by headline accuracy alone fall into the trap. Read the card, filter hard, then evaluate survivors. Treat every prompt change during development as an experiment with one variable at a time. Change the instruction, or the retrieved context, or the model, then rerun the same small labelled set. Changing three things at once produces a score and no explanation, and the explanation is the part you need when the score falls in production. A short run log that names the single changed variable beside the outcome is enough discipline for most teams. Development speed in this area hides a trap: it is easy to change prompts, models, and chunking in the same afternoon and attribute the result to whichever change felt most promising. Resist that attribution until a controlled run isolates the variable. A shared evaluation notebook where one variable changes per run, with results logged beside dataset and scorer versions, pays for itself within the first confusing regression. Skilled teams treat that notebook as infrastructure, not as a personal scratchpad, and they protect its labelled sets from casual edits. The discipline feels slow for a day and then makes every later decision faster, because evidence replaces debate in design reviews. Provenance checks deserve one concrete habit: verify that the hub entry identity matches the artefact identity at deployment time. Download counts and names are easy to copy incorrectly between similar entries, and a same named superseded version can slip into a pipeline built for its successor. Record entry name, version, publisher, and a card snapshot reference in the selection record, then confirm those values again in the deployment checklist. Licence terms can also change between versions, so the card read during selection must match the version deployed. Exam traps often hinge on versions. Reading the current card for the exact deployed version is the unglamorous step that prevents the trap from springing.

### Comparison

| Card fact | Filter it applies | Typical trap |
| --- | --- | --- |
| Licence and usage terms | Permitted commercial and redistribution use | Strong model that cannot legally be deployed |
| Input limits and task scope | Document sizes and intended task match | Long documents forced into a short input model |
| Languages | User languages in the application | Assumed multilingual support from a demo |
| Version and publisher | Currency and provenance of the entry | Superseded or abandoned listing chosen by download count |

Card filters run before evaluation. A rights or limits failure cannot be cured by a benchmark score.

## Common pitfalls

- Ranking hub entries by headline accuracy before reading licence and limit facts.
- Deploying a model whose terms forbid the commercial use in the scenario.
- Assuming language and input support that the card does not state.
- Choosing a superseded entry because its download count looked reassuring.
- Keeping no record of which card version justified the shortlist.

## Exam focus

- Read model cards and hub metadata as the first selection filter.
- Treat licence, limits, languages, and task scope as hard eliminators.
- Record entry name, version, publisher, and card facts in the rationale.
- Evaluate only card survivors against application shaped probes.

## Summary

- Model cards supply licence, limits, language, and task facts for filtering.
- Rights failures eliminate entries before accuracy is considered.
- Limits and intended tasks must match the application job.
- Version and provenance are selection risk inputs to record.
- Evaluation budget is spent only on card survivors.
