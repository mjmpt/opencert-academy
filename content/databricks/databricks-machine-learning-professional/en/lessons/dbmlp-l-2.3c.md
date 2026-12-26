---
id: dbmlp-l-2.3c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.3]
lang: en
title: Separate bundle configuration from environment secrets
summary: Use bundle targets and variables to deploy consistent ML resources across environments without committing credentials.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/dev-tools/bundles/variables
    title: Bundle variables
    checked: '2026-12-19'
    expect: [variables, targets]
  - url: https://docs.databricks.com/aws/en/dev-tools/bundles/deployment-modes
    title: Bundle deployment modes
    checked: '2026-12-19'
    expect: [development mode, production mode]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A machine learning platform team deploys the same scoring workflow to development, staging, and production. A developer copied the production workspace URL and endpoint name into a local configuration file, then committed it by mistake. The team replaces duplicated configuration with Declarative Automation Bundle targets, keeps secrets in the approved credential system, and adds a reviewable deployment plan for each environment.
:::

## What you need to know

### A bundle describes resources as code

Databricks Declarative Automation Bundles package project source and resource definitions for validation, deployment, and execution. A bundle can define jobs, model serving endpoints, experiments, and other supported resources. Configuration in source control makes the intended deployment easier to review and reproduce than a sequence of undocumented console edits.

Targets let one bundle represent different deployment environments. A development target can use a developer workspace path and development mode. A production target can set production-specific resource values and deployment behavior. Keep the shared resource structure in one place when possible, then make the differences explicit. Avoid copying an entire bundle directory for each workspace because duplicated definitions drift over time.

Variables can hold configuration values that differ by target, such as a catalog name, schema, endpoint name, or workspace-relative path. Give variables clear names and provide safe defaults only when a default is appropriate for every target. A production catalog should not be the default for an unselected local deployment. Review resolved values before applying a deployment.

### Credentials are separate from configuration

Workspace host and authentication are not ordinary model parameters. Use the supported Databricks authentication mechanism for the deployment context, such as a developer's configured profile or an approved service identity in automation. Do not write tokens, client secrets, private keys, or passwords into bundle YAML, repository files, notebooks, or build logs. A variable is not automatically a secret just because it has a sensitive-sounding name.

The identity that deploys resources may differ from the identity that runs the deployed job. The deployer needs permissions to create or update bundle resources. The job or serving identity needs permission to read model artifacts, feature tables, and required secrets at runtime. Granting broad permissions to the deployer does not automatically make runtime access correct. Test each identity at its actual stage.

Configuration should keep nonsecret values explicit and make secret references resolve through an approved secret mechanism. Review the rendered configuration and logs to confirm no credential values are exposed. Avoid passing secrets as command-line arguments if those arguments are recorded in process listings or build logs. Use the platform's supported credential provider for the execution environment.

### Deployment modes and state need care

Development and production modes serve different workflows. Development mode can isolate a developer's deployment and support iteration. Production mode is intended for controlled, stable resources. The target's mode affects how resources are named and managed, so confirm the behavior before applying it to an existing production workspace.

Bundles maintain deployment state that helps identify resources managed by the project. Removing a resource from configuration can have lifecycle consequences. Review the deployment plan and state changes before applying destructive modifications. Use code review and a release identity for production updates. Do not assume that a successful validation command means a resource has already been deployed or that deployment succeeded.

| Configuration item | Bundle target or variable | Credential system |
|---|---|---|
| Catalog and schema | Yes, environment-specific values | No |
| Endpoint or job name | Yes, resource definition or variable | No |
| Workspace host | Target context or supported profile | No secret value |
| Access token | No plaintext bundle value | Yes, approved identity provider |
| Runtime secret | Reference its supported secret scope | Yes, controlled secret store |

## How it works in practice

The project defines a common model serving resource and separate targets for staging and production. Target-specific variables select the appropriate catalog, schema, and endpoint name. The CI identity authenticates through the platform's supported mechanism. The bundle is validated, then the deployment plan is reviewed for unexpected resource replacement or deletion. Only an authorized release job applies the production target.

