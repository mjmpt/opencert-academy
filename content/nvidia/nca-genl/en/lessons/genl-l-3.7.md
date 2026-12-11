---
id: genl-l-3.7
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-3.7]
lang: en
title: "Running experiments on models and pipelines"
summary: "['Experiments test pre-stated hypotheses against control baselines under frozen conditions.', 'One variable per cell attributes effects; factorial designs are deliberate exceptions.', 'Stage metrics separate retrieval failures from generation failures inside pipelines.', 'Replication on fresh samples guards against benchmark overfitting.', 'Verdicts are recorded with evidence so decisions stay reversible and teachable.']"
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

The team wants to know whether a reranker improves RAG answers, whether a smaller model suffices for classification, and whether a new chunk size helps recall. Each question tempts a quick trial, and the senior engineer insists on experiments instead: stated hypotheses, single variable changes, and recorded verdicts.

## What you need to know

### Experiment design basics

An experiment tests a hypothesis under controlled conditions. The hypothesis states the expected effect and its size: adding the reranker raises recall anchored answer accuracy by at least three points on the frozen set. Independent variables are the changes under test. Dependent variables are the measurements. Everything else is held constant or randomised. Baselines anchor interpretation: the current pipeline is the control every candidate must beat. Sample sizes are chosen so expected effects exceed measurement noise. Pre-stating success thresholds prevents post hoc victory declarations. Associate level execution means designing the matrix with the senior engineer, running cells faithfully, and reporting verdicts against the pre-stated criteria, including null results, which are findings rather than embarrassments.

### Pipelines as experimental subjects

LLM pipelines multiply the variables: chunk size, embedding model, top k retrieval depth, reranker, prompt, model, and decoding settings. Changing two at once attributes effects to neither. Factorial designs test combinations when interactions matter, at rising run counts. Sequential designs change one factor at a time along a sensible order, accepting that interactions may hide. Pipeline experiments also measure stage metrics: retrieval recall before generation quality, so a generation regression is not blamed on the prompt when retrieval starved it. Cost and latency are dependent variables in every cell, because a quality win that triples unit cost may lose the business case. The experiment log records every cell configuration in full, since pipelines have too many knobs for memory to serve as documentation.

### Execution discipline

Runs execute from frozen artefacts: dataset versions, model versions, prompts, and scoring code. Seeds are recorded where randomness exists, and nondeterministic components are measured with repetitions. Failures during runs are data: timeouts, truncated outputs, and judge disagreements get logged with the cell that produced them. Interim peeking with early stopping rules is allowed only when pre-stated, because optional stopping manufactures significance. Results are reported per cell with sample sizes and spreads, followed by the verdict against thresholds. Replication of the winning cell on a fresh sample guards against benchmark overfitting, the experimental equivalent of training on the test set. Discipline feels slow in the meeting where someone wants a decision today. It is fast compared with unwinding a wrong launch next quarter.

### From experiment to decision

Experiments end in decisions with stated confidence. Adopt, iterate, or abandon each candidate with the evidence attached. Adopted changes enter the pipeline with versions bumped and the experiment report linked. Iterated factors become the next experiment matrix, informed by which stage metrics moved. Abandoned directions are recorded with their null results so the team does not rebuy the same disappointment annually. Cost benefit closes the loop: reranker gains priced against added latency and licence cost per thousand requests. The senior engineer owns the adoption decision. Your experiment record is the evidence that makes the decision reviewable, reversible, and teachable. That record, accumulated across quarters, is the team real research asset.

### Configuration records make experiments cumulative

An experiment teaches the team only when its configuration can be replayed exactly. Record data snapshot identifiers, code and model versions, prompt templates, decoding settings, random seeds where the stack exposes them, hardware, and the full scoring setup for every cell. Store outputs and score distributions, not only headline averages, so later analysis can segment results that the original report flattened. Log failures and aborted runs with the same care as successes, because a hidden graveyard of crashed cells biases every conclusion drawn from the survivors. Number cells in a shared registry and state the hypothesis each cell was built to test, including the effect size that would count as meaningful. Review the registry periodically for duplicated effort and untested combinations. Small teams compound knowledge this way: each experiment becomes a permanent, inspectable asset. Teams without records rerun the same questions quarterly and call the repetition validation. Treat negative and inconclusive cells as first class records, because they stop the next engineer from repeating a costly dead end with fresh confidence. A registry that shows what was tried, what failed, and what remains unknown is the closest thing a small team has to institutional memory.

## How it works in practice

Design the reranker experiment completely. First, state the hypothesis: the reranker improves grounded answer accuracy by at least three points on the frozen question set at acceptable latency. Second, freeze the pipeline with retrieval recall measured as its own dependent variable, the baseline cell, and the reranker cell differing in exactly one variable. Third, size the set so a three point effect exceeds judge noise, record seeds and versions, and run both cells with repetitions. Fourth, replicate the winning cell on a fresh sample before recommending adoption. Fifth, report accuracy gain, latency change, and cost per thousand requests against the pre-stated thresholds for a senior decision. The same template then serves the smaller model and chunk size questions, each as its own single variable experiment instead of a festival of simultaneous tweaks.

```python
# Verdict check against pre-stated thresholds (illustrative)
cells = [
    {"name": "baseline", "accuracy": 0.81, "cost_per_1k": 1.20},
    {"name": "reranker", "accuracy": 0.86, "cost_per_1k": 1.45},
]

threshold_gain = 0.03
base = cells[0]
for cell in cells[1:]:
    gain = cell["accuracy"]-base["accuracy"]
    verdict = "adopt candidate" if gain >= threshold_gain else "below threshold"
    print(cell["name"], "gain:", round(gain, 3), verdict)
```

### Comparison

| Design element | Question it answers | Failure without it |
| --- | --- | --- |
| Hypothesis with effect size | What would convince us? | Victory declared on any positive wiggle |
| Control baseline | Better than what? | Expensive change beats an unnamed status quo |
| Single variable cells | Which change did this? | Two changes, zero attribution |
| Fresh sample replication | Was it benchmark luck? | Overfit winners deployed confidently |
| Cost and latency cells | Can we afford the win? | Quality gains that break unit economics |

## Common pitfalls

- Two variables per cell: Attribution dies when chunk size and reranker change together. One variable per cell, interactions only by design.
- Thresholds invented after results: Any positive result becomes a win. Pre-state effect sizes and adoption criteria with the senior engineer.
- Optional stopping on peeks: Checking until significance appears manufactures false wins. Fix sample sizes and stopping rules in advance.
- No replication sample: Benchmark tuned winners often regress on fresh data. Replicate winners before adoption.
- Quality without cost cells: Adopted gains that triple unit cost fail in production economics. Measure cost and latency in every cell.

## Exam focus

- Define experiment elements: hypothesis with effect size, variables, control baseline, thresholds, and sample sizing.
- Explain pipeline experimentation: stage metrics, single variable cells, and full configuration logging.
- State execution discipline: frozen artefacts, recorded seeds, repetitions, failure logging, and replication.
- Close with adopt, iterate, or abandon verdicts priced against cost and latency evidence.

## Summary

- Experiments test pre-stated hypotheses against control baselines under frozen conditions.
- One variable per cell attributes effects; factorial designs are deliberate exceptions.
- Stage metrics separate retrieval failures from generation failures inside pipelines.
- Replication on fresh samples guards against benchmark overfitting.
- Verdicts are recorded with evidence so decisions stay reversible and teachable.
