---
id: vaultadv-l-032
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-6c
lang: en
title: Enable performance replication for regional workloads
summary: Plan primary and secondary clusters, activate performance replication safely, and verify request and consistency
  behavior.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/enterprise/replication/performance
  title: Performance replication
  checked: '2026-12-13'
  expect:
  - A performance secondary receives configuration, policies, and secrets from its primary
  - Each performance secondary issues and manages its own tokens and leases.
- url: https://developer.hashicorp.com/vault/docs/enterprise/replication/performance/enable
  title: Enable performance replication
  checked: '2026-12-13'
  expect:
  - Enabling replication on the secondary deletes all existing data on it
  - vault write -force sys/replication/performance/primary/enable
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
A media company runs a Vault Enterprise primary cluster in its eastern region. A growing western engineering group reports slow reads of shared KV secrets and high latency for Transit encryption requests. The team is considering a western Vault cluster, but it must preserve a single authoritative write path and avoid replicating a restricted mount.
:::

## What you need to know

### Purpose and topology

Performance replication connects Vault Enterprise clusters so that a primary shares configuration, policies, and supporting secrets with one or more performance secondaries. Clients connect to a secondary as they would to another Vault cluster. The secondary serves many requests from its local data, while requests that change replicated data are forwarded to the primary. It can reduce regional latency and spread high-volume KV reads and Transit operations.

A performance secondary is not a disaster recovery secondary. Performance replication is built to serve active clients in more than one region. It does not replicate the primary's tokens, leases, or local mounts. Each performance secondary issues and manages its own tokens and leases. A client that moves to a different cluster must authenticate there again. Do not load balance one client across clusters and expect its token to work everywhere.

Replication is asynchronous. A secondary may briefly return an older value after the primary has accepted an update. Do not describe a performance secondary as a synchronous copy or a second write leader. Only one performance primary can be active at a time; active-active writes are not supported.

### Request placement and failure behavior

Reads of replicated KV data and policies are normally served locally. Transit encryption, decryption, signing, and verification can also use replicated key material locally. Authentication, token creation, and lease operations are handled by the secondary, but the resulting token and lease are local to that cluster. A write to replicated data, such as changing a KV value, policy, role, or mount, is forwarded to the primary. A local mount is an exception: its data remains on the cluster where that mount exists.

If a secondary loses contact with the primary, it can continue serving requests that its own stored data supports. Reads of replicated data can succeed but may be stale. Writes that require changing replicated data fail because the secondary cannot forward them. Transit operations using already replicated key material can continue. This partial availability can be useful, but applications and incident procedures must account for the difference between stale local reads and failed writes.

Performance replication does not by itself provide disaster recovery. HashiCorp recommends considering disaster recovery secondaries for the primary and each performance cluster. Integrated storage snapshots are not replicated, so configure them on every cluster.

### Replication scope and preparation

Shared mounts replicate by default. A path filter limits mounts and namespaces copied to one secondary. Allow mode includes only listed paths. Deny mode includes everything except listed paths. Filters are set on the primary for that secondary's ID. A filter also affects data already replicated, so adding a deny rule can remove that mount from the secondary. If a new activation token is generated and the secondary is updated, recreate the path filter for that secondary.

Local mounts do not replicate to performance secondaries. It can be created on the primary to keep its contents off all performance secondaries, or on a secondary for data that belongs only in that region. If the primary and secondary use the same path for a shared and local mount, replication can stop on that secondary. Changing a mount's local status requires disabling and recreating it, so plan placement first.

Use two initialized, unsealed Enterprise clusters with a transactional storage backend. Back up the secondary because enabling replication deletes its existing data, including its root token, auth methods, and secrets. Set `api_addr` and `cluster_addr` on every node. Allow required cluster traffic in both directions. If a load balancer fronts the primary cluster port, it must pass TCP through without terminating TLS and route to the active node.

## How it works in practice

For the media company's western cluster, first inventory its existing data and take a verified backup. Confirm that the primary and secondary versions are compatible, addresses resolve from the opposite region, certificates validate, and firewall rules permit the required cluster communication. Choose a stable secondary ID such as `west-apps`; the ID is later used when filtering paths and revoking access.

On the primary, enable performance replication. The operation briefly makes Vault unavailable, so schedule a change window and communicate the interruption:

```sh
vault write -force sys/replication/performance/primary/enable
```

If a load balancer fronts the primary's cluster port, configure the primary cluster address as documented so that the secondary receives the reachable address. Next generate an activation token for the secondary. The default token lifetime is 30 minutes and it can be used once. Alternatively, generate a public key on the secondary and have the primary encrypt the activation token to that key. The public-key method avoids requiring access to the primary API port for token unwrapping.

