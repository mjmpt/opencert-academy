---
id: dva3-l-2.1
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-2.1]
lang: en
title: "IAM for developers: roles, policies, STS and cross-account access"
summary: Identity and resource policies, how a request is evaluated, roles and trust policies, AssumeRole, PassRole and cross-account patterns.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "Policy evaluation logic (AWS IAM)"
    checked: 2026-12-13
    expect: ["explicit deny"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles.html
    title: "IAM roles"
    checked: 2026-12-13
    expect: ["iam role", "temporary"]
  - url: https://docs.aws.amazon.com/STS/latest/APIReference/API_AssumeRole.html
    title: "AssumeRole (AWS STS API reference)"
    checked: 2026-12-13
    expect: ["assumerole", "durationseconds"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html
    title: "Grant a user permissions to pass a role to an AWS service"
    checked: 2026-12-13
    expect: ["passrole"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM"
    checked: 2026-12-13
    expect: ["least privilege", "temporary credentials"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Lambda execution role holds wildcard S3 permissions in production
A reporting Lambda function in account A needs to read an S3 bucket owned by account B, and a developer's CI job must deploy to a production account without anyone creating long-lived access keys. A teammate pasted `"Action": "*", "Resource": "*"` into a policy "just to make it work". You are asked to replace it with least privilege and to explain why the cross-account read fails with `AccessDenied` even after the bucket policy was changed.
:::

## Apply IAM roles, policies, STS AssumeRole, and cross-account access

### Principals, identities and credentials

A **principal** is an entity that can make a request: an IAM user, an IAM role, a federated user, an AWS service or an anonymous caller. For applications the AWS guidance is consistent: **do not use long-lived access keys**. Give workloads **IAM roles** and let them receive **temporary credentials** (an access key id, a secret key and a session token) from AWS Security Token Service (STS). Roles are assumed by Lambda functions, ECS tasks, EC2 instances (through instance profiles), CI/CD jobs, and by people through federation.

### Policy types

- **Identity-based policies**: JSON attached to a user, group or role. They say what that identity may do.
- **Resource-based policies**: JSON attached to a resource (S3 bucket policy, SQS queue policy, KMS key policy, Lambda resource policy, role trust policy). They say who may access that resource, including principals from other accounts.
- **Permissions boundaries**: set the maximum permissions an identity-based policy can grant to a user or role.
- **Service control policies (SCPs)** in AWS Organizations: set the maximum for accounts.
- **Session policies**: passed when assuming a role to narrow that session further.

A policy statement has `Effect` (Allow or Deny), `Action`, `Resource`, optional `Principal` (resource policies only) and optional `Condition`.

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Sid": "ReadOneTable",
    "Effect": "Allow",
    "Action": ["dynamodb:GetItem", "dynamodb:Query"],
    "Resource": "arn:aws:dynamodb:eu-west-1:111122223333:table/Orders",
    "Condition": {"ForAllValues:StringEquals": {"dynamodb:LeadingKeys": ["${aws:userid}"]}}
  }]
}
```

### How a request is evaluated

For a request AWS evaluates all applicable policies:

1. By default **everything is denied** (an implicit deny).
2. An **explicit Deny** in any applicable policy wins over every Allow.
3. Otherwise an **Allow** must exist, and the boundaries (SCP, permissions boundary, session policy) must also allow it.
4. Within **one account**, an Allow in either the identity policy **or** the resource policy is enough (with some exceptions such as KMS keys, whose key policy must permit access).
5. For **cross-account** access, **both** sides must allow: the identity policy in the caller's account and the resource policy in the resource's account.

This is the answer to the scenario: the bucket policy in account B allowed the role from account A, but the function's role in account A had no `s3:GetObject` permission for that bucket. Cross-account needs an Allow on both sides.

### Roles: trust policy and permissions

An IAM role has two kinds of policy:

- A **trust policy** (a resource-based policy on the role) that says **who may assume it**, for example `lambda.amazonaws.com`, a role in another account or a federated identity.
- **Permissions policies** that say what the role may do once assumed.

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/ci-deployer"},
    "Action": "sts:AssumeRole",
    "Condition": {"StringEquals": {"sts:ExternalId": "partner-7781"}}
  }]
}
```

The `ExternalId` condition protects against the "confused deputy" problem when a third party assumes roles in your account.

### AWS STS and AssumeRole

`sts:AssumeRole` returns temporary credentials for a role. The `DurationSeconds` defaults to one hour, and the role's maximum session duration (from one hour up to 12 hours) limits it. Role chaining (a role assuming another role) is limited to a one-hour session. Related calls: `AssumeRoleWithWebIdentity` (OIDC identity providers, used by Kubernetes service accounts and GitHub Actions), `AssumeRoleWithSAML` and `GetSessionToken`. `aws sts get-caller-identity` tells you which identity you are using.

### PassRole

When you give a role to a service (for example, create a Lambda function with an execution role, or an ECS task), the caller needs **`iam:PassRole`** on that role. This stops a user from handing a more powerful role to a service and escalating privilege. Restrict PassRole to specific role ARNs and to the service with the `iam:PassedToService` condition key.

### Service roles and execution roles

A **service role** is a role that a service assumes to act in your account (CodePipeline, CloudFormation, Lambda). Keep each one narrow, per function or per pipeline.

### Attribute-based and condition-based access

Conditions refine permissions by tag, IP, time, encryption, multi-factor authentication, or the request's principal tags. **ABAC (attribute-based access control)** compares the tags on the principal and the resource (`aws:PrincipalTag/team` equals `aws:ResourceTag/team`) so one policy scales to many teams.

| Access pattern | Use it for | Main check |
|---|---|---|
| IAM role with temporary credentials | AWS workloads and cross-account access | Trust and permissions policies both fit |
| Cognito user pool | Application user sign-in | Validate the intended JWT and claims |
| Cognito identity pool | Temporary AWS credentials for app users | Restrict role credentials to user resources |
| Presigned URL | Short-lived access to one S3 operation | Protect the URL as a bearer token |

- **A session longer than the role allows.** `DurationSeconds` cannot exceed the role's maximum session duration.

```oca-lab
{
  "id": "dva3-l-2-1-iam-least-privilege",
  "type": "policy",
  "title": "Lambda execution role least-privilege check",
  "prompt": "Adjust the rules so order_fn can read orders/in.json, write results/out.json, and cannot delete source orders or call unrelated IAM actions.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "rules": [
    {
      "id": "allow-s3-get-orders",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": true
    },
    {
      "id": "allow-s3-put-results",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::acme-orders/results/out.json",
      "enabled": false
    },
    {
      "id": "allow-s3-delete-legacy",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": true
    },
    {
      "id": "deny-s3-delete-orders",
      "effect": "DENY",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "order_fn reads orders/in.json",
      "subject": "order_fn_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "expect": "ALLOW",
      "explain": "The function needs read access to the input object."
    },
    {
      "label": "order_fn writes results/out.json",
      "subject": "order_fn_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::acme-orders/results/out.json",
      "expect": "ALLOW",
      "explain": "Enable allow-s3-put-results so the worker can store outputs."
    },
    {
      "label": "order_fn attempts to delete orders/in.json",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "expect": "DENY",
      "explain": "Enable deny-s3-delete-orders or disable allow-s3-delete-legacy."
    },
    {
      "label": "order_fn attempts iam:CreateUser",
      "subject": "order_fn_role",
      "action": "iam:CreateUser",
      "resource": "*",
      "expect": "DENY",
      "explain": "Implicit deny blocks unrelated IAM actions with no Allow rule."
    }
  ]
}
```

## Scope execution roles and trust policies to least privilege

Replace the wildcard policy for the reporting function. First find what it needs (for example, from CloudTrail or the IAM Access Analyzer policy generation), then write the narrow statement in account A:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject"],
    "Resource": "arn:aws:s3:::partner-b-reports/monthly/*"
  }]
}
```

And in account B, the bucket policy:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/report-reader"},
    "Action": "s3:GetObject",
    "Resource": "arn:aws:s3:::partner-b-reports/monthly/*"
  }]
}
```

