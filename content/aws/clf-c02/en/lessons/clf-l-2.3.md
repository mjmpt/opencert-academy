---
id: clf-l-2.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.3]
lang: en
title: "Access management: IAM users, roles, policies, the root user and IAM Identity Center"
summary: "Who can do what in an AWS account, why the root user stays locked away, how policies, roles and least privilege work, and where IAM Identity Center and Secrets Manager fit."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS documentation)"
    checked: 2026-11-24
    expect: ["temporary credentials", "least-privilege", "MFA"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_root-user.html
    title: "AWS account root user (AWS documentation)"
    checked: 2026-11-24
    expect: ["root user"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center? (AWS documentation)"
    checked: 2026-11-24
    expect: ["IAM Identity Center"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["rotate"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "identity-based policies"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:putobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html
    title: "Generate credential reports for your AWS account"
    checked: 2026-12-23
    expect: ["credential report", "generated within the past four hours"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/iam/get-credential-report.html
    title: "AWS CLI command reference: get-credential-report"
    checked: 2026-12-23
    expect: ["base64-encoded", "generatedtime"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html
    title: "Revoke user access in IAM Identity Center"
    checked: 2026-12-23
    expect: ["permission set assignments", "revoke user access"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
    title: "Rotate AWS Secrets Manager secrets"
    checked: 2026-12-23
    expect: ["automatic rotation", "rotation by lambda function"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Pre-Audit Access Remediation
A marketing agency created its AWS account two years ago using the founder's email, and everyone still shares that **root user** password. A nightly reporting script uses a static access key pasted in a shared doc, and a former contractor still knows the login. Locking down AWS access before next month's client review requires securing the root user, switching staff to **AWS IAM Identity Center**, replacing static keys with **IAM Roles (temporary credentials)**, and storing remaining credentials in **AWS Secrets Manager**.
:::

## Core AWS IAM building blocks and root-user hygiene

- **AWS Account Root User**: is the identity created with the account. Its access does not come from user or role policies. Protect root credentials, require MFA for root sign-in where used, and reserve root for tasks that require it. AWS Organizations can centrally manage root access for member accounts.
- **IAM Identity Center** (recommended for human workforce): gives employees single sign-on across multiple AWS accounts using your identity provider (such as Microsoft Entra ID or Okta) and **permission sets** that define access through AWS account roles. For offboarding, remove assignments and follow the session-revocation procedure when access must end before a session expires.
- **IAM Roles** (recommended for workloads & cross-account access): issue **temporary credentials** automatically to EC2 instances, Lambda functions, or federated users, eliminating long-term access keys on servers or in code.
- **IAM Users & Groups**: long-term identities inside one account; assign policies to **IAM Groups** rather than directly to individual users, and avoid IAM users when federation or roles can be used.
- **IAM policies**: JSON documents that describe allowed or denied requests. A statement can specify `Effect`, `Action`, `Resource` and a `Condition`. Access starts with an implicit deny. An applicable allow can grant access within the relevant policy boundaries. A matching explicit deny overrides an allow.
- **AWS Secrets Manager vs Systems Manager Parameter Store**: **Secrets Manager** stores secrets such as database credentials and supports configuring rotation; **Parameter Store** stores application config values and simpler secrets.

## Interactive lab: enforce AWS IAM least-privilege evaluation

Toggle the rules for the `reporting_lambda_role`. Start with a legacy allow for deleting a campaign object already active. The exercise should end with the role able to read a known input object and write a known output object. It should be unable to delete the input or list the source bucket. The lab tests matching statements on one role. It does not evaluate conditions, permissions boundaries, organization policies or bucket policies.

```oca-lab
{
  "id": "clf-l-2-3-iam-policy",
  "type": "policy",
  "title": "AWS IAM Least-Privilege & Explicit Deny Evaluation",
  "prompt": "Enable the minimum rules so the Lambda role can read campaigns/q4.csv, write reports/q4.csv, and neither delete the input nor list the source bucket.",
  "trademark": "Simulated AWS IAM policy exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "rules": [
    {
      "id": "iam-lambda-read-campaign",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-lambda-write-reports",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "enabled": false
    },
    {
      "id": "iam-lambda-broad-delete-legacy",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-explicit-deny-delete-campaign",
      "effect": "DENY",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Lambda role reads agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "ALLOW",
      "explain": "Explicit Allow grants read access to the source campaign bucket."
    },
    {
      "label": "Lambda role writes agency-reports",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "expect": "ALLOW",
      "explain": "Enable iam-lambda-write-reports so the role can write finished reports."
    },
    {
      "label": "Lambda role attempts s3:DeleteObject on agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "DENY",
      "explain": "Enable iam-explicit-deny-delete-campaign (or disable the legacy Allow): an Explicit Deny always overrides any Allow."
    },
    {
      "label": "Lambda role attempts to list the source bucket",
      "subject": "reporting_lambda_role",
      "action": "s3:ListBucket",
      "resource": "arn:aws:s3:::agency-campaign-data",
      "expect": "DENY",
      "explain": "The worker reads a known key. No rule grants the bucket-level ListBucket action."
    }
  ]
}
```

## Write the scoped S3 identity policy

Use the AWS [Amazon S3 identity policy examples](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html) to identify the resource type for each action. The vendor sample grants both bucket-level and object-level permissions. In the reporting ticket, the Lambda function receives both object keys from its job configuration. It does not browse either bucket, so give the role access to the named objects and omit the bucket actions. This example assumes the same AWS account and uses sample bucket names and ordinary objects with no additional KMS permissions required.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    },
    {
      "Effect": "Allow",
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::agency-reports/reports/q4.csv"
    }
  ]
}
```

Attach permissions like these to the execution role. Separately, the role's trust policy allows the Lambda service to assume it. The trust relationship answers who can obtain credentials for the role. The permissions policy answers what the role can do with them. Remove the old delete grant if it is no longer needed. During the transition, a scoped explicit deny for the input object's `s3:DeleteObject` request overrides a matching allow. Test attempts to list a bucket or read an unrelated object so the deployment proves the requested access is narrow.

## Treat workforce access and active sessions separately

Give analysts and operators different permission sets based on the tasks in their tickets. A reporting analyst might inspect reports but have no role in deploying the Lambda function. When a contractor leaves, remove the assignments that allow them to assume roles. For a live incident, follow the IAM Identity Center [active-session revocation procedure](https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html). Disabling the identity at the identity provider does not immediately remove permissions from already issued AWS role sessions. Confirm that the contractor cannot obtain a fresh session and that affected active sessions have been addressed.

A developer cannot become the account root user through an identity policy that grants a fictitious sign-in action. Fix routine root use by moving the work to assigned roles and protecting root sign-in and recovery. The AWS account team owns the root recovery process. Ordinary administrators should be able to do their jobs through their own identities, with CloudTrail activity attributable to a principal.

## Auditing account credentials with the IAM Credential Report

After migrating the reporting script, adapt the AWS [credential-report procedure](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html) to check the status of the old IAM users and keys in the authorized account. Generate the report, confirm that it is ready, then download the CSV. This Bash example assumes access to the report APIs.

```bash
aws iam generate-credential-report
aws iam get-credential-report --query Content --output text | base64 --decode > credential-report.csv
```

`get-credential-report` returns Base64-encoded CSV content. The report includes IAM-managed credentials such as password status, MFA status and information about the first two access keys per IAM user. A report generated within the previous four hours can be reused by AWS. Compare the generation time with the credential change before treating the report as evidence of that change. For inventory outside the credential report, check service-specific credentials and access keys separately. Review IAM Identity Center assignments and sessions independently from the account's IAM credential report.

If a password must still exist, identify the service that consumes it and who can read or rotate it. For example, an application that uses a database password can retrieve it from Secrets Manager with a role. Configure a supported rotation mechanism and verify that the application can reconnect after rotation. Storing the password does not on its own rotate credentials in the database.

:::predict Predict before checking: an IAM user belongs to two IAM groups. Group A attaches a policy with `Allow s3:*` on all buckets, while Group B attaches a policy with `Deny s3:DeleteObject` on `arn:aws:s3:::agency-campaign-data/*`. Can the user delete objects in `agency-campaign-data`?
**No.** In AWS IAM policy evaluation, an **Explicit Deny ALWAYS overrides any Explicit Allow**, regardless of which policy or group granted the Allow.
:::

:::warning Common IAM exam traps
- **Putting access keys on EC2 instances or inside application code**: attach an **IAM Role** so AWS delivers short-lived temporary credentials automatically.
- **Creating duplicate IAM users in every AWS account for every employee**: use **AWS IAM Identity Center** for centralized workforce SSO across accounts.
- **Confusing Secrets Manager with KMS**: **AWS KMS** manages encryption keys; **AWS Secrets Manager** stores secrets and supports configured rotation for credentials.
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.3) checkpoints
- Lock away the **root user** (MFA enabled, zero access keys, root-only tasks only).
- Prefer **temporary credentials** (**IAM Roles** for EC2/Lambda/cross-account; **IAM Identity Center** for human workforce SSO).
- Know policy evaluation order: **Implicit Deny by default -> Explicit Allow -> Explicit Deny ALWAYS wins**.
- Pick **AWS Secrets Manager** when a question mentions storing and **automatically rotating** database credentials or API secrets.
:::