```yaml
bundle:
  name: churn-model-release

variables:
  catalog:
    description: Catalog used by the target environment
  endpoint_name:
    description: Serving endpoint for this target

targets:
  staging:
    mode: development
    default: true
    variables:
      catalog: ml_staging
      endpoint_name: churn-staging
  production:
    mode: production
    variables:
      catalog: ml_prod
      endpoint_name: churn-prod
```

This excerpt illustrates target-specific nonsecret configuration. Exact bundle resource syntax and supported fields can evolve, so validate the project against the current bundle schema. The identity used for deployment is configured outside this file. Any runtime secret is referenced through the supported secret mechanism, not copied into a variable value.

Before a production deployment, the reviewer checks the target, resolved resource names, workspace identity, permissions, and planned changes. The pipeline uses a noninteractive release identity and stores deployment logs without credentials. A post-deployment check verifies that the endpoint or job exists and references the intended model version. A runtime test then verifies that its separate execution identity can access required data and secrets.

When a deployment fails, the operator records the selected target and the point of failure before retrying. A configuration validation error calls for a source correction and another review. An authentication error calls for checking the configured identity and its workspace access. A runtime access error calls for examining the job identity's grants, not broadening the release identity. This distinction keeps fixes scoped to the stage that failed. For each environment, retain the resolved nonsecret values with the release record. That record helps explain which catalog, schema, and endpoint name received the model and supports a later rollback to the intended configuration.

### Worked example: Separate configuration from credentials

A CI run can parse the bundle and still fail when it tries to contact the workspace. In the reviewed change, the target host is correct, but the job cannot authenticate because its protected CI identity is missing the required workspace access. The responder checks the command, selected target, authentication method, principal identity, and failure stage. They do not print a token or add a personal credential to the repository. Configuration should describe the intended workspace and resources; authentication should be supplied through the supported protected mechanism.

Once identity is confirmed, the team checks whether it has only the permissions needed to validate and deploy the declared resources. A broad administrator identity may hide a missing resource grant and increases the impact of a workflow error. The operator validates against a non-production target first, confirms that the intended experiment, model, and endpoint references resolve, and reviews the plan before applying it. If the deployment reports state differences, they compare the declared bundle with the current workspace resource and determine whether an out-of-band edit or source change explains the discrepancy. They avoid deleting state or switching deployment modes as a shortcut.

A safe recovery keeps the bundle revision, target, principal, and validation output together. If a credential rotates, update the protected CI configuration through its approved process and rerun validation. If a resource property is unsupported or differs from workspace state, correct the source definition and review the diff. The team then deploys to the intended target and checks the resulting resource state. This preserves a clear chain between declarative configuration, identity, and applied resources without exposing secrets or concealing manual drift.

:::predict CI parses the bundle and resolves the intended staging host, but workspace authentication fails for the configured automation principal; what should the responder check before changing the bundle?
Verify the selected target, supported authentication method, effective principal, protected CI credential configuration, and required scoped workspace permissions. Keep credentials out of source, and distinguish an authentication or authorization failure from a resource-configuration defect.
:::

:::warning Common pitfalls
- **Committing tokens in bundle configuration.** Keep credentials in supported identity and secret systems.
- **Using production values as defaults.** Require deliberate selection of the production target.
- **Duplicating the whole bundle for each workspace.** Share resource definitions and isolate necessary differences.
- **Confusing deployer access with runtime access.** Test each identity against the resources it uses.
- **Applying a production plan without reviewing resource changes.** Inspect the resolved plan before deployment.
- **Treating validation as deployment.** Validation checks configuration; deployment changes workspace resources.
:::

:::exam-lens Exam focus
- Explain how bundle targets and variables support environment-specific deployment.
- Separate resource configuration from authentication credentials.
- Distinguish development and production deployment behavior.
- Identify deploy-time and runtime permissions separately.
- Review target resolution and deployment changes before applying production updates.
:::

## Summary

- Bundles define ML resources and workflows as reviewable project configuration.
- Targets capture environment differences without duplicating all resource definitions.
- Variables are for configuration, not plaintext credentials.
- Deployment and runtime identities have different permissions.
- Validate and review the production target before applying changes.
