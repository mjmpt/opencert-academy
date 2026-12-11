---
id: dbx-l-4.12
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-4.12]
lang: en
title: "Applying CI and CD practices to indexes, prompts, and agent components"
summary: "['Index changes are verified pipeline events, not hand edits.', 'Prompt aliases move only after candidate evaluation passes thresholds.', 'Component fixtures locate failures before assembled tests judge them.', 'Model, prompt, and index versions promote as one coherent set.', 'Rollback by alias or version is rehearsed before release day.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/prompt-version-mgmt/prompt-registry
    title: "MLflow Prompt Registry (Databricks docs)"
    checked: 2026-12-10
    expect: ["Prompt Registry", "Unity Catalog"]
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

Manual release steps keep breaking the assistant. A developer updates the search index in production by hand, a prompt edit goes live without evaluation, and a tool change ships while its consumer still expects the old arguments. The engineer must put index updates, prompt promotion, and per component agent tests into a repeatable pipeline with gates.

## What you need to know

### Index updates are pipeline events with sync verification

When source tables or embedding choices change, index updates belong in the pipeline: rebuild or resync deliberately, verify readiness and status, then run retrieval checks on labelled questions. Hand edits in production skip verification and leave the application bound to an index nobody recorded. Pipeline steps state the trigger, the index identity, the readiness wait, and the retrieval smoke tests that must pass. Exam stems describing stale or half rebuilt indexes after manual changes point at this missing pipeline event. Treat index identity as a versioned dependency the pipeline promotes beside the application version.

### Prompt promotion follows evaluation, not editing access

Prompts are promoted across environments through the registry discipline of the next lesson: a candidate version is evaluated, then an alias moves. The pipeline gate runs the labelled set against the candidate prompt with its model and index binding, and blocks promotion on threshold failures. Editing the production prompt directly bypasses every gate and audit trail. Stems describing untested wording live in production are testing promotion discipline. The pipeline artefact is the evaluation record tied to the prompt version, so reviewers can see why the alias moved and roll it back by moving the alias again.

### Component tests isolate retrieval, tools, and model stages

Agent pipelines test components before assembled behaviour: retriever calls against a fixed index snapshot, tool functions with recorded arguments, prompt templates with fixed evidence, and parsers with canned generations. Component failures then locate without an end to end guessing game. Assembled tests still run, but they confirm integration rather than diagnose it. Exam stems describing a broken agent with no located stage point at missing component tests. State the test fixtures each component keeps, including index snapshots and tool argument samples, so pipeline runs stay reproducible as production data changes underneath.

### Rollback is an alias and version operation rehearsed in advance

Every pipeline stage that promotes something, a model version, a prompt alias, or an index binding, must also state the rollback operation and rehearse it. Rollback by alias movement or version redeployment is minutes of work. Rollback by reconstructing last weeks notebook state is an outage extension. Release records tie model version, prompt version, index identity, and evaluation results into one promotable set, so rollback restores a coherent set rather than mixing new code with old prompts. Stems praising fast promotion without rollback rehearsal describe half a pipeline. The exam expects both directions designed before release day.

## How it works in practice

The example lists pipeline stages as data with gates and rollback notes. A real pipeline binds each stage to workspace jobs and notifications under team ownership.

```python
PIPELINE = [
    {'stage': 'sync and verify index', 'gate': 'retrieval smoke tests pass'},
    {'stage': 'evaluate prompt candidate', 'gate': 'quality thresholds pass'},
    {'stage': 'test agent components', 'gate': 'component fixtures pass'},
    {'stage': 'promote versions and aliases', 'gate': 'rollback rehearsed'},
]
```

Read the stages as one release unit. The index sync is verified before retrieval tests trust it. The prompt candidate is evaluated before its alias moves. Components are tested with fixtures before assembled behaviour is judged. Promotion happens last, with rollback rehearsed rather than hoped for. A hand edited production prompt bypasses stages two and four at once, which is why manual releases keep producing unexplainable behaviour. In design review, ask for the gate evidence per stage and the rollback operation per promotion. Missing gates or missing rollback are the pipeline faults exam stems plant in otherwise modern sounding proposals. Test components in isolation before you test the assembled application. Call the retriever with a fixed query and inspect the passages. Call the model endpoint with a fixed prompt and inspect the raw response. Then run the chain. This order turns a vague complaint about answer quality into a located fault in one layer, and it is the order the exam expects when a stem describes a correct retrieval result followed by a malformed final answer. Configuration drift is the quiet enemy of assembled systems. Endpoint names, index identities, prompt aliases, and embedding bindings are recorded at release time, then edited informally during incidents and forgotten. Schedule drift audits that compare live configuration against the release record and investigate every difference as either an approved change missing paperwork or an incident shortcut needing reversal. Drift audits are cheap when bindings are named in code and configuration, and nearly impossible when they live in notebook state. Treat the release record as the configuration source of truth, and make production edits flow through the same pipeline stages that created the record originally. Pipeline permissions follow the same least privilege logic as the application itself. The pipeline identity needs rights to sync the named index, evaluate prompt candidates, and move named aliases, and nothing broader. Overprivileged pipeline identities turn a compromised job into a production wide editor, including hot fixes nobody can attribute. Scope pipeline credentials per stage where the platform allows, log every promotion with actor and version set, and review pipeline rights quarterly. Exam stems sometimes hide production edits inside convenient pipeline superusers. The disciplined design makes the pipeline powerful only inside its named lane, with audit trails reviewers can replay after any incident.

### Comparison

| Pipeline stage | Gate that must pass | Rollback path |
| --- | --- | --- |
| Index sync or rebuild | Labelled retrieval smoke tests | Restore prior index identity binding |
| Prompt candidate evaluation | Same thresholds as release evaluation | Move the prompt alias back |
| Component tests | Fixtures for retrieval, tools, parsers | Hold promotion, fix the component version |
| Version promotion | Coherent model, prompt, and index set | Alias movement to the recorded prior set |

Promotion without gates is editing production. Gates without rollback rehearsal is half a pipeline.

## Common pitfalls

- Updating production indexes by hand with no readiness or retrieval verification.
- Editing live prompts directly instead of evaluating and promoting versions.
- Testing only assembled agent behaviour with no component fixtures.
- Promoting model, prompt, and index changes independently into incoherent sets.
- Skipping rollback rehearsal until an incident extends the outage.

## Exam focus

- Run index sync and rebuilds as verified pipeline events with smoke tests.
- Promote prompts through evaluation gates and alias movement.
- Test retrieval, tool, prompt, and parser components with fixed fixtures.
- Record coherent version sets with rehearsed rollback operations.

## Summary

- Index changes are verified pipeline events, not hand edits.
- Prompt aliases move only after candidate evaluation passes thresholds.
- Component fixtures locate failures before assembled tests judge them.
- Model, prompt, and index versions promote as one coherent set.
- Rollback by alias or version is rehearsed before release day.