On the secondary, run the enable operation only after confirming the backup and approval. This operation deletes its existing data and the former root token stops working:

```sh
vault write sys/replication/performance/secondary/enable \
  token="<activation-token>"
```

After initial synchronization, authenticate to the secondary using an auth method replicated from the primary. Read the status endpoint on the secondary:

```sh
vault read -format=json sys/replication/performance/status
```

Apply a path filter from the primary for the restricted mount, using the documented paths filter API and the ID returned by replication status. Test a client that authenticates in the west and confirm its token is not accepted in the east. Document that the client should authenticate separately if routed to another cluster.

Monitor replication status, connectivity, remote write-ahead-log progress, and latency by operation. Alert on prolonged disconnected state and failed forwarding. During a network partition, tell application owners which reads may be stale and which writes will fail. Verify reconciliation before declaring the region current. Do not promote a secondary to primary while the original is still active. Demote the original first to preserve the single-writer rule.

## Comparison

| Design choice | Performance replication behavior | Operational implication |
|---|---|---|
| Shared mount | Replicated to secondaries by default | Data and configuration are available regionally |
| Path filter | Includes or excludes paths for one secondary | Enforce data locality and residency boundaries |
| Local mount | Exists only on its cluster for performance replication | Use unique paths and plan separate administration |
| Replicated write | Forwarded to the primary | Primary reachability affects write availability |
| Disconnected read | Uses last successfully replicated data | Result can be stale and needs application handling |
| Token and lease | Created and managed by each cluster | Clients authenticate again when changing clusters |
| Snapshot | Not copied by performance replication | Configure snapshots independently on every cluster |

The right design follows the data and request pattern. Regional reads and Transit operations can benefit from a nearby secondary. Regional write autonomy is not a performance replication capability. Disaster recovery and backup need their own design.

## Worked case: Regional latency after enabling replication

A team reports that a replicated regional cluster improved read latency, but an application write still has a round trip to the primary. The secondary's status is healthy and its local read returns the expected value after a recent update, although a second test immediately after another update briefly returns the previous value. Operators propose that the replication link is down, that the secondary is meant to accept all replicated writes locally, or that the observation reflects asynchronous replication. Compare the evidence before changing topology. A healthy status and successful local reads argue against a total link failure. The write behavior matches the shared-state model because writes to replicated state are forwarded to the primary. The brief old read is compatible with asynchronous propagation, so it is not by itself proof of a broken cluster. Record the update time, secondary response, and replication status, then repeat a controlled read after allowing propagation. Keep application routing stable because each performance cluster has its own tokens and leases. If the requirement is immediate read-after-write consistency, the application must use an appropriate primary path for that operation rather than assuming a secondary provides synchronous visibility.

:::predict The secondary is healthy, a replicated read is briefly stale after an update, and a shared-state write travels to the primary. What is the most supported explanation?
Performance replication is asynchronous, while shared-state writes are forwarded to the primary. The brief stale read is consistent with propagation delay. Retest after propagation and route consistency-sensitive operations appropriately; do not infer link failure from one stale observation.
:::

:::warning Common pitfalls
- Treating performance replication as disaster recovery. It serves active workloads and does not copy tokens, leases, or local mounts.
- Enabling the secondary before backing it up. Existing secondary data, auth methods, secrets, and root token are deleted during activation.
- Expecting strong read-after-write consistency in another region. Replication is asynchronous, and secondary reads can be briefly stale.
- Reusing one token across regions. Tokens and leases are cluster-local; clients authenticate to the cluster they use.
- Forgetting filters after issuing a fresh activation token. Recreate that secondary's filter after updating it.
- Giving a local mount the same path as a shared mount. The conflict can stop replication for the secondary.
- Assuming automated storage snapshots replicate. Configure snapshots on each performance cluster.
:::

:::exam-lens Exam focus
- Select performance replication for regional throughput and locality, not as a substitute for DR.
- Identify which reads and operations are local and which writes are forwarded to the primary.
- Explain token and lease locality and the need for client reauthentication after cluster changes.
- Recognize asynchronous replication, possible stale reads, and disconnected-secondary behavior.
- Plan path filters, local mounts, backups, network ports, and the data-destructive activation step.
:::

## Summary

- Performance replication connects a primary to client-serving Enterprise secondary clusters.
- Secondaries serve replicated reads and selected cryptographic requests locally; writes to replicated state go to the primary.
- Tokens and leases belong to the cluster that created them, and replication is asynchronous.
- Path filters and local mounts control what data reaches each performance secondary.
- Back up the secondary before activation and plan DR, snapshots, monitoring, and single-primary operations separately.
