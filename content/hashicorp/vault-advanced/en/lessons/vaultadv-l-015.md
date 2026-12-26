---
id: vaultadv-l-015
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1h
lang: en
title: Rekeying Vault without losing control of key shares
summary: Plan a controlled replacement of Shamir unseal shares or auto-unseal recovery keys, preserving quorum and
  custody.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/commands/operator/rekey
  title: operator rekey command (HashiCorp)
  checked: '2026-12-13'
  expect:
  - generates a new set of unseal keys
  - requires the Vault is unsealed
  - quorum of existing unseal keys
- url: https://developer.hashicorp.com/vault/docs/concepts/seal
  title: Seal and unseal (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Shamir's Secret Sharing
  - recovery keys cannot decrypt the root key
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
A regional payment company discovers that two departing administrators still hold Vault unseal shares. Its security lead requires a new custody roster before the next audit. The Vault cluster is healthy, and the operations team must replace the shares without interrupting applications or confusing the change with encryption-key rotation.
:::

## What you need to know

### What rekey changes

Vault protects its key ring with a root key. Under a Shamir seal, Vault divides the unseal key into shares and requires a configured threshold to reconstruct it. Rekeying creates a new set of those shares. It can also change the share count and threshold. The operation does not rewrite the stored secrets and is distinct from rotating the encryption key used for new storage writes.

The operator rekey command requires Vault to be unsealed and a quorum of the existing unseal keys. This prerequisite is a custody control. A departing holder's share alone does not let an operator complete the operation, but the team should assume any exposed share may remain sensitive until the old set is replaced. Plan who will participate, how each new share will be delivered, and where the completion evidence will be recorded before starting.

Rekeying is documented as zero downtime. That does not remove the need for a maintenance procedure. Operators still need to coordinate quorum, avoid accidentally exposing shares in terminals or shell history, and make sure recipients can safely store the new material. A failed or abandoned operation should be checked with the status command. Do not start a second rekey blindly while one is already in progress.

### Shamir seal and auto-unseal distinctions

With a Shamir seal, the key shares are used to unseal each node after startup and to authorize certain quorum operations. With auto-unseal, a configured trusted device or service decrypts the root key during startup. The generated recovery keys authorize operations that would use unseal keys with Shamir. Recovery keys do not decrypt the root key and cannot substitute for an unavailable KMS or HSM seal mechanism.

This changes the target for a rekey. For a Shamir deployment, the default barrier target applies. For auto-unseal, rekey the recovery keys with `-target=recovery`. A mistaken target can leave the team thinking its recovery procedure was updated when the wrong material was rotated. Confirm the active seal mode and document which control plane owns the actual root-key decryption before the change window.

| Situation | Rekey target | Existing quorum material | New material protects or authorizes |
|---|---|---|---|
| Shamir seal | Default barrier target | Unseal key shares | Future unseal and quorum operations |
| Auto-unseal | `-target=recovery` | Recovery key shares | Quorum operations, not root-key decryption |
| Encryption-key rotation | Not a rekey target | Authorized Vault token | New writes use the latest key-ring key |

### Share count, threshold, and delivery

The number of shares determines how many recipients or custody locations can hold portions of the key. The threshold determines how many valid shares are needed to proceed. The threshold must not exceed the share count. A higher threshold can reduce the risk that a small number of custodians can act alone, but it also increases the chance that staff loss or unavailable custodians blocks recovery. Choose values based on the organization’s real staffing and emergency coverage, not a copied example.

The rekey command supports PGP encryption of generated shares. When configured, output is encrypted to the listed recipients and base64-encoded. This limits plaintext exposure during delivery, but the team must verify the public keys and keep private-key custody independent. An optional backup stores encrypted key material in Vault’s core; backup retrieval and deletion are explicit operations. Treat that backup as a separate exposure path and follow the approved retention policy.

## How it works in practice

The payment company confirms it uses Shamir sealing, chooses five custodians with a threshold of three, and tests the recipients’ PGP public keys outside the production change session. The authorized operator checks cluster status, verifies the cluster is unsealed, and opens a change record that names participants and secure delivery channels. The command below illustrates an operation with fictional Keybase recipients. In a real change, use organization-controlled PGP public keys and follow the team’s secure terminal practices.

```sh
vault status
vault operator rekey -init \
  -key-shares=5 \
  -key-threshold=3 \
  -pgp-keys="/secure/keys/op1.asc,/secure/keys/op2.asc,/secure/keys/op3.asc,/secure/keys/op4.asc,/secure/keys/op5.asc" \
  -verify
vault operator rekey -status
```

The initialization response includes a nonce and the progress state. Operators submit existing shares one at a time, keeping each share with its designated custodian. They should not paste a share into a ticket or shared terminal recording. The same nonce is associated with each submission. Vault reports progress as the required quorum is reached and produces the new encrypted shares. The operator distributes each encrypted result only to the matching private-key owner and records acknowledgments without recording the share itself.

```sh
vault operator rekey -nonce="<nonce-from-init>" -
vault operator rekey -nonce="<nonce-from-init>" -
vault operator rekey -nonce="<nonce-from-init>" -
vault operator rekey -status
```

The dash makes the command read the submitted key from standard input rather than treating it as a command-line argument. Use an interactive secure process approved by the organization. Do not put real shares in a script, environment variable, transcript, or this example. Once all required shares are submitted, operators validate that each recipient can decrypt their assigned file in a controlled manner. If verification was enabled, complete the verification process with the required verification shares and nonce according to the command’s reported state.

For auto-unseal, the same change plan uses a recovery target and describes the KMS or HSM dependency separately. The new recovery shares should be distributed and validated while the seal service remains available. The team must retain approved access to the seal mechanism itself. Recovery shares cannot recover Vault if the configured service or key has been permanently deleted.

If the operation must be abandoned, an authorized operator can inspect status and deliberately cancel it. Cancellation resets progress and discards submitted shares or configuration for that attempt. The operator then records why it was canceled and starts over only after confirming the old attempt is no longer active. A rollback is not accomplished by restoring the old shares after a successful rekey. At that point, the new shares are the active set.

:::predict The rekey request is approved and Vault is unsealed, but one existing key-share custodian is unavailable and the configured quorum has not been met. Can the operator substitute a newly appointed custodian's share or lower the threshold during this operation?
No. The new custodian does not possess an existing share, and changing the threshold is not a substitute for meeting the current quorum. Pause the rekey, preserve the current key control, and arrange participation by enough authorized existing custodians to satisfy the configured threshold. Continue only through the documented rekey procedure and verify the resulting share distribution and custody records. This distinguishes an approved goal from the prerequisites that protect control of the cluster.
:::

:::warning Common pitfalls
- **Confusing rekey with encryption-key rotation.** Rekey replaces unseal or recovery shares. `operator rotate` advances the encryption key ring.
- **Using barrier rekey with auto-unseal.** Select the recovery target and verify the cluster’s actual seal mode first.
- **Choosing a threshold without recovery coverage.** Model staff absences and incidents so a quorum remains attainable.
- **Exposing plaintext shares in command history.** Use secure interactive input and PGP recipient encryption where appropriate.
- **Treating recovery shares as a KMS backup.** They authorize some operations but cannot decrypt the root key.
- **Leaving an incomplete operation unnoticed.** Check status, document the nonce and participants securely, and cancel only as an intentional reset.
:::

:::exam-lens Exam focus
- Select the correct rekey target for Shamir sealing versus auto-unseal.
- Explain why existing quorum material is required to begin a rekey.
- Distinguish share count from the threshold needed to reconstruct the key.
- Identify safe handling and verification steps for newly generated shares.
:::

## Summary

- Rekeying replaces key shares and can change their count and threshold.
- The cluster must be unsealed and the current quorum must authorize the operation.
- Auto-unseal uses recovery-key rekeying, while Shamir uses the default barrier target.
- Recovery keys authorize selected operations but do not decrypt the root key.
- Plan custody, secure delivery, verification, status checks, and cancellation before the window.
