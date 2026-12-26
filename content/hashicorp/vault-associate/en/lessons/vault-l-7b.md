---
id: vault-l-7b
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-7b
title: Sealing, unsealing, and startup readiness
summary: Distinguish sealed state, Shamir thresholds, and auto-unseal dependencies
  during restart and recovery.
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/seal
  title: Seal/Unseal | HashiCorp Developer
  checked: '2026-12-12'
  expect:
    - In this state, Vault can access the physical storage, but it cannot decrypt any of the data on it.
- url: https://developer.hashicorp.com/vault/docs/internals/architecture
  title: Vault Architecture | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - When a Vault server is started, it begins in a sealed state
  - before any operation can be performed on Vault, it must be unsealed
origin: ai-draft
lang: en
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
A regional finance team restarts a Vault cluster after planned patching. Two operators each submit an unseal share, but the service remains sealed because the configured threshold has not been reached. The change ticket says “the database is online,” while applications continue to receive sealed errors. The incident lead needs to explain Vault’s startup state and coordinate unsealing without treating shares as routine credentials.
:::

## What you need to know

### Sealed is a cryptographic availability state

A Vault server starts sealed. In that state, Vault cannot decrypt its stored data through the normal API, so most requests that depend on the barrier cannot proceed. The backend may be reachable and contain all expected records, yet the server cannot serve those records until the unseal process makes the required key material available. A healthy storage connection therefore does not prove that Vault is ready for clients.

Unsealing obtains the plaintext root key required to access the protected data encryption key. Once the barrier can operate, Vault can decrypt data as authorized API requests arrive. Sealing reverses availability by removing the active ability to decrypt barrier data. A sealed server remains a Vault process, but it does not provide normal secret access. Treat seal status as a readiness condition and include it in restart runbooks and monitoring.

The seal state differs from a process outage. A stopped service has no responding Vault process. A sealed service responds to some status and unseal operations, but cannot provide ordinary secret operations. A storage outage is another state: the server may be unsealed but unable to read or persist data. Identify which state the health endpoint and operational logs indicate before changing configuration or restarting nodes again.

### Threshold unsealing with Shamir shares

With Shamir sealing, initialization divides key material into shares and sets a threshold. Each accepted share contributes to the unseal operation. The server stays sealed until it has received the required number of valid shares. The threshold is not a count of all shares that must always be entered. For example, a configuration with five shares and a threshold of three can be unsealed by any three of the five valid shares.

Shares are sensitive and should be distributed according to the organization’s key custody procedure. The threshold provides separation of responsibility, but it does not make an exposed share harmless. A person holding a share should not place it in a shell command, ticket, chat message, or shared terminal transcript. Use the approved UI or CLI workflow, verify the target cluster, and ensure the interface is not capturing secret input. Do not copy shares into a script that runs unattended.

Operators can submit shares from different authorized workstations. The cluster records progress toward the threshold for that unseal operation. When the threshold is met, the barrier becomes available. A new restart or seal event means the unseal process must be performed again under the configured seal method. Coordinate the people and access required before a maintenance window, instead of discovering that required custodians are unavailable after the service restarts.

### Auto-unseal changes the key custody dependency

An auto-unseal configuration delegates the unseal operation to an external key management service or supported seal mechanism. This reduces the need for people to enter Shamir shares during routine startup. It does not mean that no key custody exists. Vault must be able to reach and authenticate to the external service, and the external key must remain available under its own policy and recovery controls.

Recovery keys and unseal keys are not interchangeable labels. In an auto-unseal arrangement, recovery keys support certain privileged recovery operations, while the auto-unseal mechanism performs routine unsealing. A Shamir seal uses unseal keys for the threshold unseal process. Read the configured seal method and its documented key semantics before assigning a runbook role. Do not assume that a recovery key can replace a missing cloud KMS permission or that a Shamir share can restore an external key service.

