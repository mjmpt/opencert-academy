---
id: vaultadv-l-007
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1d
lang: en
title: Designing an Integrated Storage cluster for a new Vault service
summary: Select Raft integrated storage and configure durable local data, node identity, and cluster communication
  for a production deployment.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/configuration/storage/raft
  title: Integrated storage configuration (HashiCorp)
  checked: '2026-12-13'
  expect:
  - all the nodes in a Vault cluster will have a replicated copy
  - You have to provide cluster_addr
- url: https://developer.hashicorp.com/vault/docs/concepts/integrated-storage
  title: Integrated Storage (HashiCorp)
  checked: '2026-12-13'
  expect:
  - does not rely on any third party systems
  - cluster port defaults to 8201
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
A regional healthcare software company is replacing a single Vault server before onboarding its production deployment pipeline. The platform ticket requires three Vault nodes across separate failure zones, with no external database service to operate. The team must choose a supported storage model and ensure every node has durable data and reachable cluster communication before initialization.
:::

## What you need to know

### What Integrated Storage provides

Integrated Storage is Vault's built-in Raft storage backend. Each participating node holds a replicated copy of Vault data, and Raft consensus coordinates committed changes. This differs from a design in which Vault reads and writes its durable data through a separate storage service. The integrated model avoids a third-party storage dependency while still supporting high availability. HashiCorp's objective list explicitly calls out integrated storage for both open source and Enterprise Vault, so the core Raft configuration is not an Enterprise-only feature.

The data copy on each node is not a substitute for a backup. Replication also carries legitimate deletes and corruption. Protect snapshots and disks, and test recovery separately. Three replicas are not three independent historical backups.

### Storage path and node identity

The `storage "raft"` stanza identifies the filesystem location and node identity. `path` is where Vault stores its Raft data. It must refer to persistent storage that remains attached to that node across service restarts. A container's disposable writable layer is a poor choice: replacing the container could remove the node's local data. The Vault service account needs access, while unrelated users should not read or alter the directory.

`node_id` identifies a Raft member. Set a stable, unique value per server in configuration management so an operator can map peer listings to hosts. If it is omitted, Vault assigns a random GUID during initialization and writes it in the data directory. That default can work, but explicit identity makes fleet operations easier. Never copy a populated Raft data directory to another member and leave the same node identity in place. A second process with copied state is not a clean new node.

### Cluster address and API address

Vault uses `cluster_addr` as the address and port for node-to-node cluster communication. Integrated Storage requires it. This address must be reachable by peer nodes and should identify the correct interface rather than loopback in a multi-host deployment. The API listener serves client traffic. `api_addr` can clarify joining and redirects, but does not replace `cluster_addr`.

Integrated Storage nodes communicate over the cluster port, which defaults to 8201. Plan firewall rules between Vault hosts for this traffic, and separately allow client access to the API listener according to the deployment design. Do not expose cluster communication broadly to application networks. The nodes establish mutual TLS for server-to-server traffic after joining. Reachability, certificate trust, and address accuracy must agree; an open firewall rule alone is insufficient.

### One storage backend and operational settings

With integrated storage, do not declare a separate `ha_storage` backend. Raft storage supplies the durable storage and HA semantics for this configuration. The Raft page strongly recommends setting `disable_mlock` to true and disabling memory swap on the system. Treat the two parts together. Changing the Vault setting while leaving swapping enabled does not meet the stated operating recommendation.

Raft exposes timing and snapshot settings, but they are not routine tuning knobs. The documented `performance_multiplier` default is 5, and `trailing_logs` defaults to 10000. `snapshot_threshold` defaults to 8192 entries, while `snapshot_interval` defaults to 120 seconds. Avoid tuning these values because a generic checklist says to. Snapshot threshold trades disk activity against log growth and recovery replay. Trailing logs matter for followers that cannot catch up under unusually large snapshots and high write throughput. Start with defaults, then diagnose using real telemetry and the exact failure mode.

| Design choice | Integrated Storage behavior | Operational consequence |
|---|---|---|
| Durable data | Raft data on each node's filesystem | Persistent disk and protected directory are required |
| Replication | Consensus replicates committed data to cluster members | A node failure is different from a backup or restore plan |
| Cluster communication | Uses `cluster_addr` and the cluster network | Configure a routable address and restrict peer access |
| HA storage setting | Separate `ha_storage` is not declared | Keep one coherent backend configuration |
| Raft tuning | Documented defaults cover normal use | Measure before changing low-level settings |

## How it works in practice

For the healthcare company's initial three servers, first allocate persistent disks and stable internal addresses. Confirm that each server can resolve the names used in configuration and reach peer cluster addresses on the cluster port. Decide the node IDs before service deployment. Keep the nodes on the same supported Vault release and seal configuration. Initializing a cluster is a separate, controlled operation; this lesson covers the storage configuration, not distribution of initialization material.

A simplified server configuration for one node could look like this:

```hcl
storage "raft" {
  path    = "/var/lib/vault/raft"
  node_id = "vault-a"
}

listener "tcp" {
  address     = "10.40.2.11:8200"
  cluster_address = "10.40.2.11:8201"
  tls_cert_file = "/etc/vault.d/tls/server.crt"
  tls_key_file  = "/etc/vault.d/tls/server.key"
}

api_addr     = "https://vault-a.internal.example:8200"
cluster_addr = "https://vault-a.internal.example:8201"
disable_mlock = true
```

The exact listener certificate paths and address assignments belong to the local deployment. The values above illustrate distinct client and cluster endpoints. Repeat the configuration with a different address and node ID for each server. Ensure the listener's advertised cluster address agrees with the configured `cluster_addr`, the certificate covers the hostname used by peers, and the firewall permits only the intended node traffic. Configure the operating system to disable swap as HashiCorp recommends for this backend.

