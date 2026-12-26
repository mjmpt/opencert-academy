---
id: vaultadv-l-026
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-4b
lang: en
title: Configure disaster recovery replication
summary: Prepare an Enterprise DR secondary, protect its activation token, and plan promotion and recovery
  testing.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/enterprise/replication/disaster-recovery
  title: Disaster recovery replication
  checked: '2026-12-13'
  expect:
  - Disaster recovery (DR) replication keeps a warm standby copy of a Vault Enterprise cluster.
  - Vault never promotes a DR secondary on its own
- url: https://developer.hashicorp.com/vault/docs/enterprise/replication
  title: Vault Enterprise replication
  checked: '2026-12-13'
  expect:
  - Treat it like a root token
  - This step deletes all existing data on the secondary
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
A regional payment processor must keep credential services available if its primary Vault site becomes inaccessible. A tabletop exercise found that the recovery team knew how to start servers but had never tested Vault Enterprise disaster recovery promotion. The platform lead must configure a warm secondary, preserve its activation material safely, and document who can authorize a failover.
:::

## What you need to know

### Purpose and limits of DR replication

Vault Enterprise disaster recovery replication maintains a warm secondary cluster that receives changes from its primary, including configuration, policies, secrets, tokens, and leases. Before promotion, the DR secondary does not serve client requests. It is intended to take over when the primary cluster is unavailable or during a planned migration or recovery exercise. Since the secondary carries the primary's tokens and leases, clients can continue using their existing credentials after it becomes primary, once client traffic is directed to it.

DR replication protects against loss of a cluster or site. It does not provide point-in-time recovery from a harmful write. Deletions, accidental changes, and corruption are replicated along with valid writes. Maintain snapshots and a tested restore process in addition to replication. A DR replica is not a substitute for backups.

The secondary is not promoted automatically. An operator makes the failover decision and must obtain a DR operation token for restricted operations such as promotion. This is a deliberate safety boundary. It prevents a transient network split or health signal from independently activating a second primary. Runbooks should identify the decision authority, evidence for declaring a disaster, token-generation quorum, and communication steps for clients and dependent teams.

### Prerequisites and activation

Each cluster in a replication set needs a storage backend that supports transactional updates, such as Integrated Storage or Consul. Clusters can use different backends and seal types, though matching them can simplify outage work. Replication does not copy the Vault server configuration file. Store the primary and secondary configurations securely and keep them available to responders. Plan versions deliberately: a secondary may be on a later version than its primary, but replication from a later version to an older one is unsupported.

The usual setup sequence is to enable replication on the primary, generate a secondary activation token, enable replication on the secondary with that token, and check status on both clusters. Enabling the secondary deletes all existing data on that secondary. Treat this as a destructive operation. Confirm that the target is the intended standby, its data is disposable or backed up, and no unrelated Vault service is pointed at it before activation.

The activation token grants access to all Vault data and must be treated like a root token. By default, the wrapping token has a 30-minute TTL and is single use. Generate it only when ready to activate the secondary, protect it during transfer, and have more than one person observe its handling. Do not paste it into chat, tickets, shell history, or persistent automation logs. If a wrapping token is used, the secondary must reach the primary API and trust its TLS certificate to unwrap the token. If network policy blocks the API path, activation with the secondary's public key can protect the connection details without requiring an API call from secondary to primary during activation. The cluster port remains necessary for replication.

### Network, keys, and readiness

Replication uses the cluster port, 8201 by default, for cluster traffic. Vault's cluster TLS cannot be terminated by an application load balancer. A network-level load balancer can pass TCP through. The API port, 8200 by default, is used for operator and API access and may be fronted by a layer 4 load balancer or a layer 7 load balancer that terminates TLS. Select the topology according to activation method and operational access, and verify certificates and routes from both sites.

The primary issues each secondary a certificate for mutual TLS cluster traffic. Revoking a secondary removes its trust relationship.

After replication is enabled, the secondary's seal behavior remains its own, but the key shares it accepts change to those from the primary. With auto-unseal, the primary's recovery key holders are involved in generating DR operation tokens. For Shamir, the corresponding key holders need to be able to gather during an incident. Verify that the secondary's auto-unseal provider remains reachable if the primary region is unavailable. A recovery design that depends on a service in the failed region is not ready.

A DR secondary must be sized for the full production load after promotion. Before promotion it processes replication but does not serve clients, so teams sometimes undersize compute or node count. Insufficient disk throughput or network bandwidth can cause lag and increase recovery point exposure. Include scale-up time in the recovery time objective and test capacity availability during a regional outage.

## How it works in practice

The payment processor provisions a Vault Enterprise cluster in a separate region and gives the recovery team audited operator access. It first confirms the license, supported storage, Vault version relationship, independent seal-provider availability, and private network routes. It checks the standby's current data because activation will replace it. The team captures the approved baseline and has a second operator verify the target cluster identity.

On the primary, an authorized operator enables DR replication and generates a secondary activation token only when the secondary is prepared. On the secondary, the operator enables DR replication using the token. Commands and API paths vary with the documented setup method and Vault version, so the change plan links to the version-matched HashiCorp procedure instead of relying on copied command fragments. The operator then checks replication status from both clusters and records the last known healthy state and replication lag.

