---
id: vaultadv-l-013
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1g
lang: en
title: Plan a root token regeneration safely
summary: Prepare a quorum based root token regeneration with controlled output handling.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/commands/operator/generate-root
  title: operator generate-root command (HashiCorp)
  checked: '2026-12-13'
  expect:
  - generates a new root token
  - resulting token is encrypted with this public key
- url: https://developer.hashicorp.com/vault/docs/concepts/tokens
  title: Tokens (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Tokens are the core method for authentication within Vault
  - only auth method that cannot be disabled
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
A regional utility's Vault administrators discover that the only retained root token was exposed in an old automation log. The cluster remains healthy, and the unseal key shares are held by separate custodians. The incident lead must obtain a replacement credential without creating another plaintext copy in the incident record or handing broad access to the whole team.
:::

## What you need to know

### Root tokens and their role

Vault tokens carry policies that determine what their holder can do. A root token is exceptional: it has built-in root policy capabilities and is not an ordinary day-to-day credential. HashiCorp describes it as the initial authentication method for Vault and the one auth method that cannot be disabled. That description explains why administrators should keep it out of routine applications. Most operations belong to narrowly scoped tokens issued through configured authentication methods and policies.

Regeneration creates a new root token through a controlled ceremony involving a quorum of key holders. It does not retrieve the old token or make the old secret safe again. Once the new token is created, the incident team should assess and revoke or otherwise neutralize the exposed credential according to the response plan, verify the new token works for its intended administrative task, then destroy temporary copies. Token handling and the incident response are separate work items: completing the CLI ceremony alone does not close the exposure.

### Two ways to protect the result

The command supports an OTP or a PGP public key to protect the resulting token. An OTP can be generated with `-generate-otp`; Vault combines the returned token with that one-time value, and an authorized operator later decodes the final value. This is useful when the operator can keep the OTP in a separate secure channel. It is not encryption by itself, so the OTP and encoded result must not be stored together.

A PGP key lets Vault encrypt the resulting token to a public key. The corresponding private key holder can decrypt it. This supports a handoff where the person collecting quorum shares does not need to see the plaintext token. The public key can be supplied as a file, or as a Keybase username according to the command reference. Confirm key ownership, fingerprint, and recipient access before starting. Choosing PGP does not eliminate the need to protect the encrypted output or the private key.

### Progress and quorum

A regeneration operation is a multi-step operation. An operator initializes it, then key holders submit their shares until the configured threshold is reached. The command displays progress. Custodians should enter shares through a controlled terminal prompt or standard input, not paste them into shell history, chat, a ticket, or a command transcript. A share is sensitive even though it is not itself the final root token.

The threshold is a property of the initialized key shares. Do not assume that a fixed number of people is correct for every cluster. Follow the cluster's recorded recovery or unseal key ceremony and confirm that the participating holders meet its threshold. If the operation is interrupted, inspect its state and follow the documented continuation or cancellation procedure. Do not silently restart and ask custodians to submit shares to an unverified operation.

### Choose the ceremony method

| Method | What Vault returns | Operational requirement | Main handling risk |
|---|---|---|---|
| OTP | A value combined with the OTP | Store OTP separately and decode in a controlled session | Combining OTP and output defeats separation |
| PGP public key | Encrypted token output | Verify recipient public key and private key custody | Wrong or unavailable key can make output unusable |
| No protection flag | Plain token output | Avoid for routine production regeneration | Output may enter terminal capture or logs |

These methods protect the returned secret differently. Neither substitutes for deciding who is authorized to participate, where command output is captured, and how the credential will be removed after use.

## How it works in practice

The utility team first opens an incident change record that names the cluster, the reason for regeneration, the allowed custodians, the operator, and the output recipient. A second administrator verifies the Vault address and TLS endpoint using the normal production procedure. The team schedules a short window and disables terminal recording for the controlled session if its approved controls permit that. It does not copy unseal shares into the change record.

For an OTP based ceremony, the operator generates the protection value in the controlled session and transfers it to the designated recipient over a separate approved channel. The exact command sequence is:

```sh
vault operator generate-root -generate-otp
vault operator generate-root -init -otp="$OTP_VALUE"
```

The sample uses a shell variable only to make the separation visible. In a real process, do not place a sensitive OTP directly in shell history or a shared terminal transcript. Use the organization's approved secret input mechanism. The first command generates an OTP suitable for the final token. The second initializes regeneration. The operator records the returned nonce and progress metadata in the restricted incident record, but not the OTP or any share value.

Each authorized key holder joins the session or otherwise uses the approved secure procedure. A holder submits a share when prompted. The command can read from standard input with `-` as the key argument, or prompt when a TTY is available. The team confirms the progress count after each submission. When quorum is reached, the process returns a protected result. The recipient combines it with the OTP through the documented decode step in an isolated terminal, then stores the token temporarily in the approved secret manager or shell session. Avoid redirecting command output to a broadly readable file.

The operation can also use a PGP public key instead of an OTP. The operator verifies the recipient key outside the ceremony, initializes with the public key file, and gives the encrypted result to the corresponding private key holder. That person decrypts it on a managed endpoint. The same quorum and audit controls apply. The private key holder should not forward plaintext token output through a ticket or email.

After obtaining the token, the incident lead performs only the authorized remediation, such as revoking the exposed token where the response procedure permits. The lead confirms the planned administrative action succeeded and checks that routine workloads still authenticate with their own policies. The new root token is revoked when the emergency use is complete. If an operation does not complete, the team checks its current status before continuing. It does not treat an interrupted terminal as proof that no operation exists.

A clean closeout records the Vault endpoint, operation identifier or nonce, custodians who participated, threshold completion, recipient identity, time window, remediation performed, and confirmation that temporary copies were removed. The record should not contain the root token, OTP, key shares, or private key material. A separate reviewer checks the audit trail and validates that normal operator access remains through least-privilege tokens.

:::predict A root token regeneration request is approved, but the ticket names no recipient for the resulting token and no public key for encrypting the output. Should the operator begin the ceremony?
No. The operator should resolve the delivery and custody gaps first, including identifying the authorized recipient and arranging the documented encryption method. Root token regeneration creates a new highly privileged token, so a valid approval does not by itself define safe handling of the result. Confirm the scope, participants, completion record, and recovery plan before starting. Do not place generated token material in the ticket or a shared terminal transcript.
:::

:::warning Common pitfalls
- **Using root for ordinary administration.** Create task-specific policies and tokens for routine work.
- **Saving the OTP beside its encoded output.** Send them over separate approved channels and combine only in the controlled session.
- **Pasting key shares into a shell command.** Submit them at the prompt or through an approved protected input path.
- **Choosing a PGP key by display name alone.** Verify its fingerprint and intended recipient before initialization.
- **Assuming the new token fixes an exposure by itself.** Follow the incident plan to neutralize the old credential and remove copies.
- **Restarting after a disconnect without checking status.** Inspect the operation and follow the documented continuation path.
:::

:::exam-lens Exam focus
- Identify the quorum based workflow used to regenerate a root token.
- Choose OTP or PGP protection based on the recipient and key handling design.
- Explain why the OTP and encoded result must remain separated until decoding.
- Distinguish root token use from routine policy scoped authentication.
- Recognize that secure handling includes terminal output, key shares, and cleanup.
:::

## Summary

- Root tokens have broad authority and are unsuitable for everyday application access.
- Regeneration combines key holder submissions until the configured quorum is met.
- OTP protection relies on separating the OTP from the returned encoded value.
- PGP protection encrypts the result for a public key's private key holder.
- Restrict output, record ceremony metadata, complete remediation, and remove temporary credentials.
