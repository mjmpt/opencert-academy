---
id: vaultadv-l-014
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1g
lang: en
title: Run and troubleshoot the regeneration ceremony
summary: Execute, monitor, and close a quorum based root token regeneration operation.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/commands/operator/generate-root
  title: operator generate-root command (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Use the -generate-otp flag to generate a usable value
  - Enter an unseal key to progress root token generation
- url: https://developer.hashicorp.com/vault/docs/concepts/tokens
  title: Tokens (HashiCorp)
  checked: '2026-12-13'
  expect:
  - policies control what the token holder is allowed to do
  - Tokens are opaque values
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
A national laboratory's Vault service is undergoing a scheduled recovery exercise. The primary root token is held offline, and the exercise requires generating a replacement using a PGP key controlled by the security duty officer. A submission stalls after two custodians participate, so the operator must determine whether the operation is waiting, misdirected, or unsafe to continue.
:::

## What you need to know

### Treat regeneration as a privileged workflow

The root token grants broad authority, so regenerating it is a high impact administrative activity. The command combines a quorum of share holders to generate a new token. This is different from logging in with an ordinary authentication method and different from recovering a lost token from a backup. It is an active operation that must be authorized, monitored, and closed out.

Before starting, match the target address and namespace context to the approved change. A common operational failure is reaching a test cluster with a production procedure or the reverse. The command's flags do not replace endpoint verification. Use the team's established Vault address configuration, check the server identity, and have a second operator independently confirm the target. Avoid printing environment variables that may reveal credentials while debugging connectivity.

### Understand the operation state

The initial command starts the regeneration operation. Vault returns an operation identifier, commonly shown as a nonce, and progress information. Subsequent share submissions advance that operation. The operator should compare the displayed progress against the expected threshold from the cluster's key ceremony record. A stalled count can mean a share was not accepted, the wrong server is targeted, the submitted share is invalid for that cluster, or the operation context is stale. It is not a reason to collect more shares from unauthorized people.

If a terminal disconnects, reconnect to the same Vault cluster and inspect the operation status using the command's supported status behavior. Resume only after matching the pending operation and nonce to the approved change. If a new operation is required, the change lead should explain why and confirm the old operation was canceled or is no longer active. This reduces confusion when separate operators see different prompts.

### Output protection and custody

The generation command can protect its result with an OTP or PGP public key. An OTP flow requires careful separation of the OTP from the encoded returned value. A PGP flow means the designated private key holder can decrypt the result. Select the recipient and protection before custodians submit shares, because the operation's output handling is part of the ceremony design.

The result may appear in terminal output. Shell history, terminal recording, session capture, command transcripts, support bundles, and copied logs can all create additional copies. The operational owner should decide in advance which recordings are allowed and where protected evidence will live. Capture only the minimum metadata needed to prove that the ceremony occurred. Never put shares or the resulting root token into a general incident ticket.

### Compare recovery choices

| Situation | Safe next action | Why it fits |
|---|---|---|
| Progress is below threshold and custodians are available | Continue the same verified operation | The existing operation is still awaiting quorum |
| Terminal was lost after some accepted shares | Reconnect and inspect status first | Avoid creating overlapping ceremonies |
| PGP recipient cannot decrypt the output | Stop and assess key selection and operation state | Do not distribute plaintext as an improvised workaround |
| A share holder reports a mismatch | Verify cluster, share custody, and key ceremony record | Repeated guesses can expose material without resolving the cause |
| Root token was generated successfully | Perform approved task, then revoke token | Temporary broad authority should not become standing access |

This table describes decision logic, not a substitute for the command reference or local incident procedure. In particular, do not restart an operation solely because the terminal output is inconvenient.

## How it works in practice

The lab's change lead confirms the production endpoint with the operator and a second reviewer. The private key holder confirms access to the matching private key without disclosing it. The team records which custodians will participate and verifies that the set can meet the configured threshold. It decides who will receive the encrypted output and how decryption will happen on a managed endpoint.

The operator initializes with the PGP public key file:

```sh
vault operator generate-root -init -pgp-key=/secure/keys/duty-officer.asc
```

The command returns a nonce and progress count. The operator writes the nonce into the restricted change record and compares it with the terminal before each subsequent submission. Each holder provides a share only through the controlled prompt. If the command accepts a submission, the progress count advances. The operator does not ask a holder to send the share in advance or paste it into a chat for troubleshooting.

Suppose progress stops at two submissions, but the ceremony requires more. First inspect the displayed target and operation status. Confirm the operator did not switch `VAULT_ADDR`, change namespace, or open a second terminal connected to another cluster. Ask the next authorized custodian to verify their own key share custody and the cluster's documented share set. Do not have the operator copy a share to test whether it parses. If the share is rejected, capture the non-sensitive error and operation metadata, then investigate using the version-matched command reference.

Once the threshold is reached, the CLI returns the encrypted token output. The operator transfers that ciphertext to the designated duty officer through the approved channel. The officer decrypts locally with the matching private key and places the plaintext into a protected session only for the approved task. The team verifies the resulting administrative action independently. The officer then revokes the generated root token after the task, unless the incident procedure requires a different, documented disposition.

If the output cannot be decrypted, do not send the private key to the operator or paste plaintext into the change ticket. Confirm that the public key used at initialization corresponds to the private key available to the officer. Check whether the file was a PGP public key and whether it was supplied from the expected protected location. Escalate through the security change owner if the correct key cannot be established. Preserve the operation state and avoid generating another token until the authorized team decides how to proceed.

Close the exercise with a short review. Confirm the intended Vault endpoint, the nonce, threshold completion, recipient, time, successful test action, token revocation, and absence of temporary token files. Review audit records through the organization's normal process. Record any deviation and assign remediation to a named owner. The exercise is successful only when staff can explain both the mechanics and the custody controls.

```oca-lab
{
  "id": "vaultadv-l-14-case-branch",
  "type": "branch",
  "title": "Check the authorized recipient before recovery",
  "prompt": "Review all evidence in each node before choosing. Each decision has one best response and one response to avoid.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "A root token regeneration is approved. The ticket names an authorized recipient, but the PGP public key fingerprint in the request differs from the recipient’s recorded fingerprint. What should the operator do?",
      "choices": [
        {
          "label": "Use the submitted key because the request is approved and the ceremony is time sensitive.",
          "verdict": "avoid",
          "outcome": "An unverified key could send the result to the wrong recipient.",
          "explain": "Approval does not resolve a recipient key mismatch. The encrypted result could be unusable or delivered under the wrong custody assumption."
        },
        {
          "label": "Stop before starting and reconcile the fingerprint with the authorized recipient through the established process.",
          "verdict": "best",
          "outcome": "The recipient mismatch is resolved before the ceremony.",
          "explain": "Confirming the key identity is a prerequisite to safe output handling.",
          "next": "resolution"
        }
      ]
    },
    "resolution": {
      "prompt": "The ceremony completes, but the recipient cannot decrypt the encrypted result. The operator has the ceremony status and the original key fingerprint record. What is the best next step?",
      "choices": [
        {
          "label": "Preserve the status and investigate the public and private key match with the token custodian before deciding on any further ceremony.",
          "verdict": "best",
          "outcome": "Custodians can investigate delivery without disclosing the result.",
          "explain": "Decryption failure is a delivery issue to diagnose. Repeating the ceremony immediately risks unnecessary privileged changes."
        },
        {
          "label": "Publish the result unencrypted in the restricted incident channel so work can continue.",
          "verdict": "avoid",
          "outcome": "The incident channel would contain an unprotected credential.",
          "explain": "A restricted channel is still not the approved method for exposing root token material."
        }
      ]
    }
  },
  "trademark": "Illustrative Vault operations exercise. HashiCorp and Vault are trademarks of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::predict A regeneration ceremony has collected the required unseal key contributions, but the final output cannot be decrypted with the provided PGP private key. The operator can still see the ceremony status. What is the correct next diagnosis?
Treat the ceremony and output-delivery problem as separate evidence. Confirm that the public key used to encrypt the result corresponds to the authorized recipient's available private key, and inspect the documented regeneration output and status before deciding whether to continue or restart. Do not repeat the ceremony merely because decryption failed, and do not expose an unencrypted result to make delivery easier. Preserve the status and involve the designated token custodian.
:::

:::warning Common pitfalls
- **Treating a stalled count as a reason to restart.** Inspect the pending operation and nonce before any new initialization.
- **Accepting shares from whoever is available.** Compare every participant with the approved custodian list.
- **Debugging by changing endpoints casually.** Verify the target independently and keep the operation context consistent.
- **Dealing with PGP failure by sending private key material.** Validate the key pair and recipient path without sharing the private key.
- **Leaving the generated token active after an exercise.** Revoke it after the authorized task and verify cleanup.
- **Keeping complete terminal transcripts as evidence.** Retain only the necessary non-secret metadata in restricted storage.
:::

:::exam-lens Exam focus
- Read operation progress against the expected key share threshold.
- Diagnose a stalled ceremony by checking endpoint, operation identity, and share custody.
- Select a protected output mechanism based on recipient custody.
- Handle interruption by inspecting status before continuing or restarting.
- Include token revocation and evidence cleanup in the operational closeout.
:::

## Summary

- Regeneration is a controlled quorum operation with a specific target and operation state.
- A nonce and progress count help operators track the active ceremony.
- Endpoint and custodian checks should precede repeated share submissions.
- Encrypted output should reach only its designated recipient.
- Verify remediation, revoke the temporary root token, and remove temporary copies.