| Event or configuration | What makes data available | Operational dependency |
|---|---|---|
| Shamir seal after startup | The configured threshold of valid shares | Custodians and a protected share-entry procedure |
| Auto-unseal after startup | The configured external seal mechanism | Network path, identity, permissions, and key availability at the external service |
| Seal command or seal event | No normal barrier reads until unsealed again | The seal method’s startup procedure must run again |
| Storage backend outage | Unsealing alone does not restore missing storage access | Backend health and connectivity must also recover |

### Initialization and unsealing are different operations

Initialization creates the initial Vault state and establishes the seal arrangement. It is not a repair command for a cluster that already contains production data. Running initialization against the wrong endpoint can create a separate empty Vault or put operators at risk of mishandling key material. Unsealing acts on an initialized server after startup. Before running either operation, confirm the endpoint, cluster identity, and current status using the organization’s runbook.

In a multi-node high availability deployment, do not infer each node’s state from a single server’s dashboard. The storage and seal configuration determine how nodes join and become available. An integrated storage cluster must also satisfy its quorum requirements for normal operation. Resolve storage membership or quorum failures separately from a missing unseal threshold. An operator who keeps entering shares when the cluster has lost quorum may waste time and expose key material without fixing the actual fault.

## How it works in practice

For a planned restart of a Shamir-sealed test cluster, use a controlled sequence. First, confirm that the endpoint identifies the intended test environment and inspect its seal status. Second, check that the server process and configured storage backend are reachable. Third, ask the assigned custodians to submit separate shares through the approved interactive workflow. After each entry, inspect the reported progress without copying any key value into evidence. Stop when the threshold is reached and verify that the server reports unsealed. Finally, run a least-privilege read of a harmless test path and confirm that the application’s health check recovers.

A CLI operator can inspect status and submit a share interactively:

```shell
vault status
vault operator unseal
```

The second command prompts for a share. Avoid putting the share after the command as a literal argument because command histories, process inspection, or captured terminal output may expose it. The status command is a diagnostic step, not evidence that the whole application has recovered. Also verify the backend, cluster health, and a representative authorized client request.

For an auto-unseal deployment, the same status check is useful, but recovery work starts with the external seal dependency. Verify that the Vault identity can reach the key service and has the required permission. Check that the key is enabled and available in the correct account, region, or project according to the provider’s documented model. Then inspect Vault logs for the specific failure and confirm that the service transitions to unsealed after the dependency recovers. Do not switch to Shamir assumptions unless the deployment was configured for Shamir sealing.

### Distinguish readiness from data durability

Unsealed status establishes that the barrier can operate; it does not prove every secret path is healthy, every replica is current, or every dependent database is reachable. A durable backup establishes that a recovery point exists; it does not prove that operators can unseal a restored cluster. A safe maintenance checklist tracks these outcomes independently. Record the cluster identifier, seal type, status, storage health, and application smoke result, but never include an unseal share, recovery key, or root token in the change record.

The same distinction matters during emergency response. If an operator sees a sealed error, first determine whether the process restarted and whether the expected unseal path is available. If storage is unavailable, address storage. If an external KMS denies access, repair the permission or service connection through its owner. If a valid threshold has not been reached, contact the designated custodians. Avoid repeated process restarts: they can reset progress and extend the outage without solving the underlying dependency.

### Worked diagnostic: two shares have not met the threshold

A planned restart leaves the intended Vault node running with `sealed: true`. Its storage backend is reachable, and the protected initialization record says the Shamir configuration uses five shares with a threshold of three. Two authorized custodians have completed the approved entry step, so status still reports that another share is required. This is consistent with the evidence; it does not call for reinitialization, repeated service restarts, or changing storage. Confirm the endpoint and cluster identity, keep the submitted material out of tickets and terminal transcripts, and contact another designated custodian through the established procedure. When the threshold is met, verify the unsealed state and a low-privilege application health check. If the threshold cannot be met, escalate through the documented recovery process rather than improvising with key material.

