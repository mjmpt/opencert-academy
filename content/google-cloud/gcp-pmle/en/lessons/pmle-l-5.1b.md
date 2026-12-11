---
id: pmle-l-5.1b
exam: gcp-pmle
exam_version: "English exam guide PDF at professional_machine_learning_engineer_exam_guide_english.pdf (PDF metadata created 2026-06-25; no version number printed). The certification page also links an older guide, professional_machine_learning_engineer_exam_guide_english_3.1_final.pdf (PDF metadata 2024-09-20, Vertex AI wording, different weights): which one applies to the live exam is to confirm."
objective_ids: [pmle-5.1]
lang: en
title: "Building pipelines with Agent Platform Pipelines components"
summary: "['Pipelines compose single job components by artefacts.', 'Parameters carry versions and thresholds between tasks.', 'Definitions are versioned production code.', 'Reuse requires declared inputs for safety.', 'Tests prove gates block before production does.']"
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/pipelines/introduction
    title: "Introduction to Gemini Enterprise Agent Platform Pipelines (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Gemini Enterprise Agent Platform Pipelines"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/experiments/run-training-job-experiments
    title: "Run training job with experiment tracking (Google Cloud)"
    checked: 2026-12-10
    expect: ["Run training job with experiment tracking"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/get-online-predictions
    title: "Get online inferences from a custom trained model (Google Cloud)"
    checked: 2026-12-10
    expect: ["Get online inferences from a custom trained model"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

The churn pipeline sketch is approved and the team starts implementation. One engineer writes a monolithic script that builds features, trains, evaluates and deploys in a single component. A failed evaluation forces a full rerun. The lead splits the definition into components with typed inputs and outputs, cached stage results where safe, and experiment linkage, so stages rerun independently and artefacts stay inspectable.

## What you need to know

### Components with inputs, outputs and parameters

Agent Platform Pipelines builds on a pipeline definition composed of components, typically Python functions or containerised steps, wired together so outputs of one task become inputs to the next. The build pipeline documentation covers compiling definitions and submitting runs. Each component should do one stage job: build features, train, evaluate, register or deploy. Parameters carry data locations, model settings and thresholds between tasks and from the run submission. Typed outputs keep the wiring honest, because a component cannot silently consume a file nobody declared.

Component size is an operations decision. Large components hide dependencies and force expensive reruns. Small components expose stage boundaries and let the team rerun evaluation without retraining. The natural grain follows artefact boundaries from the architecture lesson. Inside a component, standard practice applies: read inputs from declared locations, write outputs to declared locations, log metrics to the experiment record, and fail loudly on contract violations. Pipeline code is production code with reviews, tests and versioned definitions.

### Compilation, submission and run records

A pipeline definition compiles into a submittable form, then a pipeline job submits a run with parameters for that execution. The run record should carry the definition version, parameter values, task states and artefact references. Operators read run records during failures to locate the stage that stopped and the artefact it consumed. Keep definition versions beside model versions, because a definition change can alter behaviour as surely as a model change. Rollback of a pipeline definition follows the same change discipline as application code.

Local testing of components before pipeline submission saves expensive iterations. Unit test the evaluation gate logic with canned reports that pass and fail. Test feature components against small fixtures with known point in time properties. Pipeline level tests then cover wiring, parameters and failure propagation on miniature data. Teams often skip the component tests because the pipeline framework feels like the product. The framework only moves artefacts. Your components decide quality.

### Caching, reuse and safe shortcuts

Pipeline systems can reuse task results when inputs and code are unchanged, which makes reruns cheaper and faster. Reuse is safe only when component inputs capture everything that affects outputs, including data versions and external references. A component that reads a live table by name without a version parameter can be wrongly reused after the table changes. Declare data identifiers as parameters, or disable reuse for components with undeclared live dependencies. Speed obtained by skipping changed inputs is a correctness incident queued for later.

Experiment linkage composes with reuse. Training components attach runs to experiments, evaluation components log gate metrics, and deployment components reference registry versions. The pipeline run record then joins the experiment records into one auditable history per refresh cycle. When finance asks what a monthly refresh costs, task level records answer by stage. When quality moves, the same records locate the stage whose inputs changed. Composition discipline is what turns a workflow tool into an MLOps system.

## How it works in practice

The snippet shows the component pattern in distilled form: one stage, declared inputs, declared outputs, metrics logged. Real definitions add decorators and wiring per the pipeline documentation.

```python
# score_model_on_table is a team component in the same pipeline module.
def evaluate_component(model_uri: str, eval_table: str,
                       recall_floor: float) -> dict:
    report = score_model_on_table(model_uri, eval_table)
    metrics = {
        "recall_at_budget": report.recall_at_budget,
        "gate_pass": report.recall_at_budget >= recall_floor,
    }
    return {"evaluation_report": report.uri, "metrics": metrics}
```

The component receives every influence as a parameter: the exact model artefact, the evaluation table identifier and the recall floor the gate enforces. That declaration is what makes caching safe and reruns comparable, because unchanged inputs imply unchanged outputs. In the full definition, the pipeline wiring passes the training component output into this component and routes the gate result to registration. Test the gate branch with a canned report below the floor during development, and confirm the pipeline run stops before registration. A gate that has never been seen to block is an untested gate.

Component testing deserves the same gravity as model testing because pipeline logic promotes models. The evaluation gate component gets unit tests with canned reports covering pass, quality block and incomparable evaluation identifiers. Feature components get fixture tests with point in time properties asserted row by row, including events exactly at window boundaries. Deployment components get tests against stubbed traffic state proving rollback parameters restore incumbent shares. Pipeline level tests then run miniature end to end executions on tiny fixtures, verifying wiring, parameter propagation and failure propagation between stages. Definition reviews treat component code as production code with owners and change records, since a silent component change alters promotion behaviour as surely as a model change. Caching tests belong in the suite as well: mutation of a declared input identifier must invalidate reuse, while identical inputs may reuse safely. Teams that invest here debug pipeline incidents in minutes because contracts and tests localise faults to a component boundary. Teams that skip component tests debug by rerunning expensive pipelines and reading logs across stage boundaries that were never made explicit. The framework moves artefacts between components. The tests decide whether those artefacts deserve trust.

Pipeline definition reviews benefit from a stage cost table. Each component run history reports duration and infrastructure cost by stage, surfacing the expensive steps that optimisation should target first. Feature builds over full history often dominate retrain cost, which argues for incremental windows with parity checks rather than blind cuts. Evaluation components running on large gold sets may cost more than training for small models, arguing for stratified samples with segment guarantees. Publishing stage costs beside quality gates lets finance and engineering negotiate trade offs with numbers. Pipelines that hide stage costs invite optimisation theatre aimed at the cheapest stage instead of the governing one.

### Comparison

| Component habit | Benefit | Risk avoided |
| --- | --- | --- |
| One stage per component | Independent reruns by stage | Full pipeline rerun on evaluation failure |
| Declared inputs and outputs | Honest wiring and caching | Live reads hidden inside code |
| Versioned definition | Auditable runs | Silent behaviour change |
| Component tests | Gate branches proven locally | First gate failure happens in production |
| Experiment linkage | Joined audit history | Metrics scattered across systems |

Good pipeline definitions are mostly good component contracts. Declared inputs make reuse safe, stage boundaries make reruns cheap, and experiment linkage makes runs auditable. The framework supplies orchestration. The team supplies contracts, tests and gates.

## Common pitfalls

- Monolithic components that force full reruns after late stage failures.
- Live data reads with no version parameter, breaking safe reuse.
- Untested gate branches that never demonstrably block a promotion.
- Pipeline definitions changed without version discipline.
- Skipping component tests because the framework feels like the product.

## Exam focus

- Define components with declared inputs and outputs.
- Compile definitions and submit runs with recorded parameters.
- Test components and gate branches locally.
- Make caching safe through declared data identifiers.
- Link pipeline runs to experiment records.

## Summary

- Pipelines compose single job components by artefacts.
- Parameters carry versions and thresholds between tasks.
- Definitions are versioned production code.
- Reuse requires declared inputs for safety.
- Tests prove gates block before production does.