The team performs a scheduled test in a controlled maintenance window. It verifies current cluster roles and client impact, then follows the DR failover procedure to generate a DR operation token and promote the secondary. It directs test clients to the promoted cluster and verifies that tokens, leases, policies, and secrets work. It then follows the documented failback or replacement process rather than trying to make both clusters primary. The test records decision, token-generation, promotion, and redirection times to expose delays that a status check misses.

For an unplanned event, the operator first establishes that the primary is truly unavailable and that the incident authority has approved failover. They confirm the secondary's latest replication state, collect the required key holders and valid authentication token for DR token generation, and promote once. They update DNS, global load balancing, or service discovery so clients reach the new primary. They monitor application authentication and lease behavior, then plan the recovery or replacement of the former primary. Do not reconnect a former primary as a secondary until its role and replication direction are explicit.

## Comparison

| Capability | DR replication | Performance replication |
| --- | --- | --- |
| Main purpose | Recovery after cluster or site loss | Serve workloads across clusters for scale or locality |
| Secondary serves client requests before promotion | No | Yes, for its intended workload |
| Failover behavior | Operator promotes; no automatic promotion | Not a substitute for DR failover |
| Replicated material | Includes tokens and leases | Replication model differs; follow its documented use case |
| Backup protection | Does not protect against replicated deletion or corruption | Does not replace snapshots |

### Case evidence and decision

:::predict The primary is unreachable from clients and replication is disconnected, but an independent management path reaches one primary host and storage is healthy. Should the team promote now?
No. A replication disconnect and failed application route do not prove cluster loss. The reachable host and healthy storage are evidence against immediate promotion, though they do not prove the full primary is healthy. Have incident authority check the primary through independent management, establish whether remaining nodes can serve, and fence the primary from clients if the recovery decision changes. Record the secondary identity and replication status. Promotion is a deliberate role change requiring the DR operation token, not a connectivity repair. If independent checks establish primary loss and the authorized decision is made, follow the documented promotion and canary sequence. If replicated data is damaged, use backup recovery because replication can carry harmful changes too. This pause reduces split brain risk.
:::

```oca-lab
{
  "id": "vault-advanced-l-026-decision",
  "type": "branch",
  "title": "Evidence based operations decision",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Replication is disconnected, but a management path reaches the primary and storage is healthy. What next?",
      "choices": [
        {
          "label": "Pause promotion and establish primary health through independent checks with incident authority.",
          "verdict": "best",
          "outcome": "The team can distinguish a routing problem from primary loss.",
          "explain": "A working management path justifies an independent health check before changing roles.",
          "next": "second"
        },
        {
          "label": "Promote immediately because clients cannot reach the primary.",
          "verdict": "avoid",
          "outcome": "Two clusters could become active.",
          "explain": "A broken client route does not establish that the existing primary stopped serving other clients."
        }
      ]
    },
    "second": {
      "prompt": "Primary loss is independently confirmed and failover authorized. What is the next safe action?",
      "choices": [
        {
          "label": "Route clients to the secondary before promotion.",
          "verdict": "avoid",
          "outcome": "Clients reach a cluster still in its secondary role.",
          "explain": "Changing the client route cannot promote the cluster."
        },
        {
          "label": "Use the approved DR operation token to promote the verified secondary, confirm role, then test a canary.",
          "verdict": "best",
          "outcome": "The destination role is verified before client cutover.",
          "explain": "After confirming isolation and authorization, test one approved client path before moving the remaining traffic."
        }
      ]
    }
  },
  "trademark": "Illustrative Vault operations exercise. HashiCorp and Vault are trademarks of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- Treating replication as a backup. Keep snapshots because destructive writes replicate to the secondary.
- Activating the wrong cluster. Confirm its identity and existing data because activation deletes secondary data.
- Generating the activation token too early. Its default TTL is 30 minutes and it is single use; create it immediately before activation.
- Treating a secondary as an active read-only client endpoint. It rejects most client requests until promoted and does not forward them to the primary.
- Assuming the secondary promotes itself. Define the decision authority and train operators to obtain a DR operation token.
- Sizing only for the replication workload. Plan compute, nodes, storage, and network for production client load after promotion.
:::

:::exam-lens Exam focus
- Explain what a DR secondary contains and why clients cannot use it before promotion.
- Distinguish disaster recovery replication from performance replication and backups.
- Order the primary enablement, token generation, secondary enablement, and status checks.
- Identify activation-token sensitivity and the data-loss risk when enabling the secondary.
- Plan network paths, seal-key holders, capacity, and client redirection for a tested failover.
:::

## Summary

- DR replication maintains a warm Vault Enterprise secondary for cluster or site loss.
- The DR secondary does not serve clients and never promotes itself.
- Activation overwrites secondary data; activation tokens are highly sensitive and short lived by default.
- Replication includes changes that may be accidental or corrupt, so snapshots remain necessary.
- Prepare DR operation token access, key holders, network routes, client redirection, and full-load capacity before an outage.
- Schedule and measure failover and failback exercises.
