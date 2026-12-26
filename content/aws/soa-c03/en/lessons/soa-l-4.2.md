---
id: soa-l-4.2
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-4.2]
lang: en
title: "Encrypting data at rest with AWS KMS and classifying data"
summary: "Classify data first, then choose the KMS key type, rotation setting and key policy that match the data, with the documented key behaviour."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html
    title: "AWS KMS keys"
    checked: 2026-12-08
    expect: ["Customer managed keys", "AWS owned keys", "Automatic rotation"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
    title: "Key policies in AWS KMS"
    checked: 2026-12-08
    expect: ["key policy", "default key policy"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
A data team stores customer invoices in an S3 bucket and a reporting database. An audit finds that the invoices and the database snapshots are encrypted, but nobody can say which key protects them, who may use it, or whether the key rotates. The auditor also asks how the team decided which data needs stronger protection. Your change window is Saturday morning. You must document the classification, choose the right key for each class, and set the key policy so that only the reporting role can decrypt.

This lesson starts with classification, because the classification decides the key choice. Then it covers AWS KMS key types, automatic rotation, and key policies. The exam tests whether you can match a data class to a key type and explain who controls the key.
:::

## What you need to know

### Classify before you encrypt

A data classification scheme sorts data by sensitivity and by the harm that follows a leak. A common scheme has four levels, such as public, internal, confidential, and restricted. Each level sets a minimum control. For example, restricted data might need a customer managed key, a key policy that names the few roles allowed to use it, and automatic rotation. Public data might only need the default encryption that the service applies.

Classification is a business decision with technical follow-up. The security team writes the levels and the rules. The engineering team tags resources and applies the controls. Tags such as `data-class=restricted` help you find resources that need review, and they let an AWS Config rule or a report check the tag against the control. The scheme is general practice, not an AWS requirement, but the exam expects you to link the class to the control.

### AWS KMS key types

The current KMS documentation describes three kinds of KMS keys. A customer managed key is created and managed in your account. You control its key policy, its rotation setting, its enablement, and its deletion schedule. An AWS managed key is created by an AWS service in your account and managed by that service. You can see its metadata, but you cannot change its key policy. An AWS owned key is owned by an AWS service and is not in your account. You cannot view or manage it.

Automatic rotation is available for customer managed keys and is optional. The concepts page lists automatic rotation as a feature of customer managed keys. Pricing differs by type. Customer managed keys carry a monthly fee, and you pay per use. Choose a customer managed key when you need to control the policy, audit the key use in CloudTrail, or revoke access by changing the policy.

### Key policies

A key policy is a resource policy for a KMS key. It is the primary way to control access to a KMS key. Every KMS key has a default key policy. The default policy enables IAM policies, so account administrators can grant use through IAM. If you replace the default policy with a narrow one, IAM policies that allow the key have no effect unless the key policy also allows them. Keep that rule in mind: a customer may write an allow in an IAM role and still get access denied because the key policy does not enable IAM for the account.

A key policy can deny a permission. An IAM policy cannot override a deny in the key policy. This lets you block decrypt for everyone except the reporting role, even when an administrator's IAM policy allows it.

### Encryption at rest in general

Most AWS services that store data offer encryption at rest with KMS. The service asks KMS for the data key and stores the encrypted data. The caller needs permission to use the KMS key for that service path. For a service that uses a customer managed key, the caller needs both the service permission and the KMS permission. A failure shows as an access denied error that names KMS, which points to the key policy or the grant.

### Comparison of key types

| Key type | Created and managed by | Key policy you control | Automatic rotation | Typical use |
|---|---|---|---|---|
| Customer managed key | You | Yes | Optional | Restricted data, custom access, audit |
| AWS managed key | An AWS service in your account | No | Managed by the service | Default protection for a service |
| AWS owned key | An AWS service | No | Not visible to you | Protection with no key work |

## How it works in practice

First, write the classification into a tag and a decision table, so the team can apply it the same way. Restricted invoices get a customer managed key. Internal reports can use the AWS managed key of the service.

Create the customer managed key with a description and enable automatic rotation. The commands below use the AWS CLI v2.

```bash
aws kms create-key \
  --description "Invoices restricted data, owned by finance platform" \
  --tags TagKey=data-class,TagValue=restricted

aws kms enable-key-rotation --key-id 1234abcd-12ab-34cd-56ef-1234567890ab
aws kms get-key-rotation-status --key-id 1234abcd-12ab-34cd-56ef-1234567890ab
```

The key ID is a placeholder. The rotation status command returns `true` when rotation is enabled. Check this in the audit evidence, not only at creation time.

Next, write the key policy. The statement below keeps account administration through IAM, which is the default behavior, and grants use only to the reporting role. A separate statement gives the finance administrators key management without the decrypt action.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "EnableIamPoliciesForAccount",
      "Effect": "Allow",
      "Principal": { "AWS": "arn:aws:iam::111122223333:root" },
      "Action": "kms:*",
      "Resource": "*"
    },
    {
      "Sid": "AllowReportingRoleToDecrypt",
      "Effect": "Allow",
      "Principal": { "AWS": "arn:aws:iam::111122223333:role/invoice-reporting" },
      "Action": ["kms:Decrypt", "kms:DescribeKey"],
      "Resource": "*"
    }
  ]
}
```

Apply the policy with `aws kms put-key-policy --key-id ... --policy-name default --policy file://invoice-key-policy.json`. The policy name must be `default`. Then test the reporting role with a decrypt call on a small test object. If the call fails with an access denied error that names KMS, read the key policy first, then the role's IAM policy.

