---
id: awsscs-l-032
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.2
lang: en
title: Govern KMS keys that protect stored data
summary: Separate key administration from cryptographic use, and preserve access through
  rotation and recovery.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policy-default.html
  title: Default key policy
  checked: '2026-12-13'
  expect:
  - If you don't provide one, AWS KMS creates one for you.
  - key administrators have permissions to manage the KMS key
  - key users to use the KMS key
- url: https://docs.aws.amazon.com/kms/latest/developerguide/iam-policies.html
  title: Using IAM policies with AWS KMS
  checked: '2026-12-13'
  expect:
  - the key policy for the KMS key must give the account permission to use IAM policies
  - IAM groups are not valid principals in a key policy
- url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
  title: Rotate AWS KMS keys
  checked: '2026-12-13'
  expect:
  - enabling automatic key rotation
  - change your applications or aliases to use the new KMS keys
- url: https://docs.aws.amazon.com/kms/latest/developerguide/deleting-keys.html
  title: Delete an AWS KMS key
  checked: '2026-12-13'
  expect:
  - data becomes unrecoverable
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
A finance company is moving S3 exports and database backups to customer managed KMS keys. During review, the security team finds that one engineer can both rewrite key policies and decrypt every dataset. The team needs separate operational duties and a safe lifecycle for keys that protect retained backups.
:::

## What you need to know

### The key policy is the starting point

Every KMS key has a key policy. IAM policies are optional, but they do not automatically grant access to a key. The key policy must either name the principals that can use the key or enable the account to delegate access through IAM policies. If a team adds an IAM allow policy but the key policy does not enable that delegation, the allow may have no effect. An explicit deny can still block access.

A KMS key policy is a resource policy attached to the key. It answers who may administer the key and who may use it. The AWS account principal statement often enables IAM policy delegation and helps keep the key manageable. It does not mean every identity in the account can automatically perform cryptographic operations. The identity still needs an applicable permission grant, and other policy controls can restrict the request.

### Separate administration from use

Key administrators need to manage key state, tags, aliases, and policy. Key users need the cryptographic operations required by their workload. These are different jobs. A person who can change the key policy can grant themselves use permissions, so administration remains a high-impact privilege even when the administrator cannot directly call decrypt under the current policy.

For applications, prefer IAM roles with temporary credentials. A role can represent a service workload or an access path for federated staff. IAM groups are not valid principals in a KMS key policy. Where group membership should determine access, enable IAM policy delegation in the key policy and attach the identity policy to the group. For integrated AWS services, inspect whether the service needs grant permissions to attach persistent resources. A grant is a separate mechanism that can give a service limited key use without editing the key policy for each resource.

### Rotation changes key material, not access design

Automatic rotation creates new cryptographic material for eligible customer managed keys while preserving the logical KMS key. Existing ciphertext remains decryptable because KMS retains prior material for decryption. Rotation does not repair overly broad policy permissions, remove access from old principals, or re-encrypt every data object under a different KMS key. If the requirement is to change the key identity or its ownership boundary, create a new key and update applications or aliases, then use service-specific re-encryption or migration procedures.

Plan rotation with the service that consumes the key. Some services store a key identifier on the resource, while applications may resolve a key through an alias. Confirm which identifier is configured, whether the service supports the rotation mode, and how old backups will be restored. Keep old keys available for as long as retained ciphertext depends on them.

### Deletion is a data-retention decision

Deleting a KMS key is irreversible after the waiting period completes. Data encrypted under the key cannot be decrypted once its key material is gone. Before scheduling deletion, identify every resource, snapshot, backup, export, and archive that may depend on the key. Include copies in other accounts or Regions and records retained for legal or business requirements. Disabling a key is a reversible way to test impact, but it can still interrupt applications and recovery operations.

Use a documented owner and an independent reviewer for deletion requests. A break-glass path should restore access to key administration without giving routine operators broad permanent access. Keep evidence of the dependency search and recovery test with the change request. A key that appears unused in current metrics may still protect a rarely restored backup.

### Compare policy mechanisms

| Mechanism | What it controls | Common use |
|---|---|---|
| Key policy | Access at the KMS key resource | Define administrators, key users, or account delegation |
| IAM policy | Permissions attached to an identity | Assign use permissions to roles or groups when key policy permits delegation |
| Grant | Specific key permissions delegated to a principal | Allow an integrated AWS service to use a key for a resource |
| VPC endpoint policy | Requests made through a particular KMS endpoint | Restrict which principals or keys may be used through that network path |

## How it works in practice

The finance company creates one customer managed key for a production data class. The security platform role administers the key policy and rotation settings. The export workload role receives only the data key and decrypt operations needed for its S3 integration. A separate recovery role can restore backups during an incident. The team does not place named human IAM users in the key policy or give the application policy-update actions.

