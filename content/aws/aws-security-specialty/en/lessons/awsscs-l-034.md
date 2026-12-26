---
id: awsscs-l-034
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.3
lang: en
title: Protecting cryptographic keys and secret values with KMS
summary: Apply envelope encryption, key policy controls, and auditable access to secrets
  and cryptographic material.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/security-encryption.html
  title: Secret encryption and decryption in AWS Secrets Manager
  checked: '2026-12-13'
  expect:
  - Secrets Manager re-encrypts
  - Secrets Manager re-encrypts
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/manage_update-encryption-key.html
  title: Change the encryption key for a Secrets Manager secret
  checked: '2026-12-13'
  expect:
  - access the secret from another account
  - access the secret from another account
- url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
  title: Key policies in AWS KMS
  checked: '2026-12-13'
  expect:
  - Key policies are the primary way to control access to KMS keys.
  - Key policies are the primary way to control access to KMS keys.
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
A healthcare analytics team stores API tokens and database credentials in Secrets Manager. The security architect receives a requirement to use a customer managed KMS key for a subset of secrets, audit key usage, and preserve access during a controlled key migration. The team must understand what KMS encrypts, which metadata remains visible, and how key authorization can block an otherwise valid secret read.
:::

## What you need to know

### Envelope encryption protects a value

Secrets Manager encrypts secret values at rest with envelope encryption. KMS does not directly encrypt the entire secret value. Secrets Manager asks KMS to generate a data key, uses the plaintext data key to encrypt the secret value, then removes the plaintext key from memory as soon as possible. The encrypted data key is stored with secret metadata. To return plaintext to an authorized caller, Secrets Manager asks KMS to decrypt that data key and then uses it to decrypt the secret value.

This design separates bulk data encryption from key protection. KMS controls access to the data key, while Secrets Manager handles the secret version and value lifecycle. A caller that cannot satisfy the applicable KMS authorization cannot obtain a decryptable data key through the service. This does not make the secret value harmless after retrieval. The application must still protect the plaintext in memory, logs, traces, and responses.

Secrets Manager supports symmetric KMS keys for secret encryption. A secret can use the AWS managed key `aws/secretsmanager` or a customer managed key. The AWS managed key is suitable for many cases. A customer managed key is useful when the team needs a key policy it controls, key-specific auditability, or access patterns such as cross-account sharing. Choosing a customer managed key adds policy and lifecycle responsibilities. A key that is disabled, pending deletion, or inaccessible can interrupt retrieval.

### Metadata is not the secret value

The encrypted secret value is protected by the data key. Several attributes remain visible, including the secret name and description, rotation configuration, tags, and the KMS key ARN. Avoid putting a password, token fragment, customer identifier, or sensitive project name in these fields. Encryption at rest does not conceal metadata used for discovery and administration.

Apply the same care to secret ARNs and names in policies, logs, deployments, and support requests. Keep descriptions useful for ownership without encoding confidential details. Review tags because their audience may be broader than the secret value audience.

### KMS authorization has its own policy layer

Every KMS key has a key policy. The key policy is central to controlling use of that key. IAM policies may also grant permissions, but their effect depends on the key policy and the broader policy evaluation context. Grants can delegate selected cryptographic operations. For a secret encrypted with a customer managed key, check both the caller's Secrets Manager access and its KMS authorization. Do not respond to an access denial by adding `kms:*` or broad secret access before determining which policy layer rejected the request.

A key policy should preserve safe key administration while limiting cryptographic use. Separate key administrators from application principals where the operational model permits it. An application normally needs to use a key through the integrated service path, not administer key policy, schedule deletion, or change aliases. Apply conditions that constrain use to the expected service and encryption context only when supported by the integration and verified in current documentation. Incorrect conditions can deny legitimate service calls.

AWS CloudTrail can record KMS API activity, including requests made by Secrets Manager on a caller's behalf. These records help correlate a secret read with key usage. Monitor both service-level secret access and relevant KMS events. Correlate them with caller, secret ARN, time, and request context without logging the value.

### Key changes require a transition plan

Changing a secret's KMS key is not just editing a label. Secrets Manager re-encrypts the current, pending, and previous versions with the new key when it can decrypt the existing material. It retains existing versions under the previous key as well. If the operation cannot decrypt using the old key, versions may not be re-encrypted. Keep the old key usable until the migration is verified and any retained versions or recovery paths have been considered.

If the goal is for the current secret version to be decryptable only under the new key, AWS documents creating a new secret version with the new key. This has a lifecycle consequence: consumers must successfully retrieve the intended current version, and rollback needs an explicit plan. Before changing keys, verify permissions for both keys, inspect key state, stage the policy, and test retrieval using the actual workload identity. Do not schedule deletion of the old key as a routine cleanup step until retention, replication, and recovery requirements have been reviewed.

### Compare key choices

