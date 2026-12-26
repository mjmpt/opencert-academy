---
id: dbmlp-l-2.1
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.1]
lang: en
title: Move a model through controlled lifecycle stages
summary: Map MLflow, Unity Catalog, Git, jobs, tests, and workspace boundaries to development, staging, and production activities.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/concepts/ml-lifecycle
    title: Machine learning lifecycle
    checked: '2026-12-19'
    expect: ["development, staging, and production", "Register, stage and test models"]
  - url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
    title: MLOps workflows on Databricks
    checked: '2026-12-19'
    expect: ["Deploy code, not models", "development stage"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A bank's fraud model passed notebook evaluation, but the release team cannot identify which code, data snapshot, or model version produced the candidate. A production workspace also contains experimental jobs with broad permissions. The team needs an auditable path from development to serving, with a clear approval boundary at each stage.
:::

## What you need to know

### Treat lifecycle stages as different operating environments

Development is where engineers explore data, build features, train candidates, and compare experiments. It allows iteration, but should still use controlled access and versioned code. Staging is where a candidate is tested with production-like configuration and limited or representative data. Production serves business traffic and needs stronger access control, change review, monitoring, and recovery procedures.

Separate workspaces or similarly isolated environments reduce accidental cross-stage changes and support different permissions. They do not create a safe lifecycle by themselves. Define how code, configuration, secrets, data references, experiments, and model versions move between environments. Use service principals and environment-specific configuration where appropriate. Avoid a design in which a developer's personal notebook identity is the only way to operate a production workflow.

### Map Databricks capabilities to lifecycle work

Git folders and a Git provider version project code. They support code review and change history for feature, training, scoring, monitoring, and test logic. MLflow experiments record parameters, metrics, and artifacts from candidate runs. Models in Unity Catalog provide governed model versions and lineage. Lakeflow Jobs or other supported orchestration runs repeatable workflows. Declarative Automation Bundles define deployable project resources as code. Unity Catalog governs access to tables, features, models, and functions.

No single component replaces the lifecycle. MLflow records an experiment, but it does not by itself approve production deployment. A registered model provides a governed identity and versions, but teams still need tests and deployment controls. A job schedules work, but it does not establish that the code is safe. Connect each tool to a defined control, owner, and evidence record.

| Lifecycle activity | Databricks capability | Evidence to retain |
|---|---|---|
| Develop and review code | Git folders and Git provider | Reviewed commit and test results |
| Compare candidate training runs | MLflow experiments | Data reference, parameters, metrics, and artifacts |
| Govern model identity and versions | Models in Unity Catalog | Registered version and lineage to its training run |
| Automate repeatable training and checks | Lakeflow Jobs or CI/CD workflow | Run outcome, inputs, and logs |
| Define resources across environments | Declarative Automation Bundles | Versioned configuration and deployment record |
| Operate a production endpoint | Model Serving and workspace controls | Deployed model version, access, health, and rollback record |

### Decide whether to promote code or a trained artifact

Databricks recommends a deploy-code pattern in most situations. The reviewed training code moves through development, staging, and production. It is run in each environment, so the production model is trained by the production version of the code with the data allowed there. This can support restricted production data access because the artifact need not be moved out of the production environment.

Promoting a trained artifact can be appropriate when training is expensive or when the approved process specifically validates and promotes an immutable model artifact. That approach must preserve lineage and compatibility. The team needs to establish which data and code produced the artifact, whether it can be loaded in the target environment, and how the artifact's permissions and dependencies are controlled. Choose one pattern intentionally. Do not mix a code promotion and artifact promotion without defining which one is authoritative.

### Define promotion gates and rollback

Promotion should depend on explicit conditions. Examples include passing unit and integration tests, meeting agreed validation thresholds, passing data and privacy checks, and receiving owner approval. A candidate can be registered in development, tested in staging, then made available to production under a governed version or alias strategy. The selected lifecycle labels and registry behavior depend on the current Databricks model management interface. Use the current Unity Catalog model capabilities rather than relying on retired workspace registry stages.

Keep rollback operationally specific. Identify the last known good model version, the configuration that points the serving endpoint to it, and the signal that triggers a rollback. A rollback of the model alone may not restore a compatible feature definition or input schema. Version those dependencies and test restoration before an incident. The release record should identify what changed and who approved the transition.

### Design ownership across teams

Data owners control access to governed input and feature tables. ML engineers own model code, evaluation, and inference contracts. Platform engineers manage workspaces, compute policies, deployment identities, and shared automation. Business owners define acceptable errors and approve operational thresholds. One person may hold more than one role in a small team, but the decisions still need named owners.

Review permissions at each environment boundary. Development access should not imply production write access. CI identities should receive only the rights needed to deploy declared resources. Secret scopes and workspace-specific values should not be committed into project files. Use environment configuration that keeps the same reviewed code portable while resolving the correct catalog, endpoint, and compute target for each stage.

## How it works in practice

The bank keeps source code in a Git repository and deploys a bundle target to separate development, staging, and production workspaces. In development, a job computes features, trains candidates, logs MLflow runs, and registers the selected model in a development catalog. A pull request reviews code and configuration changes. CI runs fast unit tests and deploys to staging after merge. The staging job uses an approved representative dataset and executes integration checks against the model endpoint.

Before production promotion, reviewers inspect the candidate's MLflow run, model lineage, evaluation results, and test report. The approved production workflow deploys the same reviewed code through the production target. It trains or retrieves the model according to the agreed deploy-code policy, registers the production artifact under the production catalog, and updates the serving endpoint. Monitoring verifies request health and model behavior. The release record stores the commit, model version, endpoint configuration, approver, and rollback target.

If the endpoint produces malformed output, operations first check the deployed model version and endpoint configuration. They compare the request schema with the model signature and inspect the deployment record. If a rollback is needed, the team switches to the known good version using the controlled deployment workflow, then verifies a synthetic request and live health metrics. They preserve the failed version's logs and lineage for analysis instead of deleting it.

:::predict The staging report names model version `17`, but the production deployment record refers to an unversioned `latest` alias and a different commit. What must be established before approval?
Resolve the exact candidate version and its producing run, code revision, data reference, and validation report. Confirm the production workflow's documented policy for deploying that artifact or retraining reviewed code, then require a compatible, explicit version in the release record.
:::

### Case review: make the release identity explicit

A release review is strongest when it can answer what changed, who approved it, and which artifact or training process reached production. In this case, a staging report for version `17` cannot validate an unversioned production alias by itself. Trace the alias resolution at deployment time, inspect the model version's lineage, and compare the commit and environment configuration. If production is intended to retrain reviewed code, the record should state that policy and identify the resulting production model separately. If the policy is to promote an artifact, the release should identify the exact tested version.

The reviewer should also check that the model's feature contract, runtime dependencies, and endpoint configuration remain compatible at the destination. A change to workspace-specific catalog or endpoint settings can alter behavior even when source code is unchanged. Record the deployment identity and rollback target, and verify that the rollback target still has compatible features and configuration. Staging evidence supports a decision only when it maps to the object actually being deployed. A version label or green pipeline does not replace that mapping; the team needs a traceable chain from reviewed change through tests and model registration to endpoint state.

:::warning Common pitfalls
- **Treating development and production as labels on one shared workspace.** Establish access and deployment boundaries that match operational risk.
- **Promoting an artifact without its lineage.** Keep the training run, code revision, data reference, and environment attached to the candidate.
- **Assuming a model registry approves a release.** Add explicit evaluation, test, and owner gates.
- **Letting production be changed only through a notebook.** Use reviewed, repeatable automation with an auditable identity.
- **Rolling back only the model file.** Confirm compatible features, schema, dependencies, and endpoint configuration.
- **Hardcoding environment-specific values in shared source.** Keep reviewed code portable and resolve environment configuration at deployment.
:::

:::exam-lens Exam focus
- Map Git, MLflow, Unity Catalog, jobs, bundles, and Model Serving to lifecycle activities.
- Distinguish development, staging, and production responsibilities and controls.
- Explain why Databricks commonly recommends promoting code between environments.
- Identify lineage and approval evidence needed before production deployment.
- Select a rollback approach that restores a compatible model and serving contract.
:::

## Summary

- Model lifecycle stages have different purposes, data access, and operational controls.
- Databricks capabilities cover distinct parts of code, data, model, and deployment management.
- In the deploy-code pattern, reviewed training code runs in each environment.
- Model versions, training runs, data references, and code revisions form a useful audit trail.
- Promotion gates and rollback targets must be explicit and tested.
- Environment-specific access and configuration should not be embedded as personal notebook state.
