---
id: awsdop-l-036
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-6-1
lang: en
title: Guardrails and credentials for machine identities
summary: Bound delegated IAM administration and give workloads temporary credentials with controlled secret rotation.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain6.html
  title: DOP-C02 Domain 6 task statements
  checked: '2026-12-13'
  expect:
  - Permission management delegation by using IAM permissions boundaries
  - Automating credential rotation for machine identities
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies.html
  title: Policies and permissions in IAM
  checked: '2026-12-13'
  expect:
  - A permissions boundary is an advanced feature in which you set the maximum permissions
  - defines the maximum permissions that the identity-based policies can grant
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies
  checked: '2026-12-13'
  expect:
  - SCPs do not grant permissions to the IAM users and IAM roles
  - An SCP defines a permission guardrail
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
  title: Rotate AWS Secrets Manager secrets
  checked: '2026-12-13'
  expect:
  - Rotation is the process of periodically updating a secret
  - Secrets Manager rotation uses a Lambda function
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
A software company lets application teams create deployment roles in their own AWS accounts. A review finds that one team created a role with broad permissions and placed a database password in an environment file. The cloud security team needs a delegated role ceiling and a credential process that does not expose a static password in source control.
:::

## What you need to know

### Policy layers answer different questions

An identity policy grants actions to an IAM user or role. A resource policy can grant access on a resource such as an S3 bucket or KMS key. A permissions boundary sets the maximum permissions that an identity-based policy can grant to an IAM entity. An AWS Organizations service control policy (SCP) sets a maximum permissions boundary for IAM principals in member accounts. These mechanisms do not replace one another.

For a principal in a member account, an action must survive every applicable restriction and have an applicable allow. The identity policy, boundary, and SCP must permit it, and resource policies and explicit denies also affect the final decision. An SCP never grants permission. An SCP that allows an action only says that the organization has not prohibited it at that layer. The account still needs an IAM or resource policy that grants access.

Use a permissions boundary when a central team delegates role creation but wants to constrain what new roles can do. The developer can create policies within the allowed envelope, while the boundary prevents exceeding that envelope. The boundary does not grant the developer's role new actions. If the boundary omits an action, attaching an identity policy that allows it does not make the action available. Apply boundaries through a controlled provisioning workflow and test them against expected use cases.

SCPs work at the organization, root, organizational unit (OU), or account layer. The effective limits accumulate through the hierarchy. A deny at a parent can block a member account even if its administrator attaches broad IAM permissions. SCPs do not affect the management account's principals, and they do not restrict service-linked roles. Plan control-plane protections with those boundaries in mind. Keep management account use narrow and separately monitored.

### Temporary workload credentials

Applications should receive credentials through an assigned IAM role or another supported federation flow, rather than a developer's personal access key. An EC2 instance profile provides a role to applications on an instance. Other compute services have service-specific role attachment patterns. Trust policies should name the intended service principal and, where supported, constrain the resources or account context that may use the role. The role policy should name the required actions and resources.

Temporary credentials reduce the lifetime of exposed credentials, but they do not fix excessive permissions. A workload role with broad access remains a broad principal while its credentials are valid. Use separate roles for different applications and environments. Avoid sharing one production role across unrelated services. Review both trust relationships and permissions whenever a workload is moved or its deployment method changes.

### Secrets and rotation

Some systems still require passwords or API tokens. AWS Secrets Manager stores secret values encrypted with AWS KMS and controls retrieval through IAM. Rotation updates the credential in Secrets Manager and the target database or service. For managed secrets, AWS can provide managed rotation. For other secret types, rotation can use a Lambda function that updates both sides. A rotation design must account for the consumer: applications need to retrieve the current value and reconnect or refresh it safely.

Rotation is not merely changing a string on a schedule. The target service and stored secret must converge, and consumers must tolerate the transition. A failed rotation can leave the application using an old value or lock out the secret's owner. Monitor rotation status and test recovery in a nonproduction environment. Do not log secret values while diagnosing a failure. Restrict retrieval to the workload role and administrators with a documented need.

