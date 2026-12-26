---
id: vault-l-8b
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-8b
title: Compare Vault storage backend options
summary: Separate persistent storage from secrets engines and compare Raft with external
  backends.
sources:
- url: https://developer.hashicorp.com/vault/docs/configuration/storage
  title: Storage | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - storage stanza configures the storage backend
  - HashiCorp recommends using Vault's integrated storage for most use cases
  - some backends support high availability
- url: https://developer.hashicorp.com/vault/docs/configuration/storage/raft
  title: Integrated storage configuration | HashiCorp Developer
  checked: '2026-12-12'
  expect:
    - all the nodes in a Vault cluster will have a replicated copy of Vault's data.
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
A media company is consolidating several Vault servers after a storage review. One proposal uses integrated Raft storage on each Vault node. Another keeps the organization’s existing external storage service. A third suggestion enables the KV secrets engine and calls that “the storage backend.” The architecture owner must separate persistence from secret access and choose a backend based on availability, operations, and recovery requirements.
:::

## What you need to know

### The storage stanza holds Vault’s persistent data

Vault’s `storage` configuration stanza defines where Vault keeps its durable information. The storage backend is used by Vault to persist encrypted barrier data and related state. A backend is not the same thing as a secrets engine. Secrets engines provide operations such as storing key/value secrets or generating database credentials. Their data is protected by Vault and ultimately persisted through the configured storage architecture.

This distinction is practical. Enabling a KV mount creates an API path through which authorized clients can write or read secret values. It does not choose a different database for that mount. Likewise, selecting Raft as the storage backend does not automatically enable a KV secrets engine or grant clients permission to use one. The backend supports Vault’s persistence needs; mounts and policies define the secret operations and access paths.

The backend is outside the encryption barrier, so Vault encrypts data before writing it there. Backend selection still affects how Vault achieves availability, what infrastructure the operator must maintain, and how backups and restoration work. HashiCorp’s storage overview describes trade-offs among backends, including differences in high-availability support and backup or restoration processes. Evaluate the specific backend documentation rather than assuming that every option has the same behavior.

### Integrated storage uses Raft

Integrated storage, also called Raft storage, keeps replicated copies of persistent data on Vault nodes and uses the Raft consensus algorithm. It combines storage and high availability in the Vault deployment. The nodes must communicate correctly and preserve the quorum needed for the cluster to make progress. This removes the need to operate a separate external storage system for Vault data, but makes the operator responsible for node membership, storage capacity, network communication, snapshots, and recovery procedures.

A Raft cluster is sensitive to quorum. A majority of voting nodes must participate for the cluster to make progress. Adding a node is not a casual way to increase availability if the new node cannot communicate reliably or if membership is mismanaged. Plan node identifiers, addresses, network routes, storage paths, and recovery before a production change. Use official configuration and operational procedures for joining or removing nodes. Do not copy a live Raft data directory as an improvised backup.

Integrated storage may be a strong default for many deployments, but it is not automatically the right answer for every environment. Existing operational standards, required backend capabilities, and the team’s backup or restoration design can affect the decision. Compare supported options and their documented behaviors. The chosen design should have a named owner who can restore it, not just a configuration file that parses.

### External storage has its own lifecycle

An external backend places persistence in a separate supported system. Depending on the specific backend, it may offer different HA behavior, backup workflows, and operational dependencies. The Vault team must understand connectivity, credentials, permissions, service limits, failure behavior, and restoration from that backend’s documentation. A backend outage can prevent Vault from serving data even if the Vault server process itself remains healthy.

External storage does not make the overall system automatically more available. It introduces a dependency that may have independent maintenance windows and failure modes. If Vault nodes and the external backend share one network or administrative failure domain, a design that appears distributed may still fail together. Consider whether the storage provider’s availability characteristics match the Vault service requirements and whether the recovery procedures preserve Vault’s data and configuration together.

Do not infer that an external backend is unencrypted or that it must be exposed to end users. Vault still applies its barrier encryption to stored data. Backend credentials should be restricted to the Vault service, and direct administrative access should be limited. Encryption protects confidentiality of the stored data; backend availability, integrity, access governance, and recovery remain separate concerns.

| Storage choice | Data placement | Main operational consideration | Suitable review question |
|---|---|---|---|
| Integrated storage (Raft) | Replicated persistent data on Vault nodes | Quorum, node communication, capacity, and snapshot recovery | Can the team maintain the cluster and restore a tested snapshot? |
| External supported backend | Persistent data in a separate system | Backend-specific HA, access, availability, and restore procedure | Does the backend’s documented behavior meet the service requirement? |
| In-memory backend | Process memory, not durable storage | Data does not survive process loss as persistent service state | Is this strictly a disposable development or test use? |
| KV secrets engine | Secret API operations, not a storage backend | Mount behavior, versioning choice, and policy path access | Which clients need which secret path capabilities? |

### Configuration should express the intended backend

A server configuration file declares the storage type and its settings. For integrated storage, the Raft stanza includes a local data path and a node identifier. The configuration must also include the rest of the server’s required listener, API, and cluster settings. A syntactically valid storage stanza is not proof that the cluster has a safe failure design. Confirm actual node addresses, permissions, disk behavior, and recovery controls in a non-production environment first.

