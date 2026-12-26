---
id: gcd-l-005
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.2
lang: en
title: Operate managed Terraform deployments
summary: Use Infrastructure Manager deployments, revisions, inputs, and previews to control Google Cloud infrastructure
  changes.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/infrastructure-manager/docs/overview
  title: Infrastructure Manager overview
  checked: '2026-12-13'
  expect:
  - preview planned changes before applying them
  - For each revision, Infra Manager stores the following
  - ephemeral Cloud Build environment
- url: https://docs.cloud.google.com/infrastructure-manager/docs/infra-manager-terraform
  title: Terraform and Infrastructure Manager
  checked: '2026-12-13'
  expect:
  - You can specify the version of Terraform
  - Don't include personally identifiable or sensitive information
- url: https://docs.cloud.google.com/infrastructure-manager/docs/preview-deployment-update?hl=en
  title: Preview an update to a deployment
  checked: '2026-12-17'
  expect:
  - a preview runs the Terraform plan command without applying the configuration
  - --git-source-repo
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A logistics company has separate Google Cloud projects for development, quality assurance, and production. Engineers maintain Terraform locally, and a missed input caused a production deployment to use the wrong network. The platform team wants a managed deployment record with previews, revisions, and an auditable execution path.
:::

## What you need to know

### Infrastructure Manager's role

Infrastructure Manager, often shortened to Infra Manager, is a managed service for deploying and managing Google Cloud infrastructure using Terraform configurations. It calls a Terraform configuration a blueprint. The configuration declares an intended end state; Infra Manager executes Terraform in a managed Cloud Build environment and tracks the deployment lifecycle. It is useful when a team wants a Google Cloud managed execution path rather than maintaining every runner component itself.

A deployment can use configuration from a Cloud Storage bucket, a Git repository, or, with the CLI, a local directory. The configuration has a root module entry point. Infra Manager can create deployments and revisions, preview planned changes, and expose deployment status and resource details. A revision records the configuration used, logs, resources, and state. These records help an operator connect a change to the result that was applied.

Infra Manager is not a general application delivery platform. Its purpose is infrastructure lifecycle management for resources supported by the Google Cloud Terraform provider. It does not replace an application rollout system for coordinating application versions, traffic shifting, or application health gates. Cloud Build can automate infrastructure workflows, while Cloud Deploy or another application delivery tool may handle application delivery. Keep these responsibilities explicit in the architecture.

### Inputs and environment separation

Terraform input values let a team reuse configuration while setting environment-specific values. The same module can define a network layout, while each deployment receives the project, region, and approved address ranges appropriate to its environment. Do not create a separate copy of the whole configuration for each environment unless there is a clear reason. Duplicated files drift as fixes are applied inconsistently.

Inputs are not automatically safe because they are variables. Validate them against organizational constraints. A production input should not silently point to a development project or an unapproved region. Avoid placing personal or sensitive information in configuration values. Use approved secret handling, and grant the deployment identity only the resource permissions needed for its job.

The preview step is a valuable decision point. It gives the team a planned change to inspect before applying. Review the project, region, resource actions, and inputs. A preview is time-bound evidence: the source, inputs, or remote state may change after it is generated. Tie approval to the exact deployment revision and rerun preview when the reviewed facts change.

### Managed runtime and failure behavior

Infra Manager runs Terraform commands in an ephemeral Cloud Build environment that is discarded after execution. Do not depend on files or tools being present in that environment unless the service documents them. Google documents that the runtime's operating system and available software can change. Select a supported Terraform version deliberately when version behavior matters, rather than assuming a runner image remains fixed.

The service validates a request, creates a Cloud Build job, downloads the configuration, initializes and validates Terraform, and then applies or destroys according to the requested lifecycle operation. It streams logs to storage associated with the deployment. The service can retry initialization or apply in certain intermittent failure cases, for a limited number of retries. A retry mechanism does not replace idempotent configuration, diagnosis, or review of a partially completed deployment.

| Need | Infra Manager provides | Team still owns |
|---|---|---|
| Terraform execution | Managed Cloud Build execution | Valid configuration and supported provider behavior |
| Change preview | Planned changes before apply | Risk review and authorization |
| Revision evidence | Configuration, logs, resources, state | Retention, access, and operational interpretation |
| Environment reuse | Input values for a configuration | Validation of project, region, and policy constraints |
| Application delivery | Infrastructure resource lifecycle | Application rollout, health criteria, and user impact |

