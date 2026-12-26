---
id: vaultadv-l-025
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-4a
lang: en
title: Build a Vault cluster with Raft high availability
summary: Configure Raft peers, advertise reachable addresses, and verify active and standby behavior before a production
  change.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/ha
  title: High availability mode (HA)
  checked: '2026-12-13'
  expect:
  - one of the Vault server nodes grabs a lock within the data store
  - Due to this architecture, HA does not enable increased scalability
- url: https://developer.hashicorp.com/vault/docs/configuration/storage/raft
  title: Integrated storage (Raft) backend
  checked: '2026-12-13'
  expect:
  - all the nodes in a Vault cluster will have a replicated copy of Vault's data
  - retry_join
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
A healthcare software company is moving its secrets service from one Vault server to a three-node cluster across separate failure zones. An infrastructure change window is scheduled after a storage volume alert exposed the single server as a recovery risk. The operator must make the nodes form one Raft cluster and ensure clients can continue reaching Vault when leadership changes.
:::

## What you need to know

### High availability and leadership

Vault high availability uses multiple servers and a storage backend that supports HA. One node acquires a lock in the data store and becomes active. The other unsealed nodes are standbys. A standby can forward a request to the active node or redirect a client, depending on configuration and request handling. This design protects service availability when a node fails. It does not make ordinary Vault requests scale across all nodes. HashiCorp describes storage as the usual bottleneck, so adding Vault servers is not a substitute for diagnosing storage performance.

The active node is a role, not a fixed hostname. Elections and failover can change which server holds it. Clients should use a stable entry point, while advertised addresses must let clients or peers reach the correct server. A load balancer that cannot direct clients to the active node can produce redirects back to itself.

### Integrated storage and Raft membership

Integrated Storage stores Vault data on every member and replicates it with the Raft consensus algorithm. Each server needs a persistent data path and a unique node identity. The `cluster_addr` identifies the address used for server-to-server cluster communication. It must be reachable by peer servers, and the configured address must match the network interface and certificate design used in the deployment. `api_addr` identifies the API address used for client redirection. These addresses serve different purposes and should not be casually set to the same load balancer hostname.

For integrated storage, do not add a separate `ha_storage` stanza. Raft itself provides the replicated data and HA coordination. A node can use `retry_join` stanzas to find an existing leader and join the cluster. When using Shamir seal, a joined node still needs manual unseal. Join configuration does not initialize every server or remove the need for an approved seal process. Treat initialization, key custody, and unseal operations as separate controlled steps.

### Quorum and failure planning

Raft requires a majority of voting nodes to make progress. In a three-voter cluster, two voters form a majority. If one server fails, the remaining two can continue to elect or retain a leader. If two fail, the single remaining voter cannot make progress until another voter returns. This is why placing all members in one failure domain undermines the point of an HA design. Use independent zones and protect storage volumes, network paths, and host capacity in each location.

A standby is not a second independent Vault with its own data. It is a member of the same cluster. Restoring a node from an old disk image or copying another member's Raft data directory can create identity and consistency problems. Replace failed members through the documented Raft procedures and verify membership and peer state. Keep backups such as Raft snapshots as a separate recovery control. Replication across cluster members does not protect against a valid but harmful write, operator error, or corruption that is replicated to every member.

### Addressing and client behavior

Request forwarding allows a standby to send a request to the active node through a mutually authenticated cluster connection. Redirection sends the client to the active node's API address. Even when forwarding is enabled, a valid redirect address is required as a fallback. When clients can access each Vault node directly, each node's `api_addr` should identify that node. If clients can only access the load balancer, HashiCorp warns that redirecting to the same load balancer can create a loop. The correct choice depends on what network paths clients actually have, not just what DNS name appears in an application setting.

Validate API TLS trust separately from peer reachability. A node can have a healthy listener and still be unreachable at its advertised cluster address. Firewalls must permit the documented API and cluster traffic between the relevant nodes and client networks. Do not expose cluster communication publicly to make a connection test pass. Restrict it to cluster peers and verify routes from each server's actual subnet.

## How it works in practice

The operations team uses three Linux instances with persistent disks, private addresses, and a private certificate authority. Each node has a unique `node_id`; each peer can reach the other members on their cluster addresses. An abbreviated configuration for the first node looks like this:

