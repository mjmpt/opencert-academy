---
id: awsscs-l-028
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-iam-4.2
lang: en
title: Constrain delegated access with boundaries, tags, and session policy
summary: Choose between role-based and attribute-based authorization, use boundaries
  for safe delegation, and investigate excessive permissions.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_boundaries.html
  title: Permissions boundaries for IAM entities
  checked: 2026-12-13
  expect:
  - maximum permissions
  - permissions boundary
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_iam-tags.html
  title: Control access to IAM resources using tags
  checked: 2026-12-13
  expect:
  - control access based on tags
  - aws:PrincipalTag
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies.html
  title: Policies and permissions in IAM
  checked: 2026-12-13
  expect:
  - session policies
  - do not grant permissions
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
A regional operations team needs to create application roles during deployments. A recent review found that one delegated role attached administrator access to a temporary role used by a contractor. The cloud security lead must let the team create approved roles while ensuring that no role it creates can exceed the platform's permitted service set.
:::

## What you need to know

### Role-based access and attribute-based access solve different scale problems

Role-based access control (RBAC) assigns permissions to roles representing job functions or workloads. A role such as `BillingReadOnly` is easy to review because its purpose is explicit. RBAC is a good fit when the number of distinct job functions is manageable and stable. The difficulty comes when each project, environment, or tenant needs a separate role. Policy duplication increases and role assignment becomes a lifecycle task.

Attribute-based access control (ABAC) uses attributes in request conditions. In AWS IAM, tags on principals and resources can express ownership or environment. For example, a policy can compare a principal tag such as `project=alpha` to a resource tag with the same key. This can let a shared role access resources carrying matching approved tags, instead of creating one role per project. Tags are only trustworthy when the permissions to set, change, and remove them are governed. A user who can change the authorization tag may be able to change the access decision.

RBAC and ABAC can coexist. Use a role to represent a workload identity, then use resource tags and conditions to limit which resources that workload can reach. Keep tag keys controlled, define allowed values, and monitor changes to authorization-related tags. Do not rely on a tag match alone if an untrusted actor can supply the principal tag or modify the resource tag.

### Boundaries make delegation safer, but do not grant access

A permissions boundary is a managed policy attached to an IAM user or role. It sets the maximum permissions that identity-based policies can grant to that entity. The role still needs an identity policy to grant the specific actions it needs. If a delegated operator can create roles and attach policies, a boundary can constrain the maximum permissions of those roles, provided the operator cannot remove or replace the boundary outside the approved process.

This does not make boundary design automatic. A boundary with broad actions and resources gives a broad ceiling. A boundary that omits an action prevents an identity policy from enabling that action. The permissions intersection is also affected by organization SCPs and session policies. Explicit denies continue to override allows. Review the boundary attachment and mutation permissions alongside the `CreateRole`, `PutRolePolicy`, `AttachRolePolicy`, and boundary-management permissions that the delegated operator receives.

Session policies provide a request-specific way to narrow permissions when creating a temporary role or federated session. They intersect with the permissions available to the identity and do not add grants. This is useful when one role serves multiple tasks but each session should have a smaller scope. A session policy cannot compensate for a role that lacks the base grant, and it should not be treated as a durable substitute for a reviewed role policy.

| Design choice | Use it when | Operational risk to control |
|---|---|---|
| Separate RBAC roles | Functions have distinct, stable duties | Role sprawl and stale assignments |
| ABAC with tags | Many resources share ownership attributes | Unauthorized tag changes alter access |
| Permissions boundary | A team creates or manages identities within a ceiling | Boundary removal or overly broad ceiling |
| Session policy | A temporary session needs less access than its role | Session parameters are omitted or too broad |

### Authorization analysis should follow the actual request

An authorization failure is often an implicit deny: no applicable policy granted the action. An explicit deny is a direct prohibition and overrides a matching allow. Analyze a denial using the request's principal ARN, action, resource ARN, and relevant condition keys. A policy that appears correct in isolation may not apply because the principal is a role session, the resource ARN differs, a condition key is absent, or the request follows a different network path.