Environment variables can override configuration-file values when the documented option supports an environment variable. The Raft documentation identifies `VAULT_RAFT_PATH` as an override for the Raft path. This makes effective configuration review important: a service may use a different data directory than the file suggests if its process environment contains an override. Check the service manager’s effective configuration without exposing credentials. Never test a new path by moving or deleting a live cluster’s existing data.

### Choose for operations and recovery, not labels

A backend decision should include how the team detects failure, how quickly it can restore service, how it protects snapshots, and how key custody fits the recovery plan. A backup that cannot be restored is not a recovery capability. A storage system with HA does not prove that the Vault application remains available through policy, identity, network, or seal failures. Document the full chain from process, to barrier, to storage, to client access.

Similarly, a secrets engine choice answers a different question. KV, database, and Transit engines describe secret capabilities. Raft and external storage describe where Vault persists its internal state. Teams sometimes speak loosely about a “KV backend,” but precise documentation should identify the mount path and engine type separately from the server’s storage stanza. This precision helps troubleshoot whether a failure is in API authorization, an engine integration, Vault persistence, or external infrastructure.

## How it works in practice

A non-production Raft server might include a stanza like this within a complete Vault configuration:

```hcl
storage "raft" {
  path    = "/var/lib/vault"
  node_id = "vault-staging-1"
}
```

The administrator reviews the path and node identifier against the deployment inventory, confirms that the service account can access the intended directory, and checks whether `VAULT_RAFT_PATH` is set by the process manager. The next steps in a controlled staging exercise are to verify Vault starts with the expected backend, confirm the node’s cluster status, take a supported snapshot, and rehearse a restore in an isolated environment. No live data directory is moved or removed during this review.

For an external backend proposal, build a dependency list from that backend’s official configuration page. Record the credential mechanism, network path, HA behavior, backup tooling, restore steps, and the owner of the backend service. Then compare it with integrated Raft against the same recovery objectives. Do not choose an external backend solely because it is already used by another application. Vault’s data sensitivity, availability needs, and operational ownership may differ.

For the “KV is storage” proposal, draw two layers. The first is a KV mount such as `secret/`, where policies govern API access to versioned values. The second is the server storage stanza, such as `storage "raft"`, where Vault persists encrypted internal state. If an application receives a permission denied response from a KV path, inspect authentication, mount path, and policy capabilities. If the Vault service cannot start because its Raft path is inaccessible, inspect server configuration and storage health. The layers produce different evidence and require different owners.

### Worked diagnostic: the configured backend differs from the runbook

A runbook describes an external storage backend, but the reviewed server configuration and status evidence identify integrated Raft storage. The cluster dashboard also shows a leadership or quorum symptom. First establish which backend is actually configured and whether the symptom concerns storage membership, quorum, or client access. Do not assume that a secret engine mount is a storage backend, and do not start a migration or remove a node based on an outdated runbook. Compare the active configuration with the approved deployment record, then use the backend-specific health and recovery guidance for the observed state. For integrated storage, cluster membership and quorum matter to availability; for an external backend, its own service health and connectivity are also dependencies. Record the mismatch and route any configuration change through a reviewed plan.

:::predict The runbook says external storage, but the approved active configuration identifies integrated Raft and the cluster reports a quorum warning. What should be checked before any backend change?
Confirm cluster identity and the active storage configuration, then investigate Raft membership and quorum using the documented operational evidence. The runbook mismatch should be corrected, but it does not justify a migration or node removal. Keep storage health distinct from secret-engine paths and application authorization.
:::


:::warning Common pitfalls
- **Calling a secrets engine the storage backend.** Engines expose secret operations; the storage stanza persists Vault data. Document the two layers separately.
- **Assuming Raft removes operational work.** Integrated storage removes an external database dependency but still requires quorum, node, disk, snapshot, and recovery management.
- **Treating a backend HA label as complete Vault HA.** Seal, network, policy, identity, and application dependencies also affect service availability.
- **Ignoring environment overrides.** A process can use a Raft path different from the configuration file. Inspect its effective environment safely.
- **Using a live data directory as a test fixture.** Moving or deleting it can cause an outage or loss. Validate procedures in an isolated environment.
- **Assuming encryption eliminates backend governance.** Restrict read, write, and delete access, and protect backups against both disclosure and destruction.
:::

:::exam-lens Exam focus
- Distinguish Vault storage backends from secrets engines and mount paths.
- Explain that integrated storage uses Raft to replicate persistent data among nodes.
- Compare integrated and external backends using documented HA, backup, restore, and operational trade-offs.
- Recognize quorum, node communication, and storage health as parts of an integrated-storage design.
- Identify the need to protect and test backend backups and recovery procedures.
:::

## Summary

- The storage stanza configures durable persistence for Vault; secrets engines expose secret operations.
- The barrier encrypts data before Vault writes it to a backend.
- Integrated storage replicates persistent data with Raft and requires quorum-aware operations.
- External backends bring backend-specific dependencies, availability, backup, and restoration behavior.
- Choose based on documented operational and recovery requirements, then test the full service path.
