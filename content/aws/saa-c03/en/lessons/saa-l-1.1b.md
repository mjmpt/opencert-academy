---
id: saa-l-1.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: en
title: "Roles, STS and cross-account access: role-based access control"
summary: "Use IAM roles, AWS STS, role switching, external IDs and resource policies to give temporary, scoped access inside and across accounts."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles.html
    title: "IAM roles"
    checked: 2026-11-23
    expect: ["role"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_temp.html
    title: "Temporary security credentials in IAM"
    checked: 2026-11-23
    expect: ["security token service", "temporary"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_create_for-user_externalid.html
    title: "Access to AWS accounts owned by third parties"
    checked: 2026-11-23
    expect: ["external id", "confused deputy"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_identity-vs-resource.html
    title: "Identity-based policies and resource-based policies"
    checked: 2026-11-23
    expect: ["resource-based"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A retailer keeps production workloads in one AWS account and the analytics team in another. The analytics team needs read access to a production S3 bucket and to a DynamoDB table, and a third-party monitoring vendor needs read-only access to CloudWatch metrics. The current setup has an IAM user per analyst in production, with keys shared in a chat channel. The security team wants every access to be temporary, auditable and removable in one step.

## What you need to know

### What a role is

An IAM role has two kinds of policy. The **permissions policy** says what the role may do. The **trust policy** (a resource-based policy on the role) says who may assume it. A role has no password and no long-term access keys. A principal that assumes it calls AWS Security Token Service (STS), and STS returns temporary credentials: an access key ID, a secret access key and a session token, valid for a limited time. The default session length for `AssumeRole` is one hour, and the role's maximum session duration is configurable (up to 12 hours).

The principal that assumes a role can be an IAM user or role in the same account, a principal in another account, an AWS service (for example the Lambda or EC2 service), or an external identity provider through federation.

### STS operations you should recognize

| API | Used for |
|---|---|
| `AssumeRole` | A principal in your account or another account takes a role. The common call for cross-account access. |
| `AssumeRoleWithSAML` | A user authenticated by a SAML 2.0 identity provider takes a role. |
| `AssumeRoleWithWebIdentity` | A user authenticated by a web identity provider (for example OIDC) takes a role. Amazon Cognito wraps this for mobile and web apps. |
| `GetSessionToken` | An IAM user gets temporary credentials, often to prove MFA. |
| `GetFederationToken` | A custom broker gets credentials for a federated user. |

### Service roles, instance profiles and service-linked roles

A **service role** is a role that an AWS service assumes to act in your account, for example a role that CloudFormation uses to create resources. An **instance profile** is the container that passes a role to an EC2 instance, so the application reads credentials from the instance metadata service and never stores keys. Lambda functions have an execution role. ECS tasks have a task role. A **service-linked role** is predefined by a service, it is created for you, and you cannot change its permissions. EKS pods can get roles for service accounts, so each workload has its own permissions.

### Cross-account access with roles

There are two ways to let another account use a resource.

1. **Role in the resource account.** The production account creates a role whose trust policy names the analytics account (or a specific role there). Analysts assume that role, and the permission policy limits what they can read. Their identity-based policy in the analytics account must also allow `sts:AssumeRole` on that role ARN. When they assume the role they give up their original permissions for the session and use only the role's permissions.
2. **Resource-based policy.** Some services let you name a principal from another account directly in the resource policy (S3 bucket policy, SQS queue policy, KMS key policy, SNS topic policy, Lambda resource policy). The caller keeps its own identity and permissions. For a cross-account request, both sides must allow it: the resource policy in the owning account and an identity-based policy in the caller's account.

Roles suit situations where a person or tool needs several services in the other account. Resource policies suit one resource that many accounts use, or services where the caller must keep its own identity, for example an S3 bucket receiving logs from several accounts.

### Third parties and the confused deputy problem

When a vendor assumes a role in your account, there is a risk called the **confused deputy**: another customer of the same vendor could trick the vendor into using their own role ARN against your account. The defense is the **external ID**. You generate a unique value, add a `sts:ExternalId` condition to the trust policy, and give the value to the vendor. The vendor must present it when assuming the role. In the same spirit, use `aws:SourceArn` and `aws:SourceAccount` conditions when an AWS service acts on your behalf.

### Role switching in the console

A user who signed in with one account can switch to a role in another account. The console shows the active role in the banner and the user can switch back. CloudTrail records `AssumeRole` calls with the original identity, so you can trace who did what. Setting a session name or requiring `sts:SourceIdentity` helps keep that trail clear.

### Limiting who can assume a role

Trust policy conditions can require MFA (`aws:MultiFactorAuthPresent`), limit to your organization (`aws:PrincipalOrgID`) and restrict to named principals. Prefer naming a role or an organization, and avoid trusting a whole account root unless you also control what that account's administrators delegate.

## How it works in practice

Goal: analysts in account `222233334444` read the `orders-prod` bucket in production account `111122223333`.

Trust policy on the production role `AnalyticsReadOnly`:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": { "AWS": "arn:aws:iam::222233334444:role/AnalystsFederated" },
    "Action": "sts:AssumeRole",
    "Condition": { "Bool": { "aws:MultiFactorAuthPresent": "true" } }
  }]
}
```

Permissions policy on the same role:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject", "s3:ListBucket"],
    "Resource": ["arn:aws:s3:::orders-prod", "arn:aws:s3:::orders-prod/*"]
  }]
}
```

An analyst then runs:

```bash
aws sts assume-role \
  --role-arn arn:aws:iam::111122223333:role/AnalyticsReadOnly \
  --role-session-name asmith-q3-report
```

The response contains temporary credentials that expire. To remove access, delete the trust relationship or the role. No keys exist anywhere, so nothing has to be hunted down.

For the monitoring vendor, create a role with `CloudWatchReadOnlyAccess` and a trust policy naming the vendor's account with a `StringEquals` condition on `sts:ExternalId`. Send the external ID over a secure channel and never reuse it between vendors.

## Common pitfalls

- **Only half of the cross-account permission.** A role trust policy without an allow in the caller's account (or a bucket policy without a caller allow) still fails. Check both sides.
- **Keys for third parties.** Do not create IAM users for vendors. Use a role with an external ID.
- **Long session durations by default.** Keep sessions short unless a job really needs more, and expect chained role sessions to be limited to one hour.
- **Trusting `root` of another account too loosely.** Any admin of that account can then delegate access. Name a specific role when you can.
- **Mixing up trust and permissions.** The trust policy decides who may assume. The permissions policy decides what the session may do.
- **Storing instance credentials by hand.** Use the instance profile. Never copy credentials from a role into a file.

## Exam focus

- Choose roles with temporary credentials over IAM users for workloads, cross-account access and third parties.
- Explain trust policy versus permissions policy, and when an external ID is required.
- Choose between a cross-account role and a resource-based policy.
- Identify the STS call that fits SAML, web identity and plain cross-account access.
- Design role-based access control that is auditable through CloudTrail.

## Summary

- A role has a trust policy (who) and permissions (what). STS issues temporary credentials.
- EC2 uses instance profiles, Lambda uses execution roles, ECS uses task roles.
- Cross-account access works through an assumable role or a resource-based policy, and both accounts must allow it.
- Use an external ID for third parties to prevent the confused deputy problem.
- Conditions on trust policies (MFA, organization ID, source ARN) narrow who can assume a role.
- Temporary access is removable in one step, and CloudTrail records each assumption.
