---
id: awsdop-l-003
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-1-1
lang: en
title: Promote releases across accounts and Regions
summary: Coordinate pipeline identity, artifact access, and target account roles for environment delivery.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'Content Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - Pipeline deployment patterns for single- and multi-account environments
  - Configuring code, image, and artifact repositories
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/pipelines-create-cross-account.html
  title: Create a pipeline in CodePipeline that uses resources from another AWS account
  checked: '2026-12-13'
  expect:
  - create an AWS Key Management Service (AWS KMS) key to use
  - must configure your actions so that they can still access artifacts
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/actions-create-cross-region.html
  title: Add a cross-region action in CodePipeline
  checked: '2026-12-13'
  expect:
  - one artifact bucket per Region
  - CodePipeline handles the copying of artifacts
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
A software company operates a shared tooling account and separate development, staging, and production accounts. A release pipeline can deploy to development but fails when its production action tries to read the package. The teams have created an IAM role in the target account, but have not addressed artifact encryption or the trust relationship. The release owner needs an explicit cross-account path that keeps artifact access and deployment authority auditable.
:::

## What you need to know

### Identity boundaries in a multi-account pipeline

A multi-account design separates pipeline orchestration from the accounts that host applications. The pipeline account owns the pipeline service role and usually the artifact store. A target account owns the deployment resource and grants a specific role access to it. CodePipeline's service role must be allowed to assume that target role, and the target role's trust policy must allow the intended pipeline role. The target role then needs permissions for the deployment resources and any required artifact access. Both sides matter: an identity policy that permits assuming a role does not create the trust relationship on the target role.

Least privilege applies to each identity. The pipeline role should be restricted to the target role ARN and the actions required by pipeline execution. The target role should be restricted to the deploy service and resources for that environment. Avoid trusting an entire account when the trust can identify a particular role. Keep development and production roles distinct so a test pipeline cannot inherit production authority by accident. Review permission changes as changes to the deployment boundary.

### Artifact storage and encryption

Pipeline actions pass artifacts between stages. In a cross-account design, the artifact bucket and its encryption key must permit the required reads and writes. AWS's cross-account guidance uses a customer-managed AWS Key Management Service key and explicit policies for the pipeline and target account roles. The S3 bucket policy, IAM permissions, and KMS key policy must align. Granting S3 access without KMS decrypt permission can still leave the action unable to read the object. Likewise, a KMS key policy alone does not grant access to the artifact bucket.

There are limits on artifact movement between accounts. An action can generally consume an artifact when it is in the pipeline account, when it was created in the pipeline account for an action in another account, or when it was produced earlier in the same account as that action. Do not design a pipeline that tries to pass an artifact directly between two non-pipeline accounts without considering this constraint. Keep promotion flow understandable and preserve the artifact's identity across stages.

Cross-Region actions add a separate storage consideration. CodePipeline requires an artifact bucket in the pipeline Region and one in each Region where actions run. For CLI or infrastructure-as-code definitions, use the appropriate artifact stores for those Regions. AWS handles copying artifacts for cross-Region actions, but the buckets and keys still need correct configuration. A cross-account boundary and a cross-Region boundary are different: one concerns identity and ownership, the other concerns regional storage and action placement.

| Situation | Required design attention | Typical failure symptom |
|---|---|---|
| Cross-account deployment | Target role trust, assume-role permission, target service access | Action cannot assume target role |
| Encrypted artifact read | S3 permission and KMS key access | Access denied during artifact download |
| Cross-Region action | Artifact store in each action Region | Pipeline definition or action setup fails |
| Shared pipeline, isolated production | Separate production role and scoped trust | Test path can reach production resources |

## How it works in practice

For the claims service, the tooling account stores the pipeline and its artifacts. The production account creates a deploy role whose trust policy names the tooling account's CodePipeline service role as the trusted principal. Its permissions allow only the production deployment operation and required artifact reads. In the tooling account, the pipeline service role can assume that exact production role. The artifact bucket policy permits the target principal where required, and the customer-managed KMS key policy and IAM policies allow the necessary cryptographic operations. This is a coordinated policy set, not a single checkbox.

