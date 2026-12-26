---
id: vaultadv-l-002
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1a
lang: en
title: Configure KV versions and safe secret changes
summary: Configure a KV mount for its recovery needs and distinguish soft deletion, permanent destruction, and metadata
  removal.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/secrets/kv
  title: KV secrets engine (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Any update will overwrite the original value and not recoverable
  - check-and-set operations
- url: https://developer.hashicorp.com/vault/docs/secrets/kv/kv-v2
  title: Key/Value v2 plugin (HashiCorp)
  checked: '2026-12-13'
  expect:
  - uses soft deletes to make data inaccessible
  - permanently deleted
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
A medical scheduling company uses Vault KV v2 for integration credentials. During an overnight change, an engineer writes a new endpoint key with an incomplete value, and a batch job begins failing. The on-call administrator needs to restore the prior value quickly, then reduce the chance of an accidental overwrite without making retention unlimited or granting broad delete privileges.
:::

## What you need to know

### KV v1 and KV v2 have different recovery properties

KV is a generic key-value secrets engine. KV v1 stores the most recently written value for each key. A subsequent write replaces the original value, and that earlier value is not recoverable from KV v1. Its smaller metadata footprint and simpler behavior can suit cases where version history is unnecessary. The tradeoff must be explicit because an operator cannot rely on KV v1 to undo a bad write.

KV v2 stores a configurable number of versions for each key. The documentation gives ten as the default. Older version data and metadata can be retrieved while retained and while policy permits access. KV v2 also supports check-and-set (CAS), where a write can be conditioned on the version expected by the caller. CAS helps prevent two writers from silently overwriting one another or a stale automation process from replacing a newer value. It is not a full transaction across several keys and does not replace review of the proposed value.

Version history is useful for recovery, incident analysis, and controlled rollout. It also means old secret material may remain available to principals with suitable access. A retention count should reflect recovery needs and security requirements. Reducing a configured history count is not the same as a cryptographic guarantee that a previously stored value never existed. Follow the documented destruction workflow when removal is required, and consider backup systems and audit records as separate stores with their own retention controls.

### Understand the deletion vocabulary

KV v2 distinguishes deleting a version from destroying its underlying data. A soft delete makes the selected version inaccessible through ordinary reads while keeping data available for undelete. A destroy operation permanently removes the underlying version data. Deleting metadata removes the key's version history and associated metadata. These actions have different recovery outcomes, so choose based on an approved request and verify the exact key and version before running a destructive operation.

The CLI provides commands for these operations, including `vault kv delete`, `vault kv undelete`, `vault kv destroy`, and `vault kv metadata delete`. Their arguments and policy paths differ by operation. In particular, access to data does not automatically imply access to metadata or destructive operations. Policy authors should consult the KV v2 API path documentation and give the smallest necessary capabilities to each role.

| Operation | Data availability after operation | Recovery implication | Typical control |
|---|---|---|---|
| KV v1 write | Latest value replaces previous | Previous value cannot be recovered from KV history | Restrict write access and keep approved external rotation record |
| KV v2 soft delete | Selected version is hidden from normal read | Authorized operator can undelete it | Separate delete and restore permissions |
| KV v2 destroy | Selected version data is purged | That version cannot be restored from KV | Require reviewed change and confirm key/version |
| KV v2 metadata delete | Key metadata and versions are removed | History for the key is removed | Treat as a high impact cleanup action |

### Retention and concurrency are separate controls

Version retention limits how much history KV v2 keeps for a key. CAS protects a write from proceeding when the current version is not what the caller expected. Neither setting determines who can read or mutate the secret. ACL policies remain necessary. Applications should not receive administrative capabilities simply because they need to update a value. A deployment process can use a narrow write policy, while a security administrator retains separately controlled access for recovery or destruction.

An operational runbook should specify the mount path, key path, expected update cadence, retention requirement, and recovery owner. It should include the version number from the failed write and a safe readback step. Avoid placing secret values in incident tickets. Capture only the path, version metadata, change identifier, and verification result needed for the audit trail.

## How it works in practice

The on-call operator confirms that the value is stored under the `kv` mount using KV v2 and identifies the affected key. They inspect version metadata rather than copying the secret into a ticket. In a controlled terminal, the operator reads the prior version using the documented KV CLI version option, confirms its creation metadata, and restores the correct value through an approved write. The team then verifies the application health check and records the recovery without exposing the credential itself.

An example version-aware read is:

```sh
vault kv get -mount=kv -version=6 scheduling/partner
```

This requests version 6 for the key. It assumes that the mount is `kv`, the key is `scheduling/partner`, and version 6 remains available. The operator should not infer those values from an example. Check the key's metadata and incident timeline first. If the desired version was soft-deleted, an authorized operator can undelete that version using the KV v2 CLI. If it was destroyed or its metadata was removed, KV itself cannot restore it; use an approved external recovery source if one exists.

For a write that should only happen if version 8 is still current, an API client can use the KV v2 `options.cas` field. The CLI also offers check-and-set support. The exact invocation should be tested against the deployed Vault version and automation wrapper. The key principle is to submit the version the writer observed. If another writer has advanced the key, Vault rejects the stale write, prompting the caller to reread and resolve the conflict instead of silently clobbering an update.

A safe change runbook has separate steps: read current metadata, review the intended value through a secret-safe channel, submit a CAS-protected write, confirm the new version, and run a consumer health check. A rollback is another deliberate write or an undelete operation, not a casual mutation of a hidden version. This keeps the resulting timeline comprehensible and lets an auditor distinguish an incorrect write from its recovery.

To test the design outside production, create a disposable KV v2 mount and a non-sensitive test key. Write two values, inspect version metadata, read the first version, soft delete a test version, and restore it. Then test a deliberately stale CAS value and confirm the write fails. Exercise destruction only on disposable data. This verifies the actual policy and CLI behavior without risking a credential relied on by a service.

When a data owner asks for removal, clarify whether the request means hiding one current version, destroying selected versions, or deleting all key metadata. Confirm the request's scope and retention obligations. A soft delete is reversible and may not meet a requirement to purge data. Conversely, destroying all versions when the request only concerns an exposed current value can remove useful incident evidence and complicate recovery. Make the action auditable and verify it using metadata and the relevant API response.

```oca-lab
{
  "id": "vault-advanced-l-002-kv-recovery",
  "type": "branch",
  "title": "Resolve a KV v2 rollback request",
  "prompt": "Use the supplied version and service evidence to choose a safe recovery action.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "The team/api mount is KV v2. Version 8 is current and the service rejects its rotated password. Version metadata shows version 7 is still present. What is the first action?",
      "choices": [
        {
          "label": "Inspect version 7, confirm with the service owner that it is intended, then restore it through a controlled write.",
          "next": "verify",
          "verdict": "best",
          "outcome": "History is retained and a known value can be restored",
          "explain": "The prior version remains available. Confirming ownership prevents restoring stale or unrelated data, and a controlled write preserves version history."
        },
        {
          "label": "Permanently destroy version 7 immediately because the current value failed.",
          "verdict": "avoid",
          "outcome": "The available recovery value is removed",
          "explain": "Failure of version 8 does not establish that version 7 is wrong. Permanent destruction is unnecessary and removes a recovery option."
        }
      ]
    },
    "verify": {
      "prompt": "The owner confirms version 7 is correct. Metadata shows no later concurrent update. What should the operator do next?",
      "choices": [
        {
          "label": "Delete all metadata for the key and ask the application to retry.",
          "verdict": "avoid",
          "outcome": "History and recovery context are discarded",
          "explain": "Metadata deletion is broader than restoring the confirmed value and does not make the right credential current."
        },
        {
          "label": "Restore the confirmed value using the supported KV v2 operation, then test the service and record the resulting version without exposing the secret.",
          "verdict": "best",
          "outcome": "The service is checked against the selected value",
          "explain": "The evidence supports restoring version 7. A controlled write makes it current while preserving the audit trail; testing confirms the consumer recovered."
        }
      ]
    }
  }
}
```

## Worked case review

During a release, an operator updates `team/api` with a rotated database password. The deployment then reports authentication failures, and the application team asks for the old value back. The evidence shows that the mount is KV v2, the operator wrote a new version, and the older version remains available. A second ticket asks to remove a value from normal reads while retaining a recovery path. These are different operations. The first is a rollback decision: inspect version metadata and the relevant prior value, confirm it belongs to the intended service, then restore through a controlled write so the current version reflects the approved credential. The second is a soft deletion decision, which should not be confused with permanent destruction. The operator should capture the affected path and version in the ticket, limit who can inspect the value, and coordinate the restoration or rotation with the service owner. Metadata deletion has a broader effect on the key’s version history and needs explicit approval. Check-and-set can help prevent an update from silently overwriting a value changed by another operator; it does not prove that the proposed value is correct. The safe resolution is to compare the expected version with current metadata, ensure no concurrent update occurred, then perform the narrow operation and test the consumer. Avoid pasting the secret into the ticket or diagnostic transcript.

:::predict A KV v2 write created a new version and the service rejects it. The prior version is still present. Which recovery action preserves history while making the approved prior value current?

Inspect the version history, confirm the prior value is the intended credential, and restore it through a new controlled write. That keeps the history and makes the selected value current; permanent destruction is unnecessary.
:::

:::warning Common pitfalls
- **Calling soft delete permanent.** Soft-deleted data can be undeleted. Use the documented destroy operation for permanent removal of selected version data.
- **Assuming KV v1 has an undo history.** A write overwrites the old value. Select KV v2 when retained versions are part of the recovery design.
- **Treating a history count as access control.** Restrict read, update, delete, undelete, destroy, and metadata operations through policy.
- **Writing without checking the current version.** Use CAS when concurrent or stale writers could overwrite a newer value.
- **Removing metadata to clear one bad value.** Determine whether the request requires deletion of the entire key history before using metadata deletion.
:::

:::exam-lens Exam focus
- Explain the recovery difference between KV v1 and KV v2.
- Distinguish soft deletion, undelete, destroy, and metadata deletion.
- Identify when CAS is useful for protecting updates from stale writers.
- Select retention and policy controls that meet operational recovery requirements.
:::

## Summary

- KV v1 replaces the previous value, while KV v2 can retain a configured history.
- KV v2 CAS can reject a write based on an unexpected current version.
- Soft delete hides a version reversibly; destroy permanently removes version data.
- Metadata deletion removes the key's history and should be treated as a broader operation.
- Test recovery and policy behavior with disposable data before relying on a runbook.
