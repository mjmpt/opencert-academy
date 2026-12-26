---
id: vault-l-8c
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-8c
title: Coordinate Shamir shares and unseal keys
summary: Coordinate Shamir shares and unseal keys.
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/seal
  title: Seal/Unseal | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - Shamir's Secret Sharing to split the key into shares
  - Vault requires a certain threshold of shares to reconstruct the unseal key
  - operators add shares one at a time in any order
  - initializing operations with auto unseal yields recovery keys
- url: https://developer.hashicorp.com/vault/docs/commands/operator/init
  title: vault operator init | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - The operator init command initializes a Vault server
  - Number of key shares to split the generated master key into
  - Number of key shares required to reconstruct the root key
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
A regional healthcare provider runs a self-managed Vault cluster for application credentials. Its security review finds that one engineer can access every unseal key share, while the restart runbook assumes all custodians will be available at any hour. The team must understand what Shamir sharing protects, how the threshold affects recovery, and how to keep key material out of operational records.
:::

## What you need to know

### The seal protects the data barrier

Vault encrypts its stored data. At startup, a server is sealed and cannot use the encryption barrier for normal secret operations. Unsealing makes the barrier available so Vault can decrypt protected data as requests arrive. A server can be running and answer status checks while remaining sealed. This is different from a process outage and from an unavailable storage backend. Diagnose those states separately before asking custodians to act.

In the default Shamir seal arrangement, initialization divides the key material used for unsealing into shares. A configured threshold determines how many valid shares Vault must receive before it reconstructs the unseal key. If an operator creates five shares with a threshold of three, any three valid shares can satisfy the threshold. The other two shares are not required for each unseal operation. The threshold is a quorum rule for key custody, not a way to make each share individually capable of opening Vault.

Shamir's Secret Sharing distributes authority. It does not encrypt a share for its holder, make a copied share harmless, or replace secure storage procedures. Anyone with an individual share should treat it as sensitive key material. The organization should separate custodians, document how identity is verified, limit where shares may be entered, and keep recovery instructions available without storing share values in the runbook. A ticket can record that a custodian completed a step, but should not contain the value entered.

### Initialization sets the arrangement

Initialization is the one-time setup that creates the initial Vault state and its seal arrangement. The operator initialization command can specify the number of shares and the threshold. These settings should be decided before the production initialization ceremony because the resulting key shares need deliberate custody. Initialization output includes sensitive material. The console handling that output must be controlled, and the values must not be copied into shell history, chat, source control, or ordinary logs.

The number of shares and the threshold answer different questions. The share count says how many pieces are created for distribution. The threshold says how many pieces are needed together. Increasing the share count can broaden custody across more people, but it does not automatically improve availability if the threshold is too high for the on-call roster. A threshold that is too low may concentrate authority in a small group. Choose both using the organization’s threat model and staffing plan, then test the procedure with designated custodians.

Unsealing is a repeated operational step after a sealed startup for Shamir configurations. Authorized operators submit shares one at a time until the threshold is reached. The order does not matter. Once enough valid shares have been entered, Vault can reconstruct the required key and become unsealed. If the server restarts or is sealed again, the team must use the configured seal procedure again. Do not treat successful unsealing as proof that applications, storage quorum, or dependent identity providers are healthy.

### Auto-unseal has different key roles

Vault can use an auto-unseal mechanism backed by a supported external key service. In that design, Vault asks the external mechanism to perform the unseal operation during startup. This removes the routine step of submitting Shamir unseal shares, but it adds dependencies on the key service, its permissions, credentials, network path, and key availability. A failure in that dependency can prevent startup from reaching the unsealed state.

Recovery keys in an auto-unseal configuration are not replacement unseal shares. They support certain recovery operations, while the external seal mechanism performs routine unsealing. The exact operations and key behavior depend on the configured seal type and Vault version. An operator should consult the seal documentation for the deployed configuration instead of applying Shamir assumptions to recovery keys. A recovery plan should name both the people who hold recovery keys and the team that owns the external key service.

| Arrangement | Routine unseal operation | Main availability dependency | Key material to protect |
|---|---|---|---|
| Shamir seal | Operators submit enough valid shares to meet the threshold | Custodians and an approved share-entry process | Each unseal share and the procedures for combining them |
| Auto-unseal | Vault calls its configured external seal mechanism | Key service reachability, identity, permission, and key state | External key controls plus Vault recovery keys |

### Threshold is an availability decision

Consider a five-person security team that configures five shares and a threshold of four. The design can tolerate one unavailable custodian for a routine unseal, assuming every remaining custodian can be reached and their shares are valid. If the overnight rotation has only two custodians, a restart may wait for daytime staff. That is an operational availability problem even if the cryptographic configuration is correct.

Now consider a threshold of two out of five. More pairs can complete an unseal, which may improve availability, but fewer people need to coordinate. The organization should decide whether that concentration is acceptable. The numbers should reflect both the risk of collusion or compromise and the chance that staff are unavailable. A tabletop exercise can reveal issues such as a custodian who left the company, a locked key safe, or an inaccessible emergency contact list.

## How it works in practice

Before a planned restart, the change owner confirms the cluster endpoint, environment, seal type, and expected threshold from the protected initialization record. The team checks the Vault process and storage health separately. Each assigned custodian authenticates to the approved operating environment and submits one share using the interactive workflow. The operator checks progress after each submission but does not paste share values into the change ticket. When Vault reports unsealed, the team runs a harmless least-privilege application health check and verifies that the dependent service has recovered.

