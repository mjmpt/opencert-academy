---
id: dbx-l-4.14
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-4.14]
lang: en
title: "Applying prompt version control and managing the prompt lifecycle"
summary: "['Prompts become versioned artefacts in a governed registry.', 'Environment aliases point at evaluated versions for deployment.', 'Evaluation gates promotion exactly as it gates model releases.', 'Lineage ties prompt versions to application behaviour and incidents.', 'Superseded versions retire for audit instead of vanishing.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/prompt-version-mgmt/prompt-registry
    title: "MLflow Prompt Registry (Databricks docs)"
    checked: 2026-12-10
    expect: ["Prompt Registry", "Unity Catalog"]
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
    title: "Evaluate and improve agents with MLflow (Databricks docs)"
    checked: 2026-12-10
    expect: ["scorers", "Evaluation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Prompt wording now lives in four notebooks and a slide deck. Production behaviour changes after edits nobody can reconstruct, and evaluation results cannot be tied to the exact prompt that produced them. The team must move prompts into version control with a lifecycle: register, evaluate, promote, monitor, and retire, using aliases the deployed application loads.

## What you need to know

### Prompts are versioned artefacts, not notebook text

The MLflow Prompt Registry stores prompts as versioned artefacts in Unity Catalog governed schemas, with template text, commit messages, and tags recording intent and context. Registration creates immutable versions that evaluation and deployment can reference exactly. This is the same artefact discipline applied to models in domain four, now for the text that steers them. Exam stems describing prompt changes nobody can reproduce point at unregistered notebook text as the fault. The corrective habit is to register every production prompt candidate as a version, with its template variables declared, before evaluation begins.

### Aliases let deployments track intent, versions preserve evidence

Deployed applications load prompts by alias, such as a production alias, so promotion moves the alias to an evaluated version without code changes or redeployment. Specific versions remain addressable for reproduction, rollback, and evaluation comparison. Hard coding a version number into application code couples deployment to a number nobody can move during an incident. Hard coding the prompt text itself is worse, recreating the notebook problem inside the artefact. The lifecycle design states which alias each environment loads and which version each alias pointed at during every evaluation and incident. Alias by intent, version by evidence, is the operating rule.

### The lifecycle gates promotion on evaluation evidence

A prompt candidate earns promotion by passing the labelled evaluation set with its model, index, and code bindings recorded. Tags can carry model compatibility, owner, use case, and test notes so reviewers read context with the version. Optimisation workflows can propose improved templates, but proposals still enter through registration and evaluation. Monitoring production traces after promotion feeds failures back as new candidates. Stems describing a prompt edit pushed live because it read well in a demo are missing every gate in this lifecycle. Register, evaluate, promote by alias, monitor, and retire with the same discipline as models.

### Lineage ties prompt versions to application versions

Tracking prompt versions alongside application versions links a deployed behaviour to the exact prompt, model, and evaluation that produced it. Incident review then starts from records instead of archaeology. Retirement completes the lifecycle: superseded versions stay readable for audit while aliases point forward. Template variable contracts belong to the lineage too, because a version expecting a region variable breaks callers that stopped sending it. Exam options that celebrate prompt agility with no registry, alias, evaluation gate, or lineage are describing the notebook chaos from the scenario in friendlier language. The registry discipline is the assessed answer.

## How it works in practice

The example registers a prompt template with tags and loads a deployment alias. Schema and prompt names are deployment values for the governed registry in use.

```python
import mlflow

mlflow.set_registry_uri('databricks-uc')
prompt = mlflow.genai.register_prompt(
    name='main.support.answer_prompt',
    template='Answer from the evidence for region {{region}}: {{question}}',
    commit_message='initial grounded template',
    tags={'owner': 'support-platform', 'use_case': 'manuals_qa'},
)
loaded = mlflow.genai.load_prompt('prompts:/main.support.answer_prompt@production')
```

The registration call creates an immutable version with declared variables and ownership tags. The load call targets the production alias, so promotion and rollback become alias operations after evaluation. Nothing about the application code embeds the template text. Reviewers can trace any production answer to a prompt version and the evaluation that promoted it. In the exam, look for this complete chain whenever prompt chaos is described: registry with versions, aliases per environment, evaluation gates before alias movement, lineage to application versions, and retirement of superseded versions. Missing links in that chain are the faults stems plant, however elegant the competing prompt wording sounds. A deployment artefact is only as reproducible as its least visible dependency. List the model, the embedding model, the index or table, the prompt, and every package version before you call an assembly finished. When a serving endpoint misbehaves, that list tells you which layer to test first, and it stops the common error of rebuilding the chain while the real fault sits in an outdated index. Store the list with the model version, not in a chat message. Configuration drift is the quiet enemy of assembled systems. Endpoint names, index identities, prompt aliases, and embedding bindings are recorded at release time, then edited informally during incidents and forgotten. Schedule drift audits that compare live configuration against the release record and investigate every difference as either an approved change missing paperwork or an incident shortcut needing reversal. Drift audits are cheap when bindings are named in code and configuration, and nearly impossible when they live in notebook state. Treat the release record as the configuration source of truth, and make production edits flow through the same pipeline stages that created the record originally. Prompt retirement deserves a closing ritual that teams often skip. When an alias leaves a version behind, confirm nothing still loads it directly by version number, archive its evaluation record with the application release it served, and keep the version readable for audit. Hard coded version references scattered through clients are the usual reason retirement stalls forever. Alias discipline from the start makes retirement a non event, because clients never named versions in the first place. Exam stems about prompts that cannot be deleted often encode hidden hard coded loads. The lifecycle answer includes hunting those loads down so superseded versions can rest without becoming undead production dependencies.

### Comparison

| Lifecycle stage | Artefact or action | Evidence kept |
| --- | --- | --- |
| Register | Immutable prompt version with template and tags | Version number, variables, owner, intent |
| Evaluate | Labelled set run against the candidate | Scores tied to model and index bindings |
| Promote | Alias moves to the evaluated version | Alias history per environment |
| Monitor and retire | Production trace review, alias advances | Lineage to application versions and incidents |

Aliases carry deployment intent. Immutable versions carry reproducible evidence.

## Common pitfalls

- Keeping production prompts as notebook text or slide deck copies nobody can version.
- Hard coding prompt text or version numbers inside application code.
- Promoting prompt edits on demo impressions without labelled evaluation.
- Moving aliases with no lineage to the application versions they served.
- Deleting superseded versions instead of retiring them for audit.

## Exam focus

- Register prompts as immutable versions in a governed prompt registry.
- Load production prompts by environment alias, never by embedded text.
- Gate alias promotion on evaluation with model and index bindings recorded.
- Preserve lineage and retire superseded versions for audit.

## Summary

- Prompts become versioned artefacts in a governed registry.
- Environment aliases point at evaluated versions for deployment.
- Evaluation gates promotion exactly as it gates model releases.
- Lineage ties prompt versions to application behaviour and incidents.
- Superseded versions retire for audit instead of vanishing.