The reviewer examines the policy in two passes. First, the reviewer confirms that the organization retains a controlled path to manage the key and that IAM delegation is intentional. Second, the reviewer checks each key user against a service or operational task. For an S3 integration, the role needs S3 permissions as well as KMS permission. If the integration uses grants, the grant-related actions are constrained to AWS resource requests. The reviewer confirms that no unrelated workload can use the same key merely because it shares a broad role.

Next, the team tests recovery. A controlled backup is restored in a nonproduction account using the intended recovery role and key access path. The test records the object or snapshot identifier, the role used, and the result. A policy simulation or static review cannot replace a service-level restore because the service may require both its own permissions and a KMS grant.

When planning a new key, the team records rotation expectations and retention dependencies. If rotating the existing key material satisfies policy, it enables the supported rotation setting and checks its status. If the goal is a new key boundary, the team creates a destination key, permits the migration role to use both source and destination keys as needed, and copies or restores data through the service. It updates resource configuration only after the new copy is verified.

Before key deletion, the data owner searches inventory, backup catalogs, and infrastructure configuration for references. The owner checks whether retained backups are expected to remain recoverable. The team can disable the key during a controlled observation period, but only with a tested cancellation path and monitoring. If any production or retained data becomes inaccessible, the owner re-enables the key and resolves the dependency. Scheduling deletion is approved only after the dependency record and restore obligation are closed.

### Review checklist

For each key, record its purpose, owning account, Region, administrator role, user roles, integrated services, rotation setting, recovery procedure, and deletion owner. Review key policy changes like identity privilege changes. Keep key administration and data access in separate roles where the operational model permits it. Recheck permissions after a workload migration, because stale key grants can preserve access longer than intended.

:::predict The finance review finds one engineer can edit a KMS key policy and decrypt every retained backup. What control should the owner prioritize?
Separate policy administration from key use, restrict both permissions to approved roles and datasets, and retain a tested recovery path for backup access.
:::

```oca-lab
{
  "id": "awsscs-032-kms-duty-branch",
  "type": "branch",
  "title": "Separate key duties",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "The finance company finds that one engineer can change the key policy and decrypt all backup sets. What should the access review recommend?",
      "choices": [
        {
          "label": "Split key policy changes from approved backup use.",
          "verdict": "best",
          "outcome": "No single routine role controls both delegation and plaintext access.",
          "explain": "Separate duties and scope key use to the backup role and required key.",
          "next": "rollout"
        },
        {
          "label": "Keep the combined role and record each use in a ticket.",
          "verdict": "avoid",
          "outcome": "The broad access path remains available between reviews.",
          "explain": "A ticket does not reduce standing policy and decryption authority."
        }
      ]
    },
    "rollout": {
      "prompt": "A retained backup must be restored during a scheduled recovery test. What should the owner verify first?",
      "choices": [
        {
          "label": "Grant decrypt to the whole finance team for the test.",
          "verdict": "avoid",
          "outcome": "The test expands access beyond the recovery workload.",
          "explain": "Use the named restore role and remove no boundary by broadening access."
        },
        {
          "label": "Confirm the restore role can use the key and the policy owner can review changes.",
          "verdict": "best",
          "outcome": "Recovery access is tested with accountable key administration.",
          "explain": "The restore workflow needs authorized key use without merging duties."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming an IAM allow is sufficient.** Confirm that the key policy permits IAM delegation or directly names the principal.
- **Treating administrators and users as the same role.** Policy administrators can delegate use, so keep policy changes tightly controlled.
- **Putting an IAM group in the key policy.** Use a valid role principal or IAM delegation with a group-attached policy.
- **Equating rotation with re-encryption to a new key.** Material rotation and migration to a new KMS key solve different requirements.
- **Deleting a key after checking only live resources.** Retained snapshots and backups may still require it for years.
:::

:::exam-lens Exam focus
- Determine whether an access failure comes from the key policy, identity policy, grant, or endpoint policy.
- Distinguish key administration from cryptographic use permissions.
- Select IAM delegation or a role principal when team membership changes frequently.
- Explain why rotation does not remove the need to retain key material for old ciphertext.
- Evaluate key deletion against backup and recovery dependencies.
:::

## Summary

- Every KMS key has a key policy, and IAM permission depends on what that policy allows.
- Key administrators can change access and should be treated as privileged operators.
- Key users need narrow cryptographic permissions and any service-specific grants.
- Rotation of material differs from moving data to a new KMS key.
- Retained ciphertext remains dependent on its key, including backup and archive copies.
- Verify recovery and dependencies before disabling or scheduling deletion of a key.