Before enabling the service, validate the configuration with the installed Vault binary and review the service account's access to `/var/lib/vault/raft`. Confirm the mount is persistent and has sufficient monitored capacity. A correct HCL file cannot compensate for ephemeral storage or a full filesystem. Monitor free space and disk latency.

Use a rollout checklist rather than bringing all three servers online with assumptions hidden in an image. First deploy the initial server with its own Raft path and configuration. Initialize Vault according to the secure deployment procedure. Then prepare the next server as an uninitialized member, using the same seal mechanism and the cluster's documented join method. Verify that it appears as expected before proceeding to the final node. The join workflow is covered in the companion lesson; the sequencing protects the operator from mistaking a running process for a healthy Raft peer.

During review, compare each node's configuration side by side. The backend type should match, but local paths and node IDs differ. Each `cluster_addr` must be unique and reachable. Verify DNS, certificate names, routing, firewall rules, and persistent mounts together.

For an existing deployment using another backend, do not simply replace its `storage` stanza and start Vault. Backend migration is a data movement operation with product-specific procedures and recovery requirements. Stop and follow the documented migration process, preserve a recoverable backup, and verify data after migration. A configuration-only change can make existing data appear missing because the new backend starts empty; that does not mean the original secrets were deleted.

```oca-lab
{
  "id": "vault-advanced-l-007-raft-design",
  "type": "branch",
  "title": "Review the Raft node plan",
  "prompt": "Use node address, storage, and membership evidence to select the safe next step.",
  "start": "config",
  "nodes": {
    "config": {
      "prompt": "A proposed three-node cluster gives two nodes the same API address and omits cluster_addr. Raft data is on persistent storage. What must happen before nodes join?",
      "choices": [
        {
          "label": "Correct and verify each node address and configure cluster communication addresses before joining one node at a time.",
          "next": "rollout",
          "verdict": "best",
          "outcome": "Peer identity and communication are explicit",
          "explain": "Persistent storage is useful, but it does not resolve duplicate node identity or missing cluster communication configuration."
        },
        {
          "label": "Join all nodes because Raft replication will infer the missing addresses.",
          "verdict": "avoid",
          "outcome": "Deployment starts with unresolved communication configuration",
          "explain": "The evidence identifies required address configuration. Replication does not supply omitted node settings."
        }
      ]
    },
    "rollout": {
      "prompt": "The first new node has joined and reports healthy. Existing membership shows the cluster has a majority. What is the next safe step?",
      "choices": [
        {
          "label": "Join the remaining nodes together, then inspect membership after the full batch.",
          "verdict": "avoid",
          "outcome": "Multiple changes become difficult to isolate",
          "explain": "A healthy first join is evidence for one step only. Concurrent joins make failures and membership changes harder to diagnose."
        },
        {
          "label": "Record membership and health, join one node, and verify cluster health before proceeding with the next.",
          "verdict": "best",
          "outcome": "Each membership change has a clear validation point",
          "explain": "One-at-a-time joining preserves observable checkpoints and allows the operator to stop if health or majority changes."
        }
      ]
    }
  }
}
```

## Worked case review

A new service needs a three-node Integrated Storage deployment. The draft configuration gives every node the same `api_addr`, omits a distinct `cluster_addr`, and places Raft data on a filesystem that also holds verbose logs. The proposal claims that replicated storage makes these choices harmless. Replication does not remove node identity or local capacity requirements. Confirm each node has a stable, reachable address appropriate to its role, that cluster communication can use the configured cluster address, and that storage capacity and persistence are monitored. Review firewall paths between members and ensure TLS settings match the addresses clients and peers use. Keep the data directory on durable storage with enough headroom for expected growth and operational recovery. A one-node-at-a-time rollout allows the team to observe membership and health before proceeding. The acceptance evidence should show each node is identified correctly, joins the intended cluster, and the cluster retains a majority during the planned maintenance scenario. Do not infer quorum safety from a successful initial start. Record the node map, storage location, backup plan, and owner in the change.

:::predict Two nodes in the draft share one API address and `cluster_addr` is absent. What must be corrected before joining the nodes?

Assign and verify the correct reachable address for each node and configure the cluster address used for peer communication. Replicated data does not compensate for ambiguous node identity or missing cluster communication configuration.
:::

:::warning Common pitfalls
- **Using ephemeral container storage.** Mount a persistent host or orchestrator volume at the configured Raft path and verify it survives replacement.
- **Reusing a node ID.** Assign a distinct stable ID and check peer membership before admitting a server.
- **Advertising loopback.** Set `cluster_addr` to the server's routable cluster endpoint, not `127.0.0.1` for a multi-host cluster.
- **Opening only the API port.** Allow the required node cluster traffic between Vault servers and restrict it to those peers.
- **Adding a second HA backend.** Integrated Storage supplies the backend and HA behavior; do not add `ha_storage` alongside it.
- **Tuning Raft before measuring.** Keep defaults until metrics and a specific diagnosis justify a change.
:::

:::exam-lens Exam focus
- Choose Raft integrated storage when the scenario calls for built-in storage with replicated cluster data.
- Identify `path`, `node_id`, and `cluster_addr` as distinct configuration responsibilities.
- Recognize the cluster endpoint as separate from the client API endpoint.
- Explain why persistent local storage, restricted peer networking, and backups solve different operational problems.
:::

## Summary

- Integrated Storage uses Raft and stores replicated Vault data on cluster nodes.
- The Raft path must be durable, and node identity must be unique.
- `cluster_addr` is required and must be reachable for peer communication.
- Integrated Storage provides HA semantics but does not replace backups.
- Keep documented Raft defaults until measured evidence supports a change.
