---
id: vaultadv-l-012
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1f
lang: en
title: Run the initialization and verify readiness
summary: Execute a controlled first start, distinguish initialization from unsealing, and verify the cluster
  without retaining credentials.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/commands/operator/init
  title: operator init command
  checked: '2026-12-13'
  expect:
  - command initializes a Vault server
  - Encrypt the initial root token using a pgp key
- url: https://developer.hashicorp.com/vault/docs/commands/operator/unseal
  title: operator unseal command
  checked: '2026-12-13'
  expect:
  - portion of the root key to unseal a Vault server
- url: https://developer.hashicorp.com/vault/docs/concepts/seal
  title: Seal and unseal
  checked: '2026-12-13'
  expect:
  - Vault uses the unseal key to decrypt the root key.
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
A security operations team has approved a new single-node Vault deployment for a regulated application. The operator completed the preflight review, and the service is confirmed to use Shamir sealing. A separate custodian team holds the unseal shares. The operator must initialize the backend, bring Vault into service, and provide evidence that the first-start process succeeded without exposing credentials in the change record.

This lesson focuses on the sequence after the preparation decision. Initialization, unsealing, and readiness are separate states. A service can be initialized but sealed. It can be unsealed but still fail readiness checks or lack the intended authentication configuration. Treat each transition as a gate, and record its result before moving to the next step.
:::

## What you need to know

### Track the lifecycle states

A new Vault backend begins uninitialized. The `operator init` command prepares the storage and creates the initial cryptographic material. Once initialized with Shamir sealing, Vault remains sealed until enough key shares have been submitted to meet the configured threshold. Unsealing makes encrypted data available to Vault processes. It does not configure policies, authentication methods, or application secrets.

Use the status command to distinguish these conditions. A status report can show whether the server is initialized and sealed, its seal type, and other operational information. The status command is a diagnostic step; it does not initialize or unseal the server. If the status contradicts the change plan, stop and investigate rather than continuing with a remembered endpoint or repeated init command.

The unseal operation accepts a portion of the key material. Under Shamir, each valid share contributes to the threshold. The operator must not expect one share to be sufficient unless the configured threshold is one. Custodians should enter their shares through the approved terminal or process, without transmitting them to the operator in chat. When the threshold is met, Vault can decrypt its data and become active.

With auto-unseal, the operational sequence differs. Vault relies on a configured external key management service to release or use the seal key. A restart may require that service and its credentials to be reachable. Recovery keys are provided for recovery tasks, not as ordinary substitutes for external seal availability. Confirm the configured seal type before following an unseal runbook.

### Treat initialization output as credentials

The initialization response includes key material and an initial root token. Avoid capturing the response in terminal transcripts, screen recordings, command output collectors, or job artifacts. A shell redirection does not make the destination safe. Before execution, determine what the workstation, remote session, and monitoring agents record. Use an approved secure workflow for distribution and storage.

The root token grants broad administrative authority. Use it only for the defined bootstrap tasks. Establish the intended administrative authentication method and policies, test them using a separate session, and follow the approved procedure for revoking the initial token. Do not retain it in a runbook or ordinary operator vault just because it may be convenient during a later incident. Emergency root-token generation and initial root-token handling are different processes with their own controls.

Unseal shares also require careful custody. Distribute them to their designated custodians, and test that the agreed number of custodians can participate in a recovery without collecting all shares with one person. Do not ask custodians to enter shares into a form or ticket that stores request data. The audit trail should state that each required share was accepted, not reproduce the share value.

### Verify behavior, not just command success

After the threshold is satisfied, check status again and verify the expected seal state. For a single node, this confirms that the local Vault process is unsealed. For a cluster, readiness includes verifying the leader and all expected peers. Use the storage-specific join and health procedures. A healthy local process is not proof that the full cluster is correctly formed.

Review logs for relevant errors, but apply the organization’s secret-handling rules. Operational logs should not contain unseal shares or root tokens, yet access to logs remains controlled. If any secret appears in a captured transcript or log, treat it as a credential exposure: contain access, determine the audience, and rotate or revoke the affected credential according to the response plan.

