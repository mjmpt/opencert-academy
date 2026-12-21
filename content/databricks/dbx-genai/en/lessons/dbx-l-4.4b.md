---
id: dbx-l-4.4b
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-4.4]
lang: en
title: "RAG artefact elements in depth: flavour, signature, and package logging"
summary: "Inferred signatures record accidents unless reviewers correct them. Flavour decides how custom predict logic is packaged and served. Dependencies are curated imports at tested versions. Input examples become contract tests replayed on deployment. Clean environment loading is the proof of artefact completeness."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/custom-models
    title: "Deploy custom models with Model Serving (Databricks docs)"
    checked: 2026-12-19
    expect: ["custom Python code", "model signature", "Unity Catalog"]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/deploy-custom-python-code
    title: "Package your model for Model Serving (Databricks docs)"
    checked: 2026-12-19
    expect: ["pyfunc", "predict", "input example"]
  - url: https://docs.databricks.com/aws/en/mlflow/models/
    title: "Log, load, and register MLflow models (Databricks docs)"
    checked: 2026-12-10
    expect: ["Python MLflow models", "Unity Catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

The RAG checklist exists on paper, yet the first logged artefact fails deployment checks. The signature was inferred from a single string input while the chain also accepts optional context fields. Dependencies were whatever the notebook session had installed that day. Deployment testing catches shape mismatches the prompt author never saw. The engineer must deepen flavour, signature, and dependency discipline until a clean environment loads the artefact correctly.

## What you need to know

### Inferring signatures from one run bakes in accidents

Signature inference from a sample run records exactly the shapes that run happened to use, including accidental types and missing optional fields. A chain that sometimes receives context, filters, or a user identifier needs those inputs declared deliberately, with defaults stated in code where the design allows them. Inference is a starting draft that a reviewer corrects against the client contract. Test the signature with edge inputs from the requirements, not only with the example that produced it. Exam stems describing optional fields rejected at the endpoint, or clients forced to send dummy values, point at an unreviewed inferred signature. Declare the contract the application promises, then verify it.

### Flavour choice determines serving behaviour

The pyfunc flavour serves arbitrary Python logic, which suits retrieval chains that call platform clients inside predict. Other flavours suit trained estimators with narrower contracts. Choosing flavour is choosing how custom code, dependencies, and entry points are packaged for the endpoint. A chain that needs to query an index during prediction must declare that capability through its code and dependencies, not through notebook kernel state. Reviewers should read the flavour choice beside the predict implementation and ask whether the serving environment can supply everything predict touches. Stems about endpoint load failures after notebook success usually trace to flavour and dependency gaps.

### Dependencies are versions tested, not wishes

A dependency list gathered from the author session includes whatever that session accumulated, including packages the code never imports and versions nobody tested together. Curate the list to what the artefact imports, pin versions the team has run, and include platform packages such as the Databricks SDK when predict uses them. Test loading the logged artefact in a clean environment as part of release checks. This is unglamorous work that decides whether domain four deployment teaching is real. Exam options that list dependencies as latest versions to be resolved at serve time trade reproducibility for convenience and fail the artefact contract.

### Input examples are contract tests in miniature

Logged input examples should cover the shapes clients will actually send, including optional field variations and the smallest valid request. Deployment smoke tests replay those examples against the endpoint and compare outputs with expectations. When an example cannot be replayed, the signature or the code has drifted from the documented contract. Keep examples beside the signature in the artefact record so reviewers read them as one contract. The exam encodes this as a stem where deployment checks pass on the happy example and fail on a documented optional field. The fix is example coverage matched to the signature, verified in a clean load.

## How it works in practice

The example builds an input frame for signature inference and shows the curation habit: declare the full contract, then test with examples in a clean load. Model and endpoint names are placeholders for the deployment values.

```python
import pandas as pd
from mlflow.models.signature import infer_signature

examples = pd.DataFrame({
    'question': ['how do returns work?'],
    'region': ['eu'],
})
# The signature is reviewed against the client contract before logging.
signature = infer_signature(examples, pd.DataFrame({'answer': ['text']}))
```

The inference call is only the middle step. Before it, the team decides which fields the contract promises, including region in this example. After it, reviewers compare the inferred signature with that promise and replay every example shape against a clean loaded artefact. Dependencies get the same treatment: curated to imports, pinned to tested versions, loaded fresh. When a stem describes an endpoint rejecting an optional field, walk this lesson in order: was the field in the promised contract, did inference capture it, and did a clean load test replay it. The missing step is your answer. A deployment artefact is only as reproducible as its least visible dependency. List the model, the embedding model, the index or table, the prompt, and every package version before you call an assembly finished. When a serving endpoint misbehaves, that list tells you which layer to test first, and it stops the common error of rebuilding the chain while the real fault sits in an outdated index. Store the list with the model version, not in a chat message. Configuration drift is the quiet enemy of assembled systems. Endpoint names, index identities, prompt aliases, and embedding bindings are recorded at release time, then edited informally during incidents and forgotten. Schedule drift audits that compare live configuration against the release record and investigate every difference as either an approved change missing paperwork or an incident shortcut needing reversal. Drift audits are cheap when bindings are named in code and configuration, and nearly impossible when they live in notebook state. Treat the release record as the configuration source of truth, and make production edits flow through the same pipeline stages that created the record originally. Clean load testing deserves a fixed place in the release script rather than relying on reviewer memory. The script installs only the declared dependencies, loads the registered artefact by its governed name and version, replays every documented input shape, and records pass or fail per shape beside the signature. Failures then point at the exact contract clause that broke, whether an optional field, a dependency version, or an output shape. Automation matters because manual clean loads decay into author notebook loads under deadline pressure. Exam stems describing deployment checks that pass only in the author session are describing the absence of this scripted gate. Automate the proof or the proof stops existing.

### Comparison

| Discipline | Review action | Defect it catches |
| --- | --- | --- |
| Signature declaration | Compare inferred shapes with the promised contract | Optional fields rejected at the endpoint |
| Flavour selection | Read packaging beside predict code | Endpoint cannot supply what predict touches |
| Dependency curation | List imports at tested versions, clean load | Author session artefacts that fail elsewhere |
| Example coverage | Replay every documented shape on deployment | Happy path checks hiding contract drift |

Inference drafts the signature. Review and clean load testing decide whether the contract is true.

## Common pitfalls

- Accepting an inferred signature without comparing it to the promised client contract.
- Logging dependencies as whatever the notebook session happened to contain.
- Choosing a flavour that cannot package the custom retrieval logic predict needs.
- Smoke testing only the single happy example used for inference.
- Treating clean environment loading as optional release polish.

## Exam focus

- Review inferred signatures against the deliberate client contract, including optional fields.
- Match flavour packaging to the custom code predict actually executes.
- Curate dependencies to imports at tested versions and clean load the artefact.
- Replay all documented input shapes as deployment smoke tests.

## Summary

- Inferred signatures record accidents unless reviewers correct them.
- Flavour decides how custom predict logic is packaged and served.
- Dependencies are curated imports at tested versions.
- Input examples become contract tests replayed on deployment.
- Clean environment loading is the proof of artefact completeness.