For a new non-production cluster, the documented CLI exposes initialization options for the share count and threshold. The following illustrates the option names only. Running initialization changes Vault state, so use it only during an approved setup procedure against a verified, uninitialized test endpoint. Never place returned key values in a script or transcript.

```shell
vault operator init -key-shares=5 -key-threshold=3
vault status
vault operator unseal
```

The final command prompts for a share when used interactively. Enter a different authorized share for each required submission. Do not run these commands against production as a lesson exercise. For an already initialized server, do not repeat initialization to solve an unseal problem. First inspect status and determine whether the seal method, storage, or external key service is responsible.

The runbook should list who contacts custodians, which system is the approved entry point, how to verify the cluster, and what readiness check follows unsealing. It should also state who is allowed to see the initialization output, where key material is stored under the organization’s controls, and how custody is changed when a person leaves. Do not include actual shares, recovery keys, or root tokens in the runbook. Store procedural metadata separately from secret values.

For auto-unseal, recovery checks start with the configured external dependency. Verify that the Vault server can reach the key service, the workload identity remains valid, the relevant permission is present, and the key is enabled according to that service’s documentation. Then inspect Vault status and logs for the transition. A working network path alone does not prove authorization, and successful unseal does not prove that application policies work.

### Worked diagnostic: custodians are unavailable for the planned window

A protected initialization record lists five Shamir shares and a threshold of four. The maintenance schedule shows that only three designated custodians can attend the restart window. The storage and service teams are otherwise ready. That evidence predicts that the configured threshold cannot be reached during the window; it is an availability and coordination gap, not a reason to lower the threshold during an incident. Reschedule or arrange another authorized custodian under the existing custody process, then confirm who can perform the approved entry procedure. Do not collect shares centrally, copy them into the change ticket, or expose them to the person coordinating the window. After an approved restart, record only the completion state and verify Vault status plus an authorized application check.

:::predict The seal record requires four of five shares, but only three designated custodians are available for the maintenance window. What should change before the restart is approved?
Adjust the staffing or window so the configured threshold can be met through the existing custody process. Do not lower the threshold or gather share values into the ticket as a workaround. After the authorized procedure, verify unsealed state and an application health request.
:::


```oca-lab
{
  "id": "vault-l-8c-plan-custody-availability",
  "type": "branch",
  "title": "Plan a threshold-ready maintenance window",
  "prompt": "Use the recorded threshold and custodian availability to make a safe readiness decision.",
  "trademark": "Illustrative Vault access administration exercise based on HashiCorp Vault documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The protected record says four of five shares are required. Only three designated custodians are available for the proposed restart. What is the appropriate planning action?",
      "choices": [
        {"label": "Proceed and ask the three custodians to combine their shares in one shared terminal.", "verdict": "avoid", "outcome": "The threshold is not met, and pooling material weakens the custody procedure.", "explain": "Keep separate custodian responsibilities and the recorded threshold."},
        {"label": "Temporarily lower the threshold in the maintenance ticket, then restore it after startup.", "verdict": "avoid", "outcome": "The ticket cannot change the configured seal design, and an incident-time redesign is unsafe.", "explain": "Resolve availability through approved staffing and change planning."},
        {"label": "Move the window or arrange a fourth designated custodian through the established process before approval.", "verdict": "best", "outcome": "The plan can meet the configured threshold without changing key custody.", "explain": "Readiness includes people and protected procedure, not only infrastructure.", "next": "second"}
      ]
    },
    "second": {
      "prompt": "A fourth authorized custodian is scheduled and the restart completes. Which record and check are appropriate?",
      "choices": [
        {"label": "Record that the procedure completed, then verify unsealed status and an authorized application health request.", "verdict": "best", "outcome": "This documents operational completion and confirms client readiness without exposing key material.", "explain": "Store no share values in the ticket."},
        {"label": "Attach all entered shares to the change record for audit completeness.", "verdict": "avoid", "outcome": "The change record becomes an additional copy of sensitive material.", "explain": "Audit the process and status, never the entered values."},
        {"label": "Treat process startup as proof that the application is ready.", "verdict": "avoid", "outcome": "A running process can still be sealed or unavailable to the client.", "explain": "Check Vault state and a scoped client request."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Confusing share count with threshold.** The count controls how many shares are created. The threshold controls how many are needed together. Record both distinctly.
- **Assuming the threshold is all-or-nothing for all custodians.** Any valid group that reaches the threshold can satisfy it. Design distribution and access procedures around that fact.
- **Putting shares in operational evidence.** Tickets and shell history often have broader access and retention. Record completion, never the entered value.
- **Using recovery keys as Shamir unseal shares.** Their role differs in auto-unseal configurations. Follow the configured seal type’s documentation.
- **Treating a running process as an available Vault service.** Check sealed status, storage health, and an authorized client request independently.
- **Repeating initialization during recovery.** Initialization establishes initial state. Diagnose the existing cluster before taking state-changing actions.
:::

:::exam-lens Exam focus
- Explain how Shamir sharing divides unseal authority and how a threshold is applied.
- Calculate whether a set of available custodians can meet the configured threshold.
- Distinguish a Shamir seal from an auto-unseal dependency.
- Explain why recovery keys and unseal shares have different roles.
- Identify safe handling practices for initialization output and unseal material.
:::

## Summary

- A sealed server cannot perform ordinary barrier-protected secret operations.
- Shamir sharing creates multiple shares, and the configured threshold determines how many valid shares are required.
- Share count and threshold are separate design choices with security and staffing effects.
- Auto-unseal reduces routine share entry but depends on an external seal mechanism.
- Recovery keys, unseal shares, process health, and storage health are distinct concerns.
- Keep key values out of commands, tickets, transcripts, and source control.