IAM Access Analyzer can help identify resources shared outside an account or organization and can validate policy structure and security findings. Review the finding's principal, resource, and access path. A finding may be expected, for example when a central service account must read a shared bucket. Record the business owner and narrow the policy if the access exceeds that purpose. The IAM Policy Simulator can test selected identity policies and request values, but live environment behavior still needs confirmation against all applicable policy types.

## How it works in practice

Suppose a deployment team must create Lambda execution roles limited to approved application actions. The platform team creates a customer-managed boundary with the maximum service set, and the delegation policy requires that boundary when the team creates each role. The team attaches a narrower identity policy for the particular function. The boundary cannot be a shortcut around trust review: the new role's trust policy should still name the intended service principal and constrain the workload context where the service supports it.

The operator's deployment workflow should fail closed if the boundary is absent. A review should inspect both the requested role policy and the attached boundary, then evaluate their intersection. It should also inspect the operator's own permissions: if it can edit the boundary or pass a more privileged role to a service, the intended ceiling can be bypassed operationally. Keep boundary administration with a separate platform role.

For project data access, a resource policy might require a principal tag and resource tag to match. The key idea resembles this condition fragment:

```json
"Condition": {
  "StringEquals": {
    "aws:ResourceTag/project": "${aws:PrincipalTag/project}"
  }
}
```

Before using a policy variable, verify that the action and resource support the relevant condition keys. Decide who may assign the principal's `project` tag, who may tag the resource, and whether an untagged object should be inaccessible. Test a matching pair, a mismatched pair, a missing tag, and a principal from another project. This tests both intended access and denial boundaries.

For an unexpected grant, start with IAM Access Analyzer's finding and confirm the resource policy in its owning account. Determine whether the principal is an account, role ARN, or a particular session. Remove unnecessary principals or actions, and add conditions only when the caller can reliably satisfy and cannot forge them. Then test expected access and expected denial. For unexpected denial, use the same request facts and inspect every relevant guardrail rather than adding an administrator policy as a diagnostic shortcut.

Document the decision in an authorization record: workload owner, trusted principal, permitted actions, resource scope, conditions, boundary, organization controls, and review date. Include a reason for wildcard resources or broad actions. For ABAC, state the tag authority and allowed vocabulary. This helps reviewers distinguish a deliberate share from accidental external access.

:::predict Evidence check: A deployment role can create application roles, and a review found it could attach administrator permissions. Which guardrail should constrain the permissions of roles it creates?
Apply a permissions boundary that limits the maximum permissions available to delegated roles, and restrict which boundary and policies the deployment role may attach. Confirm that the boundary itself does not grant access and test the resulting role against permitted and prohibited actions.
:::

:::warning Common pitfalls
- **Treating a permissions boundary as a role policy.** It defines the ceiling. Attach a separate grant that gives the role only the task actions.
- **Allowing delegated operators to alter the ceiling.** Separate routine role creation from boundary authoring and attachment controls.
- **Trusting mutable tags.** Protect tag write actions and test missing, malformed, and mismatched values.
- **Making one role cover unrelated workloads.** A session policy can narrow a session, but distinct trust and lifecycle needs often require separate roles.
- **Treating an Access Analyzer finding as automatically malicious.** Confirm the principal and business purpose, then narrow or document the access.
- **Testing only the successful case.** Include negative tests for another project, a missing tag, and an action outside the boundary.
:::

:::exam-lens Exam focus
- Select RBAC for stable duties and ABAC when trusted attributes can safely scale authorization.
- Explain why tag governance is part of an ABAC security design.
- Use a permissions boundary to constrain delegated role creation while preserving separate permission grants.
- Recognize that session policies narrow temporary permissions and do not grant additional access.
- Investigate unintended access with Access Analyzer and authorization failures with policy simulation plus live policy review.
:::

## Summary

- RBAC groups access by job or workload role; ABAC evaluates trusted attributes in policy conditions.
- Protect authorization tags because changing a tag can change the access result.
- A permissions boundary caps identity-based grants but is not itself a grant.
- A session policy narrows temporary credentials and intersects with existing permissions.
- Analyze the precise request and policy path before changing a policy.
- Validate both allowed and denied cases and keep the authorization decision reviewable.