Check TLS and the intended API address from the same client context that administrators will use. A local status result against one address cannot validate a load balancer, DNS name, or certificate chain used by clients. Keep the validation narrow and explicit: target cluster, certificate identity, seal state, storage health, expected peers, and intended access method.

## How it works in practice

The operator confirms the approved change, endpoint, and backend status with a witness. The terminal is not recording sensitive output, or it is configured through an approved protected process. Custodians are available through separate channels. The operator runs the init command once against the confirmed node. The operator does not paste the response into the ticket. Each custodian receives their assigned share, while the initial root token remains restricted to bootstrap handling.

The operator then checks status. If it reports initialized and sealed, the operator coordinates the required number of custodians to submit shares. A representative command sequence for status and interactive unsealing is:

```shell
vault status
vault operator unseal
```

The unseal command prompts for a share. Repeat the controlled interaction until the threshold is met. Do not place a share in command-line arguments. Afterward, query status again and verify that the server reports unsealed. If the state is still sealed, compare the entered-share count with the configured threshold, confirm the shares belong to this initialization, and inspect the documented failure response. Do not generate a new initialization to compensate for a mistyped share.

Once unsealed, the operator verifies the expected storage health and cluster identity, configures the approved administrative auth method and policies, and proves access with a non-root session. The operator revokes the initial root token when the bootstrap plan calls for it. The witness verifies the outcome. The change ticket records that the server initialized, the seal state changed as expected, the health checks passed, and the bootstrap credential was handled per policy. No actual credential values enter the record.

If the procedure fails, stop at the current stage. Preserve backend data, record non-secret error details, and escalate through the Vault recovery procedure. Deleting storage or running init again can make recovery harder. A useful incident note identifies command, timestamp, target, status, and sanitized error, while excluding keys and tokens.

## Comparison

| State or action | Meaning | Next verification |
| --- | --- | --- |
| Uninitialized | Backend has not been prepared for Vault | Confirm correct target, then follow init authorization |
| Initialized and sealed | Backend is prepared, data remains inaccessible until seal is satisfied | Verify seal type and follow the matching unseal procedure |
| Unsealed | Vault can access its encrypted data | Check storage, peers, TLS, and administrative access |
| Ready for operations | Health and access design meet the deployment criteria | Record sanitized evidence and hand over to service owners |

:::predict During a planned initialization, the command returns an initial root token and unseal key shares, but the runbook records only the command exit status. What evidence must the operator verify and protect before declaring the cluster ready?
Verify the returned initialization material was handled according to the approved custody plan, confirm the required unseal progress and cluster readiness, and confirm the initial root token was stored or encrypted as planned rather than copied into an ordinary ticket. A successful command alone does not establish that the key holders can unseal the server or that the sensitive output is safely controlled. Record nonsecret completion evidence and have the designated custodians confirm their parts.
:::

:::warning Common pitfalls
Do not infer that a successful init means the service is ready. Initialization creates the starting state; unsealing and service checks remain. Do not run init on every HA node. Shared storage uses one initialization followed by the appropriate peer workflow. Do not put an unseal share in the command line, because process inspection and history can expose it. Interactive entry is safer when it is paired with protected terminal handling.

A status check against the wrong address can mislead the operator. Always verify endpoint identity and TLS before interpreting state. Also avoid treating the root token as a recovery key. The credentials have separate purposes, and loss or exposure requires the response appropriate to the credential type.
:::

:::exam-lens Exam focus
Read the scenario for the lifecycle state and seal mechanism. If the backend is already initialized, the next action is not another initialization. For Shamir sealing, provide enough shares to meet the threshold through the controlled unseal workflow. For auto-unseal, validate the external seal dependency. After unsealing, verify health and access configuration before handing the service to users.
:::

## Summary

- Initialization, unsealing, and operational readiness are separate milestones.
- Status checks confirm state but do not change it.
- Keep shares and the initial root token out of command history and records.
- Use the procedure that matches Shamir or auto-unseal configuration.
- Verify endpoint identity, seal state, storage, peers, and administrative access.
- Preserve data and escalate when a stage fails; do not reinitialize as a shortcut.
