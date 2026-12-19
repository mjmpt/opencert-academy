---
id: dbmlp-l-2.3b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.3]
lang: en
title: Configure bundle targets and release variables
summary: Use bundle targets and variables to deploy consistent jobs, experiments, models, and endpoints across isolated ML workspaces.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/dev-tools/bundles
    title: What are Declarative Automation Bundles?
    checked: '2026-12-19'
    expect: ["Databricks resources", "jobs and pipelines as source files"]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-bundles
    title: Deploy a serving endpoint with Declarative Automation Bundles
    checked: '2026-12-19'
    expect: [bundle deploy, --target]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

## Scenario

A data science team has a training job, an MLflow experiment, a registered model, and a serving endpoint in one development workspace. Operators manually recreate each resource in staging and production. The configurations have drifted, and a model update changed the endpoint in one environment but not the other. The platform engineer must define the project once and control environment-specific values during deployment.

## What you need to know

### Describe the project as a bundle

Declarative Automation Bundles define project source files, settings, and Databricks resources in a version-controlled structure. A bundle can contain notebooks or Python source, job definitions, pipelines, experiments, registered models, and Model Serving endpoints. The configuration is reviewed with the code and deployed as a unit to a target environment.

This changes how teams manage resources. A person can still inspect an endpoint in the UI, but changes made outside the bundle may be overwritten by the next deployment. That behavior supports a single source of truth only when the team agrees to manage that resource through the bundle. If emergency changes are necessary, record them in the source definition afterward so the project does not drift.

The bundle configuration separates shared project structure from target-specific settings. Shared definitions express the job tasks, endpoint resource, experiment, and model references. Targets define workspace-specific values such as workspace host, catalog, schema, run-as identity, or deployment mode. Variables let an operator provide a value such as a model version at deployment time. Avoid using variables to hide fundamental differences in behavior that should be reviewed as separate configurations.

### Use targets to isolate environments

Development, staging, and production targets should point to their intended workspaces and data assets. A development deployment should not accidentally write to the production catalog. Use resource names and permissions that make the environment visible. A staging target commonly uses temporary catalogs and compute settings sized for integration tests. Production uses the controlled identities and resource configuration approved for live workloads.

Target selection is part of the deploy command. A bundle deploy to `dev` and a deployment to `prod` are different operations even when they use the same source files. Review the resolved configuration for the chosen target before deployment. Validation should catch missing settings or invalid references before resources change. A successful YAML parse does not prove that the target workspace has the required permissions or that the referenced model exists.

The Databricks CLI can deploy, validate, and inspect bundle state. Keep the CLI version and authentication method in the release workflow. Authentication should use an identity appropriate for the target rather than a developer’s personal token in a shared production pipeline. Scope that identity to the required workspace resources.

### Manage model versions without duplicating definitions

An endpoint resource can refer to a registered model and version. If staging and production use different versions, pass the version through a target-specific variable or approved release parameter. This keeps the endpoint definition reusable while making the selected artifact explicit. Record the version that each target deployed.

Do not silently point production to an alias if the release process needs an exact artifact. An alias can move after approval, changing what a later deployment resolves. When repeatability is important, deploy an explicit model version or otherwise capture the resolved model identity. A mutable alias is useful for lifecycle state, but it should be interpreted consistently by the bundle and the operators.

The same principle applies to catalogs and schemas. A bundle can define names that differ by environment while preserving resource structure. Avoid production and staging resources sharing the same output tables unless the design explicitly requires it. Temporary test data should be isolated, and a staging deploy should not overwrite a production endpoint by reusing its name and workspace.

### Validate the release as a complete project

Before deployment, run bundle validation and review the target. Then check access to the data, model, experiment, and endpoint resources. A bundle can successfully create an endpoint resource whose model cannot load because its package dependency or Unity Catalog grants are missing. Integration checks should verify the actual workload in staging, not only the resource definition.

After deploying, check the endpoint state, model version, job run, and output path. Record the bundle source revision and target. If an endpoint is changed through the UI, a later bundle deploy may restore the source-defined configuration. Make a change in the bundle and redeploy so the reviewed state matches the running resource.

| Bundle concern | Shared configuration | Target-specific value |
|---|---|---|
| Workspace | Resource structure | Workspace host and deployment mode |
| Data | Table and feature references | Catalog and schema for each environment |
| Model | Endpoint resource definition | Registered model version |
| Identity | Run-as field shape | Environment service principal |
| Compute | Job or endpoint resource type | Size and policy allowed in each workspace |

## How it works in practice

The team defines one serving endpoint resource and gives each target its own workspace, catalog, schema, and approved model version. The development deployment uses a smaller model version for iteration. Production deployment supplies the release-approved version explicitly. The source change is reviewed before either target is updated.

```bash
databricks bundle validate --target dev
databricks bundle deploy --target dev --var model_version=12

# After staging validation and release approval:
databricks bundle validate --target prod
databricks bundle deploy --target prod --var model_version=12
```

The release log records the commit, target, resolved model version, and endpoint status. The team queries the endpoint with a synthetic request after staging deployment. Before production, it checks that the target resolves to the production catalog and that the deployment identity can read the model and required feature tables.

## Common pitfalls

- **Editing a bundle-managed endpoint only in the UI.** The next deploy can restore the source configuration.
- **Deploying without reviewing the target.** A wrong target can change production resources unexpectedly.
- **Sharing one catalog across all targets.** Staging tests can contaminate production data or models.
- **Relying on a mutable alias without recording its resolved version.** Later deploys may use a different artifact.
- **Treating validation as an access test.** Check actual model and feature permissions in each workspace.
- **Using a developer identity for production automation.** Use a controlled service identity with scoped grants.

## Exam focus

- Identify which Databricks resources belong in bundle configuration.
- Separate shared project definitions from target-specific values.
- Use target and variable selection to control environment and model version.
- Explain why out-of-band changes can drift from bundle source.
- Include staging integration and production identity checks in release validation.

## Summary

- Bundles define ML code and resources as a source-controlled project.
- Targets select workspace and environment-specific configuration.
- Variables can select a model version without duplicating endpoint definitions.
- Bundle-managed resources should be changed through source and redeployed.
- Validate both resource configuration and runtime access in the target workspace.
- Record the source revision, target, resolved model version, and deployment result.
