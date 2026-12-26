---
id: awsscs-l-027
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-iam-4.2
lang: en
title: Build authorization from policy layers and explicit trust
summary: Trace how identity, resource, boundary, session, and organization policies
  combine, then diagnose a cross-account role access failure.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies.html
  title: Policies and permissions in IAM
  checked: 2026-12-13
  expect:
  - resource-based policies
  - identity-based policies
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic
  checked: 2026-12-13
  expect:
  - explicit deny
  - intersection
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_boundaries.html
  title: Permissions boundaries for IAM entities
  checked: 2026-12-13
  expect:
  - maximum permissions
  - does not provide permissions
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
A media company stores approved release packages in a central S3 account. A build role in a separate production account must read one prefix, while developers must not gain the same access. A deployment succeeds in staging but production receives `AccessDenied`. The security engineer needs to identify the missing authorization layer without widening the bucket to every account role.
:::

## What you need to know

### A request is evaluated against several kinds of policy

Authentication establishes which principal made a request. Authorization then evaluates applicable policy documents against the action, resource, principal, and request context. A principal that successfully assumes a role still might lack permission to call S3. Role trust controls who may assume the role. The role's permissions control what an assumed session may do. These solve different questions and should be reviewed separately.

Identity-based policies attach to users, groups, or roles. They describe allowed actions on resources and can include conditions. Resource-based policies attach to resources, such as an S3 bucket, and name the principal that can access that resource. A bucket policy can authorize a principal from another account, but cross-account access generally needs authorization on both sides: the resource account trusts or grants the principal, and the principal's account grants its identity permission to make the request.

An IAM role is both an identity and a resource. Its trust policy is a resource-based policy describing which principals can call `sts:AssumeRole`. Its permissions policy is identity-based and describes what the resulting role session can do. A role trust policy that names the build role does not itself allow reading an object. Likewise, an S3 permission attached to a role does not make that role assumable.

### Grants and guardrails have different jobs

Identity and resource policies can grant access. Several other policy types limit the maximum effective access. A permissions boundary sets the maximum permissions that identity policies can grant to a user or role. It does not grant permissions on its own. A session policy can further reduce what a particular assumed-role session can do. Service control policies (SCPs) set maximum available permissions for IAM users and roles in organization member accounts. SCPs do not grant access. AWS Organizations resource control policies (RCPs) constrain permissions available to resources in an organization.

For many policy combinations, think in terms of an intersection: an action must be allowed by each applicable guardrail and by a granting policy. An explicit deny overrides an allow. Identity-based and resource-based policies in the same account can contribute a union of grants, subject to explicit denies and other applicable policy types. This is why a statement such as “the role has S3 access” is incomplete. You need to inspect every policy that applies to the specific principal and request.

| Policy layer | Primary purpose | What it does not do by itself |
|---|---|---|
| Role trust policy | Controls who can assume the role | Grant S3 object access |
| Identity policy | Grants actions to an identity | Override an explicit deny or maximum boundary |
| Bucket policy | Grants or denies access to bucket resources | Replace the caller's account-side grant for cross-account access |
| Permissions boundary | Caps identity-policy permissions | Grant actions listed in the boundary |
| Session policy | Narrows a temporary session | Add permissions to the role |
| SCP | Sets organization maximum permissions for member accounts | Grant an action to an identity |

### Conditions make authorization contextual

Conditions let a policy make a grant depend on request attributes. Common patterns include limiting access to a named resource prefix, requiring a transport condition, or matching principal and resource tags for attribute-based access control (ABAC). Tags can help scale a role-based design when resource ownership changes frequently, but the tag-writing permissions become security-sensitive. If an operator can change a trusted tag, that operator may influence which resources a condition treats as eligible.

Use the narrowest action, resource, and condition set that supports the task. Avoid broad wildcards when resource-level permissions are supported. Some actions require `Resource: "*"`; document why that is necessary and constrain the request with conditions or separate roles where possible. Do not copy a policy from a different service action without checking that action's resource and condition support.

## How it works in practice

