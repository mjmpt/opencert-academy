---
id: dbx-l-4.12
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-4.12]
lang: en
title: "Applying CI and CD practices to indexes, prompts, and agent components"
summary: "Index changes are verified pipeline events, not hand edits. Prompt aliases move only after candidate evaluation passes thresholds. Component fixtures locate failures before assembled tests judge them. Model, prompt, and index versions promote as one coherent set. Rollback by alias or version is rehearsed before release day."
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
:::brief Scenario
Manual release steps keep breaking the assistant. A developer updates the search index in production by hand, a prompt edit goes live without evaluation, and a tool change ships while its consumer still expects the old arguments. The engineer must put index updates, prompt promotion, and per component agent tests into a repeatable pipeline with gates.
:::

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

Read the stages as one release unit. The index sync is verified before retrieval tests trust it. The prompt candidate is evaluated before its alias moves. Components are tested with fixtures before assembled behaviour is judged. Promotion happens last, with rollback rehearsed rather than hoped for. A hand edited production prompt bypasses stages two and four at once, which is why manual releases keep producing unexplainable behaviour. In design review, ask for the gate evidence per stage and the rollback operation per promotion. Missing gates or missing rollback are the pipeline faults exam stems plant in otherwise modern sounding proposals.

Pipeline permissions follow the same least privilege logic as the application itself. The pipeline identity needs rights to sync the named index, evaluate prompt candidates, and move named aliases, and nothing broader. Overprivileged pipeline identities turn a compromised job into a production wide editor, including hot fixes nobody can attribute. Scope pipeline credentials per stage where the platform allows, log every promotion with actor and version set, and review pipeline rights quarterly. Exam stems sometimes hide production edits inside convenient pipeline superusers. The disciplined design makes the pipeline powerful only inside its named lane, with audit trails reviewers can replay after any incident.

### Comparison

| Pipeline stage | Gate that must pass | Rollback path |
| --- | --- | --- |
| Index sync or rebuild | Labelled retrieval smoke tests | Restore prior index identity binding |
| Prompt candidate evaluation | Same thresholds as release evaluation | Move the prompt alias back |
| Component tests | Fixtures for retrieval, tools, parsers | Hold promotion, fix the component version |
| Version promotion | Coherent model, prompt, and index set | Alias movement to the recorded prior set |

Promotion without gates is editing production. Gates without rollback rehearsal is half a pipeline.

A candidate prompt starts asking for a source title, but the live index returns only a document identifier. The prompt passes its isolated tests because the fixture includes both fields. Add a compatibility check that sends a representative query through the candidate retriever and verifies the fields supplied to the prompt. Run it against the index configuration intended for the target environment. Record the index revision, prompt version and application build together. For a failed release rehearsal, restore the previous combination and repeat a known query. If the old prompt requires a field removed from the current index, restoring the prompt alone will leave the application broken. Report the missing field in the release evidence so the owner can correct the deployment order.

:::predict A production index was edited by hand, a prompt bypassed evaluation, and a tool change shipped with incompatible arguments. What should the release pipeline enforce?
Version index and application dependencies together, evaluate prompt candidates on labelled data, and test tool components with fixed arguments. Record the coherent model, prompt, and index set, require gates, and rehearse rollback.
:::

```oca-lab
{
  "id": "dbx-genai-4-12-release-pipeline",
  "type": "branch",
  "title": "Gate index and prompt promotion",
  "start": "index",
  "nodes": {
    "index": {
      "prompt": "A developer changed the production index by hand after a source update. The release record still points to an earlier index identity. What must the pipeline do before promotion?",
      "choices": [
        {"label": "Run the controlled sync or rebuild, verify readiness and status, then pass labelled retrieval smoke tests.", "verdict": "best", "outcome": "Index identity is reconciled with current retrieval evidence", "explain": "Index changes are deployment events. Readiness and labelled queries verify the new dependency before the application points to it.", "next": "prompt"},
        {"label": "Accept the hand edit because the endpoint reports that an index exists.", "verdict": "avoid", "outcome": "Stale or incomplete index state can be promoted", "explain": "Existence does not prove sync completeness, readiness, or retrieval quality on the labelled set."}
      ]
    },
    "prompt": {
      "prompt": "A candidate prompt has not passed the labelled evaluation. What should the release pipeline do?",
      "choices": [
        {"label": "Hold alias movement until evaluation thresholds pass, and preserve the prior version for rehearsed rollback.", "verdict": "best", "outcome": "Promotion and recovery both have explicit gates", "explain": "The candidate must be evaluated with its model and index binding. A recorded rollback path prevents an untested prompt from becoming an unreviewable production edit."},
        {"label": "Move the production alias now and add the evaluation to the next release.", "verdict": "avoid", "outcome": "The production edit bypasses its quality gate", "explain": "Evaluation after promotion cannot prevent the candidate from affecting users. The pipeline should block promotion on threshold failure."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- Updating production indexes by hand with no readiness or retrieval verification.
- Editing live prompts directly instead of evaluating and promoting versions.
- Testing only assembled agent behaviour with no component fixtures.
- Promoting model, prompt, and index changes independently into incoherent sets.
- Skipping rollback rehearsal until an incident extends the outage.
:::

:::exam-lens Exam focus
- Run index sync and rebuilds as verified pipeline events with smoke tests.
- Promote prompts through evaluation gates and alias movement.
- Test retrieval, tool, prompt, and parser components with fixed fixtures.
- Record coherent version sets with rehearsed rollback operations.
:::

## Summary

- Index changes are verified pipeline events, not hand edits.
- Prompt aliases move only after candidate evaluation passes thresholds.
- Component fixtures locate failures before assembled tests judge them.
- Model, prompt, and index versions promote as one coherent set.
- Rollback by alias or version is rehearsed before release day.