With both in place the function can read. If the bucket uses SSE-KMS with a customer managed key, the key policy in B must also allow the role (see the KMS lesson).

For CI, assume a deployment role instead of storing keys. From a shell:

```bash
CREDS=$(aws sts assume-role \
  --role-arn arn:aws:iam::999988887777:role/prod-deployer \
  --role-session-name ci-$CI_JOB_ID \
  --duration-seconds 3600 \
  --query Credentials --output json)

export AWS_ACCESS_KEY_ID=$(echo "$CREDS" | jq -r .AccessKeyId)
export AWS_SECRET_ACCESS_KEY=$(echo "$CREDS" | jq -r .SecretAccessKey)
export AWS_SESSION_TOKEN=$(echo "$CREDS" | jq -r .SessionToken)
aws sts get-caller-identity
```

In code, the SDK can do the same and refresh before expiry:

```python
import boto3

sts = boto3.client("sts")
resp = sts.assume_role(RoleArn="arn:aws:iam::999988887777:role/prod-deployer",
                       RoleSessionName="deploy")
c = resp["Credentials"]
s3 = boto3.client("s3", aws_access_key_id=c["AccessKeyId"],
                  aws_secret_access_key=c["SecretAccessKey"],
                  aws_session_token=c["SessionToken"])
```

