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

## Scenario

A marketing agency opened its AWS account two years ago with the founder's email address. Everyone still signs in as that root user with a shared password. The access key for a nightly reporting script is pasted in a shared document, and a contractor who left in spring still knows the password. A client has scheduled a security review for next month. The new IT manager gets a ticket: "Fix access before the review. Nobody uses root, everyone has their own sign-in, and the script stops using a stored key."

## What you need to know

### The root user

The email address and password used to create the account belong to the **root user**. It has complete access to all services and resources in the account, and IAM policies in the account cannot limit it. Because of that power, AWS recommends:

- Protect the root user with **MFA**. AWS enforces MFA for root users, but you still register and safeguard the device.
- Do not create access keys for the root user.
- Use it only for the tasks that require it, and use other identities for daily work.

Tasks that require root include changing the root email address or password, closing the account, restoring permissions when the only IAM administrator has locked themselves out, and editing an S3 bucket policy that denies all principals. The IAM documentation keeps the full list.

### IAM building blocks

**AWS Identity and Access Management (IAM)** controls who can sign in (authentication) and what they can do (authorization).

| Item | What it is | Use it for |
|---|---|---|
| **IAM user** | An identity with long-term credentials in one account | Rare cases that cannot use federation or roles |
| **IAM group** | A collection of users that share policies | Granting the same permissions to several users |
| **IAM role** | An identity that someone or something assumes, with temporary credentials | Workloads on AWS, cross-account access, federated staff |
| **IAM policy** | A JSON document that allows or denies actions on resources | Defining permissions |

### How policies work

A policy has statements. Each statement has an **Effect** (Allow or Deny), **Actions** (such as `s3:GetObject`), **Resources** (such as one bucket) and optional **Conditions**. Requests are denied by default. An explicit Allow grants access, and an explicit Deny always wins over an Allow.

**AWS managed policies** are written and updated by AWS for common job functions. **Customer managed policies** are your own and can be more precise. Start with managed policies to get going, then move to customer managed policies that grant only what is needed.

### Best practices the exam tests

- **Least privilege**: grant only the permissions a task needs, then refine using access data.
- **Temporary credentials**: people sign in through federation, workloads use roles. An EC2 instance or Lambda function gets an IAM role instead of a stored access key.
- **MFA** for every human with console access, and above all for root.
- **Remove what is unused**: users, roles, keys and permissions. IAM shows last used information to help.
- **Use conditions** to add guardrails, such as requiring MFA or a specific network.

### IAM Identity Center

**AWS IAM Identity Center** is the recommended way to give a workforce access to many AWS accounts and applications. Users sign in once, using the Identity Center directory or an external identity provider such as Microsoft Entra ID or Okta. **Permission sets** define what a user can do in each account, and Identity Center creates the matching roles. When someone leaves, disabling them in the identity provider removes access everywhere.

### Secrets and keys

**AWS Secrets Manager** stores secrets such as database passwords and API keys, controls who can read them with IAM, and can **rotate** them automatically. **AWS Systems Manager Parameter Store** stores configuration values and simpler secrets. Applications fetch the secret at run time, so it never sits in code or a shared document.

### Comparing ways to give access

| Need | Best choice |
|---|---|
| Staff access to several accounts with one sign-in | IAM Identity Center with permission sets |
| An EC2 instance reading from S3 | IAM role attached to the instance |
| A partner account reading one bucket | Cross-account IAM role or bucket policy |
| A third-party tool that cannot use roles | IAM user with a narrow policy and rotated keys, as a last resort |

## How it works in practice

The IT manager plans the fix as one change with four steps.

```text
Change: AWS access cleanup (agency account 111122223333)

Step 1  Root user
        Change password, register MFA device, delete any root access keys
        Store recovery details in the company safe, not a shared doc
Step 2  Workforce sign-in
        Enable IAM Identity Center, connect the company identity provider
        Permission sets: AdminAccess (2 people), PowerUser (devs), ReadOnly (account managers)
Step 3  Reporting script
        Move the script to a Lambda function with an IAM role
        Role policy: read one S3 bucket, write one reports bucket
        Delete the old access key
Step 4  Review
        IAM credential report, remove unused users and keys
```

### A least-privilege policy for the script

```text
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["s3:GetObject"],
      "Resource": "arn:aws:s3:::agency-campaign-data/*"
    },
    {
      "Effect": "Allow",
      "Action": ["s3:PutObject"],
      "Resource": "arn:aws:s3:::agency-reports/*"
    }
  ]
}
```

The role can read one bucket and write to another. Nothing else is allowed, because everything not allowed is denied by default.

### Checking the result

The IAM console dashboard shows security recommendations, such as root MFA. From the CLI:

```text
aws iam get-account-summary
aws iam generate-credential-report
aws iam get-credential-report
```

The summary counts users, roles and MFA devices. The credential report lists each user with password and key age and last use, which goes into the evidence pack for the client.

## Common pitfalls

- **Using root for daily work.** Root cannot be limited by IAM policies. Lock it with MFA and use it only for root-only tasks.
- **Storing access keys on instances or in code.** Attach a role and let AWS hand out temporary credentials.
- **Granting AdministratorAccess to move fast.** Start with least privilege and add permissions when a real need appears.
- **Thinking an Allow beats a Deny.** An explicit Deny always wins.
- **Creating IAM users in every account for every person.** Use IAM Identity Center for central sign-in across accounts.

## Exam focus

- Explain why the root user should be protected with MFA and kept for root-only tasks.
- Tell IAM users, groups, roles and policies apart, and pick a role for workloads.
- Apply least privilege and recognize the default deny and explicit deny rules.
- Choose IAM Identity Center for workforce single sign-on across accounts.
- Pick Secrets Manager for storing and rotating credentials.

## Summary

- The root user has full, unlimitable access; protect it with MFA and avoid daily use.
- IAM users, groups, roles and policies define who can do what; roles give temporary credentials.
- Requests are denied by default, Allow grants, explicit Deny always wins.
- IAM Identity Center gives staff one sign-in to many accounts through permission sets.
- Secrets Manager stores and rotates secrets so they never sit in code or documents.
