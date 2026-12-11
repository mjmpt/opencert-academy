---
id: dbx-l-4.5
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-4.5]
lang: en
title: "Registering a model to Unity Catalog using MLflow"
summary: "['Unity Catalog registration publishes models as governed assets.', 'Versions and aliases make promotion and rollback clean operations.', 'Catalog placement and privileges govern the model lifecycle.', 'Lineage ties production behaviour to producing evidence.', 'Run artefacts are development output, registered versions are releases.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow/models/
    title: "Log, load, and register MLflow models (Databricks docs)"
    checked: 2026-12-10
    expect: ["Python MLflow models", "Unity Catalog"]
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/
    title: "What is Unity Catalog (Databricks docs)"
    checked: 2026-12-10
    expect: ["Unity Catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

The RAG artefact is logged and tested in an experiment. Production teams now need a governed, named version they can deploy, permission, and roll back without hunting through notebook runs. The engineer must register the model to Unity Catalog through MLflow, with catalog and schema discipline, aliases or versions the deployment process can target, and permissions reviewers can audit.

## What you need to know

### Registration publishes a governed model identity

Logging a model to an experiment records a run artefact. Registering to Unity Catalog publishes that artefact under a three part name in a catalog and schema, where access is governed like other data assets. The registered model becomes the deployable unit that serving endpoints, aliases, and promotion processes reference. Teams stop deploying run ids copied from notebooks and start deploying named versions with lineage back to the run that produced them. Exam stems contrasting experiment artefacts with governed production models point at this step. Registration is the moment a model becomes an organisational asset instead of a personal run output.

### Version and alias discipline drive deployment

Registered models carry versions, and aliases can point at versions for environments, such as a production alias the serving process targets. Deployment then promotes an alias after evaluation, and rollback moves the alias back, without rebuilding artefacts. The discipline is to deploy registered versions through aliases and to keep the version that satisfied evaluation immutable. Editing a version in place destroys the evidence chain that justified release. Stems describing hand rebuilt deployments per environment, or rollbacks that require code archaeology, are missing alias discipline. Name the alias the endpoint consumes and the version it should point at for each environment.

### Permissions on the catalog object govern the lifecycle

Unity Catalog privileges decide who may view, deploy, or manage the registered model, mirroring the access discipline from the endpoint lesson. Registration into a governed schema makes those privileges enforceable and auditable. A model registered into a personal schema with broad sharing recreates the notebook problem at catalogue scale. Choose the production catalog and schema deliberately, grant deploy rights narrowly, and record the owner. The exam encodes ownership failures as clauses about anyone being able to replace the production model. The cure is catalog placement plus privilege discipline, stated in the design.

### Lineage connects the model to its evidence

A registered model should trace back to the run, code, data, and evaluation that produced it through MLflow lineage and Unity Catalog governance. When an incident asks which corpus or prompt produced this behaviour, lineage is the answer path. Registration without lineage forces rerunning history from chat logs. Keep experiment links, dataset identifiers, and evaluation results attached to the registration record. This traceability habit completes the lifecycle from domain three evaluation to domain four deployment. Options that register a bare artefact with no lineage or alias plan are describing half a release process, and the exam expects the whole chain named.

## How it works in practice

The example sets the Unity Catalog registry, logs the model with a signature, and registers it under a three part name. Catalog, schema, and model names are deployment values a team replaces.

```python
import mlflow

mlflow.set_registry_uri('databricks-uc')
model_name = 'main.rag.manuals_chain'

with mlflow.start_run():
    mlflow.pyfunc.log_model(
        artifact_path='model',
        python_model=ChainModel(),
        signature=signature,
        input_example={'question': 'how do returns work?'},
        registered_model_name=model_name,
    )
```

The registration call binds three decisions at once: the governed three part name, the signature clients target, and the input example deployment tests replay. ChainModel stands for the pyfunc class from the earlier lesson. After registration, deployment processes target versions and aliases of main.rag.manuals_chain rather than run artefacts. Reviewers check catalog placement, privileges, and lineage links beside the call. In the exam, when a stem asks how a tested notebook model becomes the production model, walk this sequence: log with signature and examples, register into Unity Catalog under a governed name, deploy a version through an alias, and keep lineage to the producing run. Test components in isolation before you test the assembled application. Call the retriever with a fixed query and inspect the passages. Call the model endpoint with a fixed prompt and inspect the raw response. Then run the chain. This order turns a vague complaint about answer quality into a located fault in one layer, and it is the order the exam expects when a stem describes a correct retrieval result followed by a malformed final answer. Deployment reviews should rehearse the boring operations before the exciting launch. Test rollback of the model version, the prompt alias, and the index binding separately, and then test rolling back the coherent set together. Confirm that logs from the previous version remain queryable after rollback, because incident analysis needs both sides of the boundary. Verify that permissions still deny restricted users on the rolled back path, since emergency access grants made during launch have a habit of becoming permanent. A team that has rehearsed these motions restores service in minutes. A team rehearsing them for the first time during an executive visible incident will learn them at full price. Alias governance needs the same care as model placement. Production aliases should move only through the pipeline gates from evaluation, with the moving identity and reason recorded, because an alias is effectively a production pointer anyone with rights can swing. Review alias history during incidents to reconstruct which version served which traffic window. Teams that move aliases casually lose the ability to answer basic responsibility questions after an incident. The exam encodes alias chaos as version confusion during rollback. Keep alias movement narrow, logged, and reversible, and the registered model becomes the stable deployment unit registration promised in the first place.

### Comparison

| Registration element | Purpose | Failure when skipped |
| --- | --- | --- |
| Three part catalog name | Governed model identity and placement | Personal run artefacts hunted at deploy time |
| Version and alias | Promotion and rollback without rebuilds | Hand rebuilt deployments per environment |
| Privileges on the model | Who may deploy or replace production | Anyone can swap the production artefact |
| Lineage to run and evaluation | Trace incidents to producing evidence | History reconstructed from chat logs |

Registration turns an experiment artefact into a governed, deployable, rollback ready model identity.

## Common pitfalls

- Deploying experiment run artefacts directly instead of registered governed versions.
- Rebuilding per environment instead of promoting versions through aliases.
- Registering into personal schemas with no privilege or ownership discipline.
- Editing versions in place and destroying evaluation evidence chains.
- Registering without lineage to run, data, and evaluation records.

## Exam focus

- Register logged artefacts into Unity Catalog under governed three part names.
- Deploy immutable versions through environment aliases for promotion and rollback.
- Apply catalog privileges and ownership to the registered model.
- Preserve lineage from registration back to run, data, and evaluation.

## Summary

- Unity Catalog registration publishes models as governed assets.
- Versions and aliases make promotion and rollback clean operations.
- Catalog placement and privileges govern the model lifecycle.
- Lineage ties production behaviour to producing evidence.
- Run artefacts are development output, registered versions are releases.
