---
id: vaultadv-l-016
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1h
lang: en
title: Rotating Vault encryption keys and validating the key ring
summary: Use Vault's online key rotation to protect new writes while retaining the historical keys required to read
  existing data.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/commands/operator/rotate
  title: operator rotate command (HashiCorp)
  checked: '2026-12-13'
  expect:
  - rotates the underlying encryption key
  - new key encrypts new data
  - older keys in the ring decrypt older data
- url: https://developer.hashicorp.com/vault/docs/concepts/seal
  title: Seal and unseal (HashiCorp)
  checked: '2026-12-13'
  expect:
  - encryption key in the keyring
  - root key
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
A healthcare software operator reviews a Vault cluster after a cryptographic control audit. The auditor asks how the team advances the storage encryption key and whether existing records remain readable. The operator must choose the correct Vault operation, confirm the cluster-wide effect, and preserve evidence that the new key became current.
:::

## What you need to know

### Key layers in Vault

Vault uses multiple key layers. Data is encrypted with an encryption key in the key ring. The root key protects that key ring. The seal mechanism protects access to the root key. This separation matters during maintenance: rotating the encryption key changes the active key used for new storage writes, while rekeying changes the unseal or recovery shares used to authorize access or operations.

The `vault operator rotate` command rotates the underlying encryption key. The new key is installed in the key ring and encrypts new data. Older keys remain available in the ring so Vault can decrypt data written with earlier key versions. Rotation therefore changes the active key version without requiring an immediate rewrite of every stored record. It does not erase historical ciphertext or make old keys disposable.

This behavior avoids a large synchronous data rewrite, but it also means key rotation is not equivalent to cryptographic erasure. If the requirement is to eliminate old encrypted material, first understand the storage lifecycle and backup retention. Deleting or rewriting historical key material without a documented supported process can make existing data unreadable. Keep backup and recovery plans aligned with the key history they need.

### Scope, availability, and automatic controls

Rotation is online and does not cause downtime. In an HA cluster it runs per cluster rather than per server because servers share storage. An operator should therefore not run a separate rotation on each node. A single authorized operation advances the shared cluster state; the active and standby nodes read the common storage state according to the cluster architecture.

Vault automatically rotates the encryption key before it reaches 2^32 encryption operations, according to the command reference. The rotation configuration can also include a time interval or maximum operation count. Before changing automatic controls, inspect the current configuration and compare it with the organization’s change policy. Avoid assuming that a time interval is the only trigger or that manual rotation disables automatic behavior.

| Operation or control | What changes | Operational meaning |
|---|---|---|
| `operator rotate` | Current encryption key in the key ring | New writes use the newly installed key |
| `operator rekey` | Unseal or recovery share set | Changes quorum materials and potentially threshold |
| Automatic operation limit | Rotation trigger based on usage | Bounds operations performed with a key |
| Automatic interval | Rotation trigger based on elapsed time | Adds a scheduled rotation condition |

Do not treat the command’s successful response as a complete audit. Record the change request, operator identity, timestamp, output showing the key term, and relevant cluster identity. Avoid collecting secret material in that evidence. Then confirm Vault remains healthy and that clients continue their normal read/write path. A controlled canary read of known non-sensitive test data may provide an additional operational check where policy permits.

### Planning the change

Rotation usually has low availability impact, but an operational plan still protects against mistakes. Confirm the target address and namespace context before issuing a privileged command. Confirm that the operator token has the required capability and that the request is approved. In replicated or multi-cluster designs, map which cluster receives the command and how replication handles its state; do not infer cross-cluster behavior from the phrase “per cluster.”

Review the current rotation policy first. `vault read sys/rotate/config` displays the configured automatic rotation policy. A write to that endpoint changes policy and should be treated as a separate configuration change from a one-time manual rotation. A time interval such as `2160h` is only an example of a configuration value, not a universal recommendation. Select thresholds based on risk, workload, and the organization’s cryptographic standards.

## How it works in practice

The healthcare operator has an approved window and confirms the CLI points to the production cluster. The operator first captures the policy state without exposing secret values:

```sh
vault read sys/rotate/config
vault operator key-status
```

The team reviews the output and change plan. When approved, one authorized operator runs the cluster-level rotation. The command prints the new key term and installation time. These fields are operational evidence, not the encryption key itself.

```sh
vault operator rotate
vault operator key-status
```

The operator compares the post-change key term with the recorded prior term and confirms Vault reports a healthy state. The team then verifies its ordinary application workflow with a test secret in a designated non-production path or a policy-approved canary. The objective is to confirm service behavior, not to inspect or export internal key material. If the key term did not advance or the command returned an error, stop and investigate before repeating it. A retry should follow status review so the change record accurately describes what occurred.

If policy requires an operation-count cap, an administrator can configure the documented endpoint. The following illustrates syntax only. A real value must come from the approved cryptographic policy and workload analysis.

```sh
vault write sys/rotate/config max_operations=123456789
vault read sys/rotate/config
```

For interval-based control, use the same endpoint with a duration accepted by Vault, then read the configuration back. A policy change should receive its own review because it affects future automatic behavior. The team should monitor rotation events and operational logs through its established telemetry pipeline, and alert on unexpected command failures or unexpected key-term changes.

After the operation, the on-call handoff includes the cluster name, timestamp, prior and current key terms, command result, health check, and canary outcome. It excludes tokens, key shares, and raw sensitive data. The auditor can then distinguish a barrier key rotation from a share rekey and from a storage migration. The operator also documents that older key-ring entries remain required for historical ciphertext, so retention owners do not attempt to remove them during routine cleanup.

If the cluster is unavailable or unsealed status is in doubt, pause. Check status and the documented seal procedure. A seal or recovery problem concerns access to the root key and is not repaired by running an encryption-key rotation. Likewise, replacing compromised operator shares may require a rekey procedure even if encryption rotation was already completed. Choose an operation based on which key layer and custody control is affected.

:::predict After an encryption key rotation, a dashboard shows a new active key version while older stored data remains readable. Does that observation prove that all older keys can now be deleted?
No. The new version is used for new encryption, while older key versions remain necessary to decrypt data encrypted under them. A new active version and successful reads show that rotation progressed, not that historical ciphertext has been re-encrypted or that old key versions are disposable. Follow the documented key lifecycle and retention behavior, verify representative reads, and keep the key ring intact unless a supported lifecycle operation establishes that removal is safe.
:::

:::warning Common pitfalls
- **Calling rekey when the encryption key must advance.** Use `operator rotate` for the key ring’s active encryption key.
- **Expecting rotation to rewrite all stored data.** Older entries remain to decrypt older ciphertext.
- **Running rotation separately on each HA node.** Rotation is cluster-scoped because the nodes share storage.
- **Deleting old key versions as cleanup.** Historical ciphertext may still depend on them.
- **Changing automatic policy during an unrelated rotation.** Review policy updates as a separate approved change.
- **Repeating a command without checking status.** Inspect the key term and command result before retrying.
:::

:::exam-lens Exam focus
- Trace the relationship between the key ring, root key, and seal mechanism.
- Distinguish encryption-key rotation from share rekeying.
- Recognize that new writes use the new key while historical keys remain available for decryption.
- Apply the cluster-level scope of rotation in an HA deployment.
- Interpret automatic rotation controls as policy settings that need deliberate values.
:::

## Summary

- `operator rotate` installs a new encryption key in the key ring.
- New data uses the latest key, while older keys remain available for old data.
- Rotation is online and runs per cluster in an HA deployment.
- Rekeying changes unseal or recovery shares, not the key used for storage encryption.
- Capture key-term evidence, validate service health, and preserve the historical key ring.
