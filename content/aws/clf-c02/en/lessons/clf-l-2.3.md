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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Pre-Audit Access Remediation
A marketing agency created its AWS account two years ago using the founder's email, and everyone still shares that **root user** password. A nightly reporting script uses a static access key pasted in a shared doc, and a former contractor still knows the login. Locking down AWS access before next month's client review requires securing the root user, switching staff to **AWS IAM Identity Center**, replacing static keys with **IAM Roles (temporary credentials)**, and storing remaining credentials in **AWS Secrets Manager**.
:::

## Core AWS IAM building blocks and root-user hygiene

- **AWS Account Root User**: has unrestricted authority across the entire account and **cannot be limited by IAM policies**. Protect it with **MFA**, delete all root access keys, and reserve it strictly for root-only tasks (changing root email/password, closing the account, restoring a locked-out IAM admin or locked S3 bucket policy).
- **IAM Identity Center** (recommended for human workforce): gives employees single sign-on across multiple AWS accounts using your identity provider (such as Microsoft Entra ID or Okta) and **Permission Sets** that issue temporary credentials; disabling one departing user revokes access everywhere.
- **IAM Roles** (recommended for workloads & cross-account access): issue **temporary credentials** automatically to EC2 instances, Lambda functions, or federated users, eliminating long-term access keys on servers or in code.
- **IAM Users & Groups**: long-term identities inside one account; assign policies to **IAM Groups** rather than directly to individual users, and avoid IAM users when federation or roles can be used.
- **IAM Policies**: JSON documents stating `Effect` (`Allow` or `Deny`), `Action`, `Resource`, and optional `Condition`. Evaluation follows three iron rules: **Implicit Deny by default** -> **Explicit Allow grants** -> **Explicit Deny ALWAYS overrides any Allow**.
- **AWS Secrets Manager vs Systems Manager Parameter Store**: **Secrets Manager** securely stores database passwords and API keys with **automatic rotation**; **Parameter Store** stores application config values and simpler secrets.

## Interactive lab: enforce AWS IAM least-privilege evaluation

Toggle the IAM policy rules below to apply least privilege: allow the `reporting_lambda_role` to read `agency-campaign-data` and write `agency-reports`, deny deleting objects from `agency-campaign-data` (even if a broad Allow exists), and block daily console root usage.

```oca-lab
{
  "id": "clf-l-2-3-iam-policy",
  "type": "policy",
  "title": "AWS IAM Least-Privilege & Explicit Deny Evaluation",
  "prompt": "Configure the IAM rules so reporting_lambda_role can read agency-campaign-data and write agency-reports, cannot delete agency-campaign-data (Explicit Deny wins), and daily_dev cannot act as root_user.",
  "trademark": "Simulated AWS IAM policy exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "rules": [
    {
      "id": "iam-lambda-read-campaign",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "agency-campaign-data",
      "enabled": true
    },
    {
      "id": "iam-lambda-write-reports",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "agency-reports",
      "enabled": false
    },
    {
      "id": "iam-lambda-broad-delete-legacy",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "agency-campaign-data",
      "enabled": true
    },
    {
      "id": "iam-explicit-deny-delete-campaign",
      "effect": "DENY",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "agency-campaign-data",
      "enabled": false
    },
    {
      "id": "iam-root-daily-legacy",
      "effect": "ALLOW",
      "subject": "daily_dev",
      "action": "console_login",
      "resource": "root_user",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Lambda role reads agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "agency-campaign-data",
      "expect": "ALLOW",
      "explain": "Explicit Allow grants read access to the source campaign bucket."
    },
    {
      "label": "Lambda role writes agency-reports",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "agency-reports",
      "expect": "ALLOW",
      "explain": "Enable iam-lambda-write-reports so the role can write finished reports."
    },
    {
      "label": "Lambda role attempts s3:DeleteObject on agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "agency-campaign-data",
      "expect": "DENY",
      "explain": "Enable iam-explicit-deny-delete-campaign (or disable the legacy Allow): an Explicit Deny always overrides any Allow."
    },
    {
      "label": "Developer tries daily sign-in using root_user",
      "subject": "daily_dev",
      "action": "console_login",
      "resource": "root_user",
      "expect": "DENY",
      "explain": "Disable iam-root-daily-legacy: lock away root with MFA and use IAM Identity Center for daily work."
    }
  ]
}
```

## Auditing account credentials with the IAM Credential Report

After migrating the script to a Lambda execution role and moving staff into IAM Identity Center, verify zero stale credentials remain:

```bash
aws iam get-account-summary
aws iam generate-credential-report
aws iam get-credential-report
```

The **IAM Credential Report** lists every IAM user's password age, MFA status, and access key last-used timestamp for client audit packs.

:::predict Predict before checking: an IAM user belongs to two IAM groups. Group A attaches a policy with `Allow s3:*` on all buckets, while Group B attaches a policy with `Deny s3:DeleteObject` on `arn:aws:s3:::agency-campaign-data/*`. Can the user delete objects in `agency-campaign-data`?
**No.** In AWS IAM policy evaluation, an **Explicit Deny ALWAYS overrides any Explicit Allow**, regardless of which policy or group granted the Allow.
:::

:::warning Common IAM exam traps
- **Putting access keys on EC2 instances or inside application code**: attach an **IAM Role** so AWS delivers short-lived temporary credentials automatically.
- **Creating duplicate IAM users in every AWS account for every employee**: use **AWS IAM Identity Center** for centralized workforce SSO across accounts.
- **Confusing Secrets Manager with KMS**: **AWS KMS** manages encryption keys; **AWS Secrets Manager** stores and **automatically rotates** database passwords and API credentials.
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.3) checkpoints
- Lock away the **root user** (MFA enabled, zero access keys, root-only tasks only).
- Prefer **temporary credentials** (**IAM Roles** for EC2/Lambda/cross-account; **IAM Identity Center** for human workforce SSO).
- Know policy evaluation order: **Implicit Deny by default -> Explicit Allow -> Explicit Deny ALWAYS wins**.
- Pick **AWS Secrets Manager** when a question mentions storing and **automatically rotating** database credentials or API secrets.
:::