## How it works in practice

The team stores a reviewed root module in a version-controlled repository. They create a development deployment first, passing explicit inputs. A preview uses the same revision and inputs intended for the apply. An authorized reviewer checks that the target project is correct and that the proposed actions match the request. After approval, the deployment update creates a new revision. Operators inspect status and logs, then verify the resulting resources through the deployment details and service-specific health checks.

A representative CLI workflow is shown below. The exact flags and accepted input syntax should be checked against the current command reference for the installed gcloud version and the deployment configuration. The team keeps input values in a protected environment-specific file, not in the module source.

```sh
gcloud infra-manager previews create projects/PROJECT_ID/locations/us-central1/previews/network-change-20261213 --service-account projects/PROJECT_ID/serviceAccounts/infra-deployer --deployment=projects/PROJECT_ID/locations/us-central1/deployments/prod-network --git-source-repo="https://github.com/ORG/INFRA-REPO.git" --git-source-directory="modules/network" --git-source-ref="FIXED_COMMIT_OR_REVIEWED_REF"
```

The example illustrates an important control: preview the intended source revision and target location before authorizing an update. In a real workflow, the repository URL, reference, source directory, inputs, and identity must be valid for the deployment. Keep the revision immutable during approval. Do not substitute a branch that can move after review if the deployment system accepts a commit reference.

If a preview proposes replacing a shared network, stop and investigate before applying. Check whether a field is immutable, whether the change belongs in a staged migration, and whether dependent resources are within scope. If Cloud Build fails during initialization, inspect the revision logs and the source accessibility before starting another operation. If apply reports a transient failure, determine which resources were created and whether retrying the same revision is appropriate. The recorded state and resource listing help the operator understand progress, but service-specific verification remains necessary.

An operational handoff should include deployment name and location, source revision, input set identifier, preview result, approval record, execution identity, resulting revision, and post-deployment checks. Avoid embedding sensitive values in the handoff. This record supports an audit and gives the on-call engineer enough context to tell a failed preview from a partially completed apply.

:::warning Common pitfalls
- **Using Infra Manager for application rollout orchestration.** Keep infrastructure lifecycle separate from application traffic and health management.
- **Assuming the managed runner is persistent.** Treat its Cloud Build environment as ephemeral and use documented runtime capabilities.
- **Reusing unvalidated production inputs in another environment.** Check project, region, and policy boundaries before preview and apply.
- **Approving a preview for a moving source reference.** Pin the source revision so the applied configuration matches reviewed content.
- **Treating retries as proof that an apply fully succeeded.** Inspect logs, deployment status, state, and actual service health.
:::

:::exam-lens Exam focus
- Describe how Infra Manager executes Terraform configurations and tracks revisions.
- Decide when managed infrastructure execution fits a Google Cloud deployment workflow.
- Use preview output as input to a review and authorization decision.
- Distinguish infrastructure resource management from application delivery.
:::

### Case review: Infrastructure Manager update

An Infrastructure Manager deployment preview succeeds, but the update later fails before resources change. The preview used the expected Terraform configuration and a pinned provider, so reviewers initially suspect a transient service issue. The operation record instead shows that the deployment runtime could not read a referenced object from the input bucket. Competing explanations include a malformed resource plan or insufficient permissions on the destination project. Separate the phases: preview validates a proposed Terraform plan, while execution still depends on runtime access to inputs and APIs. Confirm the deployment identity, bucket object path, and access scope, then inspect the update operation status. Do not broaden project-wide permissions until the failing read is identified. If permissions are correct, check whether the object generation or path changed between preview and update. Preserve the deployment record and rerun only after the input is stable. A successful preview is evidence about the plan, not proof that every execution dependency will work.

:::predict A preview completed, but the update operation records a denied read of the declared input object. What evidence should be checked before retrying?
Verify the deployment identity, exact object path and access to that object, including whether the referenced generation changed.
:::

## Summary

- Infra Manager runs Terraform configurations through a managed Cloud Build environment.
- Deployments and revisions preserve configuration, logs, resource lists, and state.
- Inputs support reuse but require validation for each environment.
- Preview before applying and bind approval to a fixed source revision and inputs.
- Application lifecycle and health gates remain a separate operational responsibility.