Before wiring the deployment action, validate each relationship independently. Confirm the pipeline role ARN in the trust policy. Confirm that the role can call `sts:AssumeRole` on the target role. Confirm that the target role can perform the deploy action. Then verify artifact access in both S3 and KMS. Use the role session and CloudTrail events to identify which principal made a denied request. This narrows troubleshooting better than broadening permissions based on a generic access-denied message.

A cross-account action references the target resource and role in the pipeline definition. Keep account IDs, Regions, and role ARNs as explicit deployment configuration, with separate values per environment. Review the final rendered pipeline definition before applying infrastructure changes. Test in a non-production account first. A mismatch between the action Region and artifact store can cause a different error from a missing trust relationship, so inspect the action type, account, Region, input artifact, and role ARN together.

For an organization using a separate regional pipeline action, declare an artifact store for every action Region. Protect each bucket and encryption key with environment-specific controls. Do not assume that CodePipeline's artifact copying means the application artifact becomes public or that permissions are automatically inherited. Check encryption, bucket policy, object access, and retention. Keep only release artifacts needed for investigation and rollback under the approved retention policy.

A release record should also make promotion decisions explainable after the deployment window closes. Store the source commit, pipeline execution identifier, artifact name or digest, target account and Region, and deployment result in the change record. This does not replace CloudTrail, service logs, or the pipeline execution history. It gives operators a compact index to those records. If a rollback is needed, select a known prior artifact and deploy it through the controlled process rather than rebuilding an old branch whose dependencies may have changed. Verify application compatibility with any database or configuration changes before selecting that recovery path.

When a policy update causes a failure, avoid attaching a broad managed policy as a quick fix. Identify the denied API call and the principal that made it. Check whether the deny is from an identity policy, resource policy, permission boundary, organization control, or key policy. Record the narrow permission required, test it in a lower environment, and remove temporary diagnostic grants. This preserves separation between a pipeline that coordinates work and the application roles that execute deployments. A well-documented least-privilege model shortens later incident response because each account owner can verify their part of the trust chain.

### A cross-account release handoff

A platform account owns the pipeline and artifact store. A staging account owns the deployment target. The pipeline action assumes a role in staging that is trusted for the required pipeline identity. The artifact remains encrypted, so the team verifies both the target role’s access to the artifact location and the KMS key policy before execution. For an action in another Region, the pipeline also has a bucket for that Region and can copy the required artifact there. The change record names the source revision, artifact, destination account, Region, and role. A failed action is investigated by checking these boundaries separately: artifact copy, key access, role assumption, then target service permissions. This avoids broadening every permission when one link in the handoff is missing.

:::predict Evidence: A cross-Region deployment action is ready, but its artifact bucket and encryption key permissions were configured only in the pipeline account. Can the target action reliably consume the artifact?
No. Confirm the regional artifact copy, bucket access, and KMS key permissions for the action role and target account before deployment.
:::

:::warning Common pitfalls
- **Configuring only one side of role assumption.** The caller needs permission, and the target role needs a matching trust policy.
- **Granting S3 access but omitting KMS access.** Encrypted objects require compatible key permissions as well as bucket permissions.
- **Trusting an entire account unnecessarily.** Scope trust to the pipeline role and intended actions.
- **Confusing cross-account with cross-Region setup.** Account roles and regional artifact stores solve different problems.
- **Passing artifacts directly between two non-pipeline accounts.** Design the handoff within CodePipeline's artifact constraints.
:::

:::exam-lens Exam focus
- Identify the roles and policies needed for a cross-account action.
- Trace artifact reads through S3 bucket permissions and KMS key permissions.
- Distinguish cross-account role setup from cross-Region artifact stores.
- Diagnose trust, action permission, and artifact access failures separately.
:::

## Summary

- Multi-account delivery needs explicit trust and permission on both sides of role assumption.
- Artifact access depends on both bucket authorization and encryption-key authorization.
- Scope production roles to the pipeline and deployment resources they serve.
- Cross-Region actions require regional artifact stores as well as valid action configuration.
- Keep artifact identity and promotion evidence consistent from build through deployment.