Assume account `111122223333` owns the build role and account `444455556666` owns the bucket. The bucket has a release prefix. The role trust permits the named build role to assume it, while the role permissions and bucket policy each allow only object reads under that prefix. An abbreviated bucket statement might look like this:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Sid": "ReadReleaseObjects",
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/ReleaseBuild"},
    "Action": "s3:GetObject",
    "Resource": "arn:aws:s3:::central-artifacts/releases/*"
  }]
}
```

The role's identity policy must also allow `s3:GetObject` on the same object ARN. The role trust policy must allow the intended source principal to assume `ReleaseBuild`. The account's SCP and any attached permissions boundary must not exclude S3. If the bucket uses an endpoint policy for requests through a VPC endpoint, that policy is another possible restriction for that traffic path.

Investigate the failed request in a fixed order. First, record the caller ARN and exact action, object ARN, and request context from the failure and CloudTrail event. Confirm the application assumed the expected role, rather than a developer role or an expired credential. Next, inspect the trust policy if assumption failed. If assumption succeeded, compare the role's identity policy and bucket policy against the exact object ARN. Then inspect boundaries, session policy parameters, SCPs, RCPs, and endpoint policy as applicable. A wildcard test is not a diagnosis and risks masking the actual missing statement.

The IAM Policy Simulator can test many identity-policy effects and selected conditions. It is useful for isolating a candidate action and resource, but it does not model every live request context or every resource policy behavior. Use it as one evidence source, then verify the real principal, policies, and resource in the affected account. IAM Access Analyzer can identify external access and validate policy findings. Its findings help locate unintended grants; they do not prove that every desired request will succeed.

For a least-privilege review, write down the access tuple before authoring: principal, action, resource, and necessary conditions. For this workload it is the assumed build role, `s3:GetObject`, the release object ARN pattern, and any business-required context. Do not include `s3:ListBucket` unless the build actually lists keys. If listing is required, grant it separately on the bucket ARN and constrain the prefix with the appropriate condition. Object and bucket ARNs are different resource forms.

:::predict Evidence check: The production build role has an identity policy allowing S3 reads, but the central bucket rejects access and its policy names another role. Which authorization layer needs attention?
Check the complete cross-account authorization path. The caller needs an identity policy that permits the request, and the bucket resource policy must authorize the intended production role or principal. Then check boundaries, session policies, and organization controls for explicit restrictions. Preserve the prefix scope rather than broadening access to all roles.
:::

```oca-lab
{
  "id": "awsscs-027-cross-account-policy",
  "type": "branch",
  "title": "Review cross-account S3 access",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A production build role has an identity allow for one S3 prefix, but the bucket policy names only the staging role. What should be corrected?",
      "choices": [
        {
          "label": "Authorize the intended production role in the bucket policy while preserving the prefix restriction.",
          "verdict": "best",
          "outcome": "The resource policy now names the production caller without broadening the data scope.",
          "explain": "Cross-account access requires the relevant caller and resource authorization layers.",
          "next": "second"
        },
        {
          "label": "Add the same prefix permission to the production identity policy again.",
          "verdict": "avoid",
          "outcome": "The bucket policy still names only staging.",
          "explain": "Duplicating an identity permission cannot supply missing authorization from the resource account."
        }
      ]
    },
    "second": {
      "prompt": "The updated request is still denied, and the role has a permissions boundary. What evidence should the engineer inspect?",
      "choices": [
        {
          "label": "Review the boundary and any session, organization, or explicit deny controls against the requested action.",
          "verdict": "best",
          "outcome": "The engineer can identify a limiting policy layer before changing permissions.",
          "explain": "An identity allow does not override explicit restrictions or a boundary that excludes the action."
        },
        {
          "label": "Remove the prefix restriction from the bucket policy and retry.",
          "verdict": "avoid",
          "outcome": "The resource grant becomes broader without explaining the denial.",
          "explain": "Changing the resource scope does not establish whether the boundary or another policy limits this request."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Confusing authentication with authorization.** A successful role assumption proves the trust relationship worked. It does not prove that the role can read the requested object.
- **Treating a boundary as a permission grant.** A boundary can cap a role's identity permissions, but another applicable policy must grant the requested action.
- **Assuming SCPs grant access.** An SCP allow only leaves an action available within the organization maximum. The identity still needs a permission grant.
- **Using a role trust policy as an S3 grant.** Trust controls `AssumeRole`; the bucket and role permission policies govern object requests.
- **Testing only the console path.** The console may make additional API calls. Reproduce the failing API action and resource rather than treating console success as proof.
- **Using a broad wildcard to silence denial.** Determine whether the mismatch is principal, action, resource ARN, condition, or guardrail, then fix only that layer.
:::

:::exam-lens Exam focus
- Separate role trust from permissions granted to a role session.
- Identify when cross-account access needs both resource-side and identity-side authorization.
- Distinguish a grant from a permissions boundary, session policy, SCP, or RCP.
- Apply explicit-deny precedence and understand union versus intersection cases.
- Choose IAM Policy Simulator and Access Analyzer as diagnostic aids, then verify actual policy context.
:::

## Summary

- IAM evaluates a request using its principal, action, resource, and context.
- Trust policies answer who can assume a role; permission policies answer what the session can do.
- Cross-account access usually requires authorization in both the principal and resource accounts.
- Boundaries, session policies, SCPs, and RCPs limit access and do not serve as grants.
- Explicit deny wins, and policy layers must be inspected for the exact failed request.
- Use simulation and analysis tools to focus investigation, then confirm the live policy path.