```hcl
storage "raft" {
  path    = "/opt/vault/data"
  node_id = "vault-a"

  retry_join {
    leader_api_addr = "https://vault-a.internal:8200"
  }
}

api_addr     = "https://vault-a.internal:8200"
cluster_addr = "https://vault-a.internal:8201"
```

The first server is initialized under the approved ceremony. The other nodes use their own paths and identities and `retry_join` details that point to reachable cluster candidates. The example omits TLS listener settings and certificate paths because those must match the organization's PKI and network design. A production configuration must not copy placeholder addresses or use plaintext transport across untrusted networks.

The change proceeds in controlled stages. First, the operator confirms all three hosts resolve one another and that the required private routes and firewall rules are active. Next, the team checks that each node has its own persistent data directory and unique identity. It starts the initial node, initializes it once, and follows the key custody procedure. It then starts the joining nodes and completes the required unseal steps. The operator checks cluster membership and status from an authorized administrative session. A node that starts successfully is not proof that it joined the intended cluster.

Before routing application traffic, the team tests API behavior against both the active node and a standby. It confirms the standby forwards requests or returns a valid redirect under the chosen configuration. It checks that the active node's advertised API address is reachable by clients and that the cluster address is reachable by peers. Finally, the team performs a planned node failure test within the approved window, observes leadership change and confirms client recovery. It records the measured interruption and updates the recovery procedure. A failover test should not be improvised during a production incident.

Useful checks include the Vault health endpoint and the Raft peer listing. The endpoint reports whether a server is initialized, sealed, active, or standby. Use the peer-management command only after confirming the target cluster and administrative authorization. Avoid destructive peer removal as a diagnostic shortcut.

## Comparison

| Design choice | What it provides | Review question |
| --- | --- | --- |
| Integrated Storage Raft | Replicated Vault data and HA membership in the cluster | Are peer routes, persistent paths, identities, and quorum failure domains correct? |
| Separate storage and HA storage | Data persistence and HA lock can use different backends | Do both backends meet the deployment's support and availability requirements? |
| Request forwarding | Standbys relay requests to the active node | Can cluster peers communicate over the protected cluster path? |
| Client redirection | Standbys direct clients to the active API address | Can clients reach that address without a redirect loop? |

### Case evidence and decision

:::predict After a node restart, two Vault servers report active while the third cannot reach Raft peers; the load balancer still sends traffic to all three. What evidence separates routing from membership fault?
Establish Raft membership and leadership state from each node's operational status and logs before broad traffic changes. Two active reports are serious evidence of inconsistent views, but a load balancer health check cannot determine Raft authority. Compare peer reachability, configured addresses, storage health, and restart time. Confirm all nodes report the same cluster identity. Then inspect client responses and redirects to test whether the entry point mishandles active-node routing. Avoid adding nodes or changing addresses before the existing membership state is understood. Once one authoritative active node is established, correct routing and validate a controlled request. Record roles and membership before and after the change. HA provides failover through supported shared storage; it does not make every node an independent writer.
:::

:::warning Common pitfalls
- Treating more Vault servers as a read-scaling solution. HA elects one active server; identify the actual data-store bottleneck before scaling.
- Reusing a `node_id` or data path across servers. Give each member an independent identity and persistent directory.
- Setting `api_addr` to a hostname that only the load balancer can resolve. Confirm client reachability and redirect behavior from real client networks.
- Opening the cluster port broadly. Limit peer communication to the cluster network and validate the TLS configuration.
- Assuming `retry_join` automatically unseals a Shamir-sealed node. Joining and unsealing are distinct operations.
- Calling a Raft replica a backup. Keep snapshots and test restoration because cluster replication also propagates unwanted changes.
:::

:::exam-lens Exam focus
- Identify the active node and standby behavior in a multi-server Vault deployment.
- Select Integrated Storage when the scenario calls for Raft-based replicated cluster data.
- Distinguish `api_addr` client routing from `cluster_addr` peer communication.
- Recognize that a three-voter cluster tolerates one unavailable voter while preserving a majority.
- Diagnose a failed join by checking addresses, network reachability, storage path, node identity, and seal state.
:::

## Summary

- HA elects one active Vault node and leaves other nodes as standbys.
- Raft replicates data across Integrated Storage members and needs a functioning majority.
- `retry_join` helps a node find a leader; it does not replace initialization or unseal procedures.
- API and cluster addresses serve different network roles.
- Test forwarding, redirection, membership, and failure recovery before relying on the cluster.
- Keep snapshots and a tested recovery process alongside HA.