A CLI profile can do it declaratively, with `role_arn` and `source_profile` in `~/.aws/config`. Last, add a deny for the dangerous action as a guardrail, since an explicit Deny cannot be overridden:

```json
{"Effect":"Deny","Action":"s3:DeleteBucket","Resource":"*"}
```

:::predict An identity policy allows s3:DeleteObject, while a bucket policy explicitly denies s3:DeleteObject. What is the effective result?
Deny. In AWS IAM policy evaluation, an explicit deny always overrides any allow.
:::

:::warning Avoid embedding long-lived IAM access keys inside application code
- **Wildcards in production policies.** Use specific actions and resource ARNs. Start from what the code calls.
- **Fixing only one side of a cross-account call.** Both the identity policy and the resource policy must allow.
- **Long-lived access keys in code or CI variables.** Use roles, web identity federation or IAM Identity Center.
- **Forgetting `iam:PassRole`.** Creating a function or task with a role fails with "not authorized to perform iam:PassRole".
- **Confusing trust policy and permissions policy.** "Not authorized to perform sts:AssumeRole" is a trust problem. "Not authorized to perform s3:GetObject" is a permissions problem.
- **Assuming Allow beats Deny.** An explicit Deny always wins.
:::

:::exam-lens Evaluate identity policies, resource policies, and explicit denies
- Decide where a missing permission lives: identity policy, resource policy, trust policy, permissions boundary, SCP, or KMS key policy.
- Apply the rule of evaluation: implicit deny, explicit deny wins, cross-account needs both sides.
- Use roles and temporary credentials via STS instead of access keys, and choose `AssumeRoleWithWebIdentity` for OIDC federation.
- Use `iam:PassRole` correctly, and conditions or ABAC for scaled least privilege.
- Read a policy and say what it permits.

Key takeaways:

- Prefer roles and temporary credentials. Avoid long-lived keys.
- Requests are denied by default. An explicit Deny wins. Cross-account needs Allow on both sides.
- A role has a trust policy (who can assume) and permissions policies (what it can do).
- STS issues the temporary credentials, with a one-hour default session.
- `iam:PassRole` guards role hand-offs. Conditions and ABAC scale least privilege.
:::
