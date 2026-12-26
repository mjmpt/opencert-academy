---
id: soa-l-4.1
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-4.1]
lang: en
title: "Configuring IAM identities, password policies and MFA"
summary: "Account password policy, MFA choices, roles with trust and permissions policies, and resource policies, with the documented defaults."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_passwords_account-policy.html
    title: "Setting an account password policy for IAM users"
    checked: 2026-12-08
    expect: ["password policy", "Minimum password length"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_mfa.html
    title: "Multi-factor authentication for AWS and IAM"
    checked: 2026-12-08
    expect: ["multi-factor authentication", "Passkeys and security keys"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles.html
    title: "IAM roles"
    checked: 2026-12-08
    expect: ["trust policy", "temporary security credentials"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_condition-keys.html
    title: "AWS global condition context keys"
    checked: 2026-12-08
    expect: ["aws:MultiFactorAuthPresent", "aws:SourceIp"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
A security review finds that three IAM users in the finance account have no MFA device. One of them has an access key that has not been rotated in two years. A contractor also has a long-term access key for a CI job, and the team wants that job to use a role. Your change window is tonight. You must tighten the account password rules, enforce MFA for humans, and move the contractor job to a role without breaking the nightly reconciliation.

This lesson covers the four controls you use for that work: the account password policy, MFA, roles with trust and permissions policies, and resource-based policies. The exam expects you to pick the right control for a symptom, and to avoid long-term credentials when a role works.
:::

## What you need to know

### The account password policy

The account password policy applies to IAM users in the account. It sets rules such as minimum length, required character types, password expiration, and password reuse prevention. If you do not set a custom policy, IAM users must meet the default AWS password policy. The documented default requires a minimum password length of 8 characters and a maximum length of 128 characters, with at least three of the four character types.

Changes do not always take effect at the same moment. Some settings, such as minimum length and character types, apply the next time users change their password. Other settings apply immediately. You can also prevent reuse of a set number of previous passwords. The password policy does not stop an active user from keeping an old password until the user changes it, so plan a forced reset for accounts that need one.

The policy is an account setting. It does not replace MFA. A strong password still falls to phishing, so MFA is the second control.

### MFA options

AWS supports several MFA types. The current IAM documentation lists passkeys and security keys, virtual authenticator applications, and hardware TOTP tokens. The documentation recommends phishing-resistant MFA, such as passkeys and security keys, whenever possible, because FIDO-based authenticators use public key cryptography.

MFA can be required in a policy. A common pattern is a deny statement that blocks most actions when the session has no MFA. The condition key `aws:MultiFactorAuthPresent` shows whether the caller signed in with MFA. You must allow users to register their own MFA device, or they cannot get past the deny.

### Roles, trust policies and permissions policies

An IAM role has two policies you must keep separate. The trust policy says who can assume the role. The permissions policy says what the role can do after it is assumed. A role gives temporary security credentials for a role session, so no long-term access key is needed. That is why a CI job, an EC2 instance, or a Lambda function should use a role.

The trust policy is a resource-based policy attached to the role. It names a principal, such as an AWS account, an IAM role, or a service principal. If the trust policy does not list the caller, the call to `sts:AssumeRole` fails with access denied, even when the caller's own policy allows AssumeRole.

### Resource policies and policy conditions

A resource policy sits on the resource itself, such as an S3 bucket, an SQS queue, or a KMS key. It lists the principals that can act on that resource. For a call inside one account, either the identity policy or the resource policy can grant access. For a call across accounts, both must allow it.

Conditions narrow a statement. Common keys include `aws:SourceIp`, `aws:SourceVpce`, `aws:PrincipalOrgID`, `aws:MultiFactorAuthPresent`, and `aws:SecureTransport`. A condition does not grant access by itself. It only limits when an allow or deny applies.

### Choosing the control

| Symptom or goal | Control to use | Why |
|---|---|---|
| Users reuse weak or old passwords | Account password policy | Applies rules to every IAM user in the account |
| Console sign-in needs a second factor | MFA plus a deny when MFA is absent | Adds a factor and enforces it in policy |
| Workload needs AWS access without keys | IAM role with a trust policy | Issues temporary credentials |
| Another account must read a bucket | Bucket resource policy plus the caller's policy | Cross-account access needs both sides |
| Access only from the office network | Condition on `aws:SourceIp` | Restricts when an allow applies |

## How it works in practice

First, read the current password policy. This command shows the rules in place before the change.

```bash
aws iam get-account-password-policy
```

Next, set a policy that matches the security baseline. Reuse prevention and expiration are optional. Test the effect on a staging account first, because some values force a password change at the next sign-in.

```bash
aws iam update-account-password-policy \
  --minimum-password-length 14 \
  --require-uppercase-characters \
  --require-lowercase-characters \
  --require-numbers \
  --require-symbols \
  --allow-users-to-change-password \
  --max-password-age 90 \
  --password-reuse-prevention 12
```

Now enforce MFA for human users with a policy. The statement below denies everything except the actions a user needs to manage their own MFA device and password. It applies when the session has no MFA.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "AllowSelfMfaAndPassword",
      "Effect": "Allow",
      "Action": [
        "iam:CreateVirtualMFADevice",
        "iam:EnableMFADevice",
        "iam:ResyncMFADevice",
        "iam:ListMFADevices",
        "iam:ChangePassword",
        "iam:GetUser"
      ],
      "Resource": "*"
    },
    {
      "Sid": "DenyAllWithoutMfa",
      "Effect": "Deny",
      "NotAction": [
        "iam:CreateVirtualMFADevice",
        "iam:EnableMFADevice",
        "iam:ResyncMFADevice",
        "iam:ListMFADevices",
        "iam:ChangePassword",
        "iam:GetUser"
      ],
      "Resource": "*",
      "Condition": {
        "BoolIfExists": { "aws:MultiFactorAuthPresent": "false" }
      }
    }
  ]
}
```

The contractor job moves to a role. The trust policy allows the CI runner role in the build account to assume the role, and the permissions policy allows only the reconciliation reads. The account ID below is a documentation placeholder.

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": { "AWS": "arn:aws:iam::111122223333:role/ci-runner" },
    "Action": "sts:AssumeRole"
  }]
}
```

Create the role, then attach the permissions policy. After the job runs with the role, deactivate and delete the old access key.

```bash
aws iam create-role --role-name nightly-reconciliation \
  --assume-role-policy-document file://trust.json
aws iam put-role-policy --role-name nightly-reconciliation \
  --policy-name read-ledger --policy-document file://ledger-read.json
aws iam update-access-key --user-name contractor-ci \
  --access-key-id AKIAEXAMPLE0000000 --status Inactive
```

The access key ID above is a placeholder. Never record a real key ID in a runbook or ticket. Check the result with the same role-based call from the job host, then delete the key once the job has run cleanly for a full cycle.

:::warning Common pitfalls
- **Adding an MFA deny without an MFA self-service allow.** Users lock themselves out and cannot register a device. Allow the MFA setup actions first.
- **Forgetting that the password policy does not change existing passwords.** After a stronger rule, force a reset for accounts that need one.
- **Writing a trust policy that names the wrong principal.** The error looks like a permissions problem in the caller, but the fix is in the role's trust policy.
- **Using `Allow` with `NotAction` and then reading it as a deny.** Check the effect and the condition together.
- **Keeping the old access key active after the role works.** The key still works until you deactivate and delete it.
- **Expecting a condition to grant access.** A condition only narrows an existing allow.
:::

:::exam-lens Exam focus
- Choose the right identity control for a symptom: password policy for password rules, MFA for a second factor, roles for workloads and CI jobs.
- Distinguish the trust policy (who can assume) from the permissions policy (what the role can do).
- Know that cross-account resource access needs an allow on the resource policy and on the caller's identity policy.
- Read a policy with conditions such as `aws:MultiFactorAuthPresent` and `aws:SourceIp`, and predict whether a request is allowed.
- Remove long-term access keys once a role replaces them.
:::

```oca-lab
{
  "id": "iam-trust-audit",
  "title": "Resolve the role assumption failure",
  "type": "branch",
  "start": "assume",
  "nodes": {
    "assume": {
      "prompt": "The nightly CI run now fails at sts:AssumeRole. The caller policy allows that action, but the role trust policy was edited yesterday. Which check best isolates the failure?",
      "choices": [
        {
          "label": "Expand the role permissions to administrator access and rerun the job.",
          "verdict": "avoid",
          "outcome": "The trust failure can persist despite broader permissions.",
          "explain": "Permissions after assumption do not establish trust. Broadening them adds risk and cannot fix a rejected principal."
        },
        {
          "label": "Compare the exact CI runner role ARN with the principal in the target role trust policy, then inspect the denial event.",
          "verdict": "best",
          "outcome": "The review isolates who can assume the role.",
          "explain": "The caller already has an identity allow. A principal mismatch in trust directly explains why assumption fails. The denial event confirms which principal actually called STS.",
          "next": "scope"
        }
      ]
    },
    "scope": {
      "prompt": "The trust principal now matches and the job assumes the role. Its reconciliation task needs only read access to two ledger tables. What evidence should close the change?",
      "choices": [
        {
          "label": "Run the scheduled task with the role, verify both expected reads and a denied write, then deactivate the old key after a clean cycle.",
          "verdict": "best",
          "outcome": "The task runs within scope and the old credential can be retired.",
          "explain": "This confirms both useful access and the boundary, while a complete job cycle checks operational continuity before credential retirement."
        },
        {
          "label": "Leave the contractor key active for fallback and mark the role migration complete after a successful AssumeRole call.",
          "verdict": "avoid",
          "outcome": "The old access path remains active.",
          "explain": "A successful session does not prove the task works, and an active key remains an alternate long-term credential. Validate the real job and retire the key."
        }
      ]
    }
  }
}
```

:::predict The CI runner policy allows sts:AssumeRole and the role permissions include the required read actions, but the job receives AccessDenied on AssumeRole. What should you inspect first?
Inspect the target role trust policy and verify that it names the actual CI runner principal. The caller policy authorizes the attempt, while the trust policy decides whether that principal may assume the role. After correcting trust, confirm the role session can perform only the expected reconciliation reads, then retire the old key after a clean cycle.
:::

## Summary

- The account password policy sets length, character types, expiration and reuse rules for IAM users. The default minimum length is 8 characters.
- MFA options include passkeys and security keys, virtual authenticator applications and hardware TOTP tokens. Phishing-resistant options are recommended.
- A role issues temporary credentials. Its trust policy controls who can assume it, and its permissions policy controls what it can do.
- Resource policies grant access on the resource itself, and cross-account access needs both sides to allow the call.
- Conditions narrow when an allow or deny applies. They do not grant access.