| Control | Limits or supplies | Does not do |
|---|---|---|
| Identity policy | Grants actions to an identity | Override an explicit deny or boundary |
| Permissions boundary | Caps identity policy permissions | Grant actions by itself |
| SCP | Caps permissions in member accounts | Grant permissions or govern management account principals |
| IAM role credentials | Supplies temporary workload credentials | Reduce permissions beyond the role policies |
| Secrets Manager rotation | Changes stored and target credentials | Guarantee consumers refresh successfully |

## How it works in practice

The company creates a WorkloadRoleBoundary policy and makes its attachment mandatory in the account vending pipeline. The delegated application team can create a role for its service, but the boundary limits actions to approved workload classes. A deployment review checks three things: the role trust policy identifies the intended compute service, the role permissions are resource-scoped, and the boundary is present. The role is then tested with a positive request and a request that should be denied.

At organization level, the security team tests a proposed SCP in a sandbox OU. It examines CloudTrail service usage and deployment dependencies before attaching the policy to a larger set of accounts. The SCP is applied in small steps and monitored for denied API calls. The team keeps required service-linked roles outside the assumptions for ordinary IAM users and roles. It never uses an SCP as the only way to grant the deployment pipeline access.

For a database password, the team stores the value in Secrets Manager and grants the application role the GetSecretValue action only for the named secret. If a customer managed KMS key is selected, key policy and IAM permissions must also allow the required cryptographic use. The application retrieves the secret at runtime through its AWS SDK credential chain. It does not bake the password into an image or print the response to logs.

The rotation workflow is tested against a staging database. The test verifies that rotation updates the database credential, advances the secret version, and allows a newly started application task to connect. The team also tests what happens when the database endpoint is unreachable during rotation. Operations receive an alert for a failed rotation and follow a documented retry or rollback procedure. Production rotation is enabled only after the application can refresh its connection without a deployment that embeds the old value.

If the team later needs a new API action, it updates the role policy in code, checks whether the boundary allows the action, and submits the change for security review. If the request fails despite the identity allow, it inspects the boundary, SCP hierarchy, resource policy, and explicit denies. This order prevents an operator from responding to a denied request by attaching administrator access without identifying which policy layer blocked it.

:::predict Only the canary version shows more errors, baseline is healthy, and the alarm period completed. What next?
Apply the configured stop or rollback condition, preserve metrics and deployment IDs, then verify recovery.
:::

:::warning Common pitfalls
- **Using an SCP as an allow policy.** SCPs define organization limits; add a separate identity or resource policy grant.
- **Assuming a boundary grants permissions.** Confirm both the identity allow and the boundary ceiling.
- **Ignoring parent OUs.** Evaluate all inherited organization policies, not just the account attachment.
- **Reusing a developer's key in a workload.** Attach a narrowly scoped role and use temporary credentials.
- **Rotating only the secret store value.** The target database or service must accept the new credential too.
- **Selecting a customer KMS key without permissions review.** Confirm key policy and IAM permissions for secret operations.
:::

:::exam-lens Exam focus
- Distinguish identity policy grants, permissions boundaries, SCPs, and resource policies.
- Choose boundaries to constrain delegated IAM role creation.
- Identify the limits of SCPs and their member-account scope.
- Select role-based temporary credentials for AWS workloads.
- Describe the components needed for safe automated secret rotation.
:::

## Summary

- Effective access depends on the combined policy evaluation, including explicit denies.
- A permissions boundary and an SCP cap permissions but do not grant them.
- SCPs apply to member accounts and do not govern management account principals.
- Workloads should use dedicated IAM roles and temporary credentials.
- Secrets Manager rotation must update both the stored secret and its target system.
- Test access, rotation failure handling, and consumer refresh before production rollout.
