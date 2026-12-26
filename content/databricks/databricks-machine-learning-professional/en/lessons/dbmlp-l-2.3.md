---
id: dbmlp-l-2.3
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.3]
lang: en
title: Define reproducible ML environments with Declarative Automation Bundles
summary: Model ML jobs, experiments, registered models, and serving endpoints as versioned resources across environments.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/dev-tools/bundles
    title: What are Declarative Automation Bundles?
    checked: '2026-12-19'
    expect: ["Declarative Automation Bundles", "MLflow Experiments"]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-bundles
    title: Deploy a serving endpoint with Declarative Automation Bundles
    checked: '2026-12-19'
    expect: ["databricks bundle deploy", "model_serving_endpoints"]
  - url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-stacks
    title: "MLOps Stacks: model development process as code"
    checked: '2026-12-19'
    expect: ["source-controlled repository", "development, staging, and production"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A healthcare analytics team has separate development, test, and production workspaces. Engineers create a training job, an MLflow experiment, a registered model, and a serving endpoint by hand in each workspace. The endpoint settings drift, and a promotion sometimes targets the wrong catalog. The platform lead wants a repeatable project definition that code review can inspect and the deployment system can apply to each environment.
:::

## What you need to know

### Treat the environment as part of the project

An ML project includes more than Python training code. It may also include feature computation jobs, model evaluation tasks, MLflow experiments, registered models, serving endpoints, permissions, and environment-specific settings. If these assets exist only as manually created workspace objects, the source repository does not fully describe what is deployed. Recreating the workspace later becomes guesswork.

Declarative Automation Bundles, formerly Databricks Asset Bundles, let a project define source files and Databricks resources together in a version-controlled directory. A `databricks.yml` file describes the bundle and its targets. Resource definitions can include jobs, pipelines, Model Serving endpoints, MLflow experiments, and registered models. The bundle gives a deploy process a consistent input and makes project resource changes reviewable alongside code changes.

A bundle is not a security review or a guarantee that every configuration is correct. The team still needs to check access, compute choices, data locations, service identities, and production controls. The bundle makes these choices visible and repeatable. CI can validate and deploy a declared configuration, while reviewers can see what changed before it reaches a production workspace.

### Use targets to represent environments

A target maps a bundle to an environment such as development, staging, or production. It can select a workspace host and define values that differ by environment. A project might use a development catalog for experimentation and a production catalog for the live model. It should use the same reviewed resource structure while resolving the correct target values at deployment.

Keep the differences explicit. A target can set variables or overrides for workspace paths, catalog names, endpoint model versions, or other supported properties. Do not copy the whole bundle into three independent directories. That invites configuration drift. Conversely, do not force every environment to use identical values when workspace boundaries require separate resources. One codebase with explicit targets is easier to compare and operate.

Production deployment should use an automation identity with only the permissions it needs. A developer's interactive identity is useful for development but should not become the only way to update production. Environment credentials belong in the supported authentication mechanism and protected CI configuration, not in source files. A checked-in bundle should reference values without embedding secrets.

### Define ML assets and resource dependencies

An experiment resource gives tracking runs a stable location that can be included in the project deployment. A registered model resource declares a governed model identity in the appropriate catalog and schema. A serving endpoint resource describes the deployed inference surface and its served model configuration. Jobs can train or validate models and pass outputs to later tasks. Resource references and dependencies should reflect the intended order.

For a model endpoint, the bundle can declare served entities and traffic configuration. The model name and version need to exist before the endpoint can serve them. Training may be a separate job that creates a new version. The release process must decide how that version is selected and then deploy the corresponding endpoint configuration. A declarative endpoint file is a desired state: each deployment applies the file's configuration and can undo manual changes made outside the bundle.

The endpoint should not be mutated through ad hoc clicks after the bundle owns its configuration. Manual changes create two sources of truth. If an emergency correction is made, record it and reconcile the version-controlled file before the next deployment. Review diffs carefully because a bundle deployment may replace the whole declared resource configuration.

### Validate and deploy through the CLI

The Databricks CLI provides bundle commands to validate and deploy the project to a target. Validation catches configuration issues before deployment. Deployment uploads and applies bundle resources for the chosen target. The target selection matters: always make the environment explicit in CI, especially when production and development use different workspace profiles.

Validation does not test the model's statistical quality or prove that a serving request works. It confirms the bundle configuration against the CLI and workspace context. Follow it with tests for feature access, model loading, request schema, endpoint readiness, and monitoring. Keep a deployment record that links the bundle revision, target, model version, and test results.

| Resource | Bundle role | Environment-specific decision |
|---|---|---|
| MLflow experiment | Stable tracking destination | Project path or workspace-scoped experiment name |
| Registered model | Governed model identity | Catalog and schema for each environment |
| Training job | Repeatable feature, training, or validation work | Compute, data, and run-as identity |
| Serving endpoint | Inference configuration | Workspace, model version, workload, traffic routes |
| Bundle target | Selects deployment environment | Workspace host and approved variable overrides |

## How it works in practice

The team stores its project in Git. Its bundle defines a training job, an MLflow experiment, a registered model under a governed catalog, and a serving endpoint. Development and production targets refer to different workspace hosts and model catalogs. The bundle's endpoint template uses a variable for the selected model version, with a default suitable for development and a reviewed production override.

```yaml
bundle:
  name: claims-model

targets:
  dev:
    default: true
    mode: development
    workspace:
      host: https://dev-workspace.example
  prod:
    mode: production
    workspace:
      host: https://prod-workspace.example

resources:
  model_serving_endpoints:
    claims_endpoint:
      name: claims-risk
      config:
        served_entities:
          - name: claims-risk-v1
            entity_name: main.ml.claims_risk
            entity_version: '1'
            workload_size: Small
            scale_to_zero_enabled: true
        traffic_config:
          routes:
            - served_entity_name: claims-risk-v1
              traffic_percentage: 100
```

The values above illustrate structure only. A real project must select a valid workspace, catalog, model version, workload size, and identity for its environment. In CI, a pull request first runs unit tests and bundle validation. An approved merge deploys to staging, where integration tests verify the job and endpoint. A release approval then deploys the reviewed configuration to production with the production target.

```sh
databricks bundle validate -t dev
databricks bundle deploy -t dev
```

After deployment, the team checks the endpoint's served model version, sends a test request, and verifies the returned prediction shape. It saves the deployment output and current bundle revision. A rollback is a reviewed deployment of the last known good bundle configuration or model version. The team does not delete a registered version to make the endpoint appear rolled back, because retaining model lineage supports incident investigation.

When a reviewer sees a diff that changes the registered model location or increases endpoint traffic to a new version, the change is clear in source control. The platform identity performs the deployment. Analysts can read model results and endpoint status without having general production write access. This keeps resource creation repeatable and makes the human release decision auditable.

### Worked example: Verify the resolved deployment target

A release candidate passes bundle validation in a pull request, but the staging deployment reports the production workspace host. The YAML parses and the CLI exits successfully, so the operator must inspect the effective target rather than treating syntax validation as destination proof. First compare the explicit target in the command, the target definition in `databricks.yml`, any supported variable overrides, the authenticated profile, and the host shown in the validation output. Record the source revision and resolved workspace identity in the release ticket. If these disagree, stop before deployment and ask the release owner to correct the target or protected CI setting.

After the host matches staging, the reviewer checks that the target's catalog, schema, run-as identity, model version, and endpoint name are also appropriate. A model version that exists in development may not exist in staging, and a valid endpoint definition does not prove that its serving identity can read feature tables. Validation is followed by staging integration checks for model loading, request schema, endpoint readiness, and a synthetic prediction. The exact reviewed bundle revision is used throughout. A manual UI edit made after deployment is recorded and reconciled into source before another deploy, because the bundle remains the declared desired state.

The release record should make the operation reproducible: commit, explicit target, resolved workspace host, identity, model version, validation output, and post-deploy checks. If any value differs from approval, no production mutation occurs until the mismatch is resolved. This is especially important when development and production use similarly named catalogs or endpoints. A successful command is evidence that the CLI performed its validation, not evidence that the intended environment was selected or that the model is fit for users.

:::predict A pull request passes `databricks bundle validate`, but the resolved host is the production workspace while the release ticket names staging; what should the operator verify before deployment?
Check the explicit CLI target, resolved target configuration and overrides, authenticated profile, and reported workspace host against the ticket. Stop deployment until the intended staging identity and resource values resolve consistently; syntax success alone does not establish the correct destination.
:::

:::warning Common pitfalls
- **Treating a bundle as only a job file.** Include the supported ML resources that must move with the project.
- **Maintaining unrelated copies for each environment.** Use explicit targets and controlled overrides to reduce configuration drift.
- **Embedding credentials in bundle YAML.** Use protected authentication and environment configuration for secrets.
- **Editing an endpoint manually after deployment.** Reconcile any emergency change into source before the next bundle deployment.
- **Assuming successful validation proves model quality.** Run model checks and integration tests after configuration validation.
- **Deploying without an explicit target.** Select the intended workspace and inspect the target in the release log.
:::

:::exam-lens Exam focus
- Explain how a bundle packages code and resource definitions for repeatable deployment.
- Recognize experiments, registered models, and serving endpoints as deployable resources.
- Use targets to configure the same project for distinct workspace environments.
- Understand that bundle deployment applies declared configuration and can replace manual changes.
- Separate bundle validation from model evaluation and serving integration tests.
:::

## Summary

- Declarative Automation Bundles describe project code and supported Databricks resources together.
- Targets resolve workspace and environment-specific configuration.
- MLflow experiments, registered models, jobs, and serving endpoints can be managed as code.
- CLI validation and deployment make release steps repeatable, but do not validate model quality.
- Manual changes to bundle-owned resources can be overwritten by a later deployment.
- Production releases should link the target, bundle revision, model version, and verification evidence.
