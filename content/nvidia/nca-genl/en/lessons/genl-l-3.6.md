---
id: genl-l-3.6
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-3.6]
lang: en
title: "Evaluating and refining existing models"
summary: "['Benchmarks must track production traffic or they certify a world that no longer exists.', 'Error analysis converts scores into counted failure classes that drive the plan.', 'Refine with the smallest effective lever, approved under supervision.', 'One change at a time, full benchmark reruns, and regression slices protect users.', 'Version discipline across model, prompt, corpus, and benchmark makes refinement auditable.']"
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/learn/certification/generative-ai-llm-associate/
    title: "NVIDIA Generative AI LLM Certification Exam (NCA-GENL) (NVIDIA)"
    checked: 2026-12-10
    expect: ["generative ai llm", "core machine learning and ai knowledge"]
  - url: https://docs.nvidia.com/nim/large-language-models/latest/
    title: "NVIDIA NIM for Large Language Models (NVIDIA)"
    checked: 2026-12-10
    expect: ["large language models", "inference microservice"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A deployed summarizer drifts: user complaints rise while the original launch benchmark still passes. The senior engineer assigns you an evaluation pass: reproduce the complaints on a frozen set, classify the failures, and propose the smallest refinement that fixes the dominant class.

## What you need to know

### Benchmarking existing models

Evaluation of a deployed model starts from a frozen benchmark tied to the task: representative inputs, expected properties, and scoring rubrics. Benchmarks decay as traffic shifts, so periodic refresh with production samples keeps them honest, while versioned sets preserve comparability across time. Run the current model and record scores by segment, not only the headline. Compare against the launch baseline and against the simple incumbent the model replaced, because regressions hide behind absolute numbers. Error analysis then reads failures in bulk: sample wrong outputs, tag failure classes, and count frequencies. The dominant failure class drives the refinement plan. Evaluating without error analysis produces a score and a shrug. Evaluating with it produces a work order.

### Refinement levers in order of cost

Refinements escalate in cost and risk. Prompt changes are cheapest: clearer contracts, better examples, retrieval grounding instructions. Retrieval changes come next: corpus refresh, chunking, embedding model, or reranker adjustments. Data changes follow: fine-tuning examples targeting the dominant failure class. Model changes cost most: swapping to a larger model, distillation, or further training stages. Each lever needs the benchmark rerun and a regression check on previously passing segments. The discipline is smallest effective change first, because prompt fixes deployed in an hour teach more than month long retraining retried blindly. Senior supervision approves the lever choice, since each step up the ladder commits budget and risk.

### Refinement loop discipline

The loop has fixed beats. Freeze the benchmark and scoring code. Change one lever. Rerun the full benchmark plus a regression slice. Compare distributions per segment with the baseline. Ship, iterate, or revert by pre-agreed thresholds. Shadow deployment, where the candidate scores live traffic without serving users, measures real distribution behaviour before exposure. Canary releases limit blast radius when thresholds pass. Every cycle records model version, prompt version, corpus version, and benchmark version, because refinement without version discipline becomes folklore. Teams that skip the loop ship improvements that are actually regressions on unmeasured segments, and discover it through user complaints, which are the most expensive benchmark ever invented.

### When not to refine

Some findings argue against refinement. If failures trace to a broken data source, fix the source rather than the model. If the benchmark itself no longer matches user intent, rebuild the benchmark before tuning anything to it. If segment scores show the model serving most users well and one segment badly, targeted routing may beat global refinement. If measurement noise exceeds the gap between candidates, the honest action is a larger benchmark, not a coin flip dressed as optimisation. Knowing when the answer is no change, or a different change entirely, is senior judgement the evaluation role exists to support. The associate contribution is airtight failure evidence that makes the senior call obvious.

### Refinement needs a fixed yardstick and a failure taxonomy

Model refinement earns its keep when each cycle attacks a named failure class measured on a fixed yardstick. Freeze the evaluation set and scoring method for the refinement programme, and add new production failures to a separate regression suite so the yardstick itself stays stable. Classify failures before fixing them: retrieval misses, grounding slips, format violations, tone problems, and factual errors in the model each demand different repairs. Estimate the size of each class in real traffic, because the loudest anecdote is rarely the largest loss. Change one variable per cycle where possible, such as prompt, retrieved context, or model version, and rerun the full yardstick plus cost and latency checks. Keep a refinement log connecting each change to the failure class it targeted and the measured effect. When a class stops shrinking, say so and reallocate effort. Disciplined refinement converts model improvement from a sequence of hopeful tweaks into a managed reduction of known defects. Keep the evaluation budget honest by reserving time for human review of sampled failures, because automated scores alone miss tone, safety, and instruction problems that users notice first. A refinement cycle that cannot point to a smaller failure class, measured on the fixed yardstick at equal or lower cost, has not yet improved the system, however busy the changelog looks. Recording that discipline protects the team from celebrating activity while users experience the same defects.

## How it works in practice

Run the refinement investigation end to end. First, freeze a benchmark from recent production transcripts with the required properties scored explicitly: decisions, owners, deadlines. Second, score the deployed model and tag every failure, counting classes as in the example code. Third, check the dominant class, missing deadlines, against rival causes: prompt contract omits deadlines, transcripts bury them, or the model truncates long inputs. Fourth, pick the smallest lever matching the cause, have the senior engineer approve it, and rerun the full benchmark plus regression segments. Fifth, shadow the candidate on live traffic before canary release. The launch benchmark passing while users complain is explained by benchmark decay, and the refreshed benchmark converts anecdotal complaints into a counted failure class with a targeted, measured fix.

```python
# Failure class counts from an evaluation pass (illustrative)
failures = [
    "missing_deadline", "wrong_owner", "missing_deadline",
    "invented_decision", "missing_deadline", "overlong",
    "wrong_owner", "missing_deadline",
]

counts = {}
for failure in failures:
    counts[failure] = counts.get(failure, 0) + 1
print(sorted(counts.items(), key=lambda item: item[1], reverse=True))
```

### Comparison

| Lever | Typical cost | First symptom it addresses |
| --- | --- | --- |
| Prompt contract change | Hours | Format drift, missing required fields |
| Retrieval refresh | Days | Stale or missing grounding facts |
| Fine-tuning on failures | Weeks | Dominant repeated behaviour class |
| Model swap or more training | Weeks plus budget | Capability ceiling on the task |

## Common pitfalls

- Trusting the launch benchmark: Traffic drifts and benchmarks fossilise. Refresh sets from production while versioning for comparability.
- Headline scores without error analysis: A passing average with rising complaints means unexamined failure classes. Tag and count failures every evaluation.
- Refining the wrong lever: Retraining cannot fix a missing prompt field, and prompts cannot fix stale retrieval. Match lever to failure cause.
- One change, no regression slice: Fixes that break previously passing segments ship blind. Always rerun regression segments.
- No version discipline: Model, prompt, corpus, and benchmark versions decide what results mean. Record all four per cycle.

## Exam focus

- Define benchmark evaluation for existing models: frozen sets, segment scores, baseline comparisons, failure tagging.
- Order refinement levers by cost: prompt, retrieval, targeted data and fine-tuning, then model changes.
- Describe loop discipline: one change, full rerun, regression checks, shadow and canary deployment, version records.
- Recognise no-refine findings: broken sources, stale benchmarks, routing answers, and noise sized gaps.

## Summary

- Benchmarks must track production traffic or they certify a world that no longer exists.
- Error analysis converts scores into counted failure classes that drive the plan.
- Refine with the smallest effective lever, approved under supervision.
- One change at a time, full benchmark reruns, and regression slices protect users.
- Version discipline across model, prompt, corpus, and benchmark makes refinement auditable.