:::predict The verified cluster is healthy at storage, reports `sealed: true`, and needs one more share to meet its recorded threshold. What is the safe next action?
Keep the cluster in the approved recovery process and contact an additional designated custodian through the protected channel. Do not reinitialize or record share values. Once the threshold is met, confirm unsealed status and test the dependent service with a least-privilege request.
:::


```oca-lab
{
  "id": "vault-l-7b-coordinate-threshold-readiness",
  "type": "branch",
  "title": "Coordinate threshold readiness",
  "prompt": "Respond to sealed status using the recorded seal configuration and safe operational evidence.",
  "trademark": "Illustrative Vault access administration exercise based on HashiCorp Vault documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The verified cluster is storage-healthy and sealed. Its approved record says five shares, threshold three; two authorized custodians have completed entry. What should the incident lead do?",
      "choices": [
        {"label": "Restart the node again and run initialization to create a fresh set of shares.", "verdict": "avoid", "outcome": "Reinitialization is not an unseal recovery step and risks changing cluster state.", "explain": "The existing cluster is initialized and needs its configured threshold."},
        {"label": "Ask a designated custodian to join through the approved protected procedure, without copying share values into the ticket.", "verdict": "best", "outcome": "The remaining authorized share can satisfy the recorded threshold while preserving custody controls.", "explain": "Track completion status only, not key material.", "next": "second"},
        {"label": "Ask one operator to search chat history for a previously pasted share.", "verdict": "avoid", "outcome": "Searching or reusing exposed key material increases risk and does not follow custody controls.", "explain": "Use assigned custodians and the approved entry path."}
      ]
    },
    "second": {
      "prompt": "The required threshold is reached and Vault reports unsealed. What confirms useful recovery?",
      "choices": [
        {"label": "Verify a least-privilege application health request and the dependent service's readiness.", "verdict": "best", "outcome": "This checks both Vault availability and the client's expected use.", "explain": "A status change alone does not prove application recovery."},
        {"label": "Record the submitted shares in the incident ticket so the next shift can reuse them.", "verdict": "avoid", "outcome": "The ticket becomes an unsafe copy of sensitive key material.", "explain": "Record custodians and completion, never share values."},
        {"label": "Declare all clients healthy based only on the Vault process being present.", "verdict": "avoid", "outcome": "A running process does not confirm unsealed status or client access.", "explain": "Check status and a scoped client request."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a reachable backend as proof Vault is ready.** The server must also be unsealed and able to use its barrier. Check service status and a controlled client read.
- **Entering fewer than the configured threshold and expecting success.** Compare progress with the initialized seal configuration, then involve the necessary custodians.
- **Putting a share in command history.** Use the interactive prompt and approved secret-entry channels.
- **Calling recovery keys unseal shares in an auto-unseal design.** Follow the configured method’s documented role for each key type.
- **Repeating initialization during recovery.** Confirm whether the cluster is already initialized. Initialization is not an unseal shortcut.
- **Blaming the seal when storage quorum is lost.** Check both seal status and storage health. They are separate readiness conditions.
:::

:::exam-lens Exam focus
- Explain why a server starts sealed and what operations depend on unsealing.
- Calculate whether a submitted number of Shamir shares meets a threshold.
- Distinguish manual Shamir unsealing from an auto-unseal dependency.
- Separate routine unseal material from recovery key functions in an auto-unseal design.
- Diagnose sealed, stopped, and storage-unavailable states as different conditions.
:::

## Summary

- A sealed Vault process cannot perform normal barrier-protected data operations.
- Shamir unsealing requires the configured threshold of valid shares.
- Auto-unseal depends on an external seal mechanism and its availability and permissions.
- Initialization creates initial state; unsealing makes an initialized server available after startup.
- Confirm storage health and application readiness independently from seal status.
