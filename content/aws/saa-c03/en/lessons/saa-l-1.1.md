---
id: saa-l-1.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: en
title: "Secure access to AWS resources: IAM identities, policies and evaluation logic"
summary: "Design who and what can reach AWS resources: root user, IAM users, groups, policies, MFA and how AWS decides allow or deny."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM"
    checked: 2026-11-23
    expect: ["least privilege", "temporary credentials", "mfa"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "Policy evaluation logic (IAM)"
    checked: 2026-11-23
    expect: ["explicit deny"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_boundaries.html
    title: "Permissions boundaries for IAM entities"
    checked: 2026-11-23
    expect: ["permissions boundary"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_mfa.html
    title: "Using multi-factor authentication (MFA) in AWS"
    checked: 2026-11-23
    expect: ["multi-factor authentication"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A media company runs 14 AWS accounts. Developers keep long-lived access keys on their laptops. A support engineer has the root user password of the main account in a shared spreadsheet. A new compliance rule says that nobody gets more access than the job needs, that every human uses MFA, and that a developer who can create IAM roles must not be able to grant themselves administrator rights. You are asked to redesign the authorization model before the next audit.

## What you need to know

### The identities in an account

Every AWS account starts with one **root user**, the identity tied to the email address used to create the account. It has full, unrestricted access and some tasks only it can do, such as closing the account or changing the support plan. Treat it as a break-glass identity. Enable MFA on it, remove any access keys it has, store the credentials in a vault and do not use it for daily work.

An **IAM user** is a long-term identity with a name and credentials (a console password, access keys, or both). AWS best practice is to avoid IAM users for people and to use federation with temporary credentials instead. IAM users still exist for legacy tools that cannot assume a role. An **IAM group** is a collection of IAM users. You attach policies to the group and every member inherits them. A group cannot be a principal in a resource policy, and groups cannot contain other groups.

An **IAM role** is an identity with permissions but no permanent credentials. Anyone or anything that is allowed to assume it receives temporary credentials. Roles are covered in the next lesson. For this lesson, remember that people should reach AWS through a role or through IAM Identity Center, and workloads should use roles.

### Policies: the language of permissions

A policy is a JSON document made of statements. Each statement has an `Effect` (Allow or Deny), `Action`, `Resource` and optionally `Principal` and `Condition`. AWS defines several policy types, and the exam expects you to know which one answers which design problem.

| Policy type | Attached to | What it does |
|---|---|---|
| Identity-based policy | User, group or role | Grants permissions to that identity. AWS managed, customer managed and inline variants exist. |
| Resource-based policy | A resource such as an S3 bucket, SQS queue or KMS key | Grants permissions to listed principals, including principals in other accounts. |
| Permissions boundary | User or role | Sets the maximum permissions an identity-based policy can give that identity. It grants nothing by itself. |
| Service control policy (SCP) | Organization root, OU or account | Sets the maximum permissions for accounts in an AWS Organizations. It grants nothing by itself. |
| Session policy | A role session or federated session | Limits the permissions of one temporary session further. |

AWS managed policies are a good start. Customer managed policies are better for production because you control their content and version, and you can attach them to many identities. Inline policies belong to a single identity and disappear with it. Use them only when a strict one-to-one link is the point.

### How AWS evaluates a request

When a principal makes a request, AWS builds a request context (who, what action, which resource, which conditions) and evaluates all policies that apply. The logic is short and worth memorizing:

1. By default every request is denied. This is the **implicit deny**.
2. An **explicit deny** in any applicable policy ends the evaluation. Deny always wins.
3. Otherwise the request needs an allow. Within one account, an allow in an identity-based policy or a resource-based policy is enough, as long as no boundary, SCP or session policy blocks it.
4. If the identity has a permissions boundary or the account sits under an SCP, the action must be allowed by those policies as well. The effective permission is the intersection.

Conditions refine the statements. Common condition keys are `aws:SourceIp`, `aws:MultiFactorAuthPresent`, `aws:PrincipalOrgID`, `aws:RequestedRegion` and `aws:SecureTransport`. A condition lets you say "allow this only from the corporate range, only with MFA, only inside our organization".

### Multi-factor authentication

MFA adds a second proof of identity. AWS supports passkeys and FIDO security keys, virtual authenticator apps and hardware TOTP tokens. For the root user and for any human with console access, MFA is the baseline. You can force MFA with a policy that denies all actions except those needed to set up a device when `aws:MultiFactorAuthPresent` is false.

### Least privilege in practice

Least privilege means granting only the permissions needed for the task. You rarely know them exactly on day one. The usual path is to start with an AWS managed job-function policy, watch what is actually used, and tighten. IAM Access Analyzer can generate a policy from CloudTrail activity, report unused access and flag resources shared outside your account or organization. Review last-used information for users, roles and access keys, and remove what is stale.

### Permissions boundaries for delegated administration

Suppose you want developers to create their own roles for Lambda functions without being able to escalate to administrator. Give the developers a policy that allows `iam:CreateRole` and `iam:AttachRolePolicy` only when the request sets a specific permissions boundary, using the `iam:PermissionsBoundary` condition key. Any role they create is then capped by that boundary, whatever policies they attach.

## How it works in practice

This is a policy that denies everything except MFA self-service when the user has no MFA. It is attached to a group called `Developers` in addition to the group's normal allow policy.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyAllExceptMfaSetupWithoutMfa",
      "Effect": "Deny",
      "NotAction": [
        "iam:CreateVirtualMFADevice",
        "iam:EnableMFADevice",
        "iam:ListMFADevices",
        "iam:ResyncMFADevice",
        "sts:GetSessionToken"
      ],
      "Resource": "*",
      "Condition": {
        "BoolIfExists": { "aws:MultiFactorAuthPresent": "false" }
      }
    }
  ]
}
```

Steps to apply the redesign from the scenario:

1. Create MFA for the root user in every account, delete root access keys and store the credentials in a vault with two named custodians.
2. Replace IAM users with federated access (next lessons). Where a legacy tool still needs an IAM user, give it one narrow policy and rotate its keys.
3. Put people in groups by job function and attach customer managed policies to the groups.
4. Add the MFA-enforcing policy above to every human group.
5. Create a permissions boundary policy that lists the services developers may use. Let the `Developers` group create roles only with that boundary attached.
6. Turn on IAM Access Analyzer. Review its findings for external access and unused permissions each month.

You can test a policy before you rely on it with the IAM policy simulator or with the CLI:

```bash
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::111122223333:user/dev1 \
  --action-names s3:GetObject \
  --resource-arns arn:aws:s3:::reports-bucket/q3.csv
```

## Common pitfalls

- **Using the root user for routine tasks.** Create an admin role or Identity Center permission set and keep the root user for the few tasks that need it.
- **Believing a boundary or SCP grants access.** They only cap. An identity still needs an allow in its own policies.
- **Forgetting that explicit deny beats allow.** A broad deny in an SCP or boundary cannot be overridden by a narrow allow elsewhere.
- **Embedding access keys in code or AMIs.** Use roles for workloads. Keys leak through repositories, logs and images.
- **Wildcard actions and resources.** `"Action": "*", "Resource": "*"` is the opposite of least privilege. Use specific actions, ARNs and conditions.
- **Never reviewing last-used data.** Unused users and keys are free access for an attacker. Remove them.

## Exam focus

- Pick the right identity for a human, a workload and a legacy tool, and justify avoiding long-term keys.
- Apply MFA and root user hardening as the first answer to account protection questions.
- Decide between identity-based and resource-based policies, and use boundaries to delegate role creation safely.
- Walk through the evaluation logic: implicit deny, explicit deny, intersection with boundaries and SCPs.
- Choose least privilege tooling: IAM Access Analyzer, last-used information, the policy simulator.

## Summary

- The root user is for break-glass tasks only, protected by MFA and with no access keys.
- People use federation and roles. Workloads use roles. IAM users with keys are the exception.
- Identity-based policies grant, resource-based policies grant across accounts, boundaries and SCPs only cap.
- An explicit deny always wins. The default is an implicit deny.
- Conditions such as MFA, source IP and organization ID make permissions precise.
- Use Access Analyzer and last-used data to keep permissions at the minimum.