| Choice | Control and operational use | Main consideration |
|---|---|---|
| AWS managed `aws/secretsmanager` key | AWS manages the key policy and lifecycle for the service integration | Limited customer control over the key policy |
| Customer managed KMS key | Customer controls key policy and can define key-specific administration and audit patterns | Misconfiguration or key state can block secret decryption |
| Directly embedding an encrypted blob in application config | Application owns ciphertext handling and key integration | Duplicates lifecycle and access-control work already provided by managed services |

## How it works in practice

The analytics team first inventories which secrets need a customer managed key and why. It assigns a key administrator group and identifies the application roles that need specific secret values. For each application role, the team validates the Secrets Manager read permission and the KMS key use path. It keeps key administration separate from routine retrieval. A staging secret exercises the complete flow before production migration.

The service interaction can be represented as follows:

```text
Application role
  -> Secrets Manager GetSecretValue for one secret
  -> Secrets Manager asks KMS to decrypt the encrypted data key
  -> Secrets Manager decrypts the secret value and returns it
  -> Application uses value without logging or returning it
```

During migration, the team grants the service and intended workload the required access to the new customer managed key. It changes the secret's encryption key through the supported Secrets Manager workflow, then retrieves the secret as the application role. It checks current and previous version behavior relevant to its rollback plan. Operators inspect CloudTrail for the expected KMS and Secrets Manager events, but they do not copy plaintext into the change ticket. If retrieval fails, they check the secret's associated key, key state, key policy, identity policy, and any organization-level deny before changing permissions.

For cross-account access, the owner coordinates a resource policy on the secret and a customer managed key policy that permits the intended external principal and service use. The recipient account also needs appropriate identity permissions. The team tests with the specific role in the other account. It does not assume that sharing the secret ARN alone grants access, and it does not use the AWS managed key when the required cross-account key policy cannot be configured for that use case.

The change record captures key identifiers, policy review, version transition, test results, and rollback owner, but no secret value. Keep the previous key available according to retention and recovery needs. Deletion or disabling can make encrypted data unavailable.

:::predict The healthcare team must migrate selected secrets to a customer managed KMS key while preserving service availability. What should be validated before switching?
Confirm the destination key policy and Secrets Manager role access, then test retrieval and rotation for representative secrets before moving production references.
:::

```oca-lab
{
  "id": "awsscs-034-secret-key-branch",
  "type": "branch",
  "title": "Move secrets to a managed key",
  "start": "access",
  "nodes": {
    "access": {
      "prompt": "Selected Secrets Manager values must move to a customer managed KMS key. What should the team check before changing production references?",
      "choices": [
        {
          "label": "Test destination key policy and secret retrieval for the workload role.",
          "verdict": "best",
          "outcome": "The application has a verified authorized retrieval path.",
          "explain": "Secret access depends on both service permissions and key authorization.",
          "next": "cutover"
        },
        {
          "label": "Change the key setting and assume existing role access carries over.",
          "verdict": "avoid",
          "outcome": "Production retrieval may fail after the change.",
          "explain": "The new key has its own authorization requirements."
        }
      ]
    },
    "cutover": {
      "prompt": "The pilot retrieves its secret successfully. What is the next safe validation before broad rollout?",
      "choices": [
        {
          "label": "Test the rotation workflow and confirm the application reads the rotated value.",
          "verdict": "best",
          "outcome": "The team validates both retrieval and credential lifecycle.",
          "explain": "A successful initial read does not prove rotation behavior."
        },
        {
          "label": "Disable the old key immediately for every secret.",
          "verdict": "avoid",
          "outcome": "Unmigrated dependencies may lose access.",
          "explain": "Keep the documented rollback path until migration evidence is complete."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Saying KMS directly encrypts the whole Secrets Manager value.** KMS protects the data key; Secrets Manager uses that data key for envelope encryption.
- **Assuming the encrypted value hides all details.** Names, descriptions, tags, rotation settings, and key identifiers can remain visible.
- **Checking only the IAM identity policy.** KMS key policy and organization controls can also prevent the operation.
- **Removing the old key immediately after reassociation.** Existing versions, rollback, and retained material may still depend on it.
- **Giving an application key administration rights.** Separate routine cryptographic use from policy and lifecycle administration.
- **Treating a CloudTrail event as proof of safe handling.** Audit access, then independently prevent plaintext from entering application logs or outputs.
:::

:::exam-lens Exam focus
- Explain how envelope encryption uses KMS and a data key for a Secrets Manager value.
- Distinguish encrypted secret values from visible secret metadata.
- Trace authorization across Secrets Manager permissions and KMS key policy controls.
- Select a customer managed key when policy control or supported cross-account access is required.
- Plan a key change around versions, access tests, rollback, and the old key's lifecycle.
:::

## Summary

- Secrets Manager uses KMS to protect a data key and encrypts the secret value with envelope encryption.
- Secret names and other metadata are not encrypted as secret values.
- Customer managed keys offer policy control and require careful administration.
- Secret retrieval can fail even when the caller can invoke Secrets Manager if KMS access is missing.
- Keep old keys available until version access, rollback, and retention needs are resolved.