Finally, record the result. The audit evidence is the key ID, the classification tag, the rotation status, and the key policy version. Keep the key ID in the internal runbook, not in a public document.

:::warning Common pitfalls
- **Encrypting everything with one key.** One key for public and restricted data makes it hard to limit use. Use a key per class where the policy differs.
- **Writing an IAM allow and expecting it to work with a narrow key policy.** A key policy that does not enable IAM policies blocks IAM allows. Add the account statement.
- **Assuming an AWS managed key is customizable.** You cannot change its key policy. Use a customer managed key when you need control.
- **Forgetting rotation on customer managed keys.** Enable automatic rotation and check the status. Do not rely on memory.
- **Deleting a key that still protects data.** A key deletion makes the data unreadable. Use the pending deletion window and check dependent resources first.
- **Treating classification as a document.** Without tags or controls, nobody can check whether the scheme is applied.
:::

:::exam-lens Exam focus
- Match a data classification to a key type: customer managed for strict control, AWS managed or AWS owned for default protection.
- Explain the default key policy and why IAM allows need the key policy to enable IAM.
- Know that automatic rotation is an option for customer managed keys and how to check its status.
- Use a key policy deny or a narrow allow to limit decrypt to a specific role.
- Troubleshoot an access denied error on an encrypted resource by checking the key policy and the caller's permissions.
:::

:::predict The reporting role can read an invoice object, but decrypt fails. The object metadata identifies a customer managed KMS key, and the role policy allows kms:Decrypt. What should you verify before changing the role policy?
Check the KMS key policy and the exact key ARN used by the object. IAM permission alone may not provide the required authorization when the key policy does not enable that access path. Confirm the role is the intended principal, the key is enabled and usable in the relevant Region, and the application references the correct key before making a narrowly scoped policy change.
:::

## Summary

- Classify data first. The class decides the level of control, including the key type.
- A customer managed key gives you control of its key policy and an optional automatic rotation setting.
- AWS managed keys are created and managed by a service. AWS owned keys are managed by AWS and are not visible in your account.
- Every KMS key has a key policy. The default key policy enables IAM policies for the account.
- Test the key policy with the real caller, then keep the rotation status and the key policy as audit evidence.
