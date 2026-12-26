---
id: vaultadv-l-006
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1c
lang: en
title: Operate auto-unseal through failures and key changes
summary: Diagnose auto-unseal dependencies, preserve recovery material, and plan seal migrations without confusing
  recovery shares with the external seal key.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/seal
  title: Seal and unseal concepts (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Recovery keys cannot decrypt the root key
  - You should make sure to create a backup before you start the seal migration process
- url: https://developer.hashicorp.com/vault/docs/configuration/seal/awskms
  title: AWS KMS seal configuration (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Vault needs the following permissions on the KMS key
  - Old keys must not be disabled or deleted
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
A regional software company has three Vault nodes using AWS KMS auto-unseal. During a key administration change, a security engineer disables the KMS key while rotating an unrelated cloud role. One standby restarts and remains sealed, while the active node still serves traffic. The incident lead must restore startup capability, protect the data, and prevent a repeat without treating recovery shares as a substitute for KMS.
:::

## What you need to know

### A successful active node can hide a broken dependency

Auto-unseal changes the startup procedure. On startup, Vault contacts its trusted seal service to decrypt the stored root key. If that service is unavailable or the Vault identity lacks access, the node cannot complete unsealing. An already unsealed active node may continue serving until it is sealed or restarted, so existing traffic can make a broken dependency appear harmless. The risk becomes visible during failover, host replacement, or a planned restart.

Monitor seal status for every node, not only the cluster’s active endpoint. Check the KMS key state, identity, authorization events, network route, and Vault logs. A failure may arise from the wrong region, a changed alias, key policy, an expired or unavailable credential, endpoint routing, or the key being disabled. Find the specific failed dependency before changing Vault configuration. Changing the key identifier during an outage can make diagnosis harder and can create a second failure mode.

### Recovery shares have a separate role

Auto-unseal initialization returns recovery keys rather than Shamir unseal keys. Recovery keys can satisfy the quorum for operations that require privileged authorization. They cannot decrypt the Vault root key. In particular, they do not let an operator bring a node online when its configured KMS mechanism is unavailable.

Protect recovery shares as sensitive administrative material. Store them according to the organization’s split-custody process, and verify that the required holders and procedure are still available. A recovery exercise should validate the approved operation in a non-production environment without exposing shares in shell history or tickets.

### Key continuity and rotation

The external key is part of the cryptographic path to the Vault data. For AWS KMS, Vault documentation requires permissions including encrypt, decrypt, and describe-key actions. The selected key may be identified directly or through an alias, but the alias must resolve to the intended retained key. AWS KMS rotation changes key material under a key resource; old backing key material remains relevant for decrypting ciphertext already protected by it. Do not disable or delete the KMS key just because a newer key is selected for future encryption.

Key rotation is not the same as seal migration. Rotation within the provider key’s lifecycle may preserve the same logical KMS key and its decrypt ability. Seal migration changes which seal mechanism protects Vault’s root key. It has a separate procedure, operational impact, and rollback planning. Follow the documentation for the exact Vault release and seal types. HashiCorp notes that traditional seal migration requires downtime, a backup, and availability of both old and new seals during migration. Enterprise seal high availability has a distinct capability for supported auto-seal migrations, but it does not support migration from Shamir seals. Do not assume one migration procedure applies to every version or edition.

| Event | What Vault needs | Operator response |
|---|---|---|
| Temporary KMS network failure | Reachability to the configured seal service | Restore the route and validate node startup |
| KMS authorization failure | Effective permission on the selected key | Correct identity or key policy, then test a node |
| Recovery shares unavailable | Quorum material for privileged operations | Restore custody access; do not change the seal key |
| KMS key disabled or deleted | Original key capability for decrypt | Engage key owners; do not expect recovery shares or backups to replace it |
| Planned seal migration | Old and new mechanisms and a valid procedure | Back up, schedule impact, migrate all nodes, verify before retirement |

### Backups do not decrypt data

Backups protect against storage loss and provide a recovery point. They do not remove encryption dependencies. If the seal key is permanently deleted, a restored snapshot may remain unreadable because Vault still needs the mechanism that decrypts the root key. Therefore, a backup plan and a seal-key continuity plan are linked controls. Protect the KMS key with deletion safeguards, monitored administrative events, clear owners, and a change review that checks every Vault cluster using it.

Document which seal key protects each cluster, its policy owner, and the recovery contact path without publishing secret values. A regional restore plan must account for whether the target can access the original key or needs a separately configured seal supported by the deployment.

## How it works in practice

The incident lead starts by checking Vault’s local status on the affected node and comparing it with the healthy active node. The team confirms the configured seal type and key identifier from the approved configuration repository. It then verifies the cloud key state, the identity attached to the restarted instance, and the permissions effective for that identity. For AWS KMS, the required permission set includes encrypt, decrypt, and describe-key. The team validates the configured region and endpoint route instead of granting broad administrator access.

Once the key is enabled and access restored, the operator follows the standard startup and health procedure for that deployment. They observe the node’s seal status and confirm it joins the cluster. They do not submit recovery shares as an unseal action. The cloud administrator corrects a narrowly scoped policy if authorization failed. The Vault team then tests a separate standby restart during a controlled window, confirming that the fix works on another machine and is not tied to cached credentials on the first host.

A planned key change follows a separate sequence. The team first inventories every cluster and node that references the key. It checks which versions of Vault are in use, what the provider means by rotation, and which ciphertext depends on retained key material. If the change is a normal rotation supported under the same key resource, the team follows the KMS lifecycle and verifies decryption after the operation. It does not disable older key material or replace the seal stanza without confirming the documented semantics.

If the desired change is from one seal mechanism to another, the team treats it as a migration. It creates and verifies a Vault backup, rehearses the sequence in a non-production cluster, confirms both mechanisms are accessible, and schedules the documented service impact. After following the release-specific migration procedure, operators verify each node and its seal status before removing old access or retiring old key material. HashiCorp documents that the traditional migration process requires downtime. Enterprise seal HA may permit certain auto-seal transitions without downtime, but operators must verify its support boundaries rather than generalizing it to Shamir migration.

After the incident or migration, the service owner updates dependency monitoring. Alerts should fire when a seal key is disabled, when policy changes affect Vault’s role, and when a node stays sealed past the expected startup window. Runbooks should identify the key owners and distinguish a KMS service issue from unavailable recovery shares. Repeat recovery exercises after changes to credentials, routes, key policies, Vault versions, or cloud accounts.

## Worked case review

A maintenance window includes an external key rotation and a Vault seal migration. During preflight, one operator says recovery shares are sufficient to decrypt the root key if the external service is unavailable. Another asks whether a backup exists. The first claim confuses recovery keys with the external seal key. Review the current seal type, migration plan, supported sequence, backup status, and access to required recovery material before touching production. HashiCorp’s seal concepts distinguish recovery keys from material that decrypts the root key. Therefore recovery shares do not remove the need for the external seal dependency during this scenario. Confirm key access with the external service owner and validate the backup through the approved recovery process. If either precondition is missing, postpone the migration and resolve it. During execution, follow the documented migration process, preserve the ability to identify which seal configuration is active, and monitor startup and unseal status. Do not combine an unrelated key rotation with the migration unless the approved plan explicitly covers both. Afterward, verify service health and document the new dependency, recovery roles, and rollback decision points.

:::predict The external seal service is unavailable during preflight. Can the team rely on recovery shares to decrypt the root key and proceed with migration?

No. Recovery keys do not decrypt the root key. Verify external seal access and a backup before migration; postpone the change while the required external dependency is unavailable.
:::

:::warning Common pitfalls
- **Relying on traffic as a health check.** An active node can mask a standby that cannot auto-unseal. Test node restarts and monitor each member.
- **Trying recovery shares against a KMS outage.** Shares authorize selected quorum operations; they cannot decrypt the root key.
- **Disabling the old key after rotation.** Existing encrypted data can still need that key material for decryption.
- **Treating a backup as a cryptographic escape hatch.** A snapshot does not recreate a deleted KMS key or unwrap the root key.
- **Combining key rotation with seal migration.** These have different semantics and procedures; separate the change plans.
- **Using a generic administrator role to fix access.** Restore the minimum documented permission and verify the Vault identity and key policy.
:::

:::exam-lens Exam focus
- Diagnose auto-unseal failures by checking key availability, identity, permission, region, and connectivity.
- Explain why recovery keys and backups cannot replace the configured external seal mechanism.
- Distinguish provider key rotation from changing Vault’s seal backend.
- Plan a seal migration with a backup, both mechanisms available, and a procedure matched to version and edition.
:::

## Summary

- Auto-unseal depends on an external cryptographic service during node startup.
- Test standby restarts because a working active node may hide a broken dependency.
- Recovery keys authorize selected operations but cannot decrypt the root key.
- Preserve old key material and protect the seal key from accidental disablement or deletion.
- Treat a seal migration as a planned change with backups and version-specific steps.
