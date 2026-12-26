---
id: gcd-l-008
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.3
lang: en
title: Promote one release through controlled environments
summary: Use Cloud Deploy targets and promotion to apply a rendered release through development, staging, and production.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/deploy/docs/overview
  title: Overview of Cloud Deploy
  checked: '2026-12-13'
  expect:
  - managed service that automates delivery of your applications to a series of target environments
- url: https://docs.cloud.google.com/deploy/docs/create-pipeline-targets
  title: Create your delivery pipeline and targets
  checked: '2026-12-13'
  expect:
  - all targets must reference the same runtime type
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
A healthcare software team deploys a service to development, staging, and production. Developers currently run separate commands in each environment, and production sometimes receives a different image from the one tested in staging. The release manager wants an ordered promotion path, an approval boundary before production, and an audit trail that identifies the artifact used at every step.
:::

## What you need to know

### Pipeline, target, release, and rollout
Cloud Deploy separates the delivery path from an individual deployment. A delivery pipeline defines the promotion sequence. A target represents an environment, such as a GKE cluster, Cloud Run service, or supported GKE attached cluster. A release represents the rendered application configuration and references the container images to deploy. A rollout associates a release with a target and records deployment progress there.

The sequence is meaningful. Creating a release starts deployment to the first target. Promotion advances that release to the next configured target and creates another rollout. This makes the release, rather than a fresh build for each environment, the unit that moves forward. It reduces the chance that staging tested one image while production receives a separately built image.

Cloud Deploy uses Skaffold for rendering and deploying. The pipeline and targets are registered service resources, while Skaffold configuration describes how the application is rendered and deployed. CI can be Cloud Build or another tool. Google documents that upstream CI can be flexible, provided it produces container images for the delivery pipeline. Artifact Registry is a common location from which Cloud Deploy retrieves those images.

### Design target boundaries
Name targets after operational environments, not teams or ephemeral release branches. Keep configuration clear about which cluster or service each target represents. Within one delivery pipeline, target runtime types must be consistent. For example, a pipeline cannot mix a GKE target and a Cloud Run target in the same progression, according to the target creation documentation. If an organization truly needs distinct runtimes, design separate pipeline paths rather than assuming a single sequence can bridge them.

A target is not an environment isolation mechanism by itself. Use project boundaries, IAM, network controls, and runtime configuration to enforce access. Granting a release operator permission to promote to production has a different consequence from granting that identity broad cluster administrator access. The workflow should preserve the narrowest privilege that lets the service perform its operation.

### Approval and rollback semantics
A target can require approval for rollout. Google documents `requireApproval: true` for a target, with the default set to false when omitted. Approval is useful at a change boundary, such as entry into production. A required approval can generate a Pub/Sub message for an integrated ticket or approval workflow. That message does not decide whether a change is safe. The organization still needs an approver, decision criteria, and a record of the decision.

Rollback in Cloud Deploy triggers a rollout using the last successfully deployed release in the target. It is not a command to rebuild old source code, and it does not mean every database or external side effect is reversed. Design application and data migrations so that a previous application version can operate safely during the rollback window. Preserve release records and understand what the target's deployment mechanism changes.

| Component | Responsibility | Example decision |
|---|---|---|
| Delivery pipeline | Defines promotion order | Does staging precede production? |
| Target | Identifies deployment destination | Which cluster or service receives the rollout? |
| Release | Captures rendered configuration and image references | What exact image moves forward? |
| Rollout | Tracks release deployment to one target | Did this target finish successfully? |
| Approval | Gates a target promotion | Who authorizes production entry? |

## How it works in practice

The team stores pipeline and target configuration beside the application deployment configuration. A simplified target can require approval:

```yaml
apiVersion: deploy.cloud.google.com/v1
kind: Target
metadata:
  name: production
requireApproval: true
```

The actual target configuration also identifies the runtime destination and region. Register the pipeline and targets with `gcloud deploy apply`, using the project and region that own the Cloud Deploy resources. When targets are in separate files, apply each definition file. Keep the region consistent across the pipeline and referenced targets.

The CI process builds an image once, pushes it to Artifact Registry, and invokes Cloud Deploy to create a release referencing that image. Avoid mutable tags as the only release evidence. Record an immutable image digest or other exact artifact identity in the deployment record so later reviewers can verify what was promoted. The pipeline then deploys to development. After automated checks pass, an authorized caller promotes the release to staging. The staging owner validates health and business behavior before requesting production promotion.

The release manager inspects the rollout status and supporting telemetry before approving. The approval policy should define observable evidence, such as successful smoke tests and no critical alert increase. A promotion is a workflow transition, not proof that the service is healthy. If approval remains pending, check the configured approval integration and the caller's permission to create the rollout. A common diagnosis is separating a missing approval from a missing IAM permission.

Before enabling the production sequence, test the pipeline with a noncritical service. Confirm the generated manifests are valid for each target, that target runtime types match, and that release creation produces the expected first rollout. Test rejection as well as approval. Test rollback to the last successful release in a safe environment and inspect whether the application can coexist with its previous schema or message format.

For an emergency rollback, identify the last successful release for that target and the consequences of redeploying it. Use the Cloud Deploy rollback operation rather than creating a new release from uncertain source. Then verify service indicators and document any data repair separately. A rollback restores application deployment state as supported by the target, but does not undo external actions such as messages already processed or records already transformed.

:::warning Common pitfalls
- **Rebuilding for every environment.** Promote the release that passed earlier stages.
- **Treating approval as a health check.** Require evidence and inspect rollout telemetry.
- **Mixing runtime types in one pipeline.** Split incompatible target progressions.
- **Assuming rollback reverses data changes.** Plan backward compatibility and data recovery separately.
- **Leaving approval implicit.** Set and test the production target's approval requirement.
:::

:::exam-lens Exam focus
- Explain how pipeline sequence, targets, releases, and rollouts relate.
- Select Cloud Deploy for managed promotion across supported environments.
- Identify the runtime consistency requirement within a pipeline.
- Apply approval at a target boundary and distinguish it from IAM authorization.
- Understand that rollback uses a previously successful release.
:::

### Case review: Cloud Deploy promotion

A staging rollout succeeded, but production promotion remains blocked. The production target has an approval requirement, the release uses the same image digest, and the approver reports no pending request in their queue. One explanation is a missing rollout approval request; another is that the approver lacks permission to approve for this target. Inspect the rollout status and target configuration first, then verify the exact principal and approval permission. A pipeline sequence defines promotion order, while target configuration defines destination behavior. The release’s artifact identity being unchanged rules out a rebuild as the immediate cause, but it does not prove production readiness. Do not bypass approval by editing the target during an incident. If the approval request was never created, correct the promotion workflow. If it exists but is not actionable, route it to an authorized approver and retain the change ticket. Rollback remains a deployment action and does not reverse database or other external side effects.

:::predict The production target requires approval, but no request appears for the authorized approver. What should be inspected first?
Check rollout status and target approval configuration to determine whether the promotion created an approval request.
:::

## Summary

- The pipeline defines promotion order, while targets identify destinations.
- A release carries rendered configuration and image references through environments.
- Promotion creates a rollout for the next target.
- Cloud Deploy works with Cloud Build and other upstream CI systems.
- Approval is configured per target and needs an operational decision process.
- Rollback redeploys a prior successful release but does not reverse all side effects.
