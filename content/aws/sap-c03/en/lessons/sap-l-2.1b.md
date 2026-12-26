---
id: sap-l-2.1b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-2.1]
lang: en
title: "Policy evaluation, boundaries and service control policies in depth"
summary: "Explicit deny always wins over any allow. Boundaries and SCPs cap permissions, they never grant them. Cross account access usually needs allows on both sides. Conditions can turn a matching allow into a denial. Guardrails need testing and protected exception paths."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "Policy evaluation logic (AWS IAM)"
    checked: 2026-12-10
    expect: ["policy evaluation logic", "explicit deny"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_boundaries.html
    title: "Permissions boundaries for IAM entities (AWS)"
    checked: 2026-12-10
    expect: ["permissions boundaries", "permissions boundary"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "Service control policies (AWS Organizations)"
    checked: 2026-12-10
    expect: ["service control polic"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS)"
    checked: 2026-12-10
    expect: ["security best practices in iam", "least privilege"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/what-is-aws-organizations.html
    title: "AWS Organizations (AWS)"
    checked: 2026-12-10
    expect: ["aws organizations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Two incidents confuse a platform team. A developer with an Allow policy still receives AccessDenied in a production account, and a security team member changes a role policy expecting wider access with no effect. Separately, leadership worries that a workload account administrator could disable logging. You need to explain how identity policies, resource policies, boundaries, session policies and service control policies combine, and design guardrails that cap accounts without granting access.
:::

## What you need to know

### How a request is evaluated

AWS evaluates every applicable policy for a request. Evaluation starts from an implicit deny: without any allow, the request is denied. An explicit deny in any applicable policy wins over every allow. Within an account, an allow in an identity based policy or in a resource based policy naming the principal can satisfy the allow requirement, subject to caps. Across accounts, both sides generally must allow: the principal identity policy in its account and a resource policy in the resource account, unless the resource policy names the principal directly in its own account context. Conditions narrow statements by source IP, MFA presence, organisation ID, region, time and resource tags.

Caps intersect rather than add. A permissions boundary on a user or role sets the maximum permissions that identity based policies can grant, even when the identity policy allows more. A session policy narrows a temporary session further. A service control policy attached to an organisation root, organisational unit or account sets the maximum permissions available to principals in that account, including the account root user for most services, with a default full AWS access policy that must be replaced carefully. None of these cap policies grant anything by themselves. The scenario AccessDenied with an allow present is usually a cap, an explicit deny, a missing resource side allow in a cross account call, or a condition that evaluated false.

A worked diagnosis pattern helps fix intuitions. Suppose a role session works in a sandbox account and fails in production with the same identity policy attached. The difference is almost never the allow statement, because the allow is identical. The difference lives in the caps above the principal: production sits under an organisational unit with a Region restriction SCP or a boundary added by the Identity Center permission set, while sandbox does not. Reading the evaluation from the organisation root downward, then the boundary on the principal, then the identity and resource allows, then the conditions, locates the denying layer in minutes. The same order explains the opposite case, where a session unexpectedly succeeds: a resource based policy in the same account allowed the action even though the identity policy did not, which is correct within one account and a common source of confusion in cross account designs, where both sides usually must allow. Recording which layer produced each outcome in the incident ticket turns policy debugging from guesswork into evidence, and the fix is then applied only to the layer that caused the denial, never by adding a broad allow somewhere else in the stack.

### Designing boundaries and SCPs as guardrails

A service control policy design starts from what must never happen in workload accounts: leaving the organisation, disabling mandatory logging, deleting the central trail, detaching the SCP, or creating resources outside approved Regions. SCPs deny those actions for organisational scopes while full operations continue inside the guardrail. Test SCP effects in a sandbox organisational unit first, because an SCP that denies a required service action creates an outage with no local override. SCPs do not apply in the organisation management account in the same way, which is why management account credentials need the strictest protection.

Permissions boundaries serve a different scope: they cap a principal inside one account. Delegated administrators who create roles for developers receive a boundary that permits only workload actions on tagged resources, and the iam:PermissionsBoundary condition forces that boundary onto created roles. Together, SCPs cap accounts from the organisation, boundaries cap principals inside the account, and identity policies grant the actual work. Resource policies on key resources such as KMS keys, S3 buckets and SQS queues add the resource side of cross account grants and can require organisation conditions. The exam expects candidates to layer these correctly instead of writing ever larger allow policies.

### Diagnosing denied access systematically

A denied request yields evidence. CloudTrail records the event, the principal, the action and often the reason context. IAM policy simulation and Access Analyzer explain which policy contributed. The diagnostic order is fixed: check for an explicit deny anywhere, then check each cap in the path from SCP at organisation level through boundary on the principal to session policy, then check for an allow on the identity side and, for cross account calls, on the resource side, then evaluate conditions such as MFA, source IP and organisation. Skipping to adding an administrator policy is the classic wrong move, because an allow cannot override an explicit deny or a cap.

SCP design also interacts with service onboarding. New services and features may be denied by an allow list style SCP until tested. Region restriction SCPs using aws:RequestedRegion are a common guardrail, paired with exceptions for global services that report a home Region. Denying iam:CreatePolicyVersion and organisation leaving actions protects the guardrail itself. Every guardrail needs an owner, a test account and a documented emergency path, because a guardrail with no controlled exception process becomes an incident bottleneck. Professional designs state the cap, the grant and the evidence path together.

## How it works in practice

Write the guardrail as an SCP that denies leaving the organisation and tampering with central logging, then test its effect by simulation. The command block simulates a boundary limited principal.

```bash
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::1111222233334444:user/boundary-test \
  --action-names organizations:LeaveOrganization,cloudtrail:StopLogging \
  --resource-arns '*'
```

Step 1: map the evaluation path for the confused developer: organisation SCPs, account OU, identity policy, boundary and resource policy. Record which layer denied, because the fix belongs only to that layer.

Step 2: draft SCPs that deny organisation leaving, SCP detachment, central CloudTrail tampering and unapproved Regions for workload OUs. Attach them to a sandbox OU and run representative workloads before production attachment.

Step 3: set permissions boundaries for delegated administrators and for service linked role creation paths, with the iam:PermissionsBoundary condition on role creation policies.

Step 4: remove the broad allow that was added during the incident, keep the precise allow, and add an Access Analyzer review and a CloudTrail alert on guardrail changes so the next denial is diagnosed from evidence in minutes.

### Comparison

| Policy layer | Attaches to | Grants or caps |
| --- | --- | --- |
| Identity based policy | User, group or role | Grants the actual permissions for work |
| Resource based policy | Bucket, queue, key or other resource | Grants named principals, enables cross account access |
| Permissions boundary | User or role | Caps identity based grants for that principal |
| Service control policy | Organisation, OU or account | Caps all principals in the account scope |
| Session policy | One temporary session | Narrows that session below the role maximum |

:::predict A deployment role can write one artifact bucket, but its trust policy accepts sessions from an entire external organization. What should the review change first?
Narrow the trust policy to the intended workload identity and verifiable context, such as the approved repository and deployment branch, then test the resulting role session before rollout. The permission policy already limits the destination action, but it does not establish which external workload may assume the role. Review both sides independently: the trust policy determines who can enter, while the permissions policy determines what the session can do. Keep the role short lived, log assumption and use through CloudTrail, and assign an owner for changes to either policy. If the external system cannot provide the required claims, document the exception and use a separate, restricted integration path rather than broadening every deployment role.
:::

:::warning Common pitfalls
- Adding an Allow policy to fix a denial caused by an explicit deny or a boundary cap, which cannot help.
- Treating an SCP or boundary as a grant and wondering why nobody can act.
- Attaching a deny everything SCP to production without a sandbox test, creating an outage.
- Forgetting the resource side allow for cross account access to a bucket or key.
- Letting workload administrators modify the guardrails that constrain them.
:::

:::exam-lens Exam focus
- Walk evaluation in order: implicit deny, explicit deny, caps, then allows and conditions.
- Use SCPs to cap accounts and boundaries to cap principals, identity policies to grant.
- Require both sides to allow for most cross account calls.
- Test SCPs in a sandbox OU before production and protect the guardrail actions.
- Diagnose denials from CloudTrail and simulation evidence, layer by layer.
:::

## Summary

- Explicit deny always wins over any allow.
- Boundaries and SCPs cap permissions, they never grant them.
- Cross account access usually needs allows on both sides.
- Conditions can turn a matching allow into a denial.
- Guardrails need testing and protected exception paths.
