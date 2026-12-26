---
id: vaultadv-l-008
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1d
lang: en
title: Joining and replacing Vault Integrated Storage nodes safely
summary: Enroll Raft members one at a time, verify quorum and health, and handle removed-node data carefully.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/integrated-storage
  title: Integrated Storage (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Always join nodes to a cluster one at a time
  - A majority must be alive for Integrated Storage to continue to operate
- url: https://developer.hashicorp.com/vault/docs/configuration/storage/raft
  title: Integrated storage configuration (HashiCorp)
  checked: '2026-12-13'
  expect:
  - retry_join
  - Once one of the nodes is initialized as the leader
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
A regional online retailer has a healthy three-node Vault cluster using Integrated Storage. A routine capacity review calls for replacing one aging server, then adding a fourth node in a new zone. During the first attempt, an engineer starts both new hosts at once and sees only one member catch up. The incident lead must distinguish node startup from successful Raft membership and choose a safe, observable sequence.
:::

## What you need to know

### A node is not a peer because its process runs

An Integrated Storage cluster begins when Vault is initialized, producing a cluster with one node. Other servers join that existing cluster. A server that has started its Vault process may still be uninitialized, unable to contact the active node, unable to authenticate with the cluster's seal configuration, or still transferring replicated data. Treat membership as a state to verify, not an inference from a service manager showing `active`.

HashiCorp recommends joining one node at a time and waiting for it to become healthy and, where applicable, a voter before adding the next. This gives the operator a clear stop point if the new peer affects quorum or fails synchronization. The peer list identifies voting members. A majority of voting nodes must be alive for Integrated Storage to continue operating, so membership changes are also quorum changes.

For three voters, a majority is two. If one server is unavailable, the other two can still form a majority. If two are unavailable, one remaining server is not a majority. Adding or removing members during an unstable incident can worsen the outage. More nodes do not provide resilience until membership is healthy and failure domains are independent.

### Joining prerequisites and seal compatibility

The new node must use the same seal mechanism as the existing cluster. With auto-unseal, configure the same KMS provider and key. With Shamir seal, provide the new node the unseal keys before the join can complete. A node cannot be attached without matching the cluster seal design.

The new server needs a unique node ID, persistent Raft path, reachable `cluster_addr`, and access to the leader API. Set `api_addr` on each server. Verify DNS, TLS trust, firewall paths, seal settings, and Raft identity before admission.

### Automatic and manual joining

`retry_join` lets an uninitialized server repeatedly try one or more configured leader API addresses until it finds an active leader. This suits automated deployments with known leader addresses. With Shamir seal, a joining node still requires manual unseal. With auto-unseal, it can join and unseal automatically when its configuration matches the cluster's KMS setup. Cloud `auto_join` uses provider discovery inputs and permissions. Avoid long-lived credentials in shared configuration when safer identity is available.

Manual joining uses the active node's API address:

```shell
vault operator raft join https://vault-a.internal.example:8200
```

Run this against the new, uninitialized node. The argument is the existing leader API endpoint, not the cluster port. Preserve TLS verification, then verify peer membership, health, and voter state.

### Voting and non-voting members

Voting nodes take part in Raft quorum. Enterprise also supports non-voting nodes, which receive replicated data but do not count toward quorum. HashiCorp describes this mode as useful with Performance Standby nodes for read scalability in suitable environments. A non-voter does not contribute to voting majority and is not a resilience shortcut.

When a server has been deliberately removed with `remove-peer`, its old local Raft data cannot simply be reused to join it again. The documented recovery process requires stopping Vault, deleting the old Raft data directory, and restarting before rejoining. Confirm removal and the exact local path before deleting. Never clean the active cluster's data directory.

| Operation | Appropriate target | Verification concern |
|---|---|---|
| Join a new server | Uninitialized node and active cluster API | Confirm seal match, peer appearance, health, and voter state |
| Add another member | Only after the prior join is healthy | Preserve quorum and allow replication to settle |
| Add non-voter | Enterprise cluster where read scale is intended | It replicates data but does not count toward quorum |
| Remove a peer | Member being permanently decommissioned | Check node ID carefully and maintain desired quorum |
| Rejoin a removed server | Stopped server after old local Raft data is cleared | Ensure deletion targets only the removed node's data directory |

## How it works in practice

The retailer's change plan starts by recording the current voter set and confirming three healthy peers. The team drains application traffic from the server being replaced where appropriate, but keeps the cluster stable until a replacement is ready. It provisions the new host with a fresh persistent directory, unique ID, matching seal setup, valid server certificates, and network routes to the active node. The deployment does not copy the old host's Raft directory.

For predictable leader discovery, a new node can use `retry_join` entries such as:

```hcl
storage "raft" {
  path    = "/var/lib/vault/raft"
  node_id = "vault-d"

  retry_join {
    leader_api_addr = "https://vault-a.internal.example:8200"
  }
  retry_join {
    leader_api_addr = "https://vault-b.internal.example:8200"
  }
}

api_addr     = "https://vault-d.internal.example:8200"
cluster_addr = "https://vault-d.internal.example:8201"
```

Use stable leader candidates, certificate names, and per-host identity. Each candidate must be a reachable API address. Keep certificate verification enabled and repair trust configuration if it fails.

The operator starts only this replacement server and watches its logs and status. Then the operator queries the cluster peer list and Autopilot state, where available, to confirm the new node's identity and health. Check whether it is a voter if the design expects one. Confirm replication and disk capacity. If the node is unhealthy, stop and diagnose address, TLS, seal, storage, and network before proceeding.

After the replacement peer is healthy, the operator removes the old peer using its exact Raft node ID, following the cluster's current membership and quorum plan. The engineer then checks the peer list again, confirms the desired voter count, and verifies that the cluster remains healthy. Only after that should the separate fourth node be enrolled, again as a single-node change. This makes each membership transition reviewable and easier to troubleshoot.

For an automation-based rollout, use a deployment gate rather than a fixed sleep. A timer does not prove that a new member is healthy. The gate should require the expected peer identity, an acceptable health state, and voter status if required. Fail closed on unexpected membership or lost quorum. Keep evidence in the change record without tokens or initialization material.

If the join reports that the node already belongs to a different cluster, do not overwrite its directory blindly. Determine whether it is a stale or previously removed member and confirm its provenance. If it was removed from the intended cluster, stop Vault on that server and clear only its local Raft data as documented before attempting a fresh join. If it belongs to another live cluster, stop and escalate through the change owner rather than repurposing the disk. Deletion is a recovery action, not a generic retry.

The final change record should include pre-change peer membership, the new node ID, seal compatibility check, addresses used, command or configuration method, post-join health evidence, and any peer removal. Keep secrets out of the record. This record helps incident responders establish how topology changed and whether the node reached its expected state.

## Worked case review

During replacement, an old Raft member is still listed while the replacement host is ready. A second member has intermittent health reports, and the change owner wants to remove both old nodes and join two replacements together to save time. That plan risks losing the majority needed for Integrated Storage operation and makes failures harder to isolate. First capture current membership and health, identify which members are healthy, and calculate whether the planned single change preserves a majority. Follow the documented removal and join sequence one node at a time. After each action, inspect membership and health before continuing. If the remaining healthy members do not provide a majority, stop and restore a safe cluster state rather than proceed with another removal. A replacement should not inherit an old node’s data directory as a shortcut; handle removed-node data according to the documented procedure. The evidence for completion is the expected member list, healthy status, and a stable cluster after each change. Keep the maintenance ticket explicit about the stop condition and who can authorize recovery.

:::predict One member is unhealthy and two removals are proposed together. What must the operator establish before removing any member?

Establish current healthy membership and confirm a majority will remain after one removal. Then make and verify a single membership change before considering the next; two simultaneous removals could eliminate the majority.
:::

:::warning Common pitfalls
- **Starting multiple members together.** Join one node, verify it, and then proceed to the next.
- **Joining through port 8201.** Point the join operation at the active node's API address, typically the configured API endpoint.
- **Assuming the service is healthy because it started.** Inspect peer membership, health, and voter status.
- **Mismatching seal configuration.** Match the cluster's Shamir or auto-unseal mechanism and required key material.
- **Using a non-voter to satisfy quorum.** Non-voting Enterprise nodes do not contribute to the majority.
- **Deleting data during a routine retry.** Clear a removed node's old data only after confirming its membership state and exact local path.
:::

:::exam-lens Exam focus
- Distinguish initializing the first node from joining an uninitialized node to an existing cluster.
- Select `retry_join` or the Raft join command based on the deployment's discovery model.
- Explain why node health and voter state must be checked before the next membership change.
- Calculate voting majority from voters, excluding non-voting Enterprise members.
- Recognize the special local-data cleanup required before a removed peer rejoins.
:::

## Summary

- Start with one initialized node, then enroll additional nodes sequentially.
- A successful process start does not prove that the server is a healthy Raft member.
- Joining requires compatible seal settings, unique identity, persistent storage, and reachable addresses.
- Voters determine quorum; Enterprise non-voters replicate data but do not count toward it.
- A removed node must have its old local Raft data cleared before it rejoins.
