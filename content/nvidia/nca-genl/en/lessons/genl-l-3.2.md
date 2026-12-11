---
id: genl-l-3.2
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-3.2]
lang: en
title: "Preparing large datasets for pretraining, fine-tuning, and RLHF"
summary: "['Each training stage has a data contract; mixing contracts teaches the wrong behaviour.', 'Provenance and licence records govern scraping and enable takedown propagation.', 'Tokenisation matches the target model, and formats match the training method exactly.', 'Deduplication and contamination checks protect compute and evaluation honesty.', 'Dataset quality decides model quality before training starts.']"
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/nemo-framework/user-guide/latest/overview.html
    title: "NVIDIA NeMo Framework Overview (NVIDIA)"
    checked: 2026-12-10
    expect: ["nemo", "customization"]
  - url: https://www.nvidia.com/en-us/learn/certification/generative-ai-llm-associate/
    title: "NVIDIA Generative AI LLM Certification Exam (NCA-GENL) (NVIDIA)"
    checked: 2026-12-10
    expect: ["generative ai llm", "core machine learning and ai knowledge"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Three datasets wait in the same folder with similar names: web text for pretraining, instruction examples for fine-tuning, and ranked responses for RLHF. The senior engineer refuses to launch anything until each dataset matches its stage contract. You are assigned the preparation pass for all three, with different quality bars for each.

## What you need to know

### Stage contracts for data

Each stage buys different behaviour with data. Pretraining data optimises breadth and language coverage at massive scale, tolerating noise that later stages clean. Fine-tuning data optimises instruction fidelity in the target format, where consistency matters more than volume. Preference data optimises judgement: pairs of responses with a chosen and rejected answer, or ratings against a rubric. Mixing contracts corrupts stages. Instruction formatted text inside pretraining wastes the stage, and raw web text in fine-tuning teaches rambling. The preparation job starts by writing the contract per dataset: source, licence, format, size, quality gates, and known exclusions. Preparing data without the contract produces folders full of plausible text and models that learn the wrong lesson confidently.

### Collection, scraping, and rights

Large datasets begin with collection, including scraping where permitted. Respect robots directives, terms of service, and licences, and record provenance per source so takedown or licence changes can propagate. Personal data needs purpose limitation and removal pipelines before training, because models memorise and can regurgitate. Quality filters remove boilerplate, navigation text, duplicated templates, and machine generated spam that would teach degenerate patterns. Language identification routes text to the right corpus shard and language specific processing. Sampling decisions are documented because they shape the final model character. The senior engineer review checks the provenance log first: data nobody can account for does not enter training at any stage, however large or cheap it was to collect.

### Tokenisation and formatting

Tokenisation converts text into the integer sequences models train on. The tokenizer must match the target model family, because retokenising with a different vocabulary invalidates trained embeddings. Packing sequences to the training length improves efficiency, while document boundaries are marked so examples do not bleed into each other. Fine-tuning formats wrap examples in the chat template the model expects, with system, user, and assistant roles. Preference formats store prompt, chosen, and rejected fields exactly as the optimisation method consumes them. Held out sets are carved before training and never touched by formatting passes. Format errors are training faults with perfect confidence: the model learns the broken template faithfully and fails at serving time where the template differs.

### Deduplication and quality gates

Duplicated text wastes compute and inflates memorisation, so deduplication runs at exact and near duplicate levels. Quality gates then sample the result: read random examples end to end, check label consistency for fine-tuning, and verify preference pairs actually differ in quality rather than formatting artefacts. Contamination checks ensure evaluation sets do not appear in training data, which would fabricate scores. Size reports state records, tokens, languages, and sources so compute planning rests on facts. The gates have thresholds agreed with the senior engineer, and failures route back to collection or formatting rather than into training with a shrug. Data preparation is where model quality is mostly decided. Training merely ratifies the decision the dataset already made.

### Reading samples beats trusting pipeline counts

Automated counts can confirm that a dataset is large, correctly formatted, and internally consistent. They cannot confirm that it teaches the right behaviour. Reserve time to read random records end to end from every prepared dataset, including the boring middle records that filters rarely surface. In fine tuning data, check that instructions are answerable, answers match the instruction, and formatting matches the serving template exactly. In preference data, confirm that chosen responses are genuinely better rather than merely longer, more polite, or differently formatted, since raters and models both exploit shallow cues. In pretraining corpora, spot check languages, boilerplate, and duplicated templates that statistics flatten into averages. Log sample reads with reviewer names and dates, and route failures back to collection or formatting rather than into training. A few pages of honest sample reading routinely catch defects that thousands of automated checks described politely as warnings. Budget for the reading. It is quality work, not ceremony.

## How it works in practice

Prepare the three datasets against their contracts. First, write each contract: source and licence, format, size, and exclusions, then confirm provenance logs exist for scraped text. Second, run collection filters: boilerplate removal, language identification, personal data handling, and deduplication at exact and near duplicate levels. Third, tokenise and format per stage, verifying chat templates and preference pair fields with automated assertions like the example above. Fourth, carve held out sets and run contamination checks against evaluation data. Fifth, sample read fifty records from each dataset and record gate results with token counts for compute planning. Only then does the senior engineer see launch ready datasets. The folder of similarly named files becomes three contracted artefacts, each purchasable with training compute in return for the behaviour its stage exists to teach.

```python
# Format check for a fine-tuning example (illustrative)
example = {
    "messages": [
        {"role": "system", "content": "Answer support questions briefly."},
        {"role": "user", "content": "How long is the refund window?"},
        {"role": "assistant", "content": "Refunds are available within 30 days of purchase."},
    ]
}

roles = [m["role"] for m in example["messages"]]
assert roles == ["system", "user", "assistant"], roles
print("format ok:", roles)
```

### Comparison

| Stage | Data contract | Quality gate that matters |
| --- | --- | --- |
| Pretraining | Broad licensed text, language coverage | Provenance, deduplication, contamination checks |
| Fine-tuning | Consistent instruction examples in chat format | Label consistency, format verification, held out split |
| RLHF and preference | Prompt with chosen and rejected responses | Pair quality differences are real, not formatting tricks |
| All stages | Documented sources and exclusions | Random sample reads before launch |

## Common pitfalls

- Mixing stage contracts: Web text in fine-tuning teaches rambling; instructions in pretraining waste breadth. Contract per dataset, enforced at gates.
- No provenance for scraped data: Unaccounted sources block takedown and licence compliance. Log source, terms, and date per collection.
- Tokenizer mismatch: Training with the wrong tokenizer invalidates the run. The tokenizer belongs to the target model family.
- Skipping deduplication: Duplicates waste compute and amplify memorisation, including of personal data. Dedup before tokenising.
- Contaminated evaluation: Training on benchmark data fabricates scores. Carve held out sets first and check overlap explicitly.

## Exam focus

- State the three stage data contracts: breadth for pretraining, instruction fidelity for fine-tuning, judgement pairs for preference stages.
- Explain collection duties: licence and terms compliance, provenance logging, personal data handling, quality filtering.
- Describe tokenisation and formatting rules: model matched tokenizer, chat templates, preference schemas, held out carving.
- Name gates: deduplication, contamination checks, sample reads, and token counts for compute planning.

## Summary

- Each training stage has a data contract; mixing contracts teaches the wrong behaviour.
- Provenance and licence records govern scraping and enable takedown propagation.
- Tokenisation matches the target model, and formats match the training method exactly.
- Deduplication and contamination checks protect compute and evaluation honesty.
- Dataset quality decides model quality before training starts.
